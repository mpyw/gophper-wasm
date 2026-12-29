//go:build !arm64 && !amd64

package p154

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p153"
	"math"
	"unsafe"
)

func Fn209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, v, j, w, x, k, l, n, o, y, z, d, f, g, A int32
	var B, C, h, D, E, F, G, p, H, q, I, r, s, c, J, K int32
	var b, t, L, N, O, P, u int32
	var Q, R, S int64
	e = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	k = 9
	l = 6
	n = 1
	o = l0 + 48
g:
	Fn9530(m, k, n, 0, l, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = Fn11258(m, d, 8809347, 13)
	a = m.M
	if f == 0 {
		goto a
	}
	g = Fn11258(m, d, 8817630, 8)
	a = m.M
	if g == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 4 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B-4) < 4294967293 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = Fn28022(m, h+16)
	a = m.M
	if D != E {
		goto a
	}
	F = Fn203(m, z-24, h, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto h
	}
a:
	p = 0
	Fn11878(m, p, 8491725, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	return
e:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = i
		l = e
		n = e
		o = 0
		goto g
	}
c:
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q != 0 {
		goto i
	}
j:
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = e
	s = q
	c = I
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J&4 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = K
	t = c + 24
m:
	if b == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch L {
	case 0, 10:
		goto b
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch N - 8 {
	case 0:
		goto n
	default:
	case 5:
		goto o
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn164(m, O, b, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
b:
	u = s - 1
	if u != 0 {
		r = b
		s = u
		c = t
		goto k
	}
	goto j
l:
	b = r
	t = c + 16
	goto m
n:
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if S == 7308901816747256180 {
		goto b
	}
	goto d
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = *(*int64)(unsafe.Add(a, uint32(b+21)))
	if Q^7308901816747256180|(R^7309475735945965167) != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, y, b, h, z, A, l, B, i, C, n, D, o, e, p, c int32
	var E, F, G, q, f, r, s, t, j, H, I, u, d, k, J, K int32
	var v, L, N, O, P, Q, R, w, S, x, T int32
	_, _ = L, O
	g = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l5 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	i = Fn11264(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	o = n
	e = g
	p = g
	c = D
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	if E&4 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = e
	f = F
	r = G
	s = c + 24
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 6 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	u = I
	d = 0
j:
	k = Fn667(m, l1, l2, l3, l4, u, l7, b+28, l8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if K&64 != 0 {
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f != 0 {
		goto m
	}
	O = Fn11307(m, i, r, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	x = o - 1
	if x != 0 {
		o = x
		e = q
		p = f
		c = s
		goto f
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.G0 = b + 32
	return T
e:
	h = Fn667(m, l1, l2, l3, l4, l5, l7, b+28, l8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&64 != 0 {
		goto o
	}
	l = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto b
o:
	l = 6
	goto p
g:
	q = e + 1
	f = p
	r = e
	s = c + 16
	goto h
i:
	if t == 0 {
		goto c
	}
	j = Fn11650(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	u = j
	d = j
	goto j
k:
	v = 6
	goto l
m:
	L = Fn11292(m, i, f, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, t, F, h, G, i, b, H, n, j, I, u, J, o, p, v int32
	var w, x, k, y, l, z, K, d, q, A, B, c, e, L, C, N int32
	var O, r, P, Q, R, S, s, f, g, T, D, U, V int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto d
	}
	i = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto e
	}
	r = b
f:
	if r == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, Q+16, 0, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
d:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	return
i:
	if uint32(q) <= 101 {
		goto j
	}
	s = 8590163
k:
	f = Fn28022(m, s)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = g + 16
	if f != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(U)
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		d = n
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if j == b {
		d = n
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
		goto n
	}
	x = j
o:
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(k == b)
	if k == b {
		l = y
		goto b
	}
	if k != 0 {
		x = k
		goto o
	}
	l = y
b:
	z = l
p:
	if z == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	d = K
c:
	q = *(*int32)(unsafe.Add(a, uint32(d-52)))
	if q == 0 {
		goto h
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d-56))) = uint8(A)
	B = d - 312
	c = Fn28022(m, B)
	a = m.M
	if c == A {
		goto i
	}
	e = Fn9490(m, c&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = e + 16
	if c != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+C))) = uint8(N)
	return
q:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	r = O
	goto f
n:
	u = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if u == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+288))
	o = J
	p = u - 1
u:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = base.B2i32(v == b)
	if v == b {
		l = w
		goto b
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	l = w
	goto b
t:
	z = 0
	goto p
r:
	base.MemoryCopy(m, C, B, c)
	goto s
g:
	Fn9530(m, 9, 1, 0, 18, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[2])))
	s = S
	goto k
l:
	base.MemoryCopy(m, D, s, f)
	goto m
}
func Fn1208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, w, x, y, z, A, B, C, D, E, h, F, i, G int32
	var e, H, I, J, K, j, d, L, k, f, l, n, o, p, N, O int32
	var P, Q, R, S, T, q, U, g, r, s, t, u, V, W, X, Y int32
	var Z int32
	c = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	x = Fn9565(m, w, 8509641, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = Fn28030(m, h, 9211289)
	a = m.M
	if F != 0 {
		goto e
	}
	e = Fn12574(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = Fn12689(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = S
h:
	Fn12563(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = q
i:
	r = 0
	if D != 0 {
		goto j
	}
	s = r
k:
	if B != 0 {
		goto l
	}
	t = 0
m:
	u = Fn12479(m, r, g, s, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	Fn1511(m, u, l1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	Fn9543(m, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	i = 0
	Fn8929(m, i, 2, 8541935, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = Fn12689(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = J
	goto i
g:
	d = Fn12689(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		goto c
	}
	f = d
	l = k
o:
	if 58 == l {
		goto p
	}
	n = f + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		f = n
		l = o
		goto o
	}
c:
	p = 0
q:
	if p == 0 {
		q = d
		goto h
	}
	Fn1206(m, 14, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn12563(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[P].(func(*base.Module, int32))(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	p = f
	goto q
j:
	s = E
	goto k
l:
	t = C
	goto m
n:
	Fn1206(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, ad, b, ae, af, B, C, l, D, ag, E, F, G, i, ah int32
	var H, n, o, I, ai, J, K, d, p, c, L, q, r, s, N, aj int32
	var O, e, ak, j, P, al, am, an, ao, ap, aq, ar, as, at, Q, R int32
	var S, au, av, T, f, t, u, v, U, aw, V, g, ax, w, x, y int32
	var z, W, ay, X, h, Y, az, aA, Z, aa, aB, aC, ab, aD, ac int32
	k = 0
	if l0 == k {
		b = k
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		b = k
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	b = ad
g:
	if b == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch af - 1 {
	case 0:
		C = b
		goto h
	case 1:
		goto q
	default:
	}
d:
	return 0
p:
	Fn1206(m, 11, 1)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return -1
	}
e:
	return 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if q == c {
		goto r
	}
	if q == 0 {
		goto s
	}
	if c == 0 {
		goto t
	}
	r = q
	s = c
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if N != aj {
		goto v
	}
	O = 1
	if N != 0 {
		r = r + O
		s = s + O
		goto u
	}
	e = 1
a:
	if e != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if j == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if P != 3 {
		goto j
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if al^28024|(am^108) != 0 {
		goto j
	}
	an = Fn28015(m, j, 8874834)
	a = m.M
	if an != 0 {
		goto f
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao != 2 {
		goto k
	}
	if P != 5 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if ap^1852599672|(aq^115) != 0 {
		goto l
	}
	ar = Fn28015(m, j, 9213899)
	a = m.M
	if ar != 0 {
		goto f
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = Fn28015(m, as, 8527647)
	a = m.M
	if at != 0 {
		goto k
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q != 0 {
		goto w
	}
x:
	S = 9909848
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	Fn1206(m, 14, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	return -1
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G == 0 {
		goto m
	}
	i = G
A:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ah == 1 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if H != 0 {
		i = H
		goto A
	}
m:
	n = 0
C:
	if n == 0 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = o + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ai != 0 {
		goto E
	}
	J = 0
F:
	K = o
	d = I
	p = n
	c = J
	goto i
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = l + 16
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if ag != 0 {
		goto G
	}
	E = 0
H:
	K = l
	d = D
	p = C
	c = E
	goto i
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto z
	}
	C = B
	goto h
G:
	E = D
	goto H
B:
	n = i
	goto C
D:
	return 0
E:
	J = I
	goto F
r:
	e = 1
	goto a
s:
	e = 0
	goto a
t:
	e = 0
	goto a
v:
	e = 0
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if T != 0 {
		goto I
	}
	Z = j
J:
	aa = Fn12471(m, p, Z, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	if aa != 0 {
		ab = aa
		goto n
	}
	Fn1206(m, 14, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	return -1
w:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		S = R
		goto y
	}
	goto x
n:
	if b == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 1
	if uint32(ac) < uint32(aD-ac) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
o:
	goto d
I:
	f = T
K:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == t {
		goto L
	}
	if c == 0 {
		goto M
	}
	if t == 0 {
		goto N
	}
	u = c
	v = t
O:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != aw {
		goto P
	}
	V = 1
	if U != 0 {
		u = u + V
		v = v + V
		goto O
	}
	g = 1
b:
	if g != 0 {
		goto Q
	}
R:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != 0 {
		f = Y
		goto K
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	Z = aA
	goto J
L:
	g = 1
	goto b
M:
	g = 0
	goto b
N:
	g = 0
	goto b
P:
	g = 0
	goto b
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w == x {
		goto S
	}
	if w == 0 {
		goto T
	}
	if x == 0 {
		goto U
	}
	y = w
	z = x
V:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W != ay {
		goto W
	}
	X = 1
	if W != 0 {
		y = y + X
		z = z + X
		goto V
	}
	h = 1
c:
	if h != 0 {
		ab = f
		goto n
	}
	goto R
S:
	h = 1
	goto c
T:
	h = 0
	goto c
U:
	h = 0
	goto c
W:
	h = 0
	goto c
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, p, P, c, Q, d, R, S, e, T, q, U, j, k int32
	var r, s, t, f, u, g, v, V, l, w, x, W, X, Y, y, z int32
	var Z, aa, ab, h, i, A, B, C, D, E, ac, ad, ae, af, F, G int32
	var ag, H, n, ah, I, J, ai, K, aj, ak, o, al, L, am, an, ao int32
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 1 {
		goto i
	}
	d = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto j
	}
	if l2 != 0 {
		goto e
	}
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
e:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9530(m, 3, 1, an+16, 0, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = l - 16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if z == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = l - 12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto m
	}
n:
	D = 9909848
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ac != 0 {
		goto p
	}
q:
	Fn1206(m, 8, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	if l2 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == l2 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if T&1 != 0 {
		goto r
	}
	t = e
s:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == l2)
	if f == l2 {
		g = u
		goto d
	}
	if f != 0 {
		t = f
		goto s
	}
	g = u
d:
	v = g
t:
	if v != 0 {
		goto c
	}
	goto e
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = U
	k = q - 1
v:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == l2)
	if r == l2 {
		g = s
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto v
	}
	g = s
	goto d
u:
	v = 0
	goto t
k:
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Fn11878(m, 0, 9036108, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn11878(m, 0, 9036108, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		D = C
		goto o
	}
	goto n
w:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = af - 5
	if uint32(F) <= 13 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+32))
	H = base.B2i32(ag == 0)
z:
	if H == 0 {
		goto A
	}
B:
	Fn1206(m, 7, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ad == h {
		goto w
	}
	goto q
f:
	Fn12516(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	if o == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	L = al + 1
	if L == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
g:
	Fn1511(m, i, l1, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
x:
	G = 1
	if int32(base.Ui32(int32(16035))>>(uint(F)%32))&G != 0 {
		H = G
		goto z
	}
	goto y
A:
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if n == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = ah - 5
	if uint32(I) <= 13 {
		goto C
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+32))
	K = base.B2i32(ai == 0)
D:
	if K == 0 {
		goto f
	}
	goto B
C:
	J = 1
	if int32(base.Ui32(int32(16035))>>(uint(I)%32))&J != 0 {
		K = J
		goto D
	}
	goto h
	goto h
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, c, I, p, J, d, K, e, q, l, r, b, f, L, s, N int32
	var n, o, t, u, v, g, w, h, x, O, i, y, P, Q, R, S int32
	var z, A, B, T, U, V, C, D, W, X, Y, j, k, E, F, Z int32
	var aa, ab, G int32
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 1 {
		goto e
	}
	e = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 8 {
		goto f
	}
	z = q
g:
	if z&255 != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	return
e:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto a
	}
b:
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if D == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == k {
		goto k
	}
	if k != 0 {
		goto l
	}
	E = 0
m:
	if E == 0 {
		goto n
	}
	Z = Fn1414(m, j, k, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	if ab != 0 {
		goto a
	}
	if Z != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2&1 != 0 {
		goto q
	}
	r = 25535640
r:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == 0 {
		i = l
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == b {
		i = l
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto s
	}
	v = f
t:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto c
	}
	if g != 0 {
		v = g
		goto t
	}
	h = w
c:
	x = h
u:
	if x == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	i = O
d:
	y = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if y != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	Fn11878(m, 0, 9036108, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	z = S
	goto g
q:
	r = 25535688
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = N
	o = s - 1
x:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto x
	}
	h = u
	goto c
w:
	x = 0
	goto u
h:
	if l2&1 != 0 {
		goto y
	}
	A = 25535640
z:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn9530(m, 4, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
y:
	A = 25535688
	goto z
A:
	Fn9530(m, 9, 1, 0, 19, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(C)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Fn11878(m, 0, 9036108, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
l:
	E = j
	goto m
n:
	if j|k != 0 {
		goto B
	}
	F = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto a
B:
	F = 2
	goto C
o:
	G = 3
	goto p
}
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, r, s, t, u, v, w, x, y, z, j, k, A, B, C int32
	var D, E, F, G, c, P, Q, b, H, l, I, d, n, R, J, S int32
	var K, f, o, p, L, N, g, T, O, U, h, V, q, W int32
	e = 0
	if l1 != 0 {
		goto b
	}
	G = 24
c:
	c = Fn9490(m, G)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = 126
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	b = c + 16
	H = 1
	if l1 != 0 {
		goto e
	}
	g = H
f:
	T = 126
	*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(T)
	O = g + 1
	if l2&8 != 0 {
		goto g
	}
	h = O
h:
	if l2&1024 != 0 {
		goto i
	}
	q = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(q+b))) = uint8(W)
	return c
b:
	if l1 != 1 {
		goto k
	}
	A = e
	B = e
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A))))
	if C != 0 {
		goto m
	}
	D = 4
n:
	if C == 126 {
		goto o
	}
	E = D
p:
	F = B + E
q:
	G = (F+4)&-8 + 24
	goto c
k:
	i = e
	r = e
r:
	s = l0 + i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		goto s
	}
	u = 4
t:
	if t == 126 {
		goto u
	}
	v = u
v:
	w = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s+w))))
	if x != 0 {
		goto w
	}
	y = 4
x:
	if x == 126 {
		goto y
	}
	z = y
z:
	j = r + v + z
	k = i + 2
	if l1&-2 != k {
		i = k
		r = j
		goto r
	}
	if l1&1 == 0 {
		F = j
		goto q
	}
	A = k
	B = j
	goto l
s:
	u = 1
	goto t
u:
	v = 2
	goto v
w:
	y = w
	goto x
y:
	z = 2
	goto z
m:
	D = 1
	goto n
o:
	E = 2
	goto p
d:
	return 0
e:
	l = l0
	I = l1
	d = H
A:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		goto B
	}
	J = d + b
	S = 30812
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(S)
	K = 48
	*(*uint8)(unsafe.Add(a, uint32(J+2))) = uint8(K)
	f = d + 3
	o = K
a:
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(o)
	p = 1
	L = f + p
	N = I - p
	if N != 0 {
		l = l + p
		I = N
		d = L
		goto A
	}
	g = L
	goto f
B:
	if n != 126 {
		f = d
		o = n
		goto a
	}
	R = 92
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(R)
	f = d + 1
	o = 126
	goto a
g:
	U = 105
	*(*uint8)(unsafe.Add(a, uint32(O+b))) = uint8(U)
	h = g + 2
	goto h
i:
	V = 109
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(V)
	q = h + 1
	goto j
}
func Fn1953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, c, aj, ak, al, D, am, an, b, E, ao, F, ap, q, G, i int32
	var j, e, aq, ar, r, k, as, at, au, av, H, I, f, J, l, K int32
	var n, o, L, aw, g, s, t, ax, N, u, h, O, v, w, ay, P int32
	var d, x, y, p, z, az, aA, Q, aB, R, aC, S, aD, T, U, V int32
	var W, X, Y, A, Z, aa, B, ab, ac, ad, aE, ae, C, af, ag, ah int32
	ai = m.G0
	c = ai - 16
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = Fn9565(m, 1, 9069318, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	return
a:
	return
c:
	D = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	b = *(*int32)(unsafe.Add(a, uint32(an-8)))
	if b == D {
		ag = D
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < E {
		goto f
	}
g:
	ag = 1
e:
	if ag == 1 {
		goto h
	}
	ah = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if ao != 0 {
		goto j
	}
	F = 1343
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = ap
	G = E
	i = 0
l:
	if 0 < q {
		goto m
	}
	ae = q
	C = G
n:
	af = i + 1
	if af < C {
		q = ae
		G = C
		i = af
		goto l
	}
	goto g
j:
	F = 1342
	goto k
m:
	j = 0
o:
	e = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, b, j, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if ar != 0 {
		goto p
	}
	k = e << 2
	as = *(*int32)(unsafe.Add(a, uint32(b+6200+k)))
	at = *(*int32)(unsafe.Add(a, uint32(k+(b+2064))))
	au = *(*int32)(unsafe.Add(a, uint32(k+(b+1040))))
	av = *(*int32)(unsafe.Add(a, uint32(k+(b+16))))
	H = at
	I = au
	f = as
	J = av
q:
	l = 255 - J
	K = 255
	n = K - I
	o = K - H
	L = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aw == L {
		goto r
	}
	v = n<<8 + l<<16 + o + f<<24
s:
	if v == -1 {
		goto t
	}
	ab = v
u:
	Fn2120(m, b, j, i, ab)
	a = m.M
	ac = j + 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac < ad {
		j = ac
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = ad
	C = aE
	goto n
p:
	r = 255
	H = e & r
	I = int32(uint32(e)>>8) & r
	f = int32(uint32(e)>>24) & 127
	J = int32(uint32(e)>>16) & r
	goto q
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < g {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 1
	u = g
x:
	h = b + u<<2
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(h+16))) = l
	*(*int32)(unsafe.Add(a, uint32(h+2064))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	O = u
y:
	v = O
	goto s
v:
	s = b + 3088
	t = L
z:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if ax != 0 {
		goto A
	}
	N = t + 1
	if g != N {
		s = s + 4
		t = N
		goto z
	}
	if g == 256 {
		O = -1
		goto y
	}
	goto w
A:
	u = t
	goto x
t:
	w = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if ay == w {
		goto B
	}
	B = n<<8 + l<<16 + o + f<<24
b:
	ab = B
	goto u
C:
	d = b + 6200
	x = 1
	y = -1
	p = w
	z = w
D:
	az = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if az == 0 {
		goto E
	}
	Y = x
	A = y
	Z = p
F:
	aa = z + 1
	if P != aa {
		d = d + 4
		x = Y
		y = A
		p = Z
		z = aa
		goto D
	}
	B = A
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < P {
		goto C
	}
	B = -1
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	Q = aA - n
	aB = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	R = aB - l
	aC = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	S = aC - o
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aD - f
	U = Q*Q + R*R + S*S + T*T
	V = x | base.B2i32(U < p)
	if V != 0 {
		goto G
	}
	W = p
H:
	if V != 0 {
		goto I
	}
	X = y
J:
	Y = 0
	A = X
	Z = W
	goto F
G:
	W = U
	goto H
I:
	X = z
	goto J
h:
	ah = 3
	goto i
}
func Fn2332(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, ai, e, aj, ak, b, al, h, am, t, i, o, an, u, ao, ap int32
	var v, j, w, aq, f, g, x, ar, p, y, z, as, A, at, B, C int32
	var D, k, E, l, F, G, H, I, J, K, c, d, L, N, O, P int32
	var Q, R, S, T, U, au, av, aw, ax, ay, q, az, V, n, W, aA int32
	var X, Y, Z, aB, aC, r, aD, aE, aF, aa, aG, aH, aI, aJ, aK, ab int32
	var s, aL, aM, ac, aN, aO, ad, aP, ae, aQ, af, aR int32
	var ag, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	_ = aw
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9490(m, (aj-int32(uint32(ak^-1)>>30)&1)<<4 - -64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	h = b + 16
	Fn11602(m, h, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i == t {
		goto c
	}
	o = b + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if an&2 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if u == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+u)))
	v = ap
f:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = j + i<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq != 1 {
		goto g
	}
	D = i & 3
	if D != 0 {
		goto h
	}
	J = o
	K = j
i:
	if uint32((i-1)&268435455) < 3 {
		goto c
	}
	c = J
	d = K
j:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	L = 24
	aW = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aW
	N = 16
	aX = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aX
	O = 40
	aY = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aY
	P = 32
	aZ = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aZ
	Q = 48
	a0 = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = a0
	R = 56
	a1 = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = a1
	S = -64
	T = d - S
	if T != w {
		c = c - S
		d = T
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25538248
	U = l0 - 12
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if au == 0 {
		goto k
	}
	Fn11608(m, h, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	az = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	V = *(*int32)(unsafe.Add(a, uint32(q)+40))
	n = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if n != 0 {
		goto l
	}
	aB = Fn9498(m, 1, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = aB
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.T0[aE].(func(*base.Module, int32, int32))(m, r, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aa, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = Fn9498(m, 1, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if ae == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+36))
	if af == 0 {
		goto b
	}
	base.MemoryCopy(m, ad, ae, af)
b:
	aR = m.G0
	m.G0 = aR + 32
	return h
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	v = e + 32
	goto f
g:
	f = o
	g = j
o:
	x = 4
	ar = *(*int32)(unsafe.Add(a, uint32(g+x)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = z
	*(*int32)(unsafe.Add(a, uint32(f+x))) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if z&65280 != 0 {
		goto p
	}
q:
	A = 12
	at = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(f+A))) = at
	B = 16
	C = g + B
	if C != w {
		f = f + B
		g = C
		goto o
	}
	goto c
p:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	goto q
h:
	k = o
	E = D
	l = j
r:
	aS = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	F = 16
	G = k + F
	H = l + F
	I = E - 1
	if I != 0 {
		k = G
		E = I
		l = H
		goto r
	}
	J = G
	K = H
	goto i
k:
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = Fn9987(m, av, 8435313, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	W = Fn9498(m, 1, n+V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = 1
	Y = n - W&(n-X)
	Z = W + Y
	*(*uint8)(unsafe.Add(a, uint32(Z-X))) = uint8(Y)
	r = Z
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if aL != 0 {
		goto s
	}
	ac = s
t:
	Fn9443(m, ac)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto b
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	ac = s - aM
	goto t
}
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, f, n, o, p, q, d, r, s, t, u, v, h, w int32
	var x, y, z, A, B, C, D, e, g, E, F, G, H, I, J, K int32
	var L, N, i, O, P, Q, R, S, T, j, U, V, c int32
	var W, X int64
	_, _ = w, G
	k = m.G0
	b = k - 48
	m.G0 = b
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	f = l0 - 8
	if l1 != 0 {
		goto j
	}
k:
	e = 0
	if l2 == e {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if N == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+216))
	j = Fn2444(m, T, f, 1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		c = e
		goto b
	}
	Fn2382(m, l3, 1, 8817819)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	c = -1
b:
	m.G0 = b + 48
	return c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < l {
		c = -1
		goto b
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn11258(m, n+44, 8627817, 12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	Fn10039(m, p, l0, q, b+24, d, d, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	switch s {
	case 0:
		goto c
	default:
	case 4:
		goto n
	}
	Fn11805(m, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + h
	w = Fn11852(m, b+44, 0, 8459603, b+h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2382(m, l3, 5, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	return 0
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int64)(unsafe.Add(a, uint32(D)+48))
	X = base.I64_div_s(W, int64(1000))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(C), float64(1000)), base.F64_convert_i64_s(X))
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16
	G = Fn11852(m, b+44, 0, 8895113, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2382(m, l3, 1, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
m:
	i = Fn24760(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	c = e
	goto b
}
func Fn2577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, A, b, B, l, n, o, C, p, d, q, r, s, D, E, t int32
	var u, v, w, F, G, e, H, I, J, h, K, L, x, f, i, N int32
	var O, y, z, P, c, j, Q, R, g, S, T int32
	k = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	Fn2376(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto g
	}
	if n == 0 {
		goto c
	}
	d = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 6 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	h = r
i:
	if h == 0 {
		goto j
	}
	L = m.G0
	x = 16
	f = L - x
	m.G0 = f
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	N = Fn24775(m, i, h+x, i, f+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = f + 16
	g = N
d:
	if g != 0 {
		goto k
	}
	Fn2381(m, 1, 8660894)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
e:
	P = m.G0
	c = P - 16
	m.G0 = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	Q = Fn24775(m, j, j, c+12, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = c + 16
	g = Q
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = y
	goto e
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = J
	goto i
c:
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	H = Fn24777(m, e+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = e + 16
	g = H
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
f:
	Fn9530(m, t, v, 0, w, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	o = 1
	Fn9529(m, 0, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	t = o
	u = p
	v = k
	w = p
	goto f
o:
	s = 1
	D = Fn9560(m, d, b+12, b+8, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto m
	}
	t = 9
	u = d
	v = s
	w = 29
	goto f
h:
	switch q - 1 {
	case 0:
		goto n
	default:
		goto o
	case 3:
		goto l
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = K
	goto e
k:
	Fn2430(m, g, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, D, b, r, E, d, F, e, c, G, k, f, H, s, I, l int32
	var n, t, u, v, g, w, h, x, J, o, i, y, K, L, p, N int32
	var O, P, Q, R, z, A, B, C, S, T, U, V, j, W, X, Y int32
	var Z int32
	_ = Y
	q = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r&-2 != 2 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	p = c
i:
	if p != 0 {
		goto j
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9529(m, 2, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = Fn2820(m, o, W, X, l1, j, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	j = 0
	goto c
j:
	U = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	z = 1
	if r == 2 {
		j = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A == 3 {
		j = z
		goto c
	}
	if A == 2 {
		goto k
	}
	B = l0 + 80
	C = Fn9550(m, B, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if C == 2 {
		goto l
	}
	j = base.B2i32(C != 0)
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	goto d
n:
	O = Fn9560(m, i, b+12, b+8, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	Fn9530(m, 9, 2, 0, 28, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		o = k
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == c {
		o = k
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == c)
	if g == c {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
e:
	x = h
q:
	if x == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	o = J
f:
	i = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto m
	}
	if y != 4 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	goto d
r:
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	p = L
	goto i
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = I
	n = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == c)
	if t == c {
		h = u
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto t
	}
	h = u
	goto e
s:
	x = 0
	goto q
l:
	Fn9530(m, 9, 3, 0, 2, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2840(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, j, z, A, B, f, C, D, g, n, l, h, E, e, F, o int32
	var i, G, H, I, J, K, c, d, b, L, p, N, O, k, P, Q int32
	var R, S, T, q, U, V, r, W, X, s, Y, Z, aa, t, ab, ac int32
	var u, ad, v, ae, af, ag, w, ah, x, ai int32
	y = m.G0
	j = y - 16
	m.G0 = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+252))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11608(m, f, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if g != 0 {
		goto e
	}
	x = 0
	Fn11878(m, x, 8605327, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = j + 16
	return f
a:
	return 0
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	l = f - 8
	h = j + 12
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E <= n {
		goto f
	}
g:
	d = 0
d:
	if d != 0 {
		goto h
	}
	s = 0
i:
	t = s
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ab <= 0 {
		goto c
	}
	Fn11604(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if u != 0 {
		goto k
	}
l:
	v = f - 4
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2374(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn2376(m, f-16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	Fn11878(m, w, 8605298, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if g == 0 {
		goto n
	}
	e = 3
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F != 944111087 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		d = g
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if i == 0 {
		c = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 944111087 {
		c = e
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if H != 2 {
		c = e
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if I != 0 {
		c = e
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if J != 0 {
		c = e
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if K == 0 {
		d = g
		goto d
	}
	c = e
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	goto g
n:
	c = 1
	goto b
h:
	b = Fn25472(m, 28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23944484
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 281471625854447
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N <= p {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < X {
		goto m
	}
	s = b
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	t = 0
	goto j
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto r
	}
s:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = Fn26611(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = Fn25483(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 0 {
		goto t
	}
	r = 0
u:
	if r == 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto s
t:
	r = V
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	goto w
k:
	Fn25093(m, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto l
}
func Fn3390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, g, i, r, s, j, t, u, v, k, w, x, b, y, z int32
	var A, B, C, D, l, E, F, G, n, H, I, c, J, K, L, N int32
	var O, h, o, d, P int32
	var e, f int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	if l1 != l2 {
		goto d
	}
	o = l1
e:
	d = o
a:
	P = m.G0
	m.G0 = P + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l1
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if B == 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, N, g, 45)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
i:
	h = g + 1
	if h != l2 {
		g = h
		goto f
	}
	o = h
	goto e
g:
	if i != 62 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if t&1 != 0 {
		goto l
	}
	k = j
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto n
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	d = g + 1
	goto a
j:
	Fn3370(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto k
	}
b:
	return 0
l:
	Fn3371(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = v
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if C&16 == 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if E&1 != 0 {
		goto q
	}
	n = l
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto s
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	d = l2
	goto a
o:
	Fn3370(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto p
q:
	Fn3371(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = G
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if K == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, v, j, c, f, k, w, l, n, x, y, o, z, A, B int32
	var C, p, D, E, g, h, d, i, q, F, r, s, G, H, t, I int32
	var J, K, L, u, N int32
	var O, P, Q, R int64
	_, _ = A, J
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		g = b
		goto b
	}
	if b == 0 {
		goto d
	}
	if 2 < uint32(e) {
		g = b
		goto b
	}
	if uint32(b) <= 2 {
		goto e
	}
	Fn2997(m, l1+4, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch h {
	case 0, 5:
		goto c
	default:
	}
	if uint32(h) <= 2 {
		goto f
	}
	if h == 4 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
c:
	return 0
d:
	if uint32(e) <= 2 {
		goto h
	}
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return j
h:
	Fn2997(m, l1+4, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = l1 + 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto k
	}
	o = f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn2996(m, c, l2, o, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto m
	}
	p = 2
n:
	return p
j:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	return 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) <= uint32(w) {
		goto o
	}
	Fn2997(m, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = y
	goto l
o:
	n = l + 1
	if n != 0 {
		goto p
	}
q:
	return 0
p:
	base.MemoryCopy(m, k, f, n)
	goto q
m:
	p = 0
	goto n
f:
	d = l1 + 4
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto s
	}
	t = i
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = Fn2996(m, d, l2, t, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 0 {
		goto u
	}
	u = 2
v:
	return u
r:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	return 0
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(F) {
		goto w
	}
	Fn2997(m, d, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = H
	goto t
w:
	s = r + 1
	if s == 0 {
		goto c
	}
	base.MemoryCopy(m, q, i, s)
	return 0
u:
	u = 0
	goto v
g:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = R
	return 0
}
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, p, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, q, aj, ak, al, am, r, an int32
	var ao, ap, g, d, s, f, t, u, c, aq, ar, v, as, w, at, k int32
	var x, h, au, av, y, z, A, B, aw, ax, ay, az, C, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	var e, l, aW, D, n, E, F, G, i, H, I, J, j, o, K, aX int64
	var aY int64
	L = m.G0
	b = L - 128
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = Fn8210(m, N, O, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = Fn8210(m, 9159778, 1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != 0 {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(az) < 2 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aA != 47 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if aB != 47 {
		goto c
	}
	aC = Fn8210(m, 9226361, 2, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aG = Fn8210(m, aE, aF, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if aI != 0 {
		goto h
	}
d:
	if l3 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if aP == 0 {
		goto b
	}
	aQ = Fn8210(m, 9274034, 1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aU = Fn8210(m, aS, aT, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
	}
b:
	m.G0 = b + 128
	return
a:
	return
g:
	U = Fn8210(m, 9216729, 2, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Y = Fn8210(m, X, p, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aa != 0 {
		goto k
	}
l:
	ah = Fn8210(m, 9137954, 1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
m:
	q = l1 + 12
	if l0 != 0 {
		goto n
	}
	al = Fn3587(m, q, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = al
o:
	if r != 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if an != 1 {
		goto c
	}
	ao = Fn8210(m, 9159778, 1, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto b
	}
	e = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	g = 128
	if e != 0 {
		goto p
	}
	as = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	B = 1
q:
	aw = Fn8210(m, b, B, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	goto b
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if W == 0 {
		goto m
	}
	goto j
k:
	ab = Fn8210(m, 9159778, 1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = Fn8210(m, ad, ae, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	goto l
n:
	aj = Fn3586(m, l0, q, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = aj
	goto o
e:
	B = A
	goto q
f:
	if c != d+v {
		goto r
	}
s:
	A = c
	goto e
t:
	w = c - 1
	H = 10
	I = base.I64_div_u_s(i, H)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(i-I*H))+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(at)
	k = w
	J = I
	goto f
p:
	d = base.I32_wrap_i64(int64(uint64(e) >> 63))
	s = d
	l = e
u:
	f = s + 1
	aW = base.I64_div_s(l, int64(10))
	if 19 <= uint64(l+9) {
		s = f
		l = aW
		goto u
	}
	D = e >> 63
	n = e ^ D - D
	if uint32(g) < uint32(f) {
		goto v
	}
	c = f
	i = n
w:
	if e < 0 {
		goto x
	}
y:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(ar)
	if c == d {
		A = d
		goto e
	}
	v = 1
	if (c-d)&v != 0 {
		goto t
	}
	k = c
	J = i
	goto f
v:
	if g != f {
		goto z
	}
	G = n
A:
	c = g
	i = G
	goto w
z:
	E = n
	t = g
B:
	F = base.I64_div_u_s(E, int64(10))
	u = t + 1
	if f != u {
		E = F
		t = u
		goto B
	}
	G = F
	goto A
x:
	aq = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	goto y
r:
	j = J
	x = d - k
	h = b + k - 2
C:
	o = 10
	K = base.I64_div_u_s(j, o)
	aX = base.I64_rem_u_s(K, o)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aX))+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(j-K*o))+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(av)
	y = 2
	aY = base.I64_div_u_s(j, int64(100))
	z = x + y
	if z != 0 {
		j = aY
		x = z
		h = h - y
		goto C
	}
	goto s
h:
	aJ = Fn8210(m, 9139771, 1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aN = Fn8210(m, aL, aM, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, h, i, j, A, d, k, l, n, B, o, p, C, q, r int32
	var s, t, D, E, e, c, F, u, G, H, f, v, I, J, K, w int32
	var L, N, g, O, P, Q, x, R, S, T, y, U, V int32
	z = m.G0
	b = z - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto h
	}
	if h == 0 {
		goto d
	}
	d = l0 + 48
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 6 {
		goto i
	}
	n = 0
	switch l - 1 {
	case 0:
		e = n
		c = k
		goto c
	default:
	case 6:
		goto j
	}
	o = 1
	p = Fn9547(m, d, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto e
	}
	q = 9
	r = o
	s = d
	t = 27
k:
	Fn9530(m, q, r, 0, t, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y != 0 {
		goto m
	}
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = x
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[13])) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = Fn3615(m, g+16, O, b+12, b+8, 0, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto b
	}
	goto f
n:
	if c == 0 {
		g = e
		goto e
	}
	L = Fn3614(m, c, b+12, b+8, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto f
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn11261(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if u == 0 {
		goto b
	}
	f = F
	v = u
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9597(m, l1, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = v - 1
	if w != 0 {
		f = f + 4
		v = w
		goto o
	}
	goto b
c:
	if e|c != 0 {
		goto n
	}
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	c = k
	goto c
h:
	i = 1
	j = 0
	Fn9529(m, j, i)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		q = i
		r = j
		s = 0
		t = 0
		goto k
	}
a:
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n
	c = B
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9538(m, 1, 8763238, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	Fn9443(m, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, d, e, u, v, w, x, y int32
	var z, A, c, g, B, C, D, h, E, F, G, H, I, J, K, i int32
	var L, N, O, P, Q, j, R, S, T, U, V, k, W, X, Y, Z int32
	var aa, l, ab, ac, ad, ae, af int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9566(m, o, f, 8556841, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(h)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, E)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 8916315, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if J&1 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+856))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+76))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, b, h, o, i, j, p, q, k, B, r, C, D, E, s int32
	var F, G, t, u, e, v, f, g, H, I, J, K, L, w, x, l int32
	var y, z, N, n, O, P, Q, R, c int32
	var S int64
	_, _ = D, F
	d = 0
	A = m.G0
	b = A - 352
	m.G0 = b
	h = d
	o = d
	i = d
	j = d
	p = -1
d:
	if p != 1 {
		goto e
	}
	e = h
	v = o
	f = i
	g = j
f:
	if v != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, 2, b+192, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	if J != 0 {
		c = -1
		goto a
	}
	base.MemoryCopy(m, l1, b+192, int32(144))
h:
	c = 0
a:
	m.G0 = b + 352
	return c
g:
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	c = -1
	goto a
b:
	L = int32(m.ExcTag)
	S = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
e:
	q = -1
	if l0 == 0 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	k = Fn9264(m, l0, 0, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k == 0 {
		c = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 1
	goto h
m:
	D = 25638316
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	s = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = s
	F = 25638312
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = b + 16
	t = b + 16
	u = b + 12
	if u == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	e = k
	v = s
	f = G
	g = E
	goto f
k:
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if C != 0 {
		goto m
	}
	goto l
n:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = int32(S)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 12
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == y {
		goto o
	}
	n = 0
p:
	if n != 0 {
		goto q
	}
	Fn12165(m, l, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = z
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+348))
	P = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+340))
	h = O
	o = x
	i = Q
	j = P
	p = n
	goto d
}
func Fn4272(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, o, H, I, J, K, L, N, O, p, q, r, s, t, P int32
	var Q, R, S, T, U, u, V, v, f, g, W, w, x, d, X, h int32
	var Y, i, j, k, y, z, A, l, B, n, C, D, E, Z, F, aa int32
	var c int32
	var G int64
	e = m.G0
	b = e + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	H = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(H) <= uint32(l0) {
		goto g
	}
h:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if J == 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto k
	}
	f = u
l:
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	W = *(*int32)(unsafe.Add(a, uint32(g)+120))
	w = *(*int32)(unsafe.Add(a, uint32(g+W&f)+144))
	if w == 0 {
		c = l0
		goto a
	}
	x = w
m:
	d = g + 120 + x<<3
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X != f {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != Y {
		goto d
	}
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = d + 16
	k = l0 + 16
	y = h
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z == A {
		goto o
	}
	n = z - A
e:
	if n == 0 {
		D = d
		goto f
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if C != 0 {
		x = C
		goto m
	}
	c = l0
a:
	m.G0 = b - -64
	return c
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E&64 != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto p
	}
	Fn9443(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
b:
	c = D
	goto a
q:
	if l0 != 0 {
		D = l0
		goto f
	}
	c = 0
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if uint32(l0) < uint32(I) {
		goto q
	}
	goto h
i:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if K != 1 {
		c = l0
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	N = Fn12031(m, L, 8, e+-48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == -1 {
		goto r
	}
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(U)
	goto j
c:
	return 0
r:
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	if q == 0 {
		goto s
	}
	s = q
t:
	if uint32(p) <= 76 {
		goto u
	}
	t = 0
v:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[25]))))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	R = Fn27883(m, P+24459168, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	Fn4144(m, 4, 9243454, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	c = l0
	goto a
s:
	r = 25711880
	*(*int32)(unsafe.Add(a, _consts[24])) = r
	s = r
	goto t
u:
	t = p
	goto v
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = Fn11775(m, l0+16, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	f = v
	goto l
o:
	l = 1
	B = y - l
	if B != 0 {
		j = j + l
		k = k + l
		y = B
		goto n
	}
	n = i
	goto e
p:
	Fn28045(m, l0)
	a = m.M
	goto b
}
func Fn4386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, b, i, v, j, w, e, x, y, k, z, A, l, n, o int32
	var p, B, c, f, q, C, D, E, d, r, F, G, H, s, I, g int32
	var J, K, L, N, O, P, Q, R, S, T, U, t, V, W int32
	h = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	k = 1
	z = Fn9553(m, e, b+12, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	l = e
	n = k
	o = 9
f:
	p = 0
	Fn9530(m, o, n, p, p, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 24
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto g
	}
	d = c - 88
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if F == 0 {
		goto h
	}
	g = c - 80
	J = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r)+28))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	switch O + 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = h
		n = h
		o = i
		goto f
	}
a:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	goto c
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 20 {
		goto k
	}
	Fn4331(m, q, d, 9205610, 8542576)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c-74))))
	if H&12 != 0 {
		goto l
	}
	s = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
l:
	s = 2
	goto m
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 20 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4331(m, V, d, 9205610, 8786314)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Q = Fn28015(m, g, 9211274)
	a = m.M
	if Q != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4332(m, R, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
n:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c-74))))
	if U&12 != 0 {
		goto q
	}
	t = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
q:
	t = 2
	goto r
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, e, i, b, d, j, k, l, n, f, o, p, q, r, s int32
	var g, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = Fn20170(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if l1 != 0 {
		goto e
	}
	b = l0 + 32
f:
	if e != 0 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	return
a:
	return
e:
	b = l1 + 8
	goto f
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto h
	}
c:
	return
i:
	G = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto b
j:
	E = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto b
k:
	C = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	goto b
l:
	A = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto b
m:
	y = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(y)
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	goto b
n:
	w = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		goto o
	}
	Fn9443(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = Fn19995(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l&1 != 0 {
		goto p
	}
	r = Fn9499(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch t - 9 {
	case 0:
		goto m
	default:
		goto i
	case 3:
		goto n
	case 9:
		goto k
	case 10:
		goto j
	case 13:
		goto l
	}
o:
	Fn28045(m, d)
	a = m.M
	goto d
p:
	p = Fn9520(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto q
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn4329(m, J, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, l, G, d, H, e, c, I, J, f, K, s, L, n, o int32
	var t, u, v, g, w, h, x, N, p, O, y, z, q, A, P, B int32
	var C, Q, R, S, T, U, i, r, V, D, W, X, E, Y, Z, j int32
	var k, aa, ab, ac int32
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto h
	}
	p = c
i:
	if p != 0 {
		goto j
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9529(m, 1, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn4606(m, l1, e, aa, j, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if l != 3 {
		j = i
		k = z
		goto c
	}
	r = l0 + 80
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if V == 4 {
		goto k
	}
	W = Fn9553(m, r, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = i
	k = Z
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, T+16, 0, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	y = 1
	z = 2
	if l == y {
		j = y
		k = z
		goto c
	}
	q = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 4 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	B = P
	C = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	i = C
	goto f
h:
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == c {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto o
	}
	v = f
p:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == c)
	if g == c {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto p
	}
	h = w
e:
	x = h
q:
	if x != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	p = N
	goto i
o:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = L
	o = s - 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == c)
	if t == c {
		h = u
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto s
	}
	h = u
	goto e
r:
	x = 0
	goto q
t:
	Q = Fn9553(m, q, b+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		i = 0
		goto f
	}
	Fn9530(m, 9, 2, 0, 1, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	if A != 1 {
		goto t
	}
	B = 0
	C = 1
	goto n
k:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	j = i
	k = D
	goto c
l:
	E = 0
	Fn9530(m, 9, 3, E, E, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4857(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, c, u, v, d, w, x int32
	var y, z, A, B, e, f, g, C, D, E, F, h, i, j, G, H int32
	var I, J, K, L int32
	_, _, _, _, _ = A, C, E, G, I
	k = m.G0
	b = k - 128
	m.G0 = b
	Fn4834(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7601(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8447010
	Fn7603(m, 2, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9206784
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8670848
	Fn7603(m, 2, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8538379
	Fn7603(m, 2, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8538404
	Fn7603(m, 2, b - -64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8538428
	Fn7603(m, 2, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8667774
	t = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if t != 0 {
		goto b
	}
	c = 9244780
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn7603(m, 2, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8668244
	v = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if v != 0 {
		goto d
	}
	d = 9249099
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn7603(m, 2, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447137
	Fn7603(m, 2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7608(m, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn8990(m, 9220383, 65)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	if e != 0 {
		goto f
	}
	f = 9156132
g:
	if e != 0 {
		goto h
	}
	g = 6
i:
	C = Fn8990(m, f, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8990(m, 9218922, 57)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	if h != 0 {
		goto j
	}
	i = 9156132
k:
	if h != 0 {
		goto l
	}
	j = 6
m:
	G = Fn8990(m, i, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn8990(m, 9223505, 68)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn7609(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 128
		return
	}
a:
	return
b:
	c = 8930257
	goto c
d:
	d = 8930257
	goto e
f:
	f = 9356698
	goto g
h:
	g = 1
	goto i
j:
	i = 9356698
	goto k
l:
	j = 1
	goto m
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, z, b, A, n, B, g, C, D, o, p, E, q, r, F, h int32
	var i, j, k, G, d, s, t, H, I, J, K, L, N, O, u, P int32
	var Q, e, v, w, c, R, S, T, U, x, V, W, X, y, Y, Z int32
	var l int32
	f = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto f
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	o = 1
	p = Fn9547(m, g, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto c
	}
	h = g
	i = 4
	j = o
	k = 9
d:
	Fn9530(m, k, j, 0, i, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = -1
e:
	m.G0 = b + 16
	return l
h:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if s == 0 {
		goto i
	}
	I = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, s+3, l2, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5486(m, b, q, l1, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn5446(m, b, 9052334, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn5481(m, b, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	l = 0
	goto e
f:
	n = 2
	Fn9529(m, n, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		h = f
		i = f
		j = f
		k = 1
		goto d
	}
a:
	return 0
c:
	r = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 7 {
		goto h
	}
	h = r
	i = 6
	j = 2
	k = 9
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	q = D
	goto c
i:
	t = 0
	Fn8929(m, t, 2, 8889047, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = -1
	goto e
j:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Q
	v = u
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if w != 6 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn5484(m, b, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	y = v - 1
	if y != 0 {
		e = e + (P<<1&8 ^ 24)
		v = y
		goto l
	}
	goto k
m:
	if w == 0 {
		goto b
	}
	c = Fn11655(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn5484(m, b, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, r, i, s, t, u, g, j, v, w, x, y, z, A, B int32
	var k, C, D, l, e, n, E, F, f, G, H, d, I, J, o, K int32
	var p, L, q, N, O, h int32
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -20
	i = -1
	s = Fn9565(m, r, 9001052, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		h = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if j <= 0 {
		h = i
		goto c
	}
	Fn5445(m, c+-16, j+2, 9088019, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5485(m, c+-16, w, x, l1, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5446(m, c+-16, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k != 0 {
		goto e
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	h = 0
c:
	m.G0 = b - -64
	return h
a:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = k
	e = D
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if n != 6 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		d = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	d = f
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5446(m, c+-16, d+16, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto i
	}
	Fn9443(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = l - 1
	if q != 0 {
		l = q
		e = e + (C<<1&8 ^ 24)
		goto g
	}
	goto f
h:
	if n == 0 {
		goto b
	}
	E = Fn11655(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto d
i:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, l, g, r, s, h, t, u, n, d, v, w, x, o int32
	var i, e, y, z, j, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, q, W, f int32
	var X float64
	_ = U
	k = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	if k < l2 {
		goto e
	}
f:
	f = 0
c:
	m.G0 = b - -64
	return f
d:
	Fn9443(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = g
	goto c
e:
	l = k
g:
	g = -1
	r = Fn5461(m, l0, c+-52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		f = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h&1 != 0 {
		f = g
		goto c
	}
	t = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if 0 < h {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn11308(m, T, c+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = l + 1
	if q != l2 {
		l = q
		goto g
	}
	goto f
a:
	return 0
h:
	n = 0
j:
	d = Fn5463(m, l0, c+-8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto c
	}
	w = Fn5456(m, l0, c+-4, c+-28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 58 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9577(m, c+-48, d, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = n + 2
	if p < h {
		n = p
		goto j
	}
	goto i
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9578(m, c+-48, d, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	if o != 36 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = Fn5457(m, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < z {
		goto m
	}
	j = 0
	A = Fn11638(m, e, i, c+-12, c+-24, j, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch A - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9583(m, c+-48, d, J, e, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*float64)(unsafe.Add(a, uint32(b)+40))
	Fn9580(m, c+-48, d, G, X)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9577(m, c+-48, d, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, i, w, x, j, y, z, c, d, e, A, k int32
	var B, C, D, E, f, l, g, h, F, n, G, H, I, o, J, K int32
	var p, L, N, q, O, r, P, Q int32
	_ = G
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	if u == 8 {
		goto d
	}
	i = 0
e:
	w = Fn9566(m, t, i, 9069318, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
d:
	i = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	d = Fn28022(m, l2)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < E {
		goto l
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if c != 0 {
		goto i
	}
	goto h
j:
	base.MemoryCopy(m, k, l2, d)
	goto k
l:
	f = 0
	l = f
	g = f
	h = f
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = 0
	G = Fn10036(m, F+g, b+8, b+32, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(I+h)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn9584(m, l1, o+16, J, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = l + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if p < L {
		l = p
		g = g + 16
		h = h + 4
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if N == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, b, e, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var i, C, D, f, j, E, F, G, h, H, k, I, J, c, K, L int32
	var N, O, P, Q, g, d, l, R, n, S, T, U int32
	_ = s
	o = m.G0
	b = o - 16
	m.G0 = b
	e = Fn5988(m, l2, l3, l1, b+12, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	if l5 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if u == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if v&64 == 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l5
c:
	if l6 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if y == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if z&64 == 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l6
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l7 != 0 {
		goto l
	}
	f = i
m:
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = l3
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = l2
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+68)) = uint8(base.B2i32(l4 != j))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(l2, l3), float64(1000)))
	E = Fn11418(m, 8502086, 26)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 1 {
		c = j
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn5989(m, e, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = Fn5992(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		c = h
		goto e
	}
	Fn5927(m, l0, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = h
f:
	if g == 0 {
		goto b
	}
	d = g
n:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto o
	}
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5987(m, e, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
p:
	m.G0 = b + 16
	return
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = Fn9987(m, q, r, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto p
h:
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w + 1
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = A + 1
	goto k
l:
	Fn5548(m, i, l7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto m
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5928(m, l0, e, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn5929(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		g = c
		goto f
	}
	if N != 0 {
		g = c
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	Fn5993(m, c, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = c
	goto n
o:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn5906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, e, l, n, o, d, p, q, r, f, s, t, u, g, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, H, I, J, c int32
	var K, L, N, i, O, j, P, Q, R int32
	_ = D
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	n = Fn9565(m, l, 8496183, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	d = e - 83312
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+120)))
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(base.B2i32(q != 1))
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = Fn5842(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	g = 0
	v = Fn5476(m, g, g, b+40, 9068399, 8580701, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+120)))
	if z == 1 {
		goto f
	}
	h = 36
g:
	A = Fn5914(m, d, f, x, v, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+120)))
	if I != 1 {
		goto i
	}
	c = Fn9464(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	i = e - 17756
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		goto j
	}
	j = e - 17752
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = c
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = 43
	goto g
h:
	C = *(*int32)(unsafe.Add(a, _consts[45]))
	D = Fn9987(m, C, 8852137, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn5934(m, l0, l1, d, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto c
}
func Fn6217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, r, E, X, Y, F, Z, aa, G, ab, f, ac, g, s, b, ad int32
	var t, h, ae, H, af, u, v, I, J, K, i, L, j, N, ag, d int32
	var ah, k, ai, aj, ak, al, am, l, an, w, e, O, ao, c, ap, P int32
	var Q, aq, ar, x, y, as, R, z, S, n, o, at, T, au, av, U int32
	var A, V, B, p, aw, ax, C, ay, az, aA, q, aB, aC, aD, W int32
	_ = aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if r == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 1 {
		goto k
	}
	g = l0 + 48
	s = D - 12
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto l
	}
	C = b
m:
	if C == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9530(m, 3, 1, az+16, 0, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
f:
	return
j:
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if E != 0 {
		goto o
	}
p:
	F = 0
	Fn11878(m, F, 8491231, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
o:
	X = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	if X == Y {
		goto f
	}
	goto p
a:
	return
k:
	G = 1
	Fn9529(m, G, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
q:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(w+aC)+12))
	if aD&4 != 0 {
		goto r
	}
	W = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aB&528 == 0 {
		goto q
	}
	goto b
t:
	if e == 0 {
		goto b
	}
	q = e
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		d = t
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if h == b {
		d = t
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ae&1 != 0 {
		goto u
	}
	K = h
v:
	i = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(i == b)
	if i == b {
		j = L
		goto d
	}
	if i != 0 {
		K = i
		goto v
	}
	j = L
d:
	N = j
w:
	if N == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	d = ag
g:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah&-1073741824 == 1073741824 {
		goto y
	}
	w = d
z:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == ao {
		goto t
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e != 0 {
		goto A
	}
B:
	P = O + 88
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto C
	}
	x = Q
D:
	y = *(*int32)(unsafe.Add(a, uint32(P)+16))
	as = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y+(as|x)<<2)))
	if R == -1 {
		goto E
	}
	z = R + y
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == c {
		B = z
		goto h
	}
	n = z
	o = S
F:
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if at != x {
		goto e
	}
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != au {
		goto e
	}
	av = Fn28009(m, o+16, c+16, T)
	a = m.M
	if av == 0 {
		B = n
		goto h
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto G
	}
	A = U + y
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != c {
		n = A
		o = V
		goto F
	}
	B = A
h:
	p = B
i:
	if p == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aw
	goto c
x:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	C = ax
	goto m
u:
	H = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if H == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+288))
	u = af
	v = H - 1
I:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(I == b)
	if I == b {
		j = J
		goto d
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto I
	}
	j = J
	goto d
H:
	N = 0
	goto w
y:
	k = d
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if ai&64 != 0 {
		goto K
	}
	l = k
L:
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if an&-1073741824 == 1073741824 {
		k = l
		goto J
	}
	w = l
	goto z
K:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = Fn11333(m, 25638692, aj)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	l = am
	goto L
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&4 != 0 {
		q = e
		goto c
	}
	goto B
C:
	aq = Fn11774(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = ar
	goto D
E:
	p = 0
	goto i
G:
	p = 0
	goto i
n:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return
r:
	W = 3
	goto s
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, s, e, j, d, t, c, L, u, k, f, g, v, h, l int32
	var w, x, N, y, O, z, n, A, B, C, o, D, P, E, Q, p int32
	var q, F, R, S, G, T, U, r, H, I, V, W, J, X, Y, i int32
	K = m.G0
	b = K - 4096
	m.G0 = b
	s = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(e) <= uint32(d) {
		i = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(c+(e+d<<1)-4086) < 4294963199 {
		i = s
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	L = 47
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(L)
	u = c + 1
	k = l1 + 16
	if d <= 0 {
		p = c
		q = u
		goto b
	}
	if d == 1 {
		goto e
	}
	f = k
	g = c
	v = d & 2147483646
f:
	h = g + b
	l = 2
	w = 47
	*(*uint8)(unsafe.Add(a, uint32(h+l))) = uint8(w)
	x = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(N)
	y = 4
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(w)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(O)
	z = f + l
	n = g + y
	A = v - l
	if A != 0 {
		f = z
		g = n
		v = A
		goto f
	}
	B = g + 5
	if d&1 == 0 {
		p = n
		q = B
		goto b
	}
	C = z
	o = n
	D = B
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(P)
	E = o + 2
	Q = 47
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(Q)
	p = E
	q = o + 3
b:
	F = b + q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	G = p + b + 6
	if e != 0 {
		goto h
	}
i:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(G+e))) = uint8(T)
	U = m.G0
	r = U - 48
	m.G0 = r
	H = Fn27799(m, b, r+44, 25711556, 25711560, 1)
	a = m.M
	I = -1
	if H == I {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[50]))
	W = Fn27794(m, H, V, 0)
	a = m.M
	J = W
k:
	m.G0 = r + 48
	if J != -1 {
		i = 0
		goto a
	}
	X = Fn6387(m, j, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto l
	}
	i = X
a:
	m.G0 = b + 4096
	return i
c:
	base.MemoryCopy(m, b, t+16, c)
	goto d
e:
	C = k
	o = c
	D = u
	goto g
h:
	base.MemoryCopy(m, G, k, e)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	J = I
	goto k
l:
	return 0
}
func Fn6414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, B, C, D, n, f, o, p, g, E, q, h int32
	var r, i, s, F, G, H, t, I, J, c, K, L, N, j, u, O int32
	var v, k, P, l, Q, R, d, e, S, w, T int32
	x = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	A = Fn9565(m, z, 8990918, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = n - 72
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto c
	}
d:
	g = 0
	Fn11878(m, g, 8895068, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(n-44)))
	if h != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch K - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		q = p
		goto e
	}
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto j
	}
k:
	s = 0
	Fn11878(m, s, 8895068, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	if uint32(h) <= 3 {
		goto m
	}
	t = i
n:
	I = Fn6406(m, f, t, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto g
j:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if i != 0 {
		goto l
	}
	goto k
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	H = *(*int32)(unsafe.Add(a, uint32(i+G)))
	t = H
	goto n
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v != 0 {
		goto o
	}
	k = 9357320
p:
	P = Fn28022(m, k)
	a = m.M
	l = Fn11302(m, O, k, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 1 {
		goto b
	}
	d = Fn28022(m, u)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	if d != 0 {
		goto q
	}
r:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	goto b
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	Fn6415(m, c, L, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
o:
	k = v
	goto p
q:
	base.MemoryCopy(m, w, u, d)
	goto r
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, g, o, A, p, h, B, i, C, D, b, c, E, q, F int32
	var r, j, k, s, G, t, l, H, n, I, J, d, e, K, u, L int32
	var v, w, f, N, O, x, P int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p != 0 {
		goto g
	}
	h = 9357320
h:
	B = Fn28022(m, h)
	a = m.M
	i = Fn11302(m, A, h, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 1 {
		goto b
	}
	b = Fn28022(m, o)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = c + 16
	if b != 0 {
		goto i
	}
j:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i))) = c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	f = w
m:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N == 1 {
		goto n
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x != 0 {
		f = x
		goto m
	}
c:
	P = m.G0
	m.G0 = P + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = p
	goto h
a:
	return
i:
	base.MemoryCopy(m, q, o, b)
	goto j
k:
	j = r
o:
	k = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if t != 0 {
		goto p
	}
	l = 9357320
q:
	H = Fn28022(m, l)
	a = m.M
	n = Fn11302(m, G, l, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if J != 1 {
		goto e
	}
	d = Fn28022(m, s)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto r
	}
s:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(n))) = e
e:
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v != 0 {
		j = v
		goto o
	}
	goto l
p:
	l = t
	goto q
r:
	base.MemoryCopy(m, u, s, d)
	goto s
n:
	Fn6415(m, f, 1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, Q, k, R, S, c, e int32
	var l, T, U, V, q, n, r, s, W, X, t, u, v, w, Y, d int32
	var h, Z, aa, x, ab, ac, y, ad, ae, af, z, ag, ah, ai, A, aj int32
	var B, C, ak, f, g, al, i, am, an, ao, o, p, D, ap, aq, E int32
	var F, j int32
	var ar int64
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	I = Fn9565(m, H, 8514543, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N == 0 {
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P != 101 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	S = m.G0
	c = S - 128
	m.G0 = c
	e = 0
i:
	l = e + k
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		n = e
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if U == 0 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if V == 0 {
		goto k
	}
	q = e + 3
	if q != 102 {
		e = q
		goto i
	}
	j = -1
c:
	m.G0 = c + 128
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 32
	return
a:
	return
e:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn6481(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
f:
	Fn11872(m, 2, 8878012, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
h:
	Fn11872(m, 2, 8878222, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	r = -1
	if n != 101 {
		j = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	s = c + 16
	base.MemoryFill(m, s, int32(0), int32(102))
	W = Fn27562(m, c+4, R, base.I32_wrap_i64(ar), k, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = c + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	if W == 0 {
		j = r
		goto c
	}
	v = 16
	w = 0
	Y = m.G0
	d = Y - v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(w)
	h = w
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = aa + h
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = ac + h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ae = Z | (ab ^ ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	z = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x+z))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y+z))))
	ai = af | (ag ^ ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ai)
	A = h + 2
	if 102 != A {
		h = A
		goto o
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	B = 1
	C = 16
	ak = m.G0
	f = ak - C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c + C
	g = 0
p:
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(al+g))) = uint8(i)
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+g+1))) = uint8(i)
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(an+g+2))) = uint8(i)
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+g+3))) = uint8(i)
	o = g + 4
	if 100 != o {
		g = o
		goto p
	}
	p = o
	D = 2
q:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+p))) = uint8(aq)
	E = 1
	F = D - E
	if F != 0 {
		p = p + E
		D = F
		goto q
	}
	j = int32(uint32(aj-B)>>31) - B
	goto c
k:
	n = e + 2
	goto b
j:
	n = e + 1
	goto b
m:
	Fn28045(m, u)
	a = m.M
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
}
func Fn6568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b0, q, b1, b2, b3, b4, b5, b6, b7, b8, K, b9, T, U, ca, d int32
	var cb, ar, V, as, ag, cc, at, cd, au, W, av, ce, cf, aw, ax, ay int32
	var c, cg, az, aA, aB, X, s, aC, ah, aD, r, aE, ai, aF, Y, aG int32
	var aH, aI, aJ, aj, ak, aK, aL, aM, aN, aO, aP, aQ, aR, al, am, aS int32
	var aT, aU, ch int32
	var t, ci, cj, ck, cl, cm, cn, co, cp, u, h, cq, cr, o, an, aV int64
	var e, aW, b, v, cs, w, f, x, i, ct, p, cu, y, z, j, cv int64
	var cw, A, k, cx, Z, B, l, cy, cz, L, C, n, aX, aY, g, cA int64
	var cB, aZ, a0, a1, a2, a3, a4, cC, cD, N, a5, a6, a7, a8, D, cE int64
	var cF, a9, ba, bb, bc, E, bd, be, bf, bg, cG, cH, bh, bi, bj, bk int64
	var F, G, bl, bm, bn, bo, cI, cJ, cK, bp, bq, H, br, bs, bt, bu int64
	var bv, bw, I, cL, cM, cN, bx, by, bz, bA, cO, cP, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, J, aa, cQ, O int64
	var bQ, cR, cS, bR, ap, cT, ab, cU, bS, bT, cV, P, bU, cW, cX, bV int64
	var bW, cY, Q, cZ, bX, c0, bY, c1, ac, c2, c3, R, c4, c5, c6, ad int64
	var c7, c8, ae, c9, da, S, db, dc, dd, af, de, df, bZ, aq, dg, dh int64
	var di, dj, dk, dl, dm, dn int64
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 12
	b2 = Fn9565(m, b1, 8580701, q)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b6 != 32 {
		goto d
	}
	K = Fn9468(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	T = K + 16
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = m.G0
	d = ca - 128
	m.G0 = d
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = t
	ci = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cp
	ar = 0
	V = ar
	as = ar
e:
	ag = d - -64 + V
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	at = d + V
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = cc - (as + cd)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(au)
	W = 1
	av = ag + W
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(at+W))))
	aw = 8
	ax = ce - (cf + int32(uint32(au)>>(uint(aw)%32))&W)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	ay = V + 2
	if ay != 64 {
		V = ay
		as = int32(uint32(ax)>>(uint(aw)%32)) & W
		goto e
	}
	c = d - -64
	cg = *(*int32)(unsafe.Add(a, uint32(c+60)))
	az = 3
	u = base.I64_extend_i32_u(int32(uint32(cg) >> (uint(az) % 32)))
	h = -683901
	cq = int64(*(*uint16)(unsafe.Add(a, uint32(c+42))))
	aA = c + 44
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	o = 16
	an = 2031616
	aV = u*h + (cq | cr<<(uint(o)%64)&an)
	e = -1048576
	aW = aV - e
	b = 21
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = 5
	s = 2097151
	v = aW>>(uint(b)%64) + base.I64_extend_i32_u(int32(uint32(aB)>>(uint(X)%32))&s)
	aC = c + 49
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	w = 7
	f = 2097151
	x = int64(uint64(cs)>>(uint(w)%64)) & f
	i = -997805
	ah = c + 23
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = 24
	aE = c + 27
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	p = 8
	ai = c + 28
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = 2
	aF = *(*int32)(unsafe.Add(a, uint32(c+52)))
	Y = 4
	z = base.I64_extend_i32_u(int32(uint32(aF)>>(uint(Y)%32)) & s)
	j = 654183
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(c+48))))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	A = int64(uint64(base.I64_extend_i32_u(int32(uint32(aB)>>(uint(r)%32)))|cv<<(uint(p)%64)|cw<<(uint(o)%64))>>(uint(y)%64)) & f
	k = 136657
	aG = c + 57
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	Z = 6
	B = int64(uint64(cx)>>(uint(Z)%64)) & f
	l = 666643
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(aG))))
	L = 1
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cy<<(uint(p)%64)|cz<<(uint(o)%64))>>(uint(L)%64)) & f
	n = 470296
	aX = x*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|ct<<(uint(p)%64)|cu<<(uint(o)%64))>>(uint(y)%64))&f + z*j + A*k + B*l + C*n
	aY = aX - e
	g = -2097152
	aH = c + 21
	cA = int64(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aZ = x*n + (cA | cB<<(uint(o)%64)&an) + z*l + A*j
	a0 = aZ - e
	a1 = base.I64_extend_i32_u(int32(uint32(aD)>>(uint(X)%32))&s) + x*j + z*n + A*i + C*l + int64(uint64(a0)>>(uint(b)%64))
	a2 = a1 - e
	a3 = v*h + aX - aY&g + a2>>(uint(b)%64)
	a4 = a3 - e
	aI = c + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(c+41))))
	N = 3
	aj = 6
	a5 = base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(aj)%32))&s) + u*i + B*k + C*h
	a6 = a5 - e
	a7 = u*k + int64(uint64(base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(r)%32)))|cC<<(uint(p)%64)|cD<<(uint(o)%64))>>(uint(N)%64)) + B*h + a6>>(uint(b)%64)
	a8 = a7 - e
	D = aV - aW&g + a8>>(uint(b)%64)
	ak = c + 15
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	aL = c + 19
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = c + 20
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(aM))))
	a9 = base.I64_extend_i32_u(int32(uint32(aK)>>(uint(aj)%32))&s) + A*l
	ba = a9 - e
	bb = x*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aK)>>(uint(r)%32)))|cE<<(uint(p)%64)|cF<<(uint(o)%64))>>(uint(N)%64)) + A*n + int64(uint64(ba)>>(uint(b)%64))
	bc = bb - e
	E = a7 - a8&g
	bd = aZ - a0&17592183947264 + int64(uint64(bc)>>(uint(b)%64)) + v*i + D*k + E*h
	be = bd - e
	bf = a1 + v*k - a2&g + D*h + be>>(uint(b)%64)
	bg = bf - e
	aN = c + 31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c+35))))
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bh = base.I64_extend_i32_u(int32(uint32(aO)>>(uint(Y)%32))&s) + x*h + z*k + u*n + B*j + C*i
	bi = bh - e
	bj = z*h + int64(uint64(base.I64_extend_i32_u(int32(uint32(aO)>>(uint(r)%32)))|cG<<(uint(p)%64)|cH<<(uint(o)%64))>>(uint(L)%64))&f + u*j + B*i + C*k + bi>>(uint(b)%64)
	bk = bj - e
	F = a5 - a6&g + bk>>(uint(b)%64)
	G = bj - bk&g
	bl = a9 - ba&8796090925056 + v*n + D*j + E*i + F*k + G*h
	bm = bl - e
	bn = bb - bc&9223372036852678656 + v*j + D*i + E*k + F*h + bm>>(uint(b)%64)
	bo = bn - e
	aP = c + 10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = c + 14
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	bp = x*k + int64(uint64(cK)>>(uint(w)%64))&f + z*i + A*h + u*l + B*n + C*j + aY>>(uint(b)%64)
	bq = bp - e
	H = bh - bi&g + bq>>(uint(b)%64)
	br = base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(Y)%32))&s) + D*l + E*n + F*j + G*i + H*k
	bs = br - e
	bt = v*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(r)%32)))|cI<<(uint(p)%64)|cJ<<(uint(o)%64))>>(uint(L)%64))&f + D*n + E*j + F*i + G*k + H*h + bs>>(uint(b)%64)
	bu = bt - e
	bv = bp - bq&g + a4>>(uint(b)%64)
	bw = bv - e
	I = bw >> (uint(b) % 64)
	al = c + 7
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	am = c + 2
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = c + aj
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	bx = F*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aS)>>(uint(r)%32)))|cM<<(uint(p)%64)|cN<<(uint(o)%64))>>(uint(y)%64))&f + G*n + H*j
	by = bx - e
	bz = E*l + int64(uint64(cL)>>(uint(w)%64))&f + F*n + G*j + H*i + by>>(uint(b)%64)
	bA = bz - e
	cO = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	bB = H*l + (cO | cP<<(uint(o)%64)&an)
	bC = bB - e
	bD = base.I64_extend_i32_u(int32(uint32(aS)>>(uint(X)%32))&s) + G*l + H*n + bC>>(uint(b)%64)
	bE = bD - e
	bF = bB - bC&g + I*l
	bG = I*n + bD - bE&g + bF>>(uint(b)%64)
	bH = I*j + bx - by&g + bE>>(uint(b)%64) + bG>>(uint(b)%64)
	bI = bz + I*i - bA&g + bH>>(uint(b)%64)
	bJ = I*k + br - bs&g + bA>>(uint(b)%64) + bI>>(uint(b)%64)
	bK = bt + I*h - bu&g + bJ>>(uint(b)%64)
	bL = bl - bm&g + bu>>(uint(b)%64) + bK>>(uint(b)%64)
	bM = bn - bo&g + bL>>(uint(b)%64)
	bN = bd - be&g + bo>>(uint(b)%64) + bM>>(uint(b)%64)
	bO = bf - bg&g + bN>>(uint(b)%64)
	bP = a3 - a4&g + bg>>(uint(b)%64) + bO>>(uint(b)%64)
	ao = bP>>(uint(b)%64) + (bv - bw&g)
	J = ao >> (uint(b) % 64)
	aa = J*l + bF&f
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aa)
	aU = 1
	cQ = int64(uint64(aa) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(cQ)
	O = J*n + bG&f + aa>>(uint(b)%64)
	bQ = 11
	cR = int64(uint64(O) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(cR)
	cS = int64(uint64(O) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+az))) = uint8(cS)
	bR = 31
	ap = 5
	cT = int64(uint64(aa)>>(uint(o)%64))&bR | O<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cT)
	ab = J*j + bH&f + O>>(uint(b)%64)
	cU = int64(uint64(ab) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cU)
	bS = 1572864
	bT = 19
	cV = ab<<(uint(y)%64) | int64(uint64(O&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(cV)
	P = J*i + bI&f + ab>>(uint(b)%64)
	bU = 9
	cW = int64(uint64(P) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(cW)
	cX = int64(uint64(P) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(cX)
	bV = 2080768
	bW = 14
	cY = P<<(uint(w)%64) | int64(uint64(ab&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cY)
	Q = J*k + bJ&f + P>>(uint(b)%64)
	cZ = int64(uint64(Q) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(cZ)
	bX = 4
	c0 = int64(uint64(Q) >> (uint(bX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(c0)
	bY = 17
	c1 = Q<<(uint(bX)%64) | int64(uint64(P&1966080)>>(uint(bY)%64))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(c1)
	ac = J*h + bK&f + Q>>(uint(b)%64)
	c2 = int64(uint64(ac) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c2)
	c3 = ac<<(uint(L)%64) | int64(uint64(Q&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(c3)
	R = bL&f + ac>>(uint(b)%64)
	c4 = int64(uint64(R) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(c4)
	c5 = int64(uint64(R) >> (uint(y) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(c5)
	c6 = R<<(uint(Z)%64) | int64(uint64(ac&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c6)
	ad = bM&f + R>>(uint(b)%64)
	c7 = int64(uint64(ad) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(c7)
	c8 = int64(uint64(ad) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c8)
	ae = bN&f + ad>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ae)
	c9 = ad<<(uint(N)%64) | int64(uint64(R&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(c9)
	da = int64(uint64(ae) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(da)
	S = bO&f + ae>>(uint(b)%64)
	db = int64(uint64(S) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+25))) = uint8(db)
	dc = int64(uint64(S) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(dc)
	dd = int64(uint64(ae)>>(uint(o)%64))&bR | S<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dd)
	af = bP&f + S>>(uint(b)%64)
	de = int64(uint64(af) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(de)
	df = af<<(uint(y)%64) | int64(uint64(S&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+26))) = uint8(df)
	bZ = af >> (uint(b) % 64)
	aq = bZ + ao&f
	dg = int64(uint64(aq) >> (uint(bY) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dg)
	dh = int64(uint64(aq) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(dh)
	di = aq<<(uint(w)%64) | int64(uint64(af&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(di)
	dj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bZ)+base.I32_wrap_i64(ao)) >> (uint(aU) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(dj)
	dk = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(T))) = dn
	m.G0 = d + 128
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+48)) = uint8(ch)
b:
	m.G0 = q + 16
	return
a:
	return
c:
	b4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn6481(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
d:
	b7 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn9541(m, b7, 1, 8749546, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7059(m *base.Module, l0 int32) {
	a := m.M
	var q, r, h, s, i, t, u, v, f, w, x, y, z, A, j, B int32
	var C, k, g, D, d, E, F, l, G, H, e, I, b, J, n, K int32
	var L, N, O, c, P, o, Q, R, S, T, U int32
	var p int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	h = l0 - 120
	Fn6976(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if i != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0-112))))
	if u != 0 {
		goto j
	}
k:
	f = l0 - 48
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 7 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	Fn11467(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if z == 0 {
		goto e
	}
	Fn11805(m, l0-40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j&-2 == 2 {
		goto l
	}
	k = j
m:
	if k&-2 != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if g != 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if d == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	l = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&-2 != 10 {
		goto f
	}
	e = l0 - 40
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if b == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L&-1008 != 0 {
		goto d
	}
	Fn11215(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	Fn9628(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if c == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
f:
	Fn11604(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = m.G0
	m.G0 = U + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn11467(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	Fn11805(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	Fn11805(m, l0-16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D - 1
	goto o
p:
	Fn11600(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
q:
	Fn11600(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, B, n, C, d, D, o, p, E, q, e, r, F, G, f int32
	var g, h, i, H, s, I, t, J, u, K, v, c, L, N, j, b int32
	var O, P, Q, R, S, T, w, U, x, V, W, y, X, z, Y, Z int32
	var aa, A, ab int32
	var ac int64
	k = 0
	l = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != l {
		goto h
	}
	d = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		e = q
		goto c
	}
	s = 0
j:
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	t = Fn11258(m, I, 8738925, 12)
	a = m.M
	if t == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(J+20)))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if u != 0 {
		goto l
	}
	v = K
m:
	c = v
n:
	if c == 0 {
		j = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		j = 6
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	j = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	b = Fn9465(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(P)
	ac = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	R = Fn11416(m, b, s, 1, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = T & 64
	if R == -1 {
		goto o
	}
	if w != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	return
b:
	Fn9530(m, g, i, 0, f, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
h:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = 0
		g = l
		h = k
		i = k
		goto b
	}
a:
	return
c:
	r = 16
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = Fn28022(m, e+r)
	a = m.M
	if F == G {
		s = e
		goto j
	}
	f = r
	g = 9
	h = d
	i = 1
	goto b
i:
	o = 1
	p = Fn9547(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto c
	}
	f = 16
	g = 9
	h = d
	i = o
	goto b
k:
	c = 0
	goto n
l:
	v = u
	goto m
o:
	if w != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	z = X - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, I, o, J, c, K, p, q, L, r, d, s, N, O, t, e int32
	var P, u, v, Q, R, g, w, S, h, T, x, y, z, b, A, U int32
	var V, W, B, C, X, D, i, E, F, G, H, j, k, l, n, Y int32
	f = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto f
	}
	c = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 6 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		d = r
		goto b
	}
	t = 0
h:
	e = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P != 6 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	g = R
j:
	w = 16
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = g + w
	T = Fn28022(m, h)
	a = m.M
	if S == T {
		goto k
	}
	x = e
	y = w
	z = 2
l:
	j = x
	k = z
	l = y
	n = 9
c:
	Fn9530(m, n, k, 0, l, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
f:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		j = f
		k = f
		l = f
		n = 1
		goto c
	}
a:
	return
d:
	j = G
	k = H
	l = 16
	n = 9
	goto c
k:
	b = -216
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	U = Fn28015(m, A, t+16)
	a = m.M
	if U == 0 {
		goto n
	}
o:
	B = b + 12
	if B != 0 {
		b = B
		goto m
	}
	i = 0
p:
	if i == 0 {
		goto q
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = (E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))) & 65535
	return
b:
	s = 16
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = Fn28022(m, d+s)
	a = m.M
	if N == O {
		t = d
		goto h
	}
	x = c
	y = s
	z = 1
	goto l
g:
	p = 1
	q = Fn9547(m, c, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	G = c
	H = p
	goto d
i:
	u = 2
	v = Fn9547(m, e, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		G = e
		H = u
		goto d
	}
	g = v
	goto j
e:
	*(*int32)(unsafe.Add(a, _consts[61])) = 25667104
	*(*int32)(unsafe.Add(a, _consts[62])) = A
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))))
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, _consts[65])) = X
	D = 8
	*(*int32)(unsafe.Add(a, _consts[66])) = (C<<(uint(D)%32) | int32(uint32(C)>>(uint(D)%32))) & 65535
	i = 25667088
	goto p
n:
	if h == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	W = Fn28015(m, V, h)
	a = m.M
	if W == 0 {
		goto e
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, b, x, g, y, d, z, A, h, i, B, j, e, C, D int32
	var k, l, E, n, o, p, q, r, s, F, t, u, v, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var c int64
	f = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	h = 1
	i = Fn9547(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		n = d
		o = h
		goto f
	}
	j = i
g:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	k = 2
	l = Fn9547(m, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		t = l
		goto b
	}
	n = e
	o = k
f:
	p = 9
	q = n
	r = o
	s = 4
i:
	Fn9530(m, p, r, 0, s, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = 16
	v = Fn27859(m, j+u, t+u, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	H = Fn11261(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9577(m, l1, 8971875, 6, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9577(m, l1, 8674545, 6, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, 8580805, 7, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9577(m, l1, 8415228, 7, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8644957, 6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9577(m, l1, 8621733, 7, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8415110, 7, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9577(m, l1, 8415102, 7, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9582(m, l1, 8915542, 8, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		p = 1
		q = f
		r = f
		s = 0
		goto i
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	t = D
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, c, o, p, q, e, h, r, s, i, t, u, v, w int32
	var x, y, z, A, B, C, D, f, j, E, g, F, k, G, H, l int32
	_ = G
	d = 0
	n = m.G0
	b = n - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	c = Fn7525(m, l0, l1, d, l3, d, b+588, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+588))
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	Fn9252(m, c, 9351973, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(i)
	t = Fn9249(m, c, b - -64, 511, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if 9 < uint32((v-48)&255) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if 9 < uint32((w-48)&255) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if 9 < uint32((x-48)&255) {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if y == 32 {
		goto d
	}
b:
	z = Fn9249(m, c, b - -64, 511, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b - -64
	Fn9220(m, l0, l3, l2, 2, 1, 24, 8574827, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = e
h:
	if f == 0 {
		goto i
	}
	j = f
j:
	Fn8081(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	g = 0
	if c == g {
		l = g
		goto k
	}
	k = g
l:
	G = Fn9235(m, c, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = k
k:
	m.G0 = b + 592
	return l
m:
	Fn8081(m, e)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		k = 1
		goto l
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9220(m, l0, l3, l2, 2, 1, 66, 8565630, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+588))
	f = q
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9220(m, l0, l3, l2, 2, 1, 19, 8566823, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
	goto j
d:
	B = Fn28007(m, b - -64, 0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 4294967195 < uint32(B-300) {
		goto m
	}
	goto c
	goto d
}
func Fn7534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, c, o, p, q, e, h, r, s, i, t, u, v, w int32
	var x, y, z, A, B, C, D, f, j, E, g, F, k, G, H, l int32
	_ = G
	d = 0
	n = m.G0
	b = n - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = d
	c = Fn7525(m, l0, l1, d, l3, d, b+588, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+588))
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	Fn9252(m, c, 9351984, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(i)
	t = Fn9249(m, c, b - -64, 511, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if 9 < uint32((v-48)&255) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if 9 < uint32((w-48)&255) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if 9 < uint32((x-48)&255) {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if y == 32 {
		goto d
	}
b:
	z = Fn9249(m, c, b - -64, 511, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b - -64
	Fn9220(m, l0, l3, l2, 2, 1, 27, 8580673, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = e
h:
	if f == 0 {
		goto i
	}
	j = f
j:
	Fn8081(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	g = 0
	if c == g {
		l = g
		goto k
	}
	k = g
l:
	G = Fn9235(m, c, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = k
k:
	m.G0 = b + 592
	return l
m:
	Fn8081(m, e)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		k = 1
		goto l
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9220(m, l0, l3, l2, 2, 1, 66, 8565630, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+588))
	f = q
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9220(m, l0, l3, l2, 2, 1, 19, 8566823, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
	goto j
d:
	B = Fn28007(m, b - -64, 0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 4294967195 < uint32(B-300) {
		goto m
	}
	goto c
	goto d
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, K, L, s, t, u, N, O int64
	var P, b, v, w, Q, x, y, z, A, B, C, R, D, E, F, G int32
	var S, H, f, T, c, U, V, I, g, W, d, X, Y, Z, aa, h int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, J, i int32
	var ap, e, aq, ar int32
	_, _, _ = U, X, aq
	j = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(v) {
		goto f
	}
	if v == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 3 {
		goto g
	}
	z = 2
	if y == z {
		goto c
	}
	A = 1
	B = l0 + 48
	C = Fn9550(m, B, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C != 2 {
		goto h
	}
	D = B
	E = 9
	F = A
	G = z
i:
	Fn9530(m, E, F, 0, G, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_div(base.F64_convert_i64_s(N), float64(1e+06)), base.F64_convert_i64_s(O))
	goto b
g:
	J = 16
	i = b + J
	ap = m.G0
	e = ap - J
	m.G0 = e
	if i != 0 {
		goto j
	}
k:
	m.G0 = e + 16
	goto d
e:
	if l2 != 0 {
		goto l
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(K)
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_div(base.F64_convert_i64_s(L), float64(1e+06))
	an = Fn11854(m, 0, 8890488, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto b
c:
	I = 16
	g = b + I
	W = m.G0
	d = W - I
	m.G0 = d
	if g != 0 {
		goto m
	}
n:
	m.G0 = d + 16
	goto e
h:
	H = 16
	f = b + H
	T = m.G0
	c = T - H
	m.G0 = c
	if f != 0 {
		goto o
	}
p:
	m.G0 = c + 16
	if C == 0 {
		goto e
	}
	goto d
f:
	w = 1
	Fn9529(m, 0, w)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		x = 0
		D = x
		E = w
		F = x
		G = 0
		goto i
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	U = Fn27780(m, 0, 1000, c+8)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = 1000000000
	n = base.I64_div_u_s(k, l)
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	V = base.I32_div_u_s(base.I32_wrap_i64(k-n*l), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(V)
	goto p
m:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	X = Fn27780(m, 0, 1000, d+8)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	Y = base.I32_div_u_s(base.I32_wrap_i64(o-q*p), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(Y)
	goto n
l:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Z = Fn122(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Fn315(m, r, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn11261(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	Fn9577(m, l1, 8971878, 3, base.I32_wrap_i64(r))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8971819, 4, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = base.I32_div_s(ah, int32(-60))
	Fn9577(m, l1, 8443710, 11, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9577(m, l1, 8820109, 7, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn333(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	aq = Fn27780(m, 0, 1000, e+8)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	t = 1000000000
	u = base.I64_div_u_s(s, t)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	ar = base.I32_div_u_s(base.I32_wrap_i64(s-u*t), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(ar)
	goto k
}
func Fn7817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, B, b, l, C, n, D, E, d, F, G, H, I, o, p, q int32
	var r, e, s, J, K, t, L, N, f, O, u, v, P, Q, R, g int32
	var w, x, S, T, U, y, V, z, A, h, i, j, k, W int32
	var X, Y int64
	c = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto e
	}
	n = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	h = q
	i = n
	j = o
	k = r
b:
	Fn9530(m, h, j, 0, k, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	m.G0 = b + 32
	return
e:
	Fn9529(m, 2, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		h = 1
		i = c
		j = c
		k = 0
		goto b
	}
a:
	return
c:
	e = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 4 {
		goto m
	}
	t = 2
	L = Fn9553(m, e, b+28, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		z = e
		A = t
		goto d
	}
n:
	if l != 2 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Y = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
p:
	Fn9213(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9243(m, s, 4, 0, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	y = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	Fn9216(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
f:
	E = *(*int32)(unsafe.Add(a, _consts[67]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G == H {
		goto c
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
d:
	h = 9
	i = z
	j = A
	k = 0
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	goto n
o:
	f = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 4 {
		goto s
	}
	v = 3
	P = Fn9553(m, f, b+24, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		z = f
		A = v
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = R
t:
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	w = 1000000
	x = base.I32_div_s(g, w)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X + base.I64_extend_i32_s(x)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(g - x*w)
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	g = u
	goto t
q:
	y = 2
	goto r
}
func Fn7993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, g, k, d, c, q, r, s, h, l, t, n, u, v, i int32
	var w, e, x, y, j, f, z, o, A, B int32
	b = Fn9493(m, 3, l1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = b + 16
	if l1 != 0 {
		goto e
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
	i = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 1 {
		j = i
		goto c
	}
	e = Fn9495(m, b, 1, i, 24)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
		y = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = y & -513
		return e
	}
b:
	return 0
c:
	f = Fn9490(m, j&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = j + 1
	if o != 0 {
		goto g
	}
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 == 0 {
		goto i
	}
j:
	return f
e:
	k = l0
	d = g
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((c-58)&255) < 7 {
		goto a
	}
	if base.B2i32(uint32(c) < 48)&base.B2i32(uint32((c-47)&255) < 254) != 0 {
		goto a
	}
	if c != 95 {
		goto l
	}
m:
	if uint32(c) < 123 {
		goto d
	}
	if c == 126 {
		goto d
	}
a:
	q = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	h = d + 3
n:
	l = k + 1
	if uint32(l) < uint32(l0+l1) {
		k = l
		d = h
		goto k
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(t)
	n = h - g
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&64 != 0 {
		j = n
		goto c
	}
	i = n
	goto f
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	h = d + 1
	goto n
l:
	if uint32((c-91)&255) < 6 {
		goto a
	}
	goto m
g:
	base.MemoryCopy(m, f+16, g, o)
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B - 1
	goto j
}
func Fn8088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, p, D, d, E, i, F, G, q, H, I, r, e, b int32
	var J, K, f, L, s, N, j, k, t, u, v, g, w, h, x, O int32
	var l, P, n, y, z, Q, R, A, S, T, o, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 3 {
		goto g
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	q = Fn9547(m, i, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto f
	}
	Fn9530(m, 9, 1, 0, 4, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
g:
	p = 3
	Fn9529(m, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
f:
	e = l0 - -64
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 8 {
		goto i
	}
	l = b
j:
	if l != 0 {
		goto k
	}
	Fn9530(m, 9, 2, 0, 18, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	r = G
	goto f
c:
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, U, V, 8435234, 7, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[71]))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	Fn9650(m, Y, Z, ab, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ae = *(*int32)(unsafe.Add(a, _consts[71]))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9651(m, ae, af, 8806039, 7, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	o = 2
	goto c
k:
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 2, S+16, 0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if n == 3 {
		o = n
		goto c
	}
	if n == 2 {
		goto l
	}
	y = l0 + 80
	z = Fn9550(m, y, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z == 2 {
		goto m
	}
	if z != 0 {
		goto n
	}
	A = 2
o:
	o = A
	goto c
i:
	if b == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if f == b {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto p
	}
	v = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto q
	}
	h = w
e:
	x = h
r:
	if x != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	l = O
	goto j
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = N
	k = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto t
	}
	h = u
	goto e
s:
	x = 0
	goto r
m:
	Fn9530(m, 9, 3, 0, 2, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	A = 3
	goto o
}
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, k, t, u, g, v, w, x, y, z, A, B, C, l, h, b int32
	var i, c, j, e, D, n, o, d, f, E, p, q, F, r int32
	if l1 != 0 {
		goto g
	}
	h = l0
h:
	b = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto b
	}
	c = i - b
	j = Fn28008(m, b, 58, c)
	a = m.M
	if i == b {
		goto c
	}
	if j != 0 {
		goto c
	}
	e = Fn9490(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(o)
	return o
d:
	return r
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if s == 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if C != 0 {
		goto m
	}
	l = 0
n:
	h = l0 + l
	goto h
k:
	k = l0 + 168
	Fn8258(m, l0, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if u == 0 {
		goto e
	}
	g = l0 + 84
	v = Fn8244(m, g, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		r = -1
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = Fn8262(m, g, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	Fn8272(m, g, 23096680)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		base.MemoryFill(m, g, int32(0), int32(84))
		return -1
	}
a:
	return 0
e:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(B)
	goto l
m:
	l = 84
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	r = 0
	goto d
c:
	if j == 0 {
		goto f
	}
	d = j - b
	if d <= 0 {
		goto f
	}
	f = Fn9490(m, d&2147483640+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(q)
	return q
i:
	base.MemoryCopy(m, n, b, c)
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	return 0
o:
	base.MemoryCopy(m, p, b, d)
	goto p
}
func Fn8259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, g, r, d, h, A, B, U, V, C, W, s, D, X, t int32
	var E, F, Y, G, Z, H, b, I, c, i, j, J, K, e, k, L int32
	var u, v, N, aa, w, O, P, Q, l, x, n, o, p, ab, R, ac int32
	var S, ad, T, ae, y, z int32
	q = 0
	if l0 == q {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto c
	}
	g = f - l0
	if 3 <= uint32(g) {
		goto f
	}
	e = q
	k = l0
g:
	if uint32(g) <= uint32(e) {
		z = k
		goto d
	}
	L = (f - (l0 + e)) & 3
	if L == 0 {
		goto h
	}
	u = k
	v = e
	N = L
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aa)
	w = 1
	O = v + w
	P = u + w
	Q = N - w
	if Q != 0 {
		u = P
		v = O
		N = Q
		goto i
	}
	l = P
	x = O
j:
	if 4294967292 < uint32(e-f+l0) {
		z = l
		goto d
	}
	n = 0
k:
	o = n + l
	p = n + (l0 + x)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	R = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p+R))))
	*(*uint8)(unsafe.Add(a, uint32(o+R))) = uint8(ac)
	S = 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p+S))))
	*(*uint8)(unsafe.Add(a, uint32(o+S))) = uint8(ad)
	T = 3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+T))))
	*(*uint8)(unsafe.Add(a, uint32(o+T))) = uint8(ae)
	y = n + 4
	if uint32(x+y) < uint32(g) {
		n = y
		goto k
	}
	z = y + l
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
c:
	return
f:
	r = q
	d = l0
	h = 2
l:
	A = l0 + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B != 37 {
		goto m
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+h))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	C = (V - 48) & 255
	if uint32(C) <= 54 {
		goto n
	}
	s = 0
o:
	D = (U - 48) & 255
	if uint32(D) <= 54 {
		goto p
	}
	t = 0
q:
	E = s<<4 + t
	F = E - 45
	if uint32(F) <= 81 {
		goto r
	}
	G = 0
s:
	if G != 0 {
		goto t
	}
	Z = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	switch s {
	case 0:
		H = 48
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	default:
	}
	H = 70
u:
	b = H
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	switch t {
	case 0:
		I = 48
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 10:
		goto T
	case 11:
		goto U
	case 12:
		goto V
	case 13:
		goto W
	case 14:
		goto X
	default:
	}
	I = 70
J:
	c = I
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(c)
	i = h
	j = d + 3
e:
	J = i + 1
	K = i + 3
	if uint32(K) < uint32(g) {
		r = J
		d = j
		h = K
		goto l
	}
	e = J
	k = j
	goto g
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	i = r
	j = d + 1
	goto e
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[73]))))
	s = W
	goto o
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[73]))))
	t = X
	goto q
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[74]))))
	G = Y
	goto s
t:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	i = h
	j = d + 1
	goto e
I:
	b = 69
	goto a
H:
	b = 68
	goto a
G:
	b = 67
	goto a
F:
	b = 66
	goto a
E:
	b = 65
	goto a
D:
	b = 57
	goto a
C:
	b = 56
	goto a
B:
	b = 55
	goto a
A:
	b = 54
	goto a
z:
	b = 53
	goto a
y:
	b = 52
	goto a
x:
	b = 51
	goto a
w:
	b = 50
	goto a
v:
	b = 49
	goto a
X:
	c = 69
	goto b
W:
	c = 68
	goto b
V:
	c = 67
	goto b
U:
	c = 66
	goto b
T:
	c = 65
	goto b
S:
	c = 57
	goto b
R:
	c = 56
	goto b
Q:
	c = 55
	goto b
P:
	c = 54
	goto b
O:
	c = 53
	goto b
N:
	c = 52
	goto b
M:
	c = 51
	goto b
L:
	c = 50
	goto b
K:
	c = 49
	goto b
h:
	l = k
	x = e
	goto j
}
func Fn8385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, Z, b, aa, ab, ac, ad, ae, af, ag, ah, f, c, e, o, r int32
	var g, ai, G, s, t, H, aj, I, p, J, u, v, K, ak, L, q int32
	var al, N, h, i, w, x, O, am, P, j, Q, R, k, y, z, A int32
	var S, an, T, l, U, B, C, D, V, ao, W, n, X, d, E, Y int32
	F = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	ab = Fn9565(m, aa, 8514543, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	if ab == -1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(ah-16)))
	if f == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = -1
	if f == 0 {
		d = o
		goto a
	}
	if c == 0 {
		d = o
		goto a
	}
	if e == 0 {
		d = o
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if r == 0 {
		d = o
		goto a
	}
	g = 0
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ai != 1 {
		d = g
		goto a
	}
	G = 9213899
	if e == G {
		goto n
	}
	if e == 0 {
		goto o
	}
	s = e
	t = G
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != aj {
		goto q
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto p
	}
	p = 1
g:
	if p != 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if R == 0 {
		d = g
		goto a
	}
	k = R
s:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if y == c {
		goto t
	}
	if y == 0 {
		goto u
	}
	if c == 0 {
		goto v
	}
	z = y
	A = c
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != an {
		goto x
	}
	T = 1
	if S != 0 {
		z = z + T
		A = A + T
		goto w
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if U == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if B == e {
		goto y
	}
	if B == 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	C = B
	D = e
B:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if V != ao {
		goto C
	}
	W = 1
	if V != 0 {
		C = C + W
		D = D + W
		goto B
	}
	n = 1
d:
	if n != 0 {
		E = k
		goto h
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if X != 0 {
		k = X
		goto s
	}
	d = g
a:
	Y = d
D:
	if Y != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
f:
	return
l:
	Fn9543(m, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	goto b
m:
	Fn9543(m, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = E
	Y = 1
	goto D
n:
	p = 1
	goto g
o:
	p = 0
	goto g
q:
	p = 0
	goto g
r:
	J = 8527647
	if c == J {
		goto E
	}
	if c == 0 {
		goto F
	}
	u = c
	v = J
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K != ak {
		goto H
	}
	L = 1
	if K != 0 {
		u = u + L
		v = v + L
		goto G
	}
	q = 1
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)+64))
	N = *(*int32)(unsafe.Add(a, uint32(al)+48))
	if N == 0 {
		d = g
		goto a
	}
	h = N
I:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q != 0 {
		goto J
	}
	if i == 0 {
		goto K
	}
L:
	if i == c {
		goto M
	}
	if i == 0 {
		goto N
	}
	if c == 0 {
		goto O
	}
	w = i
	x = c
P:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if O != am {
		goto Q
	}
	P = 1
	if O != 0 {
		w = w + P
		x = x + P
		goto P
	}
	j = 1
e:
	if j != 0 {
		E = h
		goto h
	}
K:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q != 0 {
		h = Q
		goto I
	}
	d = g
	goto a
E:
	q = 1
	goto i
F:
	q = 0
	goto i
H:
	q = 0
	goto i
J:
	if i != 0 {
		goto L
	}
	E = h
	goto h
M:
	j = 1
	goto e
N:
	j = 0
	goto e
O:
	j = 0
	goto e
Q:
	j = 0
	goto e
t:
	l = 1
	goto c
u:
	l = 0
	goto c
v:
	l = 0
	goto c
x:
	l = 0
	goto c
y:
	n = 1
	goto d
z:
	n = 0
	goto d
A:
	n = 0
	goto d
C:
	n = 0
	goto d
}
func Fn8666(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, t, u, i, v, w, j, k, x, l, p, d, y, e, z, A int32
	var B, C, D, E, f, q, g, F, h, G, H, I, J, n, K, L int32
	var N, O, P, Q, R, S, T, o, r, U, b, s, V int32
	var W, X, Y, Z int64
	_ = N
	c = 0
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < c {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w == 0 {
		b = c
		goto a
	}
	j = i
	k = c
h:
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(x+k<<2)))
	if l != 0 {
		goto i
	}
	o = j
j:
	r = k + 1
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(r) < uint32(U) {
		j = o
		k = r
		goto h
	}
	b = 0
a:
	s = b
k:
	V = m.G0
	m.G0 = V + 32
	return s
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if p != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 130 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(d)+1048))
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = W + 1
c:
	if p == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if e == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 130 {
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)+1048))
	*(*int64)(unsafe.Add(a, uint32(e)+1048)) = X + 1
d:
	A = Fn28022(m, l)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	if H != 1 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	n = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+108))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, n, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	o = T
	goto j
b:
	return 0
l:
	f = 1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if q != f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if g == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 131 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(g)+1056))
	*(*int64)(unsafe.Add(a, uint32(g)+1056)) = Y + 1
e:
	if q == 0 {
		b = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if h == 0 {
		b = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G == 131 {
		b = f
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(h)+1056))
	*(*int64)(unsafe.Add(a, uint32(h)+1056)) = Z + 1
	s = 1
	goto k
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, i, j, u, v, w, x, y, z, A, e, B, k, f, C int32
	var D, E, l, d, g, h, F, b, G, H, I, n, J, K, o, L int32
	var N, O, P, Q, R, S, T, U, p, V, q, W, X, r, Y, s int32
	_, _ = P, S
	t = m.G0
	c = t - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+8, l1, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 1 {
		s = 2
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if A == 0 {
		s = 1
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = 3
	f = Fn11264(m, B<<(uint(base.B2i32(l1&k == k))%32))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 0
	d = E
	g = l
	h = l
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = F + g
	if l1&2 == 0 {
		goto b
	}
	G = Fn11304(m, f, h, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if I == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
b:
	if l1&1 == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if K != 0 {
		goto j
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if N == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = Fn11310(m, f, R, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if U == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	r = h + 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(r) < uint32(Y) {
		d = d + 96
		g = g + 16
		h = r
		goto i
	}
e:
	m.G0 = c + 16
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)+128))
	u = *(*int32)(unsafe.Add(a, uint32(j)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto h
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s
	goto e
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = Fn11293(m, f, O, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, o, h, y, z, A, b, B, C, D, f, p, q, i, E int32
	var F, r, j, G, H, s, I, J, k, t, l, u, c, d, v, n int32
	var K, w, L, N, O, g int32
	x = m.G0
	e = x - 16
	m.G0 = e
	o = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = Fn8877(m, l1, h, y, z, A, l0+692, b, B, 5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		g = o
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		n = 1011
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(p)
	if f == 1 {
		n = 1016
		goto d
	}
	q = 255
	if p&q == q {
		goto e
	}
	if 5 <= uint32(f) {
		goto f
	}
	n = 1032
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	Fn8929(m, 0, 2, 9230117, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	w = 0
	Fn8929(m, w, 2, 8907790, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = o
c:
	m.G0 = e + 16
	return g
b:
	return 0
f:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+14)) = uint16(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+3)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(O)
	g = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+540)) = 2000
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1)+531)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+535)) = uint8(F)
	r = l1 + 18
	j = f - 1
	if uint32(j) < 3 {
		d = i
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+540)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if H != 35 {
		goto g
	}
	if uint32(j) < 8 {
		d = i
		goto a
	}
	s = l1 + 531
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	k = b + 9
h:
	t = 0
	l = b + 1 - k + j
	if l == t {
		d = t
		goto a
	}
	u = 512
	if u <= l {
		goto i
	}
	c = l
j:
	if c == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, r, k, c)
	d = c
a:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+536)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(v)
	g = i
	goto c
g:
	k = b + 3
	goto h
i:
	c = u
	goto j
}
func Fn8921(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, i, f, v, w, j, x, k, y, z, A, l, g int32
	var c, B, n, d, o, C, p, D, E, F, h, q, r, G, H, e int32
	var I, J, K, L int32
	var N, O, P, Q, R int64
	_ = J
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23123488
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9039518
	u = m.G0
	i = 16
	f = u - i
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, b+i, 9345334, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = f + 16
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		goto b
	}
c:
	Fn11750(m, b+16, 44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = z
	g = A
d:
	c = l + g
	N = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	O = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
	P = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 44
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	d = Fn28022(m, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto e
	}
f:
	Fn11750(m, b+16, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = F
	q = E
g:
	if d != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != 0 {
		goto j
	}
	e = 0
k:
	m.G0 = b + 32
	I = Fn28022(m, e)
	a = m.M
	J = Fn8990(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return
	}
a:
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 44 < uint32(x-k) {
		l = j
		g = k
		goto d
	}
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(C-p) {
		h = p
		q = o
		goto g
	}
	goto f
h:
	base.MemoryCopy(m, h+q, n, d)
	goto i
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(h+r+d))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = H
	goto k
}
func Fn9093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, c, s, g, t, u, v, w, d, x, h int32
	var y, z, A, B, C, D, i, E, F, j, e, G, f, H int32
	var k, I, l int64
	_ = F
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	p = Fn9565(m, o, 9102012, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto e
	}
f:
	m.G0 = b + 80
	return
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	if r != 0 {
		goto g
	}
h:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if B == 1 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[88])) = D
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, _consts[89])) = I
	l = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, _consts[85])) = l
	if base.I32_wrap_i64(l) == 25639048 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, _consts[86]))
	if e != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, _consts[88]))
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
g:
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	Fn9628(m, 25636692)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if d == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&-1008 != 0 {
		goto c
	}
	Fn11215(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	k = 0
	*(*int64)(unsafe.Add(a, _consts[89])) = k
	*(*int64)(unsafe.Add(a, _consts[85])) = k
	goto h
n:
	Fn11600(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
o:
	Fn11600(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
i:
	Fn9628(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
j:
	i = Fn9474(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25636692
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	base.MemoryCopy(m, i, j, int32(156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = i
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	goto m
}
func Fn9308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, g, o, p, d, e, q, h, r, i, c, s, t, u, v int32
	var w, x, y, z, A, j, B, C, D, E, F, G, k, f, H, l int32
	n = m.G0
	b = n - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9302(m, g, l4, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if p == 0 {
		goto d
	}
	d = Fn28022(m, l1)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	i = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9464(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = Fn10041(m, w, c, b+80, 3, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	Fn11805(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if x == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if k&254 != 2 {
		f = 0
		goto c
	}
	f = base.B2i32(k == 3)
c:
	Fn11805(m, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = f
h:
	m.G0 = b + 96
	return l
a:
	return 0
d:
	l = 0
	goto h
e:
	base.MemoryCopy(m, h, l1, d)
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16
	Fn9220(m, l0, l4, 8, 2, 1, 39, 9290549, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	goto c
}
func Fn9330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var e, u, v, w, x, y, z, A, B, C, b int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch d - 23 {
	case 0, 1, 3, 4, 5:
		goto f
	case 2, 6, 7, 8, 9, 10, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 43, 44, 46, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105:
		goto a
	case 13, 14:
		goto g
	case 28:
		goto h
	case 37, 106, 107, 108:
		goto i
	case 45:
		b = c
		goto b
	case 48:
		goto j
	default:
	}
	switch d - 205 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
a:
	b = 1
b:
	return b
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if x != 8 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if y != l4 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = *(*int32)(unsafe.Add(a, uint32(A+l3<<5)+8))
	C = Fn9395(m, l2, z+B*36, l0, l1)
	a = m.M
	if C != 0 {
		b = c
		goto b
	}
	goto a
h:
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(e) < uint32(u-7) {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if v != 8 {
		b = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	return base.B2i32(w != l4)
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if q == 8 {
		goto l
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if s != 8 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	return base.B2i32(t != l4)
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if o != 8 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	return base.B2i32(p != l4)
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l+l3*24))))
	return base.B2i32(n&960 == 0)
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if j != 8 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != l4 {
		goto a
	}
	b = c
	goto b
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if h != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == l4 {
		b = c
		goto b
	}
	goto c
k:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if f != 8 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if g == l4 {
		b = c
		goto b
	}
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r == l4 {
		b = c
		goto b
	}
	goto e
	goto e
}
func Fn9992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, f, at, au, B, g, b, av, C, aw, t, u, D, E, F, h int32
	var G, i, H, I, ax, ay, J, K, az, aA, aB, aC, aD, L, j, c int32
	var aE, N, aF, v, w, O, P, Q, k, R, l, S, T, aG, aH, U int32
	var V, aI, W, aJ, aK, X, n, d, aL, Y, aM, x, y, Z, aa, ab int32
	var o, ac, p, ad, ae, aN, aO, af, ag, aP, aQ, aR, aS, aT, ah, q int32
	var e, aU, ai, aV, z, A, aj, ak, al, r, am, s, an, ao, aW, aX int32
	var ap, aq, aY, ar, aZ, a0 int32
	as = m.G0
	f = as - 16
	m.G0 = f
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b = *(*int32)(unsafe.Add(a, _consts[92]))
	if g != b {
		goto h
	}
	J = b
	K = B
i:
	az = *(*int32)(unsafe.Add(a, _consts[72]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+112))
	aB = Fn9659(m, J, K, aA, 1, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	switch aD - 1 {
	case 0, 5:
		goto j
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(L)+16))
	c = *(*int32)(unsafe.Add(a, _consts[92]))
	if j != c {
		goto k
	}
	U = c
	V = L
l:
	aI = *(*int32)(unsafe.Add(a, _consts[72]))
	W = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn9653(m, U, V, W+16, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(X)+16))
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	if n != d {
		goto m
	}
	af = d
	ag = X
n:
	aP = *(*int32)(unsafe.Add(a, _consts[72]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	aR = Fn9659(m, af, ag, aQ, 1, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	switch aT - 1 {
	case 0, 3:
		goto f
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e = *(*int32)(unsafe.Add(a, _consts[92]))
	if q != e {
		goto o
	}
	ap = e
	aq = ah
p:
	aY = *(*int32)(unsafe.Add(a, _consts[72]))
	ar = *(*int32)(unsafe.Add(a, uint32(aY)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn9653(m, ap, aq, ar+16, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
f:
	m.G0 = f + 16
	return
g:
	Fn9528(m)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto f
	}
a:
	return
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av&1 != 0 {
		goto q
	}
	F = g
r:
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(h == b)
	if h == b {
		i = G
		goto b
	}
	if h != 0 {
		F = h
		goto r
	}
	i = G
b:
	H = i
s:
	if H&1 != 0 {
		goto t
	}
	I = 25640016
u:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = ax
	K = ay
	goto i
q:
	C = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if C == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+288))
	t = aw
	u = C - 1
w:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	E = base.B2i32(D == b)
	if D == b {
		i = E
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto w
	}
	i = E
	goto b
v:
	H = 0
	goto s
t:
	I = 25639892
	goto u
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aE&1 != 0 {
		goto x
	}
	Q = j
y:
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(k == c)
	if k == c {
		l = R
		goto c
	}
	if k != 0 {
		Q = k
		goto y
	}
	l = R
c:
	S = l
z:
	if S&1 != 0 {
		goto A
	}
	T = 25640016
B:
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aG
	V = aH
	goto l
x:
	N = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if N == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+288))
	v = aF
	w = N - 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = base.B2i32(O == c)
	if O == c {
		l = P
		goto c
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto D
	}
	l = P
	goto c
C:
	S = 0
	goto z
A:
	T = 25639892
	goto B
m:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aL&1 != 0 {
		goto E
	}
	ab = n
F:
	o = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(o == d)
	if o == d {
		p = ac
		goto d
	}
	if o != 0 {
		ab = o
		goto F
	}
	p = ac
d:
	ad = p
G:
	if ad&1 != 0 {
		goto H
	}
	ae = 25640016
I:
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = aN
	ag = aO
	goto n
E:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if Y == 0 {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+288))
	x = aM
	y = Y - 1
K:
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = base.B2i32(Z == d)
	if Z == d {
		p = aa
		goto d
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto K
	}
	p = aa
	goto d
J:
	ad = 0
	goto G
H:
	ae = 25639892
	goto I
o:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aU&1 != 0 {
		goto L
	}
	al = q
M:
	r = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(r == e)
	if r == e {
		s = am
		goto e
	}
	if r != 0 {
		al = r
		goto M
	}
	s = am
e:
	an = s
N:
	if an&1 != 0 {
		goto O
	}
	ao = 25640016
P:
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = aW
	aq = aX
	goto p
L:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ai == 0 {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+288))
	z = aV
	A = ai - 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(aj == e)
	if aj == e {
		s = ak
		goto e
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto R
	}
	s = ak
	goto e
Q:
	an = 0
	goto N
O:
	ao = 25639892
	goto P
}
func Fn10213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, w, j, x, y, z, A, d, b, e, B, k, C, l int32
	var D, E, F, f, G, n, H, o, I, J, K, L, p, N, q, O int32
	var P, r, s, Q, R, S, t, u, T, v, U, V, g int32
	_, _ = O, R
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != x {
		goto g
	}
	if uint32(i) < 4 {
		goto h
	}
	y = Fn11691(m, h, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = A
	b = y
b:
	e = l0 + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if G == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if b != 0 {
		goto k
	}
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[93]))
	r = P - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if Q == 1 {
		v = s
		goto e
	}
	g = s
f:
	return g
g:
	d = c
	b = 0
	goto b
h:
	d = c
	b = 1
	goto b
a:
	return 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	return L
e:
	U = Fn10127(m, l0, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = U
	goto f
n:
	if b == 0 {
		goto o
	}
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	t = S - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto p
	}
q:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if T != 1 {
		g = u
		goto f
	}
	v = u
	goto e
j:
	if p == 34 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto r
	}
	q = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = q
	return l1 + 28
r:
	q = 3
	goto s
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, s, t, u, c, i, f, v, w, x, d, j, y, z, A int32
	var b, B, C, k, D, l, E, F, n, o, G, H, I, p, q, J int32
	var r, K, L, g int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s {
	case 0:
		goto g
	default:
		c = e
	case 10:
		goto h
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch v {
	case 0:
		goto i
	default:
		d = f
	case 10:
		goto j
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != y {
		b = 0
		goto d
	}
	if uint32(j) < 4 {
		b = 1
		goto d
	}
	z = Fn11691(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
d:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B != 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto l
	}
	if b != 0 {
		goto m
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[93]))
	n = F - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if G == 1 {
		r = o
		goto e
	}
	g = o
f:
	return g
h:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = u + 8
	goto b
g:
	Fn10105(m, h, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 25638056
		goto b
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	d = x + 8
	goto c
i:
	Fn10105(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 25638056
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
e:
	K = Fn10127(m, l0, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
p:
	if b == 0 {
		goto q
	}
	H = 25493620
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	p = I - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto r
	}
s:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if J != 1 {
		g = q
		goto f
	}
	r = q
	goto e
l:
	if k == 34 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	l = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = l
	return l1 + 28
t:
	l = 3
	goto u
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, s, t, u, c, i, f, v, w, x, d, j, y, z, A int32
	var b, B, C, k, D, l, E, F, n, o, G, H, I, p, q, J int32
	var r, K, L, g int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s {
	case 0:
		goto g
	default:
		c = e
	case 10:
		goto h
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch v {
	case 0:
		goto i
	default:
		d = f
	case 10:
		goto j
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != y {
		b = 1
		goto d
	}
	if uint32(j) < 4 {
		b = 0
		goto d
	}
	z = Fn11691(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z ^ 1
d:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B != 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto l
	}
	if b != 0 {
		goto m
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[93]))
	n = F - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if G == 1 {
		r = o
		goto e
	}
	g = o
f:
	return g
h:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = u + 8
	goto b
g:
	Fn10105(m, h, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 25638056
		goto b
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	d = x + 8
	goto c
i:
	Fn10105(m, i, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 25638056
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
e:
	K = Fn10127(m, l0, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
p:
	if b == 0 {
		goto q
	}
	H = 25493620
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	p = I - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto r
	}
s:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if J != 1 {
		g = q
		goto f
	}
	r = q
	goto e
l:
	if k == 34 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	l = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = l
	return l1 + 28
t:
	l = 3
	goto u
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != F {
		goto c
	}
f:
	return l1 + 56
g:
	return B
c:
	U = 25493620
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10127(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
b:
	S = Fn10224(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11716(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != F {
		goto c
	}
f:
	U = 25493620
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10127(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
g:
	return B
b:
	S = Fn10224(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
c:
	return l1 + 56
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11716(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, c, p, q, D, E, F, r, G, H, d, e, I, J int32
	var g, K, s, h, i, j, t, u, v, k, w, l, L, N, f, O int32
	var x, P, y, Q, R, S, z, T, A, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != F {
		goto c
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 3
	return l1 + 28
a:
	X = Fn10224(m, l0, l1, c, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return X
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 2
	return l1 + 28
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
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
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto p
	}
	l = u - v
g:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if S == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	A = T - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
i:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto r
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ac
	o = ad
	goto e
j:
	switch p - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto a
	}
k:
	if q != 5 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(D)
	o = aa
	goto e
r:
	if r != 4 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ab
	o = base.F64_convert_i32_s(G)
	goto e
s:
	L = Fn11716(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = L
	goto d
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto s
	}
	goto n
p:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto o
	}
	l = h
	goto g
b:
	return 0
}
func Fn10244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, p, q, D, E, F, r, G, H, d, e, I, J, g int32
	var K, s, h, i, j, t, u, v, k, w, l, L, N, f, O, x int32
	var P, y, Q, R, S, T, U, V, z, A, W, X, Y, B int32
	var Z, aa, ab, ac, n, o float64
	_ = U
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + C
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == F {
		goto c
	}
f:
	U = 25493620
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	z = V - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto l
	}
m:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if W != 1 {
		B = A
		goto g
	}
	X = Fn10127(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
g:
	return B
b:
	S = Fn10241(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = S
	goto g
c:
	return l1 + 56
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == e {
		f = 1
		goto d
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if I <= 57 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != K {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto r
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 5 {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	n = ab
	o = ac
	goto e
j:
	switch p - 5 {
	case 0:
		goto s
	case 1:
		goto n
	default:
		goto b
	}
k:
	if q != 5 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = Z
	goto e
t:
	if r != 4 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aa
	o = base.F64_convert_i32_s(G)
	goto e
u:
	L = Fn11716(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
o:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J < 58 {
		goto u
	}
	goto p
r:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto q
	}
	l = h
	goto h
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, h, i, s, b, j, t, k, l, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, c, H, I, J, K, n, L int32
	var o, N, O, d int32
	var e, P, p float64
	_, _ = q, J
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto i
g:
	return l1 + 28
c:
	return d
d:
	N = Fn10127(m, l0, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	d = N
	goto c
h:
	q = 25493620
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	h = r - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if s == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if H != 0 {
		goto m
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	n = K - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = n
	if n == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if L != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	c = l1 + 28
	goto f
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = G
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 3283 {
		goto a
	}
	y = Fn11669(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y != 0 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if u != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11645(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		P = *(*float64)(unsafe.Add(a, uint32(b)))
		p = P
		goto w
	}
e:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I
n:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, h, i, s, b, j, t, k, l, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, c, H, I, J, K, n, L int32
	var o, N, O, d int32
	var e, P, p float64
	_, _ = q, J
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto i
c:
	return d
d:
	N = Fn10127(m, l0, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	d = N
	goto c
g:
	q = 25493620
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	h = r - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if s == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	return l1 + 28
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if H != 0 {
		goto m
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	n = K - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = n
	if n == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if L != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = G
	goto f
b:
	c = l1 + 28
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 3283 {
		goto a
	}
	y = Fn11669(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y != 0 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if u != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11645(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		P = *(*float64)(unsafe.Add(a, uint32(b)))
		p = P
		goto w
	}
e:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I
n:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, e, v, f, h, w, k, x, c, l, n, y, g, z, A, B int32
	var i, C, o, D, p, E, F, d, G, q, H, I, j, J, r, K int32
	var b, L, N, O, P, Q, R, s, S, t, T, U, V int32
	var W, X int64
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w&1 != 0 {
		goto d
	}
	if h&255 != 10 {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q == 0 {
		goto e
	}
	j = d + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if J == 0 {
		b = j
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	b = j
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = Fn11308(m, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto c
	}
	Fn10094(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if R == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	t = S - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return V + 28
d:
	if h&255 == 12 {
		goto f
	}
	c = f
	l = h
g:
	if l&255 == 10 {
		goto h
	}
	g = Fn9465(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149698
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = D - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = c
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	c = k
	l = x
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	goto i
b:
	return 0
e:
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = X
	Fn9486(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = e
	goto a
}
func Fn10870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, w, i, x, y, z, A, j, k int32
	var l, B, f, n, C, d, g, o, D, h, e, E, F, G, H, I int32
	var J, K, L, N, p, O, P, Q, R, S int32
	_ = K
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto c
	}
	if j&255 == 10 {
		goto g
	}
	f = c
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	d = f
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	h = l4 + D
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 != 0 {
		goto i
	}
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if F&1 == 0 {
		goto k
	}
	Fn11704(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P&-1008 != 0 {
		goto b
	}
	Fn11215(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	Fn11805(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != b+16 {
		goto d
	}
	Fn11805(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y&-1008 != 0 {
		goto e
	}
	Fn11215(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+A)+8)) = 0
	goto d
n:
	Fn11600(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if B == 0 {
		d = l
		goto c
	}
	f = l
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	goto j
k:
	Fn11702(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	Fn11600(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, f, g, x, y, h, z, A, i, j, B, C, D, E, F int32
	var G, k, c, d, H, l, I, n, J, K, L, N, o, O, p, P int32
	var Q, q, r, R, S, T, s, t, U, u, V, W, e, b, X int32
	_, _ = P, S
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 8 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = i & 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, A, j, B+i&-2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = G
	c = E ^ j
h:
	d = l0 + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L != 0 {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	P = 25493620
	Q = *(*int32)(unsafe.Add(a, _consts[93]))
	q = Q - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto l
	}
m:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if R == 1 {
		u = r
		goto d
	}
	e = r
e:
	b = e
a:
	X = m.G0
	m.G0 = X + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = f
	c = y & 1
	goto h
b:
	return 0
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = N
	goto a
d:
	V = Fn10127(m, l0, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	e = V
	goto e
n:
	if c == 0 {
		goto o
	}
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	s = T - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto p
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if U != 1 {
		e = t
		goto e
	}
	u = t
	goto d
j:
	if o == 34 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	p = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = p
	b = l1 + 28
	goto a
r:
	p = 3
	goto s
k:
	b = l1 + 56
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	b = l1 + 56
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn11008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, f, S, T, U, d, V, s, W, X, Y, t, u, v, w int32
	var Z, k, l, x, aa, y, ab, z, ac, e, A, ad, ae, n, o, af int32
	var B, p, C, g, h, ag, D, ah, ai, E, q, F, r, i, aj, G int32
	var ak, al, j, am, an, H, ao, ap, aq, ar, as, at, au, I, av, aw int32
	var J, K, ax, L, N, ay, az, aA, O, c, P, aB, aC, Q, aD, aE int32
	_ = ad
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch S - 7 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J == 10 {
		goto l
	}
	L = f
	N = J
m:
	switch N&255 - 2 {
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
		O = 8710982
	}
C:
	c = O
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if aw != 0 {
		goto D
	}
	P = 8456596
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn11880(m, 8678166, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + aC
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return aE + 28
j:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if s == 0 {
		goto e
	}
	W = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	goto c
e:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	w = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if w == t {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+288))
	k = Z
	l = w - 1
G:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = base.B2i32(x == v)
	if x == v {
		goto H
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto G
	}
H:
	y = aa
I:
	if y == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ab + 44
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+304))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A == 0 {
		goto J
	}
	n = A
K:
	o = *(*int32)(unsafe.Add(a, uint32(z)+16))
	af = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o+(af|n)<<2)))
	if B == -1 {
		goto L
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == e {
		r = p
		goto f
	}
	g = p
	h = C
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != ah {
		goto d
	}
	ai = Fn28009(m, h+16, e+16, D)
	a = m.M
	if ai == 0 {
		r = g
		goto f
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto N
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != e {
		g = q
		h = F
		goto M
	}
	r = q
f:
	i = r
g:
	if i != 0 {
		goto O
	}
	G = t
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 0
	Fn10039(m, G, d, al, b+8, j, j, j, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap&-1008 != 0 {
		goto h
	}
	Fn11215(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ar == 4 {
		goto R
	}
	at = Fn11642(m, b+8, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	I = at
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	Fn11805(m, b+8)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto c
	}
b:
	return 0
F:
	y = 0
	goto I
J:
	ad = Fn11774(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = ae
	goto K
L:
	i = 0
	goto g
N:
	i = 0
	goto g
O:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	G = aj
	goto P
Q:
	Fn11600(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto h
R:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = as
	goto S
A:
	O = 8705109
	goto C
o:
	c = 8780740
	goto a
n:
	c = 8800673
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493992
	goto a
z:
	c = 8896023
	goto a
y:
	c = 8891287
	goto a
s:
	c = 8414685
	goto a
x:
	c = 8839066
	goto a
w:
	c = 8839331
	goto a
u:
	c = 8869551
	goto a
r:
	c = 8758555
	goto a
q:
	c = 8494133
	goto a
p:
	c = 8459864
	goto a
t:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = aA + 16
	goto a
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ax
	goto m
D:
	P = 8769598
	goto E
}
func Fn11055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, i, j, A, k, B, C, D, E, F, G, H, o, I, p int32
	var J, K, L, d, N, O, e, P, Q, f, q, r, R, S, g, c int32
	var T, U, s, t, V, h, u, W, l, X, v, Y, Z, w, x, y int32
	var aa, ab, n int32
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&65280 != 0 {
		goto h
	}
i:
	if k&255 != 11 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = Fn10035(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = L
f:
	m.G0 = b + 32
	return n
h:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn9952(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if q&6 != 0 {
		goto m
	}
	if q == 1 {
		goto n
	}
	r = l0 + f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if R != 0 {
		g = r
		goto b
	}
	Fn10105(m, f, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = 25638056
b:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	s = 10
	if c == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = V
	u = t << 4
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if W == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Y != s {
		goto c
	}
	Z = Fn28009(m, v+16, 8914330, s)
	a = m.M
	if Z == 0 {
		y = l
		goto r
	}
c:
	w = 16
	x = u - w
	if x != 0 {
		h = h + w
		u = x
		goto q
	}
g:
	y = 0
r:
	if y != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = ab + 56
	goto f
a:
	return 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Q + 56
	goto f
m:
	g = l0 + f
	goto b
n:
	g = f
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	goto p
s:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa | 4
	goto t
}
func Fn11369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, i, j, q, C, r, k, s, f, g, D, t, E, F, u int32
	var l, v, n, c, o, w, G, H, I, J, K, L, N, O, p, P int32
	var h, Q, R, d, x, y, S, e, T, U, V, W, X, Y, Z, z int32
	var aa, A, ab, ac, ad, ae, af, ag int32
	_ = af
	B = m.G0
	b = B - 16
	m.G0 = b
	i = l2 + 44
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j+(q|C)<<2)))
	if r == -1 {
		goto g
	}
	k = r + j
	s = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s == l0 {
		n = k
		goto e
	}
	f = k
	g = s
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != q {
		goto a
	}
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != E {
		goto a
	}
	F = Fn28009(m, g+16, l0+16, t)
	a = m.M
	if F == 0 {
		n = f
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u == -1 {
		goto i
	}
	l = u + j
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != l0 {
		f = l
		g = v
		goto h
	}
	n = l
e:
	c = n
f:
	if c != 0 {
		goto j
	}
	if l3 == 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = K | 16
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L == 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if p != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		d = l1
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&64 != 0 {
		d = l1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	d = l1
b:
	if l3 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	af = Fn11292(m, i, l0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
g:
	c = 0
	goto f
i:
	c = 0
	goto f
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == o {
		goto r
	}
	w = 0
s:
	if w != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11373(m, o, G, l1, H, l2, c, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto d
r:
	w = l3
	goto s
c:
	return
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J&64 == 0 {
		goto m
	}
	goto l
n:
	N = Fn11374(m, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	d = N
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	goto p
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = x + 1
	y = x * 24
	S = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	e = y + S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&64 != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = U & -17
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 == 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Z = Fn11775(m, l0+16, Y)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	A = (z | aa) << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(A+ab)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(ad+A))) = y
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = ae + 1
	goto d
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
	goto v
}
func Fn11488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, A, c, B, C int32
	var D, E, F, G, H, I, J, K, L, f, N, O, P, Q, R int64
	_, _, _, _, _, _ = i, j, k, n, o, q
	d = 0
	g = m.G0
	b = g - 176
	m.G0 = b
	Fn11763(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	i = 25642756
	G = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = G
	H = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	*(*int64)(unsafe.Add(a, _consts[102])) = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = 4
	I = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	j = 25642792
	J = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	*(*int64)(unsafe.Add(a, _consts[106])) = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = 8
	k = 25642788
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	n = 25642780
	K = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = K
	o = 25642772
	L = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = L
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(p)
	f = 0
	*(*int64)(unsafe.Add(a, _consts[108])) = f
	*(*int64)(unsafe.Add(a, _consts[109])) = f
	q = 25637636
	N = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	O = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(N, int64(32))
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	w = Fn11483(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	Fn11353(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[120]))
	if e == 0 {
		c = d
		goto b
	}
	Fn9443(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	c = d
b:
	Fn11770(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11476(m, b+40)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 176
		return c
	}
a:
	return 0
c:
	Fn11865(m, 3, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn11782(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, h, l, C, D, o, E, b, F, G, H, ak, al, am, an, ao int32
	var ap, aq, ar, e, I, J, K, p, c, L, d, as, q, N, at, r int32
	var O, au, s, P, av, t, Q, aw, u, R, ax, S, T, ay, U, V int32
	var n, W, az, X, Y, v, aA, i, w, aB, x, y, z, Z, aa, ab int32
	var A, ac, B, ad, ae, aC, af, aD, j, f, aE, ag, ah, aF, g, ai int32
	var aG, aH, k int32
	_ = aG
	aj = m.G0
	h = aj - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&64 != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto l
	}
	n = C
m:
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	az = *(*int32)(unsafe.Add(a, _consts[122]))
	X = *(*int32)(unsafe.Add(a, uint32(W+(az|n)<<2)))
	if X != -1 {
		goto n
	}
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= uint32(ae) {
		goto p
	}
	g = l0
	ai = l
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai | 320
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	aG = Fn11292(m, 25643212, g, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	k = g
a:
	m.G0 = h + 16
	return k
k:
	k = l0
	goto a
l:
	D = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 5381
	if 8 <= uint32(o) {
		goto r
	}
	c = D
	L = o
	d = E
s:
	switch L - 1 {
	case 0:
		S = c
		T = d
		goto c
	case 1:
		u = c
		R = d
		goto d
	case 2:
		t = c
		Q = d
		goto e
	case 3:
		s = c
		P = d
		goto f
	case 4:
		r = c
		O = d
		goto g
	case 5:
		q = c
		N = d
		goto h
	case 6:
		goto t
	default:
		U = d
	}
u:
	V = U | -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	n = V
	goto m
r:
	b = D
	F = o
	G = E
v:
	H = 7
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	I = ak + (al+(am+(an+(ao+(ap+(aq+(ar+G*e)*e)*e)*e)*e)*e)*e)*e
	J = 8
	K = b + J
	p = F - J
	if uint32(H) < uint32(p) {
		b = K
		F = p
		G = I
		goto v
	}
	c = K
	L = p
	d = I
	goto s
c:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	U = ay + T*33
	goto u
d:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	S = u + 1
	T = ax + R*33
	goto c
e:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = t + 1
	R = aw + Q*33
	goto d
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	Q = av + P*33
	goto e
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	P = au + O*33
	goto f
h:
	at = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	O = at + N*33
	goto g
t:
	as = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = c + 1
	N = as + d*33
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae - 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn9441(m, j&-8+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	ag = f + 16
	if j != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	ah = l&512 | 150
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(aF)
	g = f
	ai = ah
	goto q
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = aC - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if af != 0 {
		k = i
		goto a
	}
	if l&128 != 0 {
		goto z
	}
	Fn9443(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	k = i
	goto a
n:
	Y = X
A:
	v = Y + W
	aA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aA != n {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != aB {
		goto i
	}
	x = 0
	if w == x {
		B = x
		goto j
	}
	y = i + 16
	z = l0 + 16
	Z = w
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aa == ab {
		goto C
	}
	B = aa - ab
j:
	if B == 0 {
		goto y
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad != -1 {
		Y = ad
		goto A
	}
	goto o
C:
	A = 1
	ac = Z - A
	if ac != 0 {
		y = y + A
		z = z + A
		Z = ac
		goto B
	}
	B = x
	goto j
z:
	Fn28045(m, l0)
	a = m.M
	k = i
	goto a
b:
	return 0
w:
	base.MemoryCopy(m, ag, l0+16, j)
	goto x
}
func Fn11863(m *base.Module) {
	a := m.M
	var s, S, b, t, u, v, T, U, h, w, i, x, y, V, c, z int32
	var A, B, W, X, Y, j, C, D, d, Z, E, aa, F, ab, ac, e int32
	var f, G, k, ad, H, g, l, ae, n, af, I, ag, J, K, o, L int32
	var N, ah, p, ai, aj, O, P, q, Q, R, ak, r, al int32
	var am, an int64
	_, _, _ = T, X, ac
	s = 0
	S = m.G0
	b = S - 192
	m.G0 = b
	t = s
	u = -1
	v = s
f:
	if u != 1 {
		goto g
	}
	i = v
	x = t
h:
	if x == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[17])) = i
	m.G0 = b + 192
	return
g:
	T = 25638312
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	h = b + 16
	*(*int32)(unsafe.Add(a, _consts[17])) = h
	w = b + 12
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(h))) = w
		i = U
		x = 0
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = 0
	V = m.G0
	c = V - 192
	m.G0 = c
	z = y
	A = y
	B = -1
k:
	if B != 1 {
		goto l
	}
	D = z
	d = A
m:
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = d
	ac = 25638676
	e = *(*int32)(unsafe.Add(a, _consts[123]))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(f) < 2 {
		goto a
	}
	G = e + 4
	if f&1 == 0 {
		goto o
	}
	H = G
p:
	if f&1073741823 == 2 {
		goto a
	}
	g = H
q:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l&1 == 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if n&1 == 0 {
		goto t
	}
u:
	I = g + 8
	if I != e+f<<2 {
		g = I
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, _consts[17])) = d
	m.G0 = c + 192
	goto j
b:
	aj = int32(m.ExcTag)
	an = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aj == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
l:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if W == 1 {
		goto x
	}
y:
	X = 25638312
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	j = c + 16
	*(*int32)(unsafe.Add(a, _consts[17])) = j
	C = c + 12
	if C == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	D = 0
	d = Y
	goto m
x:
	*(*int32)(unsafe.Add(a, _consts[126])) = 7437
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = int32(m.ExcTag)
	am = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto A
	}
	m.ExcPending = 1
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, _consts[127]))
	E = Z
B:
	Fn11327(m, 25638224, 7438)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if E != F {
		E = F
		goto B
	}
	Fn11597(m, 25638676)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k&1 == 0 {
		goto C
	}
D:
	H = e + 8
	goto p
C:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad | 256
	goto D
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae | 256
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af | 256
	goto u
A:
	J = int32(am)
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	L = c + 12
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if N == 0 {
		goto d
	}
	if L == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah == L {
		goto E
	}
	p = 0
F:
	if p == 0 {
		goto G
	}
	z = K
	A = d
	B = p
	goto k
d:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	p = N
	goto F
G:
	Fn12165(m, o, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	O = int32(an)
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = b + 12
	R = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if R == 0 {
		goto e
	}
	if Q == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak == Q {
		goto H
	}
	r = 0
I:
	if r == 0 {
		goto J
	}
	t = P
	u = r
	v = i
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	r = R
	goto I
J:
	Fn12165(m, q, P)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11956(m *base.Module) int32 {
	a := m.M
	var l, b, n, o, c, p, q, e, r, s, t, u, v, w, g, x int32
	var y, f, z, A, h, d, i, B, C, D, E, F, j, G, k int32
	var H, I int64
	_, _, _, _, _, _ = t, y, B, C, D, F
	l = m.G0
	b = l - 400
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if n == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	k = G
d:
	m.G0 = b + 400
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112
	Fn11260(m, 25665520, 8, 8703, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn9441(m, 32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(q)
	H = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(c)+23)) = I
	e = Fn9441(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 48
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	t = Fn11291(m, 25665520, c, b+264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn28045(m, c)
	a = m.M
b:
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(x)
	y = 25711524
	f = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = f
	z = Fn12021(m, f, b+16, b+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	h = base.B2i32(z != f) & base.B2i32(A == 53)
	if h != 0 {
		goto e
	}
	j = f
f:
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(h)
	k = j
	goto d
a:
	return 0
e:
	base.MemoryFill(m, b+268, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 8704
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d
	i = b + 264
	B = Fn12087(m, 10, i, d)
	a = m.M
	C = Fn12087(m, 15, i, d)
	a = m.M
	D = Fn12087(m, 13, d, b+128)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == d {
		goto g
	}
h:
	j = 1
	goto f
g:
	F = Fn12087(m, 13, b+264, 0)
	a = m.M
	goto h
}
func Fn12205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, h, b, n, c, d, o, C, D, e, p, q, r, i, s int32
	var t, j, u, E, v, F, w, G, k, H, x, y, I, z, J, K int32
	var L, l, f, g, N int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = h - b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(n+c-d) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e-d) < uint32(l1) {
		goto g
	}
	if uint32(l1) < uint32(c) {
		goto h
	}
	i = l1 + d
	s = 100
	if uint32(e-s) < uint32(i) {
		goto i
	}
	t = i + s
j:
	j = t
k:
	u = j + 1
	if b == h {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	k = m.T0[G].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = I + 1
	if z == 0 {
		goto d
	}
	base.MemoryCopy(m, k, y, z)
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[K].(func(*base.Module, int32))(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = k
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
o:
	f = 0
b:
	g = f
c:
	N = m.G0
	m.G0 = N + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = d + 1
	if o != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + n
	goto o
p:
	base.MemoryCopy(m, b, h, o)
	goto q
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&3 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 2
	g = -1
	goto c
h:
	q = 1
	if uint32(int32(uint32(e)>>(uint(q)%32))) < uint32(c) {
		goto r
	}
	r = c << (uint(q) % 32)
s:
	j = r
	goto k
r:
	r = e
	goto s
i:
	t = i
	goto j
l:
	E = *(*int32)(unsafe.Add(a, _consts[133]))
	v = m.T0[E].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if v != 0 {
		l = v
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w&3 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w | 1
	g = -1
	goto c
a:
	return 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&3 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x | 1
	g = -1
	goto c
}
func Fn12388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, c, s, t, u, v, w, x, e, y, z, A, B, C, D int32
	var E, F, g, G, H, I, J, K, L, h, N, O, P, Q, i, R int32
	var j, S, T, U, d, k, V, l int32
	var f, n, o, p, q int64
	_ = v
	r = m.G0
	b = r - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if s&64 != 0 {
		e = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 249 < t-u {
		e = c
		goto c
	}
	v = Fn12398(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn12389(m, b+24, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	n = int64(uint64(f) >> 32)
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L != 58 {
		goto b
	}
d:
	h = Fn12327(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = R + (z - y)
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn12227(m, b+24, Q, j, S-j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	q = int64(uint64(p) >> 32)
	if q == 0 {
		goto h
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+356)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	k = base.I32_wrap_i64(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn12393(m, l1, 3, 202, 2, k, d, d, d, 9347103, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = d
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(f)
b:
	m.G0 = b + 32
	return
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 58 {
		goto j
	}
	g = 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == 58 {
		goto d
	}
	l = g
	goto i
j:
	Fn12401(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn12389(m, b+24, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	if uint64(o) < 4294967296 {
		goto d
	}
	g = base.I32_wrap_i64(n)
	goto k
f:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[O].(func(*base.Module, int32))(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	Fn12391(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, p, q, j, k, c, r, s, t, b, u, l, v, w, x, y int32
	var z, g, A, B, C, n, D, h, o, E, F, G, H, I, f, J int32
	var i, K int32
	var e int64
	d = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < d {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	if l2 == 0 {
		f = d
		goto b
	}
	k = d
h:
	c = Fn12511(m, l0, l2, k, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	H = Fn12491(m, l0, l1, l2, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
b:
	i = f
c:
	K = m.G0
	m.G0 = K + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn12477(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	goto c
g:
	if l2 == 0 {
		f = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		k = j
		goto h
	}
	f = d
	goto b
a:
	return 0
i:
	if l3 != 0 {
		goto k
	}
	g = d
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if g == 0 {
		goto d
	}
	h = g
q:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if o != 0 {
		h = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E != 2 {
		goto r
	}
	F = Fn12616(m, c, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		f = 0
		goto b
	}
	i = c
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		f = d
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
	l = Fn12689(m, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	if w == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[135]))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	g = b
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn12623(m, B, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	goto n
o:
	Fn12482(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
r:
	i = c
	goto c
}
func Fn12609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, c, z, am, an, by, e, ao, ap, aq, ar, E, as, F, bz, bA int32
	var G, t, H, at, au, av, aw, bB, I, f, J, ax, ay, g, bC, az int32
	var aA, bD, h, aB, aC, aD, aE, K, aF, L, bE, bF, N, u, O, aG int32
	var aH, aI, aJ, bG, P, i, C, bH, aK, aL, bI, j, aM, aN, aO, aP int32
	var Q, aQ, R, bJ, bK, S, v, T, aR, aS, aT, aU, bL, U, r, bM int32
	var A, d, bN, aV, aW, B, aX, bO, k, aY, aZ, a0, a1, V, a2, W int32
	var bP, bQ, X, w, Y, a3, a4, a5, a6, bR, Z, l, aa, a7, n, a8 int32
	var a9, ba, bb, bS, o, bc, bd, be, bf, ab, bg, ac, bT, bU, ad, x int32
	var ae, bh, bi, bj, bk, bV, af, p, bl, bW, D, bX, bm, ag, bn, bY int32
	var q, bo, bp, bq, br, ah, bs, ai, bZ, b0, aj, y, ak, bt, bu, bv int32
	var bw, b1, al, s, b2, b int32
	if l0 != 0 {
		goto o
	}
	c = 0
p:
	switch l1 - 2 {
	case 0, 1, 3, 8:
		goto q
	case 2, 4:
		goto r
	case 5:
		goto s
	case 6, 7:
		goto t
	default:
		b = 1
	}
a:
	return b
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = bx & 4
	goto p
u:
	return base.B2i32(a7 == 0)
s:
	D = 0
	if l2 == D {
		b = D
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bX == 0 {
		b = D
		goto a
	}
	bm = -1
	ag = c | 2
	bn = 0
	bY = m.G0
	q = bY - 16
	m.G0 = q
	bo = (bn - ag&1) & 58
	bp = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if bp < bn {
		goto v
	}
	br = bp & 255
	if bo == br {
		s = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	ah = br
w:
	bs = 2
	ai = int32(uint32(ag)>>(uint(bs)%32)) & 1
	if ag&bs != 0 {
		goto x
	}
	b0 = Fn12326(m, ah, ai)
	a = m.M
	if b0 == 0 {
		s = l2
		goto b
	}
y:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(bm) < uint32(aj) {
		goto h
	}
	y = l2 + aj
	ak = bm - aj
z:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= bt {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	bv = Fn12706(m, y, q+12)
	a = m.M
	if bv < 0 {
		s = y
		goto b
	}
	bw = bv
B:
	b1 = Fn12325(m, bw, ai)
	a = m.M
	if b1 == 0 {
		s = y
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(ak) < uint32(al) {
		goto h
	}
	y = y + al
	ak = ak - al
	goto z
t:
	A = 0
	if l2 == A {
		b = A
		goto a
	}
	d = l2
C:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aV = bN - 9
	if 23 < uint32(aV) {
		goto i
	}
	if int32(1)<<(uint(aV)%32)&8388627 == 0 {
		goto i
	}
	d = d + 1
	goto C
q:
	C = 0
	if l2 == C {
		b = C
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bH == 0 {
		b = C
		goto a
	}
	aK = -1
	aL = 0
	bI = m.G0
	j = bI - 16
	m.G0 = j
	aM = (aL - c&1) & 58
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if aN < aL {
		goto D
	}
	aP = aN & 255
	if aM == aP {
		r = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	Q = aP
E:
	aQ = 2
	R = int32(uint32(c)>>(uint(aQ)%32)) & 1
	if c&aQ != 0 {
		goto F
	}
	bK = Fn12326(m, Q, R)
	a = m.M
	if bK == 0 {
		r = l2
		goto c
	}
G:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aK) < uint32(S) {
		goto j
	}
	v = l2 + S
	T = aK - S
H:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	aT = Fn12706(m, v, j+12)
	a = m.M
	if aT < 0 {
		r = v
		goto c
	}
	aU = aT
J:
	bL = Fn12325(m, aU, R)
	a = m.M
	if bL == 0 {
		r = v
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(T) < uint32(U) {
		goto j
	}
	v = v + U
	T = T - U
	goto H
r:
	z = 0
	if l2 == z {
		b = z
		goto a
	}
	am = -1
	an = 0
	by = m.G0
	e = by - 16
	m.G0 = e
	ao = (an - c&1) & 58
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if ap < an {
		goto K
	}
	ar = ap & 255
	if ao == ar {
		f = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	E = ar
L:
	as = 2
	F = int32(uint32(c)>>(uint(as)%32)) & 1
	if c&as != 0 {
		goto M
	}
	bA = Fn12326(m, E, F)
	a = m.M
	if bA == 0 {
		f = l2
		goto d
	}
N:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(am) < uint32(G) {
		goto k
	}
	t = l2 + G
	H = am - G
O:
	at = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if 0 <= at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	av = Fn12706(m, t, e+12)
	a = m.M
	if av < 0 {
		f = t
		goto d
	}
	aw = av
Q:
	bB = Fn12325(m, aw, F)
	a = m.M
	if bB == 0 {
		f = t
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(H) < uint32(I) {
		goto k
	}
	t = t + I
	H = H - I
	goto O
R:
	if f == 0 {
		b = z
		goto a
	}
	if f == l2 {
		b = z
		goto a
	}
	J = f
S:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ax == 32 {
		goto T
	}
	return base.B2i32(ax == 0)
d:
	m.G0 = e + 16
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	aq = Fn12706(m, l2, e+12)
	a = m.M
	if 0 <= aq {
		E = aq
		goto L
	}
	f = l2
	goto d
M:
	bz = Fn12325(m, E, F)
	a = m.M
	if bz != 0 {
		goto N
	}
	f = l2
	goto d
k:
	f = 0
	goto d
P:
	au = at & 255
	if ao == au {
		f = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aw = au
	goto Q
T:
	ay = J
U:
	g = ay + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == 32 {
		ay = g
		goto U
	}
	az = -1
	aA = 0
	bD = m.G0
	h = bD - 16
	m.G0 = h
	aB = (aA - c&1) & 58
	aC = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if aC < aA {
		goto V
	}
	aE = aC & 255
	if aB == aE {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	K = aE
W:
	aF = 2
	L = int32(uint32(c)>>(uint(aF)%32)) & 1
	if c&aF != 0 {
		goto X
	}
	bF = Fn12326(m, K, L)
	a = m.M
	if bF == 0 {
		i = g
		goto e
	}
Y:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(az) < uint32(N) {
		goto l
	}
	u = g + N
	O = az - N
Z:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if 0 <= aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4
	aI = Fn12706(m, u, h+12)
	a = m.M
	if aI < 0 {
		i = u
		goto e
	}
	aJ = aI
ab:
	bG = Fn12325(m, aJ, L)
	a = m.M
	if bG == 0 {
		i = u
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(O) < uint32(P) {
		goto l
	}
	u = u + P
	O = O - P
	goto Z
ac:
	if i == 0 {
		b = z
		goto a
	}
	if i != g {
		J = i
		goto S
	}
	b = z
	goto a
e:
	m.G0 = h + 16
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4
	aD = Fn12706(m, g, h+12)
	a = m.M
	if 0 <= aD {
		K = aD
		goto W
	}
	i = g
	goto e
X:
	bE = Fn12325(m, K, L)
	a = m.M
	if bE != 0 {
		goto Y
	}
	i = g
	goto e
l:
	i = 0
	goto e
aa:
	aH = aG & 255
	if aB == aH {
		i = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	aJ = aH
	goto ab
ad:
	if r == 0 {
		b = C
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	return base.B2i32(bM == 0)
c:
	m.G0 = j + 16
	goto ad
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	aO = Fn12706(m, l2, j+12)
	a = m.M
	if 0 <= aO {
		Q = aO
		goto E
	}
	r = l2
	goto c
F:
	bJ = Fn12325(m, Q, R)
	a = m.M
	if bJ != 0 {
		goto G
	}
	r = l2
	goto c
j:
	r = 0
	goto c
I:
	aS = aR & 255
	if aM == aS {
		r = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	aU = aS
	goto J
ae:
	aW = -1
	B = c | 2
	aX = 0
	bO = m.G0
	k = bO - 16
	m.G0 = k
	aY = (aX - B&1) & 58
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if aZ < aX {
		goto af
	}
	a1 = aZ & 255
	if aY == a1 {
		l = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1
	V = a1
ag:
	a2 = 2
	W = int32(uint32(B)>>(uint(a2)%32)) & 1
	if B&a2 != 0 {
		goto ah
	}
	bQ = Fn12326(m, V, W)
	a = m.M
	if bQ == 0 {
		l = d
		goto f
	}
ai:
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aW) < uint32(X) {
		goto m
	}
	w = d + X
	Y = aW - X
aj:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if 0 <= a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	a5 = Fn12706(m, w, k+12)
	a = m.M
	if a5 < 0 {
		l = w
		goto f
	}
	a6 = a5
al:
	bR = Fn12325(m, a6, W)
	a = m.M
	if bR == 0 {
		l = w
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(Y) < uint32(Z) {
		goto m
	}
	w = w + Z
	Y = Y - Z
	goto aj
i:
	goto ae
am:
	if l == 0 {
		b = A
		goto a
	}
	if d == l {
		b = A
		goto a
	}
	aa = l
an:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a7 != 32 {
		goto u
	}
	n = aa
	a8 = 32
ao:
	a9 = a8 & 255
	if a9 != 32 {
		goto ap
	}
	bl = n + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	n = bl
	a8 = bW
	goto ao
f:
	m.G0 = k + 16
	goto am
af:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	a0 = Fn12706(m, d, k+12)
	a = m.M
	if 0 <= a0 {
		V = a0
		goto ag
	}
	l = d
	goto f
ah:
	bP = Fn12325(m, V, W)
	a = m.M
	if bP != 0 {
		goto ai
	}
	l = d
	goto f
m:
	l = 0
	goto f
ak:
	a4 = a3 & 255
	if aY == a4 {
		l = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1
	a6 = a4
	goto al
ap:
	if a9 == 0 {
		b = 1
		goto a
	}
	ba = -1
	bb = 0
	bS = m.G0
	o = bS - 16
	m.G0 = o
	bc = (bb - B&1) & 58
	bd = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if bd < bb {
		goto aq
	}
	bf = bd & 255
	if bc == bf {
		p = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	ab = bf
ar:
	bg = 2
	ac = int32(uint32(B)>>(uint(bg)%32)) & 1
	if B&bg != 0 {
		goto as
	}
	bU = Fn12326(m, ab, ac)
	a = m.M
	if bU == 0 {
		p = n
		goto g
	}
at:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ba) < uint32(ad) {
		goto n
	}
	x = n + ad
	ae = ba - ad
au:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 4
	bj = Fn12706(m, x, o+12)
	a = m.M
	if bj < 0 {
		p = x
		goto g
	}
	bk = bj
aw:
	bV = Fn12325(m, bk, ac)
	a = m.M
	if bV == 0 {
		p = x
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ae) < uint32(af) {
		goto n
	}
	x = x + af
	ae = ae - af
	goto au
ax:
	if p == 0 {
		b = A
		goto a
	}
	if n != p {
		aa = p
		goto an
	}
	b = A
	goto a
g:
	m.G0 = o + 16
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 4
	be = Fn12706(m, n, o+12)
	a = m.M
	if 0 <= be {
		ab = be
		goto ar
	}
	p = n
	goto g
as:
	bT = Fn12325(m, ab, ac)
	a = m.M
	if bT != 0 {
		goto at
	}
	p = n
	goto g
n:
	p = 0
	goto g
av:
	bi = bh & 255
	if bc == bi {
		p = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	bk = bi
	goto aw
ay:
	if s == 0 {
		b = D
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	return base.B2i32(b2 == 0)
b:
	m.G0 = q + 16
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	bq = Fn12706(m, l2, q+12)
	a = m.M
	if 0 <= bq {
		ah = bq
		goto w
	}
	s = l2
	goto b
x:
	bZ = Fn12325(m, ah, ai)
	a = m.M
	if bZ != 0 {
		goto y
	}
	s = l2
	goto b
h:
	s = 0
	goto b
A:
	bu = bt & 255
	if bo == bu {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	bw = bu
	goto B
}
func Fn12704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, k, s, t, e, C, D, u, E, i, F, l, G, f, H int32
	var I, J, K, L, N, d, g, v, w, x, O, P, Q, n, R, y int32
	var S, z, j, h, A, o, p, T, q, r, c int32
	_ = F
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	k = 1
	if l0 == 0 {
		c = k
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if l1 == s {
		c = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = Fn27990(m, b+11, 1, l1, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e <= 0 {
		goto f
	}
	i = 64000
	F = base.B2i32(uint32(e) < uint32(i))
	if uint32(e) < uint32(i) {
		goto g
	}
	l = i
h:
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn27990(m, f, l, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 <= J {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = q
	goto b
d:
	h = z
k:
	A = int32(*(*int8)(unsafe.Add(a, uint32(h+j-1))))
	if 0 <= A {
		goto l
	}
	o = h - 1
	if uint32(h) < 2 {
		p = o
		goto e
	}
	if uint32(A) < 4294967232 {
		h = o
		goto k
	}
	p = o
e:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(p+j))) = uint8(T)
	q = 1
	r = j
	goto c
j:
	if uint32(e) < uint32(i) {
		q = 0
		r = f
		goto c
	}
	z = 63999
	j = f
	goto d
m:
	d = 32
	g = u
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = d - 1
	x = Fn27990(m, g, d, l1, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.B2i32(0 <= x)&base.B2i32(x < w) != 0 {
		q = 0
		r = g
		goto c
	}
	if 64000 <= d {
		z = w
		j = g
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 32000 < d {
		goto o
	}
	n = d << 1
p:
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	y = m.T0[R].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y != 0 {
		d = n
		g = y
		goto n
	}
	c = -1
	goto b
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	u = m.T0[D].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u != 0 {
		goto m
	}
	c = -1
	goto b
g:
	l = e + 1
	goto h
i:
	c = -1
	goto b
o:
	n = 64000
	goto p
l:
	p = h
	goto e
}
func Fn12929(m *base.Module, l0 int32) int32 {
	a := m.M
	var bc, bd, v, o, S, e, be, bf, w, p, T, bg, bh, U, F, V int32
	var W, bi, X, bj, Y, Z, bk, bl, bm, bn, aa, G, ab, ac, ad, H int32
	var ae, af, x, bo, ag, bp, bq, ah, br, f, q, bs, ai, b, bt, bu int32
	var y, r, aj, bv, bw, ak, I, al, am, bx, an, by, ao, ap, bz, bA int32
	var bB, bC, aq, J, ar, as, at, K, au, av, z, bD, aw, bE, bF, ax int32
	var bG, g, h, bH, ay, bI, az, bJ, aA, aB, bK, bL, bM, bN, aC, c int32
	var bO, bP, A, s, aD, bQ, bR, aE, L, aF, aG, bS, aH, bT, aI, aJ int32
	var bU, bV, bW, bX, aK, N, aL, aM, aN, O, aO, aP, B, bY, aQ, bZ int32
	var b0, aR, b1, i, j, b2, aS, aT, d, b3, b4, C, t, aU, b5, b6 int32
	var aV, P, aW, aX, b7, aY, b8, aZ, a0, b9, ca, cb, cc, a1, Q, a2 int32
	var a3, a4, R, a5, a6, D, cd, a7, ce, cf, a8, cg, k, l, ch, a9 int32
	var E, ci, ba, cj, ck, bb, cl, n, u, cm int32
	bc = m.G0
	m.G0 = bc - 32
	bd = m.G0
	if bd < 0 {
		goto O
	}
	v = -1
	if l0 == 0 {
		n = v
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 4 {
		goto P
	}
	if o&192 != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == 0 {
		goto k
	}
	b = ai
Q:
	bt = m.G0
	m.G0 = bt - 32
	bu = m.G0
	if bu < 0 {
		goto R
	}
	y = -1
	if b == 0 {
		g = y
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 4 {
		goto S
	}
	if r&192 != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak == 0 {
		goto l
	}
	I = ak
T:
	al = Fn12929(m, I)
	a = m.M
	if al == 1 {
		goto U
	}
	if al != 0 {
		goto l
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	ap = bx&-193 | 128
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(ap)
l:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bz != 0 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.B2i32(bA != 0)
f:
	bH = m.G0
	m.G0 = bH + 32
	if h == 1 {
		goto X
	}
	if h != 0 {
		goto k
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	aB = bI&-193 | 128
Y:
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aB)
k:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bK != 0 {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.B2i32(bL != 0)
g:
	cm = m.G0
	m.G0 = cm + 32
	return u
O:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = n
	goto g
m:
	n = 1
	goto a
E:
	cl = bb | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(cl)
	goto m
n:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bb = ck
	goto E
F:
	cj = ba | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(cj)
	u = 0
	goto g
o:
	switch E {
	case 0:
		goto aa
	case 1:
		goto n
	default:
		n = E
		goto a
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT == 0 {
		n = v
		goto a
	}
	d = aT
ac:
	b3 = m.G0
	m.G0 = b3 - 32
	b4 = m.G0
	if b4 < 0 {
		goto ad
	}
	C = -1
	if d == 0 {
		k = C
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 4 {
		goto ae
	}
	if t&192 != 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aV == 0 {
		goto p
	}
	P = aV
af:
	aW = Fn12929(m, P)
	a = m.M
	if aW == 1 {
		goto ag
	}
	if aW != 0 {
		goto p
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	a0 = b7&-193 | 128
ah:
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(a0)
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b9 != 0 {
		goto ai
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = base.B2i32(ca != 0)
h:
	ch = m.G0
	m.G0 = ch + 32
	if l != 1 {
		E = l
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if a9 != 0 {
		d = a9
		goto ac
	}
	goto n
aj:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if bM == 65516 {
		goto m
	}
	bN = 65516
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(bN)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == 0 {
		n = v
		goto a
	}
	c = aC
ak:
	bO = m.G0
	m.G0 = bO - 32
	bP = m.G0
	if bP < 0 {
		goto al
	}
	A = -1
	if c == 0 {
		i = A
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD != 4 {
		goto am
	}
	if s&192 != 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aE == 0 {
		goto q
	}
	L = aE
an:
	aF = Fn12929(m, L)
	a = m.M
	if aF == 1 {
		goto ao
	}
	if aF != 0 {
		goto q
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aJ = bS&-193 | 128
ap:
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(aJ)
q:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bU != 0 {
		goto aq
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = base.B2i32(bV != 0)
i:
	b2 = m.G0
	m.G0 = b2 + 32
	if j != 1 {
		E = j
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aS != 0 {
		c = aS
		goto ak
	}
	goto n
P:
	if o&64 != 0 {
		goto m
	}
	if o&128 != 0 {
		goto ar
	}
	switch S + 1 {
	case 0:
		goto as
	case 1, 4:
		bb = o
		goto E
	case 2, 3, 6, 7, 8, 9, 10, 20:
		ba = o
		goto F
	default:
		n = v
		goto a
	case 11, 15, 16, 17, 18, 19, 21:
		goto ab
	case 12, 13, 14:
		goto aj
	}
ar:
	u = 0
	goto g
as:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = m.G0
	m.G0 = be - 32
	bf = m.G0
	if bf < 0 {
		goto at
	}
	w = -1
	if e == 0 {
		f = w
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T != 4 {
		goto au
	}
	if p&192 != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if U == 0 {
		goto r
	}
	F = U
av:
	V = Fn12929(m, F)
	a = m.M
	if V == 1 {
		goto aw
	}
	if V != 0 {
		goto r
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	Z = bi&-193 | 128
ax:
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(Z)
r:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bk != 0 {
		goto ay
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = base.B2i32(bl != 0)
j:
	bs = m.G0
	m.G0 = bs + 32
	E = q
	goto o
at:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = f
	goto j
s:
	f = 1
	goto e
G:
	br = ah | 64
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(br)
	goto s
t:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	ah = bq
	goto G
H:
	bp = ag | 128
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(bp)
	q = 0
	goto j
u:
	switch x {
	case 0:
		goto az
	case 1:
		goto t
	default:
		f = x
		goto e
	}
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ad == 0 {
		f = w
		goto e
	}
	H = ad
aB:
	ae = Fn12929(m, H)
	a = m.M
	if ae != 1 {
		x = ae
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if af != 0 {
		H = af
		goto aB
	}
	goto t
aC:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	if bm == 65516 {
		goto s
	}
	bn = 65516
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(bn)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aa == 0 {
		f = w
		goto e
	}
	G = aa
aD:
	ab = Fn12929(m, G)
	a = m.M
	if ab != 1 {
		x = ab
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if ac != 0 {
		G = ac
		goto aD
	}
	goto t
au:
	if p&64 != 0 {
		goto s
	}
	if p&128 != 0 {
		goto aE
	}
	switch T + 1 {
	case 0:
		goto aF
	case 1, 4:
		ah = p
		goto G
	case 2, 3, 6, 7, 8, 9, 10, 20:
		ag = p
		goto H
	default:
		f = w
		goto e
	case 11, 15, 16, 17, 18, 19, 21:
		goto aA
	case 12, 13, 14:
		goto aC
	}
aE:
	q = 0
	goto j
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = Fn12929(m, bg)
	a = m.M
	x = bh
	goto u
aG:
	X = 128
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if bj&X != 0 {
		goto aH
	}
	Y = 64
aI:
	Z = Y
	goto ax
aw:
	W = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if W != 0 {
		F = W
		goto av
	}
	goto aG
aH:
	Y = X
	goto aI
ay:
	q = 0
	goto j
az:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	ag = bo
	goto H
aJ:
	az = 128
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if bJ&az != 0 {
		goto aK
	}
	aA = 64
aL:
	aB = aA
	goto Y
R:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = g
	goto f
v:
	g = 1
	goto b
I:
	bG = ax | 64
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(bG)
	goto v
w:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	ax = bF
	goto I
J:
	bE = aw | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(bE)
	h = 0
	goto f
x:
	switch z {
	case 0:
		goto aM
	case 1:
		goto w
	default:
		g = z
		goto b
	}
aN:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at == 0 {
		g = y
		goto b
	}
	K = at
aO:
	au = Fn12929(m, K)
	a = m.M
	if au != 1 {
		z = au
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if av != 0 {
		K = av
		goto aO
	}
	goto w
aP:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if bB == 65516 {
		goto v
	}
	bC = 65516
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bC)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		g = y
		goto b
	}
	J = aq
aQ:
	ar = Fn12929(m, J)
	a = m.M
	if ar != 1 {
		z = ar
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if as != 0 {
		J = as
		goto aQ
	}
	goto w
S:
	if r&64 != 0 {
		goto v
	}
	if r&128 != 0 {
		goto aR
	}
	switch aj + 1 {
	case 0:
		goto aS
	case 1, 4:
		ax = r
		goto I
	case 2, 3, 6, 7, 8, 9, 10, 20:
		aw = r
		goto J
	default:
		g = y
		goto b
	case 11, 15, 16, 17, 18, 19, 21:
		goto aN
	case 12, 13, 14:
		goto aP
	}
aR:
	h = 0
	goto f
aS:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = Fn12929(m, bv)
	a = m.M
	z = bw
	goto x
aT:
	an = 128
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if by&an != 0 {
		goto aU
	}
	ao = 64
aV:
	ap = ao
	goto V
U:
	am = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if am != 0 {
		I = am
		goto T
	}
	goto aT
aU:
	ao = an
	goto aV
W:
	h = 0
	goto f
aM:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	aw = bD
	goto J
X:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay != 0 {
		b = ay
		goto Q
	}
	goto aJ
aK:
	aA = az
	goto aL
Z:
	u = 0
	goto g
al:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = i
	goto i
y:
	i = 1
	goto d
K:
	b1 = aR | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(b1)
	goto y
z:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aR = b0
	goto K
L:
	bZ = aQ | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(bZ)
	j = 0
	goto i
A:
	switch B {
	case 0:
		goto aW
	case 1:
		goto z
	default:
		i = B
		goto d
	}
aX:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aN == 0 {
		i = A
		goto d
	}
	O = aN
aY:
	aO = Fn12929(m, O)
	a = m.M
	if aO != 1 {
		B = aO
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if aP != 0 {
		O = aP
		goto aY
	}
	goto z
aZ:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if bW == 65516 {
		goto y
	}
	bX = 65516
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(bX)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aK == 0 {
		i = A
		goto d
	}
	N = aK
a0:
	aL = Fn12929(m, N)
	a = m.M
	if aL != 1 {
		B = aL
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if aM != 0 {
		N = aM
		goto a0
	}
	goto z
am:
	if s&64 != 0 {
		goto y
	}
	if s&128 != 0 {
		goto a1
	}
	switch aD + 1 {
	case 0:
		goto a2
	case 1, 4:
		aR = s
		goto K
	case 2, 3, 6, 7, 8, 9, 10, 20:
		aQ = s
		goto L
	default:
		i = A
		goto d
	case 11, 15, 16, 17, 18, 19, 21:
		goto aX
	case 12, 13, 14:
		goto aZ
	}
a1:
	j = 0
	goto i
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = Fn12929(m, bQ)
	a = m.M
	B = bR
	goto A
a3:
	aH = 128
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if bT&aH != 0 {
		goto a4
	}
	aI = 64
a5:
	aJ = aI
	goto ap
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if aG != 0 {
		L = aG
		goto an
	}
	goto a3
a4:
	aI = aH
	goto a5
aq:
	j = 0
	goto i
aW:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aQ = bY
	goto L
ad:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = k
	goto h
B:
	k = 1
	goto c
M:
	cg = a8 | 64
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(cg)
	goto B
C:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	a8 = cf
	goto M
N:
	ce = a7 | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(ce)
	l = 0
	goto h
D:
	switch D {
	case 0:
		goto a6
	case 1:
		goto C
	default:
		k = D
		goto c
	}
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a4 == 0 {
		k = C
		goto c
	}
	R = a4
a8:
	a5 = Fn12929(m, R)
	a = m.M
	if a5 != 1 {
		D = a5
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if a6 != 0 {
		R = a6
		goto a8
	}
	goto C
a9:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if cb == 65516 {
		goto B
	}
	cc = 65516
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(cc)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a1 == 0 {
		k = C
		goto c
	}
	Q = a1
ba:
	a2 = Fn12929(m, Q)
	a = m.M
	if a2 != 1 {
		D = a2
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if a3 != 0 {
		Q = a3
		goto ba
	}
	goto C
ae:
	if t&64 != 0 {
		goto B
	}
	if t&128 != 0 {
		goto bb
	}
	switch aU + 1 {
	case 0:
		goto bc
	case 1, 4:
		a8 = t
		goto M
	case 2, 3, 6, 7, 8, 9, 10, 20:
		a7 = t
		goto N
	default:
		k = C
		goto c
	case 11, 15, 16, 17, 18, 19, 21:
		goto a7
	case 12, 13, 14:
		goto a9
	}
bb:
	l = 0
	goto h
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b6 = Fn12929(m, b5)
	a = m.M
	D = b6
	goto D
bd:
	aY = 128
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if b8&aY != 0 {
		goto be
	}
	aZ = 64
bf:
	a0 = aZ
	goto ah
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if aX != 0 {
		P = aX
		goto af
	}
	goto bd
be:
	aZ = aY
	goto bf
ai:
	l = 0
	goto h
a6:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	a7 = cd
	goto N
aa:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	ba = ci
	goto F
}
func Fn13108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, as, b, g, at, N, d, O, r, P, s, t, Q, au, R, h int32
	var u, S, v, w, T, av, U, i, x, V, y, z, W, aw, X, j int32
	var A, Y, B, C, Z, ax, aa, k, ay, ab, ac, e, az, D, ad, E int32
	var F, ae, aA, af, l, ag, aB, aC, aD, aE, c, aF, G, ah, H, I int32
	var ai, aG, aj, n, aH, J, ak, K, L, al, aI, am, o, aJ, aK, an int32
	var p, ao, aL, aM, ap, aq, aN, ar, aO, aP, q int32
	_, _ = aB, aL
	f = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	if l2 == f {
		q = f
		goto c
	}
	g = Fn13117(m, l0, l1, 21, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g == 0 {
		q = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if N == 0 {
		goto d
	}
	d = N
n:
	O = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if O == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Y = 9003429
	if A == Y {
		goto p
	}
	if A == 0 {
		goto q
	}
	B = A
	C = Y
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Z != ax {
		goto s
	}
	aa = 1
	if Z != 0 {
		B = B + aa
		C = C + aa
		goto r
	}
	k = 1
e:
	if k == 0 {
		goto b
	}
t:
	Fn13020(m, l0, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ab != 0 {
		d = ab
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ac == 0 {
		goto d
	}
	e = ac
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if az == 0 {
		goto v
	}
w:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ag != 0 {
		e = ag
		goto u
	}
d:
	aD = Fn13118(m, l0, g, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		q = f
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aF == 0 {
		p = c
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = 8657701
	if G == ah {
		goto x
	}
	if G == 0 {
		goto y
	}
	H = G
	I = ah
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ai != aG {
		goto A
	}
	aj = 1
	if ai != 0 {
		H = H + aj
		I = I + aj
		goto z
	}
	n = 1
h:
	if n == 0 {
		p = c
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ak = 9003429
	if J == ak {
		goto B
	}
	if J == 0 {
		goto C
	}
	K = J
	L = ak
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if al != aI {
		goto E
	}
	am = 1
	if al != 0 {
		K = K + am
		L = L + am
		goto D
	}
	o = 1
i:
	if o == 0 {
		p = c
		goto g
	}
	aJ = Fn13019(m, l0, c, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aJ
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an == 0 {
		goto f
	}
	p = an
g:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	aL = Fn13005(m, b+12, ao, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ap = 9248179
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn13013(m, l0, p, 3033, 2, aq, ap, 0, 9341130, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aO].(func(*base.Module, int32))(m, ar)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	q = g
c:
	m.G0 = b + 16
	return q
a:
	return 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = 8894451
	if r == P {
		goto F
	}
	if r == 0 {
		goto G
	}
	s = r
	t = P
H:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Q != au {
		goto I
	}
	R = 1
	if Q != 0 {
		s = s + R
		t = t + R
		goto H
	}
	h = 1
j:
	if h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = 8875131
	if u == S {
		goto J
	}
	if u == 0 {
		goto K
	}
	v = u
	w = S
L:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if T != av {
		goto M
	}
	U = 1
	if T != 0 {
		v = v + U
		w = w + U
		goto L
	}
	i = 1
k:
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = 8503096
	if x == V {
		goto N
	}
	if x == 0 {
		goto O
	}
	y = x
	z = V
P:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W != aw {
		goto Q
	}
	X = 1
	if W != 0 {
		y = y + X
		z = z + X
		goto P
	}
	j = 1
l:
	if j == 0 {
		goto t
	}
	goto b
F:
	h = 1
	goto j
G:
	h = 0
	goto j
I:
	h = 0
	goto j
J:
	i = 1
	goto k
K:
	i = 0
	goto k
M:
	i = 0
	goto k
N:
	j = 1
	goto l
O:
	j = 0
	goto l
Q:
	j = 0
	goto l
p:
	k = 1
	goto e
q:
	k = 0
	goto e
s:
	k = 0
	goto e
R:
	aB = Fn13015(m, l0, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
v:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = 8894451
	if D == ad {
		goto S
	}
	if D == 0 {
		goto T
	}
	E = D
	F = ad
U:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae != aA {
		goto V
	}
	af = 1
	if ae != 0 {
		E = E + af
		F = F + af
		goto U
	}
	l = 1
m:
	if l != 0 {
		goto R
	}
	goto w
S:
	l = 1
	goto m
T:
	l = 0
	goto m
V:
	l = 0
	goto m
x:
	n = 1
	goto h
y:
	n = 0
	goto h
A:
	n = 0
	goto h
B:
	o = 1
	goto i
C:
	o = 0
	goto i
E:
	o = 0
	goto i
}
func Fn13207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, e, A, B, k, C, D, E, F, G, f, l, H, I, n int32
	var J, o, K, L, N, g, h, i, O, p, q, r, s, j, P, b int32
	var Q, R, t, S, T, U, V, W, u, X, Y, v, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, w, aj, ak, al, am, an, ao, x, y, ap int32
	var aq, ar, as, at, c int32
	z = m.G0
	d = z - 16
	m.G0 = d
	e = -1
	if l0 == 0 {
		c = e
		goto b
	}
	if l2 == 0 {
		c = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		c = e
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if B == 0 {
		c = e
		goto b
	}
	if l3 == 0 {
		goto c
	}
	k = Fn12689(m, 8527647)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = k
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn12587(m, J, d+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	if f == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[132]))
	b = m.T0[P].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = Fn12689(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if t == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = Fn12593(m, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	Fn13189(m, l0, 2, 9349702)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ae].(func(*base.Module, int32))(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ah].(func(*base.Module, int32))(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	w = b
o:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aj].(func(*base.Module, int32))(m, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = e
b:
	m.G0 = d + 16
	return c
c:
	if l1 != 0 {
		goto p
	}
	x = 0
q:
	y = Fn12703(m, x, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn13201(m, l0, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[as].(func(*base.Module, int32))(m, y)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = aq
		goto b
	}
a:
	return 0
e:
	D = Fn12703(m, k, 9159778)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn12703(m, D, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto f
g:
	n = 0
	goto h
i:
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if g != l3 {
		goto r
	}
s:
	s = 0
t:
	j = s
d:
	if j != 0 {
		c = e
		goto b
	}
	goto c
r:
	if g == 0 {
		goto u
	}
	if l3 == 0 {
		goto v
	}
	h = g
	i = l3
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = O - p
	if q != 0 {
		s = q
		goto t
	}
	r = 1
	if p != 0 {
		h = h + r
		i = i + r
		goto w
	}
	goto s
u:
	j = -1
	goto d
v:
	j = 1
	goto d
j:
	Fn13189(m, l0, 2, 9349702)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = f
	goto o
k:
	Fn13189(m, l0, 2, 9349702)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
l:
	v = 0
	goto m
p:
	al = Fn12689(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn12703(m, al, 9159778)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = an
	goto q
}
func Fn13242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, v, j, k, l, n, f, w, x, o, y, z, g, A, B int32
	var b, C, p, q, D, E, F, r, s, G, H, I, J, K, L, h int32
	var t, N, u, O, d int32
	var i int64
	e = -1
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		d = e
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= v {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 18 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O+u<<2))) = l1
i:
	d = 0
b:
	return d
f:
	if c <= 0 {
		goto j
	}
	if 9999999 < uint32(c) {
		d = e
		goto b
	}
	j = 10000000
	k = 1
	l = int32(uint32(c+k) >> (uint(k) % 32))
	if uint32(j-l) < uint32(c) {
		goto k
	}
	n = l + c
l:
	f = n
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	o = m.T0[x].(func(*base.Module, int32, int32) int32)(m, w, f<<2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto g
j:
	f = 10
	goto m
k:
	n = j
	goto l
a:
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 18 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[132]))
	b = m.T0[B].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto d
	}
	q = Fn12689(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(N+t<<2))) = h
	goto i
n:
	h = l1
	goto c
o:
	h = l1
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 0 {
		goto e
	}
	s = Fn12689(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return -1
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b
	goto c
}
func Fn13316(m *base.Module, l0 int32) {
	a := m.M
	var z, e, i, A, o, B, f, C, D, E, F, j, G, p, H, q int32
	var I, b, J, K, k, L, r, N, O, c, P, Q, R, S, T, U int32
	var l, V, W, d, s, t, X, u, Y, Z, aa, v, ab, g, w, ac int32
	var ad, x, ae, h, af, ag, ah, ai, n, y, aj, ak, al, am, an, ao int32
	var ap int32
	_ = an
	z = m.G0
	e = z - 16
	m.G0 = e
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+140))
	if A != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+212))
	Fn13312(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G < 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p < 0 {
		goto e
	}
	if f != 0 {
		goto j
	}
	q = o
k:
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = I + p*40
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	switch L - 10 {
	case 0:
		goto m
	case 1:
		goto f
	default:
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != -1 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != -1 {
		goto r
	}
s:
	if d == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Z - 1
f:
	aa = m.G0
	m.G0 = aa + 32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+212)) = q
e:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac == 0 {
		goto t
	}
	n = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if y < 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+212))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = Fn13317(m, l0, am+y*40)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+212)) = al
d:
	m.G0 = g + 16
c:
	m.G0 = e + 16
	return
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = o
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8667436
	Fn13230(m, l0, 7, 9315432, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)+212))
	q = H
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != -1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = O + r*40
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 10 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 6 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != -1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = U - 4
	if 9 < uint32(l) {
		goto a
	}
	if int32(base.Ui32(int32(519))>>(uint(l)%32))&1 == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[136]))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if 4999 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = s + 1
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn13313(m, l0, X+t*40)
	a = m.M
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn13313(m, l0, Y+u*40)
	a = m.M
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, _consts[132]))
	x = m.T0[ad].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 10
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		n = ai
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Fn12269(m, af, 0, ag, 12, h+136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8592135
	Fn13230(m, l0, 23, 9315432, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13327(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, l, s, n, f, B, b, C, D, e, g, h, i, E, F int32
	var G, t, H, o, I, u, J, K, v, L, w, N, p, d, x, O int32
	var P, Q, j, R, y, q, S, k, T, U, V, z, W, X, r int32
	A = m.G0
	c = A - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch s - 34 {
	case 0:
		n = s
		goto f
	default:
	case 5:
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8716901
	Fn13230(m, l0, 3, 9315432, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
g:
	r = 0
h:
	m.G0 = c + 48
	return r
f:
	f = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if B != n {
		goto n
	}
	y = f
o:
	q = Fn12688(m, f, y-f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+132))
	U = *(*int32)(unsafe.Add(a, uint32(k)+128))
	Fn12269(m, T, 0, U, 12, k+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W == 0 {
		r = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	r = q
	goto h
m:
	n = 39
	goto f
n:
	b = f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C == 0 {
		goto q
	}
	e = c + 44
	if b == 0 {
		goto j
	}
	if e == 0 {
		goto j
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = g & 255
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= g {
		goto r
	}
	if i < 2 {
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < E {
		goto a
	}
	if uint32(g) <= 4294967263 {
		goto s
	}
	if i == 2 {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < G {
		goto a
	}
	if uint32(g) <= 4294967279 {
		goto t
	}
	if uint32(i) < 4 {
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	v = h<<18&1835008 | K&63<<12
	if uint32(v-1114112) < 4293918720 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	w = 63
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = L&w | N&w<<6 | v
d:
	if d < 0 {
		goto k
	}
	if uint32(d) <= 255 {
		goto u
	}
	if uint32(d) < 55296 {
		goto b
	}
	if uint32(d-57344) < 8190 {
		goto b
	}
	if uint32(d-65536) < 1048576 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8846852
	Fn13230(m, l0, 21, 9315432, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto g
v:
	y = j
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8716918
	Fn13230(m, l0, 2, 9315432, c+16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto g
	}
c:
	return 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = P + Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n != R {
		b = j
		goto p
	}
	goto v
e:
	d = p
	goto d
l:
	p = -1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto l
j:
	if e == 0 {
		goto l
	}
	goto a
r:
	if i <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	d = h
	goto d
s:
	if uint32(g) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	d = h<<6&1984 | F&63
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	t = h << 12 & 61440
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = t | H&63<<6
	if uint32(o) < 2048 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = o | I&63
	if uint32(o) < 55296 {
		p = u
		goto e
	}
	if uint32(t) < 57344 {
		goto a
	}
	p = u
	goto e
u:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto w
	}
	x = 0
x:
	if x != 0 {
		goto b
	}
	if uint32(d) <= 31 {
		goto k
	}
	goto b
w:
	x = base.B2i32(uint32(d) <= 13)
	goto x
}
func Fn13355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, t, k, e, u, v, l, h, f, n, o, p, w, x, y int32
	var q, z, A, b, B, C, g, r, i, c int32
	var s int64
	j = 0
	d = -2
	if l0 == j {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != l0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(v-16180) {
		c = d
		goto a
	}
	if l1 < 0 {
		goto b
	}
	if uint32(l1) < 48 {
		goto c
	}
	l = l1
d:
	h = int32(uint32(l1)>>4) + 5
	f = l
e:
	n = 8
	if f != 0 {
		goto f
	}
	o = 0
g:
	if o != 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if p != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != l0 {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(C-16180) {
		c = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = -4294967295
	i = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	c = g
a:
	return c
b:
	if uint32(l1) < 4294967281 {
		c = d
		goto a
	}
	h = j
	f = 0 - l1
	goto e
c:
	l = l1 & 15
	goto d
f:
	o = base.B2i32(uint32(n) <= uint32(f-n))
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[k].(func(*base.Module, int32, int32))(m, x, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto n
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == q {
		c = d
		goto a
	}
	goto j
h:
	w = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if w != f {
		goto m
	}
	goto i
n:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r & 1
	goto l
}
func Fn13381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, w, x, y, o, z, A, c, B, C, D, E, F, G, f, i int32
	var p, H, I, j, q, r, J, s, t, b, K, k, L, N, O, P int32
	var Q, l, R, S, g, u, T, v, d, n, h int32
	var U, V, W int64
	e = 0
	if l0 == e {
		h = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 31153 {
		h = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if x != 0 {
		goto f
	}
g:
	o = 0
	Fn13375(m, l0, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l2 < 0 {
		goto h
	}
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto i
	}
j:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if U != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l2) < uint32(G) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l1
	l = l2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l
	R = Fn13384(m, l0, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W + base.I64_extend_i32_u(l-g)
	if R == -1 {
		u = g
		goto d
	}
	if g != 0 {
		l = g
		goto p
	}
	n = l2
e:
	h = n
c:
	return h
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y == 0 {
		h = e
		goto c
	}
	goto g
a:
	return 0
h:
	Fn13375(m, l0, -3, 8459517)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	n = d
	goto e
i:
	C = Fn13382(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		d = c
		goto b
	}
	goto j
k:
	E = Fn13383(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		d = c
		goto b
	}
	goto l
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if T != 0 {
		goto q
	}
	v = 0
r:
	d = v
	goto b
m:
	f = l2
	i = l1
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if p != 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = j
	q = j
	r = j
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = p + r
	t = J + (q - s)
	if uint32(t) < uint32(f) {
		goto v
	}
	b = f
w:
	if b != 0 {
		goto x
	}
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b + K
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V + base.I64_extend_i32_u(b)
	k = f - b
	if k == 0 {
		n = l2
		goto e
	}
	L = Fn13384(m, l0, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		f = k
		i = b + i
		goto s
	}
	u = k
	goto d
t:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = H
	r = I
	goto u
v:
	b = t
	goto w
x:
	base.MemoryCopy(m, s, i, b)
	goto y
n:
	P = Fn13384(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		d = c
		goto b
	}
	goto o
q:
	v = l2 - u
	goto r
}
func Fn13433(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, g, c, h, i, e, G, H, I, f, j, k, l int32
	var J, K, L, N, O, P, Q, R, S, T, U, d int32
	b = 0
	if l0 == b {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		d = b
		goto b
	}
	Fn13422(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Fn15908(m, p, 8988994, 3887)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn16527(m, r, 9043)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	Fn15908(m, t, 8988994, 3889)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	Fn15910(m, v, w, 8988994, 3890)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	Fn15908(m, y, 8988994, 3891)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	Fn15908(m, A, 8988994, 3892)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15908(m, C, 8988994, 3893)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	Fn15665(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if g != 0 {
		goto c
	}
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if l != 0 {
		goto e
	}
f:
	Fn13424(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15908(m, L, 8988994, 3914)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15908(m, O, 8988994, 3915)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	base.MemoryFill(m, l0+224, int32(0), int32(716))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = Q & 24576
	R = Fn13540(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 769
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	Fn15908(m, T, 8988994, 3931)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2216)) = 0
	d = 1
b:
	return d
a:
	return 0
c:
	c = l0 + 616
	h = b
	i = g
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
	f = i
i:
	j = h + 1
	if uint32(j) < uint32(f) {
		c = c + 4
		h = j
		i = f
		goto g
	}
	goto d
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if e == G {
		goto j
	}
k:
	Fn15665(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	f = I
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto k
e:
	Fn15665(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto f
}
func Fn13731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, c, p, d, j, l, e, f, b, q, r, s, t, u, v int32
	var w, x, g, y, n, o, z, A, B, C, D, k int32
	h = 0
	if l2&1 != 0 {
		k = h
		goto c
	}
	i = int32(uint32(l2) >> 1)
	c = Fn15810(m, i, 2, 8989007, 4059)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		k = h
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	if l3 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15908(m, B, 8989007, 4084)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	return 1
c:
	return k
a:
	return 0
g:
	Fn15908(m, c, 8989007, 4092)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	goto c
d:
	d = l1
	j = c
	l = h
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	b = 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if f == q {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if f == s {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if f == u {
		goto n
	}
o:
	if b == 1680 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if f == w {
		goto p
	}
q:
	b = b + 240
	goto i
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(y)
	n = 2
	o = l + n
	if uint32(o) < uint32(l2) {
		d = d + 8
		j = j + n
		l = o
		goto h
	}
	goto e
r:
	g = b + 23324160
	goto b
s:
	g = b + 23324220
	goto b
t:
	g = b + 23324280
	goto b
u:
	g = b + 23324340
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if r == e {
		goto r
	}
	goto k
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if t == e {
		goto s
	}
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if v == e {
		goto t
	}
	goto o
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if x == e {
		goto u
	}
	goto q
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15908(m, z, 8989007, 4080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	return 1
}
func Fn13915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, r, N, O, s, P, t, Q, R, u, S, v, w, x int32
	var y, f, T, U, z, V, W, X, A, Y, g, h, i, j, B, C int32
	var D, k, E, l, Z, aa, F, ab, d, n, o, G, H, I, p, J int32
	var q, ac, ad, K, ae, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	e = b + c
	if e == 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
	r = 0
f:
	if r != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1598, 8791915)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 80, 786691, s, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = 1
	y = t - x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	f = v + x
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if y != w {
		goto h
	}
	if e != w {
		goto i
	}
	if uint32(c) <= uint32(e) {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1624, 8791915)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = 0
	Fn13998(m, l0, 47, 337, F, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	r = c
	goto f
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1604, 8791915)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 50, 336, u, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
h:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1610, 8791915)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 50, 336, z, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
i:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1616, 8791915)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 47, 337, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + b
	if b == d {
		q = d
		goto c
	}
	n = g
	o = l0 + 832
	G = b
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H == I {
		goto n
	}
	q = H - I
c:
	if q != 0 {
		goto o
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = L
	return L
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	g = c + f
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = 0
	if c == h {
		l = h
		goto d
	}
	i = f
	j = l0 + 764
	B = c
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == D {
		goto q
	}
	l = C - D
d:
	if l == 0 {
		goto l
	}
	goto k
q:
	k = 1
	E = B - k
	if E != 0 {
		i = i + k
		j = j + k
		B = E
		goto p
	}
	l = h
	goto d
n:
	p = 1
	J = G - p
	if J != 0 {
		n = n + p
		o = o + p
		G = J
		goto m
	}
	q = d
	goto c
o:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1632, 8791915)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = 0
	Fn13998(m, l0, 47, 337, K, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
}
func Fn14276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, Z, aa, ab, t, u, q, v, j, o, c, p, r, w, x int32
	var ac, ad, y, ae, z, A, k, B, C, D, E, af, ag, h, ah, F int32
	var ai, aj, ak, G, al, H, I, J, K, L, N, l, e, f, O, am int32
	var i, an, P, ao, ap, aq, Q, R, S, T, U, s, V, W, n, X int32
	var Y, ar, as, g int32
	d = 0
	if l1 == d {
		g = d
		goto a
	}
	if l2 <= 0 {
		g = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		g = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		g = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa & -16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = t + u
	v = ab - q
	if v < l2 {
		goto c
	}
	W = l1
	n = l2
	X = d
	Y = q
d:
	if n != 0 {
		goto e
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + n
	return n + X
a:
	return g
c:
	j = l1
	o = l2
	c = v
	p = d
	r = u
	w = q
	x = t
g:
	if r != 0 {
		goto h
	}
	K = j
	L = o
	N = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = K
	e = L
	f = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O <= e {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = T + U
	V = O - s
	if V < e {
		j = l
		o = e
		c = V
		p = f
		r = U
		w = s
		x = T
		goto g
	}
	W = l
	n = e
	X = f
	Y = s
	goto d
h:
	if 0 < c {
		goto l
	}
	z = j
	A = o
	k = p
	B = r
	C = x
m:
	D = B
	E = C
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Fn14309(m, af, ag+E, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if h <= 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = al + h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = I - h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	if h != I {
		D = J
		E = H
		goto n
	}
	K = z
	L = A
	N = k
	goto i
l:
	if c != 0 {
		goto p
	}
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = ad + c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = j + c
	A = o - c
	k = c + p
	B = y
	C = ae
	goto m
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, ac+w, j, c)
	goto q
b:
	return 0
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aj | ak&15
	if 0 <= h {
		g = k
		goto a
	}
	if 0 < k {
		goto r
	}
	G = h
s:
	return G
r:
	G = k
	goto s
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = Fn14309(m, am, l, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if i <= 0 {
		goto t
	}
	R = i + f
	S = e - i
	if S != 0 {
		l = l + i
		e = S
		f = R
		goto j
	}
	g = R
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ap | aq&15
	if 0 <= i {
		g = f
		goto a
	}
	if 0 < f {
		goto u
	}
	Q = i
v:
	return Q
u:
	Q = f
	goto v
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, ar+Y, W, n)
	goto f
}
func Fn14389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, e, y, Z, z, aa, f, A, ab, B, ac, C, o, D, d, E int64
	var ad, F, p, G, ae, H, af, g, I, ag, J, ah, K, L, q int64
	var b, c, N, h, O, P, Q, R, S, i, r, s, t, j, T, u int32
	var v, U, k, V, l, n, w, W, X, Y int32
	x = 0
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto c
	}
	r = l0
	s = l1
	t = l2
	D = x
d:
	d = base.I64_extend_i32_u(l3)
	j = 0
	E = D
	T = t
e:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(s+j))))
	F = ad*d + E
	*(*uint32)(unsafe.Add(a, uint32(r+j))) = uint32(F)
	u = j + 4
	p = int64(uint64(F) >> 32)
	v = T - 1
	if v != 0 {
		j = u
		E = p
		T = v
		goto e
	}
	if uint32(t) < 4 {
		q = p
		goto a
	}
	U = 0
	k = U
	V = U
	G = p
f:
	l = k + (r + u)
	n = k + (s + u)
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	H = ae*d + G
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(H)
	w = 4
	af = int64(*(*uint32)(unsafe.Add(a, uint32(n+w))))
	g = 32
	I = af*d + int64(uint64(H)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+w))) = uint32(I)
	W = 8
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(n+W))))
	J = ag*d + int64(uint64(I)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+W))) = uint32(J)
	X = 12
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(n+X))))
	K = ah*d + int64(uint64(J)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+X))) = uint32(K)
	L = int64(uint64(K) >> (uint(g) % 64))
	Y = V + w
	if v != Y {
		k = k + 16
		V = Y
		G = L
		goto f
	}
	q = L
a:
	return base.I32_wrap_i64(q)
b:
	return 0
c:
	e = base.I64_extend_i32_u(l3)
	b = l0
	c = l1
	N = l2
	y = x
g:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	z = Z*e + y
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(z)
	h = 4
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(c+h))))
	f = 32
	A = aa*e + int64(uint64(z)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+h))) = uint32(A)
	O = 8
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(c+O))))
	B = ab*e + int64(uint64(A)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+O))) = uint32(B)
	P = 12
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(c+P))))
	C = ac*e + int64(uint64(B)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+P))) = uint32(C)
	o = int64(uint64(C) >> (uint(f) % 64))
	Q = 16
	R = b + Q
	S = c + Q
	i = N - h
	if uint32(h) <= uint32(i) {
		b = R
		c = S
		N = i
		y = o
		goto g
	}
	if i == 0 {
		q = o
		goto a
	}
	r = R
	s = S
	t = i
	D = o
	goto d
}
func Fn14448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, bc, bd, Z, be, bf, bg, aa, u, ab, v, w, ac, x int32
	var c, d, e, ad, y, ae, af, ag, ah, k, ai, z, aj, A, ak, B int32
	var al, C, am, D, an, E, F, ao, ap, aq, l, n, o, p, j, q int32
	var ar, as, at, G, au, av, aw, H, ax, r, s, t, I, ay, az, aA int32
	var aB, J, aC, aD, aE, aF, aG, K, aH, L, N, aI, aJ, O, P, Q int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R, aW, S, f int32
	var g, aX, aY, aZ, a0, a1, a2, a3, a4, T, a5, a6, U, a7, a8, a9 int32
	var ba, V, W, X, bh, bb, Y int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = h - b
	if i < 0 {
		goto e
	}
	bf = Fn14412(m, l0, h)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	aa = 0
	if h == aa {
		Y = aa
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = b << 2
	v = u + ab
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = 0
	if b <= x {
		goto g
	}
	if 4 <= uint32(b) {
		goto h
	}
	n = u
	o = w
	p = ac
	j = b
	q = x
i:
	if j&1 != 0 {
		goto j
	}
	au = n
	av = o
	aw = p
	H = q
	ax = j
k:
	if j == 1 {
		L = H
		goto c
	}
	r = au
	s = av
	t = aw
	I = H
	ay = ax
l:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = az - I
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aA - aB
	J = 4
	aC = *(*int32)(unsafe.Add(a, uint32(s+J)))
	aD = base.B2i32(uint32(aA) < uint32(aB)) + base.B2i32(uint32(az) < uint32(I))
	aE = aC - aD
	aF = *(*int32)(unsafe.Add(a, uint32(t+J)))
	*(*int32)(unsafe.Add(a, uint32(r+J))) = aE - aF
	aG = base.B2i32(uint32(aE) < uint32(aF)) + base.B2i32(uint32(aC) < uint32(aD))
	K = 8
	aH = ay - 2
	if aH != 0 {
		r = r + K
		s = s + K
		t = t + K
		I = aG
		ay = aH
		goto l
	}
	L = aG
c:
	N = L
m:
	if i == 0 {
		V = v
		goto d
	}
	aI = w + ab
	aJ = i & 3
	if aJ != 0 {
		goto n
	}
	aU = N
	aV = aI
	R = v
	aW = i
o:
	if 4294967292 < uint32(b-h) {
		V = R
		goto d
	}
	S = aU
	f = aV
	g = R
	aX = aW
p:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aY - S
	aZ = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	a1 = 0
	a2 = base.B2i32(aY == a1) & S
	*(*int32)(unsafe.Add(a, uint32(g+aZ))) = a0 - a2
	a3 = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(f+a3)))
	if a0 != 0 {
		goto q
	}
	T = a2
r:
	*(*int32)(unsafe.Add(a, uint32(g+a3))) = a4 - T
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	if a4 != 0 {
		goto s
	}
	U = T
t:
	*(*int32)(unsafe.Add(a, uint32(g+a5))) = a6 - U
	if a6 != 0 {
		goto u
	}
	a7 = U
v:
	a8 = 16
	a9 = g + a8
	ba = aX - 4
	if ba != 0 {
		S = a7
		f = f + a8
		g = a9
		aX = ba
		goto p
	}
	V = a9
d:
	W = V - 4
	X = h
w:
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if bh != 0 {
		Y = X
		goto b
	}
	bb = X - 1
	if bb != 0 {
		W = W - 4
		X = bb
		goto w
	}
	Y = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	return 1
e:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8987585, 142, 8991205)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 3, 100, Z, Z)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		return 0
	}
a:
	return 0
f:
	return 0
g:
	N = 0
	goto m
h:
	c = u
	d = w
	e = ac
	ad = b
	y = x
x:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = ae - y
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af - ag
	if uint32(ae) < uint32(y) {
		goto y
	}
	ah = 0
z:
	k = 4
	ai = *(*int32)(unsafe.Add(a, uint32(d+k)))
	z = ah - base.B2i32(uint32(af) < uint32(ag)) + ai
	aj = *(*int32)(unsafe.Add(a, uint32(e+k)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z - aj
	A = 8
	ak = *(*int32)(unsafe.Add(a, uint32(d+A)))
	B = ak - base.B2i32(uint32(z) < uint32(aj)) - base.B2i32(uint32(ai) < uint32(z))
	al = *(*int32)(unsafe.Add(a, uint32(e+A)))
	*(*int32)(unsafe.Add(a, uint32(c+A))) = B - al
	C = 12
	am = *(*int32)(unsafe.Add(a, uint32(d+C)))
	D = am - base.B2i32(uint32(B) < uint32(al)) - base.B2i32(uint32(ak) < uint32(B))
	an = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(c+C))) = D - an
	E = base.B2i32(uint32(D) < uint32(an)) + base.B2i32(uint32(am) < uint32(D))
	F = 16
	ao = c + F
	ap = e + F
	aq = d + F
	l = ad - k
	if uint32(k) <= uint32(l) {
		c = ao
		d = aq
		e = ap
		ad = l
		y = E
		goto x
	}
	if l == 0 {
		L = E
		goto c
	}
	n = ao
	o = aq
	p = ap
	j = l
	q = E
	goto i
y:
	ah = -1
	goto z
j:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = ar - q
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = as - at
	G = 4
	au = n + G
	av = o + G
	aw = p + G
	H = base.B2i32(uint32(as) < uint32(at)) + base.B2i32(uint32(ar) < uint32(q))
	ax = j - 1
	goto k
n:
	O = N
	P = aI
	Q = v
	aK = aJ
	aL = i
A:
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM - O
	aN = 4
	aO = Q + aN
	aP = P + aN
	aQ = 1
	aR = aL - aQ
	aS = base.B2i32(aM == 0) & O
	aT = aK - aQ
	if aT != 0 {
		O = aS
		P = aP
		Q = aO
		aK = aT
		aL = aR
		goto A
	}
	aU = aS
	aV = aP
	R = aO
	aW = aR
	goto o
q:
	T = a1
	goto r
s:
	U = 0
	goto t
u:
	a7 = 0
	goto v
}
func Fn14732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, B, r, C, D, s, E, F, n, G, l, b, H, t, I int32
	var J, u, K, L, N, v, w, O, P, c, Q, x, o, R, p, S int32
	var T, U, V, d, e, f, g, W, X, q, Y, i, j, k, Z, aa int32
	var y, z, ab int32
	h = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < h {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8983209, 61, 8724491)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 16, 786690, s, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	z = 0
h:
	ab = m.G0
	m.G0 = ab + 32
	return z
e:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F&2 == 0 {
		goto j
	}
	y = 1
k:
	z = y
	goto h
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto i
	}
	goto g
a:
	return 0
j:
	if l1 != 0 {
		l = l1
		b = 0
		goto d
	}
	n = Fn14380(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		l = n
		b = n
		goto d
	}
	d = 72
	e = 0
	f = h
	g = 524291
b:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8983209, d, 8724491)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 16, g, q, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = q
	j = e
	k = f
c:
	Fn14383(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14854(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = i
	goto k
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if t == 0 {
		goto l
	}
	L = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = L
m:
	if v == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto o
	}
	O = Fn14873(m, l0, w, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto p
	}
	c = Fn14857(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R == 0 {
		goto s
	}
	p = 0
	S = Fn14879(m, l0, c, o, p, p, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		i = p
		j = b
		k = c
		goto c
	}
	U = Fn14875(m, l0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto t
	}
	d = 107
	e = b
	f = c
	g = 122
	goto b
l:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8988868, 645, 8470700)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 16, 786689, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	goto m
n:
	d = 79
	e = b
	f = h
	g = 118
	goto b
o:
	d = 85
	e = b
	f = h
	g = 113
	goto b
p:
	d = 89
	e = b
	f = h
	g = 107
	goto b
q:
	x = 0
	i = x
	j = b
	k = x
	goto c
r:
	i = 0
	j = b
	k = c
	goto c
s:
	d = 100
	e = b
	f = c
	g = 128
	goto b
t:
	i = 1
	j = b
	k = c
	goto c
}
func Fn14748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, bB, ak, bC, bD, bE, bF, bG, al, bH, v, w, x, bI, am, bJ int32
	var y, h, an, ao, ap, z, aq, ar, A, B, as, at, C, D, au, E int32
	var F, av, G, H, aw, ax, ay, az, aA, aB, aC, aD, bK, I, aE, aF int32
	var J, aG, K, L, aH, N, O, aI, P, Q, aJ, aK, c, aL, R, S int32
	var aM, bL, bM, bN, T, U, V, aN, bO, bP, bQ, W, aO, aP, bR, bS int32
	var aQ, aR, X, i, bT, d, aS, aT, aU, bU, bV, Y, Z, aV, aW, aX int32
	var aY, aZ, j, k, bW, bX, a0, a1, aa, l, bY, e, a2, a3, a4, bZ int32
	var b0, ab, ac, a5, a6, a7, a8, a9, n, o, b1, b2, ba, b3, b4, bb int32
	var b5, bc, bd, ad, p, b6, f, be, bf, bg, b7, b8, ae, af, bh, bi int32
	var bj, bk, bl, q, r, bm, bn, b9, ca, bo, cb, cc, bp, cd, bq, br int32
	var ag, s, ce, g, bs, bt, bu, cf, cg, ah, ai, bv, bw, bx, by, bz int32
	var t, u, aj, b int32
	if l0 == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bD == 0 {
		goto v
	}
w:
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8987290, 145, 8845294)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 3, 115, al, al)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b = 0
b:
	return b
u:
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8987290, 140, 8845294)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 3, 786690, ak, ak)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		b = 0
		goto b
	}
a:
	return 0
x:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = w - 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bI&4 != 0 {
		goto y
	}
	if w == 0 {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(bK+x<<2)))
	aE = 0
	aF = 16
	J = int32(uint32(I) >> (uint(aF) % 32))
	if J != 0 {
		goto A
	}
	aG = aE
B:
	if J != 0 {
		goto C
	}
	K = I
D:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto E
	}
	aH = 0
F:
	if L != 0 {
		goto G
	}
	N = K
H:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto I
	}
	aI = 0
J:
	if O != 0 {
		goto K
	}
	P = N
L:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto M
	}
	aJ = 0
N:
	if Q != 0 {
		goto O
	}
	aK = P
P:
	c = x<<5 | base.B2i32(I != aE) | aG | aH | aI | aJ + base.B2i32(1 < uint32(aK))
m:
	if c == 1 {
		goto Q
	}
	R = c - 2
	S = 0
	if R < S {
		T = S
		goto n
	}
	aM = int32(uint32(R) >> 5)
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bL <= aM {
		T = S
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+aM<<2)))
	T = int32(uint32(bN)>>(uint(R)%32)) & 1
n:
	if T != 0 {
		goto o
	}
	U = c - 3
	V = 0
	if U < V {
		W = V
		goto p
	}
	aN = int32(uint32(U) >> 5)
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bO <= aN {
		W = V
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+aN<<2)))
	W = int32(uint32(bQ)>>(uint(U)%32)) & 1
p:
	if W != 0 {
		goto o
	}
	aO = -100
R:
	aP = 0
	bR = Fn14746(m, 2, l0, c+1, -1, aP, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		b = aP
		goto b
	}
	if l1 != 0 {
		goto S
	}
	aQ = 0
T:
	if aQ == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto V
	}
	i = 1
W:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != bT {
		j = i
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aS < d {
		j = i
		goto c
	}
	if X != 0 {
		goto X
	}
	aT = -1
Y:
	if d < aS {
		goto q
	}
	if d <= 0 {
		goto Z
	}
	aU = d<<2 - 4
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = aU + bU
	Z = bV + aU
	aV = d + 1
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aX) < uint32(aW) {
		j = i
		goto c
	}
	if uint32(aW) < uint32(aX) {
		goto q
	}
	aY = 4
	aZ = aV - 1
	if 2 <= aZ {
		Y = Y - aY
		Z = Z - aY
		aV = aZ
		goto aa
	}
	k = 0
g:
	if k < 0 {
		goto h
	}
	bW = Fn14450(m, l0, l0, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		b = 0
		goto b
	}
	if l1 != 0 {
		goto ab
	}
	a0 = 0
ac:
	if a0 == 0 {
		goto ad
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto ae
	}
	l = 1
af:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != bY {
		n = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 < e {
		n = l
		goto d
	}
	if aa != 0 {
		goto ag
	}
	a3 = -1
ah:
	if e < a2 {
		goto r
	}
	if e <= 0 {
		goto ai
	}
	a4 = e<<2 - 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = a4 + bZ
	ac = b0 + a4
	a5 = e + 1
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(a7) < uint32(a6) {
		n = l
		goto d
	}
	if uint32(a6) < uint32(a7) {
		goto r
	}
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ab = ab - a8
		ac = ac - a8
		a5 = a9
		goto aj
	}
	o = 0
i:
	if o < 0 {
		goto h
	}
	b1 = Fn14450(m, l0, l0, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto h
	}
	b = 0
	goto b
v:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(bE == 0) == 0 {
		goto x
	}
	goto w
y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < am {
		goto ak
	}
	aC = v
al:
	if w != 0 {
		goto am
	}
	aD = 0
an:
	c = aD
	goto m
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = bJ
	h = x
	an = v
	ao = am
	ap = v
ao:
	if h != 0 {
		goto ap
	}
	z = -1
aq:
	aq = 0
	ar = 16
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(uint32(A) >> (uint(ar) % 32))
	if B != 0 {
		goto ar
	}
	as = aq
as:
	at = 0
	if B != 0 {
		goto at
	}
	C = A
au:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto av
	}
	au = at
aw:
	if D != 0 {
		goto ax
	}
	E = C
ay:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto az
	}
	av = 0
aA:
	if F != 0 {
		goto aB
	}
	G = E
aC:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto aD
	}
	aw = 0
aE:
	if H != 0 {
		goto aF
	}
	ax = G
aG:
	if h != 0 {
		goto aH
	}
	ay = as | base.B2i32(A != at) | au | av | aw + base.B2i32(1 < uint32(ax))
aI:
	az = (z^-1)&32 + an + ay
	aA = 1
	aB = ao - aA
	if aB != 0 {
		y = y + 4
		h = h - aA
		an = az
		ao = aB
		ap = z
		goto ao
	}
	aC = az
	goto al
ap:
	z = ap
	goto aq
ar:
	as = ar
	goto as
at:
	C = B
	goto au
av:
	au = 8
	goto aw
ax:
	E = D
	goto ay
az:
	av = 4
	goto aA
aB:
	G = F
	goto aC
aD:
	aw = 2
	goto aE
aF:
	ax = H
	goto aG
aH:
	ay = aq
	goto aI
am:
	aD = aC
	goto an
z:
	c = 0
	goto m
A:
	aG = aF
	goto B
C:
	K = J
	goto D
E:
	aH = 8
	goto F
G:
	N = L
	goto H
I:
	aI = 4
	goto J
K:
	P = O
	goto L
M:
	aJ = 2
	goto N
O:
	aK = Q
	goto P
Q:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	b = 1
	goto b
j:
	b = aj
	goto b
o:
	bm = -100
aJ:
	bn = 0
	b9 = Fn14746(m, 2, l0, c, -1, bn, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		aj = bn
		goto j
	}
	bo = bm + 1
	if bo == 0 {
		goto aK
	}
	if l1 != 0 {
		goto aL
	}
	bq = 0
aM:
	if bq == 0 {
		goto aN
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag != 0 {
		goto aO
	}
	s = 1
aP:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag != ce {
		t = s
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs < g {
		t = s
		goto e
	}
	if ag != 0 {
		goto aQ
	}
	bt = -1
aR:
	if g < bs {
		goto s
	}
	if g <= 0 {
		goto aS
	}
	bu = g<<2 - 4
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = bu + cf
	ai = cg + bu
	bv = g + 1
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bx) < uint32(bw) {
		t = s
		goto e
	}
	if uint32(bw) < uint32(bx) {
		goto s
	}
	by = 4
	bz = bv - 1
	if 2 <= bz {
		ah = ah - by
		ai = ai - by
		bv = bz
		goto aT
	}
	u = 0
k:
	if 0 <= u {
		bm = bo
		goto aJ
	}
	aj = 1
	goto j
aU:
	aj = 1
	goto j
h:
	ba = aO + 1
	if ba == 0 {
		goto aV
	}
	if l1 != 0 {
		goto aW
	}
	bc = 0
aX:
	if bc == 0 {
		goto aY
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto aZ
	}
	p = 1
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad != b6 {
		q = p
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if be < f {
		q = p
		goto f
	}
	if ad != 0 {
		goto a1
	}
	bf = -1
a2:
	if f < be {
		goto t
	}
	if f <= 0 {
		goto a3
	}
	bg = f<<2 - 4
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = bg + b7
	af = b8 + bg
	bh = f + 1
a4:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(bj) < uint32(bi) {
		q = p
		goto f
	}
	if uint32(bi) < uint32(bj) {
		goto t
	}
	bk = 4
	bl = bh - 1
	if 2 <= bl {
		ae = ae - bk
		af = af - bk
		bh = bl
		goto a4
	}
	r = 0
l:
	if 0 <= r {
		aO = ba
		goto R
	}
	goto aU
S:
	aQ = l0
	goto T
U:
	if l0 != 0 {
		goto a5
	}
	aR = base.B2i32(l1 != 0)
a6:
	k = aR
	goto g
a5:
	aR = -1
	goto a6
V:
	i = -1
	goto W
c:
	k = j
	goto g
X:
	aT = 1
	goto Y
q:
	j = aT
	goto c
Z:
	k = 0
	goto g
ab:
	a0 = l0
	goto ac
ad:
	if l0 != 0 {
		goto a7
	}
	a1 = base.B2i32(l1 != 0)
a8:
	o = a1
	goto i
a7:
	a1 = -1
	goto a8
ae:
	l = -1
	goto af
d:
	o = n
	goto i
ag:
	a3 = 1
	goto ah
r:
	n = a3
	goto d
ai:
	o = 0
	goto i
aV:
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8987290, 180, 8845294)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bb = 0
	Fn15028(m, 3, 113, bb, bb)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b = 0
	goto b
aW:
	bc = l0
	goto aX
aY:
	if l0 != 0 {
		goto a9
	}
	bd = base.B2i32(l1 != 0)
ba:
	r = bd
	goto l
a9:
	bd = -1
	goto ba
aZ:
	p = -1
	goto a0
f:
	r = q
	goto l
a1:
	bf = 1
	goto a2
t:
	q = bf
	goto f
a3:
	r = 0
	goto l
aK:
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8987290, 193, 8845294)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bp = 0
	Fn15028(m, 3, 113, bp, bp)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = 0
	goto b
aL:
	bq = l0
	goto aM
aN:
	if l0 != 0 {
		goto bb
	}
	br = base.B2i32(l1 != 0)
bc:
	u = br
	goto k
bb:
	br = -1
	goto bc
aO:
	s = -1
	goto aP
e:
	u = t
	goto k
aQ:
	bt = 1
	goto aR
s:
	t = bt
	goto e
aS:
	u = 0
	goto k
}
func Fn15404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	var S, T, U, V, W int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x - y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z - A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B - C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D - E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = F - G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = H - I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = J - K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L - N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = O - P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Q - R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = S
	b = 120
	Fn15398(m, l0+b, l1+b, 23417184)
	a = m.M
	return
}
func Fn15559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, k, t, u, g, v, w, x, y, h, z, d, A, f, l int32
	var n, o, p, B, C, D, E, F, G, e, H, I, i, J, K, L int32
	var j, N, O, P, Q, q, R, S, c int32
	var r int64
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l0 != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988887, 150, 8718296)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 218, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 80
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if w == 0 {
		goto g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == d {
		e = d
		goto c
	}
	f = b + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8774738
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = r
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if o == l {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.T0[o].(func(*base.Module, int32, int32) int32)(m, D, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = d
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = G
c:
	if l1 == 0 {
		goto j
	}
	if uint32(l3) < uint32(e) {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	q = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, l1, b+8, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 == 0 {
		c = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	c = q
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8988887, 154, 8718296)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 188, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = h
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if p == 0 {
		e = d
		goto c
	}
	B = m.T0[p].(func(*base.Module, int32) int32)(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
	e = d
	goto c
j:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		c = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988887, 161, 8718296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 786690, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = i
	goto b
k:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8988887, 168, 8718296)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 155, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn15874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, I, h, o, J, K, L, x, N, y, O, z, A, B, P, b int32
	var Q, C, R, p, g, q, r, i, S, T, U, j, D, f, E, k int32
	var d, F, V, s, t, W, G, u, l, X, Y, Z, n, v, w, aa int32
	var ab, ac, ad, H, ae, e int32
	c = 0
	I = m.G0
	h = I - 48
	m.G0 = h
	o = Fn15830(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o == 0 {
		e = c
		goto b
	}
	if 18 <= uint32(l1) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		e = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.B2i32(O == 1) == 0 {
		e = c
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	A = o + l1<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == z {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	b = P
j:
	Q = base.B2i32(b <= 0)
	if b <= 0 {
		f = c
		goto e
	}
	if 10 <= uint32(b) {
		goto k
	}
	p = h
l:
	g = 0
	q = p
m:
	r = *(*int32)(unsafe.Add(a, uint32(A+4)))
	i = 0
	if r == i {
		j = i
		goto c
	}
	if g < 0 {
		j = i
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S <= g {
		j = i
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	j = U
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	D = g + 1
	if b != D {
		g = D
		q = q + 4
		goto m
	}
	f = p
e:
	if Q|f == 0 {
		e = c
		goto b
	}
	E = 1
	if 0 < b {
		goto n
	}
o:
	if f == h {
		e = E
		goto b
	}
	Fn15908(m, f, 8989130, 259)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = E
b:
	m.G0 = h + 48
	return e
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8989130, 37, 8723797)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 15, 524550, x, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = c
	goto b
i:
	b = -1
	goto j
k:
	C = Fn15810(m, b, 4, 8989130, 242)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C == 0 {
		f = c
		goto e
	}
	p = C
	goto l
n:
	k = f
	d = 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if V == 0 {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == s {
		v = s
		goto g
	}
	if t == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	G = W
r:
	if G <= d {
		v = s
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l = 0
	if u == l {
		n = l
		goto d
	}
	if d < 0 {
		n = l
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X <= d {
		n = l
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d<<2)))
	n = Z
d:
	v = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, v, l3, d, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	H = d + 1
	if b != H {
		k = k + 4
		d = H
		goto p
	}
	goto o
q:
	G = -1
	goto r
}
func Fn16277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, c, n, h, o, p, q, r, s, i, t, d, u, v, w int32
	var x, y, z, A, B, e, C, D, E, F, G, H, I, J, f, K int32
	var L, N, O, P, Q, R, S, g, T, U, V, W, X, Y, j, Z int32
	var k int32
	b = Fn16134(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch l1 - 21 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988950, 179, 8808971)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 33, 112, j, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	k = 0
i:
	return k
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	g = Fn14198(m, 23544424)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if g == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = Fn14099(m, U, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	f = Fn14198(m, 23544348)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = Fn14099(m, L, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = Fn16134(m, 21)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	e = Fn14198(m, 23543832)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Fn14099(m, D, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = Fn16134(m, 21)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	d = Fn14198(m, 23544172)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Fn14099(m, v, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn16134(m, 21)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	i = Fn14153(m, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	if i == 0 {
		goto b
	}
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	c = Fn14198(m, 23543396)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto b
	}
	h = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn14099(m, o, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		k = h
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14193(m, r, 23543396)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
}
func Fn16435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, g, u, v, w, b, x, y, h, z, i, j, A int32
	var B, d, C, D, E, k, l, F, G, e, H, I, J, n, K, L int32
	var N, f, O, P, Q, c, R, o, p, S, T, U, V, W int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8987127, 138, 8419271)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 3, 107, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v == -1 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8987127, 96, 8793049)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 3, 107, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R == 32 {
		goto l
	}
m:
	if c != 0 {
		goto e
	}
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 0 {
		goto h
	}
	goto g
a:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = Fn14458(m, l0, l0, o, U, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto e
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == -1 {
		goto p
	}
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j
	if j != 32 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if B&2 != 0 {
		goto c
	}
	d = 0
	C = Fn16434(m, l1, d, d, l2, d, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	c = d
	goto b
j:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto o
	}
	goto k
d:
	c = 1
	goto b
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if E&1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto q
	}
	n = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = Fn14458(m, b, b, b, K, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = Fn14458(m, f, f, f, O, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = n
		goto b
	}
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	goto c
q:
	l = 0
	F = Fn14466(m, b, b, b, k, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = l
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = Fn14466(m, e, e, e, H, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	c = l
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto m
n:
	S = Fn14465(m, l0, l0, o, p, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return S
}
func Fn16627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, b, w, g, c, x, e, h, y, z, A, d, i, B, C int32
	var D, n, E, F, G, H, o, p, I, j, J, K, q, L, N, O int32
	var P, Q, r, f, R, s, S, T, U, V, W, X, Y, t, Z, aa int32
	var u, ab, l int32
	_ = F
	k = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l2 == k {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = w
f:
	c = Fn16512(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	if c != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8980500, 115, 9040612)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 34, 524303, u, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = k
d:
	m.G0 = b + 16
	return l
e:
	g = -1
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10476
	goto h
i:
	if 0 < g {
		goto j
	}
k:
	l = c
	goto d
j:
	e = k
l:
	h = 0
	if l2 == h {
		d = h
		goto c
	}
	if e < 0 {
		d = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y <= e {
		d = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+e<<2)))
	d = A
c:
	i = Fn14198(m, 23553396)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto m
	}
	F = Fn16524(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 59
	p = Fn28014(m, H, o)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I == o {
		goto n
	}
	j = 0
o:
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = Fn16816(m, O, l1, b+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = Fn15920(m, r, j-r, 8980500, 134)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = Fn16138(m, f, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8980500, 138, 9040612)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn15028(m, 34, 119, 8560453, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, f, 8980500, 140)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	Fn16527(m, c, 10477)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	goto d
q:
	Fn15908(m, f, 8980500, 143)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = e + 1
	if g != t {
		e = t
		goto l
	}
	goto k
m:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8980500, 121, 9040612)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 34, 524301, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
n:
	j = p
	goto o
p:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8980500, 127, 9040612)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 34, 143, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, F, v, f, g, G, H, I, d, h, J, i, j, w, k int32
	var K, L, N, O, l, n, x, o, P, Q, R, S, p, q, y, r int32
	var T, U, V, W, s, t, z, u, X, Y, Z, A, aa, B, ab, ac int32
	var C, ad, b, c, ae, af, D, ag, ah int32
	e = Fn14198(m, 23557832)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	Fn15027(m, 8976592, 43, 8704873)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	C = 0
	Fn15028(m, 34, 524301, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	return 0
a:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn15027(m, 8976592, c, 8704873)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	D = 0
	Fn15028(m, 34, b, D, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn14193(m, e, 23557832)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return 0
	}
b:
	return 0
e:
	if l2 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = F
g:
	if 0 < v {
		goto h
	}
i:
	return e
f:
	v = -1
	goto g
h:
	f = 0
j:
	g = 0
	if l2 == g {
		d = g
		goto d
	}
	if f < 0 {
		d = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G <= f {
		d = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	d = I
d:
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = Fn28015(m, h, 8705114)
	a = m.M
	if J == 0 {
		goto k
	}
	O = Fn28015(m, h, 8705168)
	a = m.M
	if O == 0 {
		goto l
	}
	S = Fn28015(m, h, 8450107)
	a = m.M
	if S == 0 {
		goto m
	}
	W = Fn28015(m, h, 8450120)
	a = m.M
	if W != 0 {
		goto n
	}
	s = 524301
	t = 77
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		b = s
		c = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == 0 {
		b = s
		c = t
		goto a
	}
	X = Fn28022(m, u)
	a = m.M
	Y = Fn14148(m, z, u, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		b = s
		c = t
		goto a
	}
c:
	A = f + 1
	if l2 == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = aa
p:
	if A < B {
		f = A
		goto j
	}
	goto i
k:
	i = 524301
	j = 56
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		b = i
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		b = i
		c = j
		goto a
	}
	K = Fn28022(m, k)
	a = m.M
	L = Fn14148(m, w, k, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = i
		c = j
		goto a
	}
	goto c
l:
	l = 524301
	n = 63
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		b = l
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		b = l
		c = n
		goto a
	}
	P = Fn28022(m, o)
	a = m.M
	Q = Fn14148(m, x, o, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		b = l
		c = n
		goto a
	}
	goto c
m:
	p = 524301
	q = 70
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		b = p
		c = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		b = p
		c = q
		goto a
	}
	T = Fn28022(m, r)
	a = m.M
	U = Fn14148(m, y, r, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto c
	}
	b = p
	c = q
	goto a
n:
	b = 524550
	c = 81
	goto a
o:
	B = -1
	goto p
}
func Fn16728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, e, p, q, c, r, s, t, u, v int32
	var w, f, g, h, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, d int32
	_ = v
	i = m.G0
	b = i - 208
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	n = Fn14335(m, l1, 9338060, b - -64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 0 {
		goto h
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 0 {
		d = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	I = Fn14335(m, l1, 9298004, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = Fn16593(m, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto b
	}
	O = Fn14335(m, l1, 9356698, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto b
	}
	d = 1
e:
	m.G0 = b + 208
	return d
b:
	d = 0
	goto e
a:
	return 0
f:
	p = Fn16144(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn16137(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	s = Fn14335(m, l1, 9298832, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn16143(m, b+80, 128, u, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	f = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if c != 0 {
		goto k
	}
	g = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if c != 0 {
		goto m
	}
	h = 9357320
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 80
	x = Fn14335(m, l1, 9309751, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto b
	}
	goto g
i:
	f = 9260179
	goto j
k:
	g = 9260379
	goto l
m:
	h = c
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	A = Fn14335(m, l1, 9297013, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn16593(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto b
	}
	F = Fn14335(m, l1, 9356698, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto b
	}
	goto d
	goto d
}
func Fn16821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, y, c, z, k, A, l, n, e, f, B, C, D, b, o, E int32
	var g, F, G, H, p, I, J, K, L, N, O, P, Q, R, S, q int32
	var T, U, r, h, i, V, W, X, Y, Z, aa, s, ab, ac, t, ad int32
	var ae, u, v, af, w, x, ag, ah, d int32
	j = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	if l1 == j {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = z
i:
	if k == 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = A
l:
	if l <= 0 {
		d = 1
		goto b
	}
	n = l3 + 4
	e = j
m:
	f = 0
	if l1 == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= e {
		b = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+e<<2)))
	b = D
c:
	o = Fn16888(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn16144(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	G = Fn14335(m, l2, 8558373, c+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto e
	}
	d = 0
b:
	m.G0 = c + 48
	return d
f:
	ag = Fn14335(m, l2, x, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = base.B2i32(0 < ag)
	goto b
g:
	x = 9330217
	goto f
h:
	k = -1
	goto i
j:
	x = 9330197
	goto f
k:
	l = -1
	goto l
n:
	d = u
	goto b
a:
	return 0
e:
	if g == 0 {
		goto o
	}
	N = Fn16137(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	P = Fn14335(m, l2, 9338691, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if !(0 < P) {
		d = 0
		goto b
	}
p:
	if b == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = Fn16528(m, R)
	a = m.M
	q = S
r:
	if q != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	ad = Fn14335(m, l2, 9330181, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < ad {
		goto d
	}
	d = 0
	goto b
o:
	p = 0
	I = Fn14110(m, l2, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		d = p
		goto b
	}
	K = Fn14312(m, l2, 9339156)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		d = p
		goto b
	}
	goto p
d:
	u = 1
	v = e + u
	if l1 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = af
u:
	if v < w {
		e = v
		goto m
	}
	goto n
q:
	q = 0
	goto r
s:
	if b == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = Fn16528(m, T)
	a = m.M
	r = U
w:
	if r <= 0 {
		goto d
	}
	h = 0
	i = h
x:
	V = Fn16889(m, b, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn17034(m, l2, g, V, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		d = h
		goto b
	}
	Z = Fn14312(m, l2, 9356698)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = h
		goto b
	}
	s = i + 1
	if b == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = Fn16528(m, ab)
	a = m.M
	t = ac
z:
	if s < t {
		i = s
		goto x
	}
	goto d
v:
	r = 0
	goto w
y:
	t = 0
	goto z
t:
	w = -1
	goto u
}
func Fn17667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, b, n, o, p, q, E, d, r, h, s, e, t, f, g int32
	var u, v, w, i, x, y, j, k, z, A, B, C, F, G int32
	var c, H, I, J, K, L int64
	l = 0
	D = m.G0
	b = D + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = -1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	n = l1 + 96
	o = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	q = 128 - p
	if q != 0 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	Fn17666(m, l1, n, E)
	a = m.M
	if o&7 != 0 {
		goto e
	}
	d = l0
f:
	r = o + 7
	h = int32(uint32(r) >> 3)
	if h == 0 {
		goto a
	}
	s = h & 3
	if 32 <= uint32(r) {
		goto g
	}
	x = l
h:
	y = x << 3
	j = d + y
	k = l1 + y
	z = s
i:
	L = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = L
	A = 8
	B = z - 1
	if B != 0 {
		j = j + A
		k = k + A
		z = B
		goto i
	}
a:
	if l0 != d {
		goto j
	}
k:
	Fn15911(m, l1, 232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.G0 = b - -64
	return 1
c:
	base.MemoryFill(m, n+p, int32(0), q)
	goto d
e:
	d = b
	goto f
g:
	e = 0
	t = l
l:
	f = e + d
	g = l1 + e
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	u = 8
	I = *(*int64)(unsafe.Add(a, uint32(g+u)))
	*(*int64)(unsafe.Add(a, uint32(f+u))) = I
	v = 16
	J = *(*int64)(unsafe.Add(a, uint32(g+v)))
	*(*int64)(unsafe.Add(a, uint32(f+v))) = J
	w = 24
	K = *(*int64)(unsafe.Add(a, uint32(g+w)))
	*(*int64)(unsafe.Add(a, uint32(f+w))) = K
	i = t + 4
	if h&536870908 != i {
		e = e + 32
		t = i
		goto l
	}
	if s == 0 {
		goto a
	}
	x = i
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if C != 0 {
		goto m
	}
n:
	Fn15911(m, d, 64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, d, C)
	goto n
b:
	return 0
}
func Fn17725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, N, b, O, i, j, r, s, c, P, k, d, t, u, v, w int32
	var e, l, f, x, g, h, y, z, A, n, B, C, D, E, F, o int32
	var G, H, I, p, J, K, L int32
	q = 0
	N = m.G0
	b = N - 16
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = O
	j = q
a:
	if uint32(i) < 10 {
		L = q
		goto b
	}
	r = 10
	s = i - r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + r
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = 524288
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 1048575
	v = t & u
	w = d - v
	e = 31
	l = w >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = -1
	x = l ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	g = l0 + j
	h = 8904705
	*(*int32)(unsafe.Add(a, uint32(g))) = x&w | l&(h-v)
	y = 12
	z = k<<(uint(y)%32)&1044480 | int32(uint32(t)>>20)
	A = d - z
	n = A >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	B = n ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = 4
	*(*int32)(unsafe.Add(a, uint32(g+C))) = B&A | n&(h-z)
	D = 8
	E = int32(uint32(k)>>(uint(D)%32)) & u
	F = d - E
	o = F >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	G = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g+D))) = G&F | o&(h-E)
	H = P<<(uint(C)%32) | int32(uint32(k)>>28)
	I = d - H
	p = I >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	J = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g+y))) = J&I | p&(h-H)
	K = j + 16
	if K != 1024 {
		i = s
		j = K
		goto a
	}
	L = 1
b:
	return L
}
func Fn18636(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T int32
	var U, c, e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 60, 8985757, 132)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
c:
	return 0
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn15555(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = Fn17145(m, j, k, b+16, b+20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = Fn17145(m, o, p, b+24, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = Fn17145(m, s, t, b+32, b+36)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = Fn17145(m, w, x, b+40, b+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
		B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
		U = *(*int64)(unsafe.Add(a, uint32(l0)+52))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
		return b
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15554(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15910(m, G, H, 8985757, 158)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15910(m, J, K, 8985757, 159)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, N, O, 8985757, 160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15910(m, Q, R, 8985757, 161)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	e = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
	Fn15908(m, b, 8985757, 148)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, p, d, q, e, r, s, t, u, v, w, x, y, z, A, g int32
	var B, C, b, D, E, F, G, f, H, I, J, j, K, k, L, N int32
	var l, O, P, Q, R, S, n, T, U, V, W, h, X, Y, Z, o int32
	var aa, c int32
	i = 0
	p = m.G0
	d = p - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 1 {
		goto e
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8981671, 788, 8790569)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 125, o, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = d + 144
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(s) < uint32(t) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x != l4 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+44))
	C = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b = Fn14850(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = Fn14840(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	f = 0
	H = Fn14845(m, b, l3, l4, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
c:
	Fn14824(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14824(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = j
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	c = 1
	goto b
g:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8981671, 734, 8631598)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15028(m, 57, 142, 8712320, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = i
		goto b
	}
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8981671, 738, 8631598)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15028(m, 57, 158, 8410303, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = i
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = Fn14891(m, L, N, 4, d, 133, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		h = f
		goto d
	}
	if l4 != l {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = Fn18757(m, l0, l1, n, b, n, T, l3, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		h = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	h = 1
d:
	Fn14824(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = h
	goto b
j:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8981671, 749, 8631598)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15028(m, 57, 158, 8409598, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14824(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn18957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, A, b, u, v, f, e, c, g, h, l, n, o, B, C, D int32
	var E, w, F, x, G, t, H, I, J, p, q, r, i, j, k, y int32
	var z, K, L, s int32
	d = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	if l0 == d {
		s = d
		goto d
	}
	if l1&1 == 0 {
		s = d
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto f
	}
	f = 0
	e = l2
	c = v
	g = d
	h = d
	l = d
	n = d
	o = d
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch B - 99 {
	case 0:
		goto h
	default:
		p = f
		q = g
		r = h
		i = l
		j = n
		k = o
	case 13:
		goto i
	}
a:
	y = e + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		f = p
		e = y
		c = z
		g = q
		h = r
		l = i
		n = j
		o = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
f:
	K = Fn18942(m, l0, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	s = K
d:
	m.G0 = b + 32
	return s
c:
	p = f
	q = g
	r = h
	i = l
	j = n
	k = o
	goto a
e:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn15027(m, 8965821, t, 8611172)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = 0
	goto d
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D != 114 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch E - 105 {
	case 0:
		goto j
	default:
		p = f
		q = g
		r = h
		i = l
		j = n
		k = o
		goto a
	case 6:
		goto k
	}
h:
	C = Fn28015(m, 8608071, c+1)
	a = m.M
	if C != 0 {
		goto c
	}
	if f == 0 {
		p = e
		q = g
		r = h
		i = e
		j = n
		k = o
		goto a
	}
	t = 111
	goto e
k:
	G = Fn28015(m, 8549723, c+3)
	a = m.M
	if G != 0 {
		goto c
	}
	if g == 0 {
		p = f
		q = e
		r = h
		i = l
		j = n
		k = e
		goto a
	}
	t = 141
	goto e
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if w != 118 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = F
m:
	if x != 0 {
		goto c
	}
	if h == 0 {
		p = f
		q = g
		r = e
		i = l
		j = e
		k = o
		goto a
	}
	t = 130
	goto e
l:
	x = 118 - w
	goto m
b:
	return 0
}
func Fn19306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, l, o, p, j, g, d, e, h, y, z, A, B, C, D int32
	var E, q, F, G, H, i, b, c, r, s, I, J, t, K, L, N int32
	var u, n, v, O, P, Q, R, S, w, f int32
	k = 0
	x = m.G0
	l = x - 16
	m.G0 = l
	if l0 == k {
		f = k
		goto a
	}
	o = 1
	if l1 == 0 {
		f = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		f = o
		goto a
	}
	j = l1
	g = p
	d = 0
	e = k
	h = k
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch y - 110 {
	case 0:
		goto g
	default:
		i = d
		b = e
		c = h
	case 5:
		goto h
	}
b:
	r = j + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		j = r
		g = s
		d = i
		e = b
		h = c
		goto f
	}
	if b == 0 {
		goto d
	}
	I = Fn15979(m, b, l0+20)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I != 0 {
		goto d
	}
	f = 0
a:
	m.G0 = l + 16
	return f
e:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	Fn15027(m, 8967764, q, 8612294)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	Fn15028(m, 57, 252, 8909657, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	f = 0
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if A != 105 {
		i = d
		b = e
		c = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if B != 103 {
		i = d
		b = e
		c = h
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if C != 110 {
		i = d
		b = e
		c = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D != 97 {
		i = d
		b = e
		c = h
		goto b
	}
	E = Fn28015(m, 8804439, g+5)
	a = m.M
	if E != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if d == 0 {
		i = j
		b = e
		c = j
		goto b
	}
	q = 368
	goto e
g:
	z = Fn28015(m, 8809671, g+1)
	a = m.M
	if z != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if e == 0 {
		i = d
		b = j
		c = h
		goto b
	}
	q = 328
	goto e
c:
	return 0
d:
	t = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K != 32768 {
		f = t
		goto a
	}
	if c == 0 {
		f = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn15908(m, L, 8985062, 952)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = 0
	u = 0
	n = l0 + 344
	v = l0 + 348
	O = Fn15993(m, c, n, u, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O == 0 {
		f = u
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if Q != 0 {
		f = 1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn15908(m, R, 8985062, 960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	f = w
	goto a
}
func Fn19930(m *base.Module, l0 int64) int32 {
	a := m.M
	var h, o, p, q, d, r, i, s, t, u, b, v, w, x, y, z int32
	var e, A, B, C, f, D, E, F, G, c, g, H int32
	var j, k, l, n int64
	_ = B
	h = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < h {
		goto e
	}
	if uint64(l0-2147483392) < 18446744071562068225 {
		c = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[146]))
	if q != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[150]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, base.I32_wrap_i64(l0))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
b:
	g = c
d:
	H = m.G0
	m.G0 = H + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = base.I32_wrap_i64(l0)
	r = *(*int32)(unsafe.Add(a, _consts[147]))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(t) < uint32(d) {
		goto g
	}
h:
	j = *(*int64)(unsafe.Add(a, _consts[149]))
	if j <= 0 {
		goto c
	}
	k = base.I64_extend_i32_s(i)
	l = int64(*(*uint32)(unsafe.Add(a, _consts[151])))
	if j-k <= l {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[153]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	e = x + z
	*(*int32)(unsafe.Add(a, _consts[151])) = e
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(A) < uint32(e) {
		goto j
	}
k:
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	f = C + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = f
	D = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(f) <= uint32(D) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = f
	g = b
	goto d
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[148])) = d
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[152])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[157]))
	if n == 0 {
		goto c
	}
	if l < n-k {
		goto c
	}
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[154])) = e
	goto k
l:
	g = b
	goto d
}
func Fn19932(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var i, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var f, D, g, E, c, F, G, H, j, I, d, J, K, L, N, O int32
	var P, h, Q, R, S, T, e, b, U int32
	var k, V, l, n int64
	_, _, _ = w, y, O
	i = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < i {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	if 2147483391 < uint64(l1) {
		e = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = base.I32_wrap_i64(l1)
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	c = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == c {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[146]))
	if G != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[158]))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
c:
	b = e
b:
	U = m.G0
	m.G0 = U + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = Fn19930(m, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[146]))
	if s != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[159]))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[153]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 25704416
	x = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = x - u
	y = 25704452
	z = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = z - 1
	goto k
h:
	b = l0
	goto b
i:
	H = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(H) < uint32(g) {
		goto l
	}
m:
	j = c - f
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[151])))
	V = *(*int64)(unsafe.Add(a, _consts[149]))
	l = base.I64_extend_i32_u(j)
	if k < V-l {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, _consts[157]))
	if n <= 0 {
		goto d
	}
	if n-l <= k {
		e = 0
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[158]))
	d = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[153]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25704416
	P = *(*int32)(unsafe.Add(a, _consts[151]))
	h = P + (L - f)
	*(*int32)(unsafe.Add(a, _consts[151])) = h
	Q = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(h) <= uint32(Q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = h
	b = d
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[148])) = g
	goto m
n:
	b = d
	goto b
}
func Fn20092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, b, c, i, j, r, s, t, k, u, l, v, w, x, y int32
	var z, h, A, B, f, C, D, E, F, n, o, G, p, q, H, I int32
	var d int32
	g = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	i = 8467979
d:
	j = 21
	Fn19918(m, j, i, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 95345
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = j
b:
	m.G0 = b - -64
	return d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if t != 1 {
		goto f
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(z) <= uint32(l1) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = B + l1*40
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if C&144 == 0 {
		goto h
	}
i:
	Fn20049(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = F
j:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = o
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(G)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if p == o {
		d = g
		goto b
	}
	if 30 < uint32(l1) {
		goto k
	}
	q = int32(1) << (uint(l1) % 32)
l:
	if p&q == 0 {
		d = g
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	I = H&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(I)
	d = g
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	i = 8467934
	goto d
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 95349
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8796958
	k = 21
	Fn19918(m, k, 9006668, e+-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 21
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	Fn19992(m, c, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn19918(m, 21, 9006949, e+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 95353
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8796958
	Fn19918(m, 21, 9006668, e+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = k
	goto b
g:
	h = 25
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	Fn19992(m, c, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = h
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if D == 0 {
		n = c
		goto j
	}
	goto i
k:
	q = -2147483648
	goto l
}
func Fn20117(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, n, x, i, y int64
	var o, b, g, z, A, B, C, r, D, s, E, t, u, h, F, v int32
	var d, G, H, I, J, K, L, N, j, w, e, c, O, P, Q, R int32
	var k, S, T, U, p, l, V, f int32
	q = int64(*(*int32)(unsafe.Add(a, uint32(l0)+112)))
	if q == 0 {
		goto g
	}
	n = q << 1
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+140)))
	if x < n {
		goto i
	}
	i = n * 20
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(I) <= uint32(d) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(J) <= uint32(d) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(K) {
		goto c
	}
	y = int64(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	if uint64(i) <= uint64(y) {
		e = b
		c = d
		goto e
	}
c:
	L = Fn19944(m, b, d, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = L
l:
	if j == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		k = j
		goto d
	}
	e = w
	c = j
e:
	O = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(O) <= uint32(c) {
		k = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(P) <= uint32(c) {
		p = c
		l = 128
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(c) < uint32(Q) {
		k = c
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+310)))
	p = c
	l = R
f:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	V = base.I32_div_u_s(l, int32(20))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = V
	f = 0
a:
	return f
g:
	n = 51
	goto h
i:
	g = 7
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if z != 0 {
		f = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if A != 0 {
		f = g
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < C {
		goto n
	}
o:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(r)
	D = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = D + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if s == r {
		f = g
		goto a
	}
	Fn19984(m, s, 8397351, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 7
	u = *(*int32)(unsafe.Add(a, uint32(t)+168))
	if u == 0 {
		f = g
		goto a
	}
	h = u
p:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	F = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F + 1
	v = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if v != 0 {
		h = v
		goto p
	}
	f = g
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto o
b:
	return 0
d:
	S = *(*int32)(unsafe.Add(a, _consts[153]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = k
	l = T
	goto f
j:
	G = Fn19943(m, b, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	j = G
	goto l
k:
	if 129 <= uint64(i) {
		goto c
	}
	e = b
	c = d
	goto e
m:
	return 7
}
func Fn20263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, d, i, j, k, l, n, o, p, q, f, r, s, t int32
	var u, v, w, x, y, g, z, c int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(i)
	if 10 <= uint32(l1) {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	t = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(t)
	switch l1 - 2 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14093
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14095
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75306
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	g = 11
	Fn19918(m, g, 9006668, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(k)
	switch l1 - 10 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14093
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14094
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75282
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	f = 11
	Fn19918(m, f, 9006668, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14093
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14094
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+26))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = p
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14058
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14059
	l = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+30))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = n
	c = e
	goto a
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14096
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14097
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+30))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = x
	c = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 14093
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 14095
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+26))
	*(*int32)(unsafe.Add(a, uint32(l0)+14)) = v
	c = e
	goto a
}
func Fn20275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, c, j, k, w, x, l, y, n, z, A, B, o, f, p, C int32
	var q, D, b, r, E, d, F, G, H, I, s, J, g, t, K, e int32
	var L, N, O, P, h, u, Q, i int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if 2 <= uint32(l1) {
		goto d
	}
	f = 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(p)+220))
	q = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, f, c+12, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		i = q
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = (l1 + (f ^ -1)) * 5
	if r < 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = I + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(J)
	if l3 != 0 {
		goto g
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if K&32 != 0 {
		goto i
	}
	Fn19977(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 250 < uint32((P-6)&255) {
		i = 0
		goto b
	}
	h = 74371
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	u = 11
	Fn19918(m, u, 9006668, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = u
b:
	m.G0 = c + 16
	return i
d:
	j = 2
	k = l1 - j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = base.I32_div_u_s(w, int32(5))
	l = 1
	y = base.I32_rem_u_s(k, x+l)
	n = k - y
	z = *(*int32)(unsafe.Add(a, _consts[160]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = base.I32_div_u_s(z, A)
	if n+l == B {
		goto k
	}
	o = j
l:
	f = o + n
	goto e
k:
	o = 3
	goto l
a:
	return 0
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if E&32 != 0 {
		goto m
	}
	Fn19977(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 74363
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G - 1
	h = 74363
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(s)+1))
	t = 8
	*(*int32)(unsafe.Add(a, uint32(l3))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(g, t)
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = N - 1
	goto j
}
func Fn20303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, f, h, i, j, k, l, c, d, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	var e, F, G, H, I, J int64
	_, _ = y, A
	g = m.G0
	b = g - 80
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 8
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[j].(func(*base.Module, int32))(m, b+52)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(o) <= uint32(c) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
a:
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.G0 = b + 80
	return E
b:
	return 0
c:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	if u != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, _consts[159]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if s == 0 {
		goto c
	}
	Fn19923(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto a
f:
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = B - 1
	goto g
}
func Fn20364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, I, J, t, e, i, j, K, u, v, c, f, L, N, O, P int32
	var Q, R, w, S, T, U, V, W, X, k, x, y, z, Y, g, l int32
	var A, p, q, B, C, D, r, E, s, d, h, Z, aa, ab, ac, ad int32
	var ae, F, af, ag, ah, ai, aj, ak, n, al, G, b, H, am int32
	o = 0
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < o {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e = t - l3
	if e <= 0 {
		goto i
	}
	if l4 <= e {
		goto j
	}
	z = Fn20364(m, l0, l1+e, l2, t, l4-e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if z != 0 {
		b = z
		goto a
	}
	g = e
k:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g == l {
		s = l
		goto c
	}
	p = l1
	q = A + l3
	B = g
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto m
	}
	s = C - D
c:
	if s == 0 {
		b = l
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if Z&4 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aa) < uint32(ab) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if ac == 0 {
		G = A
		goto n
	}
	ad = Fn20013(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	n = ad
e:
	if n != 0 {
		b = n
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = al
n:
	if g != 0 {
		goto o
	}
p:
	b = 0
a:
	H = b
q:
	am = m.G0
	m.G0 = am + 32
	return H
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l4 <= 0 {
		b = o
		goto a
	}
	i = l1
	j = l4
r:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		goto s
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if L&4 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(N) < uint32(O) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if P == 0 {
		goto t
	}
	Q = Fn20013(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = Q
g:
	if k != 0 {
		b = k
		goto a
	}
t:
	x = 0
	if j == x {
		b = x
		goto a
	}
	y = 0
	base.MemoryFill(m, i, y, j)
	H = y
	goto q
s:
	u = 1
	v = j - u
	if v != 0 {
		i = i + u
		j = v
		goto r
	}
	b = o
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if w != 0 {
		b = w
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+156))
	T = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if uint32(T) < uint32(S) {
		goto u
	}
	W = Fn20015(m, c)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		k = W
		goto g
	}
b:
	return 0
u:
	U = Fn20014(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	k = U
	goto g
j:
	g = l4
	goto k
m:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto l
	}
	s = l
	goto c
d:
	F = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if F != 0 {
		b = F
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+156))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if uint32(ag) < uint32(af) {
		goto v
	}
	aj = Fn20015(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	n = aj
	goto e
v:
	ah = Fn20014(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	n = ah
	goto e
o:
	base.MemoryCopy(m, l1, l3+G, g)
	goto p
}
func Fn20379(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, ab, b, g, n, x, y, z, A, o, B, e, C, c, p, h int32
	var q, r, D, E, F, G, H, I, J, K, L, N, O, P, i, s int32
	var t, Q, f, R, d, u, j, v, w, S, T, U, V, ac, k, W int32
	var X, Y, Z, aa int64
	l = 0
	ab = m.G0
	b = ab - 176
	m.G0 = b
	base.MemoryFill(m, b, l, int32(160))
	if l0 != 0 {
		goto b
	}
	P = l
c:
	i = P
	s = 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if t == 0 {
		k = i
		goto a
	}
	if i == 0 {
		goto e
	}
	Q = t
	f = i
	R = b + 160
f:
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	u = Q
	v = R
	d = u
	j = v
g:
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	if Z <= aa {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != 0 {
		u = T
		v = d
		d = u
		j = v
		goto g
	}
	U = f
	V = d
i:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	ac = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k = ac
a:
	W = s + 1
	if W != 40 {
		i = k
		s = W
		goto d
	}
	m.G0 = b + 176
	return k
b:
	g = l0
	n = l
j:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	if n == y {
		goto k
	}
	z = g
	A = n
	o = 0
l:
	B = z
	e = A
	C = b + 160
m:
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	p = B
	q = C
	c = p
	h = q
n:
	Y = *(*int64)(unsafe.Add(a, uint32(c)))
	if X <= Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		p = E
		q = c
		c = p
		h = q
		goto n
	}
	F = e
	G = c
p:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	H = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b+o<<2))) = 0
	I = o + 1
	J = b + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		z = H
		A = K
		o = I
		goto l
	}
	L = H
	N = J
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		g = x
		n = O
		goto j
	}
	P = O
	goto c
k:
	L = g
	N = b
	goto q
o:
	if X < Y {
		goto r
	}
	r = h
s:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		B = c
		e = D
		C = r
		goto m
	}
	F = c
	G = r
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	r = e
	goto s
e:
	k = t
	goto a
h:
	if Z < aa {
		goto t
	}
	w = j
u:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		Q = d
		f = S
		R = w
		goto f
	}
	U = d
	V = w
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	w = f
	goto u
}
func Fn20503(m *base.Module, l0 int32) {
	a := m.M
	var g, b, k, l, n, c, o, p, q, r, s, t, u, v, w, x int32
	var y, h, z, A, B, C, D, d, E, F, G, H, I, J, K, L int32
	var i, e, P, j, f, N, Q, R, O int32
	g = 0
	if l0 == g {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 2 {
		goto a
	}
	k = b - 1
	l = 3
	n = k & l
	if uint32(l) <= uint32(b-2) {
		goto b
	}
	C = g
	D = b
c:
	d = D*48 + l0 - 76
	E = C
	F = n
d:
	G = 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(H)
	I = E | H
	J = F - 1
	if J != 0 {
		d = d - G
		E = I
		F = J
		goto d
	}
	K = I
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(L)
	if K&16 == L {
		goto a
	}
	i = b*48 + l0 - 28
	e = b - 2
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P&16 == 0 {
		goto g
	}
	j = e
h:
	f = j*48 + l0 + 20
	N = j + 1
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	R = Q | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	O = N - 1
	if 0 < O {
		f = f - 48
		N = O
		goto i
	}
a:
	return
b:
	c = b*48 + l0 - 220
	o = g
	p = b
	q = k & -4
j:
	r = 192
	s = c + 144
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(t)
	u = c + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = c + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(v)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	h = y | (x | (v | (o | t)))
	z = 4
	A = p - z
	B = q - z
	if B != 0 {
		c = c - r
		o = h
		p = A
		q = B
		goto j
	}
	if n == 0 {
		K = h
		goto e
	}
	C = h
	D = A
	goto c
g:
	if 3 <= e+2 {
		i = i - 48
		e = e - 1
		goto f
	}
	j = -1
	goto h
}
func Fn20959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, u, v, w, x, d, y, z, A, b, i, B, C, p, e, D int32
	var E, F, G, g, j, H, I, q, J, K, r, L, N, O int32
	var P, Q, R, f, s, S, t int64
	var k, T, U, c, l, h, n float64
	_, _ = G, N
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(o)+16)))
	if 0 <= u {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = x
j:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = Fn20107(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch z - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = Fn19988(m, L, 8608799, -1, r, -1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	return
i:
	v = Fn20083(m, l0, 16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = v
		goto j
	}
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	t = S + 1
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	if s != t {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = Fn20059(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if q != 0 {
		goto d
	}
	Fn20064(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
c:
	if f <= 0 {
		goto b
	}
	s = f
	goto e
l:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if j&8 != 0 {
		goto m
	}
	if j&36 != 0 {
		goto n
	}
	if j&18 == 0 {
		goto o
	}
	U = Fn19936(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = U
f:
	if base.F64_lt(c, float64(-9.223372036854775e+18)) != 0 {
		h = c
		n = float64(-9.223372036854776e+18)
		goto g
	}
	if base.F64_gt(c, float64(9.223372036854775e+18)) == 0 {
		l = c
		goto h
	}
	h = c
	n = float64(9.223372036854776e+18)
g:
	if base.F64_ne(h, n) != 0 {
		goto b
	}
	f = base.I64_trunc_sat_f64_s(h)
	goto c
k:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if i&36 != 0 {
		goto p
	}
	if i&8 != 0 {
		goto q
	}
	if i&18 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto b
	}
	C = m.G0
	p = 16
	e = C - p
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	G = Fn20109(m, D, e+8, E, F)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + p
	f = Q
	goto c
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	f = P
	goto c
q:
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto b
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		s = 9223372036854775807
		goto e
	}
	f = base.I64_trunc_sat_f64_s(k)
	goto c
h:
	h = l
	n = base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(l))
	goto g
m:
	T = *(*float64)(unsafe.Add(a, uint32(g)))
	c = T
	goto f
n:
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	c = base.F64_convert_i64_s(R)
	goto f
o:
	l = float64(0)
	goto h
}
func Fn21176(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var d, k, x, U, e, y, V int64
	var aC, l, W, X, z, aD, Y, aE, aF, aG, A, aH, aI, Z, aa, b int32
	var ab, aJ, aK, aL, n, o, B, r, aM, C, D, aN, aO, ac, ad, h int32
	var E, s, ae, aP, af, ag, aQ, aR, aS, ah, t, ai, aj, F, G, ak int32
	var aT, H, al, I, f, aU, aV, aW, aX, aY, aZ, a0, a1, am, J, a2 int32
	var an, a3, c, ao, i, a4, a5, a6, p, q, K, u, a7, L, N, a8 int32
	var a9, ap, aq, j, O, v, ar, ba, as, at, bb, bc, bd, au, w, av int32
	var aw, P, Q, ax, be, R, ay, S, g, bf, bg, bh, bi, bj, bk, bl int32
	var bm, az, T, bn, aA, bo, bp, bq, aB, br int32
	d = l1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aC == 0 {
		goto e
	}
f:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = l + W + 26
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(X) <= uint32(z) {
		goto g
	}
	if z != 0 {
		goto h
	}
	Y = 64
i:
	k = base.I64_extend_i32_s(Y)
j:
	if uint64(k) < uint64(base.I64_extend_i32_u(X)) {
		k = k << 1
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	aF = Fn19928(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto a
	}
	A = Fn19932(m, aE, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	*(*uint32)(unsafe.Add(a, uint32(l3)+8)) = uint32(k)
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = A
	aa = aI
k:
	b = Z + aa
	if uint64(d) <= 127 {
		goto l
	}
	if uint64(d) <= 16383 {
		goto m
	}
	if uint64(d) <= 72057594037927935 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	I = base.I32_wrap_i64(d)
	f = 128
	aU = int32(uint32(I)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aU)
	aV = int32(uint32(I)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aV)
	aW = int32(uint32(I)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aW)
	aX = base.I32_wrap_i64(int64(uint64(d)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aX)
	aY = base.I32_wrap_i64(int64(uint64(d)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aY)
	aZ = base.I32_wrap_i64(int64(uint64(d)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aZ)
	a0 = base.I32_wrap_i64(int64(uint64(d)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a0)
	a1 = base.I32_wrap_i64(int64(uint64(d)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	am = 9
o:
	J = am
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = J + a2
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = an
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = a3 + an
	ao = 1
	i = l << (uint(ao) % 32)
	if uint32(i) <= 127 {
		goto p
	}
	if uint32(i) <= 16383 {
		goto q
	}
	e = base.I64_extend_i32_s(i)
	if uint64(e) <= 72057594037927935 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	S = base.I32_wrap_i64(e)
	g = 128
	bf = int32(uint32(S)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bf)
	bg = int32(uint32(S)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bg)
	bh = int32(uint32(S)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bh)
	bi = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bi)
	bj = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bj)
	bk = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bk)
	bl = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bl)
	bm = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	az = 9
s:
	T = az
d:
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aA = bn + T
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aA
	if l != 0 {
		goto t
	}
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aB = bq + l
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aB
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(br+aB))) = 0
	goto f
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = aD
	aa = W
	goto k
h:
	Y = z
	goto i
b:
	return
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	J = 1
	goto c
m:
	ab = base.I32_wrap_i64(d)
	aJ = ab & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aJ)
	aK = int32(uint32(ab)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	J = 2
	goto c
n:
	aL = m.G0
	n = aL - 16
	x = d
	o = 1
	B = n + 3
	r = 0
v:
	aM = base.I32_wrap_i64(x) | 128
	*(*uint8)(unsafe.Add(a, uint32(r+(n+6)))) = uint8(aM)
	C = 1
	D = r + C
	U = int64(uint64(x) >> 7)
	if U != 0 {
		x = U
		o = o + C
		B = B + C
		r = D
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	aO = aN & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(aO)
	ac = o & 3
	ad = 0
	if 4 <= uint32(o) {
		goto w
	}
	ai = r
	aj = ad
x:
	F = b + aj
	G = n + 6 + ai
	ak = ac
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aT)
	H = 1
	al = ak - H
	if al != 0 {
		F = F + H
		G = G - H
		ak = al
		goto y
	}
z:
	am = D
	goto o
w:
	h = B
	E = ad
A:
	s = b + E
	ae = 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h+ae))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aP)
	af = 1
	ag = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+ag))))
	*(*uint8)(unsafe.Add(a, uint32(s+af))) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+af))))
	*(*uint8)(unsafe.Add(a, uint32(s+ag))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(s+ae))) = uint8(aS)
	ah = 4
	t = E + ah
	if o&-4 != t {
		h = h - ah
		E = t
		goto A
	}
	if ac == 0 {
		goto z
	}
	ai = t ^ -1 + D
	aj = t
	goto x
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	T = ao
	goto d
q:
	a4 = i & 126
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(a4)
	a5 = int32(uint32(i)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a5)
	T = 2
	goto d
r:
	a6 = m.G0
	p = a6 - 16
	y = e
	q = 1
	K = p + 3
	u = 0
B:
	a7 = base.I32_wrap_i64(y) | 128
	*(*uint8)(unsafe.Add(a, uint32(u+(p+6)))) = uint8(a7)
	L = 1
	N = u + L
	V = int64(uint64(y) >> 7)
	if V != 0 {
		y = V
		q = q + L
		K = K + L
		u = N
		goto B
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	a9 = a8 & 127
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(a9)
	ap = q & 3
	aq = 0
	if 4 <= uint32(q) {
		goto C
	}
	av = u
	aw = aq
D:
	P = c + aw
	Q = p + 6 + av
	ax = ap
E:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(be)
	R = 1
	ay = ax - R
	if ay != 0 {
		P = P + R
		Q = Q - R
		ax = ay
		goto E
	}
F:
	az = N
	goto s
C:
	j = K
	O = aq
G:
	v = c + O
	ar = 3
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j+ar))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ba)
	as = 1
	at = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j+at))))
	*(*uint8)(unsafe.Add(a, uint32(v+as))) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j+as))))
	*(*uint8)(unsafe.Add(a, uint32(v+at))) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(v+ar))) = uint8(bd)
	au = 4
	w = O + au
	if q&-4 != w {
		j = j - au
		O = w
		goto G
	}
	if ap == 0 {
		goto F
	}
	av = w ^ -1 + N
	aw = w
	goto D
t:
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, bo+aA, bp, l)
	goto u
}
func Fn21267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, h, q, A, n, c, b, i, j, k, B, C, d, r, s, t int32
	var u, v, e, f, g, w, D, E, o, x, F, l, G, y, H, I int32
	var z float64
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= p {
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4696837146684686336
		l = h
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = -1
		c = A
		b = p
		i = n
		j = n
		k = n
		for {
			B = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
			if B == 0 {
				e = i
				f = j
				g = k
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				if C != 0 {
					e = i
					f = j
					g = k
				} else {
					d = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
					if d == 32 {
						r = b
					} else {
						r = j
					}
					if d == 4 {
						s = b
					} else {
						s = r
					}
					if d == 8 {
						t = b
					} else {
						t = i
					}
					if d == 16 {
						u = b
					} else {
						u = t
					}
					if d == 2 {
						v = b
					} else {
						v = k
					}
					e = u
					f = s
					g = v
				}
			}
			w = b + 1
			if q != w {
				c = c + 12
				b = w
				i = e
				j = f
				k = g
				continue
			}
			break
			break
		}
		if 0 <= g {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4636737291354636288
			D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(D+g<<3))) = 1
			l = h | 256
		} else {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4696837146684686336
			if f < 0 {
				o = h
				z = float64(500000)
				x = 1
			} else {
				*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4692333547057315840
				E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(E+f<<3))) = 1
				o = h | 512
				z = float64(250000)
				x = 2
			}
			if e < 0 {
				l = o
			} else {
				*(*float64)(unsafe.Add(a, uint32(l1)+40)) = z
				F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(F+e<<3))) = x
				l = o | 1024
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 1 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		H = *(*int32)(unsafe.Add(a, uint32(y)))
		if H != 0 {
		} else {
			I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
			if I != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	return 0
}
func Fn21327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, v, l, e, f, g, h, i, w, x, y, b, c, d, p, q int32
	var z, r, j, A, n, B, s, C, t, D, E, F, u, G, H, k int32
	var I, J, K, L, N, O int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = -1
	e = 0
	f = v
	g = l
	h = l
	i = l
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if w != 2 {
		b = g
		c = h
		d = i
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch y {
	case 0:
		goto g
	default:
		b = g
		c = h
		d = i
	case 10:
		goto h
	case 11:
		goto i
	}
b:
	p = e + 1
	if o != p {
		e = p
		f = f + 12
		g = b
		h = c
		i = d
		goto e
	}
	q = 0
	if q <= d {
		goto j
	}
	n = q
k:
	if 0 <= c {
		goto l
	}
	t = n
m:
	if b < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(D+b<<3))) = t + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E | 4
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch F - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = O | 2
	return 0
f:
	return 19
i:
	b = e
	c = h
	d = i
	goto b
h:
	b = g
	c = h
	d = e
	goto b
g:
	b = g
	c = e
	d = i
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = z + d<<3
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A | j
	n = j
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = n + 1
	*(*int32)(unsafe.Add(a, uint32(B+c<<3))) = s
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C | 2
	t = s
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = N | 8
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if K != 1 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if L != 0 {
		goto a
	}
	goto d
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if H == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn21405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, i, b, A, p, B, C, D, E, c, F, q, G, H, I, J int32
	var K, d, e, L, r, N, O, f, P, Q, j, R, S, l, s, t int32
	var g, h, n, T, u, v, w, x, U, V, W, X, y, o, k, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _ = W, ac
	z = m.G0
	i = z - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if A&8 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D <= 0 {
		goto c
	}
	Fn21519(m, l1, l0, 8400775, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if b != 0 {
		goto k
	}
l:
	m.G0 = i + 16
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if B <= 0 {
		goto c
	}
	goto j
a:
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c != -1 {
		goto m
	}
n:
	Fn21754(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[ae].(func(*base.Module, int32))(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
m:
	if l1 == 0 {
		d = c
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if F&8 == 0 {
		d = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if q != 0 {
		goto o
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I <= 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	Fn21519(m, l1, l0, 8953060, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = K
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	r = e + L<<2 + 216
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == d {
		goto q
	}
	f = d
r:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	Q = m.G0
	j = Q - 16
	m.G0 = j
	if f == -1 {
		goto b
	}
	if e == 0 {
		goto f
	}
	if base.B2i32(P&4 == 0) == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+264))
	if R == 0 {
		goto g
	}
	Fn21720(m, l1, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = j + 8
	s = 0
	t = 16386
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(s)
	if l1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		goto e
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	if h == 0 {
		goto s
	}
	n = h << 1
t:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(n+(g+84)))))
	if t == T {
		goto e
	}
	u = n - 2
	if u != 0 {
		n = u
		goto t
	}
	if 14 < uint32(h) {
		goto e
	}
	v = h
u:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(g+v<<(uint(w)%32))+86)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	x = h + w
	*(*uint16)(unsafe.Add(a, uint32(g)+84)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(x)
e:
	U = *(*int32)(unsafe.Add(a, uint32(e)+268))
	V = *(*int32)(unsafe.Add(a, uint32(e)+264))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, U, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = j + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if o == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y != 764702 {
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(Z) < uint32(o) {
		goto b
	}
	aa = o - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(aa)
b:
	m.G0 = j + 16
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if G <= 0 {
		d = c
		goto d
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = O
	goto r
h:
	ac = Fn12030(m, f)
	a = m.M
	goto b
g:
	Fn21720(m, l1, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
f:
	if e == 0 {
		goto h
	}
	goto g
s:
	v = s
	goto u
}
func Fn21469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, b, as, at, I, au, av, aw, ax, ay, J, az, g, aA, aB, aC int32
	var aD, K, c, L, N, O, h, i, P, j, k, l, Q, R, n, S int32
	var aE, T, d, U, V, W, o, p, X, q, r, s, Y, Z, t, aa int32
	var u, aF, aG, ab, e, ac, ad, ae, v, w, af, x, y, z, ag, ah int32
	var A, ai, aH, aj, f, ak, al, am, B, C, an, D, E, F, ao, ap int32
	var G, aq, aI, aJ, H, aK, aL, aM int32
	ar = m.G0
	b = ar - 32
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if as&2 == 0 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if at&8 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if I != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, _consts[162]))
	if aw <= 0 {
		goto c
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if ax != 0 {
		goto m
	}
	J = 9357320
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn21522(m, l1, 8525507, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&32 == 0 {
		goto e
	}
	Fn21497(m, g, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aD = aC | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aD)
	K = b + 20
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = l0
	c = b + 20
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if uint32(P) <= uint32(i) {
		goto f
	}
	j = N + i<<2
	k = i
q:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l != 0 {
		goto r
	}
	Q = k + 1
	if P != Q {
		j = j + 4
		k = Q
		goto q
	}
f:
	R = 0
s:
	n = R
t:
	if n == 0 {
		goto b
	}
	S = n
u:
	aE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)))
	if T == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aa == 0 {
		goto b
	}
	u = aa
w:
	Fn21470(m, l0, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn21471(m, l0, l1, u, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = b + 20
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = l0
	e = b + 20
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ae != 0 {
		goto x
	}
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if uint32(af) <= uint32(w) {
		goto g
	}
	x = ad + w<<2
	y = w
z:
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if z != 0 {
		goto A
	}
	ag = y + 1
	if af != ag {
		x = x + 4
		y = ag
		goto z
	}
g:
	ah = 0
B:
	A = ah
C:
	if A == 0 {
		goto b
	}
	ai = A
D:
	aH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aj == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aq != 0 {
		u = aq
		goto w
	}
b:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aJ = aI & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aJ)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if H == 0 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if aK&32 == 0 {
		goto h
	}
	Fn21499(m, H, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	Fn21552(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
k:
	au = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if au <= 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[162]))
	if 0 < av {
		goto l
	}
	goto c
m:
	J = 9295039
	goto n
a:
	return
o:
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h != 0 {
		R = h
		goto s
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + 1
	n = l
	goto t
v:
	d = b + 20
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto F
	}
G:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if uint32(X) <= uint32(p) {
		goto i
	}
	q = V + p<<2
	r = p
H:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if s != 0 {
		goto I
	}
	Y = r + 1
	if X != Y {
		q = q + 4
		r = Y
		goto H
	}
i:
	Z = 0
J:
	t = Z
K:
	if t != 0 {
		S = t
		goto u
	}
	goto b
F:
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	if o != 0 {
		Z = o
		goto J
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r + 1
	t = s
	goto K
x:
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	if v != 0 {
		ah = v
		goto B
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y + 1
	A = z
	goto C
E:
	f = b + 20
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto L
	}
M:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if uint32(an) <= uint32(C) {
		goto j
	}
	D = al + C<<2
	E = C
N:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F != 0 {
		goto O
	}
	ao = E + 1
	if an != ao {
		D = D + 4
		E = ao
		goto N
	}
j:
	ap = 0
P:
	G = ap
Q:
	if G != 0 {
		ai = G
		goto D
	}
	goto b
L:
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	if B != 0 {
		ap = B
		goto P
	}
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E + 1
	G = F
	goto Q
}
func Fn21543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, g, u, h, v, c, j, k, d, i, l, n, w, x, e, b int32
	var f, p, q, y, z, A, r, s, o, B, C int32
	if l1 == 0 {
		goto d
	}
	g = l1
e:
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	h = m.T0[u].(func(*base.Module, int32) int32)(m, g+1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if g != 0 {
		goto g
	}
	o = h
h:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(B)
	if l3 != 0 {
		goto i
	}
j:
	return 0
d:
	t = Fn28022(m, l0)
	a = m.M
	g = t
	goto e
b:
	return 0
f:
	return 27
g:
	c = l0
	j = g
	k = h
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = -1
	if uint32(j) < 3 {
		goto l
	}
	if d&255 != 37 {
		goto m
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((l-48)&255) < 10 {
		goto c
	}
	switch l - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		e = 1
		b = d
		f = i
	}
a:
	p = b & 255
	if base.B2i32(l4 == 3)&base.B2i32(uint32(p) < 32) == 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 3
p:
	o = r
	goto h
l:
	e = 1
	b = d
	f = i
	goto a
m:
	e = 1
	b = d
	f = i
	goto a
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((n-48)&255) < 10 {
		goto q
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		e = 1
		b = d
		f = i
		goto a
	}
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[164]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))))
	e = 3
	b = w&15 | x<<4
	f = -3
	goto a
r:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b)
	r = k + 1
	s = j + f
	if s != 0 {
		c = c + e
		j = s
		k = r
		goto k
	}
	goto p
n:
	q = 0
	if base.B2i32(p == q)&base.B2i32(l4 == 4) == q {
		goto r
	}
	goto o
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o - C
	goto j
}
func Fn21891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, s, t, D, E, e, F, G, o, H, u, I, J, b, K int32
	var L, p, N, v, f, w, O, g, h, P, x, y, q, r, Q, d int32
	var z, A, R, i, j, S, k, l, B, C, T, U int32
	n = 0
	c = l0 + 200
	s = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if s == n {
		goto g
	}
	e = s
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if G&1 == 0 {
		d = e
		goto c
	}
	if e != 0 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[165]))
	J = *(*int32)(unsafe.Add(a, _consts[166]))
	b = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 23807712
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	L = *(*int32)(unsafe.Add(a, _consts[167]))
	p = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		C = p
		goto d
	}
	if p != 0 {
		goto l
	}
	v = b
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(w) <= uint32(O) {
		goto o
	}
	g = f
p:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != 0 {
		goto q
	}
	q = g + 4
	r = n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Q
c:
	z = 0
	if d == z {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(A) <= uint32(R) {
		k = d
		l = c
		goto b
	}
	i = d
s:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		goto t
	}
	k = 0
	l = i + 4
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	B = z
u:
	return B
d:
	T = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return C
g:
	t = Fn21887(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t != 0 {
		B = t
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	goto h
a:
	return 0
i:
	o = e
v:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H == 23807712 {
		d = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if u != 0 {
		o = u
		goto v
	}
	goto j
k:
	C = 27
	goto d
l:
	v = 0
	goto m
n:
	q = c
	r = n
	goto e
o:
	x = f
	y = c
w:
	q = y
	r = x
	goto e
x:
	x = h
	y = g + 4
	goto w
q:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(P) < uint32(w) {
		g = h
		goto p
	}
	goto x
r:
	k = 0
	l = c
	goto b
f:
	k = j
	l = i + 4
	goto b
t:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(S) < uint32(A) {
		i = j
		goto s
	}
	goto f
	goto f
}
func Fn22427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, S, d, r, s, e, t, u, l, n, o, p, c, v, w int32
	var x, y, z, A, f, b, B, C, g, D, E, h, F, G, H, I int32
	var i, J, K, L, N, O, P, T, Q, q, U, R, V, W, X int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = j - k
	S = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		r = d & 3
		if r != 0 {
			s = l4
			e = 0
			t = j
			u = k
			for {
				l = s + 4
				n = 1
				o = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e+n))))
				p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e+n))))
				*(*int32)(unsafe.Add(a, uint32(l))) = u - (t + o) + p
				c = e + n
				if r != c {
					s = l
					e = c
					t = p
					u = o
					continue
				}
				break
				break
			}
			v = l2 + c
			w = l3 + c
			x = l
			y = p
			z = o
			A = d - c
		} else {
			v = l2
			w = l3
			x = l4
			y = j
			z = k
			A = d
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = x + 16
			B = y
			C = z
			for {
				g = w + f
				D = 1
				E = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
				h = v + f
				F = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = C - (B + E) + F
				G = 2
				H = int32(*(*uint8)(unsafe.Add(a, uint32(g+G))))
				I = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = E - (F + H) + I
				i = 4
				J = 3
				K = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
				L = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = H - (I + K) + L
				N = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
				O = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = N + (K - (L + O))
				P = f + i
				if A != P {
					f = P
					b = b + 16
					B = N
					C = O
					continue
				}
				break
				break
			}
		}
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if T == 0 {
	} else {
		Q = S + l1<<2
		q = Q + 52
		U = *(*int32)(unsafe.Add(a, uint32(q)))
		R = U - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = R
		if R != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			W = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			X = base.I32_div_u_s(V, W)
			*(*int32)(unsafe.Add(a, uint32(q))) = X
			*(*int32)(unsafe.Add(a, uint32(Q+12))) = 15033
		}
	}
	return
}
func Fn22441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, O, P, c, r, s, d, t, u, n, Q, o, p, v, w, e int32
	var x, y, z, A, B, f, b, C, D, g, E, F, h, R, i, j int32
	var k, G, S, H, I, T, J, U, K, V, L, q, W, N, X, Y int32
	var Z int32
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l - O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		r = c & 3
		if r != 0 {
			s = l4
			d = 0
			t = l
			u = c
			for {
				n = 2
				Q = int32(*(*int16)(unsafe.Add(a, uint32(l3+d+n))))
				o = s + 4
				p = int32(*(*int16)(unsafe.Add(a, uint32(l2+d+n))))
				v = 1
				*(*int32)(unsafe.Add(a, uint32(o))) = p - (t+Q)>>(uint(v)%32)
				w = u - v
				e = d + n
				if r<<1 != e {
					s = o
					d = e
					t = p
					u = w
					continue
				}
				break
				break
			}
			x = l2 + e
			y = l3 + e
			z = o
			A = p
			B = w
		} else {
			x = l2
			y = l3
			z = l4
			A = l
			B = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = z + 16
			C = A
			D = B
			for {
				g = x + f
				E = 2
				F = int32(*(*int16)(unsafe.Add(a, uint32(g+E))))
				h = y + f
				R = int32(*(*int16)(unsafe.Add(a, uint32(h+E))))
				i = 1
				*(*int32)(unsafe.Add(a, uint32(b-12))) = F - (C+R)>>(uint(i)%32)
				j = 8
				k = 4
				G = int32(*(*int16)(unsafe.Add(a, uint32(g+k))))
				S = int32(*(*int16)(unsafe.Add(a, uint32(h+k))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = G - (F+S)>>(uint(i)%32)
				H = 6
				I = int32(*(*int16)(unsafe.Add(a, uint32(g+H))))
				T = int32(*(*int16)(unsafe.Add(a, uint32(h+H))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = I - (G+T)>>(uint(i)%32)
				J = int32(*(*int16)(unsafe.Add(a, uint32(g+j))))
				U = int32(*(*int16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b))) = J - (I+U)>>(uint(i)%32)
				K = D - k
				if K != 0 {
					f = f + j
					b = b + 16
					C = J
					D = K
					continue
				}
				break
				break
			}
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if V == 0 {
	} else {
		L = P + l1<<2
		q = L + 52
		W = *(*int32)(unsafe.Add(a, uint32(q)))
		N = W - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = N
		if N != 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Z = base.I32_div_u_s(X, Y)
			*(*int32)(unsafe.Add(a, uint32(q))) = Z
			*(*int32)(unsafe.Add(a, uint32(L+12))) = 15044
		}
	}
	return
}
func Fn22451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, O, P, c, r, s, d, t, u, n, Q, o, p, v, w, e int32
	var x, y, z, A, B, f, b, C, D, g, E, F, h, R, i, j int32
	var k, G, S, H, I, T, J, U, K, V, L, q, W, N, X, Y int32
	var Z int32
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l - O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		r = c & 3
		if r != 0 {
			s = l4
			d = 0
			t = l
			u = c
			for {
				n = 2
				Q = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d+n))))
				o = s + 4
				p = int32(*(*uint16)(unsafe.Add(a, uint32(l2+d+n))))
				v = 1
				*(*int32)(unsafe.Add(a, uint32(o))) = p - int32(uint32(t+Q)>>(uint(v)%32))
				w = u - v
				e = d + n
				if r<<1 != e {
					s = o
					d = e
					t = p
					u = w
					continue
				}
				break
				break
			}
			x = l2 + e
			y = l3 + e
			z = o
			A = p
			B = w
		} else {
			x = l2
			y = l3
			z = l4
			A = l
			B = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = z + 16
			C = A
			D = B
			for {
				g = x + f
				E = 2
				F = int32(*(*uint16)(unsafe.Add(a, uint32(g+E))))
				h = y + f
				R = int32(*(*uint16)(unsafe.Add(a, uint32(h+E))))
				i = 1
				*(*int32)(unsafe.Add(a, uint32(b-12))) = F - int32(uint32(C+R)>>(uint(i)%32))
				j = 8
				k = 4
				G = int32(*(*uint16)(unsafe.Add(a, uint32(g+k))))
				S = int32(*(*uint16)(unsafe.Add(a, uint32(h+k))))
				*(*int32)(unsafe.Add(a, uint32(b-j))) = G - int32(uint32(F+S)>>(uint(i)%32))
				H = 6
				I = int32(*(*uint16)(unsafe.Add(a, uint32(g+H))))
				T = int32(*(*uint16)(unsafe.Add(a, uint32(h+H))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = I - int32(uint32(G+T)>>(uint(i)%32))
				J = int32(*(*uint16)(unsafe.Add(a, uint32(g+j))))
				U = int32(*(*uint16)(unsafe.Add(a, uint32(h+j))))
				*(*int32)(unsafe.Add(a, uint32(b))) = J - int32(uint32(I+U)>>(uint(i)%32))
				K = D - k
				if K != 0 {
					f = f + j
					b = b + 16
					C = J
					D = K
					continue
				}
				break
				break
			}
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if V == 0 {
	} else {
		L = P + l1<<2
		q = L + 52
		W = *(*int32)(unsafe.Add(a, uint32(q)))
		N = W - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = N
		if N != 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Z = base.I32_div_u_s(X, Y)
			*(*int32)(unsafe.Add(a, uint32(q))) = Z
			*(*int32)(unsafe.Add(a, uint32(L+12))) = 15055
		}
	}
	return
}
func Fn22574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, P, Q, R, S, j, k, l, c, n, o, d, p, T, q, A int32
	var U, r, s, e, B, f, t, g, C, h, V, u, i, D, v, E int32
	var W, w, F, G, H, I, J, K, L, x, N, X, y, O, Y, z int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		Q = *(*int32)(unsafe.Add(a, uint32(P&3<<2)+uint32(_consts[168])))
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		j = l2
		k = l3
		l = l4
		c = Q
		n = S
		for {
			o = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
			d = *(*int32)(unsafe.Add(a, uint32(k)))
			if d&3 != 0 {
				p = 1
				T = int32(*(*int16)(unsafe.Add(a, uint32(o))))
				q = int32(*(*int16)(unsafe.Add(a, uint32(b+c&255<<(uint(p)%32)+T<<(uint(p)%32)))))
				A = 3
				U = q<<(uint(A)%32)&2016 | int32(uint32(q)>>(uint(A)%32)) | q<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
				r = o + 2
				s = d + 4
				e = n - p
			} else {
				r = o
				s = d
				e = n
			}
			B = int32(uint32(e) >> 1)
			if B != 0 {
				f = r
				t = s
				g = c
				C = B
				for {
					h = 1
					V = int32(*(*int16)(unsafe.Add(a, uint32(f))))
					u = int32(*(*int16)(unsafe.Add(a, uint32(b+g&255<<(uint(h)%32)+V<<(uint(h)%32)))))
					i = 3
					D = 2016
					v = 8
					E = 63488
					W = int32(*(*int16)(unsafe.Add(a, uint32(f+2))))
					w = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(g)>>7)&510+W<<(uint(h)%32)))))
					F = 16
					*(*int32)(unsafe.Add(a, uint32(t))) = u<<(uint(i)%32)&D | int32(uint32(u)>>(uint(i)%32)) | u<<(uint(v)%32)&E | (w<<(uint(i)%32)&D|int32(uint32(w)>>(uint(i)%32))|w<<(uint(v)%32)&E)<<(uint(F)%32)
					G = f + 4
					H = t + v
					I = base.I32_rotl(g, F)
					J = C - h
					if J != 0 {
						f = G
						t = H
						g = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = H
				x = I
			} else {
				K = r
				L = s
				x = c
			}
			if e&1 != 0 {
				N = 1
				X = int32(*(*int16)(unsafe.Add(a, uint32(K))))
				y = int32(*(*int16)(unsafe.Add(a, uint32(b+x&255<<(uint(N)%32)+X<<(uint(N)%32)))))
				O = 3
				Y = y<<(uint(O)%32)&2016 | int32(uint32(y)>>(uint(O)%32)) | y<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(Y)
			} else {
			}
			z = 1
			if uint32(z) < uint32(l) {
				j = j + z
				k = k + 4
				l = l - z
				c = x
				n = e
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, P, Q, R, S, j, k, l, c, n, o, d, p, T, q, A int32
	var U, r, s, e, B, f, t, g, C, V, h, u, i, D, v, E int32
	var F, W, w, G, H, I, J, K, L, x, N, X, y, O, Y, z int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		Q = *(*int32)(unsafe.Add(a, uint32(P&3<<2)+uint32(_consts[169])))
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		j = l2
		k = l3
		l = l4
		c = Q
		n = S
		for {
			o = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
			d = *(*int32)(unsafe.Add(a, uint32(k)))
			if d&3 != 0 {
				p = 1
				T = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				q = int32(*(*uint16)(unsafe.Add(a, uint32(b+c&255<<(uint(p)%32)+T<<(uint(p)%32)))))
				A = 3
				U = q<<(uint(A)%32)&2016 | int32(uint32(q)>>(uint(A)%32)) | q<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
				r = o + 2
				s = d + 4
				e = n - p
			} else {
				r = o
				s = d
				e = n
			}
			B = int32(uint32(e) >> 1)
			if B != 0 {
				f = r
				t = s
				g = c
				C = B
				for {
					V = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
					h = 1
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(g)>>7)&510+V<<(uint(h)%32)))))
					i = 3
					D = 2016
					v = 8
					E = 63488
					F = 16
					W = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b+g&255<<(uint(h)%32)+W<<(uint(h)%32)))))
					*(*int32)(unsafe.Add(a, uint32(t))) = (u<<(uint(i)%32)&D|int32(uint32(u)>>(uint(i)%32))|u<<(uint(v)%32)&E)<<(uint(F)%32) | (w<<(uint(i)%32)&D | int32(uint32(w)>>(uint(i)%32)) | w<<(uint(v)%32)&E)
					G = f + 4
					H = t + v
					I = base.I32_rotl(g, F)
					J = C - h
					if J != 0 {
						f = G
						t = H
						g = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = H
				x = I
			} else {
				K = r
				L = s
				x = c
			}
			if e&1 != 0 {
				N = 1
				X = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
				y = int32(*(*uint16)(unsafe.Add(a, uint32(b+x&255<<(uint(N)%32)+X<<(uint(N)%32)))))
				O = 3
				Y = y<<(uint(O)%32)&2016 | int32(uint32(y)>>(uint(O)%32)) | y<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(Y)
			} else {
			}
			z = 1
			if uint32(z) < uint32(l) {
				j = j + z
				k = k + 4
				l = l - z
				c = x
				n = e
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22859(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, w, x, n, y, o, z, p, A, c, b, B, i, C, f int32
	var q, r, e, D, E, F, G, j, H, g, I, J, K, L, N, d int32
	var O, P, Q, R, S, T, k, l, U, V, W, X, s, h, Y, Z int32
	var t, aa int32
	_, _, _ = E, L, S
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[171]))
	if v == 2 {
		goto d
	}
	w = Fn26563(m, 25705324)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n {
		h = n
		goto c
	}
	Fn24990(m, 14, 15555)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = Fn25472(m, 192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	A = m.G0
	c = A - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23888568
	b = c + 16
	B = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		goto f
	}
	f = Fn26959(m, i)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if f <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	r = q | -32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
i:
	e = Fn25984(m, o, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26714(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = 23888432
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = Fn25472(m, 136)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, e, j, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 80
	*(*int32)(unsafe.Add(a, _consts[170])) = e
	d = Fn25472(m, 72)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, d, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 0 {
		h = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l != 0 {
		goto n
	}
	s = k
o:
	*(*int32)(unsafe.Add(a, _consts[170])) = 0
	h = s
c:
	*(*int32)(unsafe.Add(a, _consts[172])) = h
	Fn26564(m, 25705324)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[170]))
	return Z
b:
	aa = *(*int32)(unsafe.Add(a, _consts[170]))
	return aa
d:
	t = *(*int32)(unsafe.Add(a, _consts[172]))
	if t <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
a:
	return 0
e:
	p = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, _consts[170])) = 0
	h = p
	goto c
f:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	goto i
g:
	r = q&31 | f<<5
	goto h
j:
	g = Fn25976(m, j, 0)
	a = m.M
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+76)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(g))) = 24043680
	*(*int32)(unsafe.Add(a, uint32(g))) = 23888340
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(d))) = 24043244
	*(*int32)(unsafe.Add(a, uint32(d))) = 23888252
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = X
	goto o
}
func Fn23639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, r, s, g, h, i, j, t, u, c, v, e, w, k, l, x int32
	var n, y, z, A, B, d, C, f, D, o, p, E, q, F int32
	var G, H int64
	b = l1
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < g {
		goto d
	}
	i = l2
e:
	j = i + 1
	Fn23640(m, l0, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 1 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(b) | G&-16
g:
	if l3 != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + j
		return
	}
b:
	return
c:
	if l3 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + s + 1
	return
h:
	Fn23640(m, l0, h+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 1 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(b) | H&-16
	goto b
d:
	h = l2 + g
	if l3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = h
	goto e
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < c {
		goto j
	}
	e = Fn25472(m, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto k
	}
l:
	l = 1 - c
	if l != 0 {
		goto m
	}
n:
	Fn25474(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	n = e
o:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	goto g
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = v
	goto o
k:
	base.MemoryCopy(m, e, k, c)
	goto l
m:
	base.MemoryFill(m, e+c, int32(0), l)
	goto n
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < d {
		goto p
	}
	f = Fn25472(m, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto q
	}
r:
	p = 1 - d
	if p != 0 {
		goto s
	}
t:
	Fn25474(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	q = f
u:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(b)
	return
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = C
	goto u
q:
	base.MemoryCopy(m, f, o, d)
	goto r
s:
	base.MemoryFill(m, f+d, int32(0), p)
	goto t
}
func Fn23984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, i, o, z, p, q, j, A, B, C, D, E, k int32
	var F, G, d, c, H, l, I, e, r, s, n, J, K, L, N, f int32
	var O, t, g, P, Q, R, S, T, U, u, V, W, X, Y, v int32
	var h, Z int64
	_, _ = K, S
	w = m.G0
	b = w - 48
	m.G0 = b
	if l1 == 2 {
		goto d
	}
	j = l1
e:
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	if B == 2 {
		goto c
	}
	C = Fn26563(m, 25706528)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	Fn24990(m, 23, 16311)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = Fn25472(m, 192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[174])) = k
	Fn26564(m, 25706528)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[174]))
	if u == 0 {
		goto b
	}
	V = Fn25986(m, u, l0, j, 0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = V
h:
	m.G0 = b + 48
	return v
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = Fn25613(m, l0, 8772333, b+16, 32, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 2
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if Z == 32772547957449569 {
		goto i
	}
	o = i
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < z {
		goto k
	}
	p = o
l:
	if x <= 0 {
		goto m
	}
	q = p
n:
	j = q
	goto e
a:
	return 0
i:
	o = 12
	goto j
k:
	p = i
	goto l
m:
	q = i
	goto n
b:
	X = Fn23987(m, l0, j, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
	goto h
f:
	G = m.G0
	d = G - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23917934
	c = d + 16
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	l = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if l == 0 {
		goto o
	}
	e = Fn26959(m, l)
	a = m.M
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	s = r | -32
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
r:
	n = Fn25984(m, k, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26714(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = 23917792
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	f = Fn25472(m, 136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, n, f, d+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = d + 80
	goto g
o:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	goto r
p:
	s = r&31 | e<<5
	goto q
s:
	t = 0
	base.MemoryFill(m, f, t, int32(136))
	g = Fn25976(m, f, t)
	a = m.M
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+76)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(g))) = 24043680
	*(*int32)(unsafe.Add(a, uint32(g))) = 23917700
	goto t
}
func Fn24439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, x, c, l, n, b, f, g, h, i, o, p, q, j, r, d int32
	var y, z, A, B, k, C, s, t int32
	var u, D, E, v, F, w, G, H int64
	e = 0
	u = 0
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= e {
		goto c
	}
	t = e
d:
	return t
a:
	return l2<<8 | b<<13 | 198
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l2 <= c {
		goto e
	}
f:
	if c <= 524287 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	t = 0
	goto d
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = e
	f = n + l
i:
	if b < c {
		goto j
	}
	v = u
k:
	if v != D {
		goto b
	}
	if 524287 < uint32(b) {
		goto h
	}
	if l2 == 1 {
		goto a
	}
	g = 1
	h = l1 + l
	i = f
l:
	if g+b < c {
		goto m
	}
	w = u
n:
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	if w != G {
		goto b
	}
	o = 8
	p = g + 1
	if p != l2 {
		g = p
		h = h + o
		i = i + o
		goto l
	}
	goto a
b:
	q = b + 1
	if q != c-l2+1 {
		b = q
		f = f + 8
		goto i
	}
	goto f
j:
	E = *(*int64)(unsafe.Add(a, uint32(n+b<<3)))
	v = E
	goto k
m:
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	w = F
	goto n
g:
	if 0 < l2 {
		goto o
	}
p:
	return l2<<8 | c<<13 | 198
o:
	j = l1
	r = l2
q:
	H = *(*int64)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if -1 <= d {
		goto r
	}
s:
	z = Fn27102(m, l0+40, d+1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto t
	}
	if z == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(C+k<<3))) = H
u:
	s = r - 1
	if s != 0 {
		j = j + 8
		r = s
		goto q
	}
	goto p
r:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d < y {
		k = d
		goto v
	}
	goto s
t:
	return 0
}
func Fn24537(m *base.Module) int32 {
	a := m.M
	var o, p, c, q, r, s, d, t, u, v, e, w, x, y, f, z int32
	var A, B, g, C, D, E, h, F, G, H, i, I, J, K, k, L int32
	var l, N, n, O, j, P, Q, R, b, S int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[176]))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[177]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[179]))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, _consts[180]))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, _consts[181]))
	if i != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, _consts[182]))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, _consts[183]))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[184]))
	if n != 0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, _consts[185]))
	if j != 0 {
		goto w
	}
x:
	b = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	S = m.G0
	m.G0 = S + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[175])) = 0
		goto d
	}
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = 0
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = 0
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 0
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 0
	goto p
q:
	Fn26438(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
s:
	Fn26438(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto t
u:
	Fn26438(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto v
w:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = 0
	goto x
}
func Fn24557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, K, L, N, O, P, Q, b, e, f, g, R, s, S, T, t int32
	var u, i, U, V, v, w, j, W, X, x, y, z, A, k, Y, B int32
	var l, C, D, Z, aa, E, c, ab, ac, ad, ae, n, F, o, af, ag int32
	var G, H, ah, p, ai, I, q, J, d, aj, ak, al, am, an, ao, ap int32
	var aq, ar, h, as, at, au, av, aw, ax int32
	_, _ = Z, ac
	r = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < r {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		goto o
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto a
	}
	if 1 < uint32(l1-259) {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if P != 0 {
		goto d
	}
	Q = m.G0
	b = Q - 48
	m.G0 = b
	e = l0 + 232
	f = 0
	g = Fn25594(m, b+12, f, f, f, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = 9357320
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch S {
	case 0:
		i = s
		goto e
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ax = m.G0
	m.G0 = ax + 32
	return
o:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	goto i
a:
	goto s
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ap != 0 {
		goto a
	}
	switch l1 - 258 {
	case 0:
		goto f
	case 1:
		goto t
	case 2:
		goto u
	default:
		goto a
	}
b:
	return
v:
	if base.B2i32(W == 0) == 0 {
		goto w
	}
	D = r
x:
	Z = Fn25590(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	c = Fn26851(m, E, D, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn26853(m, c, 8777888, c, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae <= 0 {
		goto y
	}
	if c == 0 {
		goto j
	}
c:
	Fn26834(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
j:
	m.G0 = b + 48
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+277)) = uint8(ao)
	goto d
g:
	W = Fn28015(m, i, j)
	a = m.M
	goto v
z:
	j = l0 + 251
	goto g
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch U {
	case 0:
		j = s
		goto g
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto r
	}
p:
	i = g + 19
	goto e
q:
	T = *(*int32)(unsafe.Add(a, uint32(g)+28))
	t = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if t != 0 {
		goto B
	}
	u = 9357320
C:
	i = u
	goto e
B:
	u = t
	goto C
A:
	V = *(*int32)(unsafe.Add(a, uint32(e)+28))
	v = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if v != 0 {
		goto D
	}
	w = 9357320
E:
	j = w
	goto g
D:
	w = v
	goto E
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch X {
	case 0:
		l = 9357320
		goto h
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = C
	goto x
h:
	C = l
	goto k
F:
	l = l0 + 251
	goto h
G:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		l = y
		goto h
	}
	z = 9357320
	A = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != 0 {
		goto H
	}
	k = z
I:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y == 64 {
		goto J
	}
	B = k
K:
	C = B
	goto k
H:
	k = A
	goto I
J:
	B = z
	goto K
y:
	if c == 0 {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	F = b + 8
	o = b + 12
	if o != 0 {
		goto L
	}
M:
	d = 0
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aj {
		goto c
	}
	if d == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak < 2 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+278)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(am)
	goto c
L:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < af {
		d = n
		goto l
	}
	if c != 0 {
		goto N
	}
	J = 1
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	goto M
N:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if G&-268435456 == -536870912 {
		goto P
	}
	I = 0
	q = n
Q:
	if F != 0 {
		goto R
	}
S:
	if q != 0 {
		d = q
		goto l
	}
	J = 17
	goto O
P:
	H = G & 268435455
	if H != 0 {
		goto T
	}
	p = 24327688
U:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	I = ai
	q = p + 4
	goto Q
T:
	ah = *(*int32)(unsafe.Add(a, uint32(ag+20)+4))
	p = ah + H<<2
	goto U
R:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	goto S
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = Fn25406(m, l0+232, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = h
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at <= 0 {
		goto a
	}
	if h != 0 {
		goto V
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = 0
	goto a
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if ar == 0 {
		goto a
	}
	goto f
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if aq != 0 {
		goto f
	}
	goto a
V:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32))(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto m
	goto m
}
func Fn24592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, G, b, H, d, I, J, K, g, L, N, r, O, s, t, P int32
	var Q, u, R, v, w, S, T, U, V, x, c, W, h, i, X, y int32
	var e, Y, f, j, Z, n, o, z, k, A, aa, B, ab, C, p, ac int32
	var l, ad, D, E int32
	var F int64
	_, _ = P, U
	q = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967295
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23936688
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	d = Fn25767(m, l1, l2, l3, q, b+44)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < J {
		goto b
	}
	if l3 != d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	E = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
b:
	m.G0 = b + 48
	return l0
a:
	return 0
c:
	g = l0 + 32
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if L&1 != 0 {
		goto j
	}
k:
	r = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+36)))
	if s < r {
		goto l
	}
	t = s >> 5
m:
	P = Fn26711(m, g, r, t, l2, 0, (d-l2)>>1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(u)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+36)))
	if v < u {
		goto n
	}
	w = v >> 5
o:
	S = Fn25737(m, b+8, w, b+44)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x != 0 {
		goto r
	}
s:
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B < ab {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	p = base.I32_extend16_s(C)
	if C&17 != 0 {
		l = B
		goto d
	}
	if p&2 != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p < 0 {
		goto u
	}
	D = p >> 5
v:
	E = l + D<<1
	goto i
g:
	if l3 != 0 {
		goto c
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if K != 0 {
		goto c
	}
	goto h
j:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(N)
	goto k
l:
	t = O
	goto m
n:
	w = R
	goto o
p:
	U = Fn25767(m, l1, d, l3, b+8, b+44)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
r:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = (W - x) >> 1
	if h < -1 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if i&16 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = i & 2
	if y != 0 {
		goto w
	}
	e = X
x:
	if h == -1 {
		goto y
	}
	if h < e {
		goto z
	}
	z = e
A:
	k = z
B:
	if k <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	A = i | -32
D:
	aa = A & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
e:
	goto s
w:
	e = 29
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto E
	}
	f = Y
F:
	if e <= 0 {
		o = f
		goto f
	}
	j = f
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if Z == 0 {
		o = j
		goto f
	}
	n = j + 2
	if uint32(n) < uint32(f+e<<1) {
		j = n
		goto G
	}
	o = n
f:
	k = (o - f) >> 1
	goto B
E:
	f = c + 6
	goto F
z:
	z = h
	goto A
C:
	A = i&31 | k<<5
	goto D
t:
	l = l0 + 38
	goto d
u:
	D = ad
	goto v
}
func Fn25058(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var k, l, t, u, n, o, v, f, g, c, p, h, i, w int32
	var x, y, q, r, s, z, A, b, d, B, C, D, E, F, G, H float64
	var I, j, e float64
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l == k {
		goto c
	}
	u = Fn28015(m, l, 8448819)
	a = m.M
	if u != 0 {
		b = l1
		goto b
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	q = l1
e:
	r = base.F64_add(q, float64(0.5))
	if base.F64_gt(r, float64(17)) != 0 {
		goto f
	}
	s = r
g:
	n = base.I32_trunc_sat_f64_s(s) << 3
	z = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	A = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	b = base.F64_mul(base.F64_add(z, A), float64(0.5))
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if o != 0 {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	E = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	return base.F64_div(base.F64_mul(b, D), E)
a:
	return e
i:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+168))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	I = *(*float64)(unsafe.Add(a, uint32(l0)+176))
	j = base.F64_sub(base.F64_mul(base.F64_add(l1, F), base.F64_div(G, H)), I)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if w != 1 {
		e = j
		goto a
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto j
	}
	e = base.F64_div(float64(1), j)
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if t == 0 {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	b = base.F64_div(base.F64_mul(l1, x), y)
	goto b
d:
	q = base.F64_neg(l1)
	goto e
f:
	s = float64(17)
	goto g
h:
	v = Fn28015(m, o, 8448819)
	a = m.M
	if v != 0 {
		e = b
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto k
	}
	d = b
l:
	if base.F64_ge(d, float64(55.8)) != 0 {
		e = float64(17)
		goto a
	}
	f = 18
	g = k
m:
	c = int32(uint32(f+g) >> 1)
	B = *(*float64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[187])))
	if base.F64_lt(d, B) == 0 {
		goto n
	}
	h = c
	i = g
o:
	if i < h {
		f = h
		g = i
		goto m
	}
p:
	return base.F64_convert_i32_u(c)
k:
	d = base.F64_neg(b)
	goto l
n:
	p = c + 1
	C = *(*float64)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[187])))
	if base.F64_gt(d, C) == 0 {
		goto p
	}
	h = f
	i = p
	goto o
j:
	return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn25059(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var e, f, s, l, t, g, h, c, n, i, j, u int32
	var o, p, q, v, w, x, y, b, d, z, A, B, C, r, D, E float64
	var F, G, k float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e|f != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if u == 1 {
		goto d
	}
	r = l1
e:
	D = *(*float64)(unsafe.Add(a, uint32(l0)+176))
	E = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	F = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+168))
	k = base.F64_sub(base.F64_mul(base.F64_add(r, D), base.F64_div(E, F)), G)
a:
	return k
c:
	if f != 0 {
		goto f
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	b = base.F64_div(base.F64_mul(l1, x), y)
b:
	if e != 0 {
		goto g
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)+160))
	C = *(*float64)(unsafe.Add(a, uint32(l0)+152))
	return base.F64_div(base.F64_mul(b, B), C)
f:
	s = Fn28015(m, f, 8448819)
	a = m.M
	if s != 0 {
		b = l1
		goto b
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto h
	}
	o = l1
i:
	p = base.F64_add(o, float64(0.5))
	if base.F64_gt(p, float64(17)) != 0 {
		goto j
	}
	q = p
k:
	l = base.I32_trunc_sat_f64_s(q) << 3
	v = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	w = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	b = base.F64_mul(base.F64_add(v, w), float64(0.5))
	goto b
h:
	o = base.F64_neg(l1)
	goto i
j:
	q = float64(17)
	goto k
g:
	t = Fn28015(m, e, 8448819)
	a = m.M
	if t != 0 {
		k = b
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto l
	}
	d = b
m:
	if base.F64_ge(d, float64(55.8)) != 0 {
		k = float64(17)
		goto a
	}
	g = 0
	h = 18
n:
	c = int32(uint32(g+h) >> 1)
	z = *(*float64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[187])))
	if base.F64_lt(d, z) == 0 {
		goto o
	}
	i = c
	j = g
p:
	if j < i {
		g = j
		h = i
		goto n
	}
q:
	return base.F64_convert_i32_u(c)
l:
	d = base.F64_neg(b)
	goto m
o:
	n = c + 1
	A = *(*float64)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[187])))
	if base.F64_gt(d, A) == 0 {
		goto q
	}
	i = h
	j = n
	goto p
d:
	if base.F64_eq(l1, float64(0)) == 0 {
		r = base.F64_div(float64(1), l1)
		goto e
	}
	return math.Float64frombits(uint64(0x7ff0000000000000))
}
func Fn25165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, L, N, O, P, Q, R, v, S, k, w, l, T, c, U, n int32
	var d, V, b, x, y, W, e, z, X, o, f, p, A, B, C, g int32
	var h, Y, D, E, q, r, i, F, Z, s, j, G, H, aa, I, ab int32
	var ac, ad, ae, af, t, ag, ah, ai, aj, J, ak, al, am, an, ao, u int32
	var ap, aq, ar, as, at int32
	_, _ = ah, aq
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < K {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[189]))
	if L == 2 {
		goto e
	}
	N = Fn26563(m, 25707820)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	Fn25160(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[190])) = Q
	Fn26564(m, 25707820)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < S {
		goto d
	}
	if l2 != 0 {
		goto i
	}
	H = 1
j:
	Fn26561(m, 25707828)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = Fn25472(m, 64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	ac = Fn26707(m, I, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[191]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = Fn25472(m, 64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t != 0 {
		goto l
	}
m:
	Fn26445(m, af, t, ac, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	J = Fn25472(m, 64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	al = Fn26707(m, J, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[191]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = Fn25472(m, 64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u != 0 {
		goto o
	}
f:
	Fn26445(m, ao, u, al, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn27846(m, at)
	a = m.M
d:
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[190]))
	if v <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	return
a:
	return
i:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if w&1 != 0 {
		goto p
	}
	l = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < l {
		goto q
	}
	c = k >> 5
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = base.I32_extend16_s(w)
	if n&2 != 0 {
		goto s
	}
	d = U
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < 0 {
		goto u
	}
	b = n >> 5
v:
	x = 0
	if x < b {
		goto w
	}
	y = x
x:
	W = m.G0
	e = W - 16
	m.G0 = e
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if z&1 != 0 {
		j = 255
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.I32_extend16_s(z)
	if o < 0 {
		goto y
	}
	f = o >> 5
z:
	if l < f {
		goto A
	}
	p = f
B:
	A = f - p
	if c < A {
		goto C
	}
	B = A
D:
	C = 0
	if C <= c {
		goto E
	}
	g = C
F:
	if d != 0 {
		goto G
	}
	h = 0
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&2 != 0 {
		goto I
	}
	D = Y
J:
	E = p<<1 + D
	if d != 0 {
		goto K
	}
	q = 0
L:
	r = d + q<<1
	if E != r {
		goto M
	}
	if h < 0 {
		goto N
	}
	s = h
O:
	if g == s {
		goto g
	}
	j = int32(uint32(g-s)>>24) | 1
c:
	m.G0 = e + 16
	G = base.I32_extend8_s(j)
P:
	H = base.B2i32(G == 0)
	goto j
p:
	G = (k ^ -1) & 1
	goto P
q:
	c = T
	goto r
s:
	d = l1 + 6
	goto t
u:
	b = V
	goto v
w:
	y = b
	goto x
y:
	f = X
	goto z
A:
	p = l
	goto B
C:
	B = c
	goto D
E:
	g = B
	goto F
G:
	h = y
	goto H
g:
	j = 0
	goto c
I:
	D = l0 + 6
	goto J
K:
	q = b & (b >> 31)
	goto L
M:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	F = Fn26940(m, E, g, r, h, 65536, i, i, e+12)
	a = m.M
	if F == i {
		goto g
	}
	j = int32(uint32(F)>>24) | 1
	goto c
N:
	Z = Fn26959(m, r+q<<1)
	a = m.M
	s = Z
	goto O
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
l:
	ah = Fn26707(m, t, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
o:
	aq = Fn26707(m, u, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, N, u, O, v, w, P, Q, R, x, g, c, h, S, T, U int32
	var i, V, y, z, d, A, B, e, C, j, b, W, D, X, E, Y int32
	var F, Z, G, k, l, n, f, o, H, I, p, q, J, aa, K, r int32
	var L, s int32
	t = 0
	N = m.G0
	u = N - 80
	m.G0 = u
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < O {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = v
	w = Fn25472(m, v<<2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = w
	if w == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < x {
		goto f
	}
	d = x
g:
	if d <= 0 {
		goto h
	}
	A = d & 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	if 4 <= uint32(d) {
		goto i
	}
	H = e
	I = e
j:
	p = I
	q = B + H<<2
	J = A
k:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if p < K {
		goto l
	}
	r = p
m:
	L = J - 1
	if L != 0 {
		p = r
		q = q + 4
		J = L
		goto k
	}
	s = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s
a:
	m.G0 = u + 80
	return
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
f:
	g = 0
	c = t
n:
	h = 0
	if c < h {
		i = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if S <= c {
		i = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+c<<2)))
	i = U
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(V+g))) = i
	y = c + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y < z {
		g = g + 4
		c = y
		goto n
	}
	d = z
	goto g
h:
	s = 0
	goto b
i:
	C = e
	j = e
	b = B
o:
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(W)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = *(*int32)(unsafe.Add(a, uint32(X)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if j < G {
		goto p
	}
	k = j
q:
	if k < F {
		goto r
	}
	l = k
s:
	if l < E {
		goto t
	}
	n = l
u:
	if n < D {
		goto v
	}
	f = n
w:
	o = C + 4
	if d&2147483644 != o {
		C = o
		j = f
		b = b + 16
		goto o
	}
	if A == 0 {
		s = f
		goto b
	}
	H = o
	I = f
	goto j
p:
	k = G
	goto q
r:
	l = F
	goto s
t:
	n = E
	goto u
v:
	f = D
	goto w
l:
	r = K
	goto m
}
func Fn25658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, q, b, g, i, j, r, k, l, s, n, t, c, o, u, p int32
	var v, w, e, x, y, z, A, B, C, D, E, F, G, f, H, I int32
	var J, K, L, h, N, O, P, Q, R int32
	_, _ = C, K
	d = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	g = int32(*(*int8)(unsafe.Add(a, uint32(l4))))
	if uint32((g-48)&255) <= 9 {
		goto d
	}
	l = g - 65
	if 25 < uint32(l) {
		c = d
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	n = s - 65
	if 25 < uint32(n) {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if t != 0 {
		c = d
		goto a
	}
	c = l*26 + n + 1001
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l6)))
	if o < u {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	v = Fn25467(m, b+24, l1, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if l2 == 0 {
		goto e
	}
	x = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = Fn25464(m, v, y, z, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn25467(m, A, 0, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = Fn25467(m, b+24, l1, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	if l3 == 0 {
		goto g
	}
	H = Fn28022(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = Fn25464(m, F, I, J, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	h = Fn25460(m, b+24, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	if O <= 0 {
		goto i
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	m.G0 = b + 80
	return
d:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	if uint32((i-58)&255) < 246 {
		c = d
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l4)+2)))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	if r != 0 {
		c = d
		goto a
	}
	k = 10
	c = (g*k+i)*k + j - 5327
	goto a
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + E
	goto j
}
func Fn25771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, t, u, X, Y, Z, aa, h, v, ab, w, x, k, y, z int32
	var ac, l, A, B, ad, C, ae, D, af, d, n, ag, ah, ai, aj, E int32
	var f, ak, al, g, am, F, o, an, ao, ap, p, aq, ar, as, e, at int32
	var au, av, aw, ax, i, ay, G, az, H, I, q, J, K, aA, r, L int32
	var N, aB, O, aC, P, aD, j, b, Q, aE, aF, aG, aH, aI, aJ, R int32
	var S, aK, aL, T, U, V, aM, s, aN int32
	_, _, _ = ak, ar, aE
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(l1) < 128 {
		d = l1
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if t != 0 {
		goto h
	}
	u = 65535
i:
	if uint32(l1) <= uint32(u) {
		goto j
	}
	if uint32(l1) <= 1114111 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = af - 1
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	switch ag {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		E = -1
	}
o:
	f = E
d:
	if f&2147483647 == 0 {
		goto p
	}
	ak = Fn26631(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = f & 2097151
	if f&2097152 != 0 {
		goto q
	}
	if g == 0 {
		goto e
	}
	ar = Fn26600(m, l2, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	if f&1073741824 != 0 {
		goto r
	}
s:
	return 1
h:
	u = 4095
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+int32(uint32(l1)>>5)&134217726))))
	d = Y + l1&63
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z <= l1 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto u
	}
	v = 2040
v:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>13)&524286+v))))
	w = int32(*(*int16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>8)&62+ab<<1))))
	x = w & 65535
	k = int32(uint32(l1) >> 4)
	y = k & 31
	if 0 <= w {
		goto w
	}
	l = 1
	A = 2
	B = h + x&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(y)>>(uint(A)%32))&6
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	C = k & 7 << (uint(l) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(B+C)+2)))
	D = ad<<(uint(C+A)%32)&196608 | ae
x:
	d = D + l1&15
	goto b
t:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aa - 2
	goto b
u:
	v = 128
	goto v
w:
	z = 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(h+y<<(uint(z)%32)+x<<(uint(z)%32)))))
	D = ac
	goto x
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	E = aj
	goto o
m:
	ai = *(*int32)(unsafe.Add(a, uint32(n+d<<2)))
	f = ai
	goto d
l:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(n+d<<1))))
	f = ah
	goto d
p:
	return 0
a:
	return 0
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = am + 8
	o = 0
	if g < o {
		p = o
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if an <= g {
		p = o
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+g<<2)))
	p = ap
f:
	Fn26627(m, l2, p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l1) <= 65535 {
		goto y
	}
	if uint32(l1) <= 1114111 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = aD - 1
c:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(at+j<<1))))
	if b == 2 {
		goto A
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aG) <= uint32(b) {
		goto B
	}
C:
	if uint32((b+1024)&65535) < 1026 {
		s = 0
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(b) < uint32(R) {
		goto D
	}
	S = aJ + (b - R)
E:
	s = aI + S&65534
g:
	Fn25760(m, l0, s, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto s
y:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(l1)>>5)&134217726))))
	j = av + l1&63
	goto c
z:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw <= l1 {
		goto F
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if ay != 0 {
		goto G
	}
	G = 2040
H:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1>>14<<1+G))))
	H = int32(*(*int16)(unsafe.Add(a, uint32(i+int32(uint32(l1)>>8)&62+az<<1))))
	I = H & 65535
	q = int32(uint32(l1) >> 4)
	J = q & 31
	if 0 <= H {
		goto I
	}
	r = 1
	L = 2
	N = i + I&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(J)>>(uint(L)%32))&6
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	O = q & 7 << (uint(r) % 32)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(N+O)+2)))
	P = aB<<(uint(O+L)%32)&196608 | aC
J:
	j = P + l1&15
	goto c
F:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = ax - 2
	goto c
G:
	G = 128
	goto H
I:
	K = 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i+J<<(uint(K)%32)+I<<(uint(K)%32)))))
	P = aA
	goto J
A:
	Q = l1 * 588
	aE = Fn26597(m, l2, Q-2514944, Q-2514357)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 1
K:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(b) < uint32(T) {
		goto L
	}
	U = aL + (b - T)
M:
	V = aK + U&65534
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	s = V + aM&31<<1 + 2
	goto g
B:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(b) < uint32(aH) {
		goto K
	}
	goto C
D:
	S = b
	goto E
L:
	U = b
	goto M
}
func Fn26061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, o, d, h, c, i, p, j, e, q, r, s, t, u, k int32
	var v, w, l, f, x, y, z, A, B, g, C, D, E, F, G, H int32
	var I int32
	n = m.G0
	b = n - 464
	m.G0 = b
	if l6 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < o {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	if l2 <= 0 {
		goto c
	}
	if l1 < 0 {
		goto c
	}
	d = 0
	if base.B2i32(l0 == d)&base.B2i32(d < l1) == d {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
b:
	m.G0 = b + 464
	return
f:
	if uint32(l1) < 2 {
		goto b
	}
	h = l2 + 31
	c = int32(uint32(h) >> 5)
	i = 0
	if base.B2i32(l5 == i)&base.B2i32(9 <= uint32(l1)) == i {
		goto g
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if 225 <= uint32(l2) {
		goto h
	}
	g = l
i:
	Fn26063(m, l0, 0, l1, l2, l3, l4, g, g+c<<5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto d
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	j = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if 225 <= uint32(l2) {
		goto m
	}
	k = j
n:
	Fn26062(m, l0, l1, l2, l3, l4, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
m:
	e = Fn25472(m, h&-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 0 {
		goto o
	}
p:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = e
	goto n
a:
	return
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto p
h:
	f = Fn25472(m, c<<6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 0 {
		goto q
	}
e:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c << 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = f
	goto i
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, b, i, e, q, r, s, t, u, j, k, v, w, x, c int32
	var l, f, y, z, A, B, n, o, C, D, E, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch p - 8 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		h = -9
	}
b:
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = 65535
	goto b
c:
	g = 12
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l) <= uint32(c) {
		g = 8
		goto a
	}
	f = l - c
	if f <= 3 {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 4
	n = A<<16 | B<<24
	if uint32(n) <= 1114111 {
		goto h
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+37)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 4
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(E)
	goto c
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(i) <= uint32(b) {
		g = 8
		goto a
	}
	e = i - b
	if e <= 3 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	j = t<<16 | u<<24
	if uint32(j) <= 1114111 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+37)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(x)
	goto c
i:
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(e)
	g = 11
	goto a
l:
	base.MemoryCopy(m, d+37, b, e)
	goto m
j:
	k = s<<8 | r | j
	if k&2095104 != 55296 {
		h = k
		goto b
	}
	goto k
g:
	if f != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(f)
	g = 11
	goto a
n:
	base.MemoryCopy(m, d+37, c, f)
	goto o
h:
	o = n | z
	if o&2095104 != 55296 {
		h = o
		goto b
	}
	goto d
	goto d
}
func Fn26495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, u, i, j, k, v, f, l, e, n, w, x, o, p, y int32
	var q, c, r, g, z, h, s, A, B, t, C, D, E int32
	_ = w
	d = m.G0
	b = d + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + -47
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto f
	}
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	m.G0 = b - -64
	return
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto b
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto a
i:
	c = d + -56
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	h = d + -47
	if h == r {
		goto j
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = h
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	l = k
k:
	e = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(base.B2i32(uint32((e&223-65)&255) < 26) == 0)&base.B2i32(10 <= uint32((e-48)&255)) != 0 {
		goto h
	}
	if uint32((e-65)&255) < 26 {
		goto l
	}
	n = e
m:
	w = Fn25467(m, d+-56, n, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = 1
	p = l - o
	if p != 0 {
		f = f + o
		l = p
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y != 0 {
		goto i
	}
	goto g
l:
	n = e | 32
	goto m
c:
	return
j:
	s = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, s, h, g)
	goto d
}
func Fn26551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, g, t, h, b, i, c, u, J, j, k, v, w, K, l int32
	var x, L, y, z, A, N, d, B, C, n, e, o, p, D, O, P int32
	var E, F, G, q, H, I, f int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = l2 - r
	g = s | s>>31
	t = l3 - r
	if g < t {
		goto c
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = g + 1
	i = g<<2 + l1 + 8
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = l1 + b<<2
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	j = b + 1
	k = i
	v = J
	w = j
f:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	l = K + v*37
	x = w + 1
	if x < c+b {
		k = k + 4
		v = l
		w = x
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = l << (uint(L) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = 1
	N = base.I32_rem_u_s(l, z-A)
	d = N + A
	B = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = B
	e = d
h:
	if n&(C^-1) != y {
		goto a
	}
	if 0 < c {
		goto i
	}
	if c == 0 {
		f = e
		goto b
	}
a:
	q = base.I32_rem_s(e+d, z)
	H = *(*int32)(unsafe.Add(a, uint32(h+q<<2)))
	if H != 0 {
		n = H
		e = q
		goto h
	}
	I = q
j:
	f = I ^ -1
b:
	if f < 0 {
		goto k
	}
l:
	if b < t {
		b = j
		i = i + 4
		goto e
	}
	goto d
g:
	I = d
	goto j
i:
	o = l1 + n&C<<2 - 4
	p = u
	D = c + 1
m:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if O != P {
		goto a
	}
	E = 4
	F = 1
	G = D - F
	if F < G {
		o = o + E
		p = p + E
		D = G
		goto m
	}
	f = e
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(h+(f^-1)<<2))) = int32(int64(j) | int64(y))
	goto l
}
func Fn26552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, s, b, t, u, i, c, j, d, v, w, L, e, k, x, y int32
	var N, l, z, O, A, B, C, P, f, D, E, n, g, o, p, F int32
	var Q, R, G, H, I, q, J, K, h int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = l3 - r + 1
	if s < l2 {
		goto c
	}
	b = s
d:
	t = l4 - r
	if b <= t {
		goto e
	}
f:
	return
c:
	b = l2
	goto d
e:
	u = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b
	j = b<<(uint(u)%32) + l1 + 2
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = 1
	w = l1 + c<<(uint(v)%32)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	e = c + v
	k = j
	x = L
	y = e
h:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	l = N + x*37
	z = y + 1
	if z < d+c {
		k = k + 2
		x = l
		y = z
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = l << (uint(O) % 32)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 1
	P = base.I32_rem_u_s(l, B-C)
	f = P + C
	D = *(*int32)(unsafe.Add(a, uint32(i+f<<2)))
	if D == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = D
	g = f
j:
	if n&(E^-1) != A {
		goto a
	}
	if 0 < d {
		goto k
	}
	if d == 0 {
		h = g
		goto b
	}
a:
	q = base.I32_rem_s(g+f, B)
	J = *(*int32)(unsafe.Add(a, uint32(i+q<<2)))
	if J != 0 {
		n = J
		g = q
		goto j
	}
	K = q
l:
	h = K ^ -1
b:
	if h < 0 {
		goto m
	}
n:
	if e != t+u {
		c = e
		j = j + 2
		goto g
	}
	goto f
i:
	K = f
	goto l
k:
	o = l1 + n&E<<1 - 2
	p = w
	F = d + 1
o:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if Q != R {
		goto a
	}
	G = 2
	H = 1
	I = F - H
	if H < I {
		o = o + G
		p = p + G
		F = I
		goto o
	}
	h = g
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(i+(h^-1)<<2))) = int32(int64(e) | int64(A))
	goto n
}
func Fn26800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, aJ, b, aK, V, aL, aM, aN, aO, aP, aQ, aR, t, u, aS, W int32
	var aT, A, X, aU, B, C, aV, D, f, Y, j, v, Z, aW, w, aa int32
	var c, ab, aX, ac, aY, aZ, a0, k, l, ad, h, ae, d, af, ag, E int32
	var ah, ai, aj, ak, a1, al, a2, a3, F, am, an, ao, a4, ap, a5, a6 int32
	var n, aq, g, a7, G, a8, ar, as, x, a9, ba, at, H, bb, e, bc int32
	var o, i, I, au, av, aw, ax, ay, az, aA, J, aB, aC, K, aD, bd int32
	var p, L, aE, be, q, bf, N, O, P, aF, Q, aG, aH, R, aI, S int32
	var T, y, U, r, s, bg, bh int32
	_ = bg
	z = 0
	aJ = m.G0
	b = aJ - 192
	m.G0 = b
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	V = Fn25689(m, b+124)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 0 < aM {
		s = z
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, V, l1, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	if aP != 0 {
		goto p
	}
	if l1 < 0 {
		s = z
		goto b
	}
	c = l1
k:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if uint32(c) <= 55295 {
		goto q
	}
	if uint32(c) <= 65535 {
		goto r
	}
	if 1114111 < uint32(c) {
		k = 3596
		goto c
	}
	if 919551 < uint32(c) {
		k = 13540
		goto c
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[193]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aZ<<1)+uint32(_consts[194]))))
	k = c&31 + a0<<2
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[194]))))
	if l&8 == 0 {
		goto s
	}
	ad = int32(uint32(l)>>3) & 8190
	h = ad + 24077218
	ae = int32(*(*int16)(unsafe.Add(a, uint32(ad)+uint32(_consts[195]))))
	d = ae & 65535
	if ae < 0 {
		goto t
	}
	if d&128 == 0 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d&127)+uint32(_consts[196]))))
	ag = 2
	if d&256 != 0 {
		goto u
	}
	E = h + af<<1
v:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	ai = int32(uint32(ah)>>4) & 15
	if ai == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + ah&15<<1 + 2
	g = ai
a:
	s = base.B2i32(0 <= g)
b:
	bg = Fn26714(m, b+128)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		m.G0 = b + 192
		return s
	}
g:
	return 0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ar = base.I32_extend16_s(w)
	if ar < 0 {
		goto w
	}
	as = ar >> 5
x:
	x = Fn26939(m, 1, b, 62, G, as, 18130, b+124)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 0 < ba {
		s = aa
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	H = base.I32_extend16_s(at)
	if at&17 != 0 {
		e = 0
		goto l
	}
	if H&2 != 0 {
		e = b + 134
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e = bb
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H < 0 {
		goto y
	}
	o = H >> 5
z:
	i = 0
	if e == i {
		r = i
		goto d
	}
	if o < -1 {
		r = i
		goto d
	}
	if b == 0 {
		r = i
		goto d
	}
	if x < -1 {
		r = i
		goto d
	}
	if x&o < 0 {
		goto A
	}
	if o < 0 {
		goto B
	}
	p = o
C:
	if x < 0 {
		goto D
	}
	q = x
E:
	bf = base.B2i32(p < q)
	N = base.B2i32(q < p) - bf
	if e == b {
		y = N
		goto j
	}
	if p < q {
		goto F
	}
	O = q
G:
	if O == 0 {
		y = N
		goto j
	}
	P = b
	aF = O << 1
	Q = e
H:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aG == aH {
		goto I
	}
	S = aH
	T = aG
m:
	y = T&65535 - S
j:
	U = y
n:
	r = U
d:
	s = base.B2i32(r != 0)
	goto b
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = a7
	goto i
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	t = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if t < 0 {
		goto K
	}
	u = t >> 5
L:
	if u == 1 {
		goto M
	}
	if u <= 2 {
		goto N
	}
	w = t
O:
	aa = 0
	if w&17 != 0 {
		G = aa
		goto i
	}
	if w&2 == 0 {
		goto J
	}
	G = b + 134
	goto i
K:
	u = aR
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t&2 != 0 {
		goto P
	}
	W = aS
Q:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	c = aT
	goto k
P:
	W = b + 134
	goto Q
N:
	A = b + 128
	X = 0
	aU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if B < X {
		goto R
	}
	C = B >> 5
S:
	if uint32(C) <= uint32(X) {
		j = 65535
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if B&2 != 0 {
		goto T
	}
	D = aV
U:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D+0))))
	if f&63488 != 55296 {
		j = f
		goto e
	}
	if f&1024 == 0 {
		goto V
	}
	j = f
e:
	v = j
W:
	if 0 <= v {
		goto X
	}
Y:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	w = aW
	goto O
R:
	C = aU
	goto S
T:
	D = b + 134
	goto U
V:
	if 1 == C {
		j = f
		goto e
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if Y&64512 != 56320 {
		j = f
		goto e
	}
	v = f<<10 + Y - 56613888
	goto W
X:
	if uint32(v) < 65536 {
		goto Z
	}
	Z = 2
aa:
	if u == Z {
		c = v
		goto k
	}
	goto Y
Z:
	Z = 1
	goto aa
ab:
	g = c ^ -1
	goto a
f:
	if n == c {
		goto ac
	}
	aq = ab
ad:
	g = aq ^ n
	goto a
q:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[194]))))
	k = c&31 + aX<<2
	goto c
r:
	if uint32(c) < 56320 {
		goto ae
	}
	ac = 0
af:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ac)+uint32(_consts[194]))))
	k = c&31 + aY<<2
	goto c
ae:
	ac = 640
	goto af
s:
	if l&2 == 0 {
		n = c
		goto f
	}
	n = c + base.I32_extend16_s(l)>>7
	goto f
h:
	if d&512 != 0 {
		goto ag
	}
	if l&2 == 0 {
		goto o
	}
	if d&16 == 0 {
		goto o
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[196]))))
	ak = 0
	if d&256 == ak {
		goto ah
	}
	al = h + aj<<2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	F = a2<<16 | a3
ai:
	if d&1024 != 0 {
		goto aj
	}
	am = F
ak:
	g = am + c
	goto a
t:
	if c == 73 {
		goto al
	}
	if c != 304 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 24075568
	g = 2
	goto a
al:
	g = 105
	goto a
u:
	E = h + af<<(uint(ag)%32) + ag
	goto v
ag:
	g = c ^ -1
	goto a
o:
	if d&2 != 0 {
		goto am
	}
	if d&1 == 0 {
		goto ab
	}
	an = 0
an:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(an)%32))^int64(int32(-1)))&d)+uint32(_consts[196]))))
	if d&256 == 0 {
		goto ao
	}
	ap = h + ao<<2
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	n = a5<<16 | a6
	goto f
ah:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(h+aj<<1))))
	F = a1
	goto ai
aj:
	am = ak - F
	goto ak
am:
	an = 1
	goto an
ao:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(h+ao<<1))))
	n = a4
	goto f
ac:
	aq = -1
	goto ad
w:
	as = a8
	goto x
y:
	o = bc
	goto z
A:
	if e == b {
		U = 0
		goto n
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if I != au {
		S = au
		T = I
		goto m
	}
	av = b
	aw = e
	ax = I
ap:
	ay = 0
	if ax&65535 == ay {
		U = ay
		goto n
	}
	az = 2
	aA = aw + az
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	aB = av + az
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if J == aC {
		av = aB
		aw = aA
		ax = J
		goto ap
	}
	S = aC
	T = J
	goto m
B:
	K = i
aq:
	aD = K + 2
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e+K))))
	if bd != 0 {
		K = aD
		goto aq
	}
	p = (aD - 2) >> 1
	goto C
D:
	L = 0
ar:
	aE = L + 2
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b+L))))
	if be != 0 {
		L = aE
		goto ar
	}
	q = (aE - 2) >> 1
	goto E
F:
	O = p
	goto G
I:
	R = 2
	aI = aF - R
	if aI != 0 {
		P = P + R
		aF = aI
		Q = Q + R
		goto H
	}
	y = N
	goto j
}
func Fn26993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, j, k, l, d, r, s, g, t, n, u, v, f, w, x, y int32
	var o, z, A, b, B, h, C, p, i, e int32
	var c int64
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < q {
		e = l0
		goto a
	}
	if l0 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 878368812 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&4 == 0 {
		f = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if n == 0 {
		f = g
		goto d
	}
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f & -5
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 <= w {
		b = l0
		goto c
	}
	if f&2 != 0 {
		goto g
	}
h:
	o = Fn25472(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A | 2
	b = l0
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		e = b
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C | 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == h {
		e = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i <= 0 {
		e = b
		goto a
	}
	if i == 0 {
		e = b
		goto a
	}
	base.MemoryFill(m, p, int32(0), i)
	e = b
a:
	return e
e:
	j = 0
	if j < l1 {
		goto j
	}
	k = j
k:
	l = k + 112
	d = Fn25472(m, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
j:
	k = l1
	goto k
b:
	return 0
l:
	base.MemoryCopy(m, d, int32(24330256), int32(112))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	if l <= 0 {
		b = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 112
	b = d
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return l0
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25474(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
}
func Fn27746(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var q, v, r, J, j, n, a, o, b, w, k, s, K, t, u, p int32
	var L, N, x, O, l, f, g, y, z, A, c, d, h, B, C, D int32
	var E, F, G, H, i, I int32
	_ = K
	q = 0
	if l0 == q {
		goto e
	}
	v = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	if v == 0 {
		goto f
	}
	I = v
g:
	return I
e:
	return 1
f:
	r = int32(*(*uint16)(unsafe.Add(e, uint32(l0)+4)))
	if r == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(e, uint32(l0)))
	j = 0
	n = 1
	a = q
i:
	o = j + J
	b = int32(*(*uint8)(unsafe.Add(e, uint32(o))))
	if 0 <= base.I32_extend8_s(b) {
		goto j
	}
	k = 1
	s = 0
	K = base.B2i32(b&224 == 192)
	if b&224 == 192 {
		t = s
		u = k
		goto d
	}
	if b&240 == 224 {
		goto k
	}
	if b&248 != 240 {
		goto l
	}
	t = s
	u = 3
d:
	p = u + j
	if uint32(r) <= uint32(p) {
		goto m
	}
	L = int32(*(*int8)(unsafe.Add(e, uint32(o)+1)))
	if -64 <= L {
		goto n
	}
	if b&224 == 192 {
		goto o
	}
	N = int32(*(*int8)(unsafe.Add(e, uint32(o)+2)))
	if -65 < N {
		goto p
	}
	if t != 0 {
		goto q
	}
	x = 0
	O = int32(*(*int8)(unsafe.Add(e, uint32(o)+3)))
	if -64 <= O {
		c = x
		d = a
		h = k
		goto a
	}
	l = p
	f = x
	g = a
b:
	y = l + 1
	if uint32(y) < uint32(r) {
		j = y
		n = f
		a = g
		goto i
	}
	z = f
	A = g
r:
	c = z
	d = A
	h = 0
a:
	switch l1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3:
		goto u
	default:
		i = 4
	case 5:
		goto v
	}
c:
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = i
	I = i
	goto g
h:
	z = 1
	A = q
	goto r
j:
	if 31 < uint32(b) {
		l = j
		f = n
		g = a
		goto b
	}
	if int32(1)<<(uint(b)%32)&9728 != 0 {
		goto w
	}
	w = 0
x:
	if w != 0 {
		l = j
		f = n
		g = a
		goto b
	}
	l = j
	f = n
	g = 1
	goto b
w:
	w = base.B2i32(uint32(b) <= 13)
	goto x
k:
	t = 1
	u = 2
	goto d
l:
	c = s
	d = a
	h = k
	goto a
m:
	c = 0
	d = a
	h = k
	goto a
n:
	c = 0
	d = a
	h = k
	goto a
o:
	l = p
	f = 0
	g = a
	goto b
p:
	c = 0
	d = a
	h = k
	goto a
q:
	l = p
	f = 0
	g = a
	goto b
v:
	i = 5
	goto c
s:
	E = 1
	if (c^-1|d)&E == 0 {
		i = E
		goto c
	}
	F = 4
	if c&d != 0 {
		goto y
	}
	G = 3
z:
	if h != 0 {
		goto A
	}
	H = G
B:
	i = H
	goto c
t:
	if d != 0 {
		goto C
	}
	C = 1
D:
	if c != 0 {
		goto E
	}
	D = 5
F:
	i = D
	goto c
u:
	if h != 0 {
		goto G
	}
	B = 2
H:
	i = B
	goto c
G:
	B = 5
	goto H
C:
	C = 5
	goto D
E:
	D = C
	goto F
y:
	G = F
	goto z
A:
	H = F
	goto B
}
func Fn27921(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
