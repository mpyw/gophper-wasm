//go:build !arm64 && !amd64

package p145

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p144"
	"unsafe"
)

func Fn132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, R, b, o, p, S, j, T, U, q, r, V, f, s, k, t int32
	var u, W, v, X, Y, w, x, y, z, A, B, C, Z, g, aa, l int32
	var ab, c, ac, D, n, ad, d, ae, af, ag, ah, E, F, e, ai, G int32
	var aj, ak, al, am, an, ao, h, H, I, J, ap, aq, ar, K, as int32
	var at, L, N, O, au, P, Q int64
	_ = ae
	i = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto e
	}
	j = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto f
	}
	q = 1
	r = Fn9547(m, j, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto d
	}
	w = j
	x = 4
	y = q
g:
	z = 9
	A = w
	B = x
	C = y
h:
	Fn9530(m, z, C, 0, B, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa == 0 {
		goto i
	}
	l = Fn122(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	c = Fn324(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	if g == 0 {
		goto j
	}
	D = 16
	n = b + D
	ad = m.G0
	d = ad - D
	m.G0 = d
	if n != 0 {
		goto k
	}
l:
	m.G0 = d + 16
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = au
m:
	Fn347(m, c, P)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E != 0 {
		goto n
	}
	F = 9749860
o:
	e = Fn293(m, f+16, ah, b+12, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Fn334(m, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto p
	}
	Fn311(m, e, c, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn343(m, e, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = b + 16
	Q = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if uint64(Q-2147483648) <= 18446744069414584319 {
		goto q
	}
	if h != 0 {
		goto r
	}
s:
	I = base.I32_wrap_i64(Q)
t:
	J = I
u:
	Fn325(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn325(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
w:
	g = 0
	goto c
e:
	p = 1
	Fn9529(m, p, 2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		z = p
		A = i
		B = i
		C = i
		goto h
	}
a:
	return
d:
	s = 1
	if o == s {
		g = s
		goto c
	}
	k = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t != 4 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	g = 0
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	f = U
	goto d
y:
	v = 2
	X = Fn9553(m, k, b+8, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto w
	}
	w = k
	x = u
	y = v
	goto g
x:
	u = 1
	if t != u {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	at = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	P = at
	goto m
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = Fn27780(m, 0, 1000, d+8)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(n))) = O
	af = base.I32_div_u_s(base.I32_wrap_i64(L-O*N), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(af)
	goto l
n:
	F = E
	goto o
p:
	Fn325(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn325(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	H = 0
	if h == H {
		I = H
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	J = 0
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto s
v:
	K = 0
	Fn8929(m, K, 2, 8609047, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, i, w, e, x, y, j, k, z, A, f, l, n, B int32
	var C, c, D, o, E, F, G, H, d, I, p, J, K, L, N, O int32
	var q, P, Q, r, g, R, h, S int32
	var s, T, t int64
	_ = Q
	u = m.G0
	b = u - 80
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if v != 1 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 1 {
		goto h
	}
	k = l0 + 48
	z = Fn9633(m, k, b+32, b+12, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	l = 9
j:
	if f != 0 {
		goto k
	}
	n = 13
l:
	Fn9530(m, l, 1, f, n, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
g:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto e
	}
a:
	return
d:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, _consts[3])) = T
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, _consts[1])) = t
	if base.I32_wrap_i64(t) == 25639048 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	goto d
i:
	l = 11
	goto j
k:
	n = 0
	goto l
m:
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	Fn9628(m, 25528284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&-1008 != 0 {
		goto c
	}
	Fn11215(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, _consts[3])) = s
	*(*int64)(unsafe.Add(a, _consts[1])) = s
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	goto n
s:
	Fn11600(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
t:
	Fn11600(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	q = Fn9474(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25528284
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, q, r, int32(156))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto r
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, G, b, d, H, u, I, J, v, w, K, L, g, k, l, e int32
	var N, x, O, P, y, z, Q, R, h, n, o, f, S, A, T, U int32
	var B, V, W, p, q, r, C, X, i, j, D, E, F, Y, s, t int32
	var Z, aa int32
	c = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch H - 6 {
	case 0:
		g = l1
		k = d
		l = c
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if u&65280 != 0 {
		goto h
	}
i:
	v = b + 32
	w = Fn9559(m, v, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		g = v
		k = w
		l = c
		goto b
	}
	Fn9535(m, 1, 26, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = b + 32
	E = l2
	F = l3
j:
	Fn11805(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = E
	t = F
k:
	if b+16 == s {
		goto l
	}
m:
	if t == b {
		goto n
	}
e:
	m.G0 = b + 48
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch N - 6 {
	case 0:
		h = l2
		n = e
		o = c
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	if x&65280 != 0 {
		goto p
	}
q:
	y = b + 16
	z = Fn9559(m, y, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z != 0 {
		h = y
		n = z
		o = c
		goto c
	}
	Fn9535(m, 2, 26, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = b + 16
	j = l3
f:
	if g != b+32 {
		s = i
		t = j
		goto k
	}
	D = g
	E = i
	F = j
	goto j
g:
	g = l1
	k = 0
	l = d
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	goto i
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch S - 6 {
	case 0:
		p = l3
		q = f
		r = c
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if A&65280 != 0 {
		goto s
	}
t:
	B = Fn9559(m, b, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		r = 0
		goto d
	}
	Fn9535(m, 3, 26, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = h
	j = b
	goto f
o:
	h = l2
	n = 0
	o = e
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	goto q
d:
	C = 0
	Fn662(m, l0, l, k, o, n, r, q, -1, C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = h
	j = p
	goto f
r:
	p = l3
	q = 0
	r = f
	goto d
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	goto t
l:
	Fn11805(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	Fn11805(m, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, p int64
	var q, b, e, r, s, t, u, v, j, w, x, y, z, c, A, B int32
	var C, D, E, f, F, G, H, k, I, l, n, g, J, h, K, o int32
	var L, N, O int32
	d = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	s = Fn9565(m, r, 9100372, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if u == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		goto d
	}
	c = Fn9498(m, 1, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e - 36
	B = *(*int32)(unsafe.Add(a, uint32(e-68)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = Fn20179(m, B, C+16, c, 367)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9628(m, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
a:
	return
c:
	Fn9628(m, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn11878(m, j, 8916504, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	Fn9628(m, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	if base.I32_wrap_i64(i) == 25639048 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		goto l
	}
m:
	o = e - 60
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	goto g
h:
	k = Fn9474(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, k, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto m
}
func Fn734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, F, p, i, q, r, s, t, u, v, G, w, x, y, z int32
	var H, h, I, J, A, K, j, L, B, N, O, P, Q, b, k, C int32
	var R, S, c, d, e, T, D, U, V, W, l, f, g, X, E, Y int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 0
	if n == q {
		h = q
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 3 {
		h = 1
		goto b
	}
	s = 2
	if r == s {
		goto e
	}
	t = 1
	u = l0 + 48
	v = Fn9550(m, u, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 2 {
		goto f
	}
	w = u
	x = 9
	y = t
	z = s
g:
	Fn9530(m, x, y, 0, z, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if I != 0 {
		goto h
	}
i:
	A = 0
	Fn11878(m, A, 8916504, A)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
f:
	h = base.B2i32(v != 0)
	goto b
e:
	h = 0
	goto b
d:
	o = 1
	Fn9529(m, 0, o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = 0
		w = p
		x = o
		y = p
		z = 0
		goto g
	}
a:
	return
j:
	j = i - 16
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		goto k
	}
	O = Fn735(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if J != 0 {
		goto j
	}
	goto i
k:
	B = 0
	Fn11878(m, B, 8916344, B)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
n:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if h != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	l = 0
q:
	f = Fn28022(m, l)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(Y)
	return
l:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == 0 {
		goto n
	}
	goto m
o:
	k = 0
	if b == k {
		c = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C == 0 {
		c = k
		goto c
	}
	R = Fn20104(m, b, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
c:
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	D = e + 16
	if d != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(U)
	Fn19931(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
t:
	base.MemoryCopy(m, D, c, d)
	goto u
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+200))
	l = W
	goto q
r:
	base.MemoryCopy(m, E, l, f)
	goto s
}
func Fn1525(m *base.Module, l0 int32) {
	a := m.M
	var x, y, i, b, d, z, j, k, A, B, C, D, l, n, f, E int32
	var o, F, G, p, q, g, H, r, I, c, s, J, t, K, L, h int32
	var N, O, u, P, e, Q, v, w, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_ = X
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto h
	}
	i = l0 - 16
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != 0 {
		goto i
	}
j:
	X = Fn400(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = m.G0
	m.G0 = aa + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	k = d + 16
	if j == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B&-1008 != 0 {
		goto f
	}
	Fn11215(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if D != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if n&64 != 0 {
		goto b
	}
	f = l - 16
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto l
	}
	Fn9443(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if G != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-12)))
	if q&64 != 0 {
		goto c
	}
	g = p - 16
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto m
	}
	Fn9443(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	if s&128 != 0 {
		goto n
	}
	Fn9443(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if L != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if N&64 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto g
	}
	Fn11322(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	w = e + 16
	if v == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if S&-1008 != 0 {
		goto e
	}
	Fn11215(m, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12220(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto j
k:
	Fn11600(m, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto f
	}
a:
	return
l:
	Fn28045(m, f)
	a = m.M
	goto b
m:
	Fn28045(m, g)
	a = m.M
	goto c
n:
	Fn28045(m, c)
	a = m.M
	goto d
o:
	Fn11600(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, e, D, p, E, f, F, g, d, G, H, h, I, q, J, k int32
	var l, r, s, t, i, u, j, v, K, n, L, N, O, o, P, w int32
	var Q, R, x, S, T, b, U, c, V, W, X, Y, Z, aa, y, ab int32
	var ac, ad, z, ae, af, ag, A, ah, ai, aj, B, ak, al int32
	C = m.G0
	e = C - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto f
	}
	g = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	n = d
h:
	if n == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, N+16, 0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
f:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
c:
	o = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto j
	}
	Q = Fn9553(m, o, e+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = T
l:
	if b < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(U-8)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if V == 0 {
		goto m
	}
n:
	X = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if Z != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+16))
	y = aa
p:
	Fn9577(m, l1, 8920097, 3, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if ac != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+1040))
	z = ad
r:
	Fn9577(m, l1, 8688269, 5, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if af != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+2064))
	A = ag
t:
	Fn9577(m, l1, 8781048, 4, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if ai != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+uint32(_consts[8])))
	B = aj
v:
	Fn9577(m, l1, 9004786, 5, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
g:
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if h == d {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if I&1 != 0 {
		goto w
	}
	t = h
x:
	i = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(i == d)
	if i == d {
		j = u
		goto d
	}
	if i != 0 {
		t = i
		goto x
	}
	j = u
d:
	v = j
y:
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	n = K
	goto h
w:
	q = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if q == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = J
	l = q - 1
A:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == d)
	if r == d {
		j = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto A
	}
	j = s
	goto d
z:
	v = 0
	goto y
i:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	b = w
	goto l
k:
	x = 0
	Fn9530(m, 9, 2, x, x, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn9538(m, 2, 8846060, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W <= b {
		goto e
	}
	goto n
o:
	y = int32(uint32(b)>>16) & 255
	goto p
q:
	z = int32(uint32(b)>>8) & 255
	goto r
s:
	A = b & 255
	goto t
u:
	B = int32(uint32(b) >> 24)
	goto v
}
func Fn2390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, e, f, l, h, D, i, n, j, k, E, o, F, p int32
	var d, g, G, H, I, J, q, K, L, r, N, O, s, P, Q, t int32
	var R, S, u, T, U, v, V, W, w, X, Y, x, Z, aa, c, y int32
	var ab, ac, z, ad, ae, b, af int32
	_, _, _, _, _, _, _, _, _, _ = K, N, P, R, T, V, X, Z, ab, ad
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto d
	}
	Fn11414(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 9064905
	f = 0
	Fn27800(m)
	a = m.M
	l = Fn28014(m, e, 61)
	a = m.M
	if e == l {
		goto e
	}
	h = l - e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	if D != 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i == 0 {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 0 {
		d = f
		goto b
	}
	j = n
	k = i + 4
f:
	E = Fn28025(m, e, j, h)
	a = m.M
	if E == 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p != 0 {
		j = p
		k = k + 4
		goto f
	}
	d = f
b:
	g = d
i:
	if g == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G == 48 {
		goto j
	}
k:
	Fn26561(m, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn27846(m, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	if q != 0 {
		goto l
	}
m:
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if t != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if u != 0 {
		goto t
	}
u:
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v != 0 {
		goto v
	}
w:
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	if w != 0 {
		goto x
	}
y:
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	if x != 0 {
		goto z
	}
A:
	c = -112
B:
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if y != 0 {
		goto C
	}
D:
	if c != 0 {
		goto E
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	*(*int32)(unsafe.Add(a, _consts[22])) = b
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int32)(unsafe.Add(a, _consts[25])) = -1
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, _consts[29])) = b
c:
	af = m.G0
	m.G0 = af + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	g = 0
	goto i
F:
	d = o + 1
	goto b
g:
	o = j + h
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F == 61 {
		goto F
	}
	goto h
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if H == 0 {
		goto c
	}
	goto k
l:
	K = m.T0[q].(func(*base.Module) int32)(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto m
n:
	N = m.T0[r].(func(*base.Module) int32)(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	goto o
p:
	P = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	goto q
r:
	R = m.T0[t].(func(*base.Module) int32)(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	goto s
t:
	T = m.T0[u].(func(*base.Module) int32)(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	goto u
v:
	V = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	goto w
x:
	X = m.T0[w].(func(*base.Module) int32)(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	goto y
z:
	Z = m.T0[x].(func(*base.Module) int32)(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	goto A
C:
	ab = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 0
	goto D
E:
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if z != 0 {
		goto G
	}
H:
	c = c + 8
	goto B
G:
	ad = m.T0[z].(func(*base.Module) int32)(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = 0
	goto H
}
func Fn2521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, b, o, p, q, r, s, h, t, u, v, f, d, w, i int32
	var x, j, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, k, Q, R, S, T, U, l, g, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _ = B, V, X, Z
	e = 0
	n = m.G0
	b = n - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	Fn2376(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 220
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 216
	if r == 8 {
		goto d
	}
	h = 0
e:
	t = Fn9566(m, q, h, 8556841, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	d = f - 16
	Fn2376(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = f - 8
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c = f - 12
	B = Fn2395(m, b+152, z, A, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < E {
		goto g
	}
	Fn23202(m, b+84, b+152)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[32])) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < I {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn23207(m, b+20, K, b+84, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[32])) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < O {
		goto i
	}
	k = Fn2396(m, b+20, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[32])) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < S {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if U&64 != 0 {
		goto k
	}
	l = 262
l:
	g = l
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	V = Fn26714(m, b+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	X = Fn26714(m, b+84)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	Z = Fn26714(m, b+152)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 224
		return
	}
a:
	return
d:
	h = l0 + 16
	goto e
f:
	j = 0
	Fn11878(m, j, 8587731, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, d, 8758272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn2384(m, d, 8643557)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
i:
	Fn2384(m, d, 8642813)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 2
	goto c
j:
	Fn2384(m, d, 9165414)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = 2
	goto c
k:
	l = 6
	goto l
}
func Fn2615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, e, f, g, q, i, r, s, t, h, d, u, v, w int32
	var x, j, y, c, k, z, l, A, n, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	o = m.G0
	b = o - 80
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e == 8 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(e != 8)
	i = g - q
	if e != 8 {
		h = g
		goto d
	}
	if i < 3 {
		h = g
		goto d
	}
	Fn11872(m, 8192, 8948101, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = t
d:
	d = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d | 8
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d | 12
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 68
	u = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	v = Fn9566(m, h, f, 8711442, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn2376(m, j-16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if c == 0 {
		goto g
	}
	switch i - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn22895(m, c, Q, R, S, T, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
a:
	return
e:
	f = l0 + 16
	goto f
g:
	k = 0
	Fn11878(m, k, 8622578, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn22894(m, c, J, K, L, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
j:
	Fn11881(m, 8517421, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn22893(m, c, E, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 24 <= uint32(l) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn22892(m, c, l, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A == 8 {
		goto m
	}
	n = 2
n:
	Fn9538(m, n, 8890048, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	n = 1
	goto n
}
func Fn3484(m *base.Module, l0 int32) {
	a := m.M
	var h, c, n, b, d, e, i, f, o, p, j, k, g, l, q, r int32
	var s, t, u int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	b = c - 1
	d = n + c<<2 - 4
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 2 {
		goto a
	}
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch k - 89 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto h
	case 8:
		goto i
	case 12:
		goto j
	case 89:
		goto k
	case 90, 95, 97:
		goto l
	case 91, 96:
		goto m
	case 92:
		goto n
	case 100:
		goto o
	default:
	}
	switch k - 31 {
	case 0:
		goto p
	default:
	case 4:
		goto q
	case 10:
		goto r
	}
h:
	if b != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
c:
	return
a:
	b = b - 1
	d = d - 4
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto s
	}
	f = e
t:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 2 {
		j = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	return
s:
	f = i
	goto t
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if u == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2618
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	return
i:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, uint32(q+r*(l-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	return
m:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	return
}
func Fn3497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, s, t, ae, H, f, u, v, g, b, af, ag, ah, ai, h, aj int32
	var ak, al, am, an, ao, w, x, I, i, J, K, L, y, z, N, A int32
	var O, l, n, d, B, P, Q, e, ap, aq, ar, as, at, au, o, R int32
	var C, S, av, aw, ax, ay, T, U, V, W, c, p, X, q, r, Y int32
	var j, Z, k, D, E, aa, ab, ac, az, ad, aA, F, aB, aC int32
	_ = aB
	G = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == G {
		F = s
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	H = t - 1
	f = H
	u = ae + t<<2 - 4
	v = H
	g = G
g:
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if b != 25540088 {
		goto h
	}
	j = f
	Z = g
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Z) < 3 {
		F = k
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(j) < uint32(D) {
		goto j
	}
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aA
d:
	aB = Fn2956(m, F, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto l
	}
	return
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af != ag {
		q = f
		r = g
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah != ai {
		q = f
		r = g
		goto e
	}
	h = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj != ak {
		c = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if al != am {
		c = h
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if an != ao {
		c = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	x = 0
	I = base.B2i32(w != x)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = base.B2i32(i != x)
	if i == x {
		l = J
		n = I
		goto c
	}
	if w == 0 {
		l = J
		n = I
		goto c
	}
	K = i
	L = w
m:
	y = *(*int32)(unsafe.Add(a, uint32(L)+68))
	z = 0
	N = base.B2i32(y != z)
	A = *(*int32)(unsafe.Add(a, uint32(K)+68))
	O = base.B2i32(A != z)
	if A == z {
		l = O
		n = N
		goto c
	}
	if y != 0 {
		K = A
		L = y
		goto m
	}
	l = O
	n = N
c:
	if l != 0 {
		c = h
		goto a
	}
	if n != 0 {
		c = h
		goto a
	}
	if i == 0 {
		p = 1
		goto f
	}
	d = i
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	P = 0
	Q = base.B2i32(B != P)
	if B == P {
		c = Q
		goto a
	}
	e = B
o:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ap != aq {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != as {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+56))
	au = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if at != au {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+60))
	R = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if C == R {
		U = base.B2i32(o == R)
		goto p
	}
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if S != av {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = Fn28009(m, aw, ax, S)
	a = m.M
	if ay == 0 {
		T = 1
		goto q
	}
b:
	T = 0
q:
	U = T
p:
	if U != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if V != 0 {
		e = V
		goto o
	}
	p = 0
f:
	if p != 0 {
		goto s
	}
	X = f
t:
	q = X
	r = p + g
e:
	Y = v - 1
	if Y != -1 {
		f = q
		u = u - 4
		v = Y
		g = r
		goto g
	}
	j = q
	Z = r
	goto i
a:
	p = c
	goto f
u:
	c = Q
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if W != 0 {
		d = W
		goto n
	}
	goto u
s:
	X = v
	goto t
j:
	E = j + 1
	if uint32(E) < uint32(D) {
		goto v
	}
	ad = j
w:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	goto k
v:
	aa = (D - E) << 2
	if aa != 0 {
		goto x
	}
y:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = az - 1
	goto w
x:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = 2
	base.MemoryCopy(m, ab+j<<(uint(ac)%32), ab+E<<(uint(ac)%32), aa)
	goto y
l:
	return
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, c, s, h, b, R, d, e, S, T, U, V, F, W, i, j int32
	var G, H, I, J, K, L, t, X, Y, N, O, k, Z, l, n, o int32
	var p int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(f-g) < uint32(l1) {
		goto f
	}
	if l1 == 0 {
		o = g
		p = f
		goto b
	}
	C = g
	D = f
g:
	r = l0
	E = l1
	c = C
	s = D
h:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b&-8 == 40 {
		goto i
	}
	if 160 <= uint32(b) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
d:
	l = c + 1
	n = s
e:
	if h != 0 {
		r = r + 4
		E = h
		c = l
		s = n
		goto h
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = f - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto k
	}
	y = l1
l:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = g
		p = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (g - Q) - A
	D = B + z
	goto g
k:
	y = x
	goto l
c:
	return
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	goto d
j:
	d = 22730512
	e = 3
m:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if b == U {
		goto p
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if b == V {
		k = e
		goto a
	}
	F = e + 4
	if F != 99 {
		d = d + 8
		e = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2871, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto q
	}
	K = h
r:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - Y) - N
	n = O + L
	goto e
a:
	Z = k - 96
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Z)
	goto d
p:
	k = e - 1
	goto a
o:
	k = e - 2
	goto a
n:
	k = e - 3
	goto a
q:
	K = J
	goto r
}
func Fn3901(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, e, f, av, aw, ax, b, ay int32
	_ = aw
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = -1
	switch i - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		b = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = m.T0[f].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	b = e
a:
	ay = m.G0
	m.G0 = ay + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&63)+uint32(_consts[35]))))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ac, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 0 {
		b = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&63)+uint32(_consts[35]))))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, ah, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak < 0 {
		b = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d&63)+uint32(_consts[35]))))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, am, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap < 0 {
		b = c
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, 45, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at < 0 {
		b = c
		goto a
	}
	goto c
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>14)&63)+uint32(_consts[35]))))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G < 0 {
		b = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>8)&63)+uint32(_consts[35]))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, I, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L < 0 {
		b = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&63)+uint32(_consts[35]))))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R < 0 {
		b = c
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d<<4&48)+uint32(_consts[35]))))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, T, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W < 0 {
		b = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, 45, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if 0 <= aa {
		goto c
	}
	b = c
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&63)+uint32(_consts[35]))))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, j, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&63)+uint32(_consts[35]))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, p, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d<<2&60)+uint32(_consts[35]))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, u, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x < 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 45, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto c
	}
	b = c
	goto a
b:
	return 0
}
func Fn3951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, q, r, s, g, t, u, v, d, e, w, x, y, z int32
	var A, B, C, c, h, D, E, F, i, G, H, I, J, K, L, N int32
	var O, P, Q, j, R, S, T, U, V, k, W, X, Y, Z, aa, l int32
	var ab, ac, ad, ae, af, n, ag, ah, ai, aj, ak, o int32
	f = 0
	p = m.G0
	b = p - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	if r == 8 {
		goto d
	}
	g = f
e:
	t = Fn9566(m, q, g, 9288624, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(i)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+64))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, G, H, I, 0, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4099(m, Y, ad, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	if N != 0 {
		goto i
	}
	o = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
b:
	m.G0 = b + 112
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
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	o = 2
	goto j
}
func Fn4243(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, g, I, J, r, K, s, L, c, f, t, N, u, h, v, d int32
	var O, i, P, j, k, l, w, x, y, n, z, o, A, Q, b, R int32
	var S, T, B, U, V, p, C, D, e, W, E, X, F, Y, G, Z int32
	var q int32
	H = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if H != 0 {
		q = l0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	I = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if uint32(I) <= uint32(l0) {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto h
	}
	c = g
	f = r
i:
	t = c + 120
	N = *(*int32)(unsafe.Add(a, uint32(c)+120))
	u = c + N&f
	h = *(*int32)(unsafe.Add(a, uint32(u)+144))
	if h != 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b = *(*int32)(unsafe.Add(a, uint32(c)+132))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q-b) < uint32((R+28)&-8) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+124))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = T + B
	*(*int32)(unsafe.Add(a, uint32(b-4))) = h
	U = base.I32_div_s(b-t, int32(8))
	*(*int32)(unsafe.Add(a, uint32(u+144))) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V&512 | 342
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	C = p + B
	if C != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b + (p+28)&-8
	e = b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if W&32 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&32 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E | 32
	*(*int32)(unsafe.Add(a, uint32(e))) = X
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F&64 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Y - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if G != 0 {
		goto a
	}
	if F&128 != 0 {
		goto p
	}
	Fn9443(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
a:
	q = e
b:
	return q
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if uint32(l0) < uint32(J) {
		q = l0
		goto b
	}
	goto g
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = Fn11775(m, l0+16, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	c = L
	f = s
	goto i
j:
	v = h
r:
	d = t + v<<3
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != f {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != P {
		goto d
	}
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = d + 16
	l = l0 + 16
	w = i
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto t
	}
	o = x - y
e:
	if o == 0 {
		e = d
		goto o
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if A != 0 {
		v = A
		goto r
	}
	goto k
t:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto s
	}
	o = j
	goto e
l:
	Fn4144(m, 2, 8424216, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return l0
	}
q:
	return 0
m:
	D = 16
	base.MemoryCopy(m, b+D, l0+D, C)
	goto n
p:
	Fn28045(m, l0)
	a = m.M
	goto a
}
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e, w, h, g, n, x, i, y, z, c, o, A, B, p, q int32
	var j, C, D, E, F, G, H, I, J, K, L, d, N, r, O, s int32
	var P, Q, R, S, T, U, f, V, k, W, X, Y, t, Z, b int32
	var l, aa, u float64
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch w - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	f = Fn11650(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	k = Fn4404(m, l0, f, l2, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		b = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	t = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		b = k
		goto a
	}
	Fn9443(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = k
a:
	m.G0 = e + 16
	return b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn4404(m, l0, S, l2, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	b = T
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 0 {
		goto h
	}
	i = 0
	if g < i {
		b = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if y <= g {
		b = i
		goto a
	}
	Fn4373(m, h, e, g, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = e
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	c = R + 8
	goto i
h:
	n = 0
	if g < n {
		b = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b = base.B2i32(g < x)
	goto a
b:
	return 0
j:
	switch o - 3 {
	case 0:
		goto d
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	}
q:
	d = 0
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if N == 0 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		b = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = d
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = base.B2i32(L != 0)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if H == 3283 {
		goto r
	}
	I = Fn11669(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = I
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	d = base.B2i32(E != 0)
	goto c
d:
	d = 1
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1 < uint32(q) {
		goto d
	}
	j = 0
	if q == j {
		d = j
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if C == 48 {
		d = j
		goto c
	}
	goto d
l:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(l, l) != 0 {
		goto s
	}
	u = l
t:
	if base.F64_ne(u, float64(0)) != 0 {
		goto d
	}
	goto q
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(A != 0)
	goto c
s:
	Fn11645(m, 18)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	u = aa
	goto t
r:
	d = 1
	goto c
g:
	b = 0
	goto a
}
func Fn4433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, y, z, l, n, o, A, p, q, h, r, s, b, B, t, i int32
	var u, C, f, D, j, E, F, G, H, v, I, J, K, L, N, c int32
	var O, g, P, Q, d, R, S, e, T, w, U, V, x, W int32
	k = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 3
	o = l2 & n
	if o != n {
		goto e
	}
	h = 10
	r = k
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn9493(m, 2, s, (h+24)&56)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s<<1 + h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	t = 16
	i = l1 + t
	u = b + t
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+856))
	j = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if r != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 3 {
		goto h
	}
	K = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+17, i, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 39
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(N)
	c = K
b:
	O = 39
	*(*uint16)(unsafe.Add(a, uint32(c+u+1))) = uint16(O)
	g = c + 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != 1 {
		goto c
	}
	d = Fn9495(m, b, 1, g, 24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S & -513
	x = d
i:
	W = m.G0
	m.G0 = W + 32
	return x
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	p = base.B2i32(l2&536870912 == 0) & (A | int32(uint32(l2&1073741824)>>30))
	if p != 0 {
		goto j
	}
	q = 3
k:
	h = q
	r = p
	goto f
j:
	q = 4
	goto k
a:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+18, i, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 10062
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(H)
	c = F + 1
	goto b
h:
	I = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+24, i, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2844430402450973279
	c = I + 7
	goto b
c:
	e = Fn9490(m, g&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = c + 3
	if w != 0 {
		goto l
	}
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if U&64 == 0 {
		goto n
	}
o:
	x = e
	goto i
l:
	base.MemoryCopy(m, e+16, u, w)
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V - 1
	goto o
}
func Fn4702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, s, S, T, t, k, u, l int32
	var n, U, v, V, c, w, x, y, z, o, d, p, e, q, W, X int32
	var r, A, B, C, h, i, Y, Z, aa, D, f, ab, ac, ad, g, ae int32
	var af, E, ag, ah, ai, aj, F, ak, al, am, G, an, H, ao, ap, aq int32
	var I, ar, j, as, at, au, av, aw, ax, ay, az int32
	_ = ag
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if K != 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[41]))
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	if L|N&8 == 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	Q = Fn9565(m, P, 9289003, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if S == 47 {
		goto b
	}
	T = Fn28030(m, s, 9215678)
	a = m.M
	if T != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	if t != 0 {
		c = t
		goto d
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	if u == k {
		c = k
		goto d
	}
	l = u
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if v != 0 {
		l = v
		goto j
	}
	c = k
d:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) < 7 {
		goto b
	}
	x = c + 16
	y = 9215587
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if z != 0 {
		goto m
	}
	C = y
n:
	h = C
	i = 0
e:
	Y = Fn27873(m, i)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aa = Fn27873(m, Z)
	a = m.M
	if Y-aa != 0 {
		goto b
	}
	D = 0
	f = Fn4841(m, x, w, D, 2, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = Fn4839(m, ac, ad, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if af == 47 {
		goto o
	}
	E = 9032305
p:
	ag = Fn11852(m, b+32, 4096, E, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ai&64 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto f
	}
	Fn9443(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if al&64 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto g
	}
	Fn9443(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		goto q
	}
	I = 0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = Fn9267(m, ar, 8, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+64)))
	ax = aw | 16
	*(*uint16)(unsafe.Add(a, uint32(j)+64)) = uint16(ax)
c:
	m.G0 = b + 48
	return
b:
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ay].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
h:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if O&8 != 0 {
		goto b
	}
	goto i
a:
	return
t:
	V = *(*int32)(unsafe.Add(a, uint32(n)+104))
	c = V
	goto d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U != 1 {
		goto t
	}
	goto l
m:
	o = c + 17
	d = y
	p = 6
	e = z
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 0 {
		h = d
		i = e
		goto e
	}
	if p == 0 {
		h = d
		i = e
		goto e
	}
	if e != q {
		goto v
	}
w:
	r = 1
	A = d + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 0 {
		o = o + r
		d = A
		p = p - r
		e = B
		goto u
	}
	C = A
	goto n
v:
	W = Fn27873(m, e)
	a = m.M
	X = Fn27873(m, q)
	a = m.M
	if W != X {
		h = d
		i = e
		goto e
	}
	goto w
o:
	E = 9031915
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, _consts[47]))
	ap = Fn11511(m, H, 8435396, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = ap
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn4816(m *base.Module, l0 int32) {
	a := m.M
	var l, d, e, n, o, b, p, q, r, g, s, f, t, u, v, w int32
	var x, y, z, A, c, h, B, i, C, D, E, F, j, G, H, k int32
	var I, J, K, L int32
	var N int64
	_, _ = G, I
	l = m.G0
	d = l - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if f != 0 {
		goto h
	}
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if v&8 == 0 {
		goto j
	}
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if x&8 == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z&8 == 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if c != 0 {
		goto p
	}
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if D != 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j != 0 {
		goto t
	}
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if k != 0 {
		goto v
	}
w:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if K&1 != 0 {
		goto x
	}
	Fn9443(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
y:
	m.G0 = d + 16
	return
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if n&1 != 0 {
		goto z
	}
	Fn9443(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
z:
	Fn28045(m, e)
	a = m.M
	goto A
a:
	return
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if q&256 != 0 {
		goto B
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
B:
	Fn28045(m, b)
	a = m.M
	goto b
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if t&1 != 0 {
		goto C
	}
	Fn9443(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	goto i
C:
	Fn28045(m, f)
	a = m.M
	goto D
j:
	Fn11320(m, l0+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 8
	goto k
l:
	Fn11320(m, l0+124)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 8
	goto m
n:
	Fn11320(m, l0+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 8
	goto o
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto E
	}
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 0
	goto q
E:
	Fn28045(m, c)
	a = m.M
	goto c
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	N = *(*int64)(unsafe.Add(a, uint32(l0)+200))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	Fn11805(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto s
t:
	G = Fn9235(m, j, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto u
v:
	I = Fn9235(m, k, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto w
x:
	Fn28045(m, l0)
	a = m.M
	goto y
}
func Fn6491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, U, V, W, X, Y, t, y, z, A, Z, d, B, aa, ab int32
	var o, ac, ad, h, i, ae, C, af, ag, D, ah, ai, aj, u, ak, al int32
	var am, an, c, E, ao, v, j, ap, F, G, p, w, H, k, x, I int32
	var aq, ar, J, as, K, L, at, l, f, au, q, av, aw, ax, N, ay int32
	var az, aA, O, aB, n, g, aC, r, aD, aE, aF, P int32
	var Q, s, R, S, aG, T int64
	_, _ = am, az
	e = m.G0
	b = (e - 448) & -64
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 60
	V = Fn9565(m, U, 8496183, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if y == 10 {
		goto c
	}
	d = t
	B = y
d:
	if B&255 != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ac != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = Fn9490(m, h&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	C = i + 16
	if h != 0 {
		goto h
	}
i:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(h+C))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ag != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
l:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ak != 384 {
		goto m
	}
	c = b - -64
	E = u + 16
	base.MemoryCopy(m, c, E, int32(384))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	if Q != 0 {
		goto n
	}
o:
	L = 0
p:
	if L != 0 {
		goto q
	}
	O = b - -64
	base.MemoryCopy(m, E, O, int32(384))
	aB = m.G0
	n = aB - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	g = 0
r:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+g))) = uint8(r)
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+g+1))) = uint8(r)
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+g+2))) = uint8(r)
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aF+g+3))) = uint8(r)
	P = g + 4
	if 384 != P {
		g = P
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.G0 = e
	return
a:
	return
b:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn6481(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = e
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	A = z + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	d = A
	B = Z
	goto d
e:
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn9541(m, aa, 1, 8790041, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = e
	return
f:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ad) < 2 {
		u = o
		goto l
	}
	goto g
h:
	base.MemoryCopy(m, C, o+16, h)
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ah - 1
	goto k
m:
	al = *(*int32)(unsafe.Add(a, _consts[48]))
	am = Fn9987(m, al, 8737578, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = e
	return
n:
	v = c + 96
	j = c + 352
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	F = c - -64
	G = c + 72
	p = ao
	s = Q
	w = ap
s:
	H = v + w
	k = 256 - w
	R = base.I64_extend_i32_u(k)
	if uint64(s) <= uint64(R) {
		goto t
	}
	if k != 0 {
		goto u
	}
v:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + k
	S = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = S + 128
	aG = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = aG + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(S)))
	Fn27415(m, c, v)
	a = m.M
	J = 128
	base.MemoryCopy(m, v, c+224, J)
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	K = as - J
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	T = s - R
	if T != 0 {
		p = p + k
		s = T
		w = K
		goto s
	}
	goto o
t:
	x = base.I32_wrap_i64(s)
	if x != 0 {
		goto w
	}
x:
	I = c + 352
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + x
	L = 0
	goto p
w:
	base.MemoryCopy(m, H, p, x)
	goto x
u:
	base.MemoryCopy(m, H, p, k)
	goto v
q:
	at = m.G0
	l = at - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b - -64
	f = 0
y:
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(au+f))) = uint8(q)
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+f+1))) = uint8(q)
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+f+2))) = uint8(q)
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(ax+f+3))) = uint8(q)
	N = f + 4
	if 384 != N {
		f = N
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	az = Fn9987(m, ay, 8591181, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.G0 = e
	return
}
func Fn6517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, j, y, d int32
	var a8, z, A, B, C, a9, k, e, ba, c, D, bb, E, bc, F, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, G, l, H, I, J, K, L int32
	var n, o, p, N, O, P, Q, R, S, T, U, f, V, W, g, X int32
	var Y, h, Z, aa, i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, q, r, ay, az int32
	var aA, aB, aC, aD, aE, aF, s, t, aG, aH, aI, aJ, aK, aL, aM, u int32
	var v, aN, aO, aP, aQ, aR, aS, w, x, aT, aU, bn, bo, aV, bp, bq int32
	var br, bs, bt, bu int32
	var bv, bw int64
	_ = br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 72
	aY = Fn9565(m, aX, 8532183, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 != 24 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 != 32 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = j&-8 + 24
	if uint32(y) < uint32(j) {
		goto g
	}
	d = Fn9490(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = 16
	B = d + A
	C = B + j
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(z)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = m.G0
	c = ba - 32
	m.G0 = c
	D = 12
	bb = *(*int32)(unsafe.Add(a, uint32(k+D)))
	E = 8
	bc = *(*int32)(unsafe.Add(a, uint32(k+E)))
	F = 4
	bd = *(*int32)(unsafe.Add(a, uint32(k+F)))
	be = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+A)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+D)))
	bj = *(*int32)(unsafe.Add(a, uint32(e+E)))
	bk = *(*int32)(unsafe.Add(a, uint32(e+F)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	G = bl
	l = bm
	H = 857760878
	I = 1634760805
	J = 2036477234
	K = bb
	L = bd
	n = bi
	o = bj
	p = bk
	N = be
	O = bf
	P = bh
	Q = 1797285236
	R = bc
	S = bg
	T = 10
h:
	U = l + I
	f = 16
	V = base.I32_rotl(G^U, f)
	W = V + P
	g = 12
	X = base.I32_rotl(W^l, g)
	Y = X + U
	h = 8
	Z = base.I32_rotl(Y^V, h)
	aa = Z + W
	i = 7
	ab = base.I32_rotl(aa^X, i)
	ac = n + Q
	ad = base.I32_rotl(K^ac, f)
	ae = ad + N
	af = base.I32_rotl(ae^n, g)
	ag = af + ac
	ah = ab + ag
	ai = J + o
	aj = base.I32_rotl(R^ai, f)
	ak = aj + O
	al = base.I32_rotl(ak^o, g)
	am = al + ai
	an = base.I32_rotl(am^aj, h)
	ao = base.I32_rotl(ah^an, f)
	ap = H + p
	aq = base.I32_rotl(L^ap, f)
	ar = aq + S
	as = base.I32_rotl(ar^p, g)
	at = as + ap
	au = base.I32_rotl(at^aq, h)
	av = au + ar
	aw = ao + av
	ax = base.I32_rotl(aw^ab, g)
	q = ax + ah
	r = base.I32_rotl(q^ao, h)
	ay = r + aw
	az = base.I32_rotl(ad^ag, h)
	aA = az + ae
	aB = base.I32_rotl(aA^af, i)
	aC = aB + am
	aD = base.I32_rotl(aC^au, f)
	aE = aD + aa
	aF = base.I32_rotl(aE^aB, g)
	s = aF + aC
	t = base.I32_rotl(s^aD, h)
	aG = t + aE
	aH = ak + an
	aI = base.I32_rotl(aH^al, i)
	aJ = aI + at
	aK = base.I32_rotl(aJ^Z, f)
	aL = aK + aA
	aM = base.I32_rotl(aL^aI, g)
	u = aM + aJ
	v = base.I32_rotl(u^aK, h)
	aN = v + aL
	aO = base.I32_rotl(as^av, i)
	aP = aO + Y
	aQ = base.I32_rotl(aP^az, f)
	aR = aQ + aH
	aS = base.I32_rotl(aR^aO, g)
	w = aS + aP
	x = base.I32_rotl(w^aQ, h)
	aT = x + aR
	aU = T - 1
	if aU != 0 {
		G = v
		l = base.I32_rotl(ay^ax, i)
		H = u
		I = w
		J = s
		K = x
		L = t
		n = base.I32_rotl(aG^aF, i)
		o = base.I32_rotl(aN^aM, i)
		p = base.I32_rotl(aT^aS, i)
		N = aN
		O = aT
		P = aG
		Q = q
		R = r
		S = ay
		T = aU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c+28))) = x
	*(*int32)(unsafe.Add(a, uint32(c+24))) = r
	*(*int32)(unsafe.Add(a, uint32(c+20))) = t
	*(*int32)(unsafe.Add(a, uint32(c+16))) = v
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	bn = Fn27516(m, B, a9, bv, k+16, bw, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.G0 = c + 32
	if bn != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bt)
b:
	m.G0 = b + 80
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn11874(m, 1, 9232184, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn6481(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
e:
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn9541(m, a3, 2, 8749896, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn9541(m, a6, 3, 8748254, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
i:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&64 != 0 {
		goto c
	}
	if aV&128 != 0 {
		goto j
	}
	Fn9443(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[48]))
	br = Fn9987(m, bq, 8591181, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
j:
	Fn28045(m, d)
	a = m.M
	goto c
}
func Fn6557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, y, b, z, A, B, C, D, e, E, F, h, G, H, I, J int32
	var f, o, i, j, p, k, q, r, c, s, t, u, K, v, L, N int32
	var O, P, Q, g, d, R, l, w, x int32
	_ = O
	n = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	A = Fn9565(m, z, 8703352, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e <= 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(h) < uint32(e) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = m.G0
	f = J - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if uint32(e-1) < uint32(h) {
		goto f
	}
	v = -1
g:
	if v == 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	O = Fn9987(m, N, 8765129, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn6481(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn9541(m, E, 2, 9213396, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn9541(m, G, 1, 8774569, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = Fn9490(m, g&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if g != 0 {
		goto k
	}
l:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(x+l))) = uint8(w)
	goto b
f:
	o = h - 1
	i = I + o
	j = 0
	p = n
	k = n
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = 1
	s = int32(uint32((r^128-c)&((q-c)&(j-c)))>>8) & c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q | (0-s)&k
	t = p | s
	u = k + c
	if e != u {
		i = i - c
		j = j | r
		p = t
		k = u
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o - K
	v = t - 1
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 <= L {
		goto j
	}
	goto i
k:
	base.MemoryCopy(m, l, Q, g)
	goto l
}
func Fn6562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, d, v, w, x, y, z, j, l, n, o, A, e, p, B, C int32
	var i, D, E, f, g, F, q, G, H, r, I, J, K, h, L, N int32
	var O, P, Q, k, b, c, s, t int32
	var R, S, T, U, V, W, X, Y, Z, aa int64
	_ = O
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	w = Fn9565(m, v, 8389974, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if l == 10 {
		goto d
	}
	e = j
	p = l
e:
	if p&255 != 6 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g = Fn9490(m, f&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto i
	}
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if H != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 262
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	h = K
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L != 52 {
		goto n
	}
	Q = m.G0
	k = 48
	b = Q - k
	m.G0 = b
	c = h + 16
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	s = h + 52
	V = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	t = h + k
	Fn27520(m, b, b, t, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(s))) = aa
	m.G0 = b + k
b:
	m.G0 = d + 16
	return
a:
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn6481(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	o = n + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	e = o
	p = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn9541(m, B, 1, 8790041, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(E) < 2 {
		h = i
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, q, i+16, f)
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = I - 1
	goto l
n:
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	O = Fn9987(m, N, 8737578, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, X, b, z, Y, A, Z, aa, ab, ac, B, C, ad, D, ae, af int32
	var p, ag, ah, E, ai, aj, e, ak, al, am, an, ao, c, F, ap, aq int32
	var q, r, ar, G, s, H, i, j, as, I, at, au, J, t, K, u int32
	var h, av, k, aw, ax, L, ay, l, N, az, aA, aB, O, aC, P, aD int32
	var Q, R, n, aE, aF, S, v, w, d, T, U, aG, V, aH, aI, W int32
	var f, aJ, aK, aL, x, o, aM, g int32
	_ = ap
	y = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	if l0 == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if z == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = 0
	Fn10039(m, z, l1, Y, b+16, 1, l2, A, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn11668(m, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa == 0 {
		g = y
		goto b
	}
	if l3 == 0 {
		g = 1
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if B == 0 {
		goto d
	}
	if l2 == 0 {
		goto m
	}
	C = l2
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = 0
	Fn10039(m, B, l1, ad, b+16, 1, C, D, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if af != 0 {
		goto o
	}
	p = 25638056
p:
	ag = Fn11668(m, p)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = p
	o = ag
h:
	if x != b+16 {
		g = o
		goto b
	}
	Fn11805(m, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = o
b:
	m.G0 = b + 48
	return g
d:
	E = l1 - 56
	ai = Fn6640(m, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn6641(m, b+4, E, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az&4 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(aD|l)<<2)))
	if Q == -1 {
		v = N
		goto e
	}
	R = Q
t:
	n = R + P
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != l {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aF != 0 {
		goto i
	}
	w = n
j:
	d = w
c:
	if d == 0 {
		goto u
	}
	if l3 == 2 {
		goto v
	}
	if l0 == 0 {
		f = d
		goto f
	}
	if l3 == 0 {
		f = d
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if T == 0 {
		f = d
		goto f
	}
	if l2 == 0 {
		goto w
	}
	U = l2
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = 0
	Fn10039(m, T, l1, aG, b+16, 1, U, V, V)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aI != 0 {
		goto y
	}
	W = 25638056
z:
	f = W
f:
	if l3 != 0 {
		goto A
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	x = f
	o = base.B2i32(aL != 1)
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	C = b + 32
	goto n
o:
	p = b + 16
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn11879(m, an, l2, 3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = 0
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto B
	}
	q = F
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(r+(ar|q)<<2)))
	if G == -1 {
		goto D
	}
	s = G + r
	H = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if H == c {
		u = s
		goto k
	}
	i = s
	j = H
E:
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if as != q {
		goto g
	}
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != at {
		goto g
	}
	au = Fn28009(m, j+16, c+16, I)
	a = m.M
	if au == 0 {
		u = i
		goto k
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J == -1 {
		goto F
	}
	t = J + r
	K = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if K != c {
		i = t
		j = K
		goto E
	}
	u = t
k:
	h = u
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if av != 1 {
		d = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&64 != 0 {
		d = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		d = h
		goto c
	}
	Fn9443(m, k)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = h
	goto c
B:
	ap = Fn11774(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aq
	goto C
D:
	h = 0
	goto l
F:
	h = 0
	goto l
e:
	w = v
	goto j
s:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(aA) {
		goto G
	}
H:
	w = 0
	goto j
G:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aB + l<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aC != 0 {
		v = O
		goto e
	}
	goto H
I:
	v = N
	goto e
i:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != -1 {
		R = S
		goto t
	}
	goto I
u:
	g = 0
	goto b
v:
	g = 1
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	U = b + 32
	goto x
y:
	W = b + 16
	goto z
A:
	aJ = Fn11668(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = f
	o = aJ
	goto h
}
func Fn6651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, w, x, f, g, y, q, z, h, i, A, r, d, s, B int32
	var C, t, j, e, D, E, k, l, F, u, G, n, o, H, v, p int32
	var I, J int32
	_ = I
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w&4 != 0 {
		goto f
	}
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = z + b*24 + 8
	i = b
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A != 0 {
		d = i
		goto a
	}
	r = i + 1
	if c != r {
		h = h + 24
		i = r
		goto g
	}
h:
	d = c
a:
	s = Fn11282(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	t = 4
	j = C + s*12 + t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&t != 0 {
		goto i
	}
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
d:
	I = Fn6652(m, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	return
f:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = x + b<<4 + 8
	g = b
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		d = g
		goto a
	}
	q = g + 1
	if c != q {
		f = f + 16
		g = q
		goto k
	}
	goto h
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	goto d
e:
	p = e
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	o = G + 8
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H != 0 {
		p = n
		goto b
	}
	v = n + 1
	if e != v {
		n = v
		o = o + 24
		goto l
	}
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	l = E + 8
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F != 0 {
		p = k
		goto b
	}
	u = k + 1
	if e != u {
		k = u
		l = l + 16
		goto n
	}
	goto e
i:
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto d
}
func Fn6652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, d, ag, ah, ai, aj, ak, al, am, aZ, an, a0, a1, ao, x, ap int32
	var aq, a2, ar, g, s, h, a3, as, C, a4, D, E, a5, at, F, a6 int32
	var G, H, a7, au, y, av, a8, aw, ax, a9, i, ay, t, u, j, ba int32
	var az, bb, I, J, bc, aA, bd, K, L, be, aB, z, aC, k, A, bf int32
	var bg, bh, aD, bi, bj, e, f, bk, aE, bl, N, O, bm, aF, aG, bn int32
	var P, Q, bo, aH, l, bp, R, bq, br, aI, v, aJ, b, n, bs, aK int32
	var bt, S, T, bu, aL, bv, U, V, bw, aM, c, aN, bx, by, W, X int32
	var bz, aO, Y, Z, bA, aP, o, aQ, w, p, bB, aR, aa, bC, ab, ac int32
	var bD, aS, ad, bE, ae, af, bF, aT, B, aU, bG, aV, aW, bH, q, aX int32
	var r int32
	_ = bp
	aY = m.G0
	d = aY - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag&33554432 != 0 {
		goto o
	}
	al = l0
	am = ag
p:
	if am&16777216 != 0 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if aZ == 8 {
		goto i
	}
	r = -1
a:
	m.G0 = d + 16
	return r
o:
	ah = l0
q:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = ai - 56
	ak = *(*int32)(unsafe.Add(a, uint32(ai-32)))
	if ak&33554432 != 0 {
		ah = aj
		goto q
	}
	al = aj
	am = ak
	goto p
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if an == -1 {
		goto r
	}
	ao = an
s:
	x = 0
	ap = 12
	aq = d + 8
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	ar = 4
	g = a2 + ao*ap + ar
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = a3 & ar
	if as != 0 {
		goto t
	}
	F = 3
	if uint32(s) <= uint32(h) {
		i = F
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = h
	H = a6 + h*24 + 8
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a7 != 0 {
		y = G
		av = F
		goto j
	}
	au = G + 1
	if s != au {
		G = au
		H = H + 24
		goto u
	}
	i = F
b:
	ay = i
v:
	if ay != 1 {
		r = x
		goto a
	}
w:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = ba & 4
	if az != 0 {
		goto x
	}
	if uint32(u) <= uint32(j) {
		k = t
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = j
	L = bd + j*24 + 8
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if be != 0 {
		z = K
		goto k
	}
	aB = K + 1
	if u != aB {
		K = aB
		L = L + 24
		goto y
	}
	k = t
c:
	A = k
z:
	if A == 0 {
		goto l
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bf != 12 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if bh == 0 {
		goto A
	}
l:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bi == 0 {
		r = x
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if bj != 0 {
		r = x
		goto a
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = bk & 4
	if aE == 0 {
		goto B
	}
	aG = 3
	if uint32(e) <= uint32(f) {
		v = aG
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = f
	Q = bn + f<<4 + 8
C:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bo != 0 {
		l = P
		goto h
	}
	aH = P + 1
	if e != aH {
		P = aH
		Q = Q + 16
		goto C
	}
	v = aG
g:
	aJ = v
D:
	if aJ == 3 {
		goto E
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = bs & 4
	if aK != 0 {
		goto F
	}
	if uint32(b) <= uint32(n) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = n
	V = bv + n*24 + 8
G:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bw != 0 {
		c = U
		goto m
	}
	aM = U + 1
	if b != aM {
		U = aM
		V = V + 24
		goto G
	}
d:
	aQ = d + 8
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = bB & 4
	if aR != 0 {
		goto H
	}
	ad = 3
	if uint32(w) <= uint32(p) {
		q = ad
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = p
	af = bE + p*24 + 8
I:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bF != 0 {
		B = ae
		aU = ad
		goto n
	}
	aT = ae + 1
	if w != aT {
		ae = aT
		af = af + 24
		goto I
	}
	q = ad
e:
	aX = q
J:
	if aX == 1 {
		goto w
	}
	r = x
	goto a
r:
	Fn6651(m, l1, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ao = a1
		goto s
	}
	return 0
j:
	if uint32(s) <= uint32(y) {
		i = av
		goto b
	}
	if as != 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = a8 + y*24
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ax != 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9
M:
	i = 2
	goto b
t:
	C = 3
	if uint32(s) <= uint32(h) {
		i = C
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = h
	E = a4 + h<<4 + 8
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 != 0 {
		y = D
		av = C
		goto j
	}
	at = D + 1
	if s != at {
		D = at
		E = E + 16
		goto N
	}
	i = C
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(aq))) = y
	goto M
L:
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = ax
	ay = 1
	goto v
k:
	if uint32(u) <= uint32(z) {
		k = t
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az != 0 {
		goto O
	}
	k = aC + z*24
	goto c
x:
	if uint32(u) <= uint32(j) {
		k = t
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = j
	J = bb + j<<4 + 8
P:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bc != 0 {
		z = I
		goto k
	}
	aA = I + 1
	if u != aA {
		I = aA
		J = J + 16
		goto P
	}
	k = t
	goto c
O:
	A = aC + z<<4
	goto z
h:
	bp = base.B2i32(uint32(e) <= uint32(l))
	if uint32(e) <= uint32(l) {
		goto Q
	}
	R = 2
R:
	if aE != 0 {
		v = R
		goto g
	}
	if uint32(e) <= uint32(l) {
		v = R
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq+l*24)+20))
	if br != 0 {
		goto S
	}
	aI = 2
T:
	v = aI
	goto g
B:
	if uint32(e) <= uint32(f) {
		l = f
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = f
	O = bl + f*24 + 8
U:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bm != 0 {
		l = N
		goto h
	}
	aF = N + 1
	if e != aF {
		N = aF
		O = O + 24
		goto U
	}
	aJ = 3
	goto D
Q:
	R = 3
	goto R
S:
	aI = 1
	goto T
E:
	r = -1
	goto a
m:
	if uint32(b) <= uint32(c) {
		goto d
	}
	aN = b - 1
	if aK != 0 {
		goto V
	}
	if c == aN {
		o = b
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = by + c*24 + 32
	Z = c + 1
W:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bA == 0 {
		goto X
	}
	o = Z
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto d
F:
	if uint32(b) <= uint32(n) {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = n
	T = bt + n<<4 + 8
Y:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bu != 0 {
		c = S
		goto m
	}
	aL = S + 1
	if b != aL {
		S = aL
		T = T + 16
		goto Y
	}
	goto d
Z:
	W = bx + c<<4 + 24
	X = c + 1
aa:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bz == 0 {
		goto ab
	}
	o = X
	goto f
V:
	if c == aN {
		o = b
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	goto Z
ab:
	aO = X + 1
	if aO != b {
		W = W + 16
		X = aO
		goto aa
	}
	o = b
	goto f
X:
	aP = Z + 1
	if aP != b {
		Y = Y + 24
		Z = aP
		goto W
	}
	o = b
	goto f
n:
	if uint32(w) <= uint32(B) {
		q = aU
		goto e
	}
	if aR != 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = bG + B*24
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if aW != 0 {
		goto ad
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
ae:
	q = 2
	goto e
H:
	aa = 3
	if uint32(w) <= uint32(p) {
		q = aa
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = p
	ac = bC + p<<4 + 8
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bD != 0 {
		B = ab
		aU = aa
		goto n
	}
	aS = ab + 1
	if w != aS {
		ab = aS
		ac = ac + 16
		goto af
	}
	q = aa
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	goto ae
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aW
	aX = 1
	goto J
}
func Fn6675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, f, am, an, ao, g, h, ap, aq, ar, E, as, F, at, G int32
	var H, p, au, av, I, v, i, j, w, J, aw, ax, ay, K, az, L int32
	var aA, N, O, q, aB, aC, P, x, k, l, y, Q, aD, aE, aF, R int32
	var aG, S, aH, T, U, r, aI, aJ, V, z, n, o, A, W, aK, aL int32
	var aM, X, aN, Y, aO, Z, aa, s, aP, aQ, ab, B, c, aR, aS, aT int32
	var aU, aV, aW, ac, ad, aX, ae, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, d, a9, ba, bb, bc, bd, e, be, af, bf, C, D, ag, ah int32
	var ai, t, aj, u, ak, bg, bh, bi, bj int32
	_, _, _, _ = aV, a1, bc, bi
	al = m.G0
	b = al - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	an = Fn9565(m, am, 8745616, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap&4 != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(at|h)<<2)))
	if G == -1 {
		v = h
		goto d
	}
	H = G
t:
	p = H + F
	au = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if au != h {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if av != 0 {
		goto i
	}
	i = p
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = 1
	J = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aw&4 != 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(aA|w)<<2)))
	if N == -1 {
		x = J
		goto e
	}
	O = N
v:
	q = O + L
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != w {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aC != 0 {
		goto k
	}
	k = q
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = 2
	Q = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aD&4 != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S+(aH|y)<<2)))
	if T == -1 {
		z = Q
		goto f
	}
	U = T
x:
	r = U + S
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aI != y {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aJ != 0 {
		goto m
	}
	n = r
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = 3
	W = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aK&4 != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+(aO|A)<<2)))
	if Z == -1 {
		B = W
		goto g
	}
	aa = Z
z:
	s = aa + Y
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aP != A {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aQ != 0 {
		goto o
	}
	c = s
p:
	if i == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aR != 4 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS != 7 {
		goto c
	}
	if c == 0 {
		goto q
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aT - 1 {
	case 0, 5:
		goto q
	default:
	}
c:
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	aV = Fn9987(m, aU, 8998159, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	i = v
	goto j
s:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(h) < uint32(aq) {
		goto A
	}
B:
	i = 0
	goto j
A:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = ar + 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if as != 0 {
		v = E
		goto d
	}
	goto B
C:
	v = h
	goto d
i:
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if I != -1 {
		H = I
		goto t
	}
	goto C
e:
	k = x
	goto l
u:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(w) < uint32(ax) {
		goto D
	}
E:
	k = 0
	goto l
D:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	K = ay + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if az != 0 {
		x = K
		goto e
	}
	goto E
F:
	x = J
	goto e
k:
	P = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if P != -1 {
		O = P
		goto v
	}
	goto F
f:
	n = z
	goto n
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(y) < uint32(aE) {
		goto G
	}
H:
	n = 0
	goto n
G:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	R = aF + 32
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aG != 0 {
		z = R
		goto f
	}
	goto H
I:
	z = Q
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if V != -1 {
		U = V
		goto x
	}
	goto I
g:
	c = B
	goto p
y:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(A) < uint32(aL) {
		goto J
	}
K:
	c = 0
	goto p
J:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	X = aM + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aN != 0 {
		B = X
		goto g
	}
	goto K
L:
	B = W
	goto g
o:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ab != -1 {
		aa = ab
		goto z
	}
	goto L
q:
	ac = f - 56
	ad = f - 32
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX&-16842752 | ae&16842751
	if ae&16777216 != 0 {
		goto M
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if 2 <= uint32((aZ-7)&255) {
		goto N
	}
	Fn6655(m, l0+16, ac, k, 0, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9573(m, f, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a6 != 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a7 != 6 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Fn10044(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	if d == e {
		goto r
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if be&1 != 0 {
		goto Q
	}
	ai = d
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(t == e)
	if t == e {
		u = aj
		goto h
	}
	if t != 0 {
		ai = t
		goto R
	}
	u = aj
h:
	ak = u
S:
	if ak != 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	bi = Fn10008(m, bh, 0, 8585957, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
M:
	Fn11805(m, ac)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-48))) = 0
	goto O
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[52]))
	a1 = Fn9987(m, a0, 8490356, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
P:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[50]))
	bc = Fn10008(m, bb, 0, 8500892, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(f-4))) = d
	goto b
Q:
	af = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if af == 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+288))
	C = bf
	D = af - 1
U:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(ag == e)
	if ag == e {
		u = ah
		goto h
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto U
	}
	u = ah
	goto h
T:
	ak = 0
	goto S
}
func Fn6723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, N, b, h, O, P, Q, p, i, z, R, S, q, T, A, r int32
	var s, t, U, j, B, C, D, E, c, V, f, W, F, X, Y, d int32
	var u, Z, g, e, v, k, G, H, l, I, w, aa, J, ab, x, ac int32
	var n, o, ad, ae, K, af, ag, L int32
	y = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	P = Fn9565(m, O, 8496133, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto d
	}
	p = h - 4152
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(h-4148)))
	if S != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if q == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T != 23127440 {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	r = b + 28
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if s == A {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if t == 0 {
		goto e
	}
	if r == 0 {
		D = t
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+60))
	B = U
	C = t
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	D = C
i:
	E = D
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto l
	}
	f = Fn9490(m, c&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = f + 16
	if c != 0 {
		goto m
	}
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	g = Y
	e = f
	v = 22
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = base.B2i32(k != 0) & base.B2i32(uint32(k) < uint32(G))
	if H != 0 {
		goto o
	}
	l = g + 16
p:
	if H != 0 {
		goto q
	}
	I = 0
r:
	w = G + I
	if v&64 != 0 {
		n = w
		o = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		n = w
		o = l
		goto c
	}
	Fn9443(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = w
	o = l
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = Fn7859(m, o, n, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ag&64 != 0 {
		goto s
	}
	L = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
d:
	m.G0 = b + 32
	return
a:
	return
h:
	z = 0
	Fn11878(m, z, 8895340, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
g:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = ac
	o = x + 16
	goto c
b:
	d = *(*int32)(unsafe.Add(a, uint32(h-4160)))
	if d == 0 {
		x = i
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		g = i
		e = d
		v = u
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	g = i
	e = d
	v = u
	goto f
e:
	j = 0
	if r == j {
		E = j
		goto k
	}
	B = j
	C = j
	goto j
l:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	x = V
	goto g
m:
	base.MemoryCopy(m, F, E, c)
	goto n
o:
	l = g + k + 17
	goto p
q:
	I = k ^ -1
	goto r
s:
	L = 6
	goto t
}
func Fn6970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, g, i, j, k, x, y, l, z, n, A, B, C int32
	var D, f, E, F, G, H, d, e, I, c, J, K, h, L, N, O int32
	var P, Q, o, R, p, S, q, T, r, U, s, V, t, W, X int32
	var Y int64
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = g - 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g-84)))
	l = *(*int32)(unsafe.Add(a, uint32(j+y*40)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g-76))))
	if B&8 != 0 {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D == 6 {
		goto l
	}
	G = Fn11655(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
f:
	e = Fn6965(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 == 0 {
		goto m
	}
n:
	h = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = Fn11788(m, e+h, L, d+h, N, c+h, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	p = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto o
	}
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	r = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto p
	}
	Fn9443(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	if s&128 != 0 {
		goto q
	}
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn11805(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
e:
	m.G0 = b + 16
	return
g:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
a:
	return
h:
	k = 0
	Fn11878(m, k, 8923822, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
i:
	m.T0[n].(func(*base.Module, int32, int32))(m, l, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
	goto e
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		d = f
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	d = f
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	goto n
o:
	Fn28045(m, d)
	a = m.M
	goto b
p:
	Fn28045(m, e)
	a = m.M
	goto c
q:
	Fn28045(m, c)
	a = m.M
	goto d
}
func Fn6991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, u, b, v, j, w, k, x, l, y, z, A, B, C int32
	var D, n, o, E, e, F, G, f, H, I, g, J, K, p, L, N int32
	var d, q, O, P, h, i, Q, r, R int32
	var S, T, U int64
	s = m.G0
	c = s - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if v == -1 {
		goto e
	}
	k = b - 80
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 48
	return
d:
	Fn9528(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return
e:
	j = 0
	Fn11878(m, j, 8923822, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(b-84)))
	A = *(*int32)(unsafe.Add(a, uint32(b-88)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	S = *(*int64)(unsafe.Add(a, uint32(b-72)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	D = *(*int32)(unsafe.Add(a, uint32(b-120)))
	T = *(*int64)(unsafe.Add(a, uint32(b-116)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	n = b - 40
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if E&4 == 0 {
		g = o
		goto c
	}
	e = Fn9474(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, e, G, int32(156))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		g = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
	g = e
c:
	J = *(*int32)(unsafe.Add(a, uint32(b-28)))
	K = *(*int32)(unsafe.Add(a, uint32(b-32)))
	p = 0
	Fn10039(m, g, J, K, l1, 3, c, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch N {
	case 0:
		goto i
	default:
		goto a
	case 10:
		goto j
	}
f:
	l = b + -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		goto h
	}
	goto g
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q - 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if r&65280 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	Fn9486(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, c, C, D, k, l, n, d, E, F, o, p, G, H, e int32
	var I, q, J, K, L, f, g, N, O, r, s, t, h, P, Q, u int32
	var v, R, S, T, U, V, W, X, i, w, x, y, Y, Z, aa, ab int32
	var j, z, A int32
	_, _ = G, R
	B = m.G0
	b = B - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto d
	}
	k = 262
e:
	l = c
	n = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto h
	}
	o = 262
i:
	p = o
j:
	*(*int32)(unsafe.Add(a, _consts[53])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, _consts[54])) = b + 16
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	G = Fn10037(m, 25554256, 25554304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e&254 != 2 {
		y = e
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if I == 0 {
		goto k
	}
	f = e
l:
	if f&255 != 2 {
		y = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		goto n
	}
	r = 262
o:
	s = g
	t = r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&64 != 0 {
		goto r
	}
	u = 262
s:
	v = u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	R = Fn10037(m, 25554256, 25554304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 4 {
		goto u
	}
	V = Fn11642(m, b, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = V
v:
	if 0 <= i {
		goto w
	}
	w = 1
x:
	if i != 0 {
		goto y
	}
	x = 0
z:
	A = x
A:
	m.G0 = b + 48
	return A
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = C
	n = 4
	goto f
d:
	k = 6
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	p = 4
	goto j
h:
	o = 6
	goto i
a:
	return 0
b:
	if y&255 == 4 {
		goto B
	}
	Z = Fn11642(m, b, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = Z
C:
	z = 0
	A = base.B2i32(z < j) - base.B2i32(j < z)
	goto A
k:
	q = 0
	Fn8929(m, q, 8192, 8633501, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	f = L
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = N
	t = 4
	goto p
n:
	r = 6
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	v = 4
	goto t
r:
	u = 6
	goto s
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	i = U
	goto v
w:
	w = -1
	goto x
y:
	x = w
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Y
	goto C
}
func Fn7351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, ab, c, ac, A, ad, d, ae, B, C, af, D, e, E, ag, ah int32
	var b, f, ai, F, G, aj, H, g, I, ak, al, q, r, J, am, an int32
	var s, t, ao, K, u, L, h, i, ap, N, aq, ar, O, v, P, w int32
	var x, j, as, at, y, au, av, Q, aw, ax, R, S, T, U, V, ay int32
	var az, aA, aB, aC, aD, aE, z, W, aF, aG, aH, aI, aJ, X, aK, Y int32
	var Z, aa, k, l, n, o, aL int32
	_, _, _, _ = am, av, aG, aI
	p = 0
	ab = m.G0
	c = ab - 32
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 2 {
		goto k
	}
	d = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		e = D
		goto e
	}
	b = 0
m:
	f = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai != 6 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		g = H
		goto f
	}
	q = 0
o:
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto q
	}
	s = J
r:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = *(*int32)(unsafe.Add(a, uint32(t+(ao|s)<<2)))
	if K == -1 {
		goto s
	}
	u = K + t
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L == b {
		w = u
		goto g
	}
	h = u
	i = L
t:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ap != s {
		goto d
	}
	if i == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != aq {
		goto d
	}
	ar = Fn28009(m, i+16, b+16, N)
	a = m.M
	if ar == 0 {
		w = h
		goto g
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O == -1 {
		goto u
	}
	v = O + t
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P != b {
		h = v
		i = P
		goto t
	}
	w = v
g:
	x = w
h:
	if x == 0 {
		goto v
	}
	j = q + 16
	as = Fn8912(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto w
	}
	y = b + 16
	au = Fn27815(m, y, j)
	a = m.M
	if au == 0 {
		goto x
	}
	aC = Fn7440(m, y, j, 1024, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto y
	}
	aE = m.G0
	z = aE - 16
	m.G0 = z
	W = Fn27799(m, y, z+12, 25711556, 25711560, 1)
	a = m.M
	if W == -1 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, _consts[58]))
	aG = Fn27795(m, W, aF)
	a = m.M
A:
	m.G0 = z + 16
i:
	aH = *(*int32)(unsafe.Add(a, _consts[57]))
	aI = Fn11316(m, aH, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
b:
	m.G0 = c + 32
	return
c:
	Fn9530(m, o, n, 0, l, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	A = 2
	Fn9529(m, A, A)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		k = p
		l = p
		n = p
		o = 1
		goto c
	}
a:
	return
j:
	k = Z
	l = 16
	n = aa
	o = 9
	goto c
e:
	E = 16
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = Fn28022(m, e+E)
	a = m.M
	if ag == ah {
		b = e
		goto m
	}
	k = d
	l = E
	n = 1
	o = 9
	goto c
l:
	B = 1
	C = Fn9547(m, d, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C != 0 {
		e = C
		goto e
	}
	Z = d
	aa = B
	goto j
f:
	I = 16
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = Fn28022(m, g+I)
	a = m.M
	if ak == al {
		q = g
		goto o
	}
	k = f
	l = I
	n = 2
	o = 9
	goto c
n:
	F = 2
	G = Fn9547(m, f, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if G == 0 {
		Z = f
		aa = F
		goto j
	}
	g = G
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	am = Fn11774(m, b)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = an
	goto r
s:
	x = 0
	goto h
u:
	x = 0
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	X = 2
	Fn8929(m, 0, X, 9285248, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Y = X
	goto B
x:
	av = 25494704
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = 63
	*(*int32)(unsafe.Add(a, _consts[59])) = Q & 511
	aw = Fn12076(m, j, (Q^-1)&438)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != -1 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	if S == 0 {
		goto C
	}
	U = S
D:
	if uint32(R) <= 76 {
		goto E
	}
	V = 0
F:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[62]))))
	az = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aA = Fn27883(m, ay+24459168, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	Fn8929(m, 0, 2, 8580673, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
C:
	T = 25711880
	*(*int32)(unsafe.Add(a, _consts[61])) = T
	U = T
	goto D
E:
	V = R
	goto F
z:
	*(*int32)(unsafe.Add(a, _consts[60])) = 44
	goto A
}
func Fn7785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, F, d, G, n, H, o, I, J, f, K, L, N, O, p, q int32
	var r, s, t, u, v, w, P, g, h, i, j, Q, k, R, S, c int32
	var x, y, l, z, A, B, T, U, V, C, W, b, X, Y, Z, aa int32
	var D, ab, ac, E int32
	e = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto g
	}
	o = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 9 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if p != 0 {
		goto j
	}
	q = 9
k:
	if p != 0 {
		goto l
	}
	r = 14
m:
	g = q
	h = o
	i = r
	j = 1
d:
	Fn9530(m, g, j, 0, i, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	Fn9213(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = m.G0
	c = S - 80
	m.G0 = c
	x = 12
	y = 0
	base.MemoryFill(m, c+x, y, int32(68))
	l = d + x
	if l != 0 {
		goto n
	}
	z = y
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(z)
	if k != 0 {
		goto p
	}
	A = 5
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = Fn9243(m, s, 7, 0, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	C = B
s:
	m.G0 = c + 80
	Fn9216(m, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	k = base.B2i32(w != 0)
	goto c
w:
	k = 0
	goto c
g:
	n = 2
	Fn9529(m, n, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		g = 1
		h = e
		i = e
		j = 0
		goto d
	}
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		k = 1
		goto c
	}
	u = 2
	if t == u {
		goto w
	}
	v = l0 - -64
	w = Fn9550(m, v, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w != 2 {
		goto v
	}
	g = 9
	h = v
	i = u
	j = 2
	goto d
h:
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L == N {
		goto e
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	q = 1
	goto k
l:
	r = 0
	goto m
n:
	z = 2
	goto o
p:
	A = 6
	goto q
r:
	if l != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	C = V
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X != 0 {
		goto A
	}
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != 0 {
		goto z
	}
	goto u
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac&64 != 0 {
		goto D
	}
	E = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
A:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y != 0 {
		goto C
	}
	goto B
D:
	E = 6
	goto E
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, F, b, d, G, u, H, I, v, w, J, K, g, k, l, e int32
	var L, x, N, O, y, z, P, Q, h, n, o, f, R, A, S, T int32
	var B, U, V, p, q, r, W, i, j, C, D, E, X, s, t, Y int32
	var Z int32
	c = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch G - 6 {
	case 0:
		g = l1
		k = d
		l = c
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if u&65280 != 0 {
		goto h
	}
i:
	v = b + 32
	w = Fn9559(m, v, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w != 0 {
		g = v
		k = w
		l = c
		goto b
	}
	Fn9535(m, 1, 26, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	C = b + 32
	D = l2
	E = l3
j:
	Fn11805(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = D
	t = E
k:
	if b+16 == s {
		goto l
	}
m:
	if t == b {
		goto n
	}
e:
	m.G0 = b + 48
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch L - 6 {
	case 0:
		h = l2
		n = e
		o = c
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	if x&65280 != 0 {
		goto p
	}
q:
	y = b + 16
	z = Fn9559(m, y, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z != 0 {
		h = y
		n = z
		o = c
		goto c
	}
	Fn9535(m, 2, 26, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = b + 16
	j = l3
f:
	if g != b+32 {
		s = i
		t = j
		goto k
	}
	C = g
	D = i
	E = j
	goto j
g:
	g = l1
	k = 0
	l = d
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	goto i
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch R - 6 {
	case 0:
		p = l3
		q = f
		r = c
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if A&65280 != 0 {
		goto s
	}
t:
	B = Fn9559(m, b, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		r = 0
		goto d
	}
	Fn9535(m, 3, 26, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = h
	j = b
	goto f
o:
	h = l2
	n = 0
	o = e
	goto c
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto q
d:
	Fn7915(m, l0, l, k, o, n, r, q, 0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = h
	j = p
	goto f
r:
	p = l3
	q = 0
	r = f
	goto d
s:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	goto t
l:
	Fn11805(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
n:
	Fn11805(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, E, c, l, F, n, G, j, H, I, o, p, J, q, r, s int32
	var t, K, k, f, b, L, u, v, w, x, y, z, N, A, O, d int32
	var B, P, Q, R, g, S, T, e, U, C, V, W, h, X, D int32
	i = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != l {
		goto e
	}
	j = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto f
	}
	o = 1
	p = Fn9547(m, j, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		k = p
		goto c
	}
	q = j
	r = 9
	s = o
	t = 4
g:
	Fn9530(m, r, s, 0, t, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = Fn9490(m, f&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if f != 0 {
		goto i
	}
	d = i
j:
	B = b + 16
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(B+d))) = uint8(P)
	if uint32(f) <= uint32(d) {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&64 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 1 {
		goto d
	}
	g = Fn9495(m, b, 1, d, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T & -513
	h = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X&64 != 0 {
		goto l
	}
	D = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto h
e:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		q = i
		r = l
		s = i
		t = 0
		goto g
	}
a:
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	k = I
	goto c
i:
	u = 16
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	v = Fn7548(m, 0, k+u, f, c+12, c+8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = 63
	if 255 < uint32(v) {
		goto o
	}
	z = v
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == -1 {
		goto q
	}
	A = z
r:
	*(*uint8)(unsafe.Add(a, uint32(w+(b+u)))) = uint8(A)
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(O) < uint32(f) {
		goto n
	}
	d = x
	goto j
o:
	z = y
	goto p
q:
	A = y
	goto r
k:
	h = b
	goto b
d:
	e = Fn9490(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = d + 1
	if C != 0 {
		goto s
	}
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		h = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W - 1
	h = e
	goto b
s:
	base.MemoryCopy(m, e+16, B, C)
	goto t
l:
	D = 6
	goto m
}
func Fn7980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, W, c, X, k, Y, e, A, Z, aa, q, ab, B, ac, C, l int32
	var D, r, ad, f, ae, E, af, s, ag, ah, g, d, F, G, ai, n int32
	var aj, H, t, I, u, J, v, K, L, N, h, b, ak, O, P, Q int32
	var al, R, am, o, an, ao, ap, aq, ar, w, as, at, S, T, p, x int32
	var au, i, av, U, aw, y, ax, ay, j, az, V int32
	z = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn9500(m, l0+16, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	e = 1000
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if A != 0 {
		goto j
	}
	q = Fn28044(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = q
	if q != 0 {
		B = q
		goto e
	}
	Fn9443(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	V = -1
k:
	m.G0 = c + 32
	return V
a:
	return 0
e:
	Fn11260(m, B, 0, 6341, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 9227519
	l = c + 12
	if k != 0 {
		r = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		r = D
		goto f
	}
	g = 0
b:
	if g != 0 {
		goto l
	}
m:
	Fn9443(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = z
	goto k
h:
	e = 864
	goto i
j:
	Fn11320(m, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	B = aa
	goto e
f:
	ad = Fn28029(m, r, C)
	a = m.M
	f = ad + r
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae == 0 {
		goto n
	}
	af = Fn28017(m, f, C)
	a = m.M
	s = af + f
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	g = f
	goto b
n:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	g = E
	goto b
o:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	g = f
	goto b
l:
	d = g
p:
	F = 61
	G = Fn28014(m, d, F)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == F {
		goto q
	}
	n = 0
r:
	if n == 0 {
		goto c
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aj)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H != 0 {
		goto s
	}
	L = d
t:
	N = n + 1
	h = L - d
	b = Fn9441(m, h&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	O = b + 16
	if h != 0 {
		goto u
	}
v:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	al = Fn28022(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	R = Fn11291(m, Q, b, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	o = al + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if an&128 != 0 {
		goto w
	}
	aq = Fn9490(m, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = aq
x:
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	if o == 0 {
		goto g
	}
	base.MemoryCopy(m, w, N, o)
g:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	S = at - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto c
	}
	Fn28045(m, b)
	a = m.M
c:
	T = 9227519
	p = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != 0 {
		goto y
	}
	j = 0
d:
	if j != 0 {
		d = j
		goto p
	}
	goto m
q:
	n = G
	goto r
s:
	t = d
	I = H
z:
	u = I & 255
	if uint32(u-65) < 26 {
		goto A
	}
	J = u
B:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(J)
	v = t + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K != 0 {
		t = v
		I = K
		goto z
	}
	L = v
	goto t
A:
	J = u | 32
	goto B
u:
	base.MemoryCopy(m, O, d, h)
	goto v
w:
	ao = Fn9441(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = ao
	goto x
y:
	au = Fn28029(m, x, T)
	a = m.M
	i = au + x
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if av == 0 {
		goto C
	}
	aw = Fn28017(m, i, T)
	a = m.M
	y = aw + i
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ax != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j = i
	goto d
C:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	j = U
	goto d
D:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	j = i
	goto d
}
func Fn8081(m *base.Module, l0 int32) {
	a := m.M
	var b, i, x, j, y, c, k, z, l, A, d, n, B, o, C, e int32
	var p, D, q, E, f, r, F, s, G, g, t, H, u, I, h, v int32
	var J, w, K, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 != 0 {
		goto k
	}
	Fn9443(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	if p&128 != 0 {
		goto l
	}
	Fn9443(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	s = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	if r&128 != 0 {
		goto m
	}
	Fn9443(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	u = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	if t&128 != 0 {
		goto n
	}
	Fn9443(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v&64 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	w = J - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto h
	}
	if v&128 != 0 {
		goto o
	}
	Fn9443(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	Fn9443(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
i:
	Fn28045(m, b)
	a = m.M
	goto b
a:
	return
j:
	Fn28045(m, c)
	a = m.M
	goto c
k:
	Fn28045(m, d)
	a = m.M
	goto d
l:
	Fn28045(m, e)
	a = m.M
	goto e
m:
	Fn28045(m, f)
	a = m.M
	goto f
n:
	Fn28045(m, g)
	a = m.M
	goto g
o:
	Fn28045(m, h)
	a = m.M
	Fn9443(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
}
func Fn8119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, d, g, h, e, ab, z, ac, o, p, A, B, C, i, D, j int32
	var E, k, f, ad, F, ae, q, r, G, H, I, l, J, n, K, af int32
	var L, N, ag, ah, b, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var c, at, O, au, P, av, aw, ax, ay, az, aA, aB, aC, Q, s, aD int32
	var R, t, u, v, S, T, U, w, V, x, y, W, aE, X, aF, Y int32
	var aG, Z, aH int32
	_, _ = ao, aB
	aa = m.G0
	d = aa - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h == e {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ab&1 != 0 {
		goto j
	}
	C = h
k:
	i = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(i == e)
	if i == e {
		j = D
		goto d
	}
	if i != 0 {
		C = i
		goto k
	}
	j = D
d:
	E = j
l:
	if E != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k == f {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ad&1 != 0 {
		goto m
	}
	I = k
n:
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(l == f)
	if l == f {
		n = J
		goto e
	}
	if l != 0 {
		I = l
		goto n
	}
	n = J
e:
	K = n
o:
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 32
	return
c:
	af = *(*int32)(unsafe.Add(a, uint32(g-4)))
	L = 2
	N = base.B2i32(l3 == L)
	ag = *(*int32)(unsafe.Add(a, uint32(g-8)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	b = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, L, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	c = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 2, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	if c != b {
		goto r
	}
s:
	y = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W&64 != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aE - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto f
	}
	if W&128 != 0 {
		goto t
	}
	Fn9443(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto b
	}
	if Y&128 != 0 {
		goto u
	}
	Fn9443(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if z == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = ac
	p = z - 1
w:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(A == e)
	if A == e {
		j = B
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	j = B
	goto d
v:
	E = 0
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+288))
	q = ae
	r = F - 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = base.B2i32(G == f)
	if G == f {
		n = H
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto y
	}
	n = H
	goto e
x:
	K = 0
	goto o
a:
	return
p:
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
	if aj != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	ao = Fn10008(m, an, 0, 8757965, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
z:
	Fn9518(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O&64 != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	if O&128 != 0 {
		goto A
	}
	Fn9443(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, _consts[66]))
	if aw != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	aB = Fn10008(m, aA, 0, 8757965, d+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
A:
	Fn28045(m, b)
	a = m.M
	goto g
B:
	Fn9518(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
r:
	Q = 2
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != aD {
		y = Q
		goto h
	}
	R = 16
	t = 0
	if s == t {
		x = t
		goto i
	}
	u = b + R
	v = c + R
	S = s
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if T == U {
		goto D
	}
	x = T - U
i:
	if x != 0 {
		y = Q
		goto h
	}
	goto s
D:
	w = 1
	V = S - w
	if V != 0 {
		u = u + w
		v = v + w
		S = V
		goto C
	}
	x = t
	goto i
t:
	Fn28045(m, b)
	a = m.M
	goto f
u:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, g, o, e, h, p, q, D, i, E, F, f, r, j int32
	var s, t, G, k, H, I, J, K, L, N, u, v, d, O, l, P int32
	var Q, R, S, w, x, n, T, U, V, W, X, Y, Z, aa, ab, y int32
	var ac, ad, c, z, ae, A int32
	_, _ = U, Y
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9357320
e:
	Fn3559(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = 0
	O = m.G0
	l = O - 32
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch P {
	case 0, 5:
		c = d
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 7 {
		c = d
		goto b
	}
	if v != 0 {
		goto h
	}
	w = 0
i:
	if w == 0 {
		goto j
	}
	n = Fn3562(m, 25634244, l0, 0, u, v, 13, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 25634232 {
		c = n
		goto b
	}
	U = 25634252
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	W = Fn2991(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = W
	Y = 25634256
	Z = *(*int32)(unsafe.Add(a, _consts[70]))
	aa = Fn3544(m, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aa
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	if y == 0 {
		c = n
		goto b
	}
	ac = Fn3537(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = ac
	c = n
b:
	m.G0 = l + 32
	z = 0
	if c == z {
		A = z
		goto k
	}
	Fn8197(m, l2, 8448339)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	A = -1
k:
	m.G0 = b + 32
	return A
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < 0 {
		goto m
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(F)
	f = g
	r = b + 31
n:
	j = r - 1
	s = 10
	t = base.I32_div_u_s(f, s)
	G = f - t*s | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(G)
	if 9 < uint32(f) {
		f = t
		r = j
		goto n
	}
	k = j
o:
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	I = Fn28022(m, k)
	a = m.M
	J = Fn2996(m, b+8, H, k, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	Fn9518(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
m:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(o)
	e = o - g
	h = b + 30
p:
	p = 10
	q = base.I32_div_u_s(e, p)
	D = e - q*p | 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	i = h - 1
	if 9 < uint32(e) {
		e = q
		h = i
		goto p
	}
	E = 45
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
	k = i
	goto o
a:
	return 0
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R == 0 {
		c = d
		goto b
	}
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q != 0 {
		goto c
	}
	c = d
	goto b
h:
	w = u
	goto i
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(x)
	c = d
	goto b
}
func Fn8519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, E, F, j, b, G, H, r, I, s, f, k, g int32
	var l, J, n, o, K, L, N, h, O, p, d, P, Q, t, u, R int32
	var v, e, w, q, i, x int32
	var y, z, A int64
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	D = Fn9565(m, C, 8713330, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(F-32)))
	if j != 0 {
		goto g
	}
h:
	Fn11882(m, 8491047, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	return
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if H == 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 4 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		goto l
	}
	l = g & (f ^ -1)
m:
	if l != g {
		goto n
	}
o:
	i = 0
d:
	if i != 0 {
		goto p
	}
	x = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto c
g:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b != 0 {
		goto i
	}
	goto h
j:
	r = 0
	Fn11878(m, r, 8917025, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
k:
	k = b + 8
	if k != 0 {
		goto r
	}
s:
	i = -1
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 18
	goto s
l:
	l = g | f
	goto m
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if J&2 != 0 {
		goto t
	}
	if s == 0 {
		goto a
	}
	if f&2 == 0 {
		goto a
	}
	if g&2 != 0 {
		goto a
	}
	o = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if K == o {
		goto u
	}
v:
	h = 1
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if y != 0 {
		goto w
	}
	w = h
x:
	if w == 0 {
		goto a
	}
	q = b + 8
	if q != 0 {
		goto y
	}
z:
	i = -1
	goto d
t:
	n = b + 8
	if n != 0 {
		goto A
	}
B:
	i = -1
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25
	goto B
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	goto o
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if L&8 == 0 {
		h = o
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if N&4 != 0 {
		h = o
		goto f
	}
	goto v
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = h
	d = O + 12
	z = y
C:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if Q != 0 {
		goto D
	}
	t = 1
	if P&t != 0 {
		e = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if u == 0 {
		e = p
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R != 0 {
		goto E
	}
	v = p
F:
	e = v
e:
	A = z - 1
	if A != 0 {
		p = e
		d = d + 16
		z = A
		goto C
	}
	w = e
	goto x
D:
	e = 1
	goto e
E:
	v = 1
	goto F
y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 15
	goto z
p:
	x = 2
	goto q
}
func Fn8557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, c, h, A, B, S, i, C, p, f, q, g, r, T, U int32
	var s, D, E, F, j, k, V, W, X, G, H, l, t, n, u, b int32
	var Y, Z, aa, ab, ac, I, J, v, ad, K, ae, af, ag, ah, ai, aj int32
	var L, w, ak, al, N, x, am, an, O, ao, ap, P, o, aq, d int32
	var y, z, ar, Q int64
	_, _ = ag, ak
	R = m.G0
	e = R - 4176
	m.G0 = e
	c = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	A = 35
	B = Fn28014(m, h, A)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if S == A {
		goto e
	}
	i = 0
f:
	if i == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if C != 0 {
		goto g
	}
	F = h
h:
	j = F
	k = 0
c:
	V = Fn27873(m, k)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = Fn27873(m, W)
	a = m.M
	G = Fn28022(m, i)
	a = m.M
	if G == 0 {
		d = c
		goto a
	}
	if V-X != 0 {
		goto i
	}
	H = 6
j:
	l = h + H
	t = Fn28022(m, l)
	a = m.M
	if 4095 < uint32(t) {
		d = c
		goto a
	}
	n = t - G
	if n != 0 {
		goto k
	}
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e+16+n))) = uint8(u)
	b = Fn7859(m, l, n, u, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn8912(m, e+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto m
	}
	J = 16
	v = Fn27663(m, e+J, J, e+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if v != 0 {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&64 != 0 {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		d = c
		goto a
	}
	o = c
d:
	Fn9443(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	d = o
a:
	m.G0 = e + 4176
	return d
e:
	i = B
	goto f
g:
	p = 9215611
	f = h
	q = 5
	g = C
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r == 0 {
		j = f
		k = g
		goto c
	}
	if q == 0 {
		j = f
		k = g
		goto c
	}
	if g != r {
		goto p
	}
q:
	s = 1
	D = f + s
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		p = p + s
		f = D
		q = q - s
		g = E
		goto o
	}
	F = D
	goto h
p:
	T = Fn27873(m, g)
	a = m.M
	U = Fn27873(m, r)
	a = m.M
	if T != U {
		j = f
		k = g
		goto c
	}
	goto q
i:
	H = 0
	goto j
k:
	base.MemoryCopy(m, e+16, l, n)
	goto l
b:
	return 0
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		d = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == 0 {
		o = c
		goto d
	}
	d = c
	goto a
n:
	base.MemoryFill(m, l1, int32(0), int32(144))
	K = 1
	ae = Fn27730(m, v, i+K, K, e+4112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn27593(m, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ae != 0 {
		goto r
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+t-1))))
	y = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = y
	z = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = z
	ar = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	ak = base.B2i32(w == 47)
	if w == 47 {
		goto s
	}
	Q = ar
t:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w == 47 {
		goto u
	}
	N = 32768
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = al | N
	x = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 != 0 {
		d = x
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	O = an - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		o = x
		goto d
	}
	d = x
	goto a
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai&64 != 0 {
		d = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	L = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L == 0 {
		o = c
		goto d
	}
	d = c
	goto a
s:
	Q = 0
	goto t
u:
	N = 16384
	goto v
}
func Fn8689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, p, g, q, d, r, s, h, t, u, v, w, x, y, b int32
	var i, z, e, A, B, C, D, E, F, G, j, H, I, J, K, L int32
	var N, O, k, P, Q, R, S, T, l, U, V, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, ag, ah, f, ai int32
	var aj, ak, al int64
	_ = J
	c = l1
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	d = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 1, g<<2+12, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
c:
	f = 0
d:
	ai = m.G0
	m.G0 = ai + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	h = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 1, g<<2+864, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c)
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	x = m.T0[w].(func(*base.Module) int32)(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	i = b + 132
	Fn8608(m, i, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b + 720
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	e = b + 88
	Fn8605(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+860)) = uint8(c)
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	F = m.T0[E].(func(*base.Module) int32)(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = al
	j = b + 692
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25492048
	H = *(*int32)(unsafe.Add(a, uint32(b)+856))
	I = *(*int32)(unsafe.Add(a, uint32(H)+164))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn8833(m, b+780, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+780))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l0 != 0 {
		goto h
	}
	k = 25492436
i:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, N, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(b)+780))
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l0 != 0 {
		goto j
	}
	l = 25492436
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aa = *(*int32)(unsafe.Add(a, _consts[80]))
	n = m.T0[aa].(func(*base.Module) int32)(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	f = d
	goto d
g:
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	goto d
h:
	k = l0
	goto i
j:
	l = l0
	goto k
b:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.T0[ag].(func(*base.Module, int32))(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, e, b, I, i, c, x, J, K, L, N, O, h, d, j, P int32
	var y, Q, z, R, f, A, B, C, S, k, l, n, T, U, V, o int32
	var p, q, r, s, t, u, D, W, X, E, F, Y, Z, G int32
	var v, w, H, aa float64
	g = 0
	v = float64(0)
	e = m.G0
	b = e + -64
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = -2
	if l2 == g {
		h = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(x) <= 250 {
		goto h
	}
	switch x - 251 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if uint32(l2) < 9 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 9
	O = *(*int32)(unsafe.Add(a, uint32(c)+1))
	h = O
a:
	d = h
b:
	if d == 0 {
		goto l
	}
	if l2 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(d) <= uint32(l2+(I-P)) {
		goto e
	}
	y = 0
	Fn8929(m, y, 2, 8485545, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
d:
	m.G0 = b - -64
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(u-1) <= 5 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e+-12))) = o
	*(*int32)(unsafe.Add(a, uint32(e+-16))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	F = Fn11854(m, 0, 8430226, e+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	Z = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if Z&64 != 0 {
		goto n
	}
	G = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = J
	goto b
k:
	if uint32(l2) < 4 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 4
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	d = L | N<<16
	goto b
j:
	if uint32(l2) < 3 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 3
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	d = K
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	d = -1
	goto b
l:
	j = 0
	o = j
	p = j
	q = j
	H = v
	r = g
	s = g
	t = j
	goto f
e:
	if uint32(d) <= 3 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(d) < 7 {
		goto q
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(d) < 11 {
		w = v
		k = C
		l = B
		n = A
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+7))
	w = base.F64_convert_i32_u(S)
	k = C
	l = B
	n = A
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	V = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + d
	o = n
	p = k
	q = T
	H = w
	r = U
	s = V
	t = l
	goto f
c:
	return
p:
	z = 0
	Fn8929(m, z, 2, 8814598, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
q:
	w = v
	k = g
	l = g
	n = g
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(e+-40))) = u
	*(*int32)(unsafe.Add(a, uint32(e+-44))) = o
	*(*int32)(unsafe.Add(a, uint32(e+-48))) = t
	aa = Fn27915(m, float64(10), base.F64_convert_i32_u(6-u))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+-36))) = base.I32_trunc_sat_f64_u(base.F64_div(H, aa))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	D = Fn11854(m, 0, 8430362, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if X&64 != 0 {
		goto r
	}
	E = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	goto d
r:
	E = 6
	goto s
n:
	G = 6
	goto o
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, W, X, Y, Z, aa, e, w, x, y, ab, ac, ad, ae int32
	var af, z, A, B, ag, ah, ai, aj, C, D, E, F, ak, al, am, G int32
	var an, f, j, g, ao, ap, k, l, d, H, n, I, o, J, p, K int32
	var L, N, q, aq, O, r, P, Q, h, ar, c, s, R, as, t, S int32
	var at, u, au, T, av, v, aw, i int32
	U = m.G0
	b = U - 592
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(V)+40))
	m.T0[W].(func(*base.Module, int32))(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto i
	}
j:
	u = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if T == u {
		i = u
		goto c
	}
	m.T0[T].(func(*base.Module, int32))(m, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = u
c:
	m.G0 = b + 592
	return i
a:
	return 0
d:
	m.T0[v].(func(*base.Module, int32))(m, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 1
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	w = aa
	x = 0
k:
	y = e + w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(y+88))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l1, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 1 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if A != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D + e
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	ak = *(*int32)(unsafe.Add(a, uint32(F*12)+uint32(_consts[82])))
	if ak != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn8929(m, 0, 2, 8518797, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if G != 0 {
		v = G
		goto d
	}
e:
	i = 1
	goto c
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < j {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < j {
		goto g
	}
	if j != 45 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if 245 < uint32((ao-58)&255) {
		goto g
	}
f:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(E+4))) = uint8(ap)
	t = D
h:
	S = x + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(S) < uint32(at) {
		e = e + 96
		w = t
		x = S
		goto k
	}
	goto j
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if z != 0 {
		v = z
		goto d
	}
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+556))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, B, A, b+545, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if C == 0 {
		goto e
	}
	v = C
	goto d
g:
	k = f + 16
	l = b + 4
	d = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = base.B2i32(H == 45)
	I = k + n
	o = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(g)) != 0 {
		c = d
		goto b
	}
	J = g - n
	if 10 < J {
		c = d
		goto b
	}
	if base.B2i32(J == 10)&base.B2i32(51 <= o) != 0 {
		c = d
		goto b
	}
	p = o - 48
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if H == 45 {
		goto o
	}
	K = 1
p:
	if g != K {
		goto q
	}
	h = p
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 45 {
		goto s
	}
	if h < 0 {
		c = d
		goto b
	}
t:
	c = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = s + e
	*(*uint8)(unsafe.Add(a, uint32(R+4))) = uint8(c)
	if c == 0 {
		t = s
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = as
	t = s
	goto h
o:
	K = 2
	goto p
q:
	L = n ^ -1 + g
	N = p
	q = I + 1
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = (aq - 48) & 255
	if 9 < uint32(O) {
		c = d
		goto b
	}
	r = N*10 + O
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	P = 1
	Q = L - P
	if Q != 0 {
		L = Q
		N = r
		q = q + P
		goto u
	}
	h = r
	goto r
s:
	if h-1 < 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - h
	goto t
}
func Fn8806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, w, x, y, i, d, z, f, A, b, B int32
	var C, D, g, E, j, h, F, k, G, H, I, J, K, c, l, n int32
	var L, N, O, o, P, Q, R, p, S, T, U, V, W, e, X int32
	var Y, Z, aa, ab int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+856))
	t = *(*int32)(unsafe.Add(a, uint32(s)+164))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	w = *(*int32)(unsafe.Add(a, uint32(l1)+696))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1+692, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	f = z<<2 + 648
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
f:
	Fn8608(m, b+52, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	D = *(*int32)(unsafe.Add(a, _consts[83]))
	g = m.T0[D].(func(*base.Module) int32)(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6998
	h = i << 2
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, k, int32(0), h)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l0, H, b+24, base.B2i32(l2 != 0))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ab
	e = l0
b:
	X = m.G0
	m.G0 = X + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	base.MemoryFill(m, b, int32(0), f)
	goto f
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6997
	goto c
h:
	if c != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	T = *(*int32)(unsafe.Add(a, uint32(p)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32, int32, int32, int32))(m, p, 2008, 9210829, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 0
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+572))
	if l != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	P = *(*int32)(unsafe.Add(a, uint32(o)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[Q].(func(*base.Module, int32))(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	L = *(*int32)(unsafe.Add(a, uint32(n)+556))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, n, l, c+565, c+52)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn8853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, k, c, b, i, t, u, v, l, f, w, x, y, j, z int32
	var A, B, C, D, n, E, F, G, H, I, d, J, o, K, L, N int32
	var p, O, P, q, g, Q, R, S, T, h, U, V, W, r int32
	var X, Y, Z, aa int64
	s = m.G0
	e = s - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, c, b, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if l != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[86]))
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 13 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(f)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = X + 1
b:
	if b == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 13 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y + 1
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+52))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, k, e+11, 1, b, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
f:
	if h != 0 {
		r = h
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
i:
	m.G0 = e + 16
	return r
a:
	return 0
k:
	n = j + 5
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(E) < uint32(n) {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = I
m:
	if d == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(J)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	p = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, k, d, j+1, b, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == P {
		h = p
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if q != 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	if g == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 49 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(g)+400))
	*(*int64)(unsafe.Add(a, uint32(g)+400)) = Z + 1
d:
	if b == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 49 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa + 1
e:
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = p
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != 0 {
		goto k
	}
	goto h
l:
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto m
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, d+5, K, o)
	goto o
}
func Fn8893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, h, i, y, z, A, b, B, C, D, c, p, q, j, E int32
	var F, r, k, G, H, s, I, J, l, t, n, u, f, g, v, K int32
	var L, N, O, o, P, w, Q, R, e int32
	x = m.G0
	d = x - 32
	m.G0 = d
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = Fn8877(m, l1, i, y, z, A, l0+692, b, B, 11)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		e = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		o = 1925
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(p)
	if c == 1 {
		o = 1930
		goto d
	}
	q = 255
	if p&q == q {
		goto f
	}
	if c == 9 {
		goto e
	}
	if 11 < uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn11872(m, 2, 8432966, d+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = h
a:
	m.G0 = d + 32
	return e
b:
	return 0
g:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R
	e = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	Fn8929(m, 0, 2, 9230117, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	w = 0
	Fn8929(m, w, 2, 8907922, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = h
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+552)) = 2000
	j = 0
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(l1)+545)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+549)) = uint8(F)
	r = l1 + 32
	k = c - 1
	if uint32(k) < 3 {
		g = j
		goto c
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+552)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if H != 35 {
		goto h
	}
	if uint32(k) < 8 {
		g = j
		goto c
	}
	s = l1 + 545
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	l = b + 9
i:
	t = 0
	n = b + 1 - l + k
	if n == t {
		g = t
		goto c
	}
	u = 512
	if u <= n {
		goto j
	}
	f = n
k:
	if f == 0 {
		g = f
		goto c
	}
	base.MemoryCopy(m, r, l, f)
	g = f
c:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(v)
	e = j
	goto a
h:
	l = b + 3
	goto i
j:
	f = u
	goto k
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+7)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = O
	if uint32(c) < 10 {
		goto l
	}
	if 12 <= uint32(c) {
		goto g
	}
	o = 1963
	goto d
l:
	e = 0
	goto a
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, w, b, x, y, z, n, o, p, q, A, B, C, D, r, c int32
	var E, F, G, s, h, d, H, I, J, i, K, L, N, t, O, u int32
	var j, P, k, Q, R, S, T, U, V, f, g, W, X, v, Y, e int32
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x - 1 {
	case 0:
		goto d
	default:
	case 5:
		goto e
	}
c:
	r = 0
	c = Fn9498(m, 1, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9632(m, l0, r, r, b+12, c, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn8929(m, 8704738, 2, 8580673, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		e = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		e = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		e = f
		goto b
	}
	Fn9443(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 16
	return e
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		goto c
	}
	p = Fn11258(m, 25635924, n+16, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, q+16, A, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto b
d:
	y = Fn9002(m, 23126928, 22, 7147, l1, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto b
	}
a:
	return 0
f:
	s = 1
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9498(m, s, 44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2&-61456 | s
	if l1 != 0 {
		goto j
	}
	i = 16384
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	K = Fn9490(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 25639048 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	f = d
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	goto i
j:
	i = (l1 + 4095) & -4096
	goto k
l:
	t = Fn9474(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, t, u, int32(156))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto m
n:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	goto q
}
func Fn9032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, x, c, d, y, z, g, e, f, j, A, B, C, k int32
	var l, D, E, n, F, G, H, I, J, o, p, K, L, q, N, O int32
	var P, Q, r, R, S, T, s, U, V, W, X, t, Y, Z, aa, u int32
	var v, ab, ac, ad, ae, af, w, ag, ah int32
	b = Fn28022(m, l1)
	a = m.M
	h = 61
	i = Fn28014(m, l1, h)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == h {
		goto c
	}
	c = 0
d:
	if c != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = Fn9497(m, W, b+X+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if b != 0 {
		goto f
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aa + b
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + v
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(ab+u))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = 49
	*(*uint8)(unsafe.Add(a, uint32(ad+ae))) = uint8(af)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 10
	*(*uint8)(unsafe.Add(a, uint32(w+ag+v))) = uint8(ah)
	return
c:
	c = i
	goto d
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) != 0 {
		goto b
	}
	switch d - 34 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto h
	default:
	}
	if d == 0 {
		goto b
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = c + 1
	e = g + (l1 ^ -1)
	f = l1 + b - g
	j = Fn9497(m, y, z+(e+f)+5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if e != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = C + e
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + l
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 61
	*(*uint8)(unsafe.Add(a, uint32(D+k))) = uint8(E)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + l
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 34
	*(*uint8)(unsafe.Add(a, uint32(n+F))) = uint8(G)
	if f != 0 {
		goto k
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = J + f
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + p
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 34
	*(*uint8)(unsafe.Add(a, uint32(K+o))) = uint8(L)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q + p
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(O)
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn9497(m, P, b+Q+2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if b != 0 {
		goto m
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = T + b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 10
	*(*uint8)(unsafe.Add(a, uint32(U+s))) = uint8(V)
	return
a:
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, j+B, l1, e)
	goto j
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, H+I, g, f)
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r+S, l1, b)
	goto n
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, t+Z, l1, b)
	goto g
}
func Fn9060(m *base.Module, l0 int32) {
	a := m.M
	var S, c, n, y, o, b, z, A, B, T, d, p, C, D, q, e int32
	var h, U, E, V, W, X, Y, k, i, Z, F, r, aa, s, g, G int32
	var t, H, u, I, v, J, K, L, w, ab, N, x, O, P, l, ac int32
	var f, ad, ae, af, ag, j, ah, ai, aj, ak, Q, al, R int32
	_ = ae
	S = m.G0
	c = S - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if n == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y == 0 {
		goto e
	}
	o = n
	b = y
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 61
	B = Fn28014(m, b, A)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if T == A {
		goto h
	}
	d = 0
i:
	if d == 0 {
		goto a
	}
	if b == d {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto j
	}
k:
	q = d + 1
	e = Fn28022(m, q)
	a = m.M
	if 2 <= uint32(e) {
		goto l
	}
	if e == 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[91])))
	k = Y
f:
	i = d - b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z&64 != 0 {
		goto n
	}
	F = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	r = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 57 < r {
		goto d
	}
	if r <= 47 {
		goto p
	}
q:
	s = c + 12
	g = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(G == 45)
	H = b + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		f = g
		goto b
	}
	I = i - t
	if 10 < I {
		f = g
		goto b
	}
	if base.B2i32(I == 10)&base.B2i32(51 <= u) != 0 {
		f = g
		goto b
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if G == 45 {
		goto r
	}
	J = 1
s:
	if i != J {
		goto t
	}
	l = v
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac == 45 {
		goto v
	}
	if l < 0 {
		f = g
		goto b
	}
w:
	f = 1
b:
	if f == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = Fn11310(m, z, ad, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
a:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R != 0 {
		o = o + 4
		b = R
		goto g
	}
e:
	m.G0 = c + 32
	return
h:
	d = B
	goto i
j:
	p = b
x:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch C - 32 {
	case 0, 14:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto y
	default:
	}
	if C == 91 {
		goto a
	}
y:
	D = p + 1
	if D != d {
		p = D
		goto x
	}
	goto k
l:
	h = Fn9493(m, e, 1, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if e != 0 {
		goto z
	}
A:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(V)
	k = h
	goto f
c:
	return
z:
	base.MemoryCopy(m, E, q, e)
	goto A
m:
	W = *(*int32)(unsafe.Add(a, _consts[92]))
	k = W
	goto f
n:
	F = 6
	goto o
d:
	ag = *(*int32)(unsafe.Add(a, _consts[93]))
	j = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, b, i, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	Fn11294(m, z, j, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = ak - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto a
p:
	if r != 45 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((aa-58)&255) < 246 {
		goto d
	}
	goto q
r:
	J = 2
	goto s
t:
	K = t ^ -1 + i
	L = v
	w = H + 1
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	N = (ab - 48) & 255
	if 9 < uint32(N) {
		f = g
		goto b
	}
	x = L*10 + N
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	O = 1
	P = K - O
	if P != 0 {
		K = P
		L = x
		w = w + O
		goto B
	}
	l = x
	goto u
v:
	if l-1 < 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - l
	goto w
}
func Fn9112(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a4, c, af, T, ag, ah, n, a5, ai, b, a6, aj, a7, z, A, ak int32
	var a8, a9, U, ba, V, W, al, am, h, d, B, C, an, bb, bc, o int32
	var ao, ap, aq, D, p, ar, as, q, at, au, E, av, r, aw, ax, s int32
	var ay, X, F, t, az, aA, u, aB, aC, aD, f, e, g, i, bd, G int32
	var H, Y, Z, aE, aa, aF, aG, ab, v, w, x, j, k, l, I, J int32
	var aH, aI, ac, aJ, aK, aL, K, L, be, aM, bf, bg, N, O, aN, bh int32
	var bi, bj, P, ad, aO, aP, Q, aQ, aR, aS, aT, ae, bk, aU, aV, aW int32
	var aX, aY, R, S, aZ, a0, a1, a2, bl, a3, bm, y int32
	_ = bf
	a4 = m.G0
	c = a4 - 16
	m.G0 = c
	af = l1 >> 31
	T = l1 ^ af - af + 1
	if base.F64_eq(l0, float64(0)) != 0 {
		goto i
	}
	b = Fn11800(m, l0, l4|2, l1, l2, l3, c+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 9999 {
		goto k
	}
	al = 0
	if l4 != 0 {
		goto l
	}
	am = al
m:
	h = am + T
	d = Fn28044(m, h+1)
	a = m.M
	if d == 0 {
		goto n
	}
	if h == 0 {
		goto o
	}
	o = h - 1
	if (d^b)&3 != 0 {
		goto p
	}
	ao = 0
	if b&3 == ao {
		goto f
	}
	if o == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	if ap == 0 {
		goto q
	}
	aq = 1
	D = d + aq
	p = h - 2
	ar = 0
	as = base.B2i32(p != ar)
	q = b + aq
	if q&3 == ar {
		f = D
		e = q
		g = p
		i = as
		goto a
	}
	if p == 0 {
		f = D
		e = q
		g = p
		i = as
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	if at == 0 {
		j = D
		k = q
		l = p
		goto b
	}
	au = 2
	E = d + au
	av = 3
	r = h - av
	aw = 0
	ax = base.B2i32(r != aw)
	s = b + au
	if s&av == aw {
		f = E
		e = s
		g = r
		i = ax
		goto a
	}
	if r == 0 {
		f = E
		e = s
		g = r
		i = ax
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ay)
	if ay == 0 {
		j = E
		k = s
		l = r
		goto b
	}
	X = 3
	F = d + X
	t = h - 4
	az = 0
	aA = base.B2i32(t != az)
	u = b + X
	if u&X == az {
		f = F
		e = u
		g = t
		i = aA
		goto a
	}
	if t == 0 {
		f = F
		e = u
		g = t
		i = aA
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aB)
	if aB == 0 {
		j = F
		k = u
		l = t
		goto b
	}
	aC = 4
	aD = h - 5
	f = d + aC
	e = b + aC
	g = aD
	i = base.B2i32(aD != 0)
a:
	if i == 0 {
		K = f
		L = e
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bd == 0 {
		v = f
		w = e
		x = g
		goto e
	}
	if uint32(g) < 4 {
		v = f
		w = e
		x = g
		goto e
	}
	G = f
	H = e
	Y = g
r:
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = -2139062144
	if (16843008-Z|Z)&aE != aE {
		j = G
		k = H
		l = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	aa = 4
	aF = G + aa
	aG = H + aa
	ab = Y - aa
	if 3 < uint32(ab) {
		G = aF
		H = aG
		Y = ab
		goto r
	}
	v = aF
	w = aG
	x = ab
e:
	if x == 0 {
		K = v
		L = w
		goto d
	}
	j = v
	k = w
	l = x
b:
	I = j
	J = k
	aH = l
s:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aI)
	if aI == 0 {
		K = I
		L = J
		goto d
	}
	ac = 1
	aJ = I + ac
	aK = J + ac
	aL = aH - ac
	if aL != 0 {
		I = aJ
		J = aK
		aH = aL
		goto s
	}
	K = aJ
	L = aK
d:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(be)
	aM = L
t:
	bf = Fn28022(m, aM)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + (bg - b)
	N = b - 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(O) % 32)
	if 8 <= O {
		goto u
	}
	aN = O << 2
	bh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[94]))) = N
v:
	bi = *(*int32)(unsafe.Add(a, _consts[95]))
	if bi == b {
		goto w
	}
x:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = bj
	ad = d
	aO = h
y:
	aP = ad + aO
	Q = aP + (P ^ -1)
	if Q != 0 {
		goto z
	}
	a3 = P
A:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(bm)
	y = ad
c:
	m.G0 = c + 16
	return y
i:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 ^ 1
	if l1 != 0 {
		goto B
	}
	ah = 2
C:
	n = Fn28044(m, ah)
	a = m.M
	if n == 0 {
		y = ag
		goto c
	}
	a5 = 48
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a5)
	ai = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	if l1 != 0 {
		P = ai
		ad = n
		aO = T
		goto y
	}
	y = n
	goto c
B:
	ah = T
	goto C
j:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = b - 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(A) % 32)
	if 8 <= A {
		goto D
	}
	ak = A << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94]))) = z
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[95]))
	if a9 == b {
		goto F
	}
G:
	if a7 == 73 {
		goto H
	}
	U = 9076268
I:
	ba = Fn28022(m, U)
	a = m.M
	V = ba + 1
	W = Fn28044(m, V)
	a = m.M
	if W == 0 {
		goto g
	}
	if V == 0 {
		goto g
	}
	base.MemoryCopy(m, W, U, V)
g:
	y = W
	goto c
D:
	Fn28045(m, z)
	a = m.M
	goto E
F:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	goto G
H:
	U = 9100823
	goto I
l:
	am = aj
	goto m
n:
	B = b - 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(C) % 32)
	if 8 <= C {
		goto J
	}
	an = C << 2
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94]))) = B
K:
	bc = *(*int32)(unsafe.Add(a, _consts[95]))
	if bc == b {
		goto L
	}
M:
	y = al
	goto c
J:
	Fn28045(m, B)
	a = m.M
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	goto M
o:
	aM = b
	goto t
p:
	v = d
	w = b
	x = o
	goto e
f:
	f = d
	e = b
	g = o
	i = base.B2i32(o != ao)
	goto a
q:
	j = d
	k = b
	l = o
	goto b
u:
	Fn28045(m, N)
	a = m.M
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	goto x
z:
	aQ = Q & 3
	if aQ != 0 {
		goto N
	}
	aW = Q
O:
	if 3 <= uint32(aP-P-2) {
		goto P
	}
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = bl
	goto A
N:
	aR = Q
	aS = aQ
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT + ae
	bk = 48
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bk)
	aU = aR - ae
	aV = aS - ae
	if aV != 0 {
		aR = aU
		aS = aV
		goto Q
	}
	aW = aU
	goto O
P:
	aX = aW
R:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + R
	S = 48
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(S)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ + R
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(S)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0 + R
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(S)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1 + R
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(S)
	a2 = aX - 4
	if a2 != 0 {
		aX = a2
		goto R
	}
	goto h
	goto h
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, i, q, r, d, e, s, j, t, f, g, u, k, v, c int32
	var w, x, y, z, A, B, C, D, E, l, F, G, H, I, J, K int32
	var L, n, h, N, o int32
	p = m.G0
	b = p - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9302(m, i, l4, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if r == 0 {
		goto d
	}
	d = Fn28022(m, l1)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto e
	}
f:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = Fn28022(m, l2)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	k = g + 16
	if f != 0 {
		goto g
	}
h:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	c = Fn9464(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = Fn10041(m, A, c, b - -64, 2, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	Fn11805(m, b+48)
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
	Fn11805(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if B == -1 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if n&254 != 2 {
		h = 0
		goto c
	}
	h = base.B2i32(n == 3)
c:
	Fn11805(m, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = h
j:
	m.G0 = b + 80
	return o
a:
	return 0
d:
	o = 0
	goto j
e:
	base.MemoryCopy(m, j, l1, d)
	goto f
g:
	base.MemoryCopy(m, k, l2, f)
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 16
	Fn9220(m, l0, l4, 8, 2, 1, 39, 9290837, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	goto c
}
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, r, s, t, u, v, w, e, c, g, h, f, d, x, y int32
	var i, j, b, k, z, A, l, B, n, C, o, D int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch p - 42 {
	case 0, 120:
		goto c
	case 1, 2, 4, 5, 35, 83, 109, 110, 127, 156, 161, 166:
		goto d
	default:
	case 36, 84:
		goto e
	case 65:
		goto f
	case 145, 146, 153:
		goto g
	}
a:
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(v+w<<4)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = 1
	f = g<<(uint(h)%32)&8 ^ 24
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c&h != 0 {
		goto h
	}
	i = d
	j = c
i:
	if c == 1 {
		goto b
	}
	b = i
	k = j
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if z != 0 {
		goto k
	}
l:
	l = b + (0 - g<<1&8)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	if B != 0 {
		goto m
	}
n:
	o = k - 2
	if o != 0 {
		b = b + f + f
		k = o
		goto j
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2 + D - l1
	goto a
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if t&1 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2 + s - l1
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	return
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 0 {
		goto o
	}
p:
	i = d + f
	j = c - 1
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + y - l1
	goto p
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + A - l1
	goto l
m:
	n = l + 24
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l2 + C - l1
	goto n
}
func Fn9431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, f, l, c, D, E, F, g, G, h, n, H, o, I, J, K int32
	var L, d, i, p, q, e, r, s, N, O, P, Q, j, t, u, R int32
	var S, v, w, T, x, b, U, V, y, W, z, X, k, Y, A, Z int32
	var B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = C + l1<<5
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if l == 0 {
		goto a
	}
	c = l
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = 1
	i = L
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = 0
	if d != 1 {
		goto f
	}
	t = q
g:
	u = t << 2
	R = *(*int32)(unsafe.Add(a, uint32(p+u)))
	if R != l1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(S+u))) = 0
c:
	if i != 0 {
		c = i
		goto d
	}
a:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= w {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = *(*int32)(unsafe.Add(a, uint32(E+F*56)+20))
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = 0
	n = g
j:
	H = *(*int32)(unsafe.Add(a, uint32(h+G)))
	if H == l1 {
		goto k
	}
	o = n - 1
	if o != 0 {
		h = h + 4
		n = o
		goto j
	}
	d = g
	i = 0
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I+h)))
	d = g
	i = J
	goto b
f:
	e = 0
	r = q
l:
	s = e + p
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if l1 == N {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if l1 == P {
		goto o
	}
p:
	j = r + 2
	if d&-2 != j {
		e = e + 8
		r = j
		goto l
	}
	if d&1 == 0 {
		goto c
	}
	t = j
	goto g
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(O+e))) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(Q+e+4))) = 0
	goto p
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = w
q:
	b = T + x*36
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != U {
		goto r
	}
	z = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	k = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 == Y {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 == Z {
		goto v
	}
w:
	if 0 <= k {
		x = k
		goto q
	}
	goto i
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V == l1 {
		goto x
	}
	y = 32
y:
	W = *(*int32)(unsafe.Add(a, uint32(b+y)))
	k = W
	goto s
x:
	y = 28
	goto y
t:
	A = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	goto u
v:
	B = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto w
}
func Fn9683(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, k, q, r, s, l, c, F, t, u, g, b, h, n, v int32
	var G, w, o, x, y, i, z, A, H, I, B, C, D, p, d, J int32
	var K, e, E int32
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 32 <= uint32(j-k) {
		goto d
	}
	r = 48
	s = j - f
	if uint32(s) <= uint32(r) {
		goto e
	}
	l = s
f:
	c = Fn9490(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[98])) = c
	t = l + c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	g = u
	b = c + 16
	h = c
	n = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(v)
	G = 128
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(G)
	if l0 == v {
		goto h
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if o&65534 == 64 {
		goto i
	}
	x = 4
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	i = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(y) < uint32(i) {
		goto k
	}
	z = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if o == 4 {
		B = i
		goto b
	}
	if o == 549 {
		A = i
		goto c
	}
	return b
d:
	q = k + 32
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	g = q
	b = k
	h = f
	n = j
	goto g
e:
	l = r
	goto f
a:
	return 0
b:
	if 24 <= uint32(n-g) {
		goto m
	}
	C = 40
	D = n - h
	if uint32(D) <= uint32(C) {
		goto n
	}
	p = D
o:
	d = Fn9490(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[98])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p + d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 40
	K = *(*int32)(unsafe.Add(a, _consts[99]))
	e = d + 16
	E = K
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	return e
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if I == 4 {
		B = A
		goto b
	}
	return b
h:
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	A = w
	goto c
i:
	x = 20
	goto j
k:
	z = y
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = g + 24
	e = g
	E = B
	goto p
n:
	p = C
	goto o
}
func Fn9854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, j, e, z, A, n, B, C, D, E, o, F, p, G int32
	var g, q, d, r, H, h, I, s, J, t, K, b, L, N, u, O int32
	var P, i, Q, v, R, w, S, f, x, T, y, U int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto g
	}
	l = l1 + 4
	c = 0
	j = l
h:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto i
	}
	n = 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = Fn11788(m, c+n, B, 9273732, 1, e+n, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	if o&128 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	g = D
e:
	q = j + 8
	if uint32(q) < uint32(l+k<<3) {
		c = g
		j = q
		goto h
	}
	d = g
k:
	if l2 == 0 {
		goto l
	}
	r = 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = Fn11788(m, 9260380, r, d+16, H, 9260179, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		b = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		b = h
		goto c
	}
	if s&128 != 0 {
		goto m
	}
	Fn9443(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = h
c:
	if l0 == 0 {
		goto n
	}
	u = 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn11788(m, l0+u, O, 8389068, 1, b+u, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v&64 != 0 {
		f = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if w != 0 {
		f = i
		goto b
	}
	if v&128 != 0 {
		goto o
	}
	Fn9443(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = i
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x&64 != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	y = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto f
	}
	if x&128 != 0 {
		goto p
	}
	Fn9443(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	return f
g:
	d = 0
	goto k
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		g = e
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	g = e
	goto e
a:
	return 0
j:
	Fn28045(m, c)
	a = m.M
	goto d
l:
	b = d
	goto c
m:
	Fn28045(m, d)
	a = m.M
	b = h
	goto c
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 != 0 {
		f = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
	f = b
	goto b
o:
	Fn28045(m, l0)
	a = m.M
	f = i
	goto b
p:
	Fn28045(m, b)
	a = m.M
	return f
}
func Fn9880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, J, k, K, L, f, s, t, u, o, v, N, O, P, g, p int32
	var w, Q, x, R, S, T, l, y, z, U, A, V, B, d, e, W int32
	var h, X, C, D, Y, Z, aa, ab, q, ac, ad, n, ae, af, r, E int32
	var F, i, G, ag, ah, ai, aj, ak, al, am, H, an, ao, I, j, b int32
	var ap, aq int32
	c = 0
	J = m.G0
	k = J - 16
	m.G0 = k
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if K != 64 {
		b = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if L != 6 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = *(*int32)(unsafe.Add(a, _consts[100]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	o = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == o {
		goto h
	}
	g = s
	p = t
i:
	w = *(*int32)(unsafe.Add(a, uint32(p)+264))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Q == g {
		goto j
	}
	l = g
	y = p
k:
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	U = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if U != l {
		goto l
	}
	A = 16
	V = Fn11678(m, f+A, l, z+A, l)
	a = m.M
	if V != 0 {
		goto m
	}
	B = 3
n:
	d = B
e:
	if d != 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ak != 6 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	H = Fn9884(m, al, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if ao&64 != 0 {
		goto q
	}
	I = 262
r:
	j = I
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	b = 1
a:
	m.G0 = k + 16
	return b
p:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 16
	N = Fn11678(m, f+v, o, u+v, o)
	a = m.M
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, _consts[100]))
		P = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = P
		p = O
		goto i
	}
	d = 1
	goto e
j:
	x = 16
	R = Fn11678(m, f+x, g, w+x, g)
	a = m.M
	if R != 0 {
		S = *(*int32)(unsafe.Add(a, _consts[100]))
		T = *(*int32)(unsafe.Add(a, uint32(f)+12))
		l = T
		y = S
		goto k
	}
	d = 2
	goto e
l:
	d = 0
	goto e
m:
	B = 0
	goto n
o:
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if W&64 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h == 0 {
		goto s
	}
	if d != 2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Z&2 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa != 0 {
		goto t
	}
	Fn11874(m, 64, 8462955, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ag&64 != 0 {
		b = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ah&2 != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		j = 6
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	j = 262
	goto d
t:
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F == 0 {
		b = c
		goto a
	}
	i = F
	G = h
	goto f
c:
	switch d - 2 {
	case 0:
		goto u
	case 1:
		b = c
		goto a
	default:
	}
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	if q == 0 {
		b = c
		goto a
	}
	if e == 0 {
		b = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ac&64 != 0 {
		b = c
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ad&2 != 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ae&64 != 0 {
		j = 6
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	j = 262
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto c
	}
	if d == 2 {
		goto v
	}
	C = 8969803
w:
	if d == 1 {
		goto x
	}
	D = C
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	Fn11874(m, 64, 8777424, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = 8463135
	goto w
x:
	D = 8771016
	goto y
b:
	return 0
u:
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	if r == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if E == 0 {
		b = c
		goto a
	}
	if e != 0 {
		i = E
		G = r
		goto f
	}
	b = c
	goto a
q:
	I = 6
	goto r
}
func Fn9914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, F, G, t, H, I, J, K, L, N, O, P, Q, c, f int32
	var R, u, e, v, S, T, o, p, U, w, q, x, i, j, V, y int32
	var W, X, z, r, A, s, k, B, l, Y, Z, aa, ab, ac, ad, n int32
	var ae, af, d, g, h, C, ag, ah, D, ai, aj, ak, al int32
	var am, an, ao int64
	_ = S
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(F) < uint32(b) {
		goto h
	}
	Fn9882(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9910(m, b+8, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9911(m, G, b+8, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 1 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if K == 6 {
		goto e
	}
	Fn11647(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	if l3 != 0 {
		goto i
	}
	P = Fn9866(m, l0, 80, b+8, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
j:
	f = 4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R != 1 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto k
	}
	o = v
l:
	p = *(*int32)(unsafe.Add(a, uint32(u)+16))
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p+(U|o)<<2)))
	if w == -1 {
		goto m
	}
	q = w + p
	x = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if x == e {
		s = q
		goto f
	}
	i = q
	j = x
n:
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if V != o {
		goto d
	}
	if j == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != W {
		goto d
	}
	X = Fn28009(m, j+16, e+16, y)
	a = m.M
	if X == 0 {
		s = i
		goto f
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto o
	}
	r = z + p
	A = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if A != e {
		i = r
		j = A
		goto n
	}
	s = r
f:
	k = s
g:
	if k != 0 {
		goto p
	}
	if l2 != 0 {
		d = f
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad != 1 {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ae != 20 {
		d = f
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(n)+16))
	an = *(*int64)(unsafe.Add(a, uint32(n+24)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(n+32))))
	if am^8315178041243628648|(an^7307195284741582704)|(ao^1919247457) != 0 {
		d = f
		goto b
	}
	Fn11872(m, 8192, 8946359, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if g == 173 {
		goto q
	}
	h = 3
r:
	switch l2 - 1 {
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
	default:
	}
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(C)
c:
	m.G0 = b + 32
	return c
a:
	return 0
i:
	N = Fn9927(m, l0, 80, b+8, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto j
k:
	S = Fn11774(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = T
	goto l
m:
	k = 0
	goto g
o:
	k = 0
	goto g
p:
	B = 2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y != 1 {
		d = B
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(ab)
	d = B
	goto b
q:
	h = 1
	goto r
w:
	ak = h*5 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ak)
	goto c
v:
	aj = h<<2 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aj)
	goto c
u:
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(D)
	ai = h*3 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ai)
	goto c
t:
	ah = h<<1 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ah)
	goto c
s:
	ag = g + h
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ag)
	goto c
}
func Fn10361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, s, b, t, u, v, d, e, l, n, w, x, c, y, z, g int32
	var A, B, C, D, E, F, G, H, I, J, K, h, o, L, i, N int32
	var O, P, f, Q, R, S, T, U, V, W, j, X, p, Y, q, Z int32
	var aa, ab, r, ac int32
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	if l1 == k {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 0 {
		d = l1
		goto d
	}
	Fn10101(m, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 25638056
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if l&6 != 0 {
		goto i
	}
	switch l - 1 {
	case 0:
		goto j
	default:
		c = k
	case 7:
		goto k
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	g = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, 0, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	Fn11878(m, 0, 8413875, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = f + 16
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if T == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+U)+8)) = 1
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	j = l3 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Y - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ab - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r == 0 {
		goto m
	}
f:
	m.G0 = b + 32
	return
h:
	d = 0
	goto d
a:
	return
i:
	c = l3 + e
	goto b
k:
	n = l3 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w != 0 {
		c = n
		goto b
	}
	Fn10105(m, e, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 25638056
	goto b
j:
	c = e
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[106])))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, g, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto n
	}
o:
	if b+16 == g {
		goto p
	}
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if J == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = l3 + K
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if o&65280 == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
g:
	Fn11805(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+32))
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, l0, d, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
p:
	Fn11805(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto q
m:
	Fn11600(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, n, x, y, z, A, c, B, C, D, f, j, E, o, p int32
	var F, q, G, H, I, b, J, r, K, L, d, N, O, s, P, g int32
	var k, Q, R, t, u, S, l, v, T, h, U, i int32
	var V, W int64
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn10124(m, n, y, e+12, z+A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(j) <= 12 {
		goto f
	}
	o = j - 1
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(p) <= uint32(o) {
		goto g
	}
	q = o
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+q*20)+11)))
	if H&6 == 0 {
		goto b
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch J {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
l:
	d = Fn9465(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	s = d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	i = l1 + 28
c:
	m.G0 = e + 16
	return i
a:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = C
	goto c
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + P
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k == 0 {
		goto n
	}
	if k&65280 == 0 {
		h = g
		goto d
	}
	if k&255 == 10 {
		goto o
	}
	l = g
p:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
	h = l
d:
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	i = l1 + 28
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if int32(uint32(E)>>(uint(j<<1)%32))&192 != 0 {
		goto i
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if F&64 == 0 {
		goto b
	}
	q = p
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto l
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	s = L
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = R + 28
	goto c
o:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = t + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if S == 0 {
		h = u
		goto d
	}
	l = u
	goto p
}
func Fn10605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, k, l, n, o, C, D, f, p, E, g, F, G, c, q int32
	var r, H, I, J, b, K, L, N, s, O, P, t, u, v, Q, h int32
	var w, R, e, S, x, T, U, d, y, V, W, i, j, X, z, Y int32
	var Z, aa int32
	var ab, ac int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto g
	}
	f = n
	p = o
h:
	if p&255 == 6 {
		goto i
	}
	g = Fn11650(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g != 0 {
		c = g
		q = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = m.G0
	m.G0 = aa + 32
	return Z + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10105(m, l, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
		f = 25638056
		p = D
		goto h
	}
b:
	return 0
d:
	r = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(k)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	b = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, q, r, r, l0+H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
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
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+P != b {
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if z&65280 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	q = E
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&65280 == 0 {
		e = b
		goto e
	}
	if t&255 == 10 {
		goto l
	}
	h = b
m:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
	e = h
e:
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(x))) = ab
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if Q == 0 {
		e = v
		goto e
	}
	h = v
	goto m
k:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn9486(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, g, o, p, y, z, f, A, B, b, q, r, C, s int32
	var h, D, E, t, F, d, j, G, H, k, I, J, K, e, L, N int32
	var i, O, P, Q, R, S, l, u, n, T, U, V, W, v, X, Y int32
	var Z int32
	var aa int64
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if y == 0 {
		goto f
	}
	f = p
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 8 {
		goto h
	}
	s = g
i:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D == 6 {
		goto j
	}
	t = Fn11655(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = t
	j = t
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	k = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 1, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return Z + 28
f:
	Fn10105(m, o, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		f = 25638056
		goto g
	}
b:
	return 0
e:
	Fn10322(m, g, f, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	u = A & 3
	if u == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if T&33554431 == 0 {
		goto a
	}
	Fn10104(m, b, l, n, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
h:
	if q != 10 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if C != 8 {
		goto e
	}
	s = r + 8
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = E
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	e = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 1, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if b == e {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	Fn9486(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, c, x, y, z, b, f, g, o, p, A, q, h, B, C int32
	var D, E, r, F, d, j, G, H, k, I, J, K, e, L, N, i int32
	var O, P, Q, R, S, s, T, U, t, V, W, l, X, u, Y, v int32
	var Z, aa, ab int32
	var ac int64
	n = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + z
	f = l0 + y
	g = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 8 {
		goto g
	}
	q = g
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	d = n
	j = C
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	k = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 15 {
		s = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ab + 28
i:
	r = Fn11655(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = r
	j = r
	goto j
d:
	Fn10322(m, g, f, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
l:
	Fn10099(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
g:
	switch o {
	case 0:
		goto l
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto h
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	e = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 2, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == e {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == 0 {
		s = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	Fn9486(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, k, l, n, o, B, C, f, p, D, g, E, F, c, q int32
	var G, H, I, b, J, K, L, r, N, O, s, t, u, P, h, v int32
	var Q, e, R, w, S, T, d, x, U, V, i, j, W, y, X, Y int32
	var Z int32
	var aa, ab int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto g
	}
	f = n
	p = o
h:
	if p&255 == 6 {
		goto i
	}
	g = Fn11650(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if g != 0 {
		c = g
		q = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = m.G0
	m.G0 = Z + 32
	return Y + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10105(m, l, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
		f = 25638056
		p = C
		goto h
	}
b:
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, q, 3, 0, l0+G)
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
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if y&65280 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	q = D
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&65280 == 0 {
		e = b
		goto e
	}
	if s&255 == 10 {
		goto l
	}
	h = b
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
	e = h
e:
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(w))) = aa
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if P == 0 {
		e = u
		goto e
	}
	h = u
	goto m
k:
	ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9486(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, c, f, ab, ac, g, B, C, D, ad, ae, af, E, F, ag int32
	var ah, h, G, d, s, H, ai, I, t, J, i, j, aj, K, ak, al int32
	var L, u, N, v, k, O, e, w, P, am, Q, x, R, l, n, an int32
	var S, ao, ap, T, y, U, z, o, V, b, aq, ar, as, at, p, au int32
	var av, q, W, X, Y, aw, ax, A, ay, az, aA, aB, aC, aD, r int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(Z+aa)))
	if c == 0 {
		goto f
	}
	if c&1 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ac
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if B&65280 == 0 {
		r = l1
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&15 != 8 {
		goto m
	}
	D = 0
n:
	if D == 0 {
		goto o
	}
	Fn11809(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = l1
b:
	return r + 28
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = 16
	F = af + E
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G0
	h = ah - E
	m.G0 = h
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	s = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(s+(H|ai)<<2)))
	if I == -1 {
		goto p
	}
	t = I + s
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if J == d {
		v = t
		goto g
	}
	i = t
	j = J
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aj != H {
		goto c
	}
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != ak {
		goto c
	}
	al = Fn28009(m, j+16, d+16, K)
	a = m.M
	if al == 0 {
		v = i
		goto g
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto r
	}
	u = L + s
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N != d {
		i = u
		j = N
		goto q
	}
	v = u
g:
	k = v
h:
	if k == 0 {
		goto s
	}
	V = k
t:
	b = *(*int32)(unsafe.Add(a, uint32(V)))
	if b != 0 {
		goto u
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	Fn11878(m, 0, 9284703, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
d:
	m.G0 = h + 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aD
	goto b
m:
	D = C & 128
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
	r = l1
	goto b
a:
	return 0
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + av
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if W&65280 == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X&15 != 8 {
		goto v
	}
	Y = 0
w:
	if Y == 0 {
		goto x
	}
	Fn11809(m, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A&4 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aB+aC))) = b
	goto d
p:
	k = 0
	goto h
r:
	k = 0
	goto h
s:
	if ag&2048 == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	e = *(*int32)(unsafe.Add(a, uint32(F)+16))
	w = *(*int32)(unsafe.Add(a, uint32(O)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(w+(P|am)<<2)))
	if Q == -1 {
		goto z
	}
	x = Q + w
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R == e {
		z = x
		goto k
	}
	l = x
	n = R
A:
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != P {
		goto e
	}
	if n == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != ao {
		goto e
	}
	ap = Fn28009(m, n+16, e+16, S)
	a = m.M
	if ap == 0 {
		z = l
		goto k
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if T == -1 {
		goto B
	}
	y = T + w
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U != e {
		l = y
		n = U
		goto A
	}
	z = y
k:
	o = z
l:
	if o == 0 {
		goto i
	}
	V = o
	goto t
z:
	o = 0
	goto l
B:
	o = 0
	goto l
v:
	Y = X & 128
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	goto j
y:
	if A&16 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A | 16
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10086(m, b, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA & -17
	goto d
}
func Fn10797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, e, Y, Z, aa, ab, ac, g, ad, ae, af, y, ag, z, ah, d int32
	var A, ai, aj, ak, B, al, C, am, D, E, h, an, ao, F, n, o int32
	var ap, aq, ar, p, as, at, au, G, av, aw, f, q, H, ax, I, r int32
	var J, i, j, ay, K, az, aA, L, s, N, t, u, aB, O, aC, aD int32
	var k, P, aE, aF, aG, Q, aH, R, aI, S, T, l, aJ, aK, U, v int32
	var w, aL, aM, aN, c int32
	var b, V, x, W float64
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch Y {
	case 0:
		goto s
	case 1:
		goto h
	case 2:
		d = 0
		goto c
	case 3:
		goto t
	default:
	case 5:
		goto u
	case 9:
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, _consts[100]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	Fn11879(m, aM, l1, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
w:
	c = 0
b:
	m.G0 = e + 16
	return c
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	Fn11872(m, 2, 9243495, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	P = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&4 != 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+(aI|k)<<2)))
	if S == -1 {
		v = P
		goto d
	}
	T = S
y:
	l = T + R
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aJ != k {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aK != 0 {
		goto i
	}
	w = l
j:
	c = w
	goto b
h:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aq&64 == 0 {
		goto z
	}
A:
	p = 0
	Fn11872(m, 8192, 8941596, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at&64 != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = au - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if G != 0 {
		goto k
	}
	Fn11322(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = p
	goto b
s:
	Fn10101(m, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
c:
	A = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ai&4 != 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+(am|d)<<2)))
	if D == -1 {
		n = A
		goto e
	}
	E = D
C:
	h = E + C
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if an != d {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ao != 0 {
		goto l
	}
	o = h
m:
	c = o
	goto b
t:
	d = 1
	goto c
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Z&64 == 0 {
		goto D
	}
E:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto F
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto G
	}
	g = base.I32_trunc_sat_f64_s(b)
n:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(g)) != 0 {
		goto f
	}
	Fn11652(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae&64 != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		goto o
	}
	Fn11322(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto w
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa + 1
	goto E
F:
	Fn11653(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		g = 0
		goto n
	}
a:
	return 0
G:
	Fn11653(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	V = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), V)), b)
	if base.F64_lt(x, float64(0)) != 0 {
		goto H
	}
	W = x
I:
	g = base.I32_trunc_sat_f64_u(W)
	goto n
H:
	W = base.F64_add(base.F64_ceil(x), V)
	goto I
o:
	z = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah == z {
		d = g
		goto c
	}
	c = z
	goto b
e:
	o = n
	goto m
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aj) {
		goto J
	}
K:
	o = 0
	goto m
J:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = ak + d<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if al != 0 {
		n = B
		goto e
	}
	goto K
L:
	n = A
	goto e
l:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != -1 {
		E = F
		goto C
	}
	goto L
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar + 1
	goto A
k:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	if aw != 0 {
		c = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(q+(H|ax)<<2)))
	if I == -1 {
		goto M
	}
	r = I + q
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J == f {
		t = r
		goto p
	}
	i = r
	j = J
N:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ay != H {
		goto g
	}
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != az {
		goto g
	}
	aA = Fn28009(m, j+16, f+16, K)
	a = m.M
	if aA == 0 {
		t = i
		goto p
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto O
	}
	s = L + q
	N = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if N != f {
		i = s
		j = N
		goto N
	}
	t = s
p:
	u = t
q:
	c = u
	goto b
M:
	u = 0
	goto q
O:
	u = 0
	goto q
d:
	w = v
	goto j
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(aF) {
		goto P
	}
Q:
	w = 0
	goto j
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aG + k<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aH != 0 {
		v = Q
		goto d
	}
	goto Q
r:
	v = P
	goto d
i:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U != -1 {
		T = U
		goto y
	}
	goto r
	goto r
}
func Fn10871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, d, C, g, o, p, D, e, q, r, s, E, t, h int32
	var F, G, i, H, I, J, c, j, K, L, f, N, O, P, k, Q int32
	var R, u, S, T, U, V, v, W, X, l, Y, w, Z, x, aa, ab int32
	var ac, n, ad, y, ae, z, af, ag, ah int32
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
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return ah + 28
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	f = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	Fn10870(m, h, j, b, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	Fn10322(m, e, d, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O == 15 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if R&33554431 != 0 {
		goto p
	}
	u = 0
q:
	Fn10436(m, f, u, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto c
o:
	Fn10436(m, f, 0, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
p:
	u = k
	goto q
}
func Fn10920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, t, h, i, d, u, v, w, x, y, z, A, B, C int32
	var D, E, F, c, G, H, j, I, k, J, K, l, n, L, N, O int32
	var o, p, P, q, Q, R, e int32
	var f, S, r float64
	_, _ = J, N
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = l0 + s
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto f
a:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if G != 0 {
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto i
	}
	if c == 0 {
		goto j
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto k
	}
l:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == 1 {
		q = n
		goto c
	}
	e = n
d:
	return e
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(F != 0)
	goto a
g:
	switch g - 3 {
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
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = base.B2i32(D != 0)
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 3283 {
		goto t
	}
	A = Fn11669(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	c = A
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	c = base.B2i32(w != 0)
	goto a
b:
	c = 1
	goto a
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto b
	}
	d = 0
	if i == d {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if u == 48 {
		c = d
		goto a
	}
	goto b
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto u
	}
	r = f
v:
	if base.F64_ne(r, float64(0)) != 0 {
		goto b
	}
	goto s
u:
	Fn11645(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		S = *(*float64)(unsafe.Add(a, uint32(b)))
		r = S
		goto v
	}
e:
	return 0
t:
	c = 1
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
c:
	Q = Fn10127(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	e = Q
	goto d
w:
	if c != 0 {
		goto x
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto y
	}
z:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if P != 1 {
		e = p
		goto d
	}
	q = p
	goto c
i:
	if j == 34 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto A
	}
	k = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
A:
	k = 2
	goto B
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
x:
	return l1 + 56
y:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
}
func Fn10953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, n, w, x, y, c, h, i, k, z, o, A, B, e int32
	var p, q, r, C, l, s, D, j, E, F, d, G, H, t, I, J int32
	var u, K, L, v, N, O, P, Q int32
	var R, S, T int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto g
	}
	switch g - 1 {
	case 0:
		i = f
		goto h
	default:
		c = 0
		h = g
	case 7:
		goto i
	}
c:
	if h&3 == 0 {
		goto j
	}
	i = c
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto a
	}
	if o&65280 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	if v == N {
		goto k
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[44])) = P
	Fn11228(m, b, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	return 1
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 10 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&65280 == 0 {
		j = e
		goto f
	}
	if p&255 == 10 {
		goto n
	}
	l = e
o:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	j = l
f:
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	goto a
j:
	if h&255 != 8 {
		goto l
	}
	e = c
	goto e
g:
	c = l0 + f
	h = g
	goto c
i:
	n = l0 + f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w != 0 {
		e = n
		goto e
	}
	Fn10105(m, f, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		c = 25638056
		h = y
		goto c
	}
b:
	return 0
n:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = q + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if C == 0 {
		j = r
		goto f
	}
	l = r
	goto o
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	t = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto p
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if J == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	goto a
p:
	Fn9486(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
k:
	Fn11613(m, v, b+88)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn11043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, q, e, r, s, i, t, h, u, v, w, x, f, y, j int32
	var z, A, B, C, d, D, k, E, F, G, H, I, J, b, l, K int32
	var n, o, L, N, O, p, P, Q, R, S int32
	var T int64
	_, _, _ = J, L, Q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != -1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9835(m, l0+A, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if C&32 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F&-1008 != 0 {
		goto c
	}
	Fn11215(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if I&4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c
b:
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(q+g)))
	if e != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Fn11312(m, 25639388, base.I32_rotl(t, int32(26)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 1 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	j = l0 + x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(z+g))) = f
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto d
a:
	return 0
j:
	Fn9835(m, h, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
g:
	Fn11600(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	J = 25638368
	b = *(*int32)(unsafe.Add(a, _consts[112]))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[112])) = l
	T = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, _consts[113])) = T
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = K - b
	if n == 16384 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	if 31 < uint32(p) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	if n != P {
		goto e
	}
	Q = 25639492
	R = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, _consts[116])) = p + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	goto b
l:
	o = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(o) <= 31 {
		goto m
	}
	Fn9443(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
m:
	L = 25639500
	N = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[114])) = o + 1
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	goto b
e:
	Fn9443(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, C, D, E, F, i, f, j, G, c, H, k, I, l, J, n int32
	var K, o, p, L, q, r, N, O, P, s, e, Q, t, R, S, T int32
	var U, V, h, W, u, X, Y, Z, g, v, aa, d, ab, w, ac, x int32
	var ad, y, ae, z, A, af, B, ag, ah int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto f
	}
g:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if C&16 != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if i != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r&134217728 != 0 {
		goto l
	}
	s = r
m:
	if s&2097152 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S&-1008 != 0 {
		goto d
	}
	Fn11215(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if U == 1 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if V&8 != 0 {
		goto p
	}
q:
	if l1 == 0 {
		goto r
	}
e:
	Fn9443(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10113(m, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto i
	}
a:
	return
j:
	f = b + 57
	j = i
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-9)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 26 {
		goto u
	}
	o = c
	p = l
v:
	if p&-1008 != 0 {
		goto b
	}
	Fn11215(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = j - 1
	if q != 0 {
		f = f + 16
		j = q
		goto s
	}
	goto k
t:
	Fn11804(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
u:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = K
	goto v
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = P
	goto m
n:
	Fn11600(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	return
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(h)+60))
	u = 4
	X = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = b + W<<(uint(u)%32) + X<<(uint(u)%32) + 48
	v = Y - Z
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if aa == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	w = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x == 26 {
		goto y
	}
	z = d
	A = x
z:
	if A&-1008 != 0 {
		goto c
	}
	Fn11215(m, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	B = v + 1
	if B != 0 {
		g = g + 16
		v = B
		goto w
	}
	goto q
x:
	Fn11804(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ad&2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = y
	A = ae
	goto z
r:
	Fn11229(m, l0, b, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, z, A, ae, af, ag, ah, ai, aj, ak, al, e, B, C int32
	var D, j, c, E, d, am, k, F, an, l, G, ao, n, H, ap, o int32
	var I, aq, p, J, ar, K, L, as, N, i, O, at, P, au, Q, R int32
	var f, av, q, aw, r, s, t, S, T, U, u, V, v, W, X, ax int32
	var ay, az, aA, aB, aC, aD, aE, w, Y, aF, Z, aa, aG, aH, ab, aI int32
	var aJ, aK, aL, g, h, ac, aM, aN, aO, aP, ad, aQ, aR, aS int32
	var aT, aU int64
	_, _ = az, aD
	x = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	E = l2
	d = x
m:
	switch E - 1 {
	case 0:
		K = c
		L = d
		goto c
	case 1:
		p = c
		J = d
		goto d
	case 2:
		o = c
		I = d
		goto e
	case 3:
		n = c
		H = d
		goto f
	case 4:
		l = c
		G = d
		goto g
	case 5:
		k = c
		F = d
		goto h
	case 6:
		goto n
	default:
		N = d
	}
o:
	i = N | -2147483648
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O&12 != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(au|i)<<2)))
	if Q == -1 {
		goto i
	}
	R = Q
q:
	f = R + P
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if av != i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aw != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		v = r
		goto j
	}
	s = q + 16
	t = l1
	S = l2
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T == U {
		goto s
	}
	v = T - U
j:
	if v == 0 {
		goto t
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W != -1 {
		R = W
		goto q
	}
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aB) < uint32(aC) {
		goto k
	}
	aD = Fn11295(m, l0, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + Y
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF + Y
	Z = 24
	aa = l2&-8 + Z
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = aH & 128
	if ab != 0 {
		goto u
	}
	aK = Fn9490(m, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = aK
v:
	h = w*Z + aG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab | 22
	ac = g + 16
	if l2 != 0 {
		goto w
	}
x:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ac))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN & -17
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(h))) = aU
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = (aP | i) << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ad+aQ)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aS+ad))) = w * 24
	return h
l:
	b = l1
	y = l2
	z = x
y:
	A = 7
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+A))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	B = ae + (af+(ag+(ah+(ai+(aj+(ak+(al+z*e)*e)*e)*e)*e)*e)*e)*e
	C = 8
	D = b + C
	j = y - C
	if uint32(A) < uint32(j) {
		b = D
		y = j
		z = B
		goto y
	}
	c = D
	E = j
	d = B
	goto m
c:
	as = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = as + L*33
	goto o
d:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	K = p + 1
	L = ar + J*33
	goto c
e:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	J = aq + I*33
	goto d
f:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	I = ap + H*33
	goto e
g:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	H = ao + G*33
	goto f
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	G = an + F*33
	goto g
n:
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	F = am + d*33
	goto h
z:
	az = Fn11274(m, l0, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto i
p:
	if O&8 == 0 {
		goto z
	}
	Fn11272(m, l0)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto k
	}
a:
	return 0
t:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X != 0 {
		goto A
	}
B:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(f))) = aT
	return f
s:
	u = 1
	V = S - u
	if V != 0 {
		s = s + u
		t = t + u
		S = V
		goto r
	}
	v = r
	goto j
A:
	m.T0[X].(func(*base.Module, int32))(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto B
u:
	aI = Fn9441(m, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
	goto v
w:
	base.MemoryCopy(m, ac, l1, l2)
	goto x
}
func Fn11313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, R, S, T, k, e, v, w, l, x, f, g, U, n, V, o int32
	var p, q, y, z, A, r, B, s, C, t, D, h, E, W, X, Y int32
	var Z, b, aa, F, G, c, ab, H, I, J, ac, d, K, ad, L, ae int32
	var N, af, O, i, P, Q, j int32
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto g
	}
	k = u
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e+(v|k)<<2)))
	if w == -1 {
		goto c
	}
	l = w + e
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x == l2 {
		h = l
		goto d
	}
	f = l
	g = x
i:
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if U != k {
		goto a
	}
	if g == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if n != V {
		goto a
	}
	o = 0
	if n == o {
		s = o
		goto e
	}
	p = g + 16
	q = l2 + 16
	y = n
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if z == A {
		goto k
	}
	s = z - A
e:
	if s == 0 {
		h = f
		goto d
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == -1 {
		goto c
	}
	t = C + e
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if D != l2 {
		f = t
		g = D
		goto i
	}
	h = t
d:
	if l1 == h {
		goto l
	}
	E = 0
m:
	return E
g:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	S = Fn11775(m, l2+16, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = T
	goto h
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if W&64 == 0 {
		goto n
	}
	b = e
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = b + (aa|v)<<2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	c = l1 - b
	if G == c {
		goto p
	}
	H = G
q:
	I = H + b
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if J != c {
		H = J
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
r:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	L = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	if K&128 != 0 {
		goto s
	}
	Fn9443(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto t
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = b + (N|af)<<2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == -1 {
		goto f
	}
	if uint32(i) < uint32(c) {
		goto f
	}
	P = i
u:
	Q = P + b
	j = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if base.B2i32(j != -1)&base.B2i32(uint32(c) < uint32(j)) != 0 {
		P = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	return l1
k:
	r = 1
	B = y - r
	if B != 0 {
		p = p + r
		q = q + r
		y = B
		goto j
	}
	s = o
	goto e
l:
	E = h
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y & -17
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Z
	goto o
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	goto r
s:
	Fn28045(m, d)
	a = m.M
	goto b
t:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	return l1
}
func Fn11555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, T, U, f, b, y, k, z, V, W, l, n, X, A, o int32
	var B, g, h, Y, C, Z, aa, D, p, E, q, i, ab, e, r, ac int32
	var F, s, t, u, G, H, I, v, J, w, x, ad, ae, af, K, ag int32
	var ah, ai, aj, j, ak, al, am, an, ao, L, ap, N, aq, ar, O, P int32
	var as, Q, at, au, av, aw, R, ax, d int32
	_, _ = V, am
	S = m.G0
	c = S - 16
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	f = l0 + U<<4
	b = f + 32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	if y != 6 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != e {
		goto l
	}
m:
	d = f + 44
b:
	m.G0 = c + 16
	return d
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if av&64 != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw + 1
	R = 262
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax & -32
	d = f + 44
	goto b
d:
	P = Fn9462(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = Fn11292(m, O, l1, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if Q == 0 {
		d = 0
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	d = au
	goto b
k:
	if y != 7 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto q
	}
	l = z
r:
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = *(*int32)(unsafe.Add(a, uint32(n+(X|l)<<2)))
	if A == -1 {
		goto s
	}
	o = A + n
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B == l1 {
		q = o
		goto e
	}
	g = o
	h = B
t:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Y != l {
		goto c
	}
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != Z {
		goto c
	}
	aa = Fn28009(m, h+16, l1+16, C)
	a = m.M
	if aa == 0 {
		q = g
		goto e
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto u
	}
	p = D + n
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E != l1 {
		g = p
		h = E
		goto t
	}
	q = p
e:
	i = q
f:
	if i == 0 {
		O = k
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	d = ab & -2
	goto b
q:
	V = Fn11774(m, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = W
	goto r
s:
	i = 0
	goto f
u:
	i = 0
	goto f
g:
	x = f + 44
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad == 0 {
		goto v
	}
	j = Fn9467(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11260(m, j, 8, 8546, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = x | 1
	am = Fn11292(m, j, e, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ao == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	O = j
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != ac {
		goto g
	}
	F = 16
	s = 0
	if r == s {
		w = s
		goto i
	}
	t = e + F
	u = l1 + F
	G = r
w:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H == I {
		goto x
	}
	w = H - I
i:
	if w != 0 {
		goto g
	}
	goto m
x:
	v = 1
	J = G - v
	if J != 0 {
		t = t + v
		u = u + v
		G = J
		goto w
	}
	w = s
	goto i
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ae == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	K = af - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ai&64 != 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	d = x
	goto b
a:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	d = x
	goto b
o:
	R = 6
	goto p
}
func Fn11586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, D, E, ab, ac, o, p, ad, F, q, G, f, g, ae, H int32
	var af, ag, I, r, J, s, h, c, t, K, L, u, v, w, ah, N int32
	var x, ai, i, e, aj, ak, y, O, P, j, Q, k, z, R, S, al int32
	var A, am, T, an, ao, ap, aq, l, U, ar, as, V, at, W, B, X int32
	var au, av, Y, aw, C, ax, ay, n, az, aA, aB, aC, Z, aD, aE, aF int32
	var aG, aH, d int32
	_ = ab
	aa = m.G0
	b = aa - 48
	m.G0 = b
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto l
	}
	o = E
m:
	p = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if F == -1 {
		goto n
	}
	q = F + p
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G == l1 {
		s = q
		goto f
	}
	f = q
	g = G
o:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae != o {
		goto c
	}
	if g == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if H != af {
		goto c
	}
	ag = Fn28009(m, g+16, l1+16, H)
	a = m.M
	if ag == 0 {
		s = f
		goto f
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == -1 {
		goto p
	}
	r = I + p
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J != l1 {
		f = r
		g = J
		goto o
	}
	s = r
f:
	h = s
g:
	if h == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&1 != 0 {
		A = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	if K == 0 {
		goto r
	}
	i = t
	e = K
s:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj == e {
		A = i
		goto d
	}
	if i&4 == 0 {
		goto t
	}
u:
	S = 0
	if l2 == 3 {
		d = S
		goto a
	}
	Fn11552(m, c, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = S
a:
	m.G0 = b + 48
	return d
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ao&16 != 0 {
		goto h
	}
	ap = Fn9570(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		goto h
	}
	d = 0
	goto a
i:
	if l2 == 3 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	T = 0
	Fn11878(m, T, 9033444, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	d = T
	goto a
l:
	ab = Fn11774(m, l1)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = ac
	goto m
n:
	h = 0
	goto g
p:
	h = 0
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto i
d:
	if A&16 != 0 {
		goto v
	}
	goto i
r:
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	if L != 0 {
		goto x
	}
y:
	x = 0
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ai
	e = x
	goto s
x:
	u = L
z:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto A
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if N != 0 {
		u = N
		goto z
	}
	goto y
A:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ah != 1 {
		x = w
		goto j
	}
	if w != 0 {
		x = w
		goto j
	}
	goto B
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if e == 0 {
		goto C
	}
	O = 1
	if y == e {
		z = O
		goto k
	}
	P = y
D:
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if j != 0 {
		goto E
	}
F:
	if j != 0 {
		z = O
		goto k
	}
	Q = e
G:
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if y != k {
		goto H
	}
I:
	z = base.B2i32(k != 0)
k:
	R = z
J:
	if R != 0 {
		A = i
		goto d
	}
	goto u
C:
	R = 0
	goto J
E:
	if e != j {
		P = j
		goto D
	}
	goto F
H:
	if k != 0 {
		Q = k
		goto G
	}
	goto I
b:
	return 0
w:
	d = 0
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = l & 1
	if U != 0 {
		goto K
	}
	V = l
L:
	if V != 0 {
		goto M
	}
	Fn11585(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = W
	X = W & 1
N:
	if X != 0 {
		goto O
	}
	Y = B
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Y + aw<<4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ax == 12 {
		goto Q
	}
	n = C
R:
	if l2&-3 != 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if az != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA&33554431 == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	Z = 0
	Fn11878(m, Z, 8657208, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	d = Z
	goto a
K:
	ar = *(*int32)(unsafe.Add(a, _consts[121]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+l)))
	V = as
	goto L
M:
	B = l
	X = U
	goto N
O:
	au = *(*int32)(unsafe.Add(a, _consts[121]))
	av = *(*int32)(unsafe.Add(a, uint32(au+B)))
	Y = av
	goto P
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	n = ay
	goto R
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aE&2 == 0 {
		d = n
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn11872(m, 8192, 8476852, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	d = n
	goto a
}
func Fn11611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, X, b, k, s, t, l, Y, Z, u, aa, v, ab, d, e, c int32
	var w, n, f, x, g, ac, ad, y, z, A, B, o, p, C, D, E int32
	var F, h, i, ae, af, G, H, I, J, K, L, N, ag, q, ah, O int32
	var ai, P, aj, ak, al, Q, R, am, S, r, T, U, an, V, W int32
	_ = ak
	j = 0
	X = m.G0
	b = X - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == j {
		goto c
	}
	K = s
d:
	L = 2
	N = k << (uint(L) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	if ag != L {
		goto e
	}
	R = K
f:
	m.T0[R].(func(*base.Module, int32))(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if k == 1 {
		goto a
	}
	S = 4
	r = l1 + S
	T = N - S
g:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if U == 0 {
		goto a
	}
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	V = 4
	W = T - V
	if W != 0 {
		r = r + V
		T = W
		goto g
	}
a:
	m.G0 = b + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if l&1 != 0 {
		goto h
	}
	u = l
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa == 1 {
		goto j
	}
	v = 25643192
k:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	d = 2
	e = u + ab<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	c = e + k<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	if w != 0 {
		goto l
	}
	D = c
	E = j
m:
	F = D - 4
	if uint32(c) < uint32(F) {
		goto n
	}
o:
	if E == 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 3 {
		goto a
	}
	K = J
	goto d
h:
	Y = *(*int32)(unsafe.Add(a, _consts[121]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+l)))
	u = Z
	goto i
j:
	v = 25643196
	goto k
l:
	n = w
	f = c
	x = j
	g = e
r:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.T0[ac].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto s
	}
	z = x
	A = g
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto u
	}
	o = f
	p = z
v:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		n = C
		f = o
		x = p
		g = A
		goto r
	}
	D = o
	E = p
	goto m
b:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	z = 1
	A = g + 4
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	o = f + 4
	p = 1
	goto v
n:
	h = c
	i = F
w:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	G = 4
	H = h + G
	I = i - G
	if uint32(H) < uint32(I) {
		h = H
		i = I
		goto w
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto q
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ah == 1 {
		goto x
	}
	O = q + 60
y:
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 4
	aj = *(*int32)(unsafe.Add(a, uint32(q)+44))
	ak = 25638388
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(l0+ai<<(uint(P)%32)+aj<<(uint(P)%32)+32))) = al
	*(*int32)(unsafe.Add(a, _consts[111])) = l0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 2 {
		goto a
	}
	R = Q
	goto f
x:
	O = l0 + 28
	goto y
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, d, h, k, l, n, c, o, D, E, p, F, G, H, I, J int32
	var K, q, i, L, e, r, j, s, t, u, f, v, N, O, w, P int32
	var Q, R, S, T, U, x, y, V, g, W, X, Y, z, Z, aa, A int32
	var ab, B, ac, b, ad int32
	_ = Z
	C = m.G0
	d = C - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		i = l1
		goto c
	}
	if h == 10 {
		goto j
	}
	c = l1
	o = h
k:
	if o != 8 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	p = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if p == 0 {
		goto d
	}
	F = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, c, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = 0
		goto b
	}
d:
	H = Fn11640(m, c, d+15)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if J != 1 {
		e = c
		r = H
		goto e
	}
	Fn11659(m, 9273839, c, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = -1
	if l0 == c {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = q
b:
	m.G0 = d + 16
	return b
f:
	Fn11874(m, 1, 8633448, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 4 {
		y = l2
		goto g
	}
	if j == 10 {
		goto l
	}
	f = l2
	v = j
m:
	if v != 8 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	w = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if w == 0 {
		goto h
	}
	P = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, e, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = 0
		goto b
	}
h:
	R = Fn11640(m, f, d+14)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if T != 1 {
		g = R
		goto i
	}
	Fn11659(m, 9273839, e, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = -1
	if l0 == e {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = x
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	e = i
	r = L
	goto e
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if n == 4 {
		i = l
		goto c
	}
	c = l
	o = n
	goto k
a:
	return 0
i:
	if g == 0 {
		goto n
	}
	if l0 == e {
		goto o
	}
p:
	if g == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ac = base.I32_rem_s(r, g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	b = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	g = V
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 4 {
		y = t
		goto g
	}
	f = t
	v = u
	goto m
n:
	W = *(*int32)(unsafe.Add(a, _consts[44]))
	if W == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if X&1 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	z = 0
	Z = Fn10008(m, Y, z, 8633448, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = -1
	if l0 == e {
		b = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = A
	goto b
o:
	Fn11805(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	b = B
	goto b
}
func Fn11721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, G, b, u, c, l, d, v, w, x, f, n, j, H, g, y int32
	var I, J, z, K, A, o, p, q, r, B, L, s, C, t, e, i int32
	var N, O, D, E, P, Q, F, h int32
	k = 0
	G = m.G0
	b = G - 1024
	m.G0 = b
	u = l2 - 1
	if uint32(l3-l0) <= uint32(u) {
		goto b
	}
	c = l2 + 1
	l = -1024
c:
	d = b + l
	*(*int32)(unsafe.Add(a, uint32(d+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1024))) = c
	v = l + 32
	if v != 0 {
		l = v
		goto c
	}
	w = 3
	x = l2 & w
	if uint32(w) <= uint32(u) {
		goto d
	}
	p = k
e:
	q = l2 - p
	r = l1 + p
	B = x
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(b+L<<2))) = q
	s = 1
	C = B - s
	if C != 0 {
		q = q - s
		r = r + s
		B = C
		goto f
	}
g:
	t = l3 - l2
	if uint32(t) < uint32(l0) {
		goto h
	}
	e = l0
i:
	i = 0
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
	if N != O {
		goto k
	}
	D = i + 1
	if l2 != D {
		i = D
		goto j
	}
	h = e
a:
	m.G0 = b + 1024
	return h
b:
	h = k
	goto a
d:
	f = l2
	n = k
l:
	j = l1 + n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b+H<<(uint(g)%32)))) = f
	y = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	*(*int32)(unsafe.Add(a, uint32(b+I<<(uint(g)%32)))) = f - y
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	*(*int32)(unsafe.Add(a, uint32(b+J<<(uint(g)%32)))) = f - g
	z = 3
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j+z))))
	*(*int32)(unsafe.Add(a, uint32(b+K<<(uint(g)%32)))) = f - z
	A = 4
	o = n + A
	if l2&-4 != o {
		f = f - A
		n = o
		goto l
	}
	if x == 0 {
		goto g
	}
	p = o
	goto e
h:
	h = 0
	goto a
m:
	h = E
	goto a
k:
	if l2 == i {
		goto n
	}
	E = 0
	if e == t {
		h = E
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+l2))))
	Q = *(*int32)(unsafe.Add(a, uint32(b+P<<2)))
	F = e + Q
	if uint32(F) <= uint32(t) {
		e = F
		goto i
	}
	goto m
n:
	h = e
	goto a
}
func Fn11946(m *base.Module, l0 int32) {
	a := m.M
	var L, c, j, N, b, O, t, P, Q, k, l, R, u, n, v, f int32
	var g, S, w, T, U, x, o, y, p, h, V, z, W, A, q, B int32
	var X, Y, C, e, Z, D, r, E, aa, d, ab, F, ac, ad, G, ae int32
	var af, s, ag, ah, ai, aj, ak, al, am, H, i, an, ao, I int32
	var ap, aq, J, K int64
	_, _, _ = P, ae, aj
	L = m.G0
	c = L - 16
	m.G0 = c
	j = l0 + 108
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = Fn11712(m, N, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto h
	}
	k = t
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(R|k)<<2)))
	if u == -1 {
		goto j
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == b {
		p = n
		goto d
	}
	f = n
	g = v
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if S != k {
		goto b
	}
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != T {
		goto b
	}
	U = Fn28009(m, g+16, b+16, w)
	a = m.M
	if U == 0 {
		p = f
		goto d
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto l
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != b {
		f = o
		g = y
		goto k
	}
	p = o
d:
	h = p
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 10 {
		goto m
	}
	J = 1
n:
	if h != 0 {
		goto o
	}
	K = 0
p:
	if K == 0 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	C = Y + 2
	e = Fn9494(m, 1, B, C&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + C
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	D = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != 0 {
		goto r
	}
s:
	E = D + r
	aa = 8236
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(aa)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = ab + 1
	if F != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	Fn28045(m, d)
	a = m.M
c:
	ae = Fn11293(m, j, b, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ag&64 == 0 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = Fn11293(m, l0+152, ai, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn28045(m, b)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if an&64 != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	Fn28045(m, i)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.G0 = c + 16
	return
a:
	return
h:
	P = Fn11774(m, b)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = Q
	goto i
j:
	h = 0
	goto e
l:
	h = 0
	goto e
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	J = ap ^ 7741528756228220275 | (aq ^ 25961)
	goto n
o:
	K = J
	goto p
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	W = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if W&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	goto c
x:
	A = 6
	goto y
r:
	base.MemoryCopy(m, D, q+16, r)
	goto s
t:
	base.MemoryCopy(m, E+2, d+16, F)
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	goto w
}
func Fn12065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Q, c, R, u, v, e, w, b, x, y, z, A, f, g, l int32
	var S, B, C, D, h, i, n, E, F, G, H, I, j, J, o, p int32
	var q, r, K, L, T, k, U, N, O, V, s, P, W, X, Y, Z int32
	var d int32
	var aa int64
	t = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if l2 != 0 {
		goto c
	}
	u = 0
d:
	v = 8192
	e = m.Gophper.User_get(m, l0, l1, l2, u, int32(25671552), v)
	a = m.M
	if uint32(v) < uint32(e) {
		goto e
	}
	w = e
f:
	if e < 0 {
		goto g
	}
	b = w
h:
	if b < 0 {
		goto i
	}
	z = 29
	if b == 0 {
		d = z
		goto a
	}
	A = 25671552
	f = A
	g = t
	l = c
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	S = Fn28022(m, f)
	a = m.M
	if 2 < uint32(g) {
		goto k
	}
	B = 1
	C = S + f + B
	if uint32(C) < uint32(b+A) {
		f = C
		g = g + B
		l = l + 4
		goto j
	}
k:
	if uint32(g) < 3 {
		d = z
		goto a
	}
	D = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != 0 {
		goto l
	}
	I = D
m:
	j = (b + 25671555) & -4
	J = 2
	if 25687936 < uint32(j+I<<(uint(J)%32)+base.B2i32(i != 0)<<(uint(J)%32)+4) {
		d = 68
		goto a
	}
	o = 0
	if i == o {
		s = o
		goto b
	}
	p = h
	q = 1
	r = j
n:
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	K = 44
	L = Fn28014(m, p, K)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if T == K {
		goto o
	}
	k = 0
p:
	if k == 0 {
		s = q
		goto b
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(U)
	N = 1
	O = q + N
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if V != 0 {
		p = k + N
		q = O
		r = r + 4
		goto n
	}
	s = O - 1
b:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j+s<<2))) = P
	aa = *(*int64)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = Fn28006(m, W, P, 10)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = j
	*(*int32)(unsafe.Add(a, _consts[127])) = X
	Z = 25671536
	*(*int64)(unsafe.Add(a, _consts[128])) = aa
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	d = o
a:
	m.G0 = c + 16
	return d
c:
	R = Fn28022(m, l2)
	a = m.M
	u = R
	goto d
e:
	w = -68
	goto f
g:
	b = e
	goto h
i:
	x = 0
	if b != -44 {
		goto r
	}
	y = x
s:
	d = y
	goto a
r:
	y = x - b
	goto s
l:
	n = h + 1
	E = D
	F = i
t:
	G = E + base.B2i32(F&255 == 44)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H != 0 {
		n = n + 1
		E = G
		F = H
		goto t
	}
	I = G
	goto m
o:
	k = L
	goto p
q:
	return 0
}
func Fn12336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, p, g, y, z, A, i, q, B, h, C, c, j, k int32
	var r, l, D, E, F, G, n, H, e, I, J, K, L, N, O, P int32
	var Q, s, R, t, o, u, v, d, S, T, U, f, V, W int32
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if x&524288 != 0 {
		goto f
	}
	p = 20
g:
	if p <= l2 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if z&8 != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	B = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if B != 0 {
		goto j
	}
	h = 6
k:
	if q == 0 {
		f = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < C {
		f = i
		goto b
	}
	c = i
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 38 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if E == 35 {
		goto n
	}
	n = Fn12332(m, l0, b+28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	e = Fn12333(m, l0, n, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[J].(func(*base.Module, int32))(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if L == 6 {
		d = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if h != N&h {
		goto o
	}
p:
	s = -1
	R = *(*int32)(unsafe.Add(a, uint32(e)+76))
	t = c + R
	if uint32(t) < uint32(c) {
		goto q
	}
	o = t
r:
	u = o + 20
	if uint32(u) < uint32(o) {
		goto s
	}
	v = u
t:
	d = v
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if S < 2 {
		c = d
		goto l
	}
	f = d
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if V == 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = W | h
e:
	m.G0 = b + 32
	return
f:
	p = 40
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8936540
	g = 0
	Fn12393(m, l0, 1, 114, 3, g, g, g, g, 8580673, b+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto e
	}
a:
	return
i:
	Fn12396(m, l0, 89, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
j:
	h = 4
	goto k
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	f = c
	goto b
d:
	goto w
m:
	if k != 60 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	l = 0
	Fn12393(m, l0, 1, 38, 3, r, l, l, l, 9308772, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 1
	d = c
	goto c
x:
	if k != 0 {
		goto y
	}
	f = c
	goto b
n:
	F = Fn12331(m, l0, b+28)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = c
		goto c
	}
	goto d
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = O | 8
	Fn12336(m, l0, e, l2+1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = Q & -9
	goto p
q:
	o = s
	goto r
s:
	v = s
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = f
	goto v
}
func Fn12621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, o, d, ag, J, x, y, K, ah, L, p, ai, N, z, A int32
	var B, O, aj, P, q, C, Q, D, E, R, ak, S, r, s, T, al int32
	var am, an, U, V, W, ao, F, ap, X, aq, t, Y, Z, aa, ar, as int32
	var c, u, at, g, ab, h, G, i, au, v, av, aw, ac, ax, ay, az int32
	var aA, e, H, ad, j, I, k, aB, w, aC, aD, ae, aE, aF, aG, aH int32
	var l, n, aI, aJ, aK, aL, b int32
	f = 0
	af = m.G0
	o = af + -64
	m.G0 = o
	if l2 == f {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		b = f
		goto a
	}
	if l0 == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag != 13 {
		goto j
	}
	J = 8894451
	if J == d {
		goto q
	}
	if d == 0 {
		goto r
	}
	x = J
	y = d
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K != ah {
		goto t
	}
	L = 1
	if K != 0 {
		x = x + L
		y = y + L
		goto s
	}
	p = 1
f:
	if p != 0 {
		goto k
	}
	if l1 == 0 {
		b = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai != 1 {
		b = f
		goto a
	}
	N = 8827883
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == z {
		goto u
	}
	if z == 0 {
		goto v
	}
	A = N
	B = z
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if O != aj {
		goto x
	}
	P = 1
	if O != 0 {
		A = A + P
		B = B + P
		goto w
	}
	q = 1
g:
	if q == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = 9005980
	if C == Q {
		goto y
	}
	if C == 0 {
		goto z
	}
	D = C
	E = Q
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if R != ak {
		goto B
	}
	S = 1
	if R != 0 {
		D = D + S
		E = E + S
		goto A
	}
	r = 1
h:
	if r == 0 {
		goto b
	}
k:
	b = 1
a:
	m.G0 = o - -64
	return b
b:
	b = 0
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if T == 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 105 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if am != 100 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if an != 0 {
		goto c
	}
	U = Fn28015(m, T, 8709409)
	a = m.M
	V = 0
	W = base.B2i32(U == V)
	if l0 == V {
		b = W
		goto a
	}
	if U != 0 {
		goto l
	}
	b = W
	goto a
q:
	p = 1
	goto f
r:
	p = 0
	goto f
t:
	p = 0
	goto f
u:
	q = 1
	goto g
v:
	q = 0
	goto g
x:
	q = 0
	goto g
y:
	r = 1
	goto h
z:
	r = 0
	goto h
B:
	r = 0
	goto h
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ao == 0 {
		goto C
	}
	if l1 == 0 {
		goto b
	}
D:
	X = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aq != 1 {
		b = X
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		b = X
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Y == 0 {
		c = t
		u = s
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Z == 0 {
		c = t
		u = s
		goto m
	}
	aa = Fn12464(m, t, Z, o, 50)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	if aa == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	c = aa
	u = as
m:
	if u != 0 {
		goto F
	}
	g = 0
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if h == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 0
	au = m.G0
	v = au - 16
	m.G0 = v
	if h == i {
		e = i
		goto d
	}
	if G == 0 {
		e = i
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av == 0 {
		e = i
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = 0
	ax = Fn12291(m, aw, G, g, c, ac)
	a = m.M
	ay = Fn12292(m, h, G, g, c, ax, v+12)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az == ac {
		e = i
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	e = aA
d:
	m.G0 = v + 16
	if e != 0 {
		n = e
		goto i
	}
o:
	H = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad == H {
		n = H
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	if j == 0 {
		n = H
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = 0
	aB = m.G0
	w = aB - 16
	m.G0 = w
	if j == k {
		l = k
		goto e
	}
	if I == 0 {
		l = k
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aC == 0 {
		l = k
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = 0
	aE = Fn12291(m, aD, I, g, c, ae)
	a = m.M
	aF = Fn12292(m, j, I, g, c, aE, w+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aG == ae {
		l = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	l = aH
e:
	m.G0 = w + 16
	n = l
i:
	if c == o {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == aI {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[aJ].(func(*base.Module, int32))(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto n
	}
p:
	if n == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if aL != 2 {
		goto b
	}
	goto k
c:
	if l0 == 0 {
		goto b
	}
	goto l
C:
	F = 0
	if l1 == F {
		b = F
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ap == 0 {
		b = F
		goto a
	}
	goto D
n:
	return 0
E:
	b = -1
	goto a
F:
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = at
	goto G
}
func Fn13208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, D, g, c, E, p, n, o, F, G, q, H, r, s, t, u int32
	var I, d, J, K, v, L, N, j, O, k, P, w, Q, x, y, R int32
	var S, z, T, l, U, h, V, W, e, X, Y, A, Z, aa, f, ab int32
	var ac, ad, ae, af, ag, ah, ai, B, aj, ak, al, C, am, an, b int32
	_, _, _, _ = J, X, ab, ag
	i = 0
	D = m.G0
	g = D - 48
	m.G0 = g
	c = -1
	if l0 == i {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 0 {
		b = c
		goto a
	}
	p = 8709409
	if l1 != p {
		goto e
	}
f:
	t = 0
g:
	u = t
h:
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
k:
	if j == 0 {
		l = i
		goto c
	}
	if j == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = O
m:
	if k == 0 {
		l = i
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch P {
	case 0, 3, 7:
		l = i
		goto c
	case 1:
		x = i
		goto d
	case 2:
		goto n
	case 4, 5:
		goto o
	default:
		b = c
	}
a:
	m.G0 = g + 48
	return b
e:
	if l1 == 0 {
		goto p
	}
	n = l1
	o = p
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[130]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))))
	r = G - H
	if r != 0 {
		t = r
		goto g
	}
	s = 1
	if q != 0 {
		n = n + s
		o = o + s
		goto q
	}
	goto f
p:
	u = -1
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = 9350596
	d = 0
	J = Fn12280(m, d, d, d, I, d, 25, 1, 3, d, d, d, d, d, 8580673, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = c
		goto a
	}
b:
	return 0
o:
	Fn13189(m, l0, 1, 9350945)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	b = c
	goto a
c:
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	h = m.T0[U].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if h == 0 {
		goto r
	}
	A = Fn12689(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = Fn12593(m, af, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn12685(m, ai, 9139490)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if B < 0 {
		b = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	C = Fn12685(m, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if C < 0 {
		b = c
		goto a
	}
	b = B + l + C
	goto a
j:
	j = 0
	goto k
l:
	k = 0
	goto m
d:
	y = Fn13196(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if y < 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = Fn12685(m, S, 9156401)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if z < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	l = y + x + z
	goto c
n:
	w = Fn13205(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if w < 0 {
		b = c
		goto a
	}
	x = w
	goto d
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9349750
	e = 0
	X = Fn12280(m, e, e, e, W, e, 25, 2, 3, e, e, e, e, e, 8580673, g+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = c
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9349750
	f = 0
	ab = Fn12280(m, f, f, f, aa, f, 25, 2, 3, f, f, f, f, f, 8580673, g+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[ad].(func(*base.Module, int32))(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = c
	goto a
}
func Fn13241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, J, K, k, l, h, t, L, i, N, O, n, o, p, q int32
	var u, P, v, g, Q, e, w, x, f, y, z, A, B, r, R, S int32
	var C, T, U, V, W, b, X, D, E, Y, Z, aa, F, G, ab, ac int32
	var ad, ae, af, ag, H, I, ah, c int32
	var s int64
	j = 0
	d = -1
	if l1 == j {
		c = d
		goto a
	}
	if l0 == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J != 18 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K != 1 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto i
	}
	x = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= x {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U != 18 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == 18 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	b = m.T0[W].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto e
	}
	E = Fn12689(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if E != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	return -1
a:
	return c
f:
	c = 0
	goto a
i:
	l = j
	h = k
	t = j
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(L+l)))
	if i == 0 {
		e = h
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if N != 18 {
		e = h
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != l1 {
		e = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == o {
		goto o
	}
	if n == 0 {
		goto p
	}
	if o == 0 {
		goto q
	}
	p = n
	q = o
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if u != P {
		goto s
	}
	v = 1
	if u != 0 {
		p = p + v
		q = q + v
		goto r
	}
	g = 1
c:
	if g != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Q
d:
	w = t + 1
	if w < e {
		l = l + 4
		h = e
		t = w
		goto n
	}
	x = e
	goto j
o:
	g = 1
	goto c
p:
	g = 0
	goto c
q:
	g = 0
	goto c
s:
	g = 0
	goto c
k:
	if f <= 0 {
		goto t
	}
	if 9999999 < uint32(f) {
		c = d
		goto a
	}
	y = 10000000
	z = 1
	A = int32(uint32(f+z) >> (uint(z) % 32))
	if uint32(y-A) < uint32(f) {
		goto u
	}
	B = A + f
v:
	r = B
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, _consts[132]))
	C = m.T0[S].(func(*base.Module, int32, int32) int32)(m, R, r<<2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if C == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto l
t:
	r = 10
	goto w
u:
	B = y
	goto v
b:
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ah+I<<2))) = H
	goto f
m:
	H = l2
	goto g
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if F == 0 {
		goto h
	}
	G = Fn12689(m, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return -1
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	H = b
	goto g
}
func Fn13364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, z, h, i, j, A, k, B, C, l, n, D, o, f, e int32
	var p, q, E, r, F, G, s, H, g, I, t, c, J, u, K, v int32
	var L, w, N, x, y, O, P, Q, R, S int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if 14 <= d {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
		h = int32(int64(z) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = uint16(h)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + j
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(h)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + j
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[135]))))
		*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(C)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
		n = int32(uint32(l3&65535) >> (uint(16-l) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = uint16(n)
		f = n
		e = l - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))))
		o = int32(int64(D) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = uint16(o)
		f = o
		e = d + 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = e
	if 9 <= e {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + q
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(p+E))) = uint8(f)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[135]))))
		*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(G)
	} else {
		if e <= 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(s+H))) = uint8(f)
		}
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = uint16(g)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))) = (I-c)&7 + c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+J))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	L = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+K))) = uint8(L)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+N))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+O))) = uint8(P)
	if b == g {
	} else {
		if b == 0 {
		} else {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			base.MemoryCopy(m, Q+R, l1, b)
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + b
	return
}
func Fn13502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, e, O, P, g, s, aD, t, aE, Q, R, aF, S, T, h int32
	var u, aG, v, aH, U, V, aI, W, X, i, w, aJ, x, aK, Y, Z int32
	var aL, aa, ab, j, y, aM, z, aN, ac, ad, aO, ae, af, k, A, aP int32
	var B, aQ, ag, ah, aR, ai, aj, l, C, aS, D, aT, ak, al, aU, am int32
	var an, n, E, aV, F, aW, ao, ap, aX, aq, ar, o, G, aY, H, aZ int32
	var as, at, a0, au, I, av, p, J, a1, K, a2, aw, ax, a3, ay, L int32
	var c, a4, az, f, q, a5, a6, a7, r, a8, a9, aA, ba, aB, bb, bc int32
	var bd, be, N, bf, d int32
	aC = m.G0
	b = aC - 80
	m.G0 = b
	e = 1
	if 79 < l1 {
		d = e
		goto b
	}
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, _consts[137]))
	if P == O {
		goto e
	}
	g = b
	s = P
j:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	t = Fn15868(m, aD)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	Q = Fn15868(m, aE)
	a = m.M
	if t != Q {
		S = Q
		goto k
	}
	R = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aF != 0 {
		g = g + R
		s = s + R
		goto j
	}
	S = t
k:
	if t-S != 0 {
		goto e
	}
	c = 25498704
a:
	if c == 0 {
		d = e
		goto b
	}
	if l2 == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = a4
m:
	if az <= 0 {
		goto f
	}
	f = 0
n:
	q = 0
	if l2 == q {
		r = q
		goto d
	}
	if f < 0 {
		r = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a5 <= f {
		r = q
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+f<<2)))
	r = a7
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a8 != a9 {
		goto o
	}
	d = e
b:
	m.G0 = b + 80
	return d
h:
	base.MemoryCopy(m, b, l0, l1)
	goto i
e:
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	if T == 0 {
		goto p
	}
	h = b
	u = T
q:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	v = Fn15868(m, aG)
	a = m.M
	aH = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	U = Fn15868(m, aH)
	a = m.M
	if v != U {
		W = U
		goto r
	}
	V = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aI != 0 {
		h = h + V
		u = u + V
		goto q
	}
	W = v
r:
	if v-W == 0 {
		c = 25498768
		goto a
	}
p:
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	if X == 0 {
		goto s
	}
	i = b
	w = X
t:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	x = Fn15868(m, aJ)
	a = m.M
	aK = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Y = Fn15868(m, aK)
	a = m.M
	if x != Y {
		aa = Y
		goto u
	}
	Z = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aL != 0 {
		i = i + Z
		w = w + Z
		goto t
	}
	aa = x
u:
	if x-aa == 0 {
		c = 25498832
		goto a
	}
s:
	ab = *(*int32)(unsafe.Add(a, _consts[140]))
	if ab == 0 {
		goto v
	}
	j = b
	y = ab
w:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	z = Fn15868(m, aM)
	a = m.M
	aN = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ac = Fn15868(m, aN)
	a = m.M
	if z != ac {
		ae = ac
		goto x
	}
	ad = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aO != 0 {
		j = j + ad
		y = y + ad
		goto w
	}
	ae = z
x:
	if z-ae == 0 {
		c = 25498896
		goto a
	}
v:
	af = *(*int32)(unsafe.Add(a, _consts[141]))
	if af == 0 {
		goto y
	}
	k = b
	A = af
z:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = Fn15868(m, aP)
	a = m.M
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ag = Fn15868(m, aQ)
	a = m.M
	if B != ag {
		ai = ag
		goto A
	}
	ah = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aR != 0 {
		k = k + ah
		A = A + ah
		goto z
	}
	ai = B
A:
	if B-ai == 0 {
		c = 25498960
		goto a
	}
y:
	aj = *(*int32)(unsafe.Add(a, _consts[142]))
	if aj == 0 {
		goto B
	}
	l = b
	C = aj
C:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = Fn15868(m, aS)
	a = m.M
	aT = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ak = Fn15868(m, aT)
	a = m.M
	if D != ak {
		am = ak
		goto D
	}
	al = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aU != 0 {
		l = l + al
		C = C + al
		goto C
	}
	am = D
D:
	if D-am == 0 {
		c = 25499024
		goto a
	}
B:
	an = *(*int32)(unsafe.Add(a, _consts[143]))
	if an == 0 {
		goto E
	}
	n = b
	E = an
F:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	F = Fn15868(m, aV)
	a = m.M
	aW = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ao = Fn15868(m, aW)
	a = m.M
	if F != ao {
		aq = ao
		goto G
	}
	ap = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aX != 0 {
		n = n + ap
		E = E + ap
		goto F
	}
	aq = F
G:
	if F-aq == 0 {
		c = 25499088
		goto a
	}
E:
	ar = *(*int32)(unsafe.Add(a, _consts[144]))
	if ar == 0 {
		goto H
	}
	o = b
	G = ar
I:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	H = Fn15868(m, aY)
	a = m.M
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	as = Fn15868(m, aZ)
	a = m.M
	if H != as {
		au = as
		goto J
	}
	at = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a0 != 0 {
		o = o + at
		G = G + at
		goto I
	}
	au = H
J:
	if H-au == 0 {
		c = 25499152
		goto a
	}
H:
	I = 0
	av = *(*int32)(unsafe.Add(a, _consts[145]))
	if av == I {
		L = I
		goto g
	}
	p = b
	J = av
K:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	K = Fn15868(m, a1)
	a = m.M
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aw = Fn15868(m, a2)
	a = m.M
	if K != aw {
		ay = aw
		goto L
	}
	ax = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a3 != 0 {
		p = p + ax
		J = J + ax
		goto K
	}
	ay = K
L:
	if K-ay != 0 {
		L = I
		goto g
	}
	L = 25499216
g:
	c = L
	goto a
f:
	bb = Fn16524(m, l2, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if bb != 0 {
		d = e
		goto b
	}
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	Fn15027(m, 8984303, 1259, 8994568)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	N = 0
	Fn15028(m, 20, 786691, N, N)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	d = N
	goto b
l:
	az = -1
	goto m
o:
	aA = f + 1
	if l2 == 0 {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = ba
N:
	if aA < aB {
		f = aA
		goto n
	}
	goto f
M:
	aB = -1
	goto N
c:
	return 0
}
func Fn13639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, c, y, z, A, f, B, C, D, E, F, g, G, l, n int32
	var H, d, I, J, h, o, p, K, i, q, L, r, N, O, P, s int32
	var Q, R, j, S, t, T, u, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, v, aj, ak, al, am, an, ao, w, ap, aq int32
	var k, ar, e int32
	_ = U
	x = m.G0
	b = x - 16
	m.G0 = b
	c = Fn16901(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	C = Fn13491(m, c, b+12, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 3 {
		goto j
	}
	t = l
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(T+t*20)+4))
	if u == 0 {
		goto e
	}
	U = Fn15654(m, c, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15013(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y*20)+4))
	aa = Fn16903(m, l1, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad*20)+4))
	Fn15665(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ag+ah*20)+4)) = 0
	Fn15013(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = v + 1
	if base.B2i32(0 < v) == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak*20)))
	Fn17095(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = an + ao*20
	*(*int32)(unsafe.Add(a, uint32(w))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	e = 1
b:
	m.G0 = b + 16
	return e
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8989168, 265, 8449393)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, 268, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = f
	goto b
i:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8989168, 270, 8449393)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 20, 247, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = g
	goto b
m:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8989168, 275, 8449393)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 20, 318, k, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = k
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if q == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+40))
	r = L
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = Fn15524(m, N, 12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = Fn15734(m, r, O, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	Fn15733(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	j = 1
f:
	if j == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = S
	goto k
d:
	j = 0
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Fn15488(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d <= 911 {
		goto q
	}
	if uint32(d-1087) < 2 {
		goto c
	}
	if d == 912 {
		goto c
	}
	goto d
q:
	if d == 6 {
		goto c
	}
	if d == 116 {
		goto c
	}
	if d != 408 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if o == h {
		i = h
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		i = h
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	i = int32(uint32(K^-1)>>2) & 1
g:
	j = i
	goto f
o:
	r = 0
	goto p
l:
	e = 0
	goto b
}
func Fn14235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, u, b, l, i, n, o, p, e, q, v, w, x, y, z, A int32
	var B, C, D, E, F, f, g, h, r, G, s, H, I, j, J, K int32
	var L, k, N, O, P, Q, R, S, t, T, U, V, W, X, c int32
	d = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == d {
		c = d
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 6 < uint32(l) {
		goto e
	}
	i = 1
	if i<<(uint(l)%32)&70 == 0 {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == n {
		f = l1
		g = i
		h = n
		goto c
	}
	p = 0
	e = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if e == p {
		f = l1
		g = i
		h = p
		goto c
	}
	q = 0
	v = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 14, b+44, l0, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	x = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 16, b+44, l0, b+28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 17, b+44, l0, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = B
	g = 0
	h = e
c:
	r = Fn14188(m, f, b+40, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= r {
		goto g
	}
f:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8980049, 79, 8625381)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 13, 524301, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 48
	return c
e:
	f = l1
	g = 1
	h = 0
	goto c
d:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8980049, 98, 8625381)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn15028(m, 13, 100, 8560508, b+16)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = q
		goto b
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Fn14178(m, 0, b+36, r, l0, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15908(m, O, 8980049, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.B2i32(k == 0)|g != 0 {
		c = k
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, b+32, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R != 0 {
		c = t
		goto b
	}
	Fn14193(m, t, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8980049, 91, 8625381)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	Fn15028(m, 13, 100, 8560508, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = 0
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s != 0 {
		goto h
	}
	goto f
	goto f
}
func Fn14481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, h, i, bs, dP, bt, dQ, bu, dR, bv, I, dS, t, bw, u, J int32
	var K, bx, by, dT, dU, L, N, O, bz, dV, dW, P, dX, dY, bA, bB int32
	var f, dZ, d0, bC, d1, bD, Q, d2, v, bE, w, R, S, bF, bG, d3 int32
	var d4, T, U, V, bH, d5, d6, W, d7, d8, bI, bJ, g, b, c, bK int32
	var bL, bM, X, Y, bN, bO, Z, aa, ab, bP, bQ, ac, ad, ae, af, bR int32
	var bS, ag, ah, ai, aj, ak, bT, bU, al, am, an, ao, ap, aq, bV, bW int32
	var ar, as, at, au, av, aw, ax, bX, bY, ay, az, aA, aB, aC, aD, bZ int32
	var b0, aE, aF, aG, aH, aI, b1, b2, aJ, aK, aL, aM, b3, b4, aN, aO int32
	var aP, b5, b6, aQ, aR, b7, b8, aS, b9, x, ca, y, cb, cc, aT, cd int32
	var aU, aV, ce, aW, aX, cf, aY, aZ, cg, ch, q, d9, ci, a0, j, cj int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ck, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, cl, es, cm, a1, et, z, cn, A, a2, a3, co, cp, eu int32
	var ev, a4, a5, a6, cq, ew, ex, a7, ey, ez, cr, cs, r, ct, cu, B int32
	var l, k, a8, eA, cv, eB, eC, n, s, C, a9, ba, D, eD, eE, bb int32
	var eF, eG, bc, eH, eI, bd, cw, eJ, eK, eL, eM, eN, eO, cx, eP, cy int32
	var be, eQ, E, cz, F, bf, bg, cA, cB, eR, eS, bh, bi, bj, cC, eT int32
	var eU, bk, eV, eW, cD, cE, o, cF, eX, cG, bl, eY, G, cH, H, bm int32
	var bn, cI, cJ, eZ, e0, bo, bp, bq, cK, e1, e2, br, e3, e4, cL, cM int32
	var e5, e6, cN, e7, e8, e9, fa, d, cO, e, cP, fb, fc, fd, fe, ff int64
	var fg, cQ, cR, cS, fh, fi, fj, fk, fl, fm, fn, fo, cT, cU, cV, cW int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, cX, cY, cZ, c0, c1, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, c2, c3, c4, c5, c6 int64
	var c7, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, c8 int64
	var c9, da, db, dc, dd, de, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, df, dg, dh, di, dj, dk, dl, dm, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, dn, do, dp, dq int64
	var dr, ds, dt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, du int64
	var dv, dw, dx, dy, dz, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, dA int64
	var dB, dC, dD, dE, gQ, gR, gS, gT, gU, gV, gW, gX, dF, dG, dH, dI int64
	var gY, gZ, g0, g1, g2, g3, dJ, dK, dL, g4, g5, g6, g7, dM, dN, g8 int64
	var g9, dO int64
	_ = eA
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != 0 {
		goto x
	}
y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bs
	return 1
z:
	Fn14384(m, l3)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if l0 != l1 {
		goto A
	}
B:
	bt = Fn14386(m, l3)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bt != 0 {
		f = bt
		goto f
	}
	if l3 != 0 {
		goto C
	}
g:
	return 0
x:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 0 {
		goto z
	}
	goto y
a:
	return 0
f:
	if h != 8 {
		goto h
	}
	if i != 8 {
		goto h
	}
	dZ = Fn14412(m, f, 16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cN = e5 * e6
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(cN)
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	d = 32
	cO = e9*fa + int64(uint64(cN)>>(uint(d)%64))
	e = 4294967295
	cP = e7*e8 + cO&e
	*(*uint32)(unsafe.Add(a, uint32(g)+4)) = uint32(cP)
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bK = base.I32_wrap_i64(int64(uint64(cP) >> (uint(d) % 64)))
	bL = bK + base.I32_wrap_i64(int64(uint64(cO)>>(uint(d)%64)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cQ = base.I64_extend_i32_u(bL) + ff*fg
	cR = fd*fe + cQ&e
	cS = fb*fc + cR&e
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(cS)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bM = base.I32_wrap_i64(int64(uint64(cQ) >> (uint(d) % 64)))
	X = bM + base.B2i32(uint32(bL) < uint32(bK))
	Y = X + base.I32_wrap_i64(int64(uint64(cR)>>(uint(d)%64)))
	bN = Y + base.I32_wrap_i64(int64(uint64(cS)>>(uint(d)%64)))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cT = base.I64_extend_i32_u(bN) + fn*fo
	cU = fl*fm + cT&e
	cV = fj*fk + cU&e
	cW = fh*fi + cV&e
	*(*uint32)(unsafe.Add(a, uint32(g)+12)) = uint32(cW)
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bO = base.B2i32(uint32(X) < uint32(bM)) + base.B2i32(uint32(Y) < uint32(X)) + base.B2i32(uint32(bN) < uint32(Y))
	Z = bO + base.I32_wrap_i64(int64(uint64(cT)>>(uint(d)%64)))
	aa = Z + base.I32_wrap_i64(int64(uint64(cU)>>(uint(d)%64)))
	ab = aa + base.I32_wrap_i64(int64(uint64(cV)>>(uint(d)%64)))
	bP = ab + base.I32_wrap_i64(int64(uint64(cW)>>(uint(d)%64)))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cX = base.I64_extend_i32_u(bP) + fx*fy
	cY = fv*fw + cX&e
	cZ = ft*fu + cY&e
	c0 = fr*fs + cZ&e
	c1 = fp*fq + c0&e
	*(*uint32)(unsafe.Add(a, uint32(g)+16)) = uint32(c1)
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bQ = base.B2i32(uint32(Z) < uint32(bO)) + base.B2i32(uint32(aa) < uint32(Z)) + base.B2i32(uint32(ab) < uint32(aa)) + base.B2i32(uint32(bP) < uint32(ab))
	ac = bQ + base.I32_wrap_i64(int64(uint64(cX)>>(uint(d)%64)))
	ad = ac + base.I32_wrap_i64(int64(uint64(cY)>>(uint(d)%64)))
	ae = ad + base.I32_wrap_i64(int64(uint64(cZ)>>(uint(d)%64)))
	af = ae + base.I32_wrap_i64(int64(uint64(c0)>>(uint(d)%64)))
	bR = af + base.I32_wrap_i64(int64(uint64(c1)>>(uint(d)%64)))
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	c2 = base.I64_extend_i32_u(bR) + fJ*fK
	c3 = fH*fI + c2&e
	c4 = fF*fG + c3&e
	c5 = fD*fE + c4&e
	c6 = fB*fC + c5&e
	c7 = fz*fA + c6&e
	*(*uint32)(unsafe.Add(a, uint32(g)+20)) = uint32(c7)
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	fO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	bS = base.B2i32(uint32(ac) < uint32(bQ)) + base.B2i32(uint32(ad) < uint32(ac)) + base.B2i32(uint32(ae) < uint32(ad)) + base.B2i32(uint32(af) < uint32(ae)) + base.B2i32(uint32(bR) < uint32(af))
	ag = bS + base.I32_wrap_i64(int64(uint64(c2)>>(uint(d)%64)))
	ah = ag + base.I32_wrap_i64(int64(uint64(c3)>>(uint(d)%64)))
	ai = ah + base.I32_wrap_i64(int64(uint64(c4)>>(uint(d)%64)))
	aj = ai + base.I32_wrap_i64(int64(uint64(c5)>>(uint(d)%64)))
	ak = aj + base.I32_wrap_i64(int64(uint64(c6)>>(uint(d)%64)))
	bT = ak + base.I32_wrap_i64(int64(uint64(c7)>>(uint(d)%64)))
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	c8 = base.I64_extend_i32_u(bT) + fX*fY
	c9 = fV*fW + c8&e
	da = fT*fU + c9&e
	db = fR*fS + da&e
	dc = fP*fQ + db&e
	dd = fN*fO + dc&e
	de = fL*fM + dd&e
	*(*uint32)(unsafe.Add(a, uint32(g)+24)) = uint32(de)
	fZ = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	f0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	f2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	f3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	f4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	f5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bU = base.B2i32(uint32(ag) < uint32(bS)) + base.B2i32(uint32(ah) < uint32(ag)) + base.B2i32(uint32(ai) < uint32(ah)) + base.B2i32(uint32(aj) < uint32(ai)) + base.B2i32(uint32(ak) < uint32(aj)) + base.B2i32(uint32(bT) < uint32(ak))
	al = bU + base.I32_wrap_i64(int64(uint64(c8)>>(uint(d)%64)))
	am = al + base.I32_wrap_i64(int64(uint64(c9)>>(uint(d)%64)))
	an = am + base.I32_wrap_i64(int64(uint64(da)>>(uint(d)%64)))
	ao = an + base.I32_wrap_i64(int64(uint64(db)>>(uint(d)%64)))
	ap = ao + base.I32_wrap_i64(int64(uint64(dc)>>(uint(d)%64)))
	aq = ap + base.I32_wrap_i64(int64(uint64(dd)>>(uint(d)%64)))
	bV = aq + base.I32_wrap_i64(int64(uint64(de)>>(uint(d)%64)))
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	ge = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	df = base.I64_extend_i32_u(bV) + gd*ge
	dg = gb*gc + df&e
	dh = f9*ga + dg&e
	di = f7*f8 + dh&e
	dj = f5*f6 + di&e
	dk = f3*f4 + dj&e
	dl = f1*f2 + dk&e
	dm = fZ*f0 + dl&e
	*(*uint32)(unsafe.Add(a, uint32(g)+28)) = uint32(dm)
	gf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	gh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	gj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	gq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	bW = base.B2i32(uint32(al) < uint32(bU)) + base.B2i32(uint32(am) < uint32(al)) + base.B2i32(uint32(an) < uint32(am)) + base.B2i32(uint32(ao) < uint32(an)) + base.B2i32(uint32(ap) < uint32(ao)) + base.B2i32(uint32(aq) < uint32(ap)) + base.B2i32(uint32(bV) < uint32(aq))
	ar = bW + base.I32_wrap_i64(int64(uint64(df)>>(uint(d)%64)))
	as = ar + base.I32_wrap_i64(int64(uint64(dg)>>(uint(d)%64)))
	at = as + base.I32_wrap_i64(int64(uint64(dh)>>(uint(d)%64)))
	au = at + base.I32_wrap_i64(int64(uint64(di)>>(uint(d)%64)))
	av = au + base.I32_wrap_i64(int64(uint64(dj)>>(uint(d)%64)))
	aw = av + base.I32_wrap_i64(int64(uint64(dk)>>(uint(d)%64)))
	ax = aw + base.I32_wrap_i64(int64(uint64(dl)>>(uint(d)%64)))
	bX = ax + base.I32_wrap_i64(int64(uint64(dm)>>(uint(d)%64)))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dn = base.I64_extend_i32_u(bX) + gs*gt
	do = gq*gr + dn&e
	dp = gn*gp + do&e
	dq = gl*gm + dp&e
	dr = gj*gk + dq&e
	ds = gh*gi + dr&e
	dt = gf*gg + ds&e
	*(*uint32)(unsafe.Add(a, uint32(g)+32)) = uint32(dt)
	gu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	gw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bY = base.B2i32(uint32(ar) < uint32(bW)) + base.B2i32(uint32(as) < uint32(ar)) + base.B2i32(uint32(at) < uint32(as)) + base.B2i32(uint32(au) < uint32(at)) + base.B2i32(uint32(av) < uint32(au)) + base.B2i32(uint32(aw) < uint32(av)) + base.B2i32(uint32(ax) < uint32(aw)) + base.B2i32(uint32(bX) < uint32(ax))
	ay = bY + base.I32_wrap_i64(int64(uint64(dn)>>(uint(d)%64)))
	az = ay + base.I32_wrap_i64(int64(uint64(do)>>(uint(d)%64)))
	aA = az + base.I32_wrap_i64(int64(uint64(dp)>>(uint(d)%64)))
	aB = aA + base.I32_wrap_i64(int64(uint64(dq)>>(uint(d)%64)))
	aC = aB + base.I32_wrap_i64(int64(uint64(dr)>>(uint(d)%64)))
	aD = aC + base.I32_wrap_i64(int64(uint64(ds)>>(uint(d)%64)))
	bZ = aD + base.I32_wrap_i64(int64(uint64(dt)>>(uint(d)%64)))
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	du = base.I64_extend_i32_u(bZ) + gE*gF
	dv = gC*gD + du&e
	dw = gA*gB + dv&e
	dx = gy*gz + dw&e
	dy = gw*gx + dx&e
	dz = gu*gv + dy&e
	*(*uint32)(unsafe.Add(a, uint32(g)+36)) = uint32(dz)
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	b0 = base.B2i32(uint32(ay) < uint32(bY)) + base.B2i32(uint32(az) < uint32(ay)) + base.B2i32(uint32(aA) < uint32(az)) + base.B2i32(uint32(aB) < uint32(aA)) + base.B2i32(uint32(aC) < uint32(aB)) + base.B2i32(uint32(aD) < uint32(aC)) + base.B2i32(uint32(bZ) < uint32(aD))
	aE = b0 + base.I32_wrap_i64(int64(uint64(du)>>(uint(d)%64)))
	aF = aE + base.I32_wrap_i64(int64(uint64(dv)>>(uint(d)%64)))
	aG = aF + base.I32_wrap_i64(int64(uint64(dw)>>(uint(d)%64)))
	aH = aG + base.I32_wrap_i64(int64(uint64(dx)>>(uint(d)%64)))
	aI = aH + base.I32_wrap_i64(int64(uint64(dy)>>(uint(d)%64)))
	b1 = aI + base.I32_wrap_i64(int64(uint64(dz)>>(uint(d)%64)))
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dA = base.I64_extend_i32_u(b1) + gO*gP
	dB = gM*gN + dA&e
	dC = gK*gL + dB&e
	dD = gI*gJ + dC&e
	dE = gG*gH + dD&e
	*(*uint32)(unsafe.Add(a, uint32(g)+40)) = uint32(dE)
	gQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	b2 = base.B2i32(uint32(aE) < uint32(b0)) + base.B2i32(uint32(aF) < uint32(aE)) + base.B2i32(uint32(aG) < uint32(aF)) + base.B2i32(uint32(aH) < uint32(aG)) + base.B2i32(uint32(aI) < uint32(aH)) + base.B2i32(uint32(b1) < uint32(aI))
	aJ = b2 + base.I32_wrap_i64(int64(uint64(dA)>>(uint(d)%64)))
	aK = aJ + base.I32_wrap_i64(int64(uint64(dB)>>(uint(d)%64)))
	aL = aK + base.I32_wrap_i64(int64(uint64(dC)>>(uint(d)%64)))
	aM = aL + base.I32_wrap_i64(int64(uint64(dD)>>(uint(d)%64)))
	b3 = aM + base.I32_wrap_i64(int64(uint64(dE)>>(uint(d)%64)))
	gW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dF = base.I64_extend_i32_u(b3) + gW*gX
	dG = gU*gV + dF&e
	dH = gS*gT + dG&e
	dI = gQ*gR + dH&e
	*(*uint32)(unsafe.Add(a, uint32(g)+44)) = uint32(dI)
	gY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	g0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	b4 = base.B2i32(uint32(aJ) < uint32(b2)) + base.B2i32(uint32(aK) < uint32(aJ)) + base.B2i32(uint32(aL) < uint32(aK)) + base.B2i32(uint32(aM) < uint32(aL)) + base.B2i32(uint32(b3) < uint32(aM))
	aN = b4 + base.I32_wrap_i64(int64(uint64(dF)>>(uint(d)%64)))
	aO = aN + base.I32_wrap_i64(int64(uint64(dG)>>(uint(d)%64)))
	aP = aO + base.I32_wrap_i64(int64(uint64(dH)>>(uint(d)%64)))
	b5 = aP + base.I32_wrap_i64(int64(uint64(dI)>>(uint(d)%64)))
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dJ = base.I64_extend_i32_u(b5) + g2*g3
	dK = g0*g1 + dJ&e
	dL = gY*gZ + dK&e
	*(*uint32)(unsafe.Add(a, uint32(g)+48)) = uint32(dL)
	g4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	b6 = base.B2i32(uint32(aN) < uint32(b4)) + base.B2i32(uint32(aO) < uint32(aN)) + base.B2i32(uint32(aP) < uint32(aO)) + base.B2i32(uint32(b5) < uint32(aP))
	aQ = b6 + base.I32_wrap_i64(int64(uint64(dJ)>>(uint(d)%64)))
	aR = aQ + base.I32_wrap_i64(int64(uint64(dK)>>(uint(d)%64)))
	b7 = aR + base.I32_wrap_i64(int64(uint64(dL)>>(uint(d)%64)))
	g6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dM = base.I64_extend_i32_u(b7) + g6*g7
	dN = g4*g5 + dM&e
	*(*uint32)(unsafe.Add(a, uint32(g)+52)) = uint32(dN)
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	b8 = base.B2i32(uint32(aQ) < uint32(b6)) + base.B2i32(uint32(aR) < uint32(aQ)) + base.B2i32(uint32(b7) < uint32(aR))
	aS = b8 + base.I32_wrap_i64(int64(uint64(dM)>>(uint(d)%64)))
	b9 = aS + base.I32_wrap_i64(int64(uint64(dN)>>(uint(d)%64)))
	dO = g8*g9 + base.I64_extend_i32_u(b9)
	*(*uint32)(unsafe.Add(a, uint32(g)+56)) = uint32(dO)
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = base.I32_wrap_i64(int64(uint64(dO)>>(uint(d)%64))) + (base.B2i32(uint32(aS) < uint32(b8)) + base.B2i32(uint32(b9) < uint32(aS)))
d:
	eL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eL ^ eM
	if l0 == f {
		goto i
	}
	eN = Fn14411(m, l0, f)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		goto i
	}
	if l3 != 0 {
		goto E
	}
j:
	return 0
A:
	if l2 != l0 {
		f = l0
		goto f
	}
	goto B
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if bu != 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bv = dR - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bv
	I = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	t = *(*int32)(unsafe.Add(a, uint32(dS+bv<<2)))
	if uint32(I) <= uint32(t) {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	u = I - t
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bw - u
	J = 1
	K = (bw - J) & 15
	if u&J == 0 {
		L = u
		N = K
		goto l
	}
	bx = 1
	by = u - bx
	if K != 0 {
		L = by
		N = K - bx
		goto l
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dU
	L = by
	N = 15
l:
	if I == t+J {
		goto k
	}
	O = N
	bz = L
G:
	if O == 0 {
		goto H
	}
	P = O - 1
I:
	if P != 0 {
		goto J
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dY
	bA = 15
K:
	bB = bz - 2
	if bB != 0 {
		O = bA
		bz = bB
		goto G
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = t
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = bu - 1
	goto g
H:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dW
	P = 15
	goto I
J:
	bA = P - 1
	goto K
b:
	if l3 != 0 {
		goto L
	}
m:
	return o
h:
	x = h + i
	if h < 16 {
		goto e
	}
	if i < 16 {
		goto e
	}
	ca = h - i
	if 2 < uint32(ca+1) {
		goto e
	}
	if ca < 0 {
		goto M
	}
	y = h
N:
	cb = 0
	cc = 16
	aT = int32(uint32(y) >> (uint(cc) % 32))
	if aT != 0 {
		goto O
	}
	cd = cb
P:
	if aT != 0 {
		goto Q
	}
	aU = y
R:
	aV = int32(uint32(aU) >> 8)
	if aV != 0 {
		goto S
	}
	ce = 0
T:
	if aV != 0 {
		goto U
	}
	aW = aU
V:
	aX = int32(uint32(aW) >> 4)
	if aX != 0 {
		goto W
	}
	cf = 0
X:
	if aX != 0 {
		goto Y
	}
	aY = aW
Z:
	aZ = int32(uint32(aY) >> 2)
	if aZ != 0 {
		goto aa
	}
	cg = 0
ab:
	if aZ != 0 {
		goto ac
	}
	ch = aY
ad:
	q = Fn14386(m, l3)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if q == 0 {
		o = p
		goto b
	}
	ci = 1
	a0 = base.B2i32(y != cb) | cd | ce | cf | cg + base.B2i32(1 < uint32(ch)) - ci
	j = ci << (uint(a0) % 32)
	if base.B2i32(h <= j)&base.B2i32(i <= j) == 0 {
		goto ae
	}
	ck = int32(4) << (uint(a0) % 32)
	ei = Fn14412(m, q, ck)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		o = p
		goto b
	}
	ek = Fn14412(m, f, ck)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		o = p
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(l2)))
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn14477(m, em, en, eo, j, h-j, i-j, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	goto d
D:
	if l3 != 0 {
		goto af
	}
n:
	return 0
af:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if bC != 0 {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bD = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	v = *(*int32)(unsafe.Add(a, uint32(d2+bD<<2)))
	if uint32(Q) <= uint32(v) {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	w = Q - v
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bE - w
	R = 1
	S = (bE - R) & 15
	if w&R == 0 {
		T = w
		U = S
		goto p
	}
	bF = 1
	bG = w - bF
	if S != 0 {
		T = bG
		U = S - bF
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d4
	T = bG
	U = 15
p:
	if Q == v+R {
		goto o
	}
	V = U
	bH = T
ah:
	if V == 0 {
		goto ai
	}
	W = V - 1
aj:
	if W != 0 {
		goto ak
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d8
	bI = 15
al:
	bJ = bH - 2
	if bJ != 0 {
		V = bI
		bH = bJ
		goto ah
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = v
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = bC - 1
	goto n
ai:
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d6
	W = 15
	goto aj
ak:
	bI = W - 1
	goto al
e:
	eq = Fn14412(m, f, x)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i <= h {
		goto an
	}
	B = h
	l = cu
	k = i
	a8 = ct
ao:
	if B <= 0 {
		goto ap
	}
	cv = r + k<<2
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	eC = Fn14389(m, r, l, k, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv))) = eC
	if B == 1 {
		goto c
	}
	n = B
	s = 0
aq:
	C = s + cv
	a9 = 4
	ba = r + s
	D = s + a8
	eD = *(*int32)(unsafe.Add(a, uint32(D+a9)))
	eE = Fn14388(m, ba+a9, l, k, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+a9))) = eE
	if n == 2 {
		goto c
	}
	bb = 8
	eF = *(*int32)(unsafe.Add(a, uint32(D+bb)))
	eG = Fn14388(m, ba+bb, l, k, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+bb))) = eG
	if uint32(n) < 4 {
		goto c
	}
	bc = 12
	eH = *(*int32)(unsafe.Add(a, uint32(D+bc)))
	eI = Fn14388(m, ba+bc, l, k, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+bc))) = eI
	if n == 4 {
		goto c
	}
	bd = 16
	cw = s + bd
	eJ = *(*int32)(unsafe.Add(a, uint32(D+bd)))
	eK = Fn14388(m, cw+r, l, k, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+bd))) = eK
	if 5 < uint32(n) {
		n = n - 4
		s = cw
		goto aq
	}
c:
	goto d
M:
	y = i
	goto N
O:
	cd = cc
	goto P
Q:
	aU = aT
	goto R
S:
	ce = 8
	goto T
U:
	aW = aV
	goto V
W:
	cf = 4
	goto X
Y:
	aY = aX
	goto Z
aa:
	cg = 2
	goto ab
ac:
	ch = aZ
	goto ad
ae:
	cj = int32(8) << (uint(a0) % 32)
	ea = Fn14412(m, q, cj)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		o = p
		goto b
	}
	ec = Fn14412(m, f, cj)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		o = p
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn14479(m, ee, ef, eg, j, h-j, i-j, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	goto d
am:
	if l3 != 0 {
		goto ar
	}
q:
	return 0
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cl != 0 {
		goto as
	}
	es = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cm = es - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cm
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	et = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	z = *(*int32)(unsafe.Add(a, uint32(et+cm<<2)))
	if uint32(a1) <= uint32(z) {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	A = a1 - z
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cn - A
	a2 = 1
	a3 = (cn - a2) & 15
	if A&a2 == 0 {
		a4 = A
		a5 = a3
		goto s
	}
	co = 1
	cp = A - co
	if a3 != 0 {
		a4 = cp
		a5 = a3 - co
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ev
	a4 = cp
	a5 = 15
s:
	if a1 == z+a2 {
		goto r
	}
	a6 = a5
	cq = a4
at:
	if a6 == 0 {
		goto au
	}
	a7 = a6 - 1
av:
	if a7 != 0 {
		goto aw
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ez
	cr = 15
ax:
	cs = cq - 2
	if cs != 0 {
		a6 = cr
		cq = cs
		goto at
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = z
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cl - 1
	goto q
au:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ex
	a7 = 15
	goto av
aw:
	cr = a7 - 1
	goto ax
an:
	B = i
	l = ct
	k = h
	a8 = cu
	goto ao
ap:
	eA = Fn14389(m, r, l, k, 0)
	a = m.M
	goto c
i:
	o = 1
	goto b
E:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cx != 0 {
		goto ay
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cy = eP - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cy
	be = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	E = *(*int32)(unsafe.Add(a, uint32(eQ+cy<<2)))
	if uint32(be) <= uint32(E) {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = be - E
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cz - F
	bf = 1
	bg = (cz - bf) & 15
	if F&bf == 0 {
		bh = F
		bi = bg
		goto u
	}
	cA = 1
	cB = F - cA
	if bg != 0 {
		bh = cB
		bi = bg - cA
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eS
	bh = cB
	bi = 15
u:
	if be == E+bf {
		goto t
	}
	bj = bi
	cC = bh
az:
	if bj == 0 {
		goto aA
	}
	bk = bj - 1
aB:
	if bk != 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eW
	cD = 15
aD:
	cE = cC - 2
	if cE != 0 {
		bj = cD
		cC = cE
		goto az
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = E
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cx - 1
	goto j
aA:
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eU
	bk = 15
	goto aB
aC:
	cD = bk - 1
	goto aD
L:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cF != 0 {
		goto aE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cG = eX - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cG
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	G = *(*int32)(unsafe.Add(a, uint32(eY+cG<<2)))
	if uint32(bl) <= uint32(G) {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	H = bl - G
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cH - H
	bm = 1
	bn = (cH - bm) & 15
	if H&bm == 0 {
		bo = H
		bp = bn
		goto w
	}
	cI = 1
	cJ = H - cI
	if bn != 0 {
		bo = cJ
		bp = bn - cI
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e0
	bo = cJ
	bp = 15
w:
	if bl == G+bm {
		goto v
	}
	bq = bp
	cK = bo
aF:
	if bq == 0 {
		goto aG
	}
	br = bq - 1
aH:
	if br != 0 {
		goto aI
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e4
	cL = 15
aJ:
	cM = cK - 2
	if cM != 0 {
		bq = cL
		cK = cM
		goto aF
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = G
	goto m
aE:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cF - 1
	goto m
aG:
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e2
	br = 15
	goto aH
aI:
	cL = br - 1
	goto aJ
}
func Fn14664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, f, A, B, r, C, s, D, E, i, F, G, t, H, h int32
	var I, J, u, K, L, o, N, p, O, v, k, P, w, Q, R, b int32
	var g, j, S, T, U, x, V, W, X, Y, l, Z, aa, ab, ac, q int32
	var ad, n, ae, af, ag, ah, ai, y, aj, d, e, ak, al int32
	_, _, _ = D, Q, ak
	c = 0
	z = m.G0
	f = z - 4096
	m.G0 = f
	if l0 == c {
		goto h
	}
	if l2&1 == 0 {
		h = l0
		goto d
	}
	r = Fn14296(m, 23331388)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	D = Fn14304(m, r, 130, s, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = r
i:
	if i == 0 {
		goto j
	}
	if l0 == i {
		h = i
		goto d
	}
	b = i
	g = c
c:
	j = Fn14306(m, l1, f, 4096)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j <= 0 {
		goto k
	}
	X = Fn14309(m, b, f, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == j {
		goto c
	}
e:
	d = b
	e = 0
b:
	if l0 != d {
		goto l
	}
f:
	m.G0 = f + 4096
	return e
m:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8986514, 66, 8460260)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 46, 524320, y, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = h
	e = c
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 522 {
		b = h
		g = c
		goto c
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	K = Fn14304(m, l1, 129, u, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		b = h
		g = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		b = h
		g = c
		goto c
	}
	if o == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
o:
	if p == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+16))
	v = O
q:
	if v&2097152 == 0 {
		b = h
		g = c
		goto c
	}
	k = Fn14296(m, 23331388)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	w = 0
	Q = Fn14304(m, k, 130, w, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = k
	g = k
	goto c
h:
	A = Fn14296(m, 23331500)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		i = A
		goto i
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8986514, 44, 8460260)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 46, 524334, t, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	e = c
	goto b
n:
	p = 0
	goto o
p:
	v = 0
	goto q
g:
	l = 1
	if l2&l != 0 {
		goto r
	}
	if g == 0 {
		d = b
		e = l
		goto b
	}
s:
	n = Fn14306(m, g, f, 4096)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if n < 0 {
		goto e
	}
	if n == 0 {
		d = b
		e = l
		goto b
	}
	af = Fn14309(m, l0, f, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == n {
		goto s
	}
	goto e
t:
	if j < 0 {
		d = b
		e = c
		goto b
	}
	goto g
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 522 {
		goto t
	}
	x = 0
	V = Fn14304(m, l1, 113, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if j != 0 {
		d = b
		e = c
		goto b
	}
	if 0 < V {
		goto g
	}
	d = b
	e = c
	goto b
r:
	Z = Fn14575(m, b, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		d = b
		e = l
		goto b
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8986514, 94, 8460260)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 46, 140, q, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = b
	e = q
	goto b
l:
	ak = Fn14297(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aD, q, aE, aF, aG, U, aH, aI, r, s, t, aJ, V, aK, u int32
	var l, W, X, Y, v, Z, aa, w, x, ab, ac, y, z, ad, A, B int32
	var ae, C, D, af, ag, ah, ai, aj, ak, al, am, aL, E, an, ao, F int32
	var ap, G, H, aq, I, J, ar, K, L, as, at, i, au, b, aM, N int32
	var n, o, av, aN, aO, c, f, aw, O, g, ax, P, j, p, k, ay int32
	var az, Q, R, aA, aP, aQ, aR, S, aB, d, e, aS, aT, aC, aU, T int32
	var aV int32
	h = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == h {
		goto g
	}
	if uint32(l1-8) < 4294967289 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 54
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI == 0 {
		d = h
		e = U
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = s - 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aJ&4 != 0 {
		goto j
	}
	if s == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(aL+t<<2)))
	an = 0
	ao = 16
	F = int32(uint32(E) >> (uint(ao) % 32))
	if F != 0 {
		goto l
	}
	ap = an
m:
	if F != 0 {
		goto n
	}
	G = E
o:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto p
	}
	aq = 0
q:
	if H != 0 {
		goto r
	}
	I = G
s:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto t
	}
	ar = 0
u:
	if J != 0 {
		goto v
	}
	K = I
w:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto x
	}
	as = 0
y:
	if L != 0 {
		goto z
	}
	at = K
A:
	i = t<<5 | base.B2i32(E != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
d:
	au = i + 1
	b = Fn15905(m, au, 8980631, 59)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if b == 0 {
		goto B
	}
	N = 1
	n = N << (uint(l1) % 32)
	o = int32(2) << (uint(l1) % 32)
	av = o - N
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	c = aO & av
	f = h
C:
	if c == 0 {
		goto D
	}
	if c&1 != 0 {
		goto E
	}
	aw = c
F:
	p = aw
	k = 0
c:
	if aG != 0 {
		goto G
	}
	ay = k
H:
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
	az = f + 1
	Q = az + l1
	R = 0
	if Q < R {
		S = R
		goto e
	}
	aA = int32(uint32(Q) >> 5)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP <= aA {
		S = R
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+aA<<2)))
	S = int32(uint32(aR)>>(uint(Q)%32)) & 1
e:
	aB = int32(int64(S<<(uint(l1)%32)) + int64(p>>1))
	if aB <= o {
		c = aB
		f = az
		goto C
	}
	d = b
	e = 121
a:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn15027(m, 8980631, e, 9101877)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aC = 0
	Fn15028(m, 3, 786691, aC, aC)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	T = d
f:
	Fn15908(m, T, 8980631, 134)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	return 0
g:
	q = Fn15905(m, 1, 8980631, 32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if q == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aF)
	return q
b:
	return 0
I:
	T = h
	goto f
h:
	d = h
	e = 42
	goto a
i:
	d = h
	e = U
	goto a
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < V {
		goto J
	}
	al = r
K:
	if s != 0 {
		goto L
	}
	am = 0
M:
	i = am
	goto d
J:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aK
	l = t
	W = r
	X = V
	Y = r
N:
	if l != 0 {
		goto O
	}
	v = -1
P:
	Z = 0
	aa = 16
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	x = int32(uint32(w) >> (uint(aa) % 32))
	if x != 0 {
		goto Q
	}
	ab = Z
R:
	ac = 0
	if x != 0 {
		goto S
	}
	y = w
T:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto U
	}
	ad = ac
V:
	if z != 0 {
		goto W
	}
	A = y
X:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto Y
	}
	ae = 0
Z:
	if B != 0 {
		goto aa
	}
	C = A
ab:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto ac
	}
	af = 0
ad:
	if D != 0 {
		goto ae
	}
	ag = C
af:
	if l != 0 {
		goto ag
	}
	ah = ab | base.B2i32(w != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ah:
	ai = (v^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		u = u + 4
		l = l - aj
		W = ai
		X = ak
		Y = v
		goto N
	}
	al = ai
	goto K
O:
	v = Y
	goto P
Q:
	ab = aa
	goto R
S:
	y = x
	goto T
U:
	ad = 8
	goto V
W:
	A = z
	goto X
Y:
	ae = 4
	goto Z
aa:
	C = B
	goto ab
ac:
	af = 2
	goto ad
ae:
	ag = D
	goto af
ag:
	ah = Z
	goto ah
L:
	am = al
	goto M
k:
	i = 0
	goto d
l:
	ap = ao
	goto m
n:
	G = F
	goto o
p:
	aq = 8
	goto q
r:
	I = H
	goto s
t:
	ar = 4
	goto u
v:
	K = J
	goto w
x:
	as = 2
	goto y
z:
	at = L
	goto A
B:
	T = 0
	goto f
ai:
	if uint32(au) < uint32(f) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return b
E:
	if c&n == 0 {
		goto ak
	}
	if uint32(l1+f+1) < uint32(i) {
		goto al
	}
	O = c & int32(uint32(av)>>(uint(N)%32))
am:
	g = O
	ax = base.B2i32(O&1 == 0)
an:
	P = 98
	if g <= 0-n {
		d = b
		e = P
		goto a
	}
	if n <= g {
		d = b
		e = P
		goto a
	}
	if ax != 0 {
		d = b
		e = P
		goto a
	}
	j = c - g
	if j == 0 {
		goto ao
	}
	if j == o {
		p = j
		k = g
		goto c
	}
	if j == n {
		p = j
		k = g
		goto c
	}
	d = b
	e = 110
	goto a
D:
	if uint32(i) <= uint32(l1+f+1) {
		goto ai
	}
	aw = 0
	goto F
ak:
	g = c
	ax = 0
	goto an
al:
	O = c - o
	goto am
ao:
	p = 0
	k = g
	goto c
aj:
	d = b
	e = 127
	goto a
G:
	ay = 0 - k
	goto H
}
func Fn14818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, al, b, D, l, E, am, F, G, n, an, ao, ap, H, g, I int32
	var aq, ar, as, at, o, au, av, aw, ax, J, p, K, ay, L, N, q int32
	var az, aA, aB, aC, O, P, r, Q, aD, R, S, s, aE, aF, T, U int32
	var V, t, W, aG, X, Y, f, e, aH, u, aI, aJ, aK, aL, v, aM int32
	var Z, h, i, w, aN, x, aO, aa, ab, aP, ac, j, y, aQ, z, aR int32
	var ad, ae, aS, af, k, A, aT, B, aU, ag, ah, aV, ai, C, aj, ak int32
	var aW, aX, aY, aZ, c int32
	d = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto d
	}
	l = l1
	E = D
l:
	am = Fn28015(m, 8767751, E)
	a = m.M
	if am == 0 {
		goto m
	}
	F = l + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		l = F
		E = G
		goto l
	}
d:
	n = 0
n:
	if n == 0 {
		goto c
	}
	an = Fn15974(m, n, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		c = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1 < uint32(H) {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if g == 0 {
		c = d
		goto a
	}
	I = 0
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq != 1 {
		o = I
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 1 {
		o = I
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = base.B2i32(at == 0)
e:
	if o != 0 {
		goto c
	}
	if H == 1 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw & -4097
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax + 1
c:
	if l1 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto f
	}
	p = l1
	K = J
p:
	ay = Fn28015(m, 8970321, K)
	a = m.M
	if ay == 0 {
		goto q
	}
	L = p + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		p = L
		K = N
		goto p
	}
f:
	q = 0
r:
	if q != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if l1 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto g
	}
	r = l1
	Q = P
u:
	aD = Fn28015(m, 8494429, Q)
	a = m.M
	if aD == 0 {
		goto v
	}
	R = r + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		r = R
		Q = S
		goto u
	}
g:
	s = 0
w:
	if s != 0 {
		goto x
	}
y:
	if l1 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto h
	}
	t = l1
	W = V
z:
	aG = Fn28015(m, 8724544, W)
	a = m.M
	if aG == 0 {
		goto A
	}
	X = t + 20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		t = X
		W = Y
		goto z
	}
h:
	f = 0
B:
	if f == 0 {
		c = 1
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch aH - 4 {
	case 0:
		goto C
	default:
		c = e
	case 2:
		goto D
	}
a:
	m.G0 = b + 16
	return c
m:
	n = l
	goto n
b:
	return 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = au | 4096
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = av + 1
	goto c
q:
	q = p
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	az = Fn15974(m, q, b+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		c = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 0 {
		goto E
	}
	O = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB&-3 | O
	goto t
E:
	O = 0
	goto F
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW & -24577
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aY | ak
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ + 1
	c = 1
	goto a
j:
	i = h
	w = 8472840
G:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	x = Fn15868(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aa = Fn15868(m, aO)
	a = m.M
	if x != aa {
		ac = aa
		goto H
	}
	ab = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aP != 0 {
		i = i + ab
		w = w + ab
		goto G
	}
	ac = x
H:
	if x-ac == 0 {
		C = 23372112
		goto k
	}
	j = h
	y = 8923677
I:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	z = Fn15868(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ad = Fn15868(m, aR)
	a = m.M
	if z != ad {
		af = ad
		goto J
	}
	ae = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aS != 0 {
		j = j + ae
		y = y + ae
		goto I
	}
	af = z
J:
	if z-af == 0 {
		C = 23372120
		goto k
	}
	k = h
	A = 8441166
K:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = Fn15868(m, aT)
	a = m.M
	aU = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ag = Fn15868(m, aU)
	a = m.M
	if B != ag {
		ai = ag
		goto L
	}
	ah = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aV != 0 {
		k = k + ah
		A = A + ah
		goto K
	}
	ai = B
L:
	if B-ai != 0 {
		c = e
		goto a
	}
	C = 23372128
k:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj == -1 {
		c = e
		goto a
	}
	ak = aj
	goto i
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != 0 {
		h = Z
		goto j
	}
	ak = 0
	goto i
N:
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	Fn15027(m, 8987195, 534, 8995961)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	v = 0
	Fn15028(m, 16, 104, v, v)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = v
	goto a
v:
	s = r
	goto w
x:
	aE = Fn14819(m, s, b+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto O
	}
P:
	goto y
O:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = T
	goto P
A:
	f = t
	goto B
D:
	aI = Fn15999(m, f, b+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto M
	}
	c = e
	goto a
C:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if u == 0 {
		c = e
		goto a
	}
	h = u
	goto j
}
func Fn15187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, t, o, u, v, i, w, c, x, y, z, j, A, e, B int32
	var C, D, k, E, p, F, G, H, I, l, J, K, L, N, O, P int32
	var Q, R, S, T, d, U, V, W, X, n, Y, q, Z, aa, ab, ac int32
	var r, ad, ae, f, af, g, h, ag int32
	var ah, ai, aj, ak, al, am, an int64
	s = m.G0
	b = s - 96
	m.G0 = b
	if l0 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = t
g:
	if o == 0 {
		goto h
	}
	c = Fn14139(m, 23377816, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	e = Fn15174(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e < 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		goto e
	}
	F = Fn14098(m, b+32, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
l:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8976739, 280, 8419899)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 123, l, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = l
c:
	if e == 0 {
		g = c
		h = f
		goto b
	}
	Fn15911(m, b+32, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = c
	h = f
b:
	Fn14193(m, g, 23377816)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 96
	return h
f:
	o = 0
	goto g
h:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8976739, 254, 8419899)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 131, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = i
		h = 0
		goto b
	}
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8976739, 263, 8419899)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 114, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = j
	h = 0
	goto b
j:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8976739, 269, 8419899)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 130, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = c
	h = k
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = Fn14098(m, b+8, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn14098(m, b+16, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = Fn14098(m, b+24, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	d = 0
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = Fn15696(m, d, d, d, d, ai, aj, ak, d, d, l7, l8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
d:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8976739, 291, 8419899)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 171, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = n
	goto c
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if ah == base.I64_extend_i32_u(e) {
		goto e
	}
	goto l
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = Fn15696(m, l1, l2, Z, aa, al, am, an, b+32, e, l7, l8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = d
		goto c
	}
	r = 0
	ad = Fn15127(m, l0, r, b+32, r, l6)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
	goto c
}
func Fn15451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, d, o, p, h, q, r, s, t, g, u, v, w, x, y int32
	var i, z, j, e, A, B, C, D, E, F, G, H, k, I, l, f int32
	var J, K, c int32
	n = m.G0
	b = n - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = Fn16137(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 != 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	E = Fn14335(m, l0, 9338101, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < E {
		goto e
	}
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	G = Fn14335(m, l0, 9339080, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto h
	}
	k = 32
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	switch l - 1034 {
	case 0:
		f = k
		goto c
	case 1:
		goto i
	default:
	}
	if l == 1087 {
		f = k
		goto c
	}
	f = 57
c:
	J = Fn15258(m, l0, d+9, f, l2+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = base.B2i32(J != 0)
	goto b
f:
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	s = Fn14335(m, l0, 9337501, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = base.B2i32(0 < s)
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	g = 0
	u = Fn14335(m, l0, 9338081, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	w = Fn14335(m, l0, 9338161, b - -64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		c = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i = 32
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	switch j - 1034 {
	case 0:
		e = i
		goto d
	case 1:
		goto m
	default:
	}
	if j == 1087 {
		e = i
		goto d
	}
	e = 57
d:
	A = Fn15258(m, l0, y, e, l2+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = g
		goto b
	}
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if r != 0 {
		goto l
	}
	goto k
m:
	e = 56
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	C = Fn14335(m, l0, 9337527, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = base.B2i32(0 < C)
	goto b
h:
	c = 0
	goto b
i:
	f = 56
	goto c
}
func Fn15668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, b, w, x, i, e, y, z, A, B, C, D, E, j, F, G int32
	var H, I, k, J, l, K, L, d, N, O, P, n, Q, o, R, S int32
	var h, p, T, U, q, V, W, f, g, X, Y, r, Z, c, s, t int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var u int64
	_, _, _ = z, D, K
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if l1 != 0 {
		goto f
	}
	w = Fn16136(m, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
g:
	e = Fn15710(m, l0, i, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	z = Fn15030(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn15706(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 1 {
		goto h
	}
	K = Fn15031(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = Fn15661(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto i
	}
	o = 0
	R = Fn15656(m, d, o, l1, -1, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = d
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		c = d
		goto c
	}
	if l5 != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if q == 0 {
		goto k
	}
	V = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, d, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	f = 180
	g = 489
e:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988551, g, 8458892)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, f, r, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = d
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s - t
	if t < s {
		goto b
	}
	Fn15660(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15879(m, 17, c, c+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn16110(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn16527(m, ae, 10073)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15908(m, c, 8988551, 1769)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
d:
	Fn15712(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.G0 = b + 48
	return ai
f:
	i = l1
	goto g
a:
	return 0
h:
	D = Fn15033(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l5 != 0 {
		goto l
	}
	j = 8991905
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = u
	F = Fn15707(m, e, b+44, 135, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 1 {
		goto d
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988551, 445, 8458892)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 180, k, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l != 0 {
		c = l
		goto c
	}
	goto b
l:
	j = 8426841
	goto m
i:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8988551, 460, 8458892)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 524294, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if p == 0 {
		goto n
	}
	T = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	f = 180
	g = 479
	goto e
n:
	f = 150
	g = 474
	goto e
k:
	f = 150
	g = 484
	goto e
}
func Fn16759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, ac, f, c, ad, ae, E, af, ag, F, ah, g, o, ai, aj, ak int32
	var h, b, G, H, t, d, u, i, I, v, J, K, p, q, L, N int32
	var al, am, O, P, w, e, x, j, Q, y, R, S, r, s, T, U int32
	var an, ao, V, z, ap, k, aq, ar, as, A, at, au, av, aw, ax, ay int32
	var W, az, X, l, aA, Y, aB, aC, Z, aD, aa, aE, aF, ab, aG, aH int32
	var aI, B, aJ, n, aK, aL, C int32
	D = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	c = Fn14198(m, 23560604)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8978623, 159, 9039326)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 34, 524301, F, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = D
b:
	Fn14193(m, c, 23560604)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14193(m, n, 23560508)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = 0
f:
	m.G0 = f + 16
	return C
k:
	g = D
l:
	o = 0
	if l2 == o {
		h = o
		goto c
	}
	if g < 0 {
		h = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai <= g {
		h = o
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+g<<2)))
	h = ak
c:
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = 8899275
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H == 0 {
		goto m
	}
	t = b + 1
	d = G
	u = 8
	i = H
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i != I {
		p = d
		q = i
		goto d
	}
	if I == 0 {
		p = d
		q = i
		goto d
	}
	if u == 0 {
		p = d
		q = i
		goto d
	}
	v = 1
	J = d + v
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 0 {
		t = t + v
		d = J
		u = u - v
		i = K
		goto n
	}
	p = J
	q = 0
d:
	L = p
	N = q
o:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N-al != 0 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if am == 0 {
		goto g
	}
	V = 10
	z = c
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + V
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	k = Fn14198(m, 23560508)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = Fn16816(m, au, l1, f+4, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if X == 0 {
		goto s
	}
	Y = X
t:
	aB = Fn16524(m, Y, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto h
	}
	Z = g + 1
	if l2 == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = aD
v:
	if aa <= Z {
		C = c
		goto f
	}
	g = Z
	goto l
a:
	return 0
j:
	if l2 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = ae
x:
	if E <= 0 {
		C = c
		goto f
	}
	goto k
w:
	E = -1
	goto x
i:
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8978623, 171, 9039326)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 34, 143, B, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = B
	goto b
y:
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8978623, 187, 9039326)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 34, 524303, ab, ab)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = k
	goto b
g:
	O = 8934678
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P == 0 {
		goto z
	}
	w = b + 1
	e = O
	x = 7
	j = P
A:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != Q {
		r = e
		s = j
		goto e
	}
	if Q == 0 {
		r = e
		s = j
		goto e
	}
	if x == 0 {
		r = e
		s = j
		goto e
	}
	y = 1
	R = e + y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S != 0 {
		w = w + y
		e = R
		x = x - y
		j = S
		goto A
	}
	r = R
	s = 0
e:
	T = r
	U = s
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U-an != 0 {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ao == 0 {
		goto i
	}
	V = 9
	z = c + 4
	goto p
m:
	L = G
	N = 0
	goto o
z:
	T = O
	U = 0
	goto B
q:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8978623, 177, 9039326)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 34, 524301, A, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = A
	goto b
r:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8978623, 181, 9039326)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 34, 524322, W, W)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = k
	goto b
h:
	goto y
s:
	l = Fn16511(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	if l == 0 {
		goto h
	}
	Y = l
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10612
	goto D
u:
	aa = -1
	goto v
}
func Fn16884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, D, E, F, p, G, H, I, q, J, K, L, r, N, s int32
	var O, P, t, Q, u, R, S, T, l, U, V, W, v, X, w, x int32
	var d, Y, Z, aa, y, n, ab, ac, z, e, A, c, ad, ae, af, ag int32
	var B, ah, ai, aj, f, g, h, i, ak, al, o, am, an, ao, C, j int32
	var ap int32
	k = 0
	b = Fn14198(m, 23566160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14113(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = Fn16151(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r == 0 {
		goto c
	}
	s = 0
	if b == s {
		goto k
	}
	u = l1 & 4096
	if u != 0 {
		goto l
	}
	if l3 != -1 {
		goto m
	}
	y = s
	n = k
n:
	if l1 != 0 {
		z = y
		e = n
		goto e
	}
	Fn14151(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 1
d:
	if j == 0 {
		goto c
	}
	return b
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8976496, 297, 9088499)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 11, 524301, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
c:
	Fn17033(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return 0
j:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8976496, 339, 8490123)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 11, 786690, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8976496, 355, 8997312)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 11, 786690, t, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	goto d
f:
	j = C
	goto d
b:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8976496, h, 8997312)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 11, i, o, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14223(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14151(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = o
	goto f
e:
	A = 524301
	c = Fn14198(m, 23330376)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	if u != 0 {
		goto g
	}
	if l3 != -1 {
		goto g
	}
	ae = Fn14136(m, c, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		B = e
		goto h
	}
	f = e
	g = c
	h = 389
	i = A
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = ac
	e = l
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn16144(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = Fn14130(m, 0, l2, l3, l1, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l != 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8976496, 362, 8997312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 11, 524301, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	goto d
m:
	w = 524301
	x = 369
	d = Fn14153(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		f = d
		g = k
		h = x
		i = w
		goto b
	}
	Z = Fn14148(m, d, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = d
		g = k
		h = x
		i = w
		goto b
	}
	y = l1
	n = d
	goto n
o:
	f = e
	g = 0
	h = 384
	i = A
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = Fn16524(m, ah, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		C = 1
		goto f
	}
	f = B
	g = c
	h = 397
	i = 524303
	goto b
g:
	Fn14135(m, c, z, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	goto h
}
func Fn17071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, v, b, l, w, x, f, y, z, c, A, B, C, g, D, E int32
	var n, F, G, H, I, o, J, K, p, q, L, N, O, P, Q, R int32
	var S, h, T, U, V, W, X, i, Y, d, Z, aa, r, ab, ac, s int32
	var ad, t, ae, af, ag, u, ah, e, ai, j int32
	k = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	l = k
g:
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if K != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8974342, 365, 8481775)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 11, 111, i, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = i
b:
	Fn14193(m, e, 23567048)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = 0
c:
	m.G0 = b + 16
	return j
f:
	l = l0
	goto g
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8974342, 329, 8481775)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 11, 786690, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = f
		goto c
	}
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8974342, 344, 8481775)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 11, 124, u, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = c
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14193(m, Z, 23567048)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r + 1
	if base.B2i32(0 < r) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	j = 1
	goto c
i:
	c = Fn14198(m, 23567048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if n == 0 {
		goto l
	}
	F = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = c
		goto d
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8974342, 340, 8481775)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 11, 126, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = c
	goto b
o:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974342, 335, 8481775)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 524301, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = g
	goto b
j:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = Fn15214(m, l1, 134, 9062501, 8639068)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn15196(m, q, b+12, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	h = k
q:
	Fn15206(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, U, 8974342, 361)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto d
	}
	goto k
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = Fn14179(m, 0, b+4, Q, 23567048)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R
	goto q
m:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8974342, 371, 8481775)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 11, 786691, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = d
	goto b
n:
	Fn15665(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn18685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, v, c, w, x, g, y, z, l, A, n, B, C, o, D, i int32
	var E, F, p, G, h, H, q, e, I, J, K, r, L, j, N, O int32
	var P, s, Q, R, k, t, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, u, d, ag, ah, f int32
	b = 0
	v = m.G0
	c = v - 80
	m.G0 = c
	w = Fn18686(m, l0, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	if l1 == q {
		f = b
		goto c
	}
	if l2 == 0 {
		f = b
		goto c
	}
	e = Fn15082(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	j = Fn15178(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if uint32(l2) <= uint32(j-1) {
		d = b
		goto b
	}
	O = Fn15089(m, e, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = b
		goto b
	}
	if h != 1048576 {
		goto h
	}
	t = 1048576
i:
	S = Fn15090(m, e, i, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = b
		goto b
	}
	U = Fn15092(m, e, c+16, c+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = b
		goto b
	}
	W = Fn15089(m, e, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = b
		goto b
	}
	Y = Fn15090(m, e, c+16, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		d = b
		goto b
	}
	aa = Fn15090(m, e, n, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = b
		goto b
	}
	ac = Fn15090(m, e, c+16, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		d = b
		goto b
	}
	ae = Fn15092(m, e, c+16, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto j
	}
k:
	d = 1
b:
	Fn15083(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15911(m, c+16, 64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = d
c:
	m.G0 = c + 80
	return f
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8985598, 139, 8778794)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 129, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = b
	goto c
e:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8985598, 143, 8778794)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 255, o, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = b
	goto c
f:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8985598, 147, 8778794)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 130, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = b
	goto c
g:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8985598, 303, 9101720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 129, r, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = b
	goto b
h:
	s = 0
l:
	Q = Fn15090(m, e, i, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = b
		goto b
	}
	k = s + h
	if uint32(k) < uint32(1048576-h) {
		s = k
		goto l
	}
	t = 1048576 - k
	goto i
j:
	base.MemoryCopy(m, l1, c+16, u)
	goto k
}
func Fn19017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, b, r, s, e, h, i, j, k, l, A, B, C, t, D int32
	var E, F, n, o, f, g, u, v, G, H, p, I, J, K, L, N int32
	var w, O, P, Q, x, R, S, T, U, V, W, q, X, Y, y, Z int32
	var aa, c int32
	d = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l0 == d {
		c = d
		goto b
	}
	r = 1
	if l1 == 0 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		c = r
		goto b
	}
	e = l1
	h = 0
	i = s
	j = d
	k = d
	l = d
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch A - 101 {
	case 0:
		goto g
	default:
		n = h
		o = j
		f = k
		g = l
	case 11:
		goto h
	}
c:
	u = e + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		e = u
		h = n
		i = v
		j = o
		k = f
		l = g
		goto f
	}
	if g != 0 {
		goto i
	}
j:
	if f == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K != 0 {
		goto l
	}
	P = Fn16010(m, f, b+12, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if x != S+U {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = 0
	Z = Fn19018(m, l0, Y, x, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
b:
	m.G0 = b + 16
	return c
d:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8965876, t, 8614689)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = 0
	goto b
o:
	if j == 0 {
		n = h
		o = e
		f = k
		g = e
		goto c
	}
	t = 267
	goto d
e:
	n = h
	o = j
	f = k
	g = l
	goto c
h:
	C = Fn28015(m, 8549721, i+1)
	a = m.M
	if C == 0 {
		goto o
	}
	goto e
g:
	B = Fn28015(m, 8407725, i+1)
	a = m.M
	if B != 0 {
		goto e
	}
	if h == 0 {
		n = e
		o = j
		f = e
		g = l
		goto c
	}
	t = 256
	goto d
a:
	return 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, G, 8977280, 601)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	I = Fn15991(m, g, l0+4, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = p
		goto b
	}
	goto j
k:
	c = 1
	goto b
l:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8977280, 612, 8531032)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 178, 8908775, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = w
	goto b
m:
	c = 0
	goto b
n:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8977280, 622, 8531032)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 158, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn19193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, C, c, D, E, F, f, g, e, G, H, I, h, J, K int32
	var L int32
	var az, N, i, j, k, O, P, l, Q, n, R, S, T, U, V, W int64
	var X, Y, o, Z, aa, ab, ac, ad, ae, p, q, r, s, af, t, u int64
	var v, ag, ah, w, ai, x, aj, ak, al, am, an, ao, ap, aq, y, ar int64
	var as, z, at, A, B, au, av, aw, ax, ay int64
	if l2 != 0 {
		goto b
	}
c:
	return 1
b:
	a = l0 + 8
	az = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(a))) = az + base.I64_extend_i32_u(l2)
	N = *(*int64)(unsafe.Add(b, uint32(a)+32))
	i = *(*int64)(unsafe.Add(b, uint32(a)+24))
	j = *(*int64)(unsafe.Add(b, uint32(a)+16))
	k = *(*int64)(unsafe.Add(b, uint32(a)+8))
	d = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if d != 0 {
		goto d
	}
	f = l1
	g = l2
	p = N
	q = k
	r = j
	s = i
e:
	e = g & 7
	G = g & -8
	H = f + G
	if G != 0 {
		goto f
	}
	av = p
	aw = q
	ax = r
	ay = s
g:
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+64, H, e)
a:
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aw
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
h:
	goto c
d:
	C = d + a + 56
	c = 8 - d
	if uint32(l2) < uint32(c) {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	O = *(*int64)(unsafe.Add(b, uint32(a)+56))
	P = O ^ N
	D = *(*int32)(unsafe.Add(b, uint32(a)+48))
	if D != 0 {
		goto l
	}
	ab = P
	ac = k
	ad = j
	ae = i
m:
	f = l1 + c
	g = l2 - c
	p = ab
	q = ac ^ O
	r = ad
	s = ae
	goto e
i:
	if l2 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d + l2
	goto h
n:
	base.MemoryCopy(m, C, l1, l2)
	goto o
j:
	base.MemoryCopy(m, C, l1, c)
	goto k
l:
	E = D
	l = P
	Q = k
	n = j
	R = i
p:
	S = l + R
	T = Q + n
	U = T ^ base.I64_rotl(n, int64(13))
	V = S + U
	W = V ^ base.I64_rotl(U, int64(17))
	X = base.I64_rotl(l, int64(16)) ^ S
	Y = 32
	o = X + base.I64_rotl(T, Y)
	Z = base.I64_rotl(X, int64(21)) ^ o
	aa = base.I64_rotl(V, Y)
	F = E - 1
	if F != 0 {
		E = F
		l = Z
		Q = o
		n = W
		R = aa
		goto p
	}
	ab = Z
	ac = o
	ad = W
	ae = aa
	goto m
f:
	I = *(*int32)(unsafe.Add(b, uint32(a)+48))
	h = f
	af = p
	t = q
	u = r
	v = s
q:
	ag = *(*int64)(unsafe.Add(b, uint32(h)))
	ah = ag ^ af
	if I != 0 {
		goto r
	}
	z = ah
	at = t
	A = u
	B = v
s:
	au = at ^ ag
	L = h + 8
	if L != H {
		h = L
		af = z
		t = au
		u = A
		v = B
		goto q
	}
	av = z
	aw = au
	ax = A
	ay = B
	goto g
r:
	J = I
	w = ah
	ai = t
	x = u
	aj = v
t:
	ak = w + aj
	al = ai + x
	am = al ^ base.I64_rotl(x, int64(13))
	an = ak + am
	ao = an ^ base.I64_rotl(am, int64(17))
	ap = base.I64_rotl(w, int64(16)) ^ ak
	aq = 32
	y = ap + base.I64_rotl(al, aq)
	ar = base.I64_rotl(ap, int64(21)) ^ y
	as = base.I64_rotl(an, aq)
	K = J - 1
	if K != 0 {
		J = K
		w = ar
		ai = y
		x = ao
		aj = as
		goto t
	}
	z = ar
	at = y
	A = ao
	B = as
	goto s
}
func Fn20059(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, t, u, v, w, x, j, y, z, A, g, B, C, D, E int32
	var F, h, G, H, I, i, J, K, k, L, b, e, l, N, O, P int32
	var Q, R, d, n, S int32
	var o, p, q, r, f, T, U int64
	_ = H
	c = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < c {
		goto f
	}
	if l0 == 0 {
		d = c
		goto b
	}
	u = Fn19928(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[146]))
	if w != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[147]))
	k = m.T0[K].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	b = k
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	l = e & 61439
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 != 0 {
		goto h
	}
	if l&1 == 0 {
		goto e
	}
	R = e & 58861
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(R)
e:
	d = b
b:
	n = d
i:
	S = m.G0
	m.G0 = S + 32
	return n
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[148]))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(z) <= 39 {
		goto j
	}
k:
	o = *(*int64)(unsafe.Add(a, _consts[150]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[151])))
	if o-p <= q {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
c:
	A = *(*int32)(unsafe.Add(a, _consts[147]))
	g = m.T0[A].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	h = D + F
	*(*int32)(unsafe.Add(a, _consts[151])) = h
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(G) < uint32(h) {
		goto m
	}
n:
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	i = I + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = i
	J = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(i) <= uint32(J) {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = i
	b = g
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[149])) = 40
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[152])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[157]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	d = c
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[154])) = h
	goto n
h:
	N = e&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(N)
	O = Fn20060(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	Fn20047(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn20210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, t, g, e, h, u, v, w, x, y, z, c, A, B int32
	var C, D, E, F, G, H, I, i, j, J, f, k, l, n, o, K int32
	var L, N, O, p, q, P, Q, R, S, r int32
	_, _ = D, R
	s = m.G0
	b = s - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	d = Fn19949(m, 512, b+112, 8580673, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn28022(m, d)
	a = m.M
	if g <= 0 {
		goto c
	}
	e = g
d:
	h = b + 112 + e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 47 {
		goto e
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(v)
b:
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	c = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, d, 67108864, 420)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c < 0 {
		goto f
	}
	if 2 < uint32(c) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[159]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Fn19918(m, 28, 8956074, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[158]))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 8710500, 67108864, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto b
	}
	i = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 44090
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8832742
	j = 14
	Fn19918(m, j, 9006668, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	if k == 0 {
		goto i
	}
	n = k
j:
	if uint32(f) <= 76 {
		goto k
	}
	o = 0
l:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[62]))))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	N = Fn27883(m, K+24459168, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8396834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 44090
	Fn19918(m, 14, 8579304, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = j
m:
	m.G0 = b + 640
	return r
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w != 47 {
		goto n
	}
o:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(y)
	goto b
a:
	return 0
e:
	if base.B2i32(e < 2) == 0 {
		e = e - 1
		goto d
	}
	goto c
n:
	x = 46
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	goto o
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	P = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P | 1
	R = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, 2, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = p
	goto m
f:
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	if B == 27 {
		goto b
	}
	i = c
	goto h
i:
	l = 25711880
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	n = l
	goto j
k:
	o = f
	goto l
}
func Fn20254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, N, b, h, O, P, p, q, r, Q, s, t, c, R, S, u int32
	var i, T, v, j, f, w, x, k, y, z, A, B, g, C, D, l int32
	var U, V, E, d, F, G, W, H, I, J, n, K, L, e int32
	o = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	e = o
a:
	m.G0 = b + 32
	return e
b:
	p = 33
	q = 12
	r = int32(uint32(h+p) >> (uint(q) % 32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = int32(uint32(Q+p) >> (uint(q) % 32))
	if uint32(r) < uint32(s) {
		n = o
		goto c
	}
	t = l1 * 383 & 8191
	c = r
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c < R {
		goto i
	}
j:
	i = Fn20255(m, l0, c, b+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == 0 {
		goto k
	}
	j = i
	f = v
l:
	if c == 0 {
		goto m
	}
	x = f
	k = c<<12 - 34
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if j != 0 {
		e = j
		goto a
	}
	y = f + 16384
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y+t<<1))))
	if z != 0 {
		goto o
	}
p:
	if s < c {
		c = c - 1
		goto h
	}
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	e = 0
	goto a
f:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if P != 0 {
		goto b
	}
	goto g
k:
	K = 1
	if uint32(i) <= uint32(K) {
		goto q
	}
	L = i
r:
	e = L
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(S+c<<2)))
	if u != 0 {
		j = 0
		f = u
		goto l
	}
	goto j
d:
	return 0
m:
	w = f + 136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = w
	k = 0
	goto n
o:
	A = z
	B = -8193
	g = 0
	C = t
s:
	D = A & 65535
	l = k + D
	if uint32(h) < uint32(l) {
		d = g
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(l) < uint32(U) {
		d = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x+(D-1)&4095<<2)))
	if V == l1 {
		goto t
	}
	E = g
u:
	d = E
e:
	F = B + 1
	if F == 0 {
		goto v
	}
	H = 1
	I = (C + H) & 8191
	J = int32(*(*uint16)(unsafe.Add(a, uint32(y+I<<(uint(H)%32)))))
	if J != 0 {
		A = J
		B = F
		g = d
		C = I
		goto s
	}
	if d != 0 {
		n = d
		goto c
	}
	goto p
t:
	E = l
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 71118
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	G = 11
	Fn19918(m, G, 9006668, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	e = G
	goto a
q:
	L = K
	goto r
}
func Fn20298(m *base.Module, l0 int32) {
	a := m.M
	var e, k, l, n, f, i, o, b, g, p, q, r, s, t, u, v int32
	var w, x, y, h, z, A, B, C, D, E, F, G, H, I, d, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, j, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	var c int64
	_, _, _, _, _, _, _, _ = t, v, D, F, Q, S, ab, ad
	e = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < e {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	ah = m.G0
	m.G0 = ah + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n {
		goto e
	}
f:
	X = *(*int32)(unsafe.Add(a, _consts[146]))
	if X != 0 {
		goto g
	}
h:
	af = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
e:
	f = e
	i = e
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = o + f
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h != 0 {
		goto l
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if d != 0 {
		goto n
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	j = i + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < W {
		f = f + 56
		i = j
		goto i
	}
	goto f
j:
	p = *(*int32)(unsafe.Add(a, _consts[146]))
	if p != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
p:
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 25704416
		u = *(*int32)(unsafe.Add(a, _consts[151]))
		*(*int32)(unsafe.Add(a, _consts[151])) = u - r
		v = 25704452
		w = *(*int32)(unsafe.Add(a, _consts[155]))
		*(*int32)(unsafe.Add(a, _consts[155])) = w - 1
		goto q
	}
a:
	return
l:
	z = *(*int32)(unsafe.Add(a, _consts[146]))
	if z != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[H].(func(*base.Module, int32))(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
r:
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 25704416
	E = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = E - B
	F = 25704452
	G = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = G - 1
	goto s
n:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn20298(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[146]))
	if L != 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[U].(func(*base.Module, int32))(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
t:
	N = *(*int32)(unsafe.Add(a, _consts[153]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25704416
	R = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = R - O
	S = 25704452
	T = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = T - 1
	goto u
g:
	Y = *(*int32)(unsafe.Add(a, _consts[153]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 25704416
	ac = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = ac - Z
	ad = 25704452
	ae = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = ae - 1
	goto h
}
func Fn20614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, E, b, F, n, G, f, H, c, d, o, g, p, q, r, s int32
	var I, J, K, h, t, u, e, v, i, w, x, y, z, L, N, O int32
	var j, A, P, Q, B, k, R, S, C, T, U, D int32
	_, _, _ = I, L, R
	l = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = F | 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l < G {
		goto e
	}
	D = n
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = D & -131073
	m.G0 = b + 32
	return
e:
	f = l
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(H+f*24)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o <= 0 {
		goto b
	}
	g = d + 8
	p = o
	q = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14119
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if r != 0 {
		goto i
	}
	h = p
j:
	t = q + 1
	if t < h {
		g = g + 16
		p = h
		q = t
		goto h
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v <= 0 {
		goto a
	}
	i = e + 8
	w = v
	x = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14119
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if y != 0 {
		goto l
	}
	j = w
m:
	A = x + 1
	if A < j {
		i = i + 16
		w = j
		x = A
		goto k
	}
a:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14119
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if B == k {
		goto c
	}
	R = Fn20528(m, b+4, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
c:
	C = f + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C < T {
		f = C
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = U
	goto f
i:
	I = Fn20528(m, b+4, r)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(d)))
		h = K
		goto j
	}
d:
	return
l:
	L = Fn20528(m, b+4, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	j = O
	goto m
}
func Fn20643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, d, c, s, F, i, t, u, G, v, w, H, I, J, x, y int32
	var b, K, z, A, f, j, L, k, N, O, P, Q, h, B, l, R int32
	var n, S, o, p, T, q, g, r, U, V, W, X, Y int32
	var e, C, D int64
	_ = W
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if s == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = F + 12
	t = -1
f:
	u = t + 1
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != G {
		i = i + 16
		t = u
		goto f
	}
	v = u
g:
	if l2 == 0 {
		goto h
	}
	w = 0
	H = Fn20565(m, c, l2, w, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = H
	y = J
i:
	b = Fn19943(m, y, 56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
k:
	g = 0
	r = Fn20500(m, l0, g, b, x, g, g, g, 131072, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	V = 10
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = D
	W = Fn20496(m, l0, r, d+4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r != 0 {
		goto l
	}
b:
	m.G0 = d + 32
	return
e:
	v = -32768
	goto g
h:
	x = 0
	y = c
	goto i
a:
	return
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b+48))) = e
	z = b + 24
	*(*int64)(unsafe.Add(a, uint32(z))) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b+40))) = e
	*(*int64)(unsafe.Add(a, uint32(b+32))) = e
	*(*int64)(unsafe.Add(a, uint32(b+16))) = e
	A = b + 8
	*(*int64)(unsafe.Add(a, uint32(A))) = e
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == f {
		l = f
		goto c
	}
	L = Fn28022(m, j)
	a = m.M
	k = L + 1
	C = base.I64_extend_i32_u(k)
	if c != 0 {
		goto m
	}
	P = Fn19930(m, C)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
n:
	B = 0
	if h == B {
		l = B
		goto c
	}
	if k != 0 {
		goto o
	}
p:
	l = h
c:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(R+v<<4)))
	if n == 0 {
		q = f
		goto d
	}
	S = Fn28022(m, n)
	a = m.M
	o = S + 1
	p = Fn19943(m, c, base.I64_extend_i32_u(o))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if p == 0 {
		q = f
		goto d
	}
	if o != 0 {
		goto q
	}
r:
	q = p
d:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = q
	goto k
m:
	N = Fn19943(m, c, C)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
	goto n
o:
	base.MemoryCopy(m, h, j, k)
	goto p
q:
	base.MemoryCopy(m, p, n, o)
	goto r
l:
	Fn20387(m, c, r, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, e, B, C, c, o, p, D, E, F, G, H, I, J, q, K int32
	var L, N, d, O, r, P, s, t, Q, R, j, S, T, U, V, f int32
	var W, g, u, v, h, w, X, Y, x, k, y, l, Z, aa, n, ab int32
	var ac, ad, ae, i, z, af, ag, b int32
	A = m.G0
	e = A - 16
	m.G0 = e
	B = Fn20718(m, l0, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto d
	}
	c = l1
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if o == 43 {
		goto h
	}
	q = o
i:
	if q&255 == 52 {
		goto j
	}
k:
	d = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 158 {
	case 0:
		goto l
	default:
		b = d
	case 14:
		goto m
	}
a:
	m.G0 = e + 16
	return b
d:
	b = 1
	goto a
b:
	return 0
h:
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = Fn20721(m, l0, c, D, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		b = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = Fn20721(m, l0, c, G, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		b = p
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	q = J
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	L = Fn20731(m, l0, c, K, l3, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto d
	}
	goto k
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	switch W - 2 {
	case 0:
		i = f
		goto c
	case 1:
		goto n
	default:
		b = d
		goto a
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto e
	}
	b = d
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if P|32 != 105 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	j = Fn20165(m, t, r, Q, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if j == 0 {
		b = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if T&64 == 0 {
		b = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U != 5 {
		b = d
		goto a
	}
	goto e
o:
	b = d
	goto a
p:
	b = d
	goto a
c:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = Fn20718(m, l0, z, l2, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		c = z
		goto g
	}
	goto d
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u == 122 {
		i = f
		goto c
	}
	if u == 171 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	n = 0
	ab = Fn20636(m, g, e+12, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		b = n
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad != 0 {
		b = n
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = ae
	goto c
q:
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v&532480 == 0 {
		l = g
		goto f
	}
	h = g
	w = v
s:
	if w&524288 != 0 {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y != 114 {
		l = h
		goto f
	}
	x = h + 12
u:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y&532480 != 0 {
		h = k
		w = y
		goto s
	}
	l = k
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if aa != 0 {
		i = f
		goto c
	}
	goto r
t:
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = X + 8
	goto u
}
func Fn21034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, t, b, o, u, v, w, x, y, z, p, A, B, C, c, h int32
	var i, D, E, q, e, F, G, H, I, r, f, J, K, L, N, O int32
	var P, Q, g, R, S, T, s, j, U, d, V, W, X, Y int32
	var Z, aa, k int64
	var l float64
	_, _, _ = v, B, I
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l3 != 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = Fn20107(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&36 != 0 {
		goto i
	}
	if h&8 != 0 {
		goto j
	}
	i = 0
	if h&18 == i {
		f = i
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		f = i
		goto d
	}
	E = m.G0
	q = 16
	e = E - q
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	I = Fn20109(m, F, e+8, G, H)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + q
	k = aa
e:
	r = base.I32_wrap_i64(k)
	if r < 0 {
		goto f
	}
	f = r
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f < K {
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 25
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if O&1 == 0 {
		goto b
	}
	Fn20062(m, l2, 8845829, -1, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = Fn19988(m, u, 9256853, -1, o, -1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
h:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = Fn19988(m, A, 9256909, -1, p, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, f, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn20062(m, l2, W, X, 1, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	k = Z
	goto e
j:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		f = 0
		goto d
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		goto f
	}
	k = base.I64_trunc_sat_f64_s(l)
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if T&1 == 0 {
		goto b
	}
	switch g - 100 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if g == 516 {
		d = 9088135
		goto c
	}
	s = 8590136
	j = g & 255
	if 28 < uint32(j) {
		d = s
		goto c
	}
	if int32(1)<<(uint(j)%32)&21037060 != 0 {
		d = s
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[162])))
	d = U
c:
	Fn20062(m, l2, d, -1, 1, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	d = 8839872
	goto c
m:
	d = 8839561
	goto c
}
func Fn21133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, G, H, I, J, K, n, v, L, N, w, O, o, b, x, y int32
	var z, A, B, c, d, f, p, P, C, q, D, r, Q, s, i, j int32
	var k, t, E, R, S, F, T, e, U, V, g, W, u, X, h, Y int32
	l = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < l {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch J - 4 {
	case 0, 5:
		goto f
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if K <= 0 {
		goto a
	}
	n = l1 + 40
	v = l
g:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn21133(m, l0, L, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	w = v + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w < O {
		n = n + 4
		v = w
		goto g
	}
a:
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R != 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = 2
	T = base.I32_div_s(S+F, F)
	e = T << 3
	U = Fn19928(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto k
	}
l:
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	goto a
c:
	return
h:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y <= x {
		goto n
	}
	z = 4
	A = b + z
	B = 0
	c = B
	d = B
	f = x
	p = y
o:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < P {
		goto p
	}
	t = d
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto a
	}
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto r
p:
	C = 2
	q = *(*int32)(unsafe.Add(a, uint32(A+f<<(uint(C)%32))))
	D = *(*int32)(unsafe.Add(a, uint32(l2+z+c<<(uint(C)%32))))
	if q == D {
		goto s
	}
	if D < q {
		goto t
	}
	s = c
	i = d
	j = f + 1
	k = p
d:
	if j < k {
		c = s
		d = i
		f = j
		p = k
		goto o
	}
	t = i
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(A+d<<2))) = q
	r = 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	s = c + r
	i = d + r
	j = f + r
	k = Q
	goto d
t:
	s = c + 1
	i = d
	j = f
	k = p
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto a
j:
	h = l
	goto b
u:
	u = 0
	X = base.B2i32(e == u)
	if X == u {
		goto v
	}
w:
	if e == u {
		h = g
		goto b
	}
	base.MemoryCopy(m, g, l2, e)
	h = g
	goto b
k:
	g = Fn19930(m, base.I64_extend_i32_u(e))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if g != 0 {
		goto u
	}
	goto l
m:
	h = 0
	goto b
v:
	base.MemoryFill(m, g, int32(0), e)
	goto w
}
func Fn21326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, y, b, i, z, l, n, A, B, C, D, o, E, F, p, G int32
	var g, H, I, J, K, q, L, N, O, h, P, Q, R, S, T, j int32
	var U, V, W, k, X, Y, r, Z, c, s, e, f, t int32
	var u, v, w, x int64
	_, _ = E, V
	d = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	if l2 < 4 {
		o = d
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != 0 {
		goto f
	}
	l = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = Fn20547(m, l0, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= n {
		o = n
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = Fn19948(m, 8574210, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	t = 1
h:
	m.G0 = b + 16
	return t
d:
	E = Fn20151(m, l0, 3, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = Fn20147(m, l0, 23798064)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		e = d
		f = p
		goto b
	}
	g = 7
	H = Fn19928(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		e = d
		f = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[146]))
	if J != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[147]))
	r = m.T0[Y].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		e = d
		f = g
		goto b
	}
	c = r
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	e = c
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	t = f
	goto h
f:
	z = Fn28022(m, i)
	a = m.M
	l = z & 1073741823
	goto g
a:
	return 0
i:
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	q = m.T0[K].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(N) <= 19 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, _consts[150]))
	if u <= 0 {
		goto c
	}
	v = base.I64_extend_i32_s(q)
	w = int64(*(*uint32)(unsafe.Add(a, _consts[151])))
	if u-v <= w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
c:
	O = *(*int32)(unsafe.Add(a, _consts[147]))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 0 {
		e = d
		f = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[153]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	j = R + T
	*(*int32)(unsafe.Add(a, _consts[151])) = j
	U = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(U) < uint32(j) {
		goto m
	}
n:
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[155]))
	k = W + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = k
	X = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(k) <= uint32(X) {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = k
	c = h
	goto e
j:
	*(*int32)(unsafe.Add(a, _consts[149])) = 20
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[152])) = 1
	x = *(*int64)(unsafe.Add(a, _consts[157]))
	if x == 0 {
		goto c
	}
	if w < x-v {
		goto c
	}
	e = d
	f = g
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[154])) = j
	goto n
}
func Fn21829(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, a, g, b, h, e, i, d int32
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	a = int32(*(*uint8)(unsafe.Add(c, uint32(f)+uint32(_consts[163]))))
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(g)+uint32(_consts[163]))))
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[163]))))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	d = int32(*(*uint8)(unsafe.Add(c, uint32(i)+uint32(_consts[163]))))
	if d == 112 {
		goto d
	}
	switch e - 100 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 9:
		goto g
	case 12:
		goto h
	case 15:
		goto i
	}
a:
	return 0
d:
	switch e - 104 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto a
	case 4:
		goto l
	case 10:
		goto m
	case 11:
	case 12:
		goto n
	}
	if b != 102 {
		goto b
	}
	if a != 116 {
		goto b
	}
	return 23807104
n:
	if b != 102 {
		goto a
	}
	if a != 116 {
		goto a
	}
	return 23807488
m:
	if b != 116 {
		goto a
	}
	if a != 115 {
		goto a
	}
	return 23807072
l:
	if b != 100 {
		goto a
	}
	if a != 97 {
		goto a
	}
	return 23806880
k:
	if b != 109 {
		goto a
	}
	if a != 97 {
		goto a
	}
	return 23806816
j:
	if b != 116 {
		goto a
	}
	if a != 116 {
		goto a
	}
	return 23806752
b:
	if b != 109 {
		goto a
	}
	if a != 116 {
		goto a
	}
	return 23807232
i:
	if b != 109 {
		goto a
	}
	if a != 98 {
		goto a
	}
	if d != 115 {
		goto a
	}
	return 23807200
e:
	if b != 105 {
		goto a
	}
	if a != 99 {
		goto a
	}
	if d != 116 {
		goto a
	}
	return 23806560
h:
	if b != 111 {
		goto a
	}
	if a != 112 {
		goto a
	}
	if d != 51 {
		goto a
	}
	return 23807008
g:
	if b != 113 {
		goto a
	}
	if a != 116 {
		goto a
	}
	if d != 116 {
		goto a
	}
	return 23806944
f:
	if b != 116 {
		goto c
	}
	if a != 112 {
		goto c
	}
	if d == 115 {
		return 23806656
	}
c:
	if b != 105 {
		goto a
	}
	if a != 108 {
		goto a
	}
	if d != 101 {
		goto a
	}
	return 23806592
}
func Fn21847(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, l, z, d, g, A, B, n, C, D, E, h, o, e, p int32
	var F, G, H, i, I, q, J, K, L, j, N, O, r, P, Q, R int32
	var S, T, U, s, k, t, V, W, u, X, v, w, Y, Z, aa, f int32
	var ab, ac, x, ad, ae, af, ag, ah, c int32
	y = m.G0
	b = y - 16
	m.G0 = b
	l = 2
	if l0 == 0 {
		c = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		c = l
		goto b
	}
	d = l0 + 212
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = base.B2i32(uint32(B) <= uint32(A))
j:
	if n == 0 {
		goto k
	}
	P = Fn21964(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = int32(*(*int8)(unsafe.Add(a, uint32(R)+453)))
	T = Fn21394(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = T
b:
	m.G0 = b + 16
	return c
c:
	ag = Fn21849(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto b
e:
	c = 81
	goto b
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if s&96 == 32 {
		goto l
	}
	u = s
m:
	if u&352 != 96 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if X&8 == 0 {
		goto c
	}
	v = 2
	if l0 == 0 {
		f = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		f = v
		goto f
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(w)+453)))
	Z = Fn21363(m, l0, Y, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
f:
	if f != 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if af == 1 {
		goto c
	}
	goto e
i:
	n = 1
	goto j
k:
	C = Fn21348(m, d, b+12, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if uint32(o) < uint32(h) {
		goto q
	}
	e = h
r:
	p = Fn21848(m, l0, E, h, e, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21349(m, d, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto s
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i) < uint32(J) {
		goto g
	}
	K = Fn21348(m, d, b+12, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto p
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = base.B2i32(uint32(O) <= uint32(N))
v:
	if r == 0 {
		goto e
	}
	goto d
a:
	return 0
q:
	e = o
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if uint32(e) < uint32(i) {
		goto w
	}
	q = i
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = I - q
	goto t
w:
	q = e
	goto x
u:
	r = 1
	goto v
l:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	t = Fn21848(m, l0, b+8, k, k, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	u = W
	goto m
n:
	c = 0
	goto b
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if ab&16 == 0 {
		c = f
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ac&8 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21517(m, l0, 9220298, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
y:
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ad <= 0 {
		goto c
	}
	goto h
	goto h
}
func Fn22056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, h, D, p, e, q, E, r, s, F, G, H, t, I, u int32
	var v, f, i, g, j, J, K, L, k, N, O, l, w, P, Q, n int32
	var R, S, o, x, T, U, y, V, d, W, z, X, Y, Z, aa, A int32
	var ab, B, ac, c int32
	C = m.G0
	b = C - 304
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if D&8 == 0 {
		goto c
	}
	e = h + 128
g:
	q = 43
	if l1 == 0 {
		c = q
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if E == 0 {
		c = q
		goto a
	}
	r = b + 296
	s = l1 + 37
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	t = b + 28 | 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+296))
	u = 254
	v = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if uint32(u) <= uint32(v) {
		goto h
	}
	f = v
i:
	if f == 0 {
		goto d
	}
	i = t
	g = I
	j = f - 1
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[163]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L == 0 {
		goto d
	}
	k = 1
	if j != 0 {
		i = i + k
		g = g + k
		j = j - k
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	N = Fn21683(m, f+t, 7, 8431268, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	l = N + f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w == 0 {
		n = l
		goto e
	}
	if e != w+128 {
		n = l
		goto e
	}
	Fn21498(m, l0, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+292))
	n = Q
e:
	R = Fn21549(m, e, b+28, n, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y == 0 {
		goto f
	}
	if e != y+128 {
		goto f
	}
	Fn21500(m, l0, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
f:
	d = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if W&8 == d {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, _consts[164]))
	if Z <= 0 {
		c = d
		goto a
	}
m:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(A) <= 7 {
		goto n
	}
	B = 9139163
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn21525(m, l0, 8560138, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 304
	return c
p:
	c = 2
	goto a
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto p
	}
	e = p + 164
	goto g
h:
	f = u
	goto i
b:
	return 0
k:
	o = 27
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x == 0 {
		c = o
		goto a
	}
	if e != x+128 {
		c = o
		goto a
	}
	Fn21500(m, l0, 3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = o
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X <= 0 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[164]))
	if 0 < Y {
		goto m
	}
	c = d
	goto a
n:
	ab = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[165])))
	B = ab
	goto o
}
func Fn22276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, l, n, C, o, D, E, h, i, F, c, e, G, p, q int32
	var H, r, I, J, K, L, N, f, g, s, t, u, O, j, P, v int32
	var k, w, x, y, z, Q, R, S, T, d, U, V, W, X, A, Y int32
	var Z int32
	_, _ = L, V
	B = m.G0
	b = B - 1536
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if l&2 != 0 {
		goto e
	}
	if l&4 != 0 {
		d = 8875904
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if n&2 == 0 {
		goto f
	}
	C = base.I32_rem_u_s(l2, int32(3))
	o = 8892582
	if 768 < uint32(l2) {
		d = o
		goto b
	}
	if C != 0 {
		d = o
		goto b
	}
	if n != 3 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	h = int32(1) << (uint(E) % 32)
h:
	i = 3
	F = base.I32_div_u_s(l2&65535, i)
	if uint32(h*i) < uint32(l2) {
		goto i
	}
	c = F
j:
	e = c * 3
	Fn22254(m, l0, b+768, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	q = 768
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if H&32 != 0 {
		goto k
	}
	r = base.B2i32(p&2048 == 0)
l:
	if r == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	J = Fn13342(m, I, b+768, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = J
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	L = Fn22261(m, l0, l2-e, base.B2i32(K != 3))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	if c != 1 {
		goto m
	}
	w = f
	x = f
n:
	y = b + x*3
	z = b + 768 + w
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(z+1))))
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(R)
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = S | 2
	Fn22304(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = i
o:
	m.G0 = b + 1536
	return A
p:
	Fn22260(m, l0, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn22238(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if U == 3 {
		goto p
	}
	V = Fn22261(m, l0, l2, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn22242(m, l0, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	goto o
e:
	d = 8794156
	goto b
f:
	d = 9095498
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if D&67108896 != 0 {
		d = 8875904
		goto b
	}
	h = 256
	goto h
i:
	c = h
	goto j
a:
	return 0
k:
	r = base.B2i32(p&q != q)
	goto l
m:
	g = f
	s = f
q:
	t = g + b
	u = b + 768 + g
	O = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(O)
	j = 2
	P = *(*int32)(unsafe.Add(a, uint32(u+j)))
	*(*int32)(unsafe.Add(a, uint32(t+j))) = P
	v = g + 6
	k = s + j
	if c&-2 != k {
		g = v
		s = k
		goto q
	}
	if c&1 == 0 {
		goto d
	}
	w = v
	x = k
	goto n
}
func Fn22404(m *base.Module, l0 int32) {
	a := m.M
	var N, b, c, A, j, f, p, B, q, g, r, O, C, D, s, t int32
	var e, k, P, u, E, F, l, G, H, h, i, v, w, d, I, x int32
	var Q, R, S, T, U, y, z, J, K, V, W, n, o, L int32
	var X, Y, Z, aa int64
	N = m.G0
	b = N - 528
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	X = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 511 < uint32(f) {
		goto c
	}
	p = b + 16
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 24 < q {
		goto e
	}
	g = p
	r = 40 - q
f:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(O)
	C = int32(uint32(B) >> (uint(r-16) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	D = 255
	if C&D == D {
		goto g
	}
	s = g + 1
h:
	t = r - 8
	if 15 < t {
		g = s
		r = t
		goto f
	}
	e = s
	k = t - 8
i:
	if k != 0 {
		goto j
	}
	l = e
k:
	G = c + 28
	if uint32(f) <= 511 {
		goto l
	}
	n = f + j - l
	o = l
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aa
	m.G0 = b + 528
	return
c:
	p = j
	goto d
e:
	e = p
	k = 32 - q
	goto i
g:
	s = g + 2
	goto h
j:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(P)
	u = 255
	E = int32(int64(B<<(uint(8-k)%32)) | int64(int32(uint32(u)>>(uint(k)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	if E&u == u {
		goto m
	}
	F = e + 1
n:
	l = F
	goto k
m:
	F = e + 2
	goto n
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 24
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[V].(func(*base.Module, int32))(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	n = 0
	o = I
	goto a
l:
	H = l - (b + 16)
	if H == 0 {
		n = f
		o = j
		goto a
	}
	h = H
	i = f
	v = j
	w = b + 16
p:
	if uint32(h) < uint32(i) {
		goto q
	}
	d = i
r:
	if d != 0 {
		goto s
	}
t:
	I = d + v
	if uint32(h) < uint32(i) {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = T
	z = U
v:
	J = h - d
	if J != 0 {
		h = J
		i = z
		v = y
		w = d + w
		goto p
	}
	n = z
	o = y
	goto a
q:
	d = h
	goto r
s:
	base.MemoryCopy(m, v, w, d)
	goto t
u:
	y = I
	z = i - d
	goto v
b:
	return
}
func Fn22483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, y, b, z, A, B, C, D, E, F, G, d, g, H, h int32
	var i, I, J, K, j, L, k, e, l, c, n, N, O, o, P, p int32
	var Q, q, R, r, s, S, T, U, V, t, W, X, u, v, Y, w int32
	var Z int32
	var aa, ab int64
	f = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < f {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn22489(m, b, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < G {
		goto d
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(X))) = ab
	u = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if u != 0 {
		goto f
	}
g:
	Z = m.G0
	m.G0 = Z + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	d = 0
	g = f
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0+d+276)))
	h = H << 2
	i = b + 52 + h
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	K = int32(*(*int16)(unsafe.Add(a, uint32(J))))
	j = K >> (uint(B) % 32)
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	L = *(*int32)(unsafe.Add(a, uint32(h+(l0+248))))
	k = j - I
	e = k >> 31
	l = k ^ e - e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[166]))))
	if A+3 < c {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(L)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P != 0 {
		goto k
	}
	r = 2
	s = *(*int32)(unsafe.Add(a, uint32(b+92+o<<(uint(r)%32))))
	S = *(*int32)(unsafe.Add(a, uint32(s+c<<(uint(r)%32))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c+s)+1024)))
	Fn22490(m, b, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	if c != 0 {
		goto m
	}
n:
	t = g + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if t < W {
		d = d + 4
		g = t
		goto h
	}
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 6
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	p = 2
	Q = *(*int32)(unsafe.Add(a, uint32(b+108+o<<(uint(p)%32))))
	q = Q + c<<(uint(p)%32)
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	goto l
m:
	Fn22490(m, b, e^l, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = (Y + 1) & 7
	w = u
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w - 1
	goto g
o:
	w = v
	goto p
}
func Fn22699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, J, c, K, b, r, L, N, h, O, P, Q, R, S, T, i int32
	var s, t, U, j, V, d, k, u, v, w, x, W, l, e, y, n int32
	var z, X, Y, Z, aa, A, f, B, o, ab, ac, C, ad, ae, af, ag int32
	var ah, D, p, E, F, G, H, I, ai, g int32
	q = 0
	J = m.G0
	c = J - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if r == q {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L != 0 {
		d = r
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	O = *(*int32)(unsafe.Add(a, uint32(h)+24))
	P = base.I32_div_s(N, int32(8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R == 0 {
		g = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < T {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	V = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if V != 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < W {
		goto g
	}
	D = w
	p = k
	E = d
	F = u
	G = x
	H = v
h:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	I = 1
	if E == 0 {
		g = I
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai - 1
	g = I
b:
	m.G0 = c + 32
	return g
d:
	d = 0
	goto a
c:
	return 0
e:
	i = b + 32
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	t = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if t < U {
		i = i + 4
		s = t
		goto i
	}
	goto f
g:
	l = l1
	e = w
	y = 0
	n = x
j:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if e <= 0 {
		goto k
	}
	A = e
	f = n
l:
	B = 1
	o = A - B
	if int32(uint32(f)>>(uint(o)%32))&B != 0 {
		goto m
	}
n:
	C = y + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if C < ad {
		l = l + 4
		e = o
		y = C
		n = f
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = o
	p = ah
	E = ae
	F = ag
	G = f
	H = af
	goto h
k:
	X = Fn22620(m, c+12, n, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
		aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
		A = aa
		f = Z
		goto l
	}
	g = 0
	goto b
m:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ac = int32(int64(ab) | int64(int32(1)<<(uint(K)%32)))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ac)
	goto n
}
func Fn23632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, r, d, s, t, J, K, u, L, N, i, v, w, x, j int64
	var k, y, z, O, A, B, l int64
	var c, b, e, n, P, Q, C, R, g, D, o, S, E, F, T, U int32
	var G, h, V, W, H, I, p, X int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b <= 16 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b <= g {
		goto a
	}
	D = b << 1
	o = Fn25472(m, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto g
	}
h:
	F = b - g
	if F != 0 {
		goto i
	}
j:
	Fn25474(m, E)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
a:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(U)
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G <= 0 {
		p = G
		goto c
	}
	h = 0
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+c+9))))
	*(*uint8)(unsafe.Add(a, uint32(V+h))) = uint8(W)
	H = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if H < I {
		h = H
		goto k
	}
	p = I
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	return
e:
	if b <= 0 {
		goto l
	}
	q = base.I64_extend_i32_u(b)
	r = q & 3
	if 4 <= uint32(b) {
		goto m
	}
	x = f
	j = f
n:
	n = base.I32_wrap_i64(j) + c + 9
	k = j << 2
	y = x
	z = r
o:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = O<<(uint(k)%64) | y
	B = z - 1
	if B != 0 {
		n = n + 1
		k = k + 4
		y = A
		z = B
		goto o
	}
	l = A
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	p = P
	goto c
l:
	l = f
	goto d
m:
	e = c + 12
	d = 0
	s = f
	t = f
p:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	u = 4
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = J<<(uint(d)%64) | s | K<<(uint(d+u)%64) | L<<(uint(d+8)%64) | N<<(uint(d+12)%64)
	v = t + u
	w = d + 16
	if q<<2&8589934576 != w {
		e = e + 4
		d = w
		s = i
		t = v
		goto p
	}
	if r == 0 {
		l = i
		goto d
	}
	x = i
	j = v
	goto n
f:
	C = Fn25472(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	if b == 0 {
		goto a
	}
	base.MemoryFill(m, C, int32(0), b)
	goto a
b:
	return
g:
	base.MemoryCopy(m, o, E, g)
	goto h
i:
	base.MemoryFill(m, g+o, int32(0), F)
	goto j
}
func Fn24632(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, g, C, D, E, F, G, k, c int32
	var H, I, l, h, J, K, L, N, O, P, n, Q, o, R, S, T int32
	var U, V, i, W, p, X, Y, Z, aa, q, d, ab, ac, r, j, ad int32
	var ae, af, ag, ah, ai int32
	var s, e, t, u, f float64
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z
	B = m.G0
	g = B - 16
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto d
	}
	s = float64(8.64e+07)
	e = base.F64_floor(base.F64_div(l1, s))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l1), base.F64_mul(e, s)))
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto h
	}
	Fn23348(m, base.I32_trunc_sat_f64_s(e), b+12, b+7, b+6, b+5, g+14, l6)
	a = m.M
d:
	m.G0 = g + 16
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&3 != 0 {
		h = 0
		goto e
	}
	H = base.I32_rem_s(c, int32(100))
	if H != 0 {
		h = 12
		goto e
	}
	I = base.I32_rem_s(c, int32(400))
	if I != 0 {
		goto i
	}
	l = 12
j:
	h = l
e:
	J = int32(*(*int8)(unsafe.Add(a, uint32(k+23898864+h))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, c, k, G, F, E, J, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = N - P
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Q {
		goto a
	}
	if 0 < n {
		goto k
	}
	switch l3&3 - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto c
	}
	if l3&12 != 4 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	t = base.F64_sub(l1, base.F64_convert_i32_s(T))
	V = m.G0
	i = V - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < W {
		goto f
	}
	u = float64(8.64e+07)
	f = base.F64_floor(base.F64_div(t, u))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(t), base.F64_mul(f, u)))
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto l
	}
	Fn23348(m, base.I32_trunc_sat_f64_s(f), b+12, b+7, b+6, b+5, i+14, l6)
	a = m.M
f:
	m.G0 = i + 16
	p = 0
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&3 != 0 {
		j = p
		goto g
	}
	ab = base.I32_rem_s(d, int32(100))
	if ab != 0 {
		j = 12
		goto g
	}
	ac = base.I32_rem_s(d, int32(400))
	if ac != 0 {
		goto m
	}
	r = 12
n:
	j = r
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q+23898864+j))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, q, aa, Z&255, Y, ad, l6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ag - ai
a:
	m.G0 = b + 16
	return
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto d
i:
	l = 0
	goto j
k:
	switch l2&3 - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto a
	}
	o = 12
	if l2&o != o {
		goto c
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto f
m:
	r = 0
	goto n
}
func Fn24651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, w, h, x, y, l, z, A, n, B, b, C, c, d, e, o int32
	var j, i, p, D, q, E, F, r, G, H, I, J, K, L, s, N int32
	var k, t, O, u, P, f, Q, R, v int32
	_, _, _ = H, K, Q
	g = 0
	w = m.G0
	h = w - 128
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= g {
		goto d
	}
	v = g
e:
	m.G0 = h + 128
	return v
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn26705(m, h - -64, y, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = Fn26443(m, A, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	b = Fn25472(m, 644)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	f = g
b:
	Q = Fn26714(m, l)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		v = f
		goto e
	}
a:
	return 0
g:
	if o <= 0 {
		f = e
		goto b
	}
	k = e
	t = 0
h:
	Fn26696(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = t + 1
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < P {
		k = k - -64
		t = u
		goto h
	}
	f = e
	goto b
f:
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+584)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+328)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	d = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = b + 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		goto g
	}
	if o <= 0 {
		f = e
		goto b
	}
	j = 23938704
	i = e
	p = g
i:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	q = Fn26705(m, h, D, -1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	r = Fn26443(m, F, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	Fn26696(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = Fn26714(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = p + 1
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < N {
		j = j + 4
		i = i - -64
		p = s
		goto i
	}
	f = e
	goto b
j:
	H = Fn26721(m, i, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, w, x, y, z, d, A, i, j, e, B, k, C, D, l int32
	var E, n, f, F, G, H, I, J, o, K, L, N, O, P, g, Q int32
	var p, h, R, S, c, T, U, V, q, W, X, Y, Z, aa, ab, r int32
	var ac, s, t, ad, ae, af, ag, ah int32
	var u int64
	_ = ad
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	if w == 2 {
		goto b
	}
	x = Fn26563(m, 25707352)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	Fn24990(m, 15, 16958)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn25472(m, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23941868
	*(*int32)(unsafe.Add(a, _consts[168])) = d
	e = Fn24777(m, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < k {
		g = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	l = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = P
c:
	*(*int32)(unsafe.Add(a, _consts[169])) = g
	Fn26564(m, 25707352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn26696(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S <= 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
j:
	m.G0 = b + 16
	return l2
b:
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	if p <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto d
a:
	return 0
e:
	i = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, _consts[168])) = 0
	g = i
	goto c
f:
	n = l
k:
	f = Fn24781(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	o = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o != 0 {
		n = o
		goto k
	}
	goto g
l:
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	Fn24884(m, G, f, f, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aa&1 != 0 {
		goto o
	}
p:
	r = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if s < r {
		goto q
	}
	t = s >> 5
r:
	ad = Fn26711(m, l2, r, t, Z, 0, -1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.T0[ag].(func(*base.Module, int32))(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q + h
	goto j
h:
	c = Fn25472(m, 12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
t:
	U = *(*int32)(unsafe.Add(a, _consts[168]))
	Fn24887(m, U, l0, h, c, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < q {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23941208
	goto t
o:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ab)
	goto p
q:
	t = ac
	goto r
}
func Fn24836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, g, h, i, A, B, c, C, D, E, j, F, G int32
	var d, k, l, n, H, I, J, K, o, L, p, N, q, e, O, f int32
	var r, P, s, Q, R, t, S, u, T, U, V, W, X, Y, Z, v int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _, _, _, _, _, _, _ = y, J, V, Y, ac, af, ao, aq
	x = m.G0
	b = x - 144
	m.G0 = b
	y = Fn24839(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(g)
	h = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	c = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, i, l1, b+140)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+28))
	j = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, b+140)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < G {
		goto b
	}
	d = j
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if l != 0 {
		goto g
	}
	n = 9357320
h:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, d, n, b+76)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&1 != 0 {
		goto i
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if p&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = base.I32_extend16_s(o)
	if q < 0 {
		goto j
	}
	e = q >> 5
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = base.I32_extend16_s(p)
	if f < 0 {
		goto l
	}
	r = f >> 5
m:
	if e != r {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f&2 != 0 {
		goto n
	}
	s = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if R&2 != 0 {
		goto p
	}
	t = Q
q:
	S = Fn28009(m, t, s, e<<1)
	a = m.M
	if S == 0 {
		goto d
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, d, 1, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if 32 <= uint32(X) {
		goto r
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, d, 8, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if uint32(ae) < 32 {
		goto d
	}
	af = Fn24840(m, l0, l1, d, 0, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	w = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, b+140)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak <= 0 {
		d = w
		goto f
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn26714(m, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn26714(m, b+76)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
g:
	n = l
	goto h
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if L&1 == 0 {
		goto c
	}
	goto d
j:
	e = N
	goto k
l:
	r = O
	goto m
n:
	s = b + 82
	goto o
p:
	t = l1 + 6
	goto q
r:
	Y = Fn24840(m, l0, l1, d, 1, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, h, r, c, s, i, t, u, v, w, x, g, y, z, k int32
	var f, A, j, B, C, D, E, F, d, G, l, n, H, I, J, K int32
	var L, e, N, o, p, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _, _, _ = H, J, O, Q, T, V, Y, aa, ac
	q = m.G0
	b = q - 336
	m.G0 = b
	h = Fn25472(m, 220)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
f:
	m.G0 = b + 336
	return h
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 23948610
	c = b + 272
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if i == 0 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	if u != 0 {
		goto h
	}
	w = 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
b:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 24309316
	g = Fn25472(m, 220)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	e = Fn25360(m, h, l0, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+144)) = uint16(o)
	p = 24309316
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = p
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 23948492
	O = Fn26720(m, e+76, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26720(m, e+140, b+204)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+212)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 17179869200
	if g != 0 {
		goto k
	}
c:
	aa = Fn26714(m, b+204)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26714(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto f
g:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto b
h:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
i:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(z)
	k = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23948616
	f = b + 76
	A = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	j = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if j == 0 {
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if C != 0 {
		goto m
	}
	E = 72
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
d:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	d = Fn25360(m, g, b+140, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(l)
	n = 24309316
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948492
	H = Fn26720(m, d+76, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26720(m, d+140, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 0
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 34359738384
	goto j
l:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(B)
	goto d
m:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto d
k:
	T = Fn26714(m, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, b+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = Fn26714(m, b+140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	var y, z, a, b, A, B, j, k, e, f, l, r, n, s, C, D int32
	var o, p, t, q, u, g, v, E, F, w, x, d, c, G, H, h int32
	var i, I int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto e
	}
	a = l1
	b = l2
f:
	if b <= a+9 {
		goto g
	}
	B = base.I32_div_s(a+b, int32(2))
	j = 0
	k = base.B2i32(l3 == j)
	if k == j {
		goto h
	}
i:
	e = a
	f = b
j:
	l = l0
	r = e
k:
	n = r + 1
	s = l3 + l
	C = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, l+l3*e, l6)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		l = s
		r = n
		goto k
	}
	o = 1
	p = n - o
	t = s + l3*(e-o)
	q = l0
	u = f
l:
	g = u - 1
	v = q + (0 - l3)
	E = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, l6, q+l3*(f-o))
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		q = v
		u = g
		goto l
	}
	w = g + 1
	if w <= p {
		goto m
	}
	if g <= p {
		goto b
	}
	if k == 0 {
		goto n
	}
o:
	x = v + l3*f
	if k == 0 {
		goto p
	}
q:
	if l3 == j {
		goto b
	}
	base.MemoryCopy(m, x, l7, l3)
b:
	d = g
	c = n
r:
	if c < d {
		e = c
		f = d
		goto j
	}
	if d-a < b-c {
		goto s
	}
	if c < b-1 {
		goto t
	}
c:
	h = a
	i = d
d:
	if h < i-1 {
		a = h
		b = i
		goto f
	}
u:
	I = m.G0
	m.G0 = I + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn26062(m, l0+a*l3, b-a, l3, l4, l5, l6)
	A = m.ExcPending
	if A == 0 {
		goto u
	}
a:
	return
h:
	base.MemoryCopy(m, l6, l0+l3*B, l3)
	goto i
m:
	d = w
	c = p
	goto r
n:
	base.MemoryCopy(m, l7, t, l3)
	goto o
p:
	base.MemoryCopy(m, t, x, l3)
	goto q
s:
	if d-1 <= a {
		goto v
	}
	Fn26063(m, l0, a, d, l3, l4, l5, l6, l7)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = c
	i = b
	goto d
v:
	h = c
	i = b
	goto d
t:
	Fn26063(m, l0, c, b, l3, l4, l5, l6, l7)
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, I, J, K, L, b, N, d, O, P, Q, c, g, e, h int32
	var f, n, R, o, i, S, p, j, q, T, r, U, V, W, X, s int32
	var Y, Z, k, t, aa, u, v, ab, w, x, l, y, ac, z, A, ad int32
	var B, C, ae, D, E, F, af int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if G|H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if I&1 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn26635(m, l0, J, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d != 0 {
		goto e
	}
f:
	Fn27068(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	return
a:
	return
c:
	return
g:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto h
	}
i:
	m.G0 = c + 16
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O != 0 {
		goto g
	}
	goto f
h:
	e = g
	h = g << 2
j:
	f = e - 1
	n = f << 2
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+R)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S != 0 {
		goto k
	}
	if i <= 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Z
	t = i
l:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == o {
		goto b
	}
	u = t - 1
	if u != 0 {
		k = k + 4
		t = u
		goto l
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v < e {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(ab+n)))
	x = v - 1
	if uint32(f) < uint32(x) {
		goto m
	}
	E = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if w == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto b
	}
	m.T0[F].(func(*base.Module, int32))(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
b:
	if 1 < e {
		e = f
		h = h - 4
		goto j
	}
	goto i
k:
	if i <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	p = 0
	j = p
	q = p
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(T+j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	W = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W != 0 {
		goto b
	}
	s = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s < Y {
		j = j + 4
		q = s
		goto o
	}
	goto d
m:
	l = h
	y = f
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ac + l
	A = 4
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z-A))) = ad
	B = 1
	C = y + B
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = ae - B
	if C < D {
		l = l + A
		y = C
		goto p
	}
	E = D
	goto n
}
func Fn26637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, G, H, I, J, K, L, N, O, b, P, d, Q, R, c, S int32
	var g, T, p, f, U, q, V, h, i, W, r, j, k, X, s, Y int32
	var Z, aa, ab, t, ac, ad, l, e, u, ae, v, w, x, n, af, y int32
	var z, ag, A, B, ah, C, D, E, ai, F, aj, ak int32
	o = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < o {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if I|J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if K&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn26635(m, l0, L, N, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q == 0 {
		goto b
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < S {
		goto f
	}
g:
	m.G0 = c + 16
b:
	ak = m.G0
	m.G0 = ak + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	g = o
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U != 0 {
		goto i
	}
	if f <= 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	i = V
j:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == p {
		l = f
		e = h
		goto d
	}
	r = h + 1
	if f != r {
		h = r
		i = i + 4
		goto j
	}
a:
	F = g + 1
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F < aj {
		g = F
		goto h
	}
	goto g
d:
	if l <= e {
		goto a
	}
	u = e << 2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	w = l - 1
	if uint32(e) < uint32(w) {
		goto k
	}
	D = w
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if v == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto a
	}
	m.T0[E].(func(*base.Module, int32))(m, v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto a
m:
	j = q
	k = q
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(X+k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	aa = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		goto o
	}
	t = j + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t < ac {
		j = t
		k = k + 4
		goto n
	}
	goto a
i:
	if f <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = 0
	goto m
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = ad
	e = j
	goto d
k:
	x = e
	n = u
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = af + n
	z = 4
	ag = *(*int32)(unsafe.Add(a, uint32(y+z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	A = 1
	B = x + A
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = ah - A
	if B < C {
		x = B
		n = n + z
		goto p
	}
	D = C
	goto l
}
func Fn26956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, t, i, j, u, v, w, P, b, x, y, z, A, k, Q, l int32
	var n, f, B, C, D, c, R, o, g, p, E, F, d, h, q, S int32
	var T, G, U, H, I, V, J, r, s, K, L, W, N, X int32
	var O int64
	e = l2
	t = 0
	i = l0
c:
	j = 10
	u = base.I32_div_u_s(e, j)
	v = e - u*j
	if v < j {
		goto d
	}
	w = 55
e:
	P = w + v
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	b = t + 1
	x = i + 2
	if uint32(e) < 10 {
		goto f
	}
	if b < l1 {
		e = u
		t = b
		i = x
		goto c
	}
f:
	if 0 <= b {
		c = b
		goto a
	}
	y = 0 - b
	if y&7 != 0 {
		goto g
	}
	n = b
h:
	if uint32(y-1) < 7 {
		c = 0
		goto a
	}
	f = l0 + n<<1
	B = n
i:
	O = 13511005043687472
	*(*int64)(unsafe.Add(a, uint32(f))) = O
	C = 8
	*(*int64)(unsafe.Add(a, uint32(f+C))) = O
	D = B + C
	if D != 0 {
		f = f + 16
		B = D
		goto i
	}
	c = 0
a:
	if c < l1 {
		goto j
	}
k:
	if uint32(c) < 2 {
		goto b
	}
	o = l0 + c<<1
	g = 0
	if g <= b {
		goto l
	}
	p = g
m:
	E = 1
	F = int32(uint32(p) >> (uint(E) % 32))
	if F != E {
		goto n
	}
	s = g
o:
	K = 1
	L = o + (s^-1)<<(uint(K)%32)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	N = l0 + s<<(uint(K)%32)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(W)
b:
	return
d:
	w = 48
	goto e
g:
	z = 0
	A = z
	k = x
p:
	Q = 48
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	l = A - 1
	if z-(b-1^-1)&7 != l {
		A = l
		k = k + 2
		goto p
	}
	n = b - l
	goto h
j:
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+c<<1))) = uint16(R)
	goto k
l:
	p = b
	goto m
n:
	d = l0
	h = o - 2
	q = g
q:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(S)
	G = o + (q^2147483646)<<1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	H = 2
	I = d + H
	V = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(U)
	J = 4
	r = q + H
	if F&2147483646 != r {
		d = d + J
		h = h - J
		q = r
		goto q
	}
	if p&2 == 0 {
		goto b
	}
	s = r
	goto o
}
func Fn27110(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, G, n, H, t, I, J, K, q, u, o, e, f, L, N, O int32
	var v, b, P, g, Q, R, S, T, h, i, w, U, x, V, y, W int32
	var X, Y, Z, aa, r, ab, ac, ad, c, z, A, B, s, ae, C, j int32
	var af, ag, p int32
	var k, D, E, F, ah, ai, d int64
	_ = Q
	l = 0
	G = m.G0
	n = G - 16
	m.G0 = n
	if l0 == l {
		p = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if H == 1 {
		p = l
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto j
	}
	q = l
k:
	u = -2
	o = 2
	e = u
	k = -1
	f = u
f:
	if o == 3 {
		h = e
		d = k
		i = f
		goto d
	}
	if q <= 0 {
		h = e
		d = k
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if e == L {
		goto l
	}
m:
	O = m.G0
	v = 16
	b = O - v
	m.G0 = b
	P = m.G0
	g = P - v
	m.G0 = g
	if b != 0 {
		goto n
	}
o:
	m.G0 = g + 16
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	h = T
	d = base.I64_extend_i32_u(q)*1000000 + (ai + ah*1000000)
	i = S
d:
	switch o - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	p = 0
c:
	m.G0 = n + 16
	return p
j:
	I = Fn27113(m, t, n+12, l0, 8437321)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = K
	goto k
a:
	return 0
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if N == f {
		h = e
		d = k
		i = f
		goto d
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	Q = Fn27780(m, 0, 1000, g+8)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	E = 1000000000
	F = base.I64_div_u_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	R = base.I32_div_u_s(base.I32_wrap_i64(D-F*E), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(R)
	goto o
g:
	if y == 1 {
		goto s
	}
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if X == 1 {
		goto u
	}
	af = Fn27112(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = af
	e = h
	k = d
	f = i
	goto f
r:
	p = 1
	goto c
p:
	x = Fn27231(m, 1, 0, l0, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != -1 {
		y = x
		goto g
	}
	goto e
q:
	w = Fn27231(m, 0, 1, l0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == -1 {
		goto e
	}
	y = w
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+524)) = uint8(W)
	goto t
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if Y != 4 {
		goto v
	}
	r = Fn27226(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		j = 1
		goto b
	}
	if 0 <= r {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	if ac == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	j = 0
b:
	o = j
	e = h
	k = d
	f = i
	goto f
v:
	Z = Fn27112(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	goto b
h:
	if 0 < r {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	c = l0 + 724
	if c != 0 {
		goto x
	}
i:
	j = 3
	goto b
w:
	Fn27228(m, l0, 8596744, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	j = 0
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 24332176 {
		goto y
	}
	B = 256
	s = Fn28044(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		goto z
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ae)
	C = B
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto i
y:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24332176
	C = 0
	goto A
}
func Fn27453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, f, g, i, n, N, h, o, O, p, d, b, c, q, r int32
	var s, P, Q, t, R, u, S, T, v, w, U, V, x, W, k, y int32
	var l, z, X, A, Y, B, C, D, E, Z, F, aa, G, ab, H, ac int32
	var ad, I, J, ae, af, K, ag, L int32
	e = 0
	j = 24424736
	for {
		f = l0 + e
		g = l2 + e
		i = 2
		n = g + i
		N = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		h = l1 + e
		o = h + i
		O = int32(*(*int16)(unsafe.Add(a, uint32(o))))
		p = N * O
		d = -218038272
		b = 16
		c = -3329
		q = int32(*(*int16)(unsafe.Add(a, uint32(j))))
		r = (p*d>>(uint(b)%32)*c + p) >> (uint(b) % 32) * q
		s = int32(uint32(r*d>>(uint(b)%32)*c+r) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
		P = int32(*(*int16)(unsafe.Add(a, uint32(g))))
		Q = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		t = P * Q
		R = s + int32(uint32(t*d>>(uint(b)%32)*c+t)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(R)
		u = f + i
		S = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		T = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		v = S * T
		w = int32(uint32(v*d>>(uint(b)%32)*c+v) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(w)
		U = int32(*(*int16)(unsafe.Add(a, uint32(g))))
		V = int32(*(*int16)(unsafe.Add(a, uint32(o))))
		x = U * V
		W = int32(uint32(x*d>>(uint(b)%32)*c+x)>>(uint(b)%32)) + w
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(W)
		k = 4
		y = f + k
		l = 6
		z = g + l
		X = int32(*(*int16)(unsafe.Add(a, uint32(z))))
		A = h + l
		Y = int32(*(*int16)(unsafe.Add(a, uint32(A))))
		B = X * Y
		C = q * ((B*d>>(uint(b)%32)*c + B) >> (uint(b) % 32))
		D = int32(uint32(C*218038272>>(uint(b)%32)*c-C) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(D)
		E = g + k
		Z = int32(*(*int16)(unsafe.Add(a, uint32(E))))
		F = h + k
		aa = int32(*(*int16)(unsafe.Add(a, uint32(F))))
		G = Z * aa
		ab = D + int32(uint32(G*d>>(uint(b)%32)*c+G)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ab)
		H = f + l
		ac = int32(*(*int16)(unsafe.Add(a, uint32(z))))
		ad = int32(*(*int16)(unsafe.Add(a, uint32(F))))
		I = ac * ad
		J = int32(uint32(I*d>>(uint(b)%32)*c+I) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(J)
		ae = int32(*(*int16)(unsafe.Add(a, uint32(E))))
		af = int32(*(*int16)(unsafe.Add(a, uint32(A))))
		K = ae * af
		ag = int32(uint32(K*d>>(uint(b)%32)*c+K)>>(uint(b)%32)) + J
		*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(ag)
		L = e + 8
		if L != 512 {
			e = L
			j = j + i
			continue
		}
		break
		break
	}
	return
}
func Fn27661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var q, e, X, w, x, y, z, A, B, b, C, l, D, Y, Z, aa int32
	var c, r, E, f, d, F, G, ab, ac, h, ad, H, I, J, ae, af int32
	var ag, ah, K, n, j, L, N, O, s, P, Q, R, ai, aj, ak, S int32
	var k, al, am, T, g, i, an, ao int32
	var o, ap, p, U, aq, ar, V, W, t, u, v int64
	q = 0
	o = -1
	if l0 == q {
		v = o
		goto c
	}
	if l1 == 0 {
		goto i
	}
	e = Fn28022(m, l1)
	a = m.M
	if 65536 <= uint32(e) {
		goto j
	}
	if l2&2112 != 0 {
		f = l1
		d = q
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if X == 0 {
		f = l1
		d = q
		goto d
	}
	if e != 0 {
		goto k
	}
l:
	c = 0
b:
	if c == 0 {
		v = o
		goto c
	}
	r = 0
	E = Fn27738(m, c, r, r, l3)
	a = m.M
	if E == r {
		i = c
		u = o
		goto e
	}
	f = E
	d = c
d:
	if l2&195 != 0 {
		goto m
	}
	K = 18
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n == 0 {
		g = K
		goto a
	}
	if f == 0 {
		g = K
		goto a
	}
	j = 9
	ar = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if ar == 0 {
		g = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if L == 0 {
		goto n
	}
	N = L
	O = 5381
	s = f + 1
o:
	P = O*33 + N&255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q != 0 {
		N = Q
		O = P
		s = s + 1
		goto o
	}
	R = P
p:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.I32_rem_u_s(R, aj)
	S = *(*int32)(unsafe.Add(a, uint32(ai+ak<<2)))
	if S == 0 {
		g = j
		goto a
	}
	k = S
q:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = Fn28015(m, f, al)
	a = m.M
	if am == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		k = T
		goto q
	}
	g = j
a:
	if l3 != 0 {
		goto s
	}
t:
	t = -1
f:
	i = d
	u = t
e:
	if i != 0 {
		goto u
	}
v:
	v = u
c:
	return v
i:
	if l3 != 0 {
		goto w
	}
x:
	return -1
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto x
j:
	if l3 != 0 {
		goto y
	}
z:
	return -1
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto z
k:
	w = 1
	x = int32(uint32(l2)>>11) & 3
	switch x - w {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		A = w
		B = x
	}
D:
	b = Fn28044(m, 20)
	a = m.M
	if b == 0 {
		goto E
	}
	l = Fn28044(m, e+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto F
	}
	if e != 0 {
		goto G
	}
H:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(D)
	if A != 0 {
		goto I
	}
	Y = Fn27746(m, b, B)
	a = m.M
	if Y != 5 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn28045(m, aa)
	a = m.M
	Fn28045(m, b)
	a = m.M
	Fn27619(m, l3, 18, 0)
	a = m.M
	goto l
g:
	A = 0
	B = z
	goto D
A:
	z = 2
	goto g
C:
	y = 0
	Fn27619(m, l3, 18, y)
	a = m.M
	c = y
	goto b
B:
	z = 4
	goto g
E:
	C = 0
	Fn27619(m, l3, 14, C)
	a = m.M
	c = C
	goto b
F:
	Fn28045(m, b)
	a = m.M
	c = 0
	goto b
G:
	base.MemoryCopy(m, l, l1, e)
	goto H
I:
	c = b
	goto b
J:
	c = b
	goto b
m:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if ap != 0 {
		goto K
	}
L:
	if l3 != 0 {
		goto M
	}
N:
	i = d
	u = o
	goto e
K:
	if l2&1 != 0 {
		goto O
	}
	F = 10085
P:
	p = 0
Q:
	G = Fn27608(m, l0, p, l2, l3)
	a = m.M
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+48))
	ac = Fn27738(m, ab, 0, l2, l3)
	a = m.M
	h = ac
S:
	if h == 0 {
		goto h
	}
	if l2&2 != 0 {
		goto T
	}
	J = h
U:
	ae = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto V
	}
	if ae != 0 {
		goto h
	}
	if l3 != 0 {
		goto W
	}
X:
	if d != 0 {
		goto Y
	}
Z:
	return p
O:
	F = 18417
	goto P
h:
	U = p + 1
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(U) < uint64(aq) {
		p = U
		goto Q
	}
	goto L
R:
	h = 0
	goto S
T:
	ad = Fn28022(m, h)
	a = m.M
	H = Fn28010(m, h, 47, ad+1)
	a = m.M
	if H != 0 {
		goto aa
	}
	I = h
ab:
	J = I
	goto U
aa:
	I = H + 1
	goto ab
V:
	return 0
W:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn28045(m, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn28045(m, ah)
	a = m.M
	Fn28045(m, d)
	a = m.M
	goto Z
M:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto N
n:
	R = 5381
	goto p
r:
	if l2&8 != 0 {
		goto ac
	}
	W = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if W == -1 {
		g = j
		goto a
	}
	t = W
	goto f
ac:
	V = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if V == -1 {
		g = j
		goto a
	}
	t = V
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto t
u:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn28045(m, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn28045(m, ao)
	a = m.M
	Fn28045(m, i)
	a = m.M
	goto v
}
func Fn27706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, f, y, g, z, A, B, h, C, D, E, F, G, i, j int32
	var k, l, H, n, o, I, J, K, L, N, d, p, q, O, P, r int32
	var c int32
	var Q, e, s, t, u, v, w int64
	x = m.G0
	b = x - 32
	m.G0 = b
	f = -1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if y != 0 {
		c = f
		goto a
	}
	if l1 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A&8 != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto k
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = Fn27706(m, h, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if 0 <= D {
		goto l
	}
	d = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto m
	}
	q = Fn27692(m, p)
	a = m.M
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = P
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
c:
	c = f
a:
	m.G0 = b + 32
	return c
h:
	g = l0 + 12
	if g != 0 {
		goto o
	}
p:
	c = f
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	goto p
i:
	Q = Fn27676(m, l0, l1, 24, 19)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if Q < 0 {
		c = f
		goto a
	}
	goto j
b:
	return 0
k:
	c = 0
	goto a
l:
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if e&1 == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I32_wrap_i64(s)&1 != 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(l1))) = s | 1
d:
	if e&2 == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if t&2 != 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l1))) = t | 2
e:
	if e&4 == 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	if u&4 != 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l1))) = u | 4
f:
	if e&8 == 0 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	if v&8 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = v | 8
g:
	if e&16 != 0 {
		goto r
	}
s:
	c = 0
	goto a
q:
	j = i & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if uint32(k) < uint32(j) {
		goto t
	}
	l = k
u:
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(l)
	goto f
t:
	l = j
	goto u
r:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	if w&16 == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N
		*(*int64)(unsafe.Add(a, uint32(l1))) = w | 16
		goto s
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	I = n | o
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	L = J | n&(K&(o^-1))
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(L)
	c = 0
	goto a
m:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	r = 0
	goto n
}
func Fn27845(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, h, o, c, C, D, i, j, E, f, b, p, F, q, g, r int32
	var G, H, s, t, k, I, u, v, J, w, K, x, y, z, l, A int32
	var n, d, e int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B&15 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 25711912
	D = *(*int32)(unsafe.Add(a, _consts[170]))
	if D != C {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[179]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = b & 1073741823
	if f != p {
		goto c
	}
	if c&8 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = b & 1073741824
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K == 0 {
		y = w
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 0
	if c&4 != 0 {
		goto j
	}
	x = 10
k:
	e = x
b:
	return e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto l
	}
	o = 10
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	return h & 10
l:
	o = h
	goto m
g:
	i = 25711912
	*(*int32)(unsafe.Add(a, _consts[170])) = i
	*(*int32)(unsafe.Add(a, _consts[171])) = 0
	j = 8388608
	*(*int32)(unsafe.Add(a, _consts[172])) = j
	*(*int32)(unsafe.Add(a, _consts[173])) = j
	E = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[175])) = E
	*(*int32)(unsafe.Add(a, _consts[176])) = j
	*(*int32)(unsafe.Add(a, _consts[177])) = i
	*(*int32)(unsafe.Add(a, _consts[178])) = i
	goto h
a:
	e = d
	goto b
e:
	z = 25711984
	l = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	A = l0 + 16
	if l != z {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[181])) = A
	n = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = n
	if y == n {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	d = 62
	goto a
c:
	g = 10
	if p != 0 {
		d = g
		goto a
	}
	if c&4 != 0 {
		goto p
	}
	r = b
q:
	if r != 0 {
		d = g
		goto a
	}
	if c&128 != 0 {
		goto r
	}
	t = f
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = base.B2i32(k == b)
	if k == b {
		goto t
	}
	u = k
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	if I == 0 {
		goto v
	}
	if c&8 == 0 {
		y = b
		goto e
	}
	w = b
	goto i
d:
	if c&3 != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(q) {
		e = 6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	e = 0
	goto b
p:
	r = 0
	goto q
r:
	G = *(*int32)(unsafe.Add(a, _consts[182]))
	if G == 0 {
		goto w
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[180])) = l0 + 16
	if H != 0 {
		goto y
	}
	s = f
z:
	t = s
	goto s
w:
	*(*int32)(unsafe.Add(a, _consts[182])) = -12
	goto x
y:
	s = f | -2147483648
	goto z
t:
	u = t | b&1073741824
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[180])) = 0
	v = 12
	if c&v != v {
		d = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		d = g
		goto a
	}
	e = 56
	goto b
j:
	x = 56
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l-4))) = A
	goto o
}
func Fn27891(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1141899264 <= uint32(d) {
		goto c
	}
	if uint32(d) <= 1071382527 {
		goto d
	}
	c = base.F64_abs(l0)
	if uint32(d) <= 1072889855 {
		goto e
	}
	if uint32(d) <= 1073971199 {
		goto f
	}
	a = base.F64_div(float64(-1), c)
	e = 3
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(d) <= 1071382527 {
		goto g
	}
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[183])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[184])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto h
	}
	n = l
i:
	g = n
b:
	return g
c:
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
d:
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
e:
	if !(uint32(d) <= 1072037887) {
		a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
h:
	n = base.F64_neg(l)
	goto i
}
