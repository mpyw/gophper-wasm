//go:build !arm64 && !amd64

package p141

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p140"
	"math"
	"unsafe"
)

func Fn316(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var t, R, S, h, u, i, v, w, x, e int64
	var c, T, y, U, V, d, j, W, z, X, A, Y, Z, aa, B, k int32
	var C, l, f, n, ab, D, E, o, F, G, p, q, H, I, J, K int32
	var b, L, ac, g, ad, N, ae, af, r, O, P, s, ag, Q int32
	t = 0
	if l1&3 != t {
		c = 0
		goto b
	}
	R = base.I64_rem_s(l1, int64(100))
	if R != 0 {
		c = 1
		goto b
	}
	S = base.I64_rem_s(l1, int64(400))
	c = base.B2i32(S == 0)
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch T - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = t
	}
a:
	return e
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(d < 3)))
	W = base.I32_div_s(j, int32(400))
	z = base.I32_rem_s(j, int32(100))
	X = base.I32_div_s(j, int32(-100))
	A = 1
	Y = base.I32_rem_s(d+9, int32(12))
	Z = base.I32_div_s(base.I32_extend16_s(Y*26+24), int32(10))
	aa = base.I32_div_s(base.I32_extend8_s(z), int32(4))
	B = 7
	k = base.I32_rem_s(W+z+X<<(uint(A)%32)+base.I32_extend16_s(Z+A)+base.I32_extend8_s(aa), B)
	if k < 0 {
		goto g
	}
	C = k
h:
	l = V - C
	if l < 0 {
		goto i
	}
	f = l
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 2 {
		p = f
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c*48+d<<2)+uint32(_consts[0])))
	D = 7
	E = n - 1
	o = f
k:
	F = o + 7
	if ab <= F {
		p = o
		goto c
	}
	G = E - 1
	if G != 0 {
		E = G
		o = F
		goto k
	}
	p = f + n*D - D
c:
	h = base.I64_extend_i32_s(p * 86400)
	q = d - 1
	if q <= 0 {
		e = h
		goto a
	}
	H = 3
	I = q & H
	J = c * 48
	K = 0
	if uint32(H) <= uint32(d-2) {
		goto l
	}
	O = K
	v = h
m:
	P = I
	s = J + O<<2 + 9748272
	w = v
n:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	x = w + base.I64_extend_i32_s(ag*86400)
	Q = P - 1
	if Q != 0 {
		P = Q
		s = s + 4
		w = x
		goto n
	}
	e = x
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return base.I64_extend_i32_s(U * 86400)
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return (base.I64_extend_i32_u(c&base.B2i32(59 < y)) + base.I64_extend_i32_s(y-1)) * 86400
g:
	C = k + B
	goto h
i:
	f = l + 7
	goto j
l:
	b = J + 9748272
	L = K
	u = h
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = 86400
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b+N)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	i = base.I64_extend_i32_s(ac*g) + (base.I64_extend_i32_s(ad*g) + (base.I64_extend_i32_s(ae*g) + (u + base.I64_extend_i32_s(af*g))))
	r = L + N
	if q&2147483644 != r {
		b = b + 16
		L = r
		u = i
		goto o
	}
	if I == 0 {
		e = i
		goto a
	}
	O = r
	v = i
	goto m
}
func Fn396(m *base.Module, l0 int32) {
	a := m.M
	var h, i, e, b, z, l, n, o, A, p, B, C, q, D, E, F int32
	var G, H, I, J, K, j, f, c, L, r, s, t, N, u, O, P int32
	var Q, R, S, k, g, d, T, v, w, x, U, y, V, W int32
	_, _, _ = B, O, V
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch h - 5 {
	case 0:
		goto h
	default:
	case 4, 8:
		goto b
	}
	if h != 18 {
		goto i
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn366(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 1 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R != 9 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
d:
	Fn368(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
b:
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto p
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != 0 {
		goto b
	}
	Fn368(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
p:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto q
	}
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 0 {
		goto s
	}
t:
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p == 0 {
		goto c
	}
	B = Fn367(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto t
a:
	return
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g != 0 {
		goto v
	}
	if h != 9 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != 0 {
		goto u
	}
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn366(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto A
	}
B:
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 0 {
		goto d
	}
	O = Fn367(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	Fn368(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto o
v:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	if v != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto C
	}
D:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		goto E
	}
F:
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto b
	}
	V = Fn367(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	return
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto x
}
func Fn466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, t, Q, f, R, c, u, p, b, g, S, v, T, q, r, w int32
	var x, y, h, z, i, A, U, V, B, W, C, X, D, Y, Z, aa int32
	var E, j, e, ab, F, ac, ad, G, ae, s, af, H, ag, I, k, ah int32
	var ai, aj, ak, al, l, am, an, ao, ap, J, aq, K, L, ar, d, N int32
	var as, n, at, au, O, av, aw, ax, ay, P, az int32
	_, _ = am, ax
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto g
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 8 {
		goto h
	}
	B = u
i:
	if B&255 == 6 {
		goto j
	}
	C = Fn9542(m, c, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C != 0 {
		E = C
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if D == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9525(m, 5, 1, Z+16, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 1, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
b:
	if t == 1 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab&254 == 2 {
		goto c
	}
	F = l0 - -64
	ac = Fn9545(m, F, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 2 {
		goto c
	}
	G = 2
	Fn9525(m, 9, G, 0, G, F)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
e:
	j = 0
	e = E
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		j = p
		e = o
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g == b {
		j = p
		e = o
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S&1 != 0 {
		goto l
	}
	y = g
m:
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == b)
	if h == b {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto m
	}
	i = z
d:
	A = i
n:
	if A != 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	B = V
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+288))
	q = T
	r = v - 1
q:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	x = base.B2i32(w == b)
	if w == b {
		i = x
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto q
	}
	i = x
	goto d
p:
	A = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	j = U
	e = o
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	E = W
	goto e
k:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
c:
	s = Fn525(m, j, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if s == 0 {
		goto r
	}
	H = Fn16871(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = 0
	k = Fn14229(m, 23329356)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k == 0 {
		l = I
		goto f
	}
	ai = Fn16123(m, k, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		l = I
		goto f
	}
	ak = Fn551(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
f:
	am = Fn14230(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15598(m, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
t:
	if l == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = Fn9569(m, l1, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(P-4))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(P-8))) = l
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
s:
	Fn17021(m, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
u:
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
v:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if K == 0 {
		goto x
	}
	d = K
y:
	N = J
z:
	as = *(*int32)(unsafe.Add(a, uint32(d)+64))
	n = base.I32_rem_s(as+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = n
	at = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if at == n {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d+n<<2))) = N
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
	*(*int32)(unsafe.Add(a, _consts[3])) = L
	d = L
	goto y
A:
	au = base.I32_rem_s(base.I32_extend8_s(n+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = au
	goto B
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, h, u, v, b, w, c, x, i, y, z, j, A, B int32
	var d, C, e, D, k, E, l, F, G, n, H, I, J, K, f, L int32
	var g, N, o, O, p int32
	var q int64
	var P float64
	r = Fn20023(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 4:
		p = 1
		goto f
	}
	l = Fn20020(m, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	f = Fn20021(m, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = Fn9485(m, f&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	o = g + 16
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(O)
b:
	p = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p
	return
e:
	j = Fn19927(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	d = Fn20021(m, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(E)
	goto b
d:
	P = Fn20022(m, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = P
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 5
	return
c:
	q = Fn19906(m, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint64(q-2147483648) <= 18446744069414584319 {
		goto m
	}
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	return
a:
	return
m:
	h = Fn19927(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	b = Fn20021(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9485(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(y)
	goto b
n:
	Fn692(m, l0, 7, 8397228, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	return
o:
	base.MemoryCopy(m, i, h, b)
	goto p
j:
	Fn692(m, l0, 7, 8397228, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	return
k:
	base.MemoryCopy(m, k, j, d)
	goto l
g:
	if l1 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = G
r:
	H = Fn20103(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 7 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	return
q:
	n = 0
	goto r
s:
	Fn692(m, l0, 7, 8397228, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	return
h:
	base.MemoryCopy(m, o, l, f)
	goto i
}
func Fn849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, K, b, k, L, d, N, O, l, n, P, e, f, Q, R, o int32
	var p, S, g, q, h, r, s, t, T, U, u, V, v, W, i, w int32
	var x, X, j, y, Y, Z, aa, z, ab, A, ac, ad, ae, af, ag, ah int32
	var ai, aj, B, C, D, E, F, G, H, I, J, ak int32
	c = 0
	K = m.G0
	b = K - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto h
	}
	d = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	l = 1
	n = Fn9542(m, d, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n == 0 {
		B = d
		C = l
		goto d
	}
	e = n
j:
	f = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto k
	}
	o = 2
	p = Fn9542(m, f, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		B = f
		C = o
		goto d
	}
	g = p
l:
	q = 25531780
	if k == 2 {
		i = q
		goto b
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	v = u
n:
	if 0 <= v {
		i = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9525(m, J, H, 0, I, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
h:
	Fn9524(m, 2, 3)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		G = c
		H = c
		I = 0
		J = 1
		goto f
	}
a:
	return
g:
	G = D
	H = E
	I = F
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	e = O
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = R
	goto l
b:
	w = 16
	*(*int32)(unsafe.Add(a, _consts[5])) = b + w
	x = e + w
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	y = 0
	Y = Fn905(m, b+280, x, x+X, j, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto o
	}
	z = g + 16
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ac = Fn905(m, b+276, z, z+ab, j, A, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ah = Fn876(m, af, ag, j, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
c:
	Fn890(m, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn890(m, b+276)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = 0
	goto e
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+284))
	v = V
	goto n
m:
	s = 1
	if r == s {
		goto r
	}
	t = 3
	T = Fn9548(m, h, b+284, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	D = h
	E = t
	F = s
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = q
	goto b
o:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
p:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, ay, b, B, C, az, aA, s, D, E, F, G, aB, aC, aD, l int32
	var t, aE, H, u, I, J, f, K, L, v, aF, aG, aH, aI, aJ, j int32
	var N, k, aK, aL, O, aM, n, P, aN, Q, R, aO, S, T, U, e int32
	var aP, aQ, g, aR, w, aS, V, o, x, aT, W, aU, aV, X, p, Y int32
	var aW, h, i, Z, aX, y, aa, ab, aY, ac, aZ, ad, ae, af, q, ag int32
	var r, ah, ai, aj, ak, al, am, c, d, an, ao, ap, aq, ar, as, at int32
	var au, a0, av, z, aw, a1 int32
	var ax, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	A = 0
	ay = m.G0
	b = ay - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(B) {
		goto i
	}
	if B == 0 {
		goto j
	}
	s = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 4 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	l = G
	t = 0
e:
	if l < 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != 0 {
		u = H
		goto f
	}
	J = H
	f = l
	K = 0
m:
	L = 8
	v = *(*int32)(unsafe.Add(a, uint32(J-L)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	aG = Fn904(m, b+L, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(f) < uint32(N) {
		goto o
	}
	k = N
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	if k == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	O = aK + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(O+k-1))))
	if aM != 0 {
		goto c
	}
	n = k - 1
q:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	P = n - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(P+O))))
	if aN != 0 {
		goto c
	}
	if n != 0 {
		n = P
		goto q
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto r
	}
	U = f
s:
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = Fn9485(m, (aP-int32(uint32(aQ^-1)>>30)&1)<<4 - -64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(g))) = ax
	w = g + 16
	Fn11593(m, w, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = V
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == V {
		goto d
	}
	x = g + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if aT&2 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if W == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+W)))
	X = aV
t:
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = p + o<<4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aW != 1 {
		goto u
	}
	af = o & 3
	if af != 0 {
		goto v
	}
	al = x
	am = p
w:
	if uint32((o-1)&268435455) < 3 {
		goto d
	}
	c = al
	d = am
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	an = 24
	a6 = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = a6
	ao = 16
	a7 = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = a7
	ap = 40
	a8 = *(*int64)(unsafe.Add(a, uint32(d+ap)))
	*(*int64)(unsafe.Add(a, uint32(c+ap))) = a8
	aq = 32
	a9 = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = a9
	ar = 48
	ba = *(*int64)(unsafe.Add(a, uint32(d+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = ba
	as = 56
	bb = *(*int64)(unsafe.Add(a, uint32(d+as)))
	*(*int64)(unsafe.Add(a, uint32(c+as))) = bb
	at = -64
	au = d - at
	if au != Y {
		c = c - at
		d = au
		goto x
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 16
	return
h:
	Fn9525(m, aw, z, 0, z, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
i:
	C = 1
	Fn9524(m, 0, C)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		av = 0
		z = A
		aw = C
		goto h
	}
a:
	return
y:
	Fn11873(m, 8843552, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if 2147483638 <= uint32(I) {
		goto y
	}
	J = u
	f = I + 10
	K = 1
	goto m
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = aA
	goto f
z:
	aB = Fn9548(m, s, b+12, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		av = s
		z = E
		aw = 9
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = aD
	t = 0
	goto e
k:
	E = 1
	if D != E {
		goto z
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	l = F
	t = 1
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 1, 8958312, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
n:
	Fn11873(m, 9210934, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn890(m, b+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
o:
	k = f
	goto p
r:
	R = 10
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = f - aO
	if uint32(R) <= uint32(S) {
		goto A
	}
	T = S
B:
	U = f - T
	goto s
A:
	T = R
	goto B
g:
	X = e + 32
	goto t
u:
	h = x
	i = p
C:
	Z = 4
	aX = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(i+aa)))
	*(*int32)(unsafe.Add(a, uint32(h+aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(h+Z))) = aX
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if ab&65280 != 0 {
		goto D
	}
E:
	ac = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(i+ac)))
	*(*int32)(unsafe.Add(a, uint32(h+ac))) = aZ
	ad = 16
	ae = i + ad
	if ae != Y {
		h = h + ad
		i = ae
		goto C
	}
	goto d
D:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY + 1
	goto E
v:
	q = x
	ag = af
	r = p
F:
	a2 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = a3
	ah = 16
	ai = q + ah
	aj = r + ah
	ak = ag - 1
	if ak != 0 {
		q = ai
		ag = ak
		r = aj
		goto F
	}
	al = ai
	am = aj
	goto w
}
func Fn981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, q, h, r, s, t, u, i, v, w, x, y, z, A, d int32
	var B, C, D, E, F, j, G, H, I, J, K, L, N, O, e, P int32
	var Q, R, S, T, k, U, V, W, X, l, n, Y, Z, aa, f, ab int32
	var ac, ad, ae, af, o, ag, ah, ai, aj, g, p, ak, al, am int32
	_, _, _, _ = z, N, Z, al
	c = m.G0
	b = c + -64
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if q == 0 {
		goto e
	}
	h = l0 + 24
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = Fn11504(m, h, 0, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	if l1 != 0 {
		goto g
	}
h:
	Fn11796(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = Fn21860(m, x, 10037, c+-16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = Fn11504(m, d+32, 0, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	if l1 != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, H+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	N = Fn21860(m, L, 10009, c+-32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = Fn11504(m, e+40, 0, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto c
	}
	if l1 != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11796(m, V+40)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Z = Fn21860(m, Y, 10029, c+-48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if ab == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = Fn11504(m, f+40, 0, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	if l1 != 0 {
		goto m
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11796(m, ah+40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	al = Fn21860(m, ak, 10001, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
a:
	return
g:
	i = 0
	Fn8924(m, i, 2, 8581709, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
i:
	j = 0
	Fn8924(m, j, 2, 8472614, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	k = 0
	Fn8924(m, k, 2, 8472491, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	o = 0
	Fn8924(m, o, 2, 8472556, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, h, J, u, K, i, L, n, c, N, O, j, P, v, Q, o int32
	var p, w, x, y, k, z, l, A, R, q, S, T, U, r, V, W int32
	var B, X, Y, s, t, C, e, Z, D, b, E, aa, ab, F, ac, ad int32
	var ae, af, ag, G, d, f, g, ah, H, ai, aj int32
	I = m.G0
	h = I - 16
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 2 {
		goto g
	}
	n = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto h
	}
	q = c
i:
	if q == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9525(m, 3, 1, T+16, 0, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
g:
	u = 2
	Fn9524(m, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
c:
	r = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 6 {
		goto k
	}
	B = Fn9542(m, r, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if B != 0 {
		s = B
		goto f
	}
	Fn9525(m, 9, 2, 0, 4, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if j == c {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto l
	}
	y = j
m:
	k = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(k == c)
	if k == c {
		l = z
		goto d
	}
	if k != 0 {
		y = k
		goto m
	}
	l = z
d:
	A = l
n:
	if A != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	q = R
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if v == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+288))
	o = Q
	p = v - 1
p:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(w == c)
	if w == c {
		l = x
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto p
	}
	l = x
	goto d
o:
	A = 0
	goto n
j:
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t < 0 {
		goto q
	}
	C = h + 12
	e = 0
	Z = m.G0
	D = 16
	b = Z - D
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = s + D
	if E == e {
		d = e
		goto e
	}
	if t < 0 {
		d = e
		goto e
	}
	aa = Fn21476(m, E, t, b+12, b+8, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto r
	}
	G = e
s:
	d = G
e:
	m.G0 = b + 16
	if d != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	s = W
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	if C != 0 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = ag
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= F {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[ae].(func(*base.Module, int32))(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(C))) = F & 2147483647
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ac
	goto e
t:
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = Fn9485(m, f&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = g + 16
	if f != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f+H))) = uint8(ai)
	Fn21401(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
x:
	base.MemoryCopy(m, H, d, f)
	goto y
}
func Fn1852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, d, T, z, U, g, V, h, c, W, X, i, Y, A, Z, q int32
	var r, B, C, D, j, E, k, F, aa, s, ab, ac, ad, t, ae, af int32
	var ag, G, ah, ai, l, u, n, aj, v, H, ak, al, e, o, I, J int32
	var am, an, f, ao, ap, aq, w, K, p, ar, as, L, at, x, y, au int32
	var av, aw, N, O, ax, P, Q, ay, az, aA, R, b, aB int32
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 2 {
		goto g
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 8 {
		goto h
	}
	s = c
i:
	if s == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn9525(m, 3, 1, ac+16, 0, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
g:
	z = 2
	Fn9524(m, z, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto c
	}
a:
	return
d:
	t = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae != 7 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if G == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(ai-8)))
	u = 0
	n = Fn9488(m, G, 4, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if H != 0 {
		goto m
	}
	p = u
n:
	ar = Fn2084(m, 4, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if L != 0 {
		goto o
	}
p:
	x = p << 2
	y = Fn9497(m, x)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = y
	if y == 0 {
		goto f
	}
	if x != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = p
f:
	Fn9438(m, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
h:
	if c == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if i == c {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y&1 != 0 {
		goto s
	}
	D = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == c)
	if j == c {
		k = E
		goto e
	}
	if j != 0 {
		D = j
		goto t
	}
	k = E
e:
	F = k
u:
	if F != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	s = aa
	goto i
s:
	A = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if A == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = Z
	r = A - 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = base.B2i32(B == c)
	if B == c {
		k = C
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto w
	}
	k = C
	goto e
v:
	F = 0
	goto u
j:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
k:
	Fn9525(m, 9, 2, 0, 6, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
l:
	Fn9538(m, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
x:
	Fn9438(m, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 10 {
		goto y
	}
	P = f
	Q = N
z:
	switch Q&255 - 2 {
	case 0, 1, 16:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8, 9, 13, 15:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 14:
		goto L
	case 17:
		goto M
	default:
		R = 8710061
	}
N:
	b = R
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn9532(m, 2, 8678041, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
m:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+8))
	al = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e = al
	o = u
	I = H
O:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J != 0 {
		goto P
	}
	w = o
Q:
	K = I - 1
	if K != 0 {
		e = e + (ak<<1&8 ^ 24)
		o = w
		I = K
		goto O
	}
	p = w
	goto n
P:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(am)
	if J == 10 {
		goto R
	}
	f = e
S:
	ao = Fn11630(m, f, d+15)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if aq != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = ao
	w = o + 1
	goto Q
R:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	f = an + 8
	goto S
o:
	Fn9438(m, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto p
q:
	base.MemoryCopy(m, y, n, x)
	goto r
A:
	R = 8704188
	goto N
H:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b = 8493834
	goto b
L:
	b = 8894789
	goto b
K:
	b = 8890053
	goto b
E:
	b = 8414624
	goto b
J:
	b = 8837936
	goto b
I:
	b = 8838188
	goto b
G:
	b = 8868385
	goto b
D:
	b = 8757634
	goto b
C:
	b = 8493975
	goto b
B:
	b = 8459706
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b = aA + 16
	goto b
y:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	Q = ax
	goto z
}
func Fn1904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, z, Q, g, R, h, c, S, T, i, U, A, V, l int32
	var n, B, C, D, j, E, k, F, W, o, X, Y, Z, p, aa, ab int32
	var ac, ad, G, ae, q, af, ag, ah, ai, H, aj, r, ak, al, am, an int32
	var I, ao, s, ap, t, aq, u, ar, as, d, J, at, e, v, w, au int32
	var K, x, f, L, N, y int32
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 4 {
		goto h
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto i
	}
	o = c
j:
	if o == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, Y+16, 0, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
h:
	z = 4
	Fn9524(m, z, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	return
c:
	p = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto l
	}
	ac = Fn9548(m, p, b+44, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	G = 0
	Fn9525(m, 9, 2, G, G, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if i == c {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&1 != 0 {
		goto m
	}
	D = i
n:
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == c)
	if j == c {
		k = E
		goto d
	}
	if j != 0 {
		D = j
		goto n
	}
	k = E
d:
	F = k
o:
	if F != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	o = W
	goto j
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if A == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+288))
	l = V
	n = A - 1
q:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = base.B2i32(B == c)
	if B == c {
		k = C
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto q
	}
	k = C
	goto d
p:
	F = 0
	goto o
k:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	q = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if af == 4 {
		goto r
	}
	ah = Fn9548(m, q, b+40, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	H = 0
	Fn9525(m, 9, 3, H, H, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	goto e
f:
	r = l0 + 96
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ak == 4 {
		goto s
	}
	am = Fn9548(m, r, b+36, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	I = 0
	Fn9525(m, 9, 4, I, I, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 256 <= uint32(s) {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 256 <= uint32(t) {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 256 <= uint32(u) {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(as-8)))
	J = 0
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if at == J {
		goto w
	}
	y = t<<8 + s<<16 + u
x:
	if y < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 2, 9236711, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < e {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + 1
	x = e
B:
	f = d + x<<2
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(f+16))) = s
	*(*int32)(unsafe.Add(a, uint32(f+2064))) = u
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(f+3088))) = L
	N = x
C:
	y = N
	goto x
z:
	v = d + 3088
	w = J
D:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au != 0 {
		goto E
	}
	K = w + 1
	if e != K {
		v = v + 4
		w = K
		goto D
	}
	if e == 256 {
		N = -1
		goto C
	}
	goto A
E:
	x = w
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2139(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, I, h, d, p, J, q, b, r, K, L, i, N, s, O int32
	var j, k, t, u, e, P, Q, R, S, v, w, x, y, l, z, T int32
	var U, V, A, W, X, B, C, D, f, Y, Z, aa, ab, n, E, ac int32
	var ad, ae, F, af, G, ag, H, c int32
	g = 0
	if l0 == g {
		c = g
		goto b
	}
	o = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if I == o {
		c = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = Fn9498(m, d, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = p
	q = 0
	if p == q {
		c = q
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = 4294967296
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if D < B {
		c = C
		goto b
	}
	f = l0 + D&255<<2
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+1040))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+2064))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = Y<<16 + Z<<24 + aa<<8 + ab
	return 1
b:
	return c
a:
	return 0
e:
	if b != 0 {
		goto f
	}
	G = s
g:
	Fn9438(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = H
	c = H
	goto b
c:
	b = g
h:
	r = b << 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(r+K)))
	i = Fn9497(m, h<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(s+r))) = i
	if i == 0 {
		goto e
	}
	if h != 0 {
		goto i
	}
j:
	y = b + 1
	if y != d {
		b = y
		goto h
	}
	l = 0
	z = d
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T+l)))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = z - 1
	if A != 0 {
		l = l + 4
		z = A
		goto k
	}
	goto d
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	j = i
	k = L
	t = h
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != O {
		goto m
	}
	v = 2130706432
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	w = 1
	x = t - w
	if x != 0 {
		j = j + 4
		k = k + w
		t = x
		goto l
	}
	goto j
m:
	e = u << 2
	P = *(*int32)(unsafe.Add(a, uint32(l0+16+e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+(l0+6200))))
	R = *(*int32)(unsafe.Add(a, uint32(e+(l0+1040))))
	S = *(*int32)(unsafe.Add(a, uint32(e+(l0+2064))))
	v = P<<16 + Q<<24 + R<<8 + S
	goto n
f:
	n = 0
	E = b
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	Fn9438(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = E - 1
	if F != 0 {
		n = n + 4
		E = F
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	G = af
	goto g
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, p, C, q, c, D, l, r, E, F, G, d, e, f, H, I int32
	var J, K, L, N, g, s, O, P, Q, R, b, t, u, v, w, S int32
	var h, i, j, x, T, y, U, z, V, A, n, k, o int32
	if l1 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = B + l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C | base.B2i32(uint32(q) < uint32(l2|p))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(c+l2) <= uint32(q) {
		goto b
	}
	l = l1 + l2
	if c != 0 {
		goto c
	}
	g = l1
d:
	s = l - 16
	if uint32(g) <= uint32(s) {
		goto e
	}
	k = g
f:
	if uint32(l) <= uint32(k) {
		goto a
	}
	o = l - k
	if o != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
a:
	return
b:
	if l2 != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D + l2
	return
i:
	base.MemoryCopy(m, l0+c+24, l1, l2)
	goto j
c:
	r = 16 - c
	if r != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = -2048144777
	e = 13
	f = -1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotl(F+G*d, e) * f
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotl(H+I*d, e) * f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_rotl(J+K*d, e) * f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotl(L+N*d, e) * f
	g = l1 - E + 16
	goto d
k:
	base.MemoryCopy(m, l0+24+c, l1, r)
	goto l
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = g
	t = O
	u = P
	v = Q
	w = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	h = -2048144777
	i = 13
	j = -1640531535
	x = base.I32_rotl(S*h+w, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = base.I32_rotl(T*h+v, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = base.I32_rotl(U*h+u, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = base.I32_rotl(V*h+t, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	n = b + 16
	if uint32(n) <= uint32(s) {
		b = n
		t = A
		u = z
		v = y
		w = x
		goto m
	}
	k = n
	goto f
g:
	base.MemoryCopy(m, l0+24, k, o)
	goto h
}
func Fn2398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, s, t, u, v, h, w, x, y, e, f, z, i, A int32
	var B, C, j, D, E, F, g, G, k, H, l, I, J, K, L, n int32
	var N, o, O, p, P, Q, R, S, T, U, V, W, q, X, r, Y int32
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2371(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -12
	if u == 8 {
		goto d
	}
	h = 0
e:
	w = Fn9561(m, t, h, 8514384, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	f = e - 16
	Fn2371(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = e - 8
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g = e - 12
	Fn2363(m, c+-20, c+-28, E, F, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < k {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2363(m, c+-24, c+-32, J, K, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < n {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = Fn24316(m, Q, R, S, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r != 0 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
b:
	m.G0 = b - -64
	return
a:
	return
d:
	h = l0 + 16
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, _consts[23])) = B
	Fn2379(m, f, 8894106)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn11869(m, j, 8894106, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[23])) = k
	Fn2379(m, f, 9172834)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9438(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
h:
	*(*int32)(unsafe.Add(a, _consts[23])) = n
	Fn2379(m, f, 9172876)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o != 0 {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9438(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto o
p:
	Fn9438(m, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
i:
	Fn9438(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
k:
	Fn9438(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, d, f, C, D, E, o, p, q, i, r, s, F, t, G, H int32
	var u, v, j, I, e, g, J, k, K, L, w, N, O, l, x, y int32
	var z, P, A, h, n, Q, R, B, b int32
	if uint32(l3) <= uint32(l2) {
		b = l2
		goto a
	}
	c = l2
	d = -1
i:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 92 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 1 {
		goto k
	}
l:
	if l8 != 0 {
		goto m
	}
n:
	switch f - 37 {
	case 0:
		goto o
	default:
		b = l2
	case 9:
		o = c
		goto e
	}
a:
	return b
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 7 {
		goto f
	}
	k = 1
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if K != k {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = l4 + 1
	if uint32(L+(w^-1)) < 2 {
		l = k
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 25 < uint32((N&223-65)&255) {
		l = k
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	l = base.B2i32(O != 58)
g:
	if l == 0 {
		b = e
		goto a
	}
	if g == 2 {
		y = 1
		goto h
	}
	b = e
	goto a
k:
	if uint32(d-2) < 4294967294 {
		b = l2
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto p
	}
	v = r
q:
	j = Fn2946(m, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if j == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 94489280512
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	e = c
	g = d + 1
	goto b
s:
	if uint32(d-2) < 4294967294 {
		b = l2
		goto a
	}
	e = c
	g = d + 1
	goto b
t:
	if 1 < uint32(q) {
		b = l2
		goto a
	}
	e = i
	g = d + 2
	goto b
j:
	if f != 47 {
		goto l
	}
	if uint32(d-2) < 4294967294 {
		b = l2
		goto a
	}
	e = c
	g = d + 1
	goto b
m:
	if base.B2i32(f == 63)|base.B2i32(f == 35) != 0 {
		goto s
	}
	goto n
e:
	p = 1
	q = d + p
	i = o + p
	if uint32(i) < uint32(l3) {
		c = i
		d = q
		goto i
	}
	goto t
o:
	if uint32(l3) < uint32(c+3) {
		b = l2
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D != 50 {
		b = l2
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if E|32 != 101 {
		b = l2
		goto a
	}
	o = c + 2
	goto e
p:
	s = Fn3531(m, 1, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = 0
	G = Fn2985(m, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		b = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		b = t
		goto a
	}
	v = u
	goto q
c:
	return 0
r:
	return 0
h:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = y - z
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = P - z
	if uint32(A) <= uint32(l4) {
		goto d
	}
	h = A
u:
	n = h - 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q != 47 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	B = h
w:
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	b = e
	goto a
f:
	if g != 2 {
		b = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	if x == 0 {
		b = e
		goto a
	}
	y = x
	goto h
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	B = R
	goto w
v:
	if uint32(l4) < uint32(n) {
		h = n
		goto u
	}
	goto d
	goto d
}
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, t, g, u, v, b, c, Q, w int64
	var d, h, x, i, R, S, y, j, e, k, l, n, T, z, A, B int32
	var U, C, V, D, E, o, W, F, G, X, H, Y, I, J, p, Z int32
	var K, L, aa, N, ab, O, P, q, ac, ad, f int32
	r = 0
	d = l3 + l5<<3
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	h = 1
	x = 20851056
	s = 10
	i = l1 + h
	if uint32(l2) <= uint32(i) {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 48 {
		e = l1
		k = x
		g = s
		l = h
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S|32 != 120 {
		goto l
	}
	y = 20851312
	t = 16
	j = l1 + 2
m:
	if uint32(j) < uint32(l2) {
		e = j
		k = y
		g = t
		l = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		J = F
		goto f
	}
	G = Fn3531(m, 1, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = Fn2985(m, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H != 0 {
		f = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		J = I
		goto f
	}
	return 2
b:
	return f
g:
	if uint64(w) < 256 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		P = K
		goto h
	}
	L = Fn3531(m, 1, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = Fn2985(m, L)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if N != 0 {
		f = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		P = O
		goto h
	}
	return 2
e:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A != 0 {
		E = A
		goto i
	}
	B = Fn3531(m, 1, 16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	C = Fn2985(m, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != 0 {
		E = D
		goto i
	}
	return 2
c:
	if uint32(l2) <= uint32(e) {
		c = r
		goto j
	}
	n = e
	u = r
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(k+T))))
	if v == 255 {
		goto e
	}
	b = u*g + v
	if 4294967295 < uint64(b) {
		c = b
		goto j
	}
	z = n + 1
	if uint32(z) < uint32(l2) {
		n = z
		u = b
		goto o
	}
	c = b
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = c
	if l == 0 {
		goto n
	}
	w = c
	goto g
k:
	e = l1
	k = x
	g = s
	l = h
	goto c
l:
	y = 21949392
	t = 8
	j = i
	goto m
i:
	o = Fn2946(m, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 25769803776
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	return 12
a:
	return 0
p:
	return 2
f:
	p = Fn2946(m, J)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if p != 0 {
		*(*int64)(unsafe.Add(a, uint32(p)+4)) = 30064771072
		*(*int32)(unsafe.Add(a, uint32(p))) = l1
		Q = *(*int64)(unsafe.Add(a, uint32(d)))
		w = Q
		goto g
	}
	return 2
d:
	f = 0
	goto b
h:
	q = Fn2946(m, P)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l5
	goto d
q:
	return 2
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, x, y, z, A, B, C, q, ac, ad, D, E, r, s int32
	var t, F, d, b, e, c, G, ae, H, I, J, K, L, N, u, af int32
	var ag, O, P, Q, f, R, S, ah, ai, aj, v, o, p, T, U, V int32
	var W, X, Y, w, ak, al, Z, aa, g, h, ab, i, j int32
	k = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(k) {
		goto d
	}
	r = l
	s = n
e:
	if l1 == 0 {
		i = r
		j = s
		goto a
	}
	t = l0
	F = l1
	d = r
	b = s
	e = k + 2
f:
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= 65535 {
		goto g
	}
	if uint32(c) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, c, 2905, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	v = e - 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) <= uint32(o-p) {
		g = o
		h = p
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	U = 1
	V = o - T - 16
	W = int32(uint32(V) >> (uint(U) % 32))
	if uint32(v) < uint32(W) {
		goto i
	}
	X = v
j:
	Y = X + V
	w = Fn9502(m, T, U, Y, 17)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if w == 0 {
		i = o
		j = p
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	Z = 16
	aa = w + Z
	g = aa + Y
	h = aa + (p - al) - Z
c:
	ab = F - 1
	if ab != 0 {
		t = t + 4
		F = ab
		d = g
		b = h
		e = e - 2
		goto f
	}
	i = g
	j = h
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 1
	z = l - x - 16
	A = int32(uint32(z) >> (uint(y) % 32))
	if uint32(k) < uint32(A) {
		goto k
	}
	B = k
l:
	C = B + z
	q = Fn9502(m, x, y, C, 17)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if q == 0 {
		i = l
		j = n
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	D = 16
	E = q + D
	r = C + E
	s = E + (n - ad) - D
	goto e
k:
	B = A
	goto l
b:
	return
g:
	G = 8
	ae = c<<(uint(G)%32) | int32(uint32(c&65280)>>(uint(G)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ae)
	g = d
	h = b + 2
	goto c
h:
	if uint32(d-b) < uint32(e) {
		goto m
	}
	Q = d
	f = b
n:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(c)
	R = int32(uint32(c)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(R)
	S = 8
	ah = int32(uint32(c)>>(uint(S)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ah)
	ai = int32(uint32(R)>>(uint(S)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	g = Q
	h = f + 4
	goto c
m:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = 1
	J = d - H - 16
	K = int32(uint32(J) >> (uint(I) % 32))
	if uint32(e) < uint32(K) {
		goto o
	}
	L = e
p:
	N = L + J
	u = Fn9502(m, H, I, N, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if u == 0 {
		i = d
		j = b
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	O = 16
	P = u + O
	Q = P + N
	f = b - ag + P - O
	goto n
o:
	L = K
	goto p
i:
	X = W
	goto j
}
func Fn4057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, b, t, u, v, g, w, x, y, e, f, z, A, B, C int32
	var D, E, F, c, h, G, H, I, i, J, j, K, k, L, N, l int32
	var O, n, P, Q, R, S, T, U, o, V, W, X, Y, Z, p, aa int32
	var ab, ac, ad, ae, q, af, ag, ah, ai, aj, r, ak, al, am, an, ao int32
	d = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if u == 8 {
		goto e
	}
	g = d
f:
	w = Fn9561(m, t, g, 9287076, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i < 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L != 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N == 8 {
		goto k
	}
	l = 3
l:
	Fn9538(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
e:
	g = l0 + 16
	goto f
a:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11869(m, 0, 8914978, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J == 8 {
		goto m
	}
	j = 2
n:
	Fn9533(m, j, 8505921, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	j = 1
	goto n
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+204))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, n, i, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	l = 2
	goto l
o:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if T&1 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(o)+856))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+856))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn4094(m, ac, ah, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, c, J, j, y, o, z, A, k, e, K, L, p, N, O int64
	var P, Q, R, S, l, q, f, T, U, r, V, W, X, Y, Z, s int64
	var g, aa, ab, t, ac, ad, ae, af, ag, ah, n, B, C, D, ai, aj int64
	var ak, al, am, an, E, aP, F, aQ, aR, ao, ap, aS, aT, aq, ar, as int64
	var at, u, G, aU, h, au, av, v, aw, ax, ay, az, aA, aB, aC, aV int64
	var H, aW, b, aX, w, aD, aY, aE, aZ, I, a0, aF, aG, a1, a2, aH int32
	var aI, aJ, aK, a3, a4, x, a5, aL, aM, a6, aN, aO int32
	_ = a6
	d = 0
	H = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	aD = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aY != aD {
		goto d
	}
	I = l0 + 48
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 == 4 {
		goto e
	}
	aG = 1
	a1 = Fn9548(m, I, b+92, aG)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto f
	}
	aH = I
	aI = aG
	aJ = 9
g:
	aK = 0
	Fn9525(m, aJ, aI, aK, aK, aH)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
c:
	if x < 0 {
		goto h
	}
	if x == 0 {
		goto i
	}
	i = 2549297995355413924
	c = 4865540595714422341
	J = d
	j = d
	y = d
	o = 1
	z = base.I64_extend_i32_u(x)
	A = 6364136223846793005
	k = 1442695040888963407
j:
	aL = b + 48
	e = 32
	K = int64(uint64(j) >> (uint(e) % 64))
	L = int64(uint64(c) >> (uint(e) % 64))
	p = 4294967295
	N = j & p
	O = c & p
	P = N * O
	Q = int64(uint64(P)>>(uint(e)%64)) + N*L
	R = O*K + Q&p
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = c*y + i*j + K*L + int64(uint64(Q)>>(uint(e)%64)) + int64(uint64(R)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(aL))) = P&p | R<<(uint(e)%64)
	aM = b + 16
	S = 1
	l = z & S
	a6 = base.B2i32(l == 0)
	if l == 0 {
		goto k
	}
	q = c
l:
	f = 32
	T = int64(uint64(o) >> (uint(f) % 64))
	U = int64(uint64(q) >> (uint(f) % 64))
	r = 4294967295
	V = o & r
	W = q & r
	X = V * W
	Y = int64(uint64(X)>>(uint(f)%64)) + V*U
	Z = W*T + Y&r
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = q*J + (0-l)&i*o + T*U + int64(uint64(Y)>>(uint(f)%64)) + int64(uint64(Z)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(aM))) = X&r | Z<<(uint(f)%64)
	aN = b + 32
	s = c + 1
	g = 32
	aa = int64(uint64(k) >> (uint(g) % 64))
	ab = int64(uint64(s) >> (uint(g) % 64))
	t = 4294967295
	ac = k & t
	ad = s & t
	ae = ac * ad
	af = int64(uint64(ae)>>(uint(g)%64)) + ac*ab
	ag = ad*aa + af&t
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = s*A + (i+base.I64_extend_i32_u(base.B2i32(s == 0)))*k + aa*ab + int64(uint64(af)>>(uint(g)%64)) + int64(uint64(ag)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(aN))) = ae&t | ag<<(uint(g)%64)
	aO = b - -64
	ah = c * i
	n = 32
	B = int64(uint64(c) >> (uint(n) % 64))
	C = 4294967295
	D = c & C
	ai = D * D
	aj = D * B
	ak = int64(uint64(ai)>>(uint(n)%64)) + aj
	al = aj + ak&C
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = ah + ah + B*B + int64(uint64(ak)>>(uint(n)%64)) + int64(uint64(al)>>(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(aO))) = ai&C | al<<(uint(n)%64)
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	an = am + k
	if l == 0 {
		goto m
	}
	E = an
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto o
	}
	F = base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(am))) + (aP + A)
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aq = int64(uint64(z) >> 1)
	if aq != 0 {
		i = aQ
		c = aR
		J = ao
		j = E
		y = F
		o = ap
		z = aq
		A = aS
		k = aT
		goto j
	}
	ar = ao
	as = E
	at = F
	u = ap
q:
	G = *(*int64)(unsafe.Add(a, uint32(w)))
	aU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	h = 32
	au = int64(uint64(u) >> (uint(h) % 64))
	av = int64(uint64(G) >> (uint(h) % 64))
	v = 4294967295
	aw = u & v
	ax = G & v
	ay = aw * ax
	az = int64(uint64(ay)>>(uint(h)%64)) + aw*av
	aA = ax*au + az&v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G*ar + aU*u + au*av + int64(uint64(az)>>(uint(h)%64)) + int64(uint64(aA)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay&v | aA<<(uint(h)%64)
	aB = *(*int64)(unsafe.Add(a, uint32(b)))
	aC = aB + as
	*(*int64)(unsafe.Add(a, uint32(w))) = aC
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aC) < uint64(aB))) + (aV + at)
	goto b
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = a4
	goto c
d:
	aE = 1
	Fn9524(m, aE, aE)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		aH = H
		aI = H
		aJ = aD
		goto g
	}
a:
	return
e:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	x = aF
	goto c
h:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
i:
	ar = d
	as = d
	at = d
	u = 1
	goto q
k:
	q = S
	goto l
m:
	E = j
	goto n
o:
	F = y
	goto p
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, aj, b, ak, al, am, D, n, E, an, F, g, e, G, h, ao int32
	var ap, i, H, o, aq, j, I, J, K, p, q, L, ar, N, as, O int32
	var r, P, s, at, au, av, aw, ax, Q, R, S, t, u, T, ay, U int32
	var az, V, v, W, w, aA, aB, X, aC, Y, Z, x, y, aa, aD, ab int32
	var aE, ac, z, ad, A, c, d, ae, k, B, af, ag, C, l, ah, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, ai int32
	f = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	al = Fn9560(m, ak, 8993373, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != -1 {
		goto g
	}
	ai = -1
h:
	m.G0 = b + 48
	return ai
b:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		k = f
		B = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E == 0 {
		k = f
		B = f
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = 0
	g = f
	e = f
	G = E
	h = an
i:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ao&4 != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = ap
	H = h + 24
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o == 0 {
		c = g
		d = e
		goto a
	}
	if i != 0 {
		goto l
	}
	if o != 6 {
		c = g
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aC != 10 {
		c = g
		d = e
		goto a
	}
	Y = X + 16
	Z = 9045400
	if Y == Z {
		goto m
	}
	x = Y
	y = Z
	aa = 10
n:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[26]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[26]))))
	if ab == ac {
		goto o
	}
	A = ab - ac
d:
	c = g
	d = base.B2i32(A == 0) | e
a:
	ae = G - 1
	if ae != 0 {
		F = i
		g = c
		e = d
		G = ae
		h = H
		goto i
	}
	k = c
	B = d
c:
	af = 1
	if k != 0 {
		goto p
	}
	ag = af
q:
	C = B & 1
	if C != 0 {
		goto r
	}
	l = k
s:
	if l != 0 {
		goto t
	}
	ah = af
u:
	Fn5440(m, b+24, ah+C, 9119820, 10)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5480(m, b+24, aG, aH, l1, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if l != 0 {
		goto v
	}
w:
	if C != 0 {
		goto x
	}
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM
	ai = 0
	goto h
j:
	i = F
	H = h + 16
	goto k
l:
	if o == 10 {
		goto z
	}
	j = h
A:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I == 5 {
		goto B
	}
	Q = I
C:
	if Q != 10 {
		c = g
		d = e
		goto a
	}
	R = i + 16
	S = 8538638
	if R == S {
		goto D
	}
	t = R
	u = S
	T = 10
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[26]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[26]))))
	if U == V {
		goto F
	}
	w = U - V
e:
	if w != 0 {
		c = g
		d = e
		goto a
	}
	aA = Fn11659(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = g
	d = aA
	goto a
z:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	j = aq + 8
	goto A
B:
	J = i + 16
	K = 8456438
	if J == K {
		goto G
	}
	p = J
	q = K
	L = 5
H:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[26]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[26]))))
	if N == O {
		goto I
	}
	s = N - O
f:
	if s == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = ax
	goto C
G:
	s = 0
	goto f
K:
	s = 0
	goto f
I:
	r = 1
	P = L - r
	if P != 0 {
		p = p + r
		q = q + r
		L = P
		goto H
	}
	goto K
J:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if at == 4 {
		goto L
	}
	av = Fn11633(m, j, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = av
	d = e
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	c = au
	d = e
	goto a
D:
	w = 0
	goto e
M:
	w = 0
	goto e
F:
	v = 1
	W = T - v
	if W != 0 {
		t = t + v
		u = u + v
		T = W
		goto E
	}
	goto M
m:
	A = 0
	goto d
N:
	A = 0
	goto d
o:
	z = 1
	ad = aa - z
	if ad != 0 {
		x = x + z
		y = y + z
		aa = ad
		goto n
	}
	goto N
p:
	ag = k
	goto q
r:
	l = ag
	goto s
t:
	ah = 2
	goto u
v:
	Fn5476(m, b+24, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto w
x:
	Fn5441(m, b+24, 9045400, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038241
	goto y
}
func Fn5506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bQ, c, b, bR, Q, bS, f, B, bT, bU, R, S, bV, aR, bW, T int32
	var U, bX, aS, V, j, k, bY, aT, bZ, W, X, b0, aU, aV, b1, Y int32
	var Z, b2, aW, p, b3, aa, b4, b5, aX, C, aY, D, E, q, b6, aZ int32
	var b7, ab, ac, b8, a0, b9, ad, ae, ca, a1, K, a2, r, af, F, d int32
	var s, cb, a3, cc, ag, ah, cd, a4, ce, ai, aj, cf, a5, h, a6, cg int32
	var ch, ak, al, ci, a7, am, an, cj, a8, t, G, H, u, ck, a9, cl int32
	var ao, ap, cm, ba, cn, aq, ar, co, bb, L, bc, v, w, g, cp, N int32
	var I, as, bd, be, bf, cq, bg, bh, bi, bj, bk, at, bl, bm, bn, bo int32
	var cr, bp, au, bq, cs, ct, cu, br, cv, av, bs, cw, cx, aw, O, cy int32
	var ax, ay, x, bt, az, bu, aA, bv, aB, bw, bx, by, aC, cz, bz, aD int32
	var bA, bB, P, cA, l, cB, cC, cD, cE, cF, e, y, cG, bC, cH, aE int32
	var aF, cI, bD, cJ, aG, aH, cK, bE, i, bF, cL, cM, aI, aJ, cN, bG int32
	var aK, aL, cO, bH, z, n, o, cP, bI, cQ, aM, aN, cR, bJ, bK, cS int32
	var aO, aP, cT, bL, A, cU, aQ, cV, cW, bM, J, bN, cX, bO, cY, bP int32
	var cZ, c0 int32
	var c1 float64
	_, _, _, _ = b3, cC, cE, cU
	bQ = m.G0
	c = bQ - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = Fn11256(m, int32(uint32(bR)>>1))
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	f = b + 32
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bT&4 != 0 {
		goto A
	}
	if B != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = bY & 4
	if aT == 0 {
		goto C
	}
	aV = 3
	if uint32(j) <= uint32(k) {
		C = aV
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = k
	Z = b1 + k<<4 + 8
D:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b2 != 0 {
		p = Y
		goto m
	}
	aW = Y + 1
	if j != aW {
		Y = aW
		Z = Z + 16
		goto D
	}
	C = aV
j:
	aY = C
E:
	if aY != 3 {
		goto r
	}
F:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cX == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = cY - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = c + 32
	return
b:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto q
t:
	V = B
	goto n
B:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 0
	U = bW + 8
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bX != 0 {
		V = T
		goto n
	}
	aS = T + 1
	if B != aS {
		T = aS
		U = U + 24
		goto G
	}
	goto t
H:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = 0
	S = bU + 8
I:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bV != 0 {
		V = R
		goto n
	}
	aR = R + 1
	if B != aR {
		R = aR
		S = S + 16
		goto I
	}
	goto t
A:
	if B != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto q
m:
	b3 = base.B2i32(uint32(j) <= uint32(p))
	if uint32(j) <= uint32(p) {
		goto J
	}
	aa = 2
K:
	if aT != 0 {
		C = aa
		goto j
	}
	if uint32(j) <= uint32(p) {
		C = aa
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+p*24)+20))
	if b5 != 0 {
		goto L
	}
	aX = 2
M:
	C = aX
	goto j
C:
	if uint32(j) <= uint32(k) {
		p = k
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = k
	X = bZ + k*24 + 8
N:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b0 != 0 {
		p = W
		goto m
	}
	aU = W + 1
	if j != aU {
		W = aU
		X = X + 24
		goto N
	}
	aY = 3
	goto E
J:
	aa = 3
	goto K
L:
	aX = 1
	goto M
r:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = b6 & 4
	if aZ != 0 {
		goto O
	}
	if uint32(E) <= uint32(q) {
		r = D
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = q
	ae = b9 + q*24 + 8
P:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ca != 0 {
		K = ad
		goto u
	}
	a1 = ad + 1
	if E != a1 {
		ad = a1
		ae = ae + 24
		goto P
	}
	r = D
c:
	af = r
Q:
	if af == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a3 = cb & 4
	if a3 != 0 {
		goto R
	}
	if uint32(d) <= uint32(s) {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = s
	aj = ce + s*24 + 8
S:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cf != 0 {
		h = ai
		goto v
	}
	a5 = ai + 1
	if d != a5 {
		ai = a5
		aj = aj + 24
		goto S
	}
d:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = ck & 4
	if a9 != 0 {
		goto T
	}
	if uint32(H) <= uint32(u) {
		v = G
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = u
	ar = cn + u*24 + 8
U:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if co != 0 {
		L = aq
		goto w
	}
	bb = aq + 1
	if H != bb {
		aq = bb
		ar = ar + 24
		goto U
	}
	v = G
e:
	w = v
V:
	if w == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	switch l1 - 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ct != 10 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	cw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	if bs&65280 == 0 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cx + 1
f:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(F)+16)))
	if 57 < aw {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aw <= 47 {
		goto aa
	}
ab:
	ax = F + 16
	ay = c + 28
	x = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	az = base.B2i32(bt == 45)
	bu = ax + az
	aA = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	if base.B2i32(aA == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		l = x
		goto a
	}
	bv = O - az
	if 10 < bv {
		l = x
		goto a
	}
	if base.B2i32(bv == 10)&base.B2i32(51 <= aA) != 0 {
		l = x
		goto a
	}
	aB = aA - 48
	*(*int32)(unsafe.Add(a, uint32(ay))) = aB
	if bt == 45 {
		goto ac
	}
	bw = 1
ad:
	if O != bw {
		goto ae
	}
	P = aB
af:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cA == 45 {
		goto ag
	}
	if P < 0 {
		l = x
		goto a
	}
ah:
	l = 1
a:
	if l == 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = Fn11302(m, Q, cB, c+8)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = cG & 4
	if bC != 0 {
		goto ai
	}
	if uint32(e) <= uint32(y) {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = y
	aH = cJ + y*24 + 8
aj:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cK != 0 {
		i = aG
		goto x
	}
	bE = aG + 1
	if e != bE {
		aG = bE
		aH = aH + 24
		goto aj
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = cP & 4
	if bI == 0 {
		goto ak
	}
	bK = 3
	if uint32(n) <= uint32(o) {
		J = bK
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = o
	aP = cS + o<<4 + 8
al:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cT != 0 {
		A = aO
		goto p
	}
	bL = aO + 1
	if n != bL {
		aO = bL
		aP = aP + 16
		goto al
	}
	J = bK
l:
	bN = J
am:
	if bN != 3 {
		goto r
	}
	goto F
u:
	if uint32(E) <= uint32(K) {
		r = D
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ != 0 {
		goto an
	}
	r = a2 + K*24
	goto c
O:
	if uint32(E) <= uint32(q) {
		r = D
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = q
	ac = b7 + q<<4 + 8
ao:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b8 != 0 {
		K = ab
		goto u
	}
	a0 = ab + 1
	if E != a0 {
		ab = a0
		ac = ac + 16
		goto ao
	}
	r = D
	goto c
an:
	af = a2 + K<<4
	goto Q
v:
	if uint32(d) <= uint32(h) {
		goto d
	}
	a6 = d - 1
	if a3 != 0 {
		goto ap
	}
	if h == a6 {
		t = d
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = ch + h*24 + 32
	an = h + 1
aq:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cj == 0 {
		goto ar
	}
	t = an
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto d
R:
	if uint32(d) <= uint32(s) {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = s
	ah = cc + s<<4 + 8
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cd != 0 {
		h = ag
		goto v
	}
	a4 = ag + 1
	if d != a4 {
		ag = a4
		ah = ah + 16
		goto as
	}
	goto d
at:
	ak = cg + h<<4 + 24
	al = h + 1
au:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ci == 0 {
		goto av
	}
	t = al
	goto h
ap:
	if h == a6 {
		t = d
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto at
av:
	a7 = al + 1
	if a7 != d {
		ak = ak + 16
		al = a7
		goto au
	}
	t = d
	goto h
ar:
	a8 = an + 1
	if a8 != d {
		am = am + 24
		an = a8
		goto aq
	}
	t = d
	goto h
w:
	if uint32(H) <= uint32(L) {
		v = G
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 0 {
		goto aw
	}
	v = bc + L*24
	goto e
T:
	if uint32(H) <= uint32(u) {
		v = G
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = u
	ap = cl + u<<4 + 8
ax:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cm != 0 {
		L = ao
		goto w
	}
	ba = ao + 1
	if H != ba {
		ao = ba
		ap = ap + 16
		goto ax
	}
	v = G
	goto e
aw:
	w = bc + L<<4
	goto V
X:
	c1 = Fn27926(m, g+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = c1
	goto f
W:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cp == 0 {
		goto Y
	}
	N = g + 17
y:
	I = N + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	bd = as & 255
	if bd == 32 {
		N = I
		goto y
	}
	if 4294967290 < uint32(as-14) {
		N = I
		goto y
	}
	be = 1
	switch bd - 43 {
	case 0:
		bf = be
		goto z
	default:
	case 2:
		goto ay
	}
	bg = I - 1
	bh = as
	bi = be
az:
	bj = 0
	bk = bh - 48
	if uint32(bk) <= 9 {
		goto aA
	}
	au = bj
aB:
	if bi != 0 {
		goto aC
	}
	bq = au
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	goto f
z:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	bg = I
	bh = cq
	bi = bf
	goto az
ay:
	bf = 0
	goto z
aA:
	at = bg + 1
	bl = bk
	bm = bj
aE:
	bn = 10
	bo = bm*bn - bl
	cr = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bp = cr - 48
	if uint32(bp) < uint32(bn) {
		at = at + 1
		bl = bp
		bm = bo
		goto aE
	}
	au = bo
	goto aB
aC:
	bq = 0 - au
	goto aD
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	cu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	if br&65280 == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cv + 1
	goto f
k:
	cE = Fn11285(m, Q, F, c+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	goto o
aa:
	if aw != 45 {
		goto k
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if uint32((cy-58)&255) < 246 {
		goto k
	}
	goto ab
ac:
	bw = 2
	goto ad
ae:
	bx = az ^ -1 + O
	by = aB
	aC = bu + 1
aF:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bz = (cz - 48) & 255
	if 9 < uint32(bz) {
		l = x
		goto a
	}
	aD = by*10 + bz
	*(*int32)(unsafe.Add(a, uint32(ay))) = aD
	bA = 1
	bB = bx - bA
	if bB != 0 {
		bx = bB
		by = aD
		aC = aC + bA
		goto aF
	}
	P = aD
	goto af
ag:
	if P-1 < 0 {
		l = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - P
	goto ah
x:
	if uint32(e) <= uint32(i) {
		goto g
	}
	bF = e - 1
	if bC != 0 {
		goto aG
	}
	if i == bF {
		z = e
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = cM + i*24 + 32
	aL = i + 1
aH:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cO == 0 {
		goto aI
	}
	z = aL
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto g
ai:
	if uint32(e) <= uint32(y) {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = y
	aF = cH + y<<4 + 8
aJ:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cI != 0 {
		i = aE
		goto x
	}
	bD = aE + 1
	if e != bD {
		aE = bD
		aF = aF + 16
		goto aJ
	}
	goto g
aK:
	aI = cL + i<<4 + 24
	aJ = i + 1
aL:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cN == 0 {
		goto aM
	}
	z = aJ
	goto i
aG:
	if i == bF {
		z = e
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto aK
aM:
	bG = aJ + 1
	if bG != e {
		aI = aI + 16
		aJ = bG
		goto aL
	}
	z = e
	goto i
aI:
	bH = aL + 1
	if bH != e {
		aK = aK + 24
		aL = bH
		goto aH
	}
	z = e
	goto i
p:
	cU = base.B2i32(uint32(n) <= uint32(A))
	if uint32(n) <= uint32(A) {
		goto aN
	}
	aQ = 2
aO:
	if bI != 0 {
		J = aQ
		goto l
	}
	if uint32(n) <= uint32(A) {
		J = aQ
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+A*24)+20))
	if cW != 0 {
		goto aP
	}
	bM = 2
aQ:
	J = bM
	goto l
ak:
	if uint32(n) <= uint32(o) {
		A = o
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = o
	aN = cQ + o*24 + 8
aR:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cR != 0 {
		A = aM
		goto p
	}
	bJ = aM + 1
	if n != bJ {
		aM = bJ
		aN = aN + 24
		goto aR
	}
	bN = 3
	goto am
aN:
	aQ = 3
	goto aO
aP:
	bM = 1
	goto aQ
}
func Fn5573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, o, b, C, h, p, q, k, i, r, l, e, D, E, F, G int32
	var H, j, I, s, d, t, J, K, n, L, f, u, v, c, N, w int32
	var O, P, x, Q, y, R, S, T, U, g, V, z, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, A int32
	B = m.G0
	o = 16
	b = B - o
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = base.I32_rem_u_s(C, p)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = 0
	r = h
	l = p
f:
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(q) < uint32(i) {
		j = l
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(D+i) <= uint32(q) {
		j = l
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = Fn5545(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	j = H
e:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = I + i
	if uint32(s) < uint32(j) {
		i = s
		r = e
		l = j
		goto f
	}
h:
	t = 0
	Fn8924(m, t, 2, 8838658, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	A = -1
i:
	m.G0 = b + 16
	return A
j:
	Fn5569(m, d, h+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if n == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f = L
	u = n + 16
l:
	v = f + k
	c = Fn9485(m, v&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = c + 16
	if f != 0 {
		goto m
	}
n:
	if k != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	O = Fn5471(m, d, 0, b+12, 9082570, 9051863, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto q
	}
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn5446(m, d, S, O)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto r
	}
s:
	z = 0
	Fn8924(m, z, 2, 8596023, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto j
	}
	goto h
a:
	return 0
k:
	f = 17
	u = 22812912
	goto l
m:
	base.MemoryCopy(m, w, u, f)
	goto n
o:
	base.MemoryCopy(m, f+w, l1+o, k)
	goto p
q:
	Fn27978(m, c)
	a = m.M
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab != 2 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ac != 58 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ad&254 != 48 {
		goto d
	}
	Fn9438(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = 0
	goto i
r:
	g = Fn5458(m, d, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
	goto s
d:
	Fn9438(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aL, aM, aN, aO, T, U, A, b, B, h, V, C, W, X, o, p int32
	var Y, Z, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aa, ab, D, c int32
	var E, i, ac, F, ad, ae, q, r, af, ag, aZ, a0, a1, a2, ah, ai int32
	var G, d, H, j, aj, I, ak, al, s, t, am, an, a3, a4, a5, a6 int32
	var ao, ap, J, e, K, k, aq, L, ar, as, u, v, at, au, a7, a8 int32
	var a9, av, ba, aw, ax, N, f, O, l, ay, P, az, aA, w, x, aB int32
	var aC, bb, bc, bd, be, bf, aD, aE, aF, Q, g, R, n, aG, S, aH int32
	var aI, y, z, aJ, aK, bg, bh, bi int32
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[27])))
	if aL != 43 {
		goto i
	}
	T = 8757634
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if U == 0 {
		goto j
	}
	A = l2 + 81999
	b = T
	B = 5
	h = U
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != V {
		o = b
		p = h
		goto b
	}
	if V == 0 {
		o = b
		p = h
		goto b
	}
	if B == 0 {
		o = b
		p = h
		goto b
	}
	C = 1
	W = b + C
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if X != 0 {
		A = A + C
		b = W
		B = B - C
		h = X
		goto k
	}
	o = W
	p = 0
b:
	Y = o
	Z = p
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z-aP == 0 {
		goto m
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if aT != 115 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[29]))))
	if aU != 101 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[30]))))
	if aV != 116 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+120)))
	if aX != 1 {
		goto n
	}
	Fn9586(m, l2+81952, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+120)))
	if aN != 1 {
		goto o
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	return
j:
	Y = T
	Z = 0
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+120)))
	if aR != 1 {
		goto p
	}
	Fn9586(m, l2+81952, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return
c:
	aa = 8443260
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if ab == 0 {
		goto q
	}
	D = l2 + 81999
	c = aa
	E = 3
	i = ab
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != ac {
		q = c
		r = i
		goto d
	}
	if ac == 0 {
		q = c
		r = i
		goto d
	}
	if E == 0 {
		q = c
		r = i
		goto d
	}
	F = 1
	ad = c + F
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae != 0 {
		D = D + F
		c = ad
		E = E - F
		i = ae
		goto r
	}
	q = ad
	r = 0
d:
	af = q
	ag = r
s:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag-aZ == 0 {
		goto t
	}
	ah = 8740220
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if ai == 0 {
		goto u
	}
	G = l2 + 81999
	d = ah
	H = 3
	j = ai
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != aj {
		s = d
		t = j
		goto e
	}
	if aj == 0 {
		s = d
		t = j
		goto e
	}
	if H == 0 {
		s = d
		t = j
		goto e
	}
	I = 1
	ak = d + I
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if al != 0 {
		G = G + I
		d = ak
		H = H - I
		j = al
		goto v
	}
	s = ak
	t = 0
e:
	am = s
	an = t
w:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if an-a3 == 0 {
		goto x
	}
	ao = 8479681
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if ap == 0 {
		goto y
	}
	J = l2 + 81999
	e = ao
	K = 3
	k = ap
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != aq {
		u = e
		v = k
		goto f
	}
	if aq == 0 {
		u = e
		v = k
		goto f
	}
	if K == 0 {
		u = e
		v = k
		goto f
	}
	L = 1
	ar = e + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as != 0 {
		J = J + L
		e = ar
		K = K - L
		k = as
		goto z
	}
	u = ar
	v = 0
f:
	at = u
	au = v
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au-a7 == 0 {
		goto B
	}
	aw = 8701267
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if ax == 0 {
		goto C
	}
	N = l2 + 81999
	f = aw
	O = 5
	l = ax
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != ay {
		w = f
		x = l
		goto g
	}
	if ay == 0 {
		w = f
		x = l
		goto g
	}
	if O == 0 {
		w = f
		x = l
		goto g
	}
	P = 1
	az = f + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aA != 0 {
		N = N + P
		f = az
		O = O - P
		l = aA
		goto D
	}
	w = az
	x = 0
g:
	aB = w
	aC = x
E:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC-bb == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+120)))
	aE = 8479797
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[28]))))
	if aF == 0 {
		goto G
	}
	Q = l2 + 81999
	g = aE
	R = 8
	n = aF
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n != aG {
		y = g
		z = n
		goto h
	}
	if aG == 0 {
		y = g
		z = n
		goto h
	}
	if R == 0 {
		y = g
		z = n
		goto h
	}
	S = 1
	aH = g + S
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI != 0 {
		Q = Q + S
		g = aH
		R = R - S
		n = aI
		goto H
	}
	y = aH
	z = 0
h:
	aJ = y
	aK = z
I:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK-bg == 0 {
		goto J
	}
	if aD != 1 {
		goto K
	}
	Fn9586(m, l2+81952, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	return
q:
	af = aa
	ag = 0
	goto s
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+120)))
	if a1 != 1 {
		goto L
	}
	Fn9586(m, l2+81952, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return
u:
	am = ah
	an = 0
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+120)))
	if a5 != 1 {
		goto M
	}
	Fn9586(m, l2+81952, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	return
y:
	at = ao
	au = 0
	goto A
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+120)))
	if a9 != 1 {
		goto N
	}
	Fn9586(m, l2+81952, 4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return
N:
	av = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	return
C:
	aB = aw
	aC = 0
	goto E
F:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+120)))
	if bd != 1 {
		goto O
	}
	Fn9586(m, l2+81952, 6)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 6
	return
G:
	aJ = aE
	aK = 0
	goto I
J:
	if aD != 1 {
		goto P
	}
	Fn9586(m, l2+81952, 7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	return
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn6123(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, d, o, p, q, L, g, N, r, s, t, u, O, v, w, P int32
	var h, x, i, Q, y, z, R, A, B, C, D, S, b, c, T, e int32
	var U, V, E, W, F, X, Y, G, Z, j, k, H, l, aa, ab, ac int32
	var ad, ae, I, f, af, ag, J, n int32
	_ = ad
	K = m.G0
	d = K - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != 0 {
		goto g
	}
	v = 1
	if o != v {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto d
	}
	i = l0 + 48
	if x == 6 {
		goto i
	}
	y = 1
	z = Fn9542(m, i, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		G = z
		goto e
	}
	A = i
	B = 9
	C = y
	D = 34
j:
	Fn9525(m, B, C, 0, D, A)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(n-8))) = 0
	goto b
f:
	l = Fn10037(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = f
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
	J = 262
m:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(k-16))) = l
	n = k
	goto c
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = G
	k = Z
	H = l0 + 16
	goto f
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	E = 262
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b-16))) = W
	if l1 == 0 {
		n = b
		goto c
	}
	F = b - 32
	Fn11796(m, F)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	n = b
	goto c
g:
	p = 1
	if o != p {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto d
	}
	r = 1
	s = 9
	t = l0 + 48
	u = 18
r:
	Fn9525(m, s, r, 0, u, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
q:
	q = 1
	Fn9524(m, q, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		g = 0
		r = g
		s = p
		t = g
		u = g
		goto r
	}
a:
	return
h:
	w = 1
	Fn9524(m, w, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
	A = h
	B = v
	C = h
	D = h
	goto j
i:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	G = Q
	goto e
n:
	j = 0
	k = b
	H = l0 + 16
	goto f
o:
	E = 6
	goto p
k:
	ab = *(*int32)(unsafe.Add(a, _consts[31]))
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	ac = *(*int32)(unsafe.Add(a, _consts[32]))
	ad = Fn10001(m, ac, -1, 8440587, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	J = 6
	goto m
}
func Fn6429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, aw, b, ax, ay, az, aA, aB, aC, aD, t, aE, aF, aG, aH, aI int32
	var aJ, aK, G, aL, aM, k, aN, u, aO, aP, H, aQ, g, I, aR, aS int32
	var v, w, aT, J, x, K, l, n, aU, L, aV, aW, N, y, O, z int32
	var A, P, aX, aY, B, e, aZ, a0, f, a1, Q, C, a2, R, o, D int32
	var a3, S, a4, a5, T, p, U, a6, h, i, V, a7, E, W, X, a8 int32
	var Y, a9, Z, aa, ab, q, ac, r, ad, ae, af, ag, ah, ai, c, d int32
	var aj, ak, al, am, an, ao, ap, aq, j, ba, bb, bc, ar, bd, be, as int32
	var s, bf, at, au, bg, av int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	_, _, _, _, _, _ = aC, aE, aG, aI, aK, aR
	F = 0
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(F)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	aA = Fn9560(m, az, 8993261, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto i
	}
j:
	m.G0 = b + 48
	return
a:
	return
i:
	aC = 25695164
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = t
	aE = 25695152
	aF = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = t
	aG = 25695168
	aH = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = t
	aI = 25695172
	aJ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	aK = 25695160
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = Fn12317(m, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aD
	*(*int32)(unsafe.Add(a, _consts[35])) = aF
	*(*int32)(unsafe.Add(a, _consts[36])) = aH
	*(*int32)(unsafe.Add(a, _consts[37])) = aJ
	*(*int32)(unsafe.Add(a, _consts[38])) = G
	if G == 0 {
		goto k
	}
l:
	if k != 0 {
		goto m
	}
	av = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	goto l
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto o
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 2 {
		goto p
	}
q:
	B = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn9485(m, (aZ-int32(uint32(a0^-1)>>30)&1)<<4+120)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Q = 72
	base.MemoryFill(m, f, int32(0), Q)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = B
	C = f + Q
	Fn11593(m, C, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = R
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == R {
		goto b
	}
	D = f + 104
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a3&2 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if S == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+S)))
	T = a5
r:
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = p + o<<4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a6 != 1 {
		goto s
	}
	ab = o & 3
	if ab != 0 {
		goto t
	}
	ah = D
	ai = p
u:
	if uint32((o-1)&268435455) < 3 {
		goto b
	}
	c = ah
	d = ai
v:
	bj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	aj = 24
	bl = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bl
	ak = 16
	bm = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bm
	al = 40
	bn = *(*int64)(unsafe.Add(a, uint32(d+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bn
	am = 32
	bo = *(*int64)(unsafe.Add(a, uint32(d+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bo
	an = 48
	bp = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bp
	ao = 56
	bq = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bq
	ap = -64
	aq = d - ap
	if aq != U {
		c = c - ap
		d = aq
		goto v
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ba != 0 {
		goto w
	}
	ar = 0
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bd
	Fn394(m, f, k)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		goto f
	}
	s = as
y:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bf == 1 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if at != 0 {
		s = at
		goto y
	}
f:
	au = 0
A:
	Fn392(m, f, au, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	av = 776
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	B = 0
	goto d
p:
	H = u + 44
	aQ = *(*int32)(unsafe.Add(a, _consts[40]))
	g = *(*int32)(unsafe.Add(a, uint32(aQ)+304))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		goto B
	}
	v = I
C:
	w = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w+(aT|v)<<2)))
	if J == -1 {
		goto D
	}
	x = J + w
	K = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if K == g {
		z = x
		goto g
	}
	l = x
	n = K
E:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aU != v {
		goto c
	}
	if n == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != aV {
		goto c
	}
	aW = Fn27942(m, n+16, g+16, L)
	a = m.M
	if aW == 0 {
		z = l
		goto g
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == -1 {
		goto F
	}
	y = N + w
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if O != g {
		l = y
		n = O
		goto E
	}
	z = y
g:
	A = z
h:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aY = *(*int32)(unsafe.Add(a, _consts[33]))
	if aX != aY {
		B = P
		goto d
	}
	goto q
B:
	aR = Fn11765(m, g)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = aS
	goto C
D:
	A = 0
	goto h
F:
	A = 0
	goto h
e:
	T = e + 32
	goto r
s:
	h = D
	i = p
G:
	V = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(i+V)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(i+W)))
	*(*int32)(unsafe.Add(a, uint32(h+W))) = X
	*(*int32)(unsafe.Add(a, uint32(h+V))) = a7
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if X&65280 != 0 {
		goto H
	}
I:
	Y = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = a9
	Z = 16
	aa = i + Z
	if aa != U {
		h = h + Z
		i = aa
		goto G
	}
	goto b
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
	goto I
t:
	q = D
	ac = ab
	r = p
J:
	bh = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bi
	ad = 16
	ae = q + ad
	af = r + ad
	ag = ac - 1
	if ag != 0 {
		q = ae
		ac = ag
		r = af
		goto J
	}
	ah = ae
	ai = af
	goto u
w:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bb&64 == 0 {
		goto K
	}
L:
	ar = j
	goto x
K:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
	goto L
z:
	au = s
	goto A
}
func Fn6496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, c, ab, ac, ad, ae, af, ag, ah, ai, x, aj, ak, al, y, d int32
	var am, f, an, z, A, b, ao, ap, B, aq, ar, C, r, g, as, D int32
	var E, l, s, F, h, t, G, at, au, H, av, I, J, u, i, aw int32
	var K, L, n, v, N, j, w, O, ax, ay, P, az, Q, aA, aB, aC int32
	var aD, aE, k, e, aF, o, aG, aH, aI, R, S, aJ, aK, aL, aM, aN int32
	var aO, aP int32
	var T, p, U, V, aQ, W, q, X, Y, aR, Z, aS, aT, aU, aV int64
	_, _, _, _ = ak, aq, aA, aM
	aa = m.G0
	c = aa - 32
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ac = Fn9560(m, ab, 8514385, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag != 32 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(x+73) <= 48 {
		goto e
	}
	y = x + 48
	d = Fn9485(m, y&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = m.G0
	b = (A - 512) & -64
	m.G0 = b
	if uint64(T) < 4294967280 {
		goto f
	}
	Fn27482(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	return
a:
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn6476(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9536(m, ah, 2, 8747610, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	aj = *(*int32)(unsafe.Add(a, _consts[41]))
	ak = Fn9980(m, aj, 8424405, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
g:
	if S != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aO+48))) = uint8(aP)
	goto b
f:
	ao = Fn27338(m, b - -64, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto i
	}
	S = -1
j:
	m.G0 = A
	goto g
i:
	B = 0
	aq = Fn27351(m, b+128, B, B, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = b + 128
	r = b + 224
	g = b + 480
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	D = C - -64
	E = b + 200
	l = b - -64
	p = 32
	s = as
k:
	F = r + s
	h = 256 - s
	U = base.I64_extend_i32_u(h)
	if uint64(p) <= uint64(U) {
		goto l
	}
	if h != 0 {
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = au + h
	V = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = V + 128
	aQ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aQ + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(V)))
	Fn27348(m, C, r)
	a = m.M
	H = 128
	base.MemoryCopy(m, r, b+352, H)
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	I = av - H
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	W = p - U
	if W != 0 {
		l = l + h
		p = W
		s = I
		goto k
	}
o:
	J = b + 128
	u = b + 224
	i = b + 480
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	K = J - -64
	L = b + 200
	n = z
	q = 32
	v = aw
p:
	N = u + v
	j = 256 - v
	X = base.I64_extend_i32_u(j)
	if uint64(q) <= uint64(X) {
		goto q
	}
	if j != 0 {
		goto r
	}
s:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + j
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K))) = Y + 128
	aR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = aR + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(Y)))
	Fn27348(m, J, u)
	a = m.M
	P = 128
	base.MemoryCopy(m, u, b+352, P)
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = az - P
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	Z = q - X
	if Z != 0 {
		n = n + j
		q = Z
		v = Q
		goto p
	}
t:
	aA = Fn27353(m, b+128, b+96, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn27336(m, d+48, an, T, b+96, z, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = aV
	aE = m.G0
	k = aE - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + 32
	e = 0
u:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+e))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG+e+1))) = uint8(o)
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aH+e+2))) = uint8(o)
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aI+e+3))) = uint8(o)
	R = e + 4
	if 32 != R {
		e = R
		goto u
	}
	S = aC
	goto j
l:
	t = base.I32_wrap_i64(p)
	if t != 0 {
		goto v
	}
w:
	G = b + 480
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = at + t
	goto o
v:
	base.MemoryCopy(m, F, l, t)
	goto w
m:
	base.MemoryCopy(m, F, l, h)
	goto n
q:
	w = base.I32_wrap_i64(q)
	if w != 0 {
		goto x
	}
y:
	O = b + 480
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + w
	goto t
x:
	base.MemoryCopy(m, N, n, w)
	goto y
r:
	base.MemoryCopy(m, N, n, j)
	goto s
h:
	Fn9438(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[41]))
	aM = Fn9980(m, aL, 8590594, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, e, A, B, l, C, D, E, F, G, H, n, I, J, K int32
	var L, o, p, i, N, O, P, Q, R, S, T, q, r, U, V, s int32
	var W, c, f, X, t, Y, j, u, Z, v, k, aa, ab, d, g, ac int32
	var w, x, ad, ae, af, y, ag, ah, ai, aj, h int32
	_, _ = K, ai
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto g
	}
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if D != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = Fn9237(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if o != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = 0
	r = Fn9244(m, T, q, q, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = V
	f = r
m:
	if l3 != 0 {
		d = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X&1 == 0 {
		d = c
		goto b
	}
	if c == 0 {
		d = c
		goto b
	}
	t = c + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	if Y != 10 {
		d = c
		goto b
	}
	j = c - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = 0
	if j == u {
		k = u
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t-2))))
	if Z != 13 {
		k = j
		goto e
	}
	v = c - 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	k = v
e:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = ab
b:
	g = Fn9485(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = g + 16
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+x))) = uint8(ad)
	Fn9438(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = af + l2
	h = w
c:
	m.G0 = b + 32
	return h
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto f
	}
	Fn9438(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto h
a:
	return 0
i:
	Fn11796(m, l0+56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto j
k:
	n = -1
	if l1 != 0 {
		h = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	K = Fn10001(m, J, 0, 9035849, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = n
	goto c
d:
	y = -1
	if l1 != 0 {
		h = y
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = Fn10001(m, ah, 0, 9035849, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = y
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(W)
	c = s
	f = i
	goto m
l:
	p = 1
	i = Fn9488(m, o+p, p, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = Fn9244(m, O, i, P+1, b+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto p
	}
	Fn9438(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
n:
	base.MemoryCopy(m, x, f, d)
	goto o
}
func Fn6841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, j, s, t, e, u, E, F, k, c, G, l int32
	var n, H, v, I, J, d, K, g, L, w, h, x, o, y, i, f int32
	var p, q, N, z, O, r, P int32
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	C = Fn9560(m, B, 8389713, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= j {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9536(m, E, 1, 8844894, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	if u == j {
		goto g
	}
	d = Fn9459(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(s-12)))
	w = L << 1 & 4
	h = *(*int32)(unsafe.Add(a, uint32(g+w)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x <= 0 {
		f = h
		goto c
	}
	if h == 0 {
		f = h
		goto c
	}
	o = 1
	y = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(y+(w^4))))
	if i == 0 {
		f = i
		goto c
	}
	if o < x {
		o = o + 1
		y = i
		goto h
	}
	f = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if z&65280 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P + 1
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = s - 24
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j <= u {
		goto f
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if v&65280 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	if l != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J + 1
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	goto p
i:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto l
}
func Fn7295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, S, T, l, U, n, z, A, B, V, C, o, D, E, W, b int32
	var p, F, G, H, I, J, X, q, i, Y, d, e, Z, K, aa, ab int32
	var ac, ad, ae, af, j, L, r, ag, s, N, t, u, ah, O, ai, P int32
	var f, k, g, h, aj, Q, ak, R, v, w, x, y, al, am int32
	c = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < c {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(l) {
		goto l
	}
	if l == 0 {
		goto d
	}
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		o = C
		goto g
	}
	b = 0
	p = c
h:
	F = 0
	if l != 2 {
		q = F
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 3 {
		goto n
	}
	H = 2
	if G == H {
		q = F
		goto i
	}
	I = l0 - -64
	J = Fn9545(m, I, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if J == 2 {
		goto o
	}
	q = base.B2i32(J != 0)
i:
	if b == 0 {
		goto d
	}
	if q != 0 {
		goto e
	}
	i = Fn9103(m, b, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	d = Fn27955(m, i)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	K = e + 16
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(K+d))) = uint8(aa)
	Fn9438(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	am = m.G0
	m.G0 = am + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9525(m, y, x, 0, w, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	Fn9524(m, 0, 2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto f
	}
a:
	return
j:
	v = n
	w = 17
	x = R
	y = 9
	goto f
e:
	j = 0
	Fn27733(m)
	a = m.M
	L = Fn27947(m, b, 61)
	a = m.M
	if b == L {
		goto r
	}
	r = L - b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	if ag != 0 {
		f = j
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	if s == 0 {
		f = j
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		f = j
		goto c
	}
	t = N
	u = s + 4
s:
	ah = Fn27958(m, b, t, r)
	a = m.M
	if ah == 0 {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P != 0 {
		t = P
		u = u + 4
		goto s
	}
	f = j
c:
	k = f
v:
	if k != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	ac = Fn11253(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	ae = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ae].(func(*base.Module, int32))(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = o + 16
	W = Fn27955(m, E)
	a = m.M
	if D == W {
		b = E
		p = D
		goto h
	}
	R = 1
	goto j
m:
	A = 1
	if z == A {
		b = c
		p = c
		goto h
	}
	B = Fn9542(m, n, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		o = B
		goto g
	}
	R = A
	goto j
n:
	if b != 0 {
		goto e
	}
	goto d
o:
	v = I
	w = H
	x = 2
	y = 9
	goto f
p:
	base.MemoryCopy(m, K, i, d)
	goto q
r:
	k = 0
	goto v
x:
	f = O + 1
	goto c
t:
	O = t + r
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ai == 61 {
		goto x
	}
	goto u
w:
	g = Fn27955(m, k)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	Q = h + 16
	if g != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+g))) = uint8(ak)
	goto b
y:
	base.MemoryCopy(m, Q, k, g)
	goto z
}
func Fn7392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, l, n, x, I, i, J, y, z, K, A, j, B, L, N, e int32
	var C, D, E, b, o, O, P, Q, p, R, S, F, T, c, d, U int32
	var V, W, X, Y, G, Z, aa, k, ab, f, ac, ad, ae, g, af, ag int32
	var H, ah, ai, q, r, h, aj, ak, al, s, t, u, v, am int32
	w = 0
	if l2 != 0 {
		goto g
	}
	l = 3
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) <= uint32(n-1) {
		goto i
	}
	i = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		j = A
		goto d
	}
	e = 0
k:
	C = 0
	if l2 != 0 {
		goto l
	}
	if n == 1 {
		goto m
	}
	D = 3
	E = 64
	b = l0 - -64
n:
	if uint32(D) <= uint32(n) {
		goto o
	}
	o = C
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O == 0 {
		goto e
	}
	if b != 0 {
		goto q
	}
	H = o
r:
	ah = Fn7390(m, l2, e+16, 0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = H
	r = ah
s:
	if q == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aj != 0 {
		goto t
	}
	Fn11797(m, h+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
f:
	return
c:
	Fn9525(m, s, v, 0, u, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
g:
	l = 2
	goto h
i:
	x = 1
	Fn9524(m, x, l)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		s = x
		t = 0
		u = w
		v = w
		goto c
	}
a:
	return
d:
	B = 16
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = Fn27955(m, j+B)
	a = m.M
	if L == N {
		e = j
		goto k
	}
	s = 9
	t = i
	u = B
	v = 1
	goto c
j:
	y = 1
	z = Fn9542(m, i, y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto d
	}
	s = 9
	t = i
	u = 16
	v = y
	goto c
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if R == 7 {
		goto u
	}
	G = Fn11253(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa == 10 {
		goto v
	}
	f = b
w:
	Fn11797(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	g = f
b:
	af = Fn7390(m, 2, e+16, g, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = o
	r = af
	goto s
e:
	Fn9538(m, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
m:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		H = C
		goto r
	}
	goto e
l:
	D = 2
	E = 48
	b = 0
	goto n
o:
	o = l0 + E + 16
	goto p
u:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S == 10 {
		goto x
	}
	c = p
	d = b
y:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(U) < 2 {
		g = d
		goto b
	}
	V = Fn11278(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		g = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y - 1
	g = d
	goto b
x:
	F = p + 8
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	c = T
	d = F
	goto y
z:
	ad = Fn9640(m, k, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto f
	}
	g = k + 8
	goto b
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ab != 0 {
		goto z
	}
	f = k + 8
	goto w
t:
	Fn9634(m, h, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
}
func Fn7411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, Q, c, R, r, S, f, T, s, t, U, u, g, v, V, W int32
	var w, j, X, Y, x, y, Z, z, A, B, k, l, n, o, aa, p int32
	var C, d, b, ab, h, D, q, ac, ad, ae, af, E, ag, F, G, H int32
	var I, J, ah, ai, aj, ak, al, am, e, an, K, L, N, O, P, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	i = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 2 {
		goto h
	}
	f = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 6 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		g = u
		goto d
	}
	w = 0
j:
	j = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 6 {
		goto k
	}
	x = 2
	y = Fn9542(m, j, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		p = y
		goto e
	}
	z = j
	A = x
	B = 4
l:
	k = z
	l = B
	n = A
	o = 9
f:
	Fn9525(m, o, n, 0, l, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	return
e:
	C = p + 16
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = Fn9495(m, C, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = Fn27941(m, b, 98, d)
	a = m.M
	if h != 0 {
		goto m
	}
	q = d
n:
	if 2 < uint32(q) {
		goto b
	}
	switch q - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	E = Fn12048(m, w+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
	Fn9208(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = Fn9185(m, E, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	au = at | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(au)
s:
	Fn9211(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
t:
	Fn9438(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
h:
	r = 2
	Fn9524(m, r, r)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		k = i
		l = i
		n = i
		o = 1
		goto f
	}
a:
	return
d:
	v = 16
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = Fn27955(m, g+v)
	a = m.M
	if V == W {
		w = g
		goto j
	}
	k = f
	l = v
	n = 1
	o = 9
	goto f
i:
	s = 1
	t = Fn9542(m, f, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t != 0 {
		g = t
		goto d
	}
	z = f
	A = s
	B = 16
	goto l
k:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	p = Y
	goto e
m:
	D = d + b - h
	if D != 0 {
		goto u
	}
v:
	q = d - 1
	goto n
u:
	base.MemoryCopy(m, h, h+1, D)
	goto v
b:
	Fn9533(m, 2, 9282777, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
p:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ad == 25202 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ae == 25207 {
		goto c
	}
	goto b
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ac - 114 {
	case 0, 5:
		goto c
	default:
		goto b
	}
q:
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	if G == 0 {
		goto w
	}
	I = G
x:
	if uint32(F) <= 76 {
		goto y
	}
	J = 0
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[48]))))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aj = Fn27816(m, ah+24457136, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn8924(m, 0, 2, 8580213, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
w:
	H = 25709480
	*(*int32)(unsafe.Add(a, _consts[47])) = H
	I = H
	goto x
y:
	J = F
	goto z
r:
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	L = *(*int32)(unsafe.Add(a, _consts[47]))
	if L == 0 {
		goto A
	}
	O = L
B:
	if uint32(K) <= 76 {
		goto C
	}
	P = 0
D:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[48]))))
	ap = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aq = Fn27816(m, ao+24457136, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8924(m, 0, 2, 8580213, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto s
A:
	N = 25709480
	*(*int32)(unsafe.Add(a, _consts[47])) = N
	O = N
	goto B
C:
	P = K
	goto D
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, K, ah, ai, L, aj, ak, al, am, an, ao, ap, N, O, P, Q int32
	var g, R, w, x, y, h, H, r, c, s, I, b, d, e, S, T int32
	var z, A, aq, t, u, U, V, W, X, Y, Z, aa, ab, ac, i, j int32
	var k, l, f, n, o, p, q, v, B, C, D, E, F, G, ad, ae int32
	var af, ag int32
	J = 0
	if l2 != 0 {
		goto c
	}
	K = J
d:
	if K == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = ak
	O = ap
	P = aj
	Q = al
	g = am
	R = an
	w = ao
f:
	x = 8
	y = N
	h = O
	H = 0
	r = P
	c = Q
	s = R
g:
	if uint32(x) < uint32(y) {
		goto h
	}
	b = x - y
	d = int32(int64(c<<(uint(b)%32)) | int64(H))
	e = 0
	if b == e {
		goto i
	}
	if s == 0 {
		goto j
	}
	T = 1
	z = s - T
	A = h + T
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[49])))
	u = t&128 | r
	if t&192 == 0 {
		goto k
	}
	if u != 0 {
		goto l
	}
	W = b
	X = d
	Y = c
m:
	Z = W
	aa = e
	ab = X
	ac = Y
n:
	i = Z
	j = aa
	k = A
	l = ab
	f = 0
	n = ac
	o = z
a:
	if i|f != 0 {
		x = i
		y = j
		h = k
		H = l
		r = f
		c = n
		s = o
		goto g
	}
	if g != 0 {
		goto o
	}
	p = i
	q = j
	v = l
	B = f
	C = n
	D = 2
	E = 0
	F = o
	G = k
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	ad = q - p
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad + 8
	if uint32(q) < uint32(p) {
		goto p
	}
	ae = v << (uint(ad) % 32)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae | C
	ag = D
r:
	return ag
c:
	K = l1
	goto d
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 0 {
		ag = J
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		goto s
	}
	L = 0
t:
	return L
s:
	L = 4
	goto t
o:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(l)
	af = 1
	N = j
	O = k
	P = f
	Q = n
	g = g - af
	R = o
	w = w + af
	goto f
h:
	I = y - x
	i = 0
	j = I
	k = h
	l = int32(uint32(c)>>(uint(I)%32)) | H
	f = r
	n = int32(base.Ui32(int32(65535))>>(uint(16-I)%32)) & c
	o = s
	goto a
i:
	i = 0
	j = e
	k = h
	l = d
	f = r
	n = c
	o = s
	goto a
j:
	S = 0
	p = b
	q = e
	v = d
	B = r
	C = c
	D = S
	E = g
	F = S
	G = h
	goto b
l:
	switch b - 2 {
	case 0, 6:
		p = b
		q = e
		v = d
		B = u
		C = c
		D = 3
		E = g
		F = z
		G = A
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	i = b
	j = e
	k = A
	l = d
	f = u
	n = c
	o = z
	goto a
k:
	if u != 0 {
		goto u
	}
	if 6 <= uint32(b) {
		goto v
	}
	V = 6 - b
	Z = 0
	aa = V
	ab = int32(uint32(t)>>(uint(V)%32)) | d
	ac = t & int32(base.Ui32(int32(63))>>(uint(b)%32))
	goto n
u:
	p = b
	q = e
	v = d
	B = u
	C = c
	D = 3
	E = g
	F = z
	G = A
	goto b
v:
	U = b - 6
	W = U
	X = int32(int64(t<<(uint(U)%32)) | int64(d))
	Y = 0
	goto m
p:
	ae = int32(uint32(v) >> (uint(p-q) % 32))
	goto q
}
func Fn7765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, H, c, l, I, n, J, o, p, q, K, r, s, t, u, L int32
	var N, O, b, P, Q, R, f, S, T, U, V, W, X, Y, Z, aa int32
	var g, v, ab, d, ac, h, w, i, x, j, ad, y, k, ae, z, A int32
	var B, C, D, E, F, G, af, ag, ah, ai, aj, ak, al, am int32
	e = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	l = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != l {
		goto d
	}
	p = l0 + 48
	q = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == q {
		goto e
	}
	r = 14
	s = q
	t = p
	u = 1
f:
	Fn9525(m, s, u, 0, r, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, _consts[50]))
	b = Fn11502(m, N, 8511751, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Q = Fn11253(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 == 0 {
		goto g
	}
h:
	Fn9576(m, l1, 8884579, 7, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9572(m, l1, 8890049, 3, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if X == 1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn12045(m, aa, c+12, 3)
	a = m.M
	if g <= 0 {
		d = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v&127 != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ab)
	d = g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == d {
		goto j
	}
	A = -1
	B = 0
	C = A
	D = base.B2i32(d != A)
	E = e
	F = e
	G = e
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	Fn9574(m, l1, 8932336, 6, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn9574(m, l1, 8759208, 7, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9574(m, l1, 8928797, 8, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9574(m, l1, 8918752, 7, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9572(m, l1, 8854421, 8, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9572(m, l1, 8765182, 7, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9572(m, l1, 8765167, 7, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		o = 0
		r = o
		s = l
		t = e
		u = o
		goto f
	}
a:
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Z
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = int32(uint32(h)>>8) & 255
	i = h & 127
	if i != 0 {
		goto l
	}
	x = w
m:
	j = h & 65535
	ad = base.B2i32(2130771967 < j*16777472)
	if 2130771967 < j*16777472 {
		goto n
	}
	y = 0
o:
	k = j - 1
	ae = base.B2i32(uint32(k) < 255)
	if uint32(k) < 255 {
		goto p
	}
	z = 0
q:
	B = ad
	C = x
	D = base.B2i32(i != 0) & base.B2i32(254 < uint32(k))
	E = y
	F = ae
	G = z
	goto k
l:
	x = -1
	goto m
n:
	y = w
	goto o
p:
	z = i
	goto q
}
func Fn7919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, R, x, y, S, b, z, k, A, f, d, T, B, C, D, U int32
	var c, V, e, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, h, ah int32
	var ai, E, aj, ak, al, am, l, n, o, F, G, H, p, I, q, an int32
	var ao, ap, aq, g, ar, J, as, at, r, s, t, K, L, N, u, O int32
	var v, au, av, i, j, aw, P, ax, Q int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 1 {
		goto m
	}
	if uint32(w) < 255 {
		b = l1
		goto h
	}
	y = 0
	Fn8924(m, y, 2, 8750137, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	return 0
h:
	z = 0
	k = b + 16
	if b != 0 {
		goto n
	}
	A = z
o:
	f = Fn27818(m, l0, A)
	a = m.M
	if f != 0 {
		goto p
	}
	Q = z
q:
	return Q
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if R != 48 {
		goto r
	}
	x = 0
s:
	b = x
	goto h
r:
	x = l1
	goto s
e:
	return 0
n:
	A = k
	goto o
p:
	if b == 0 {
		goto f
	}
	d = Fn27955(m, f)
	a = m.M
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(T)
	switch l0 {
	case 0, 6:
		goto t
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at != d {
		goto f
	}
	r = 0
	if d == r {
		v = r
		goto i
	}
	s = k
	t = f
	K = d
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == N {
		goto v
	}
	v = L - N
i:
	if v != 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 != 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	return b
f:
	i = Fn27955(m, f)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if i != 0 {
		goto x
	}
y:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(ax)
	Q = j
	goto q
t:
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	if B != 0 {
		goto z
	}
	C = 25709480
	*(*int32)(unsafe.Add(a, _consts[47])) = C
	D = C
A:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U != 0 {
		goto B
	}
	af = 0
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(af)
b:
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(ag)
a:
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	if h == 0 {
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ai - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto g
	}
	Fn9438(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
g:
	if d != 1 {
		goto j
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak != 67 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	return al
z:
	D = B
	goto A
B:
	c = Fn27815(m, 14)
	a = m.M
	V = 1
	*(*uint16)(unsafe.Add(a, _consts[52])) = uint16(V)
	if c == 0 {
		goto a
	}
	e = Fn27955(m, c)
	a = m.M
	if c == 9163696 {
		goto b
	}
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W&223 != 85 {
		goto d
	}
	if e == 1 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X&223 != 84 {
		goto d
	}
	if e == 2 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Y&223 != 70 {
		goto d
	}
	if e == 3 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Z != 45 {
		goto d
	}
	if e == 4 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa != 56 {
		goto d
	}
c:
	if e == 5 {
		goto b
	}
	if c == 9160702 {
		goto b
	}
C:
	if e == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab&223 != 85 {
		goto a
	}
	if e == 1 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&223 != 84 {
		goto a
	}
	if e == 2 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ad&223 != 70 {
		goto a
	}
	if e == 3 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ae != 56 {
		goto a
	}
	if e == 4 {
		goto b
	}
	goto a
d:
	if c == 9160702 {
		goto b
	}
	goto C
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != d {
		goto k
	}
	l = 0
	if d == l {
		q = l
		goto l
	}
	n = k
	o = f
	F = d
D:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if G == H {
		goto E
	}
	q = G - H
l:
	if q != 0 {
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[54])) = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ap&64 != 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	return b
k:
	g = Fn9485(m, d&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 22
	J = g + 16
	if d != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[54])) = g
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(J+d))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	return g
E:
	p = 1
	I = F - p
	if I != 0 {
		n = n + p
		o = o + p
		F = I
		goto D
	}
	q = l
	goto l
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
	goto G
H:
	return b
I:
	base.MemoryCopy(m, J, f, d)
	goto J
v:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto u
	}
	v = r
	goto i
w:
	return b
x:
	base.MemoryCopy(m, P, f, i)
	goto y
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ab, d, B, C, ac, n, e, D, u, h, v, i, w, ad, ae, x int32
	var E, F, G, o, p, af, ag, ah, H, I, q, f, ai, r, y, g int32
	var aj, ak, al, am, an, J, K, b, ao, L, N, ap, aq, O, ar, as int32
	var at, s, au, av, z, aw, ax, P, Q, A, R, S, ay, T, t, az int32
	var k, aA, U, aB, aC, aD, V, W, X, aE, l, aF, Y, aG, aH, aI int32
	var j, aJ, aK, Z, aa, aL, c int32
	_ = aH
	ab = m.G0
	d = ab - 4112
	m.G0 = d
	B = 35
	C = Fn27947(m, l1, B)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ac == B {
		goto h
	}
	n = 0
i:
	if n == 0 {
		goto j
	}
	e = 0
	D = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if D != 0 {
		goto k
	}
	G = l1
l:
	o = G
	p = 0
c:
	af = Fn27806(m, p)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ah = Fn27806(m, ag)
	a = m.M
	H = Fn27955(m, n)
	a = m.M
	if H == 0 {
		c = e
		goto b
	}
	if af-ah != 0 {
		goto m
	}
	I = 6
n:
	q = l1 + I
	f = Fn27955(m, q)
	a = m.M
	if 4095 < uint32(f) {
		c = e
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ai != 114 {
		c = e
		goto b
	}
	r = f - H
	if r != 0 {
		goto o
	}
p:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+16+r))) = uint8(y)
	g = Fn7854(m, q, r, y, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn8907(m, d+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto q
	}
	K = 16
	b = Fn27596(m, d+K, K, d+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if b == 0 {
		goto r
	}
	if l5 == 0 {
		goto d
	}
	L = 8628937
	N = 8877130
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aq = Fn27955(m, L)
	a = m.M
	O = Fn11250(m, ap, L, aq)
	a = m.M
	if O == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	as = Fn27955(m, N)
	a = m.M
	at = Fn11250(m, ar, N, as)
	a = m.M
	s = at
t:
	if s == 0 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if au == 6 {
		goto u
	}
v:
	S = 0
	Fn8924(m, S, 2, 8876899, S)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	T = 0
	t = Fn27576(m, b, n+1, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t != 0 {
		goto w
	}
	aH = Fn27526(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	j = T
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aJ&64 != 0 {
		c = j
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aK - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		c = j
		goto b
	}
	aa = j
x:
	Fn9438(m, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aa
b:
	m.G0 = d + 4112
	return c
h:
	n = C
	goto i
j:
	c = 0
	goto b
k:
	u = 9214059
	h = l1
	v = 5
	i = D
y:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w == 0 {
		o = h
		p = i
		goto c
	}
	if v == 0 {
		o = h
		p = i
		goto c
	}
	if i != w {
		goto z
	}
A:
	x = 1
	E = h + x
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F != 0 {
		u = u + x
		h = E
		v = v - x
		i = F
		goto y
	}
	G = E
	goto l
z:
	ad = Fn27806(m, i)
	a = m.M
	ae = Fn27806(m, w)
	a = m.M
	if ad != ae {
		o = h
		p = i
		goto c
	}
	goto A
m:
	I = 0
	goto n
o:
	base.MemoryCopy(m, d+16, q, r)
	goto p
a:
	return 0
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if am&64 != 0 {
		c = e
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J == 0 {
		aa = e
		goto x
	}
	c = e
	goto b
r:
	j = e
	goto e
s:
	s = 0
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	z = av + 16
	if b == 0 {
		A = -1
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn27978(m, aw)
	a = m.M
	if z == 0 {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == 0 {
		goto g
	}
	P = Fn27951(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	if P != 0 {
		A = 0
		goto f
	}
	Fn27552(m, b+8, 14, 0)
	a = m.M
	R = -1
B:
	if R == 0 {
		goto d
	}
	goto v
f:
	R = A
	goto B
g:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	A = Q
	goto f
w:
	k = Fn9459(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	U = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	if t == U {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	V = int32(uint32(aD)>>6) & 1
D:
	if 0 < V {
		goto E
	}
	W = 23109444
F:
	X = Fn9228(m, W, k, 0, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l4 == 0 {
		j = X
		goto e
	}
	l = Fn9485(m, (f+24)&8184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	Y = l + 16
	if f != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+f))) = uint8(aG)
	j = X
	goto e
C:
	V = -1
	goto D
E:
	W = 23109408
	goto F
G:
	base.MemoryCopy(m, Y, q, f)
	goto H
}
func Fn8758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, f, b, c, n, w, x, y, o, z, A, B, C, D, E int32
	var F, g, G, H, I, J, K, L, N, O, P, Q, R, S, h, i int32
	var T, p, U, V, W, X, Y, Z, aa, ab, ac, j, ad, d, q, k int32
	var ae, r, l, af, s, t, ag, ah, ai, aj, ak, al, am, an, ao, e int32
	var ap int32
	var aq, ar, as int64
	_, _ = E, an
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	f = 1
	if l0 == 0 {
		e = f
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		e = f
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		e = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(n)+556))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+128))
	z = *(*int32)(unsafe.Add(a, uint32(o)+556))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 3 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R == 0 {
		goto p
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if S != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[58]))
	if h == 0 {
		goto d
	}
	if l1 != 0 {
		goto q
	}
	i = 61
r:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == T {
		goto d
	}
	p = h + i<<3
	aq = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aq + 1
d:
	U = *(*int32)(unsafe.Add(a, uint32(c)+696))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c+692)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 1 {
		j = 0
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+852))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = ab
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+700))
	switch ad {
	case 0:
		d = 32
		goto g
	case 1:
		goto s
	default:
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+692))
	if t != 0 {
		goto t
	}
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	m.T0[aj].(func(*base.Module, int32))(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+168))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = j
c:
	ap = m.G0
	m.G0 = ap + 32
	return e
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+648))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.T0[G].(func(*base.Module, int32))(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	goto o
p:
	j = 0
	goto f
q:
	i = 62
	goto r
g:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if q != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	if k == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == ae {
		goto e
	}
	r = k + d<<3
	ar = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ar + 1
e:
	if q == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+780))
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == af {
		goto b
	}
	s = l + d<<3
	as = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = as + 1
	goto b
s:
	d = 33
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ag].(func(*base.Module, int32))(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 0
	goto u
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, l, d, n, f, w, o, x, y, i, j, z, A, R, k int32
	var g, h, S, B, T, c, b, U, V, W, X, Y, Z, aa, C, p int32
	var q, ab, ac, ad, ae, D, af, E, ag, F, G, H, ah, ai, I, r int32
	var J, aj, ak, al, am, an, e, ao, K, s, L, ap, N, aq, ar, as int32
	var O, t, P, at, Q, au, av, aw, ax int32
	u = 9214080
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 0 {
		goto f
	}
	l = l1 + 1
	d = u
	n = 6
	f = v
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != w {
		i = d
		j = f
		goto b
	}
	if w == 0 {
		i = d
		j = f
		goto b
	}
	if n == 0 {
		i = d
		j = f
		goto b
	}
	o = 1
	x = d + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		l = l + o
		d = x
		n = n - o
		f = y
		goto g
	}
	i = x
	j = 0
b:
	z = i
	A = j
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A-R != 0 {
		c = l1
		goto c
	}
	k = l1 + 7
	if l4 == 0 {
		c = k
		goto c
	}
	g = Fn27955(m, k)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	B = h + 16
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(T)
	c = k
c:
	b = Fn9493(m, 1, 84)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = Fn9039(m, c, V&-1073741825, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	switch W + 3 {
	case 0, 3:
		goto k
	default:
	}
	Fn9438(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
f:
	z = u
	A = 0
	goto h
a:
	return 0
i:
	base.MemoryCopy(m, B, k, g)
	goto j
k:
	if l3&1024 != 0 {
		goto d
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa == 0 {
		goto d
	}
	C = 0
	p = C
	q = C
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+q)))
	ad = Fn8904(m, ac, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
n:
	H = p + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(H) < uint32(ah) {
		p = H
		q = q + 4
		goto l
	}
d:
	ai = Fn27955(m, c)
	a = m.M
	I = Fn27943(m, c, 47, ai+1)
	a = m.M
	if I != 0 {
		goto o
	}
	r = c
p:
	J = Fn27955(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aj = Fn9495(m, r, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al | 1
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 0 {
		goto q
	}
	as = Fn27955(m, c)
	a = m.M
	O = Fn27943(m, c, 47, as+1)
	a = m.M
	if O != 0 {
		goto r
	}
	t = c
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P != 0 {
		goto t
	}
e:
	Q = t - base.B2i32(1 < t-c) - c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	au = Fn9495(m, c, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
u:
	aw = Fn9228(m, 23125776, b, 0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return aw
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto v
	}
	F = D
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(F+G<<2))) = p
	goto n
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	E = Fn9488(m, af, 4, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
	goto w
o:
	r = I + 1
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = Fn27955(m, e)
	a = m.M
	K = Fn27943(m, e, 47, ao+1)
	a = m.M
	if K != 0 {
		goto x
	}
	s = e
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L != 0 {
		goto z
	}
A:
	N = s - base.B2i32(1 < s-e) - e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aq = Fn9495(m, e, N)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	goto u
x:
	s = K + 1
	goto y
z:
	Fn9438(m, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto A
r:
	t = O + 1
	goto s
t:
	Fn9438(m, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, L, b, r, s, l, f, n, g, o, N, O, p, t, u, v int32
	var i, j, P, Q, R, w, c, S, T, U, V, x, W, X, Y, Z int32
	var aa, ab, ac, ad, d, y, z, ae, A, af, B, C, ag, ah, D, ai int32
	var aj, E, F, ak, al, G, am, an, H, ao, ap, I, J, aq, ar, as int32
	var at, au, av, k, aw, ax, ay, az, q, aA, e int32
	var K, aB, aC int64
	_ = ab
	h = 0
	L = m.G0
	b = L - 352
	m.G0 = b
	r = 9214072
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 0 {
		goto g
	}
	v = r
h:
	i = v
	j = 0
d:
	P = Fn27806(m, j)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = Fn27806(m, Q)
	a = m.M
	if P-R != 0 {
		goto i
	}
	w = 7
j:
	c = l1 + w
	S = Fn8907(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		e = h
		goto b
	}
	switch l2 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn11873(m, 8994656, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = h
b:
	m.G0 = b + 352
	return e
g:
	l = l1 + 1
	f = r
	n = 6
	g = s
q:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		i = f
		j = g
		goto d
	}
	if n == 0 {
		i = f
		j = g
		goto d
	}
	if g != o {
		goto r
	}
s:
	p = 1
	t = f + p
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u != 0 {
		l = l + p
		f = t
		n = n - p
		g = u
		goto q
	}
	v = t
	goto h
r:
	N = Fn27806(m, g)
	a = m.M
	O = Fn27806(m, o)
	a = m.M
	if N != O {
		i = f
		j = g
		goto d
	}
	goto s
i:
	w = h
	goto j
a:
	return 0
c:
	if k == -1 {
		goto t
	}
	q = 0
	Fn7451(m, q, q, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = 1
	goto b
p:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	au = Fn12067(m, c, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = au
	goto c
e:
	aq = Fn12069(m, c, -1, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = aq
	goto c
o:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = I
	J = I
	goto e
n:
	G = Fn12059(m, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if G == 0 {
		H = -1
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = an
	H = 0
u:
	if H == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	Fn9215(m, l0, l4, 8, 2, 1, 29, 8564850, b - -64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = h
	goto b
f:
	ak = Fn12069(m, c, F, -1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = ak
	goto c
m:
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = E
	F = E
	goto f
l:
	C = Fn12058(m, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if C == 0 {
		D = -1
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = ah
	D = 0
w:
	if D == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	Fn9215(m, l0, l4, 8, 2, 1, 29, 8564824, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = h
	goto b
k:
	U = Fn12066(m, c, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto y
	}
z:
	ad = m.G0
	d = ad - 48
	m.G0 = d
	y = Fn27732(m, c, d+44, 25709156, 25709160, 1)
	a = m.M
	z = -1
	if y == z {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	if l3 != 0 {
		goto B
	}
	A = 0
C:
	af = Fn27727(m, y, ae, A)
	a = m.M
	B = af
D:
	m.G0 = d + 48
	k = B
	goto c
y:
	x = Fn27895(m, c, 8425703)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 0 {
		goto E
	}
	ab = Fn27885(m, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto z
E:
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	Y = Fn8972(m, X, b+80, 256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn9215(m, l0, l4, 8, 2, 1, 17, 8567338, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	B = z
	goto D
B:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	A = d + 8
	goto C
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+348))
	F = ai
	goto f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+348))
	J = ao
	goto e
t:
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = Fn8972(m, aw, b+80, 256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn9215(m, l0, l4, 8, 2, 1, 29, 8575836, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn9334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, o, p, H, c, I, J, e, d, q, r, f, s, g, t int32
	var u, v, w, x, K, L, N, h, y, O, i, z, A, P, j, Q int32
	var R, S, T, U, V, W, X, Y, Z, k, B, aa, l, C, D, ab int32
	var n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, E, am, F, an, ao int32
	G = m.G0
	b = G - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o+p<<4)+8)))
	if H == 254 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	e = I + J*56
	d = *(*int32)(unsafe.Add(a, uint32(e)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 255
	r = q + d<<2
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if f != aa {
		goto e
	}
	n = d
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(n)>>3)&536870908)))
	if int32(uint32(ad)>>(uint(n)%32))&1 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+p<<5)+28)))
	Fn9349(m, b, o+af<<4, base.B2i32(ah&48 != 16))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn9338(m, l0, l0, aj, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if al == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		goto b
	}
	g = 0
	t = s
g:
	u = 2
	v = g << (uint(u) % 32)
	w = *(*int32)(unsafe.Add(a, uint32(r+v)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = *(*int32)(unsafe.Add(a, uint32(L+N*56)+24))
	y = K + h<<(uint(u)%32)
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if w != O {
		goto h
	}
	j = h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(Q+int32(uint32(j)>>3)&536870908)))
	if int32(uint32(R)>>(uint(j)%32))&1 != 0 {
		goto j
	}
	k = t
k:
	B = g + 1
	if uint32(B) < uint32(k) {
		g = B
		t = k
		goto g
	}
	goto b
h:
	i = y + 4
	z = h
l:
	A = z + 1
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != P {
		i = i + 4
		z = A
		goto l
	}
	j = A
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	U = *(*int32)(unsafe.Add(a, uint32(T+v)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V+W<<5)+28)))
	Fn9349(m, b, S+U<<4, base.B2i32(X&48 != 16))
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
		k = Z
		goto k
	}
c:
	return
e:
	l = d<<2 + q + 4
	C = d
m:
	D = C + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if f != ab {
		l = l + 4
		C = D
		goto m
	}
	n = D
	goto f
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, D, E, s, F, c, t, G, H, u, I, J, K, b, v, w int32
	var L, N, O, d, P, e, Q, f, R, S, T, g, x, U, h, V int32
	var i, W, j, X, Y, Z, k, y, aa, l, ab, n, z, A, B, o int32
	var ac, p, ad, ae, af, q, C, ag, ah, ai int32
	_, _, _ = R, X, ad
	r = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < r {
		goto h
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(s != 142)&base.B2i32(s != 132) == 0 {
		goto i
	}
	Fn9693(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9688(m, l0, l1, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(b) <= 532 {
		goto j
	}
	w = b - 533
	if 9 < uint32(w) {
		goto e
	}
	if int32(1)<<(uint(w)%32)&617 == 0 {
		goto e
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = ab
	B = l
l:
	o = A + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(ac) {
		q = o
		C = B
		goto m
	}
	p = o
n:
	ad = Fn11736(m, l0, p, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p
	C = af
m:
	ag = 10
	*(*uint8)(unsafe.Add(a, uint32(q+C+15))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = q
c:
	ai = m.G0
	m.G0 = ai + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto c
	}
	c = l1 + 12
	t = r
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9692(m, l0, G, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = t + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) < uint32(I) {
		c = c + 4
		t = u
		goto o
	}
	goto c
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	A = n
	B = z
	goto l
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(W) {
		k = i
		y = h
		goto q
	}
	j = i
r:
	X = Fn11736(m, l0, j, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = j
	y = Z
q:
	aa = 59
	*(*uint8)(unsafe.Add(a, uint32(k+y+15))) = uint8(aa)
	n = k
	goto f
g:
	if b == 133 {
		goto b
	}
	if b == 279 {
		goto b
	}
	goto d
e:
	switch b - 772 {
	case 0:
		goto b
	case 1:
		goto d
	case 2:
		goto s
	default:
	}
	if uint32(b-1024) < 2 {
		goto b
	}
	goto d
t:
	if v == 1 {
		goto g
	}
	goto b
j:
	v = b - 68
	if uint32(v) <= 3 {
		goto t
	}
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if O != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(Q) {
		g = e
		x = d
		goto v
	}
	f = e
w:
	R = Fn11736(m, l0, f, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	x = T
v:
	U = 59
	*(*uint8)(unsafe.Add(a, uint32(g+x+15))) = uint8(U)
	n = g
	goto f
u:
	f = 1
	goto w
p:
	j = 1
	goto r
k:
	p = 1
	goto n
}
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, j, f, y, z, A, B, C, k, D, l, E, F, G int32
	var H, I, J, n, K, o, L, N, O, P, Q, c, R, S, d, p int32
	var T, U, V, q, W, r, X, s, t, e, Y, Z, u, g, h, i int32
	var aa, ab, v, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am int64
	_, _, _, _ = z, F, H, R
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	if x == 1 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	p = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T&4 != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+(X|l1)<<2)))
	if s == -1 {
		g = p
		goto b
	}
	t = s
n:
	e = t + r
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y != l1 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Z != 0 {
		goto d
	}
	h = e
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ab == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
c:
	m.G0 = b + 48
	return
f:
	Fn9876(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch f - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto g
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
	if uint32(f-768) < 3 {
		goto g
	}
	if f != 256 {
		goto h
	}
g:
	if uint32(b) <= uint32(j) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	z = Fn9913(m, l0, l1, l2, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = y
o:
	Fn9905(m, k, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch E - l {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
j:
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if L&128 != 0 {
		goto s
	}
	P = Fn9459(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
t:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	R = Fn11302(m, o, l1, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	if uint32(b) <= uint32(j) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn9904(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		k = B
		goto o
	}
a:
	return
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if J == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	goto i
q:
	H = Fn9900(m, b+8, 167, l0, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
r:
	F = Fn9860(m, b+8, 167, l0, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
s:
	N = Fn9436(m, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto t
b:
	h = g
	goto e
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l1) < uint32(U) {
		goto u
	}
v:
	h = 0
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = V + l1<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if W != 0 {
		g = q
		goto b
	}
	goto v
k:
	g = p
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != -1 {
		t = u
		goto n
	}
	goto k
	goto k
}
func Fn10341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, d, j, k, L, N, e, l, n, O, o, p, q, r int32
	var s, P, Q, g, t, R, u, v, S, T, w, U, V, h, W, X int32
	var Y, b, x, Z, aa, y, ab, ac, z, ad, ae, af, A, ag, ah, c int32
	var B, C, D, ai, i, E, aj, f, ak, F, G, H, al, am int32
	var an int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + K
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L == 0 {
		goto g
	}
	e = k
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 8 {
		goto i
	}
	o = d
j:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s == 0 {
		goto k
	}
	g = r
	t = s
l:
	if t&255 != 6 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	x = R
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z == 10 {
		goto o
	}
	y = e
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	z = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, x, y, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto b
	}
	if z == 0 {
		goto b
	}
	c = z
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&65280 == 0 {
		f = c
		goto d
	}
	if B&255 == 10 {
		goto r
	}
	i = c
s:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
	f = i
d:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+F))) = an
	G = F
	H = ak
t:
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = H
b:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = m.G0
	m.G0 = am + 32
	return al + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, j, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		e = 25636024
		goto h
	}
a:
	return 0
m:
	h = Fn11641(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h != 0 {
		b = h
		x = h
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = Y
	H = 0
	goto t
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S != 0 {
		goto u
	}
	Fn10097(m, u, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 25636024
v:
	Fn10314(m, d, w, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	c = 25636024
	goto q
i:
	if l != 10 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if O != 8 {
		goto e
	}
	o = n + 8
	goto j
k:
	Fn10097(m, q, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	g = 25636024
	t = Q
	goto l
u:
	w = v
	goto v
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aa + 8
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = C + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if ai == 0 {
		f = D
		goto d
	}
	i = D
	goto s
}
func Fn10378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, p, g, J, q, K, r, L, s, N, O, h, t, u, d int32
	var P, Q, v, R, i, e, w, x, S, T, y, z, j, U, b, f int32
	var k, V, l, W, X, n, A, Y, Z, B, aa, C, ab, D, ac, E int32
	var F, ad, ae, o, af, G, ag, H, ah, ai, aj int32
	var ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + I
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = l1 + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 12 {
		z = r
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	t = O
	u = r
h:
	d = Fn9460(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	i = d
	e = t
	w = u
	x = 2
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if S != 0 {
		goto j
	}
	y = 0
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	b = y
	f = e
	k = w
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + X
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
e:
	if b == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == 26 {
		goto m
	}
	E = b
	F = C
n:
	if F&-1008 != 0 {
		goto b
	}
	Fn11207(m, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	o = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if af == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ag - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aj + 28
c:
	j = 0
	Fn11869(m, j, 8491315, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
	f = 25636024
	k = z
	goto d
o:
	if c == h {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	i = v
	e = h
	w = g
	x = R + 1
	goto i
q:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if p == 10 {
		goto o
	}
	t = h
	u = g
	goto h
g:
	g = l1 + 4
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 12 {
		goto q
	}
	z = g
	goto c
a:
	return 0
p:
	b = 0
	f = h
	k = g
	goto d
j:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	y = T
	goto k
l:
	Fn11795(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ab&2 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	F = ac
	goto n
}
func Fn10471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, e, t, u, f, X, Y, g, h, i, v, c, w, x, y int32
	var z, Z, A, aa, B, C, ab, D, ac, j, ad, ae, af, ag, k, l int32
	var E, F, G, n, H, I, J, K, ah, L, ai, N, O, o, P, aj int32
	var d, ak, Q, R, p, S, q, b, T, al, am, an, U, ao, V, W int32
	var ap, aq int32
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e+t<<2))) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if X != 0 {
		goto c
	}
d:
	g = 1
	h = t + g
	if uint32(h) <= uint32(g) {
		goto e
	}
	i = h
f:
	v = i & 3
	if uint32(h) < 4 {
		goto g
	}
	c = e
	w = 0
	x = 512
	y = r
h:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+B)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = Z + (aa + (ab + (ac + w)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+4))
	af = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = ad & (ae & (af & (x & ag)))
	l = y + B
	if i&-4 != l {
		c = c + 16
		w = j
		x = k
		y = l
		goto h
	}
	if v == 0 {
		o = j
		P = k
		goto i
	}
	E = j
	F = k
	G = l
j:
	n = l0 + (s + G<<2)
	H = E
	I = F
	J = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ah + H
	ai = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = I & ai
	O = J - 1
	if O != 0 {
		n = n + 4
		H = L
		I = N
		J = O
		goto k
	}
	o = L
	P = N
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = Fn9485(m, o&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	R = l0 + aj
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P | 22
	p = d + 16
	S = Q
	q = e
l:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != 0 {
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	U = an - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	V = p + al
	W = S + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(W) <= uint32(ap) {
		p = V
		S = W
		q = q + 4
		goto l
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aq)
	return l1 + 28
c:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	goto d
e:
	i = g
	goto f
g:
	E = 0
	F = 512
	G = r
	goto j
a:
	return 0
m:
	base.MemoryCopy(m, p, b+16, T)
	goto n
}
func Fn10751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, P, e, Q, R, r, s, S, t, u, T, U, V, v, b int32
	var W, X, h, Y, w, Z, x, aa, ab, ac, i, y, ad, z, ae, af int32
	var ag, j, ah, A, ai, B, aj, ak, al, am, c, C, an, f, ao, D int32
	var E, k, l, F, n, G, H, o, ap, aq, ar, p, as, I, at, J int32
	var au, av, aw, ax, ay, az, aA, K, aB, q, aC, L, aD, N, aE, aF int32
	var aG, g int32
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q != 8 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if z == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C&1 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == ao {
		goto c
	}
	if C&4 == 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11573(m, c, ap, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if as == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax
d:
	m.G0 = d + 32
	return g
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r == 10 {
		goto o
	}
	t = e
	u = r
p:
	switch u&255 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		v = 8710061
	}
F:
	b = v
a:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn11871(m, 8679079, d+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Y == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ac
	goto d
D:
	v = 8704188
	goto F
r:
	b = 8779819
	goto a
q:
	b = 8799752
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b = 8493834
	goto a
C:
	b = 8894789
	goto a
B:
	b = 8890053
	goto a
v:
	b = 8414624
	goto a
A:
	b = 8837936
	goto a
z:
	b = 8838188
	goto a
x:
	b = 8868385
	goto a
u:
	b = 8757634
	goto a
t:
	b = 8493975
	goto a
s:
	b = 8459706
	goto a
w:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b = V + 16
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	u = S
	goto p
b:
	return 0
l:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	Fn11869(m, 0, 9033107, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ah == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
g:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = am
	goto d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = m.T0[z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	K = l0 + ay
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(K))) = az
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aC == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aG + 28
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto G
	}
	E = c
H:
	k = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if k != 0 {
		goto I
	}
J:
	if f == 0 {
		goto K
	}
	n = f
L:
	G = base.B2i32(k == n)
	if G == 0 {
		goto M
	}
i:
	o = G
j:
	if o != 0 {
		goto c
	}
	goto n
G:
	E = D
	goto H
I:
	l = k
N:
	if f == l {
		goto O
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F != 0 {
		l = F
		goto N
	}
	goto J
O:
	o = 1
	goto j
K:
	o = 0
	goto j
M:
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H != 0 {
		n = H
		goto L
	}
	goto i
	goto i
}
func Fn10777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, N, O, P, b, Q, R, u, S, T, k, v, w, U, V, W int32
	var X, c, Y, Z, aa, ab, ac, ad, ae, af, ag, x, ah, l, ai, aj int32
	var y, ak, d, al, am, z, A, f, an, B, ao, n, o, C, D, E int32
	var g, F, h, G, ap, p, i, j, aq, H, ar, as, I, J, K, q int32
	var at, r, au, av, e, L, aw, ax, ay, s, az int32
	t = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == S {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if w != 0 {
		goto j
	}
	W = Fn11576(m, b, v, k+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
k:
	if c == 0 {
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ac&12 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if ae&2 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = af + ag
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = b
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto m
	}
	y = l
n:
	if y != 0 {
		d = c
		goto b
	}
	Fn10109(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
b:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&16 != 0 {
		p = b
		i = t
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto f
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b == f {
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if an&1 != 0 {
		goto p
	}
	E = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == b)
	if g == b {
		h = F
		goto c
	}
	if g != 0 {
		E = g
		goto q
	}
	h = F
c:
	G = h
r:
	if G == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = ap
	i = z
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	H = j + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar != 1 {
		goto s
	}
	K = H
t:
	q = K << 4
	at = *(*int32)(unsafe.Add(a, _consts[66]))
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(at-r) < uint32(q) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = r + q
	e = r
	L = i
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	s = l1 + 28
g:
	az = m.G0
	m.G0 = az + 32
	return s
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d = T
	goto b
j:
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		c = U
		goto k
	}
a:
	return 0
l:
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	if Y == 0 {
		goto w
	}
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = ab
	goto g
w:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn10083(m, b, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto x
m:
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	y = aj
	goto n
f:
	Fn10084(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = ay
	goto g
o:
	p = A
	i = z
	goto e
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if B == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = ao
	o = B - 1
z:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = base.B2i32(C == b)
	if C == b {
		h = D
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto z
	}
	h = D
	goto c
y:
	G = 0
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(d)+60))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(I) < uint32(j) {
		goto A
	}
	J = j
B:
	K = as + H - J
	goto t
A:
	J = I
	goto B
u:
	au = Fn10053(m, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	L = i | 262144
	goto v
}
func Fn11160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, e, Q, f, s, t, u, R, j, S, b, c, T, U, V, v int32
	var W, X, Y, k, Z, w, aa, x, y, ab, z, A, g, ac, ad, B int32
	var l, d, C, D, E, ae, n, F, af, h, ag, G, ah, ai, o, aj int32
	var H, ak, I, J, al, am, p, an, K, ao, L, ap, aq, ar, q, as int32
	var N, at, O, i, au, av, aw, r int32
	var ax int64
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + Q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s != 7 {
		goto i
	}
	j = f
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if S == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10579(m, j, e, 14, l1, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		i = k
		goto c
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aw
e:
	return r + 28
c:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10080(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if as == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto a
	}
	i = q
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10583(m, J, e, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if an == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ao - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto a
	}
	i = p
	goto c
i:
	if s != 10 {
		J = f
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = t + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if R != 7 {
		J = u
		goto f
	}
	j = u
	goto j
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		h = d
		goto h
	}
	if C&255 == 10 {
		goto l
	}
	n = d
m:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
	h = n
h:
	ax = *(*int64)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(G))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aj == 0 {
		r = l1
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I == 0 {
		i = o
		goto c
	}
	r = l1
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+(ab|b)<<2)))
	if z != -1 {
		goto o
	}
p:
	l = 0
q:
	if l == 0 {
		goto d
	}
	d = l
	goto g
k:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T&4 == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(U) <= uint32(b) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = V + b<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if W != 0 {
		d = v
		goto g
	}
	goto d
b:
	return 0
o:
	A = z
r:
	g = A + y
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ac != b {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ad == 0 {
		l = g
		goto q
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != -1 {
		A = B
		goto r
	}
	goto p
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ae == 0 {
		h = E
		goto h
	}
	n = E
	goto m
}
func Fn11342(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, G, d, H, r, I, f, s, J, K, t, u, L, N, g, c int32
	var O, v, P, k, w, Q, b, x, h, y, R, S, T, z, A, i int32
	var B, U, e, V, W, X, l, C, n, Y, D, Z, j, E, aa, o int32
	var ab, ac, F, p int32
	_ = ab
	q = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H&4 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto i
	}
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 != 0 {
		p = l0
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	p = l0
c:
	m.G0 = d + 16
	return p
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = Fn9462(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23159960
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	if uint32(g) < 9 {
		k = 8
		goto d
	}
	if 33554433 <= uint32(g) {
		goto k
	}
	k = int32(2) << (uint(base.I32_clz(g-1)^31) % 32)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto l
	}
m:
	p = c
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = I + 20
	s = r * 24
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f-12))))
	if J != 0 {
		goto o
	}
p:
	t = 24
	u = s - t
	if u != 0 {
		f = f + t
		s = u
		goto n
	}
	goto j
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K == 0 {
		goto b
	}
	goto p
a:
	return 0
k:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	v = 0
	Fn9433(m, v, 9228268, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = v
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Q
	x = w
	h = q
	y = q
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = T
	A = h
	i = S
	B = b + 24
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U != 0 {
		goto t
	}
e:
	F = x - 1
	if F != 0 {
		b = B
		x = F
		h = A
		y = i
		goto q
	}
	goto m
r:
	z = h
	A = h + 1
	i = y
	B = b + 16
	goto s
t:
	if i != 0 {
		l = i
		goto f
	}
	e = Fn11639(m, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		l = e
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X - 1
	l = e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C&65280 == 0 {
		o = b
		goto g
	}
	if C&255 != 10 {
		j = b
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if Y != 1 {
		j = b
		goto h
	}
	D = n + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if Z == 0 {
		o = D
		goto g
	}
	j = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
	o = j
g:
	ab = Fn11285(m, c, l, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, c, A, f, g, B, j, C, D, E, k, F, G, l, n int32
	var o, H, I, J, b, K, L, h, p, N, O, P, Q, R, S, e int32
	var T, q, U, V, W, X, r, d, s, Y, t, u, Z, aa, i, v int32
	var ab, w, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	c = Fn11646(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		goto f
	}
	l = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H != 6 {
		goto h
	}
	b = n
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	h = L + o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 1 {
		goto c
	}
	if p&1 != 0 {
		goto j
	}
	R = Fn9490(m, b, 1, h, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T & -513
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = ab + 1
	if w != 0 {
		goto l
	}
m:
	return
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn9436(m, f&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	j = g + 16
	if f != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, j, c+16, f)
	goto o
f:
	l = 6
	goto g
h:
	Fn11638(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = J
	goto i
c:
	q = h&-8 + 24
	if p&1 != 0 {
		goto p
	}
	W = Fn9485(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 22
	d = W
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	s = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Y + s
	if t != 0 {
		goto r
	}
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		i = d
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa - 1
	i = d
	goto d
j:
	P = Fn9491(m, b, 1, h, 24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
	goto k
p:
	U = Fn9436(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 150
	d = U
	goto q
r:
	u = 16
	base.MemoryCopy(m, d+u, b+u, t)
	goto s
l:
	x = 16
	base.MemoryCopy(m, i+o+x, v+x, w)
	goto m
}
func Fn11404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, s, t, c, b, u, v, w, x, i, y, z, A, B, C int32
	var D, e, E, F, j, k, l, G, H, I, g, J, n, K, L, N int32
	var O, P, Q, R, S, f, T, U, V, W, o, X, Y, Z, aa, h int32
	var p, ab, ac, ad, ae, af, q, ag int32
	var ah, ai int64
	_ = ae
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[69]))
	c = l0
f:
	b = Fn9436(m, 44)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+32))))
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	i = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+37)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	ah = *(*int64)(unsafe.Add(a, uint32(c+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
	A = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	C = Fn11283(m, t, i, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn11857(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 0 {
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R != H {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[71]))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 == 0 {
		goto j
	}
k:
	V = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
b:
	q = c + 36
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag != 0 {
		c = q
		goto f
	}
d:
	m.G0 = d + 16
	return
a:
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	j = F - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	Fn27978(m, e)
	a = m.M
c:
	Fn27978(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if l2 == 2 {
		goto l
	}
	k = 25640212
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[72])) = l
	Fn11318(m, l, 8495, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
l:
	k = 25636632
	goto m
e:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o != 0 {
		goto n
	}
	h = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, h, ab, ac, ad, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, K, L, N, O, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	goto k
n:
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = *(*int32)(unsafe.Add(a, _consts[70]))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, o, X, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto o
}
func Fn11679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, x, V, W, l, X, Y, y, z, A, B, Z, C, D, g int32
	var n, E, F, aa, o, ab, ac, h, G, p, H, I, ad, q, d, e int32
	var ae, J, af, c, f, i, ag, r, s, t, u, K, L, N, v, O int32
	var j, k, P, ah, Q, ai, R, w int32
	var S, T float64
	U = m.G0
	b = U - 32
	m.G0 = b
	x = l1 + 16
	V = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = 0
	X = Fn11629(m, x, W, b+16, b+8, l, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch X - 4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
f:
	if uint32(l0) <= 9 {
		goto i
	}
	C = b + 31
	if l0 < 0 {
		goto j
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ac)
	h = l0
	G = C
k:
	p = G - 1
	H = 10
	I = base.I32_div_u_s(h, H)
	ad = h - I*H | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	if 9 < uint32(h) {
		h = I
		G = p
		goto k
	}
	q = p
l:
	d = C - q
	e = Fn9485(m, d&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	J = e + 16
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 534
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d+J))) = uint8(af)
	c = e
	f = d
o:
	if c == l1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = base.B2i32(uint32(f) < uint32(i))
	if uint32(f) < uint32(i) {
		goto q
	}
	r = i
r:
	s = 0
	if r == s {
		j = s
		goto c
	}
	t = c + 16
	u = x
	K = r
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L == N {
		goto t
	}
	j = L - N
c:
	if j != 0 {
		k = j
		goto d
	}
	k = base.B2i32(uint32(i) < uint32(f)) - ag
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	if P&128 != 0 {
		goto u
	}
	Fn9438(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	R = 0
	w = base.B2i32(R < k) - base.B2i32(k < R)
e:
	m.G0 = b + 32
	return w
h:
	S = *(*float64)(unsafe.Add(a, uint32(b)+8))
	T = base.F64_convert_i32_s(l0)
	if base.F64_gt(S, T) != 0 {
		goto v
	}
	z = 1
w:
	if base.F64_ne(S, T) != 0 {
		goto x
	}
	A = 0
y:
	w = A
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = base.B2i32(y < l0) - base.B2i32(l0 < y)
	goto e
a:
	return 0
v:
	z = -1
	goto w
x:
	A = z
	goto y
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[73])))
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c = B
	f = Z
	goto o
j:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	g = D - l0
	n = b + 30
z:
	E = 10
	F = base.I32_div_u_s(g, E)
	aa = g - F*E | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aa)
	o = n - 1
	if 9 < uint32(g) {
		g = F
		n = o
		goto z
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	q = o
	goto l
m:
	base.MemoryCopy(m, J, q, d)
	goto n
p:
	k = 0
	goto d
q:
	r = f
	goto r
t:
	v = 1
	O = K - v
	if O != 0 {
		t = t + v
		u = u + v
		K = O
		goto s
	}
	j = s
	goto c
u:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn11788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, aa, ab, z, A, B, C, ac, ad, D int64
	var E, h, F, c, G, H, l, I, n, o, ae, J, i, K, j, p int32
	var L, N, af, ag, q, r, ah, O, P, d, e, b, Q, f, R, S int32
	var T, k, s, U, V, W, X, ai, t, u, aj, Y, Z, v, g int32
	w = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E < h {
		g = 0
		goto a
	}
	F = 1
	c = h - F
	G = c << 2
	H = l0 + G
	l = 20
	I = *(*int32)(unsafe.Add(a, uint32(H+l)))
	n = l1 + l
	o = n + G
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	J = ae + F
	i = base.I32_div_u_s(I, J)
	K = l0 + l
	if uint32(I) < uint32(J) {
		e = E
		b = c
		goto b
	}
	j = K
	p = n
	x = w
	y = w
f:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	z = ab*base.I64_extend_i32_u(i) + y
	A = aa - (x + z&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(A)
	L = 4
	B = 32
	N = p + L
	if uint32(N) <= uint32(o) {
		j = j + L
		p = N
		x = int64(uint64(A)>>(uint(B)%64)) & 1
		y = int64(uint64(z) >> (uint(B) % 64))
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+20)))
	if af != 0 {
		goto g
	}
	if h < 3 {
		goto h
	}
	q = c
	r = h<<2 + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+r-4)))
	if ah != 0 {
		d = q
		goto c
	}
	O = q - 1
	P = r - 4
	if 24 < P {
		q = O
		r = P
		goto i
	}
	d = O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	e = d
	b = d
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == e {
		goto j
	}
	if e < Q {
		g = i
		goto a
	}
d:
	k = K
	C = 0
	s = n
k:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	D = ac - (C + ad)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(D)
	U = 4
	V = s + U
	if uint32(V) <= uint32(o) {
		k = k + U
		C = int64(uint64(D)>>32) & 1
		s = V
		goto k
	}
	W = i + 1
	X = b << 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0+X+20)))
	if ai != 0 {
		g = W
		goto a
	}
	if b < 2 {
		v = b
		goto e
	}
	t = X + 20
	u = b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+t-4)))
	if aj != 0 {
		v = u
		goto e
	}
	Y = u - 1
	Z = t - 4
	if 24 < Z {
		t = Z
		u = Y
		goto l
	}
	v = Y
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	g = W
a:
	return g
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = ag
	b = c
	goto b
h:
	d = c
	goto c
j:
	f = e<<2 + 16
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	if R != S {
		goto n
	}
	T = 4
	if 24 < f+T {
		f = f - T
		goto m
	}
	goto d
n:
	if uint32(S) <= uint32(R) {
		goto d
	}
	g = i
	goto a
}
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fV, b, bU, k, aI, bV, bW, aJ, bX, aK, bY, bZ, aL, b0, aM, b1 int32
	var aN, aO, b2, aP, b3, b4, o, p, s, z, fW, aQ, R, S, aR, b5 int32
	var aS, b6, b7, aT, T, U, aU, b8, b9, ca, aV, V, aW, cb, aX, cc int32
	var cd, aY, q, t, fX, fY, aZ, fZ, W, A, a0, ce, cf, cg, f0, ch int32
	var ci, cj, ck, cl, a1, cm, cn, co, cp, f1, cq, a2, cr, a3, a4, cs int32
	var X, f2, f3, f4, f5, f6, ct, cu, cv, f7, cw, r, c, f8, i, cx int32
	var a5, cy, f9, cz, Y, B, cA, ga, a6, cB, cC, cD, Z, gb, cE, cF int32
	var a7, cG, gc, cH, aa, C, cI, gd, a8, cJ, cK, cL, ab, ge, cM, cN int32
	var a9, cO, gf, cP, ac, D, cQ, gg, ba, cR, cS, cT, ad, gh, cU, bb int32
	var cV, gi, cW, cX, bc, cY, bd, cZ, c0, gj, c1, g, l, be, u, c2 int32
	var c3, c4, c5, bf, c6, c7, c8, bg, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, ae, af, bh, ag, do, dp, gk, bi, dq int32
	var dr, E, ah, ai, bj, ds, bk, dt, du, dv, dw, dx, v, aj, dy, d int32
	var gl, dz, gm, dA, gn, dB, gp, dC, gq, dD, gr, dE, gs, dF, gt, gu int32
	var dG, dH, dI, dJ, bl, dK, gv, dL, ak, F, dM, gw, bm, dN, dO, dP int32
	var al, gx, dQ, dR, bn, dS, gy, dT, am, G, dU, gz, bo, dV, dW, dX int32
	var an, gA, dY, dZ, bp, d0, gB, d1, ao, H, d2, gC, bq, d3, d4, d5 int32
	var ap, gD, d6, br, d7, gE, d8, d9, bs, ea, bt, eb, gF, ec, ed, ee int32
	var gG, e, gH, j, ef, bu, eg, gI, eh, aq, I, ei, gJ, bv, ej, ek int32
	var el, ar, gK, em, en, bw, eo, gL, ep, as, J, eq, gM, bx, er, es int32
	var et, at, gN, eu, ev, by, ew, gO, ex, au, K, ey, gP, bz, ez, eA int32
	var eB, av, gQ, eC, bA, eD, gR, eE, eF, bB, eG, bC, eH, eI, gS, eJ int32
	var h, n, bD, w, eK, eL, eM, eN, bE, eO, eP, eQ, bF, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, aw, ax, bG, ay int32
	var e6, e7, gT, bH, e8, e9, L, az, aA, bI, fa, bJ, fb, fc, fd, fe int32
	var ff, x, aB, fg, f, gU, fh, gV, fi, gW, fj, gX, fk, gY, fl, gZ int32
	var fm, g0, fn, g1, g2, fo, fp, fq, fr, bK, fs, g3, ft, aC, N, fu int32
	var g4, bL, fv, fw, fx, aD, g5, fy, fz, bM, fA, g6, fB, aE, O, fC int32
	var g7, bN, fD, fE, fF, aF, g8, fG, fH, bO, fI, g9, fJ, aG, P, fK int32
	var ha, bP, fL, fM, fN, aH, hb, fO, bQ, fP, hc, fQ, fR, bR, fS, bS int32
	var fT, Q, fU, bT int32
	var y int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ga, gd, gg, gw, gz, gC, gJ, gM, gP, g4, g7, ha
	fV = m.G0
	b = fV - 96
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	if l1 == 3 {
		goto y
	}
	fY = Fn27955(m, l0)
	a = m.M
	aZ = Fn27943(m, l0, 58, fY+1)
	a = m.M
	if aZ == 0 {
		goto z
	}
	W = aZ + 1
k:
	A = W + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	ce = a0 & 255
	if ce == 32 {
		W = A
		goto k
	}
	if 4294967290 < uint32(a0-14) {
		W = A
		goto k
	}
	cf = 1
	switch ce - 43 {
	case 0:
		cg = cf
		goto l
	default:
	case 2:
		goto A
	}
	ch = A - 1
	ci = a0
	cj = cf
B:
	ck = 0
	cl = ci - 48
	if uint32(cl) <= 9 {
		goto C
	}
	a2 = ck
D:
	if cj != 0 {
		goto E
	}
	cr = a2
F:
	a3 = aZ - l0
	a4 = cr
G:
	cs = 47
	if uint32(cs) <= uint32(a3) {
		goto H
	}
	X = a3
I:
	if X != 0 {
		goto J
	}
K:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+b))) = uint8(f2)
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f3 == 91 {
		goto L
	}
	gF = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(gF)
	ec = 65535
	ed = a4 & ec
	ee = 8
	gG = (ed<<(uint(ee)%32) | int32(uint32(ed)>>(uint(ee)%32))) & ec
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(gG)
	e = b + 48 | 4
	gH = m.G0
	j = gH - 16
	switch int32(0) {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 5
c:
	Q = 16
m:
	if l2 == 0 {
		goto n
	}
	if l3 == 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(Q) < uint32(fU) {
		goto O
	}
	bT = fU
P:
	if bT != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
n:
	m.G0 = b + 96
	return
y:
	bU = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bU)
	k = b + 48 | 2
	aI = 107
	if (k^l0)&bU != 0 {
		goto S
	}
	if l0&3 == 0 {
		goto T
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bV)
	if bV == 0 {
		goto U
	}
	bW = 1
	aJ = k + bW
	bX = 106
	aK = l0 + bW
	if aK&3 == 0 {
		goto V
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bY)
	if bY == 0 {
		q = bX
		t = aJ
		goto d
	}
	bZ = 2
	aL = k + bZ
	b0 = 105
	aM = l0 + bZ
	if aM&3 == 0 {
		goto W
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(b1)
	if b1 == 0 {
		q = b0
		t = aL
		goto d
	}
	aN = 3
	aO = k + aN
	b2 = 104
	aP = l0 + aN
	if aP&aN == 0 {
		goto X
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(b3)
	if b3 == 0 {
		q = b2
		t = aO
		goto d
	}
	b4 = 4
	o = 103
	p = k + b4
	s = l0 + b4
	z = 1
f:
	if z == 0 {
		aY = p
		goto o
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if fW == 0 {
		goto Y
	}
	if uint32(o) < 4 {
		T = o
		U = p
		aU = s
		goto p
	}
	aQ = o
	R = p
	S = s
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	b5 = -2139062144
	if (16843008-aR|aR)&b5 != b5 {
		b8 = aQ
		b9 = R
		ca = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR
	aS = 4
	b6 = R + aS
	b7 = S + aS
	aT = aQ - aS
	if 3 < uint32(aT) {
		aQ = aT
		R = b6
		S = b7
		goto Z
	}
	T = aT
	U = b6
	aU = b7
p:
	if T == 0 {
		aY = U
		goto o
	}
	b8 = T
	b9 = U
	ca = aU
aa:
	aV = b8
	V = b9
	aW = ca
ab:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cb)
	if cb == 0 {
		goto ac
	}
	aX = 1
	cc = V + aX
	cd = aV - aX
	if cd != 0 {
		aV = cd
		V = cc
		aW = aW + aX
		goto ab
	}
	aY = cc
o:
	q = 0
	t = aY
d:
	if q != 0 {
		goto ad
	}
ae:
	fX = Fn27955(m, k)
	a = m.M
	Q = fX + 3
	goto m
S:
	T = aI
	U = k
	aU = l0
	goto p
T:
	o = aI
	p = k
	s = l0
	z = 1
	goto f
U:
	q = aI
	t = k
	goto d
V:
	o = bX
	p = aJ
	s = aK
	z = 1
	goto f
W:
	o = b0
	p = aL
	s = aM
	z = 1
	goto f
X:
	o = b2
	p = aO
	s = aP
	z = 1
	goto f
Y:
	q = o
	t = p
	goto d
ac:
	q = aV
	t = V
	goto d
ad:
	base.MemoryFill(m, t, int32(0), q)
	goto ae
z:
	fZ = Fn27955(m, l0)
	a = m.M
	a3 = fZ
	a4 = 0
	goto G
l:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ch = A
	ci = f0
	cj = cg
	goto B
A:
	cg = 0
	goto l
C:
	a1 = ch + 1
	cm = cl
	cn = ck
af:
	co = 10
	cp = cn*co - cm
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cq = f1 - 48
	if uint32(cq) < uint32(co) {
		a1 = a1 + 1
		cm = cq
		cn = cp
		goto af
	}
	a2 = cp
	goto D
E:
	cr = 0 - a2
	goto F
H:
	X = cs
	goto I
J:
	base.MemoryCopy(m, b, l0, X)
	goto K
L:
	f4 = Fn27955(m, b)
	a = m.M
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f4+b-1))) = uint8(f5)
	f6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(f6)
	ct = 65535
	cu = a4 & ct
	cv = 8
	f7 = (cu<<(uint(cv)%32) | int32(uint32(cu)>>(uint(cv)%32))) & ct
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(f7)
	cw = 1
	r = b | cw
	c = b + 48 | 8
	f8 = m.G0
	i = f8 - 16
	switch cw {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 5
e:
	Q = 32
	goto m
a:
	goto e
ah:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if c0 == 58 {
		goto ai
	}
	c1 = r
aj:
	g = 0
	l = c1
	be = c0
	u = -1
ak:
	c2 = 0
	if base.B2i32(be&255 == 58)&base.B2i32(u < c2) == c2 {
		goto al
	}
	bg = 1
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(i|g&7<<(uint(bg)%32)))) = uint16(c9)
	da = l + bg
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if db == c9 {
		goto am
	}
	if g != 7 {
		dG = db
		dH = da
		dI = g
		goto q
	}
an:
	goto e
ag:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	a5 = cx - 48
	if 9 < uint32(a5) {
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32(cy-48) {
		goto ao
	}
	if cx == 48 {
		goto a
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	cz = 48
	Y = f9 - cz
	B = 10
	cA = a5*B + cy - cz
	ga = base.B2i32(uint32(Y) < uint32(B))
	if uint32(Y) < uint32(B) {
		goto ap
	}
	a6 = cA
aq:
	if 255 < uint32(a6) {
		goto a
	}
	if uint32(Y) < uint32(B) {
		goto ar
	}
	cB = 2
as:
	cC = a6
	cD = cB
at:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cC)
	Z = r + cD
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if gb != 46 {
		goto a
	}
	cE = Z + 1
	cF = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	a7 = cF - 48
	if 9 < uint32(a7) {
		goto a
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(Z)+2)))
	if 9 < uint32(cG-48) {
		goto au
	}
	if cF == 48 {
		goto a
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(Z)+3)))
	cH = 48
	aa = gc - cH
	C = 10
	cI = a7*C + cG - cH
	gd = base.B2i32(uint32(aa) < uint32(C))
	if uint32(aa) < uint32(C) {
		goto av
	}
	a8 = cI
aw:
	if 255 < uint32(a8) {
		goto a
	}
	if uint32(aa) < uint32(C) {
		goto ax
	}
	cJ = 2
ay:
	cK = a8
	cL = cJ
az:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cK)
	ab = cL + cE
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ge != 46 {
		goto a
	}
	cM = ab + 1
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	a9 = cN - 48
	if 9 < uint32(a9) {
		goto a
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	if 9 < uint32(cO-48) {
		goto aA
	}
	if cN == 48 {
		goto a
	}
	gf = int32(*(*int8)(unsafe.Add(a, uint32(ab)+3)))
	cP = 48
	ac = gf - cP
	D = 10
	cQ = a9*D + cO - cP
	gg = base.B2i32(uint32(ac) < uint32(D))
	if uint32(ac) < uint32(D) {
		goto aB
	}
	ba = cQ
aC:
	if 255 < uint32(ba) {
		goto a
	}
	if uint32(ac) < uint32(D) {
		goto aD
	}
	cR = 2
aE:
	cS = ba
	cT = cR
aF:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cS)
	ad = cT + cM
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if gh != 46 {
		goto a
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(ad+1))))
	bb = cU - 48
	if 9 < uint32(bb) {
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32(cV-48) <= 9 {
		goto aG
	}
	cZ = bb
aH:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(cZ)
	goto e
ao:
	cC = a5
	cD = 1
	goto at
ap:
	a6 = Y + cA*B
	goto aq
ar:
	cB = 3
	goto as
au:
	cK = a7
	cL = 1
	goto az
av:
	a8 = aa + cI*C
	goto aw
ax:
	cJ = 3
	goto ay
aA:
	cS = a9
	cT = 1
	goto aF
aB:
	ba = ac + cQ*D
	goto aC
aD:
	cR = 3
	goto aE
aG:
	if cU == 48 {
		goto a
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(ad)+3)))
	cW = 48
	cX = gi - cW
	bc = 10
	cY = bb*bc + cV - cW
	if uint32(cX) < uint32(bc) {
		goto aI
	}
	bd = cY
aJ:
	if 255 < uint32(bd) {
		goto a
	}
	cZ = bd
	goto aH
aI:
	bd = cX + cY*bc
	goto aJ
ai:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if gj != 58 {
		goto e
	}
	c1 = r + 1
	goto aj
aK:
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	bl = dJ - 48
	if 9 < uint32(bl) {
		goto a
	}
	dK = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if 9 < uint32(dK-48) {
		goto aL
	}
	if dJ == 48 {
		goto a
	}
	gv = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	dL = 48
	ak = gv - dL
	F = 10
	dM = bl*F + dK - dL
	gw = base.B2i32(uint32(ak) < uint32(F))
	if uint32(ak) < uint32(F) {
		goto aM
	}
	bm = dM
aN:
	if 255 < uint32(bm) {
		goto a
	}
	if uint32(ak) < uint32(F) {
		goto aO
	}
	dN = 2
aP:
	dO = bm
	dP = dN
aQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(dO)
	al = v + dP
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gx != 46 {
		goto a
	}
	dQ = al + 1
	dR = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	bn = dR - 48
	if 9 < uint32(bn) {
		goto a
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(al)+2)))
	if 9 < uint32(dS-48) {
		goto aR
	}
	if dR == 48 {
		goto a
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(al)+3)))
	dT = 48
	am = gy - dT
	G = 10
	dU = bn*G + dS - dT
	gz = base.B2i32(uint32(am) < uint32(G))
	if uint32(am) < uint32(G) {
		goto aS
	}
	bo = dU
aT:
	if 255 < uint32(bo) {
		goto a
	}
	if uint32(am) < uint32(G) {
		goto aU
	}
	dV = 2
aV:
	dW = bo
	dX = dV
aW:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(dW)
	an = dX + dQ
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gA != 46 {
		goto a
	}
	dY = an + 1
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	bp = dZ - 48
	if 9 < uint32(bp) {
		goto a
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(an)+2)))
	if 9 < uint32(d0-48) {
		goto aX
	}
	if dZ == 48 {
		goto a
	}
	gB = int32(*(*int8)(unsafe.Add(a, uint32(an)+3)))
	d1 = 48
	ao = gB - d1
	H = 10
	d2 = bp*H + d0 - d1
	gC = base.B2i32(uint32(ao) < uint32(H))
	if uint32(ao) < uint32(H) {
		goto aY
	}
	bq = d2
aZ:
	if 255 < uint32(bq) {
		goto a
	}
	if uint32(ao) < uint32(H) {
		goto a0
	}
	d3 = 2
a1:
	d4 = bq
	d5 = d3
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(d4)
	ap = d5 + dY
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gD != 46 {
		goto a
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(ap+1))))
	br = d6 - 48
	if 9 < uint32(br) {
		goto a
	}
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(ap)+2)))
	if uint32(d7-48) <= 9 {
		goto a3
	}
	eb = br
a4:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(eb)
	goto a
q:
	g = g + 1
	l = dH
	be = dG
	u = dI
	goto ak
a5:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	dG = gu
	dH = bh + 1
	dI = u
	goto q
g:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	d = 8
	gl = dy<<(uint(d)%32) | int32(uint32(dy)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(gl)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	gm = dz<<(uint(d)%32) | int32(uint32(dz)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(gm)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	gn = dA<<(uint(d)%32) | int32(uint32(dA)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gn)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	gp = dB<<(uint(d)%32) | int32(uint32(dB)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(gp)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	gq = dC<<(uint(d)%32) | int32(uint32(dC)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(gq)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	gr = dD<<(uint(d)%32) | int32(uint32(dD)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(gr)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	gs = dE<<(uint(d)%32) | int32(uint32(dE)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(gs)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	gt = dF<<(uint(d)%32) | int32(uint32(dF)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(gt)
	if aj == 0 {
		goto aK
	}
	goto e
r:
	ds = 1
	bk = i + bj<<(uint(ds)%32)
	dt = (E-bj)<<(uint(ds)%32) + 2
	if dt != 0 {
		goto a6
	}
a7:
	if 6 < E {
		v = ah
		aj = ai
		goto g
	}
	du = 1
	dv = 7 - E
	if dv <= du {
		goto a8
	}
	dw = dv
a9:
	dx = dw << 1
	if dx == 0 {
		v = ah
		aj = ai
		goto g
	}
	base.MemoryFill(m, bk, int32(0), dx)
	v = ah
	aj = ai
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(i|g&7<<1))) = uint16(ae)
	bh = l + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ag == 0 {
		goto ba
	}
	if g == 7 {
		goto a
	}
	if ag == 58 {
		goto a5
	}
	if ag != 46 {
		goto a
	}
	if base.B2i32(u < 0)&base.B2i32(uint32(g) <= 5) != 0 {
		goto a
	}
	do = 1
	dp = g + do
	gk = 0
	*(*uint16)(unsafe.Add(a, uint32(i|dp&7<<(uint(do)%32)))) = uint16(gk)
	bi = dp
s:
	dq = 0
	dr = base.B2i32(ag == dq)
	if u < dq {
		v = l
		aj = dr
		goto g
	}
	E = bi
	ah = l
	ai = dr
	bj = u
	goto r
t:
	dd = 4
	de = dc + bf<<(uint(dd)%32)
	df = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	dg = df - 48
	if 10 <= uint32(dg) {
		goto bb
	}
	di = dg
bc:
	dj = de<<(uint(dd)%32) + di
	dk = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	dl = dk - 48
	if 10 <= uint32(dl) {
		goto bd
	}
	dn = dl
be:
	ae = dj<<4 + dn
	af = 4
	goto h
bf:
	dc = c8 - 87
	goto t
al:
	c3 = base.I32_extend8_s(be)
	c4 = c3 - 48
	if 10 <= uint32(c4) {
		goto bg
	}
	bf = c4
bh:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	c7 = c6 - 48
	if uint32(c7) < 10 {
		dc = c7
		goto t
	}
	c8 = c6 | 32
	if uint32(c8-97) <= 5 {
		goto bf
	}
	ae = bf
	af = 1
	goto h
bg:
	c5 = c3 | 32
	if 5 < uint32(c5-97) {
		goto an
	}
	bf = c5 - 87
	goto bh
am:
	E = g
	ah = da
	ai = bg
	bj = g
	goto r
bi:
	ae = dj
	af = 3
	goto h
bj:
	ae = de
	af = 2
	goto h
bb:
	dh = df | 32
	if 5 < uint32(dh-97) {
		goto bj
	}
	di = dh - 87
	goto bc
bd:
	dm = dk | 32
	if 5 < uint32(dm-97) {
		goto bi
	}
	dn = dm - 87
	goto be
ba:
	if 0 <= u {
		bi = g
		goto s
	}
	if g == 7 {
		bi = g
		goto s
	}
	goto e
a6:
	base.MemoryCopy(m, bk-E<<1+14, bk, dt)
	goto a7
a8:
	dw = du
	goto a9
aL:
	dO = bl
	dP = 1
	goto aQ
aM:
	bm = ak + dM*F
	goto aN
aO:
	dN = 3
	goto aP
aR:
	dW = bn
	dX = 1
	goto aW
aS:
	bo = am + dU*G
	goto aT
aU:
	dV = 3
	goto aV
aX:
	d4 = bp
	d5 = 1
	goto a2
aY:
	bq = ao + d2*H
	goto aZ
a0:
	d3 = 3
	goto a1
a3:
	if d6 == 48 {
		goto a
	}
	gE = int32(*(*int8)(unsafe.Add(a, uint32(ap)+3)))
	d8 = 48
	d9 = gE - d8
	bs = 10
	ea = br*bs + d7 - d8
	if uint32(d9) < uint32(bs) {
		goto bk
	}
	bt = ea
bl:
	if 255 < uint32(bt) {
		goto a
	}
	eb = bt
	goto a4
bk:
	bt = d9 + ea*bs
	goto bl
b:
	goto c
N:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eI == 58 {
		goto bm
	}
	eJ = b
bn:
	h = 0
	n = eJ
	bD = eI
	w = -1
bo:
	eK = 0
	if base.B2i32(bD&255 == 58)&base.B2i32(w < eK) == eK {
		goto bp
	}
	bF = 1
	eR = 0
	*(*uint16)(unsafe.Add(a, uint32(j|h&7<<(uint(bF)%32)))) = uint16(eR)
	eS = n + bF
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if eT == eR {
		goto bq
	}
	if h != 7 {
		fo = eT
		fp = eS
		fq = h
		goto u
	}
br:
	goto c
M:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bu = ef - 48
	if 9 < uint32(bu) {
		goto b
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32(eg-48) {
		goto bs
	}
	if ef == 48 {
		goto b
	}
	gI = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	eh = 48
	aq = gI - eh
	I = 10
	ei = bu*I + eg - eh
	gJ = base.B2i32(uint32(aq) < uint32(I))
	if uint32(aq) < uint32(I) {
		goto bt
	}
	bv = ei
bu:
	if 255 < uint32(bv) {
		goto b
	}
	if uint32(aq) < uint32(I) {
		goto bv
	}
	ej = 2
bw:
	ek = bv
	el = ej
bx:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ek)
	ar = b + el
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if gK != 46 {
		goto b
	}
	em = ar + 1
	en = int32(*(*int8)(unsafe.Add(a, uint32(em))))
	bw = en - 48
	if 9 < uint32(bw) {
		goto b
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(ar)+2)))
	if 9 < uint32(eo-48) {
		goto by
	}
	if en == 48 {
		goto b
	}
	gL = int32(*(*int8)(unsafe.Add(a, uint32(ar)+3)))
	ep = 48
	as = gL - ep
	J = 10
	eq = bw*J + eo - ep
	gM = base.B2i32(uint32(as) < uint32(J))
	if uint32(as) < uint32(J) {
		goto bz
	}
	bx = eq
bA:
	if 255 < uint32(bx) {
		goto b
	}
	if uint32(as) < uint32(J) {
		goto bB
	}
	er = 2
bC:
	es = bx
	et = er
bD:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(es)
	at = et + em
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gN != 46 {
		goto b
	}
	eu = at + 1
	ev = int32(*(*int8)(unsafe.Add(a, uint32(eu))))
	by = ev - 48
	if 9 < uint32(by) {
		goto b
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(at)+2)))
	if 9 < uint32(ew-48) {
		goto bE
	}
	if ev == 48 {
		goto b
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(at)+3)))
	ex = 48
	au = gO - ex
	K = 10
	ey = by*K + ew - ex
	gP = base.B2i32(uint32(au) < uint32(K))
	if uint32(au) < uint32(K) {
		goto bF
	}
	bz = ey
bG:
	if 255 < uint32(bz) {
		goto b
	}
	if uint32(au) < uint32(K) {
		goto bH
	}
	ez = 2
bI:
	eA = bz
	eB = ez
bJ:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(eA)
	av = eB + eu
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gQ != 46 {
		goto b
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(av+1))))
	bA = eC - 48
	if 9 < uint32(bA) {
		goto b
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(av)+2)))
	if uint32(eD-48) <= 9 {
		goto bK
	}
	eH = bA
bL:
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(eH)
	goto c
bs:
	ek = bu
	el = 1
	goto bx
bt:
	bv = aq + ei*I
	goto bu
bv:
	ej = 3
	goto bw
by:
	es = bw
	et = 1
	goto bD
bz:
	bx = as + eq*J
	goto bA
bB:
	er = 3
	goto bC
bE:
	eA = by
	eB = 1
	goto bJ
bF:
	bz = au + ey*K
	goto bG
bH:
	ez = 3
	goto bI
bK:
	if eC == 48 {
		goto b
	}
	gR = int32(*(*int8)(unsafe.Add(a, uint32(av)+3)))
	eE = 48
	eF = gR - eE
	bB = 10
	eG = bA*bB + eD - eE
	if uint32(eF) < uint32(bB) {
		goto bM
	}
	bC = eG
bN:
	if 255 < uint32(bC) {
		goto b
	}
	eH = bC
	goto bL
bM:
	bC = eF + eG*bB
	goto bN
bm:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gS != 58 {
		goto c
	}
	eJ = b + 1
	goto bn
bO:
	fr = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bK = fr - 48
	if 9 < uint32(bK) {
		goto b
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	if 9 < uint32(fs-48) {
		goto bP
	}
	if fr == 48 {
		goto b
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	ft = 48
	aC = g3 - ft
	N = 10
	fu = bK*N + fs - ft
	g4 = base.B2i32(uint32(aC) < uint32(N))
	if uint32(aC) < uint32(N) {
		goto bQ
	}
	bL = fu
bR:
	if 255 < uint32(bL) {
		goto b
	}
	if uint32(aC) < uint32(N) {
		goto bS
	}
	fv = 2
bT:
	fw = bL
	fx = fv
bU:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(fw)
	aD = x + fx
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if g5 != 46 {
		goto b
	}
	fy = aD + 1
	fz = int32(*(*int8)(unsafe.Add(a, uint32(fy))))
	bM = fz - 48
	if 9 < uint32(bM) {
		goto b
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if 9 < uint32(fA-48) {
		goto bV
	}
	if fz == 48 {
		goto b
	}
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	fB = 48
	aE = g6 - fB
	O = 10
	fC = bM*O + fA - fB
	g7 = base.B2i32(uint32(aE) < uint32(O))
	if uint32(aE) < uint32(O) {
		goto bW
	}
	bN = fC
bX:
	if 255 < uint32(bN) {
		goto b
	}
	if uint32(aE) < uint32(O) {
		goto bY
	}
	fD = 2
bZ:
	fE = bN
	fF = fD
b0:
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(fE)
	aF = fF + fy
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g8 != 46 {
		goto b
	}
	fG = aF + 1
	fH = int32(*(*int8)(unsafe.Add(a, uint32(fG))))
	bO = fH - 48
	if 9 < uint32(bO) {
		goto b
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aF)+2)))
	if 9 < uint32(fI-48) {
		goto b1
	}
	if fH == 48 {
		goto b
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aF)+3)))
	fJ = 48
	aG = g9 - fJ
	P = 10
	fK = bO*P + fI - fJ
	ha = base.B2i32(uint32(aG) < uint32(P))
	if uint32(aG) < uint32(P) {
		goto b2
	}
	bP = fK
b3:
	if 255 < uint32(bP) {
		goto b
	}
	if uint32(aG) < uint32(P) {
		goto b4
	}
	fL = 2
b5:
	fM = bP
	fN = fL
b6:
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(fM)
	aH = fN + fG
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if hb != 46 {
		goto b
	}
	fO = int32(*(*int8)(unsafe.Add(a, uint32(aH+1))))
	bQ = fO - 48
	if 9 < uint32(bQ) {
		goto b
	}
	fP = int32(*(*int8)(unsafe.Add(a, uint32(aH)+2)))
	if uint32(fP-48) <= 9 {
		goto b7
	}
	fT = bQ
b8:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(fT)
	goto b
u:
	h = h + 1
	n = fp
	bD = fo
	w = fq
	goto bo
b9:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	fo = g2
	fp = bG + 1
	fq = w
	goto u
i:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	f = 8
	gU = fg<<(uint(f)%32) | int32(uint32(fg)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gU)
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	gV = fh<<(uint(f)%32) | int32(uint32(fh)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(gV)
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	gW = fi<<(uint(f)%32) | int32(uint32(fi)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(gW)
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	gX = fj<<(uint(f)%32) | int32(uint32(fj)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(gX)
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	gY = fk<<(uint(f)%32) | int32(uint32(fk)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(gY)
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	gZ = fl<<(uint(f)%32) | int32(uint32(fl)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(gZ)
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(j)+12)))
	g0 = fm<<(uint(f)%32) | int32(uint32(fm)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(g0)
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(j)+14)))
	g1 = fn<<(uint(f)%32) | int32(uint32(fn)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(g1)
	if aB == 0 {
		goto bO
	}
	goto c
v:
	fa = 1
	bJ = j + bI<<(uint(fa)%32)
	fb = (L-bI)<<(uint(fa)%32) + 2
	if fb != 0 {
		goto ca
	}
cb:
	if 6 < L {
		x = az
		aB = aA
		goto i
	}
	fc = 1
	fd = 7 - L
	if fd <= fc {
		goto cc
	}
	fe = fd
cd:
	ff = fe << 1
	if ff == 0 {
		x = az
		aB = aA
		goto i
	}
	base.MemoryFill(m, bJ, int32(0), ff)
	x = az
	aB = aA
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j|h&7<<1))) = uint16(aw)
	bG = n + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ay == 0 {
		goto ce
	}
	if h == 7 {
		goto b
	}
	if ay == 58 {
		goto b9
	}
	if ay != 46 {
		goto b
	}
	if base.B2i32(w < 0)&base.B2i32(uint32(h) <= 5) != 0 {
		goto b
	}
	e6 = 1
	e7 = h + e6
	gT = 0
	*(*uint16)(unsafe.Add(a, uint32(j|e7&7<<(uint(e6)%32)))) = uint16(gT)
	bH = e7
w:
	e8 = 0
	e9 = base.B2i32(ay == e8)
	if w < e8 {
		x = n
		aB = e9
		goto i
	}
	L = bH
	az = n
	aA = e9
	bI = w
	goto v
x:
	eV = 4
	eW = eU + bE<<(uint(eV)%32)
	eX = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	eY = eX - 48
	if 10 <= uint32(eY) {
		goto cf
	}
	e0 = eY
cg:
	e1 = eW<<(uint(eV)%32) + e0
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	e3 = e2 - 48
	if 10 <= uint32(e3) {
		goto ch
	}
	e5 = e3
ci:
	aw = e1<<4 + e5
	ax = 4
	goto j
cj:
	eU = eQ - 87
	goto x
bp:
	eL = base.I32_extend8_s(bD)
	eM = eL - 48
	if 10 <= uint32(eM) {
		goto ck
	}
	bE = eM
cl:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	eP = eO - 48
	if uint32(eP) < 10 {
		eU = eP
		goto x
	}
	eQ = eO | 32
	if uint32(eQ-97) <= 5 {
		goto cj
	}
	aw = bE
	ax = 1
	goto j
ck:
	eN = eL | 32
	if 5 < uint32(eN-97) {
		goto br
	}
	bE = eN - 87
	goto cl
bq:
	L = h
	az = eS
	aA = bF
	bI = h
	goto v
cm:
	aw = e1
	ax = 3
	goto j
cn:
	aw = eW
	ax = 2
	goto j
cf:
	eZ = eX | 32
	if 5 < uint32(eZ-97) {
		goto cn
	}
	e0 = eZ - 87
	goto cg
ch:
	e4 = e2 | 32
	if 5 < uint32(e4-97) {
		goto cm
	}
	e5 = e4 - 87
	goto ci
ce:
	if 0 <= w {
		bH = h
		goto w
	}
	if h == 7 {
		bH = h
		goto w
	}
	goto c
ca:
	base.MemoryCopy(m, bJ-L<<1+14, bJ, fb)
	goto cb
cc:
	fe = fc
	goto cd
bP:
	fw = bK
	fx = 1
	goto bU
bQ:
	bL = aC + fu*N
	goto bR
bS:
	fv = 3
	goto bT
bV:
	fE = bM
	fF = 1
	goto b0
bW:
	bN = aE + fC*O
	goto bX
bY:
	fD = 3
	goto bZ
b1:
	fM = bO
	fN = 1
	goto b6
b2:
	bP = aG + fK*P
	goto b3
b4:
	fL = 3
	goto b5
b7:
	if fO == 48 {
		goto b
	}
	hc = int32(*(*int8)(unsafe.Add(a, uint32(aH)+3)))
	fQ = 48
	fR = hc - fQ
	bR = 10
	fS = bQ*bR + fP - fQ
	if uint32(fR) < uint32(bR) {
		goto co
	}
	bS = fS
cp:
	if 255 < uint32(bS) {
		goto b
	}
	fT = bS
	goto b8
co:
	bS = fR + fS*bR
	goto cp
O:
	bT = Q
	goto P
Q:
	base.MemoryCopy(m, l2, b+48, bT)
	goto R
}
func Fn12178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, I, f, l, s, t, g, n, o, u, v, w, x, y, z, j int32
	var J, K, A, L, h, k, B, N, d, p, O, e, C, D, q, E int32
	var P, b, Q, R, F, S, T, U, G, H, V, W, c int32
	var r, X, Y int64
	i = 0
	I = m.G0
	f = I - 112
	m.G0 = f
	l = 115
	if l4 == i {
		c = l
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	if l0 == s {
		c = l
		goto a
	}
	if l1 == 0 {
		c = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	if t == 0 {
		h = i
		goto d
	}
	g = 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if uint32(n-97) < 26 {
		goto g
	}
	o = n
h:
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(o)
	if o&255 == 0 {
		goto i
	}
	u = 99
	v = g + 1
	if v != u {
		g = v
		goto f
	}
	w = u
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+f))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[75]))
	if y <= x {
		h = i
		goto d
	}
	z = y
	j = t
k:
	J = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = Fn27948(m, J, f)
	a = m.M
	if K != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	h = L
d:
	if h != 0 {
		goto m
	}
	k = l0
n:
	if k == 0 {
		goto b
	}
	B = Fn27929(m, k, 23243184, 157, 8, 8760)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if B == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d == 1 {
		c = 0
		goto a
	}
	if 30 < uint32(d-1) {
		goto b
	}
	if l1&4 == 0 {
		e = d
		goto e
	}
	p = d - 9
	if 14 < uint32(p) {
		e = d
		goto e
	}
	if int32(base.Ui32(int32(24579))>>(uint(p)%32))&1 == 0 {
		e = d
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[76]))))
	e = O
e:
	C = 1
	if C<<(uint(e)%32)&2134899697 != 0 {
		goto o
	}
	D = 0
p:
	if D != 0 {
		goto b
	}
	q = 2
	if int32(1)<<(uint(e)%32)&2118122481 != 0 {
		goto q
	}
	E = 0
r:
	if E != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	b = m.T0[P].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if b == 0 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	R = *(*int32)(unsafe.Add(a, _consts[78]))
	F = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		goto s
	}
	G = e * 28
	X = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	Y = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	c = H
a:
	m.G0 = f + 112
	return c
g:
	o = n & 95
	goto h
i:
	w = g
	goto j
l:
	A = z - 1
	if A != 0 {
		z = A
		j = j + 8
		goto k
	}
	h = i
	goto d
b:
	V = Fn12175(m, l0, k, l1, l2, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	c = V
	goto a
m:
	k = h
	goto n
c:
	return 0
o:
	D = l1 & C
	goto p
q:
	E = l1 & q
	goto r
s:
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	c = q
	goto a
}
func Fn12191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var p, q, w, x, L, r, a, b, g, N, y, O, z, A, i, B int32
	var C, s, t, j, D, h, k, E, P, F, Q, G, R, S, H, I int32
	var l, u, n, v, d, e, f, J, K, o int32
	_ = O
	p = -1
	if l1 == 0 {
		o = p
		goto b
	}
	if l2 == 0 {
		o = p
		goto b
	}
	if l4 == 0 {
		o = p
		goto b
	}
	if l3 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(c, uint32(l4)))
	if w <= 0 {
		n = l1
		v = l3
		goto c
	}
	x = w + l3
	L = *(*int32)(unsafe.Add(c, uint32(l2)))
	r = l1 + L&-2
	a = l1
	b = l3
e:
	g = int32(*(*int8)(unsafe.Add(c, uint32(b))))
	if 0 <= g {
		goto f
	}
	y = g & 255
	if uint32(g) <= 4294967263 {
		goto g
	}
	O = base.B2i32(uint32(g) < 4294967280)
	if uint32(g) < 4294967280 {
		goto h
	}
	z = 65536
i:
	if uint32(g) < 4294967280 {
		goto j
	}
	A = 4
k:
	i = A
	B = z
	C = y & 15
l:
	if x-b < i {
		n = a
		v = b
		goto c
	}
	s = C
	t = 1
m:
	j = -2
	D = int32(*(*uint8)(unsafe.Add(c, uint32(t+b))))
	if D&192 != 128 {
		d = a
		e = b
		f = j
		goto a
	}
	h = s << 6
	k = h | D&63
	E = t + 1
	if i != E {
		s = k
		t = E
		goto m
	}
	if uint32(k) < uint32(B) {
		d = a
		e = b
		f = j
		goto a
	}
	if 1114111 < uint32(h) {
		d = a
		e = b
		f = j
		goto a
	}
	if s&67108832 == 864 {
		d = a
		e = b
		f = j
		goto a
	}
	if uint32(h) <= 65535 {
		goto n
	}
	if r-a < 4 {
		goto o
	}
	F = k - 65536
	Q = int32(uint32(F) >> 10)
	*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(Q)
	G = 3
	R = int32(uint32(h)>>8)&G | 220
	*(*uint8)(unsafe.Add(c, uint32(a)+2)) = uint8(R)
	S = int32(uint32(F)>>18) | 216
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(S)
	H = 4
	I = G
p:
	*(*uint8)(unsafe.Add(c, uint32(I+a))) = uint8(k)
	l = b + i
	u = a + H
q:
	if uint32(l) < uint32(x) {
		a = u
		b = l
		goto e
	}
	n = u
	v = l
c:
	d = n
	e = v
	f = n - l1
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = d - l1
	J = f
	K = e - l3
r:
	*(*int32)(unsafe.Add(c, uint32(l4))) = K
	o = J
b:
	return o
d:
	q = 0
	*(*int32)(unsafe.Add(c, uint32(l2))) = q
	J = q
	K = q
	goto r
f:
	if !(uint32(r) <= uint32(a)) {
		*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(g)
		N = 0
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(N)
		l = b + 1
		u = a + 2
		goto q
	}
	d = a
	e = b
	f = -3
	goto a
g:
	if !(uint32(g) < 4294967234) {
		i = 2
		B = 128
		C = y & 31
		goto l
	}
	d = a
	e = b
	f = -2
	goto a
h:
	z = 2048
	goto i
j:
	A = 3
	goto k
n:
	if !(uint32(r) <= uint32(a)) {
		P = int32(uint32(h) >> 8)
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(P)
		H = 2
		I = 1
		goto p
	}
	d = a
	e = b
	f = -3
	goto a
o:
	d = a
	e = b
	f = -3
	goto a
}
func Fn12218(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, G, H, b, I, J, K, g, L, k, q, c, l, N, d int32
	var O, n, r, f, s, P, t, u, h, Q, R, S, v, e, w, x int32
	var o, T, y, z, i, U, j, V, A, W, B, C, X, Y, Z, p int32
	var aa int32
	var D, ab, ac int64
	_, _ = J, K
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	Fn12395(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[77]))
	b = m.T0[H].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	p = 0
b:
	aa = m.G0
	m.G0 = aa + 32
	return p
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = b
	goto b
d:
	e = v
	w = 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		goto j
	}
k:
	A = e + 20
	if uint32(s) <= uint32(A) {
		goto l
	}
	B = A
m:
	C = w + 1
	if C != n {
		e = B
		w = C
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[Y].(func(*base.Module, int32))(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
g:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	J = 25695096
	K = 25695092
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	k = g ^ L
	*(*int32)(unsafe.Add(a, _consts[83])) = base.I32_rotl(k, int32(13))
	q = 9
	*(*int32)(unsafe.Add(a, _consts[82])) = k<<(uint(q)%32) ^ base.I32_rotl(g, int32(26)) ^ k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (g*-957401248 | int32(uint32(g*-1640531525)>>27)) * 5
	if l0 < q {
		goto n
	}
	c = 16
o:
	if uint32(c) < uint32(l0) {
		goto p
	}
q:
	if 214748364 < uint32(c) {
		goto e
	}
	l = c * 20
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	d = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto c
	}
	r = 20
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	s = f + n*r
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto t
	}
	t = f
u:
	u = t + 20
	if uint32(u) < uint32(s) {
		goto v
	}
	h = f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q != 0 {
		t = h
		goto u
	}
	v = h
	goto d
n:
	p = b
	goto b
p:
	if 0 <= c {
		c = c << 1
		goto o
	}
	goto q
e:
	R = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
r:
	base.MemoryFill(m, d, int32(0), l)
	goto s
t:
	v = f
	goto d
v:
	h = u
	goto w
j:
	o = d + x&(c-1)*20
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if T != 0 {
		goto x
	}
	j = o
y:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	goto k
x:
	y = o
z:
	z = y + 20
	if uint32(z) < uint32(d+c*r) {
		goto A
	}
	i = d
B:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U != 0 {
		y = i
		goto z
	}
	j = i
	goto y
A:
	i = z
	goto B
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	B = W
	goto m
}
func Fn12334(m *base.Module, l0 int32) {
	b := m.M
	var A, f, h, B, p, q, C, D, k, l, r, c, d, i, e, s int32
	var t, u, E, F, n, G, v, H, I, w, J, o, K, L, x, a int32
	var g, N, j, O, P, y, z int32
	_ = C
	A = m.G0
	f = A - 16
	m.G0 = f
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+20))
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	q = B - p
	if uint32(q) <= 249 {
		goto f
	}
	c = h
	d = p
	i = q
g:
	e = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	s = e & 255
	if 0 <= e {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = I + 1
	if uint32(i) < 2 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if w&192 != 128 {
		goto b
	}
	if uint32(e) <= 4294967263 {
		goto i
	}
	if i == 2 {
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if -65 < J {
		goto b
	}
	o = s<<8 | w
	if uint32(e) <= 4294967279 {
		goto j
	}
	if uint32(i) < 4 {
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(d)+3)))
	if -65 < K {
		goto b
	}
	if uint32(o-62608) < 4294966272 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 4
c:
	m.G0 = f + 16
	return
f:
	C = Fn12331(m, l0)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	r = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if uint32(r) <= uint32(l) {
		goto c
	}
	c = k
	d = l
	i = r - l
	goto g
d:
	return
h:
	t = d + 1
	switch s - 10 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	H = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = H + 1
	goto c
l:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	n = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = n
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = G + n
	if F == 10 {
		goto m
	}
	v = n
n:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + v
	goto c
k:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	u = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = u
	E = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = E + u
	goto c
m:
	v = 2
	goto n
b:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if L&32 == 0 {
		goto o
	}
	y = c
	z = d
p:
	*(*int32)(unsafe.Add(b, uint32(y)+16)) = z + 1
	goto c
i:
	if uint32(e) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 2
	goto c
j:
	if uint32(o) < 57504 {
		goto b
	}
	if base.B2i32(uint32(e) <= 4294967277)&base.B2i32(60831 < uint32(o)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 3
	goto c
o:
	switch int32(80) {
	case 0:
		goto q
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		x = 8782231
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
		goto e
	case 115:
		goto az
	case 116:
		goto aA
	case 117:
		goto aB
	default:
	}
	switch int32(-1419) {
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
		goto e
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
	x = 8847984
u:
	a = x
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(f))) = a
	Fn12326(m, l0, 8, 81, 3, g, g, g, g, 9313814, f)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	O = *(*int32)(unsafe.Add(b, uint32(j)+52))
	*(*int32)(unsafe.Add(b, uint32(j)+52)) = O | 32
	P = *(*int32)(unsafe.Add(b, uint32(j)+16))
	y = j
	z = P
	goto p
bw:
	a = 8704451
	goto a
bv:
	a = 8403380
	goto a
bu:
	a = 8796871
	goto a
bt:
	a = 8796945
	goto a
bs:
	a = 8719826
	goto a
br:
	a = 8913087
	goto a
bq:
	a = 8907313
	goto a
bp:
	a = 8484498
	goto a
bo:
	a = 8590991
	goto a
bn:
	a = 8710124
	goto a
bm:
	a = 8436728
	goto a
bl:
	a = 8591069
	goto a
bk:
	a = 8590796
	goto a
bj:
	a = 8589328
	goto a
bi:
	a = 8392755
	goto a
bh:
	a = 8721439
	goto a
bg:
	a = 8437914
	goto a
bf:
	a = 8511675
	goto a
be:
	a = 8722333
	goto a
bd:
	a = 8698073
	goto a
bc:
	a = 8843456
	goto a
bb:
	a = 8816206
	goto a
ba:
	a = 8897885
	goto a
a9:
	a = 8510638
	goto a
a8:
	a = 8659806
	goto a
a7:
	a = 8902004
	goto a
a6:
	a = 8391051
	goto a
a5:
	a = 8396211
	goto a
a4:
	a = 8903988
	goto a
a3:
	a = 8872648
	goto a
a2:
	a = 8874390
	goto a
a1:
	a = 8838796
	goto a
a0:
	a = 8588863
	goto a
aZ:
	a = 8395825
	goto a
aY:
	a = 8872672
	goto a
aX:
	a = 8698000
	goto a
aW:
	a = 8750773
	goto a
aV:
	a = 8736022
	goto a
aU:
	a = 8533634
	goto a
aT:
	a = 8547728
	goto a
aS:
	a = 8396337
	goto a
aR:
	a = 8588482
	goto a
aQ:
	a = 8711800
	goto a
aP:
	a = 8510551
	goto a
aO:
	a = 8843851
	goto a
aN:
	a = 8510759
	goto a
aM:
	a = 8501018
	goto a
aL:
	a = 8590169
	goto a
aK:
	a = 8934476
	goto a
aJ:
	a = 8543642
	goto a
aI:
	a = 8927668
	goto a
aH:
	a = 8394596
	goto a
aG:
	a = 8848283
	goto a
aF:
	a = 8582861
	goto a
aE:
	a = 8838233
	goto a
aD:
	a = 8929579
	goto a
aC:
	a = 8592251
	goto a
x:
	a = 8601802
	goto a
F:
	a = 8762507
	goto a
aA:
	a = 8392786
	goto a
az:
	a = 8551947
	goto a
e:
	a = 8464191
	goto a
ay:
	a = 8934763
	goto a
am:
	a = 8762168
	goto a
ax:
	a = 8750872
	goto a
aw:
	a = 8669475
	goto a
ar:
	a = 8720911
	goto a
aq:
	a = 8935852
	goto a
t:
	a = 8464673
	goto a
s:
	a = 8391071
	goto a
aj:
	a = 9265304
	goto a
ak:
	a = 8826196
	goto a
G:
	a = 9286225
	goto a
H:
	a = 9271275
	goto a
ai:
	a = 9268582
	goto a
ah:
	a = 8880471
	goto a
Z:
	a = 8907543
	goto a
C:
	a = 9268599
	goto a
an:
	a = 8817123
	goto a
W:
	a = 8907029
	goto a
V:
	a = 8917191
	goto a
X:
	a = 8915280
	goto a
av:
	a = 8906663
	goto a
Y:
	a = 8481132
	goto a
aB:
	a = 8481272
	goto a
ao:
	a = 8906954
	goto a
ag:
	a = 9268569
	goto a
B:
	a = 8481211
	goto a
U:
	a = 8907108
	goto a
T:
	a = 8907146
	goto a
ad:
	a = 8906991
	goto a
S:
	a = 8907068
	goto a
R:
	a = 8660290
	goto a
ac:
	a = 8660250
	goto a
Q:
	a = 8660208
	goto a
au:
	a = 8895295
	goto a
ap:
	a = 8917005
	goto a
P:
	a = 8660751
	goto a
O:
	a = 8806536
	goto a
ab:
	a = 8826742
	goto a
N:
	a = 8825374
	goto a
al:
	a = 9235406
	goto a
af:
	a = 8753033
	goto a
ae:
	a = 8753184
	goto a
aa:
	a = 8460261
	goto a
M:
	a = 8907211
	goto a
L:
	a = 8907181
	goto a
J:
	a = 8538880
	goto a
K:
	a = 8907287
	goto a
as:
	a = 8481169
	goto a
I:
	a = 8907258
	goto a
at:
	a = 8626288
	goto a
E:
	a = 9268624
	goto a
D:
	a = 8825789
	goto a
A:
	a = 8745530
	goto a
z:
	a = 8745492
	goto a
y:
	a = 8464618
	goto a
q:
	a = 8590594
	goto a
w:
	a = 8783238
	goto a
v:
	a = 8782266
	goto a
}
func Fn12370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, x, y, z, A, B, h, i, C, b, D, E, F, G, H int32
	var I, J, K, L, N, O, P, j, Q, R, S, T, U, V, W, X int32
	var k, Y, Z, c, d, l, n, o, aa, p, q, ab, e, ac, ad, f int32
	var r, ae, af, s, g, t, ag, ah, ai, aj, u, ak, al, am int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	if l0 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if x&128 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y == 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, C, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = Fn12408(m, E, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	j = m.T0[P].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	S = Fn12245(m, l0, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S < 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Fn12284(m, l0, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= Z {
		goto d
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = r + (ae - af)
	if uint32(s) < uint32(r) {
		goto o
	}
	g = s
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if uint32(t^-1) < uint32(g) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = t + g
c:
	Fn12343(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[ai].(func(*base.Module, int32))(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
b:
	am = m.G0
	m.G0 = am + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if z&-9 == 0 {
		goto b
	}
	goto i
a:
	return
j:
	Fn12324(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn12343(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	Fn12324(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
l:
	V = Fn12516(m, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	goto m
d:
	c = 0
	if l0 == c {
		e = c
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		e = c
		goto f
	}
	l = 1
	n = d - l
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != l {
		goto s
	}
	p = c
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = o + n<<2
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	e = ab
f:
	Fn12343(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 1 < ad {
		goto d
	}
	goto n
s:
	aa = *(*int32)(unsafe.Add(a, uint32(o+d<<2-8)))
	p = aa
	goto t
o:
	g = -1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = -1
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[ak].(func(*base.Module, int32))(m, u)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, k, l, n, C, D, E, o, d, F, p, e, G, q, f int32
	var H, r, c, I, J, K, g, L, h, s, N, t, u, O, v, P int32
	var Q, i, R, w, j, S, x, y, z, A, T, U, V, W, X, Y int32
	B = m.G0
	b = B - 80
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = Fn12166(m, k, base.B2i32(l == 2), l1, l2, l3, l4, l5, b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch n - 107 {
	case 0:
		goto f
	default:
	case 10:
		goto g
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 1
	c = 0
	Fn12326(m, l0, r, r, 3, c, c, c, c, 9301421, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = b + 80
	return
c:
	if l4 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < g {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	v = O
j:
	P = Fn12513(m, l4, v, b+72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto k
	}
	if i == 0 {
		goto l
	}
	x = Fn27955(m, i)
	a = m.M
	y = 0
	if y < x {
		goto m
	}
	z = y
n:
	A = z
o:
	if 2001 <= A {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = Y
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	q = 1
	f = 0
	Fn12326(m, l0, q, 117, q, l1, f, f, f, 9260898, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if E == 0 {
		goto a
	}
	if l == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	p = 1
	e = 0
	Fn12326(m, l0, p, 107, p, l1, e, e, e, 9304887, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
e:
	Fn12324(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	o = 1
	d = 0
	Fn12326(m, l0, o, 107, o, l1, d, d, d, 9304836, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = L + g<<2 - 4
	s = g + 1
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if t != 0 {
		v = t
		goto j
	}
	u = s - 1
	if 2 <= u {
		h = h - 4
		s = u
		goto r
	}
	goto i
k:
	if P < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	w = 1
	j = 0
	Fn12326(m, l0, w, 91, w, l4, j, j, j, 9312879, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
s:
	Fn12324(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
l:
	A = 0
	goto o
m:
	z = x
	goto n
p:
	Fn12329(m, l0, 114, 8750976)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aD, i, d, q, aE, e, I, J, K, L, N, O, r, P, Q int32
	var s, R, S, t, T, U, V, W, u, v, w, x, X, Y, y, Z int32
	var aa, ab, c, ac, z, ad, aF, aG, aH, aI, aJ, aK, ae, A, B, af int32
	var aL, f, ag, aM, b, aN, ah, aO, ai, j, aj, ak, l, al, n, aP int32
	var am, an, C, ao, aQ, ap, aq, aR, aS, aT, aU, aV, ar, aW, D, as int32
	var aX, aY, k, at, o, au, p, aZ, av, aw, E, ax, a0, ay, a1, a2 int32
	var F, az, a3, a4, a5, a6, g, aA, G, a7, a8, H, aB, a9, ba int32
	var aC int64
	_ = aS
	h = 0
	if l2 != 0 {
		goto m
	}
n:
	if l1 == 0 {
		g = h
		goto b
	}
	if l0 == 0 {
		g = h
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aD == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		g = h
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if d == 0 {
		goto o
	}
	e = 0
	if d == e {
		f = e
		goto c
	}
	if l1 == 0 {
		f = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I == 0 {
		f = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = base.I32_rotl(J, int32(15))
	L = J ^ 15104
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N != 0 {
		goto p
	}
	t = L
	T = K
q:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = t * 81
	W = 7
	u = 5
	v = base.I32_rotl(V+base.I32_rotl(T+t*9, W)*u, W) * u
	w = v ^ V + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	X = x ^ w + base.I32_rotl(x, u)
	Y = X ^ x + base.I32_rotl(X, int32(24))
	y = I - 1
	Z = Y & y
	aa = U + Z*20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		f = e
		goto c
	}
	c = aa
	ac = ab
	z = 0
r:
	if ac != Y|-2147483648 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == 0 {
		goto f
	}
	if l1 != ad {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH == 0 {
		goto h
	}
f:
	aI = Fn27948(m, ad, l1)
	a = m.M
	if aI != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK == 0 {
		goto h
	}
e:
	ae = z + (Z + 1)
	if ae&y != 0 {
		goto s
	}
	A = U
t:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		f = e
		goto c
	}
	af = z + 1
	if uint32(af) <= uint32((ae-B)&y) {
		c = A
		ac = B
		z = af
		goto r
	}
	f = e
c:
	if f != 0 {
		g = h
		goto b
	}
	ag = d
u:
	aM = *(*int32)(unsafe.Add(a, _consts[77]))
	b = m.T0[aM].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if b == 0 {
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ah = Fn12622(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if ah == 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ap == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if aq == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aS = Fn12238(m, aq, aR, 8823)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	aU = Fn12227(m, ag, l1, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 0 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a6 = Fn12465(m, a5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	g = 1
b:
	return g
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto n
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 0 {
		goto z
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[a9].(func(*base.Module, int32))(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return -1
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[a7].(func(*base.Module, int32))(m, G)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
B:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA == 0 {
		goto d
	}
	G = aA
	goto g
o:
	q = Fn12218(m, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = q
	if q != 0 {
		ag = q
		goto u
	}
	return -1
a:
	return 0
p:
	O = N
	r = l1 + 1
	P = L
	Q = K
C:
	s = (P + O&255) * 9
	R = base.I32_rotl(s+Q, int32(7)) * 5
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S != 0 {
		O = S
		r = r + 1
		P = s
		Q = R
		goto C
	}
	t = s
	T = R
	goto q
D:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aL
	goto c
h:
	goto D
s:
	A = c + 20
	goto t
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai == 0 {
		goto B
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	if aj == 0 {
		G = j
		goto g
	}
	ak = -1
	if j == 0 {
		C = ak
		goto j
	}
	l = aj
E:
	if l == 0 {
		C = ak
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if al != 0 {
		goto F
	}
G:
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if an != 0 {
		l = an
		goto E
	}
	C = 0
j:
	ao = C
H:
	if ao != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = aQ
	goto g
F:
	n = al
I:
	if uint32(j) < uint32(n+20) {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(uint32(aP) < uint32(j)) {
		ao = 1
		goto H
	}
J:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am != 0 {
		n = am
		goto I
	}
	goto G
w:
	if b != 0 {
		goto K
	}
L:
	return -1
K:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar != 0 {
		goto M
	}
	D = 0
N:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if as != 0 {
		goto O
	}
P:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto k
	}
	if D != 0 {
		goto Q
	}
	ay = k
R:
	a1 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[a1].(func(*base.Module, int32))(m, ay)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto S
	}
T:
	a3 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[a3].(func(*base.Module, int32))(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto L
M:
	aW = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	D = aW
	goto N
O:
	aX = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[aX].(func(*base.Module, int32))(m, as)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto P
Q:
	at = -1
	if k == 0 {
		E = at
		goto l
	}
	o = D
U:
	if o == 0 {
		E = at
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if au != 0 {
		goto V
	}
W:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aw != 0 {
		o = aw
		goto U
	}
	E = 0
l:
	ax = E
X:
	if ax != 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = a0
	goto R
V:
	p = au
Y:
	if uint32(k) < uint32(p+20) {
		goto Z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(uint32(aZ) < uint32(k)) {
		ax = 1
		goto X
	}
Z:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if av != 0 {
		p = av
		goto Y
	}
	goto W
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = az
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto y
z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = aB
	goto A
}
func Fn12730(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, h, i, K, L, j, N, O, P, D, Q, k, R, S, l int32
	var T, U, V, W, X, n, Y, Z, o, aa, ab, p, ac, ad, q, ae int32
	var af, ag, ah, g, E, ai, aj, r, ak, al, s, am, an, t, ao, ap int32
	var u, aq, F, ar, as, at, v, au, G, H, e, av, c, f, aw, I int32
	var ax, ay, d, az, w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH int32
	var aI, A, aJ, aK, B, J, aL, aM, aN int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
q:
	i = 0
	if b == i {
		j = i
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if K&3 != 0 {
		j = i
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(N+512) <= uint32(j) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 3 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
t:
	if h == 5 {
		goto a
	}
	w = 0
	if b == w {
		x = w
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aA&3 != 0 {
		x = w
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aB
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = 0
	if b == y {
		z = y
		goto i
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aE&3 != 0 {
		z = y
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	z = aF
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aH = Fn12306(m, aD, z+aG, x-aC, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	A = 0
	if b == A {
		B = A
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aJ&3 != 0 {
		B = A
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aK
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = B
	if aH == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aL == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
c:
	return -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch av - 1 {
	case 0:
		goto v
	default:
		goto a
	case 2:
		goto t
	}
k:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	e = G
	goto d
w:
	r = 0
	if b == r {
		s = r
		goto l
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ak&3 != 0 {
		s = r
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = al
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 0
	if b == t {
		u = t
		goto m
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ao&3 != 0 {
		u = t
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	u = ap
m:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	F = s - am
	ar = Fn12306(m, an, u+aq, F, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = at + F
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	if ar == 0 {
		e = v
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = v
	H = au
	goto k
f:
	n = 0
	if b == n {
		o = n
		goto n
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if Y&3 != 0 {
		o = n
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Z
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(aa+512) <= uint32(o) {
		goto x
	}
	goto w
y:
	if 0 <= D {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	Fn12325(m, U, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = Fn12616(m, P, 4096)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if D != 0 {
		goto y
	}
	k = 0
	if b == k {
		l = k
		goto o
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if R&3 != 0 {
		l = k
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l != T {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto s
b:
	return 0
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 0
	if b == p {
		q = p
		goto p
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ac&3 != 0 {
		q = p
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	q = ad
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	af = Fn12306(m, ab, q+ae, 512, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = ah + 512
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af != 0 {
		G = g
		H = E
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ai == 0 {
		e = g
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != -1 {
		e = g
		goto d
	}
	goto q
v:
	if uint32(e) < 81 {
		goto a
	}
	c = e - 80
	f = 0
	if b == f {
		d = f
		goto e
	}
	if c == 0 {
		d = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw&3 != 0 {
		d = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(I) < uint32(c) {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I - c
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + c
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay - c
	d = c
e:
	if d < 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = az - d
	goto a
u:
	return 0
}
func Fn12734(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, e, f, p, j, H, q, r, I, J, s, K, L, k, N, l int32
	var O, P, Q, t, R, S, T, g, U, V, u, d, b, v, n, W int32
	var w, h, x, y, z, A, X, Y, B, o, C, D, Z, E, aa, F int32
	var ab, i, ac, c int32
	G = m.G0
	e = G + -64
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 1 {
		goto f
	}
	u = p
g:
	d = 0
	if u != 2 {
		c = d
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b == 0 {
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v != 0 {
		goto h
	}
	n = -1
	if b == 0 {
		i = n
		goto d
	}
	if f == 0 {
		i = n
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		i = n
		goto d
	}
	w = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w < h {
		goto i
	}
	o = w
j:
	C = 0
	D = Fn12776(m, o, C, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	F = D>>31 | 1
l:
	Fn12775(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = F
d:
	if i == 1 {
		c = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ac + 1
	c = d
b:
	m.G0 = e - -64
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if H != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if q != 0 {
		goto m
	}
n:
	I = Fn12574(m, j+108)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(s)+100))
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = I & K
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = V
	goto g
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = Fn12397(m, L, r, e, 50)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto p
	}
	P = Fn12574(m, l+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(t)+100))
	*(*int32)(unsafe.Add(a, uint32(t)+100)) = P & R
	if k == e {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[S].(func(*base.Module, int32))(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != 0 {
		goto o
	}
	goto n
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = -1
	goto b
q:
	g = 0
	Fn12202(m, g, g, g, 1, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
p:
	if l == 0 {
		goto q
	}
	Fn12324(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
h:
	if f != v {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	c = d
	goto b
i:
	x = 1
	y = h - x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	A = z + y<<2
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	if h != x {
		goto r
	}
	B = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	o = X
	goto j
r:
	Y = *(*int32)(unsafe.Add(a, uint32(z+h<<2-8)))
	B = Y
	goto s
k:
	E = 0
	Fn12864(m, b, 22, 9355702, E, E)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = -1
	goto l
}
func Fn12860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, O, c, P, t, u, v, b, d, g, h, Q, w, R, p, S int32
	var x, T, l, i, y, j, z, U, A, V, W, B, C, D, X, Y int32
	var Z, q, r, e, E, F, n, G, s, H, o, I, aa, J, ab, ac int32
	var K, L, N, ad, f int32
	k = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P != 0 {
		f = k
		goto a
	}
	t = l1
	u = k
	v = k
g:
	b = t
	d = u
	g = v
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch l2 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if 2 <= uint32(h-3) {
		goto c
	}
e:
	if d == 0 {
		goto j
	}
	p = g + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p < S {
		goto k
	}
	x = Fn12620(m, d, 4, c+12, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if x == 0 {
		goto l
	}
	l = p
	i = x
f:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(i+g<<(uint(y)%32)))) = b
	*(*int32)(unsafe.Add(a, uint32(i+l<<(uint(y)%32)))) = 0
	r = l
	e = i
m:
	if l1 == b {
		f = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != 0 {
		t = E
		u = e
		v = r
		goto g
	}
	F = b
n:
	n = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if n == 0 {
		f = e
		goto a
	}
	if l1 == n {
		f = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if G == 0 {
		F = n
		goto n
	}
	b = G
	d = e
	g = r
	goto d
a:
	m.G0 = c + 16
	return f
o:
	o = 0
	if l0 != 0 {
		goto p
	}
	K = o
	L = o
	N = o
q:
	Fn12202(m, N, K, L, 18, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	f = 0
	goto a
r:
	s = q
s:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = b
	H = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if H != 0 {
		s = H
		goto s
	}
	b = q
	goto d
c:
	if uint32(h-10) <= 9 {
		goto t
	}
u:
	r = g
	e = d
	goto m
i:
	if 8 < uint32(h) {
		goto c
	}
	if int32(1)<<(uint(h)%32)&440 == 0 {
		goto c
	}
	goto e
h:
	if h == 9 {
		goto e
	}
	goto c
l:
	j = 0
	if l0 != 0 {
		goto v
	}
	B = j
	C = j
	D = j
w:
	Fn12202(m, D, C, B, 18, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = j
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if w == 0 {
		goto o
	}
	l = g + 1
	i = w
	goto f
b:
	return 0
k:
	l = p
	i = d
	goto f
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto x
	}
	A = j
y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = W
	C = A
	D = z
	goto w
x:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = U
	goto y
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto r
	}
	goto u
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto z
	}
	J = o
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	L = ac
	N = I
	goto q
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = aa
	goto A
}
func Fn12864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, H, I, e, n, J, K, f, g, L, o, N, p, O, h int32
	var P, q, Q, r, R, S, T, i, s, U, V, c, W, t, u, X int32
	var v, Y, Z, aa, w, x, y, z, A, d, B, ab, ac, ad, b, ae int32
	var af, ag, ah, C, D, j, E, ai, aj, F, G, ak int32
	k = 0
	if l0 == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&8 != 0 {
		goto b
	}
	if l&3 != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p == 0 {
		goto e
	}
	i = p
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s < U {
		goto g
	}
	c = Fn12620(m, i, 24, l0+52, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = 24
	y = c + w*x - x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	z = c
	A = w
	d = y
i:
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != ac {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == l1 {
		goto b
	}
c:
	b = z + A*24
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	C = 0
	D = l3
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	F = ai
	G = aj
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ak + 1
b:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = J
	g = K
q:
	if g|f != 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = L
s:
	Fn12868(m, l0, l1, o, f, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
n:
	Fn12867(m, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto o
	}
a:
	return
p:
	n = 0
	f = n
	g = n
	goto q
r:
	o = g
	goto s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 34359738368
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		i = h
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto t
	}
	r = k
u:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, q, r, S, 19, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Q
	goto u
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = i
	A = s
	d = V
	goto i
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == t {
		goto v
	}
	v = t
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, u, v, Z, 19, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = X
	goto w
j:
	ae = Fn12622(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	ag = Fn12622(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 1
	D = ag
	goto k
l:
	E = 0
	F = E
	G = E
	goto m
}
func Fn13035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, c, p, q, d, r, s, e, t, u, f, v, w, g, x int32
	var y, h, z, A, i, B, C, j, D, E, k, F, b, I, G, l int32
	var H int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch n - 2 {
	case 0, 19:
		goto b
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto c
	case 2, 3:
		goto d
	case 4, 5, 6:
		goto e
	case 12:
		goto f
	case 13:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	case 20, 21, 22, 23:
		goto k
	default:
	}
	if uint32(n-1000) < 12 {
		goto l
	}
c:
	b = 0
	Fn12955(m, b, 3069, b, b, 8463123, b, b, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto m
	}
a:
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto n
	}
	l = G
o:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		l = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 0 {
		goto p
	}
	k = E
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F != 0 {
		k = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		goto r
	}
	j = C
s:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D != 0 {
		j = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto t
	}
	i = A
u:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		i = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto v
	}
	h = y
w:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z != 0 {
		h = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == 0 {
		goto x
	}
	g = w
y:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		g = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto z
	}
	f = u
A:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		f = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto B
	}
	e = s
C:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 0 {
		e = t
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q == 0 {
		goto D
	}
	d = q
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		d = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto F
	}
	c = o
G:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		c = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
m:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
}
func Fn13043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, b, S, j, z, k, l, A, T, B, f, C, D, U int32
	var V, W, n, X, c, Y, Z, aa, ab, ac, ad, ae, af, E, o, p int32
	var F, ag, G, g, H, I, ah, d, h, J, ai, K, q, r, L, N int32
	var s, t, u, O, i, P, v, Q, aj, R, ak, e int32
	w = 0
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == w {
		e = x
		goto b
	}
	b = y
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S == 0 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		b = C
		goto g
	}
	e = x
b:
	return e
j:
	D = Fn12456(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	n = D
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = Fn12158(m, X, n, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[Z].(func(*base.Module, int32))(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	E = 8933635
	if c == E {
		goto n
	}
	if c == 0 {
		goto o
	}
	o = c
	p = E
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F != ag {
		goto q
	}
	G = 1
	if F != 0 {
		o = o + G
		p = p + G
		goto p
	}
	g = 1
c:
	if g == 0 {
		goto r
	}
	H = 1073741824
	if l3 == H {
		e = H
		goto b
	}
	I = 0
	Fn12950(m, l0, 3037, b, I, l4, c, I)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	e = 1
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 8514415
	if j == z {
		goto s
	}
	if j == 0 {
		goto t
	}
	k = j
	l = z
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if A != T {
		goto v
	}
	B = 1
	if A != 0 {
		k = k + B
		l = l + B
		goto u
	}
	f = 1
d:
	if f != 0 {
		goto j
	}
	goto i
s:
	f = 1
	goto d
t:
	f = 0
	goto d
v:
	f = 0
	goto d
a:
	return 0
k:
	V = Fn12622(m, 9355702)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = V
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, ac, ad, ae, 16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 1
r:
	d = c
w:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch h {
	case 0:
		goto x
	default:
	case 9, 10, 13, 32:
		goto y
	}
	if uint32((h-48)&255) <= 9 {
		goto z
	}
	O = d
	i = 0
	P = h
A:
	v = O + 1
	Q = P
B:
	switch Q {
	case 0:
		goto C
	default:
	case 9, 10, 13, 32:
		goto D
	}
f:
	R = 0
	Fn12950(m, l0, 3037, b, R, l4, c, R)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
n:
	g = 1
	goto c
o:
	g = 0
	goto c
q:
	g = 0
	goto c
x:
	J = 0
	Fn12950(m, l0, 3037, b, J, l4, c, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
y:
	d = d + 1
	goto w
z:
	K = d
	q = h
	r = w
E:
	if r <= 214748364 {
		goto F
	}
	s = 2147483647
G:
	t = K + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((u-48)&255) < 10 {
		K = t
		q = u
		r = s
		goto E
	}
	O = t
	i = s
	P = u
	goto A
F:
	L = r * 10
	if -2147483601-q < L {
		goto H
	}
	N = q + L - 48
I:
	s = N
	goto G
H:
	N = 2147483647
	goto I
C:
	if i < l2 {
		goto f
	}
	if i <= l3 {
		e = i
		goto b
	}
	goto f
D:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	v = v + 1
	Q = aj
	goto B
}
func Fn13078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, D, b, c, o, p, q, r, s, E, F, G, H, t, I int32
	var d, u, J, v, h, K, L, i, N, O, P, Q, R, S, T, w int32
	var j, x, U, V, W, X, y, k, Y, Z, aa, z, A, e, B, ab int32
	var l, n, C, ac, ad, ae, af, ag int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == f {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = g
	c = f
	o = f
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(l1 != 1) == 0 {
		goto f
	}
	G = Fn12723(m, p, s, r, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
g:
	switch t + 1 {
	case 0:
		goto h
	case 1:
		e = c
		goto b
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u < d {
		goto i
	}
	if d <= 0 {
		goto j
	}
	if 536870911 < uint32(d) {
		goto k
	}
	v = 1
	h = int32(uint32(d+v)>>(uint(v)%32)) + d
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	i = m.T0[L].(func(*base.Module, int32, int32) int32)(m, K, h<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = i
	j = T
n:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + x
	*(*int32)(unsafe.Add(a, uint32(w+j<<2))) = D + base.B2i32(l1 == 2)
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	switch U - x {
	case 0:
		goto o
	case 1:
		goto p
	default:
		e = c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto q
	}
	l = B
	n = o
r:
	if l != n {
		b = l
		c = e
		o = n
		goto e
	}
	C = e
s:
	return C
d:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, ad, ae, af, 17, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return -1
h:
	Fn12927(m, l0, 8788273, 9254548)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return -1
f:
	E = Fn12723(m, p, s, r, 1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		t = E
		goto g
	}
a:
	return 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = J
	j = u
	goto n
j:
	h = 5
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, P, Q, R, 17, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return -1
p:
	if c != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if A&16 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = A | 16
c:
	e = c + 1
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	y = X + 28
t:
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		e = c
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = Fn13077(m, l0, Y, k, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		y = k
		goto t
	}
	C = -1
	goto s
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	l = ab
	n = g
	goto r
}
func Fn13248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, o, d, w, p, q, r, s, i, x, y, j, z, f, A, B int32
	var C, g, D, E, F, G, h, k, c, t, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, u, v, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o < d {
		goto f
	}
	if d <= 0 {
		goto g
	}
	if 999999 < uint32(d) {
		goto h
	}
	p = 1000000
	q = 1
	r = int32(uint32(d+q) >> (uint(q) % 32))
	if uint32(p-r) < uint32(d) {
		goto i
	}
	s = r + d
j:
	i = s
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, _consts[84]))
	j = m.T0[y].(func(*base.Module, int32, int32) int32)(m, x, i*40)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		n = -1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+132))
	B = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12202(m, A, 0, B, 12, f+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return -1
b:
	return n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = k + h*40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto d
	}
	if base.B2i32(l3 != 10)&base.B2i32(l3&30 != 12) != 0 {
		goto d
	}
	if l7 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
n:
	if l8 != 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(u+v*40)+28)) = 0
	e = v
	l = u
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(l+e*40)+32)) = 0
	n = e
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = o
	k = w
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	h = G
	k = j
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		n = -1
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+132))
	E = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12202(m, D, 0, E, 12, g+136)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -1
g:
	i = 10
	goto k
i:
	s = p
	goto j
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l7
	e = h
	l = k
	goto e
m:
	H = Fn12158(m, t, l7, -1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+K*40)+24)) = H
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[L].(func(*base.Module, int32))(m, l7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = Fn12158(m, O, l8, -1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(R+S*40)+28)) = P
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[T].(func(*base.Module, int32))(m, l8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = V
	l = W
	goto e
}
func Fn13274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, Q, R, S, T, U, V, W, X, Y, Z, u, aa, f, v, w int32
	var b, x, g, y, h, ab, d, ac, z, A, B, C, p, D, E, i int32
	var F, ad, ae, j, k, G, H, I, af, J, K, ag, c, q, ah, ai int32
	var aj, ak, al, L, l, am, an, e, n, N, O, o, r, ao, ap, aq int32
	var ar, s, as, P, at int32
	_, _ = ab, ac
	if l1 == 0 {
		goto j
	}
	T = Fn13185(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn13167(m, l0, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[W].(func(*base.Module, int32))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn13218(m, l0, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto e
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aa != 47 {
		goto e
	}
	f = u
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((v-48)&255) <= 9 {
		goto l
	}
	i = 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 0 {
		goto n
	}
o:
	Fn13162(m, l0, 11)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at == 47 {
		f = P
		goto k
	}
e:
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Q != 47 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if R == 49 {
		goto c
	}
	Fn13273(m, l0, 1901, 9337691, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto c
	}
a:
	return
l:
	w = 0
	b = w
	x = v
	g = f + 2
	y = w
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = x & 255
	ab = base.B2i32(214748364 < b)
	if 214748364 < b {
		goto q
	}
	d = b * 10
r:
	ac = base.B2i32(-2147483601-h < d)
	if -2147483601-h < d {
		goto s
	}
	z = h - 48
t:
	A = z + d
	B = 1
	if -2147483601-h < d {
		goto u
	}
	C = y
v:
	if 214748364 < b {
		goto w
	}
	p = C
x:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((D-48)&255) < 10 {
		b = A
		x = D
		g = g + 1
		y = p
		goto p
	}
	if p != 0 {
		goto y
	}
	E = A
z:
	i = E
	goto m
q:
	d = b
	goto r
s:
	z = 0
	goto t
u:
	C = B
	goto v
w:
	p = B
	goto x
y:
	E = 0
	goto z
A:
	j = 0
	if l0 == j {
		c = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		c = j
		goto f
	}
	G = 1
	H = k - G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != G {
		goto B
	}
	J = j
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	K = I + H<<2
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	c = ag
f:
	if i <= 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah == 1 {
		goto D
	}
g:
	Fn13165(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn13177(m, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn13167(m, l0, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 1 {
		goto A
	}
	goto o
B:
	af = *(*int32)(unsafe.Add(a, uint32(I+k<<2-8)))
	J = af
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if am == 18 {
		s = l
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = an
	n = 0
E:
	if e == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 13 < uint32(N) {
		o = n
		goto i
	}
	if int32(1)<<(uint(N)%32)&8706 == 0 {
		o = n
		goto i
	}
	O = n + 1
	if O == i {
		s = e
		goto d
	}
	o = O
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o <= i {
		e = r
		n = o
		goto E
	}
	if r != 0 {
		s = r
		goto d
	}
h:
	Fn13165(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn13177(m, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn13167(m, l0, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	Fn13167(m, l0, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, I, g, J, k, K, b, l, L, c, N, n, o, O, p, P int32
	var q, r, s, Q, R, S, t, T, u, h, U, v, i, V, w, x int32
	var W, y, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag, A, ah, B int32
	var ai, C, D, E, aj, ak, F, G, j, al, am, d, e, f, an, ao int32
	var ap, aq, ar int32
	_, _ = ad, aq
	if l0 != 0 {
		goto i
	}
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	if b == l2 {
		goto a
	}
c:
	if l1 == 0 {
		goto f
	}
	if l1 != l2 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l + 1
	if base.B2i32(0 < l) == 0 {
		goto a
	}
f:
	if l0 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto j
	}
	u = 0
	if l1 == u {
		goto a
	}
	h = u
g:
	if l2 == h {
		goto k
	}
	if l0 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = W
l:
	if y != 0 {
		goto a
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14256(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, aa, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ag != 0 {
		goto n
	}
	B = z
o:
	Fn14256(m, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	C = 2732
	D = 2724
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if E == 0 {
		goto p
	}
	aj = Fn14252(m, E, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	F = C
	G = D
	j = aj
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	d = j
	e = F
	f = G
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
a:
	return
r:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = K
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto s
	}
	if l1 != 0 {
		goto c
	}
	b = 0
	goto d
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != I {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
		goto r
	}
	if g == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	k = J
u:
	b = k
	goto d
t:
	k = 0
	goto u
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14256(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	d = l1
	e = 2728
	f = 2720
	goto e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N == l1 {
		goto v
	}
	if c != 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = T
	goto g
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c != 0 {
		goto x
	}
	p = n
y:
	Fn14256(m, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	q = 2732
	r = 2724
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s == 0 {
		goto z
	}
	Q = Fn14252(m, s, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	F = q
	G = r
	j = Q
	goto q
x:
	o = Fn14253(m, n)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
		p = o
		goto y
	}
b:
	return
z:
	d = l2
	e = q
	f = r
	goto e
w:
	if c == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = S
B:
	h = t
	goto g
A:
	t = 0
	goto B
C:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != X {
		goto h
	}
	goto m
k:
	if l0 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto C
	}
	if i == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+44))
	w = V
E:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == w {
		y = x
		goto l
	}
	if x != 0 {
		goto a
	}
	goto h
D:
	w = 0
	goto E
n:
	A = Fn14253(m, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	B = A
	goto o
p:
	d = l2
	e = C
	f = D
	goto e
}
func Fn13873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var G, d, o, H, k, e, p, I, q, b, J, r, s, t, h, l int32
	var u, K, L, v, w, x, i, f, j, y, z, N, A, B, O, g int32
	var P, Q, R, n, C, S, D, T, E, U, V, W, X, Y, Z, aa int32
	var F, ab, c int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if l1&384 != 0 {
		goto g
	}
	k = 2
h:
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if p == 0 {
		c = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+68))
	q = p
	b = I
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if J == l2 {
		goto j
	}
k:
	s = q - 1
	if s != 0 {
		q = s
		b = b + 36
		goto i
	}
	c = e
a:
	m.G0 = d + 16
	return c
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = base.B2i32(H != 0)
	goto h
l:
	t = 8
	h = *(*int32)(unsafe.Add(a, uint32(b+t)))
	l = l1 & 2048
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(u)+116))
	L = *(*int32)(unsafe.Add(a, uint32(K)+40))
	v = L & t
	if l|v == 0 {
		goto m
	}
	x = int32(uint32(l) >> 11)
	if h&4 == 0 {
		f = x
		goto e
	}
	i = 0
	if base.B2i32(v == i)&base.B2i32(l != i) == i {
		g = i
		goto c
	}
	f = x
e:
	j = 0
	if f != 0 {
		goto n
	}
	y = j
o:
	if y != 0 {
		g = j
		goto c
	}
	z = h & 32
	if base.B2i32(z == 0)|int32(uint32(l1&128)>>7)|f != 1 {
		g = j
		goto c
	}
	if z != 0 {
		goto p
	}
q:
	B = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	g = base.B2i32(h&64 == B) | base.B2i32(O == B)
c:
	if g == 0 {
		c = e
		goto a
	}
	if l1&1792 == 0 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if P&2 != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn14960(m, 8974993, 141, 8797218)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	n = 0
	C = 110
	Fn13931(m, l0, C, C, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = n
	goto a
d:
	goto l
j:
	if k == 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == r {
		goto d
	}
	if r == 2 {
		goto d
	}
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	f = base.B2i32(771 < w) & base.B2i32(w != 65536)
	goto e
n:
	y = h & 16
	goto o
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = 0
	if f|base.B2i32(N == A) == A {
		g = j
		goto c
	}
	goto q
f:
	if l1&16512 != 0 {
		goto r
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E == 0 {
		c = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, U, l2, l1, l3, l4, l5, l6, d+12, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if 0 < W {
		c = e
		goto a
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn14960(m, 8974993, 162, 8797218)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = 0
	Fn13931(m, l0, aa, 110, F, F)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = 0
		goto a
	}
b:
	return 0
r:
	D = b + 12
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = T | 1
	goto s
}
func Fn13968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, b, s, f, t, g, u, v, w, x, y, h, z, A, B int32
	var i, C, D, E, F, G, H, I, J, K, L, N, j, O, P, Q int32
	var R, S, T, k, U, V, l, W, n, X, Y, Z, aa, ab, ac, o int32
	var d, ad, ae, p, q, af, ag, ah, ai, aj, ak, al, c int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f == e {
		goto c
	}
	if l1 != 22 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	if t&1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(g) < 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	x = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v, g, b+8, b+4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) < 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	A = Fn14434(m, z, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = H + 4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	N = L | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(N)
c:
	j = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	S = Fn13705(m, l0, l1, P+Q, R, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		c = j
		goto b
	}
	if l1 != 22 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(k)+116))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+40)))
	if V&8 != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l < 772 {
		goto d
	}
	if l == 65536 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = W - 37
	if 10 < uint32(n) {
		goto d
	}
	if int32(1)<<(uint(n)%32)&1537 != 0 {
		goto f
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn13358(m, l0, Y+Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		c = j
		goto b
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == d {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = o - d
	al = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = al + d
	c = 0
b:
	m.G0 = b + 16
	return c
e:
	c = -1
	goto b
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, D, E, i)
	goto h
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	ae = ad & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ae)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if p == 0 {
		goto j
	}
	q = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, q, af, l1, ah, ai+d, s, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = q
	goto b
j:
	c = 1
	goto b
}
func Fn14957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, l, g, al, B, C, D, am, E, F, G, H, an, I, n, ao int32
	var ap, h, o, aq, i, J, p, K, q, L, b, ar, r, N, O, as int32
	var at, f, c, P, e, Q, au, R, S, j, T, U, V, k, s, t int32
	var av, u, aw, W, X, v, Y, d, ax, Z, aa, ab, ac, ad, w, ay int32
	var ae, az, x, af, y, z, aA, A, ag, aB, aC, ah, ai, aj, aD int32
	_ = aw
	ak = m.G0
	l = ak - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	g = Fn14947(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+576))
	C = g + B<<2
	D = C + 320
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 3
	if am&E != E {
		goto c
	}
	F = C + 192
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	*(*int32)(unsafe.Add(a, uint32(D))) = H
	an = *(*int32)(unsafe.Add(a, uint32(g+B<<2+256)))
	h = G
	o = an
h:
	if l0 <= 0 {
		goto i
	}
	aq = Fn27955(m, h)
	a = m.M
	i = h
	J = aq
	p = l1
	K = l0 + 1
	q = o
j:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 0 {
		goto k
	}
	b = 9154450
l:
	ar = Fn27955(m, b)
	a = m.M
	r = ar + J
	if uint32(r) < uint32(q) {
		goto m
	}
	N = r + 20
	O = Fn15840(m, i, N, 8977875, 845)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O != 0 {
		f = O
		c = N
		goto d
	}
	Fn15841(m, i, 8977875, 847)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	return
a:
	return
c:
	I = 81
	n = Fn15838(m, I, 8977875, 829)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ap)
	h = n
	o = I
	goto h
e:
	d = Fn14947(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	Fn15841(m, v, 8977875, 855)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
i:
	v = h
	Y = o
	goto e
o:
	v = f
	Y = c
	goto e
d:
	P = 0
	if c == P {
		goto p
	}
	e = P
q:
	Q = f + e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if au == 0 {
		goto r
	}
	R = e + 1
	if c != R {
		e = R
		goto q
	}
	u = b
f:
	aw = Fn27955(m, u)
	a = m.M
	W = 1
	X = K - W
	if uint32(W) < uint32(X) {
		i = f
		J = r
		p = p + 4
		K = X
		q = c
		goto j
	}
	goto o
k:
	b = L
	goto l
m:
	f = i
	c = q
	goto d
p:
	u = b
	goto f
r:
	if e == c-1 {
		goto s
	}
	S = f + e
	j = 0
t:
	T = j + S
	U = b + j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(V)
	k = j + 1
	if e^-1+c != k {
		j = k
		goto t
	}
	s = b + k
	t = k + S
g:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(av)
	u = s
	goto f
s:
	s = b
	t = Q
	goto g
u:
	s = U
	t = T
	goto g
n:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+576))
	aa = Z << 2
	ab = d + aa
	ac = ab + 192
	ad = d + 320
	w = ad + aa
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ay&1 != 0 {
		goto v
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+256)) = x
	af = x
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	y = *(*int32)(unsafe.Add(a, uint32(d)+576))
	z = ad + y<<2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aA&1 == 0 {
		ah = y
		ai = z
		goto x
	}
	A = y
	ag = z
y:
	aB = *(*int32)(unsafe.Add(a, uint32(d+A<<2)+192))
	Fn15841(m, aB, 8744670, 96)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = A
	ai = ag
x:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 3
	aj = d + ah<<2
	*(*int32)(unsafe.Add(a, uint32(aj)+256)) = Y
	*(*int32)(unsafe.Add(a, uint32(aj)+192)) = v
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ae == 0 {
		A = Z
		ag = w
		goto y
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(az)
	af = 1
	goto w
}
func Fn15979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, h, C, D, E, j, F, k, l, n, f, o, G, H, p int32
	var q, i, r, I, J, s, K, d, t, L, N, O, u, v, P, w int32
	var Q, g, c, R, S, x, T, U, y, z, V, W, X, Y, e int32
	var A, Z, aa, ab, ac int64
	B = m.G0
	b = B - 32
	m.G0 = b
	h = Fn15762(m, l0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	if l2 == k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = Fn15982(m, l1, Q, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	if c == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn15841(m, T, 8984816, 800)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	if x == y {
		goto d
	}
	z = Fn15852(m, x, 8984816, 804)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	if z != 0 {
		goto d
	}
	Fn15975(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 32
	return e
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 786691, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto b
g:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	if n == 0 {
		i = l
		goto e
	}
	f = 23471280
	o = n
l:
	G = Fn27948(m, o, l1)
	a = m.M
	if G == 0 {
		goto m
	}
	p = f + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		f = p
		o = q
		goto l
	}
	i = l
e:
	r = 0
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J == 1) == 0 {
		e = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if s == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d = K
	t = s
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = Fn27948(m, L, l1)
	a = m.M
	if N == 0 {
		goto o
	}
	w = t - 1
	if w != 0 {
		d = d + 20
		t = w
		goto n
	}
c:
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	i = 0
	goto e
o:
	if i != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if u == 0 {
		goto r
	}
	v = Fn16442(m, u, 10129, 10122)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v != 0 {
		goto c
	}
	e = r
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto c
i:
	if g != 0 {
		goto s
	}
t:
	Fn16460(m, g, 10122)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10121
	goto t
k:
	e = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	X = Fn14956(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	e = c
	goto b
}
func Fn16244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn16028(m, G, 10302, b+8)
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
	K = 25508388
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[86])) = L + N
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
	w = Fn27955(m, l3)
	a = m.M
	c = Fn15838(m, w+24, 8972464, 1009)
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
	Fn15841(m, p, 8972464, 1032)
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
	l = Fn15737(m, Q, b+8)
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
	Fn15841(m, l, 8972464, 232)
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
	n = Fn15736(m, ab, c)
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
	Fn15841(m, n, 8972464, 232)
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
func Fn17057(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, z, A, B, C, D, E, F, G, H, a, e, f, g, h, i int32
	var j, k, l, n, c, I, o, p, q, r, s, t, u, v, w, x int32
	var d int32
	y = *(*int32)(unsafe.Add(b, _consts[87]))
	z = *(*int32)(unsafe.Add(b, _consts[88]))
	A = *(*int32)(unsafe.Add(b, _consts[89]))
	B = *(*int32)(unsafe.Add(b, _consts[90]))
	C = *(*int32)(unsafe.Add(b, _consts[91]))
	D = *(*int32)(unsafe.Add(b, _consts[92]))
	E = *(*int32)(unsafe.Add(b, _consts[93]))
	F = *(*int32)(unsafe.Add(b, _consts[94]))
	G = *(*int32)(unsafe.Add(b, _consts[95]))
	H = *(*int32)(unsafe.Add(b, _consts[96]))
	a = l0
	e = y
	f = z
	g = A
	h = B
	i = C
	j = D
	k = E
	l = F
	n = G
	c = H
b:
	I = *(*int32)(unsafe.Add(b, uint32(a)))
	switch I {
	case 0:
		goto c
	default:
		d = c
	case 40:
		goto d
	case 41:
		goto e
	case 42:
		goto f
	case 43:
		goto g
	case 44:
		goto h
	case 45:
		goto i
	case 46:
		goto j
	case 48:
		goto k
	case 49:
		goto l
	case 50:
		goto m
	}
a:
	a = a + 8
	c = d
	goto b
c:
	return 1
j:
	if c != 0 {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[96])) = x
	d = x
	goto a
i:
	if n != 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[95])) = w
	a = a + 8
	n = w
	goto b
h:
	if l != 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[94])) = v
	a = a + 8
	l = v
	goto b
m:
	if k != 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[93])) = u
	a = a + 8
	k = u
	goto b
k:
	if j != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[92])) = t
	a = a + 8
	j = t
	goto b
l:
	if i != 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[91])) = s
	a = a + 8
	i = s
	goto b
g:
	if h != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[90])) = r
	a = a + 8
	h = r
	goto b
f:
	if g != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[89])) = q
	a = a + 8
	g = q
	goto b
e:
	if f != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[88])) = p
	a = a + 8
	f = p
	goto b
d:
	if e != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[87])) = o
	a = a + 8
	e = o
	goto b
}
func Fn17266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, v, b, c, e, p, w, q, j, r, k, s, f, l, x, d int32
	var y, z, A, B, C, D, E, F, t, u, g int32
	var G, n, h, i, H, I, J int64
	o = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l4 <= o {
		goto c
	}
	c = (l4 + 7) & -8
	if l1 != 0 {
		goto d
	}
	n = 2790873510
e:
	e = c - l4
	if c == 8 {
		goto f
	}
	if l4 != 0 {
		goto g
	}
h:
	if e != 0 {
		goto i
	}
j:
	if uint32(c+2147483647) < 2147483663 {
		g = 0
		goto a
	}
	q = l2 + 8
	if c != 0 {
		goto k
	}
l:
	i = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(b))) = n | (i<<56 | i&65280<<40 | (i&16711680<<24 | i&4278190080<<8))
	j = 1
	r = int32(uint32(l4-j)>>3) + j
	k = j
	s = o
m:
	f = q
	l = 0
n:
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, b, b, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = k + l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	z = d ^ y
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(z)
	if 256 <= uint32(d) {
		goto o
	}
p:
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	t = l + 1
	if r != t {
		f = f + 8
		l = t
		goto n
	}
	u = s + 1
	if u != 6 {
		k = k + r
		s = u
		goto m
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = J
	g = c + 8
a:
	m.G0 = b + 16
	return g
c:
	g = 0
	goto a
d:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	n = G
	goto e
f:
	p = l2 + 8
	if l4 != 0 {
		goto q
	}
r:
	h = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(l2))) = n | (h<<56 | h&65280<<40 | (h&16711680<<24 | h&4278190080<<8))
	if e != 0 {
		goto s
	}
t:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, l2, l2, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = 16
	goto a
q:
	base.MemoryCopy(m, p, l3, l4)
	goto r
s:
	base.MemoryFill(m, p+l4, int32(0), e)
	goto t
b:
	return 0
g:
	base.MemoryCopy(m, l2, l3, l4)
	goto h
i:
	base.MemoryFill(m, l2+l4, int32(0), e)
	goto j
k:
	base.MemoryCopy(m, q, l2, c)
	goto l
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	B = A ^ int32(uint32(d)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	D = C ^ int32(uint32(d)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	F = E ^ int32(uint32(d)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(F)
	goto p
}
func Fn17428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, o, y, z, A, B, p, e, c, q, l, C, D, E, F int32
	var f, i, G, H, I, J, r, j, s, g, t, u, K, v, L, N int32
	var w, O, P, Q, n, k, R, S, T, U, V, W, X, h int32
	var Y, Z, aa, x, ab, ac, ad, ae, af int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l3 == 16 {
		goto d
	}
	e = l3 & 15
	if e != 0 {
		goto e
	}
	c = 16
f:
	q = c + 16
	if q != l3 {
		goto g
	}
	f = l1
	i = l2
h:
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, f, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	if e == 0 {
		goto c
	}
	r = 16 - e
	if r == 0 {
		goto c
	}
	base.MemoryCopy(m, d+-32+e, b+e, r)
c:
	j = l0 + 32
	s = 0
	if c != 1 {
		goto l
	}
	k = s
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+-32+k))))
	T = R ^ S
	*(*uint8)(unsafe.Add(a, uint32(i+16+k))) = uint8(T)
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, d+-32, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto o
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	h = l3
b:
	m.G0 = b - -64
	return h
d:
	o = 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l1, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto p
	}
	p = 0
q:
	h = p
	goto b
a:
	return 0
p:
	p = o
	goto q
e:
	c = e
	goto f
g:
	l = l3 - q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		f = l1 + l
		i = l2 + l
		goto h
	}
	h = 0
	goto b
i:
	h = 0
	goto b
j:
	base.MemoryCopy(m, d+-32, f+16, c)
	goto k
l:
	g = s
r:
	t = g + i
	u = g + b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = d + -32 + g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	N = K ^ L
	*(*uint8)(unsafe.Add(a, uint32(t+16))) = uint8(N)
	w = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u+w))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	Q = O ^ P
	*(*uint8)(unsafe.Add(a, uint32(t+17))) = uint8(Q)
	n = g + 2
	if c&30 != n {
		g = n
		goto r
	}
	if c&1 == 0 {
		goto n
	}
	k = n
	goto m
o:
	h = 0
	goto b
}
func Fn17917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, c, o, C, i, j, k, d, l, D, p, q, E, r, s int32
	var t, u, v, f, F, g, w, G, x, H, e, I, J, K, L, N int32
	var O, n, P, y, z, Q, R, S, T, U, h, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, A int32
	var af, ag, ah, ai int64
	B = m.G0
	b = B - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 < o {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = l0 + F
	af = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = Fn15022(m, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 32
	L = Fn15023(m, l1, l0, G)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		h = x
		goto b
	}
	if l1 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = O
h:
	if n == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = 1
	z = int32(uint32(P)>>(uint(y)%32)) & y
j:
	if z != 0 {
		goto k
	}
	S = Fn15025(m, l1, w, e+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = base.B2i32(S != 0) & base.B2i32(U == 32)
b:
	m.G0 = e + 16
	if h != 0 {
		goto l
	}
c:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1319, 8406658)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	Fn14961(m, 15, 786691, 8409694, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
m:
	A = 0
n:
	m.G0 = b + 32
	return A
d:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1306, 8406658)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn14961(m, 57, 158, 8584254, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
e:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	i = l0
	j = o
	k = C
o:
	d = i
	l = 0
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = l + k
	q = 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	r = 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	t = E<<(uint(r)%32) | int32(uint32(s)>>(uint(r)%32))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(t)
	u = D | s<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(u)
	if 3328 < uint32(u) {
		goto d
	}
	if 3328 < uint32(t) {
		goto d
	}
	v = l + 4
	if v != 512 {
		d = d + 3
		l = v
		goto p
	}
	if 1 < j {
		i = i + 384
		j = j - 1
		k = k + 512
		goto o
	}
	goto f
a:
	return 0
g:
	n = 0
	goto h
i:
	z = 0
	goto j
k:
	Q = Fn15026(m, l1, w, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = base.B2i32(Q != 0)
	goto b
l:
	V = Fn17918(m, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		A = 1
		goto n
	}
	goto c
	goto c
}
func Fn18474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, aW, b, az, aX, aY, I, aZ, J, K, aA, L, N, a0, a1, a2 int32
	var a3, a4, d, O, p, u, P, a5, a6, aB, a7, e, a8, Q, aC, j int32
	var a9, aD, R, S, T, aE, g, v, w, aF, aG, U, V, aH, ba, W int32
	var aI, X, aJ, bb, Y, Z, aa, aK, h, x, y, aL, aM, ab, ac, aN int32
	var bc, bd, k, z, ad, be, A, bf, f, B, C, ae, aO, bg, bh, l int32
	var q, c, bi, bj, bk, bl, bm, n, bn, af, aP, ag, bo, D, aQ, ah int32
	var ai, aj, aR, i, E, F, aS, aT, ak, al, aU, bp, G, am, bq, br int32
	var aV, bs, bt, bu, an, ao, ap, r, s, t, bv, bw, H int32
	var bx, by, bz, bA, bB, bC, bD, bE, aq, ar, as, at, au, av, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aw, ax, ay, bR, bS, bT int64
	var bU int64
	o = 0
	aW = m.G0
	b = aW - 112
	m.G0 = b
	if l1 != 0 {
		goto p
	}
	az = o
q:
	if az == 0 {
		goto r
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if l2&J == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a0 != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a1 != 0 {
		goto e
	}
	l = 0
	q = J
	c = o
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bi != 0 {
		goto t
	}
	if q == 0 {
		goto u
	}
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8977582, 616, 8435482)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn14961(m, 57, 128, 8838898, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	an = c
f:
	ao = 0
	ap = an
g:
	r = 0
	s = ao
	t = ap
b:
	Fn15841(m, s, 8977582, 621)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15841(m, t, 8977582, 622)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	H = r
d:
	m.G0 = b + 112
	return H
p:
	az = l0
	goto q
r:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8977582, 571, 8435482)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 59, 786690, I, I)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		H = I
		goto d
	}
a:
	return 0
h:
	ao = 0
	ap = o
	goto g
s:
	l = 0
	q = J
	c = o
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	a2 = Fn14268(m, l0, 9336466, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 <= 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a4 != 0 {
		goto w
	}
x:
	aB = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a7 == 0 {
		goto y
	}
	e = Fn15838(m, N, 8977582, 591)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	Q = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aC == Q {
		ae = Q
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N != a9 {
		ae = Q
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 < aD {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = bd
	z = e + bc
	ad = j
j:
	be = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	A = z + be
	bF = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(A))) = bI
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = z + bf
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bM
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bN = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bQ
	ae = 1
i:
	if ae == 0 {
		an = e
		goto f
	}
	aO = 0
	bg = Fn15133(m, l0, 9157461, e, N)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		ao = aO
		ap = e
		goto g
	}
	l = aB
	q = aO
	c = e
	goto c
v:
	H = 0
	goto d
w:
	d = b + 48
	O = 0
	if l1 == O {
		P = O
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if p == 0 {
		P = O
		goto k
	}
	bx = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bA
	u = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bB = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bE
	P = 1
k:
	if P == 0 {
		goto h
	}
	a5 = Fn15133(m, l0, 9157837, b+48, 64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto h
	}
	goto x
y:
	l = aB
	q = 0
	c = o
	goto c
z:
	H = 0
	goto d
A:
	R = aC
	S = aD
	T = e
B:
	aE = 0
	g = aE
	aq = 0
	v = T
	w = aE
C:
	aF = g + 12
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(R+w))))
	if g <= 51 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = ar<<(uint(base.I64_extend_i32_u(g))%64) | aq
	aG = v + 8
	if aF == 64 {
		goto E
	}
	as = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(64-g)) % 64))
	U = aG
	V = g - 52
l:
	if uint32(w) < 510 {
		g = V
		aq = as
		v = U
		w = w + 2
		goto C
	}
	aH = 1
	if aH < S {
		R = R + 512
		S = S - aH
		T = T + 384
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+24))
	W = e + ba
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if aJ <= 0 {
		k = aI
		z = W
		ad = X
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Y = bb
	Z = aJ
	aa = W
F:
	aK = 0
	h = aK
	at = 0
	x = aa
	y = aK
G:
	aL = h + 12
	au = int64(*(*uint16)(unsafe.Add(a, uint32(Y+y))))
	if h <= 51 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = au<<(uint(base.I64_extend_i32_u(h))%64) | at
	aM = x + 8
	if aL == 64 {
		goto I
	}
	av = int64(uint64(au) >> (uint(base.I64_extend_i32_u(64-h)) % 64))
	ab = aM
	ac = h - 52
m:
	if uint32(y) < 510 {
		h = ac
		at = av
		x = ab
		y = y + 2
		goto G
	}
	aN = 1
	if aN < Z {
		Y = Y + 512
		Z = Z - aN
		aa = aa + 384
		goto F
	}
	k = aI
	z = W
	ad = X
	goto j
D:
	as = ar<<(uint(base.I64_extend_i32_u(g))%64) | aq
	U = v
	V = aF
	goto l
E:
	as = 0
	U = aG
	V = 0
	goto l
H:
	av = au<<(uint(base.I64_extend_i32_u(h))%64) | at
	ab = x
	ac = aL
	goto m
I:
	av = 0
	ab = aM
	ac = 0
	goto m
t:
	if q != 0 {
		goto J
	}
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	n = Fn15838(m, bm, 8977582, 607)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if n == 0 {
		goto L
	}
	af = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aP == af {
		am = af
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if aA != bo {
		am = af
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if 0 < aQ {
		goto M
	}
N:
	bp = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	G = n + bp
	bR = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bU
	am = 1
n:
	if am == 0 {
		r = l
		s = n
		t = c
		goto b
	}
	bq = Fn15133(m, l0, 9157457, n, aA)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto O
	}
	aV = l
P:
	r = aV
	s = n
	t = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	bj = Fn14268(m, l0, 9336486, b+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		an = c
		goto f
	}
	goto K
L:
	r = l
	s = 0
	t = c
	goto b
M:
	ah = aP
	ai = aQ
	aj = n
Q:
	aR = 0
	i = aR
	aw = 0
	E = aj
	F = aR
R:
	aS = i + 12
	ax = int64(*(*uint16)(unsafe.Add(a, uint32(ah+F))))
	if i <= 51 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = ax<<(uint(base.I64_extend_i32_u(i))%64) | aw
	aT = E + 8
	if aS == 64 {
		goto T
	}
	ay = int64(uint64(ax) >> (uint(base.I64_extend_i32_u(64-i)) % 64))
	ak = aT
	al = i - 52
o:
	if uint32(F) < 510 {
		i = al
		aw = ay
		E = ak
		F = F + 2
		goto R
	}
	aU = 1
	if aU < ai {
		ah = ah + 512
		ai = ai - aU
		aj = aj + 384
		goto Q
	}
	goto N
S:
	ay = ax<<(uint(base.I64_extend_i32_u(i))%64) | aw
	ak = E
	al = aS
	goto o
T:
	ay = 0
	ak = aT
	al = 0
	goto o
O:
	aV = 1
	goto P
u:
	r = 1
	s = 0
	t = c
	goto b
}
func Fn19069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, s, w, c, d, h, l, i, j, n, o, I, J, x, y int32
	var K, t, L, u, N, O, P, p, b, q, r, g, k, z, A, B int32
	var Q, C, D, R, S, E, T, F, U, V, v, W, X, Y, Z, aa int32
	var G, ab, ac, ad, ae, af, e int32
	f = 0
	H = m.G0
	s = H - 16
	m.G0 = s
	if l0 == f {
		goto i
	}
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto f
	}
	c = l1
	d = w
	h = f
	l = f
	i = f
	j = f
	n = f
	o = f
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch I - 99 {
	case 0:
		goto k
	default:
		p = h
		b = l
		q = i
		r = j
		g = n
		k = o
	case 8:
		goto l
	case 13:
		goto m
	}
c:
	z = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		c = z
		d = A
		h = p
		l = b
		i = q
		j = r
		n = g
		o = k
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = Q
o:
	if g == 0 {
		goto g
	}
	D = l0 + 8
	R = Fn17070(m, D, g, k, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = T & 983047
r:
	if F == 2 {
		goto g
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8974150, 258, 8529801)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 125, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = v
b:
	m.G0 = s + 16
	return e
i:
	e = 0
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
	}
s:
	e = 1
	goto b
d:
	p = h
	b = l
	q = i
	r = j
	g = n
	k = o
	goto c
e:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8963855, u, 8612203)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
	goto b
m:
	L = Fn27948(m, 8549525, d+1)
	a = m.M
	if L != 0 {
		goto d
	}
	if i == 0 {
		p = h
		b = l
		q = c
		r = j
		g = n
		k = c
		goto c
	}
	u = 161
	goto e
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if x != 101 {
		goto t
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if y != 121 {
		goto u
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	t = K
h:
	if t != 0 {
		goto d
	}
	if j == 0 {
		p = h
		b = c
		q = i
		r = c
		g = n
		k = o
		goto c
	}
	u = 150
	goto e
k:
	J = Fn27948(m, 8607484, d+1)
	a = m.M
	if J != 0 {
		goto d
	}
	if h == 0 {
		p = c
		b = l
		q = i
		r = j
		g = c
		k = o
		goto c
	}
	u = 126
	goto e
t:
	t = 101 - x
	goto h
u:
	t = 121 - y
	goto h
a:
	return 0
n:
	C = 0
	goto o
g:
	if b == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != 5 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = Fn19063(m, Y, Z, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn17068(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ac
	goto b
p:
	e = 0
	goto b
q:
	F = 0
	goto r
v:
	e = 1
	goto b
w:
	e = 0
	goto b
	goto s
}
func Fn19146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, c, d, h, s, t, i, u, e, v, w, j, x, y int32
	var z, A, B, C, D, E, k, F, G, H, I, J, K, l, L, N int32
	var O, n, P, Q, R, o, S, b int32
	var T, U, V, p int64
	var f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto e
	}
	q = Fn15912(m, g, l0+100)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		return 0
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto c
	}
	d = l0 + 112
	if d != 0 {
		goto f
	}
	h = 0
g:
	if h == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch y - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8977195, 773, 9180567)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 15, 129, o, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 0
b:
	if b != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	return 1
f:
	h = c
	goto g
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977195, 708, 9180567)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 786690, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = 0
	goto b
i:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8977195, 713, 9180567)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 786690, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I == 8 {
		goto m
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8977195, 769, 9180567)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 15, 130, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = 0
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch C - 4 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	}
	G = Fn15908(m, c, d, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = G
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch z - 4 {
	case 0:
		goto p
	default:
	case 4:
		goto q
	}
	A = Fn15908(m, c, d, 8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto b
q:
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	b = 1
	goto b
p:
	T = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	b = 1
	goto b
o:
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	if 0 <= p {
		goto r
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977195, 743, 9180567)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 15, 126, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = 0
	goto b
n:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	b = 1
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	b = 1
	goto b
m:
	f = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(f, float64(-9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_ne(f, base.F64_trunc(f)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_trunc_sat_f64_s(f)
		b = 1
		goto b
	}
d:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8977195, 766, 9180567)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 123, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn19764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, g, C, D, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, E, b, c, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, e, x, y, z, f, W, A, X, Y, B int32
	if l2 != 0 {
		goto a
	}
b:
	return
a:
	d = 0
c:
	g = int32(uint32(d) >> 3)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	b = 1
	c = 7
	F = w<<(uint(b)%32) | int32(uint32(v)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(F)
	G = u<<(uint(b)%32) | int32(uint32(w)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(G)
	H = t<<(uint(b)%32) | int32(uint32(u)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(H)
	I = s<<(uint(b)%32) | int32(uint32(t)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(I)
	J = r<<(uint(b)%32) | int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(J)
	K = q<<(uint(b)%32) | int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(K)
	L = p<<(uint(b)%32) | int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(L)
	N = o<<(uint(b)%32) | int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(N)
	O = n<<(uint(b)%32) | int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(O)
	P = l<<(uint(b)%32) | int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(P)
	Q = k<<(uint(b)%32) | int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(Q)
	R = j<<(uint(b)%32) | int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(R)
	S = int32(uint32(j)>>(uint(c)%32))&b | i<<(uint(b)%32)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(S)
	T = int32(uint32(i)>>(uint(c)%32))&b | h<<(uint(b)%32)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	V = D<<(uint(b)%32) | int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(V)
	e = d & c
	x = C << (uint(e) % 32) << 24 >> 31 & -128
	y = U ^ x
	if l5 != 0 {
		goto e
	}
	z = x
f:
	f = 1
	W = int32(uint32(z)>>7)&f | v<<(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(W)
	A = l1 + g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Y = X&(int32(-129)>>(uint(e)%32)) | int32(uint32(y&128)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	B = d + f
	if l2 != B {
		d = B
		goto c
	}
	goto b
d:
	return
e:
	z = y
	goto f
}
func Fn19859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, k, e, l, n, h, o, c, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, i, f, H, d, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var j int32
	_, _, _, _ = A, C, U, W
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	g = l0 + l1*40
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if k == 0 {
		goto g
	}
	f = l0
h:
	H = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if H == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(I) <= uint32(d) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(J) <= uint32(d) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(L) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	j = f + 40
	if uint32(j) < uint32(g) {
		f = j
		goto h
	}
d:
	return
g:
	e = l0
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if l&144 != 0 {
		goto k
	}
	h = e + 24
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+32)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(p) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(q) <= uint32(c) {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(s) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
n:
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(G)
l:
	i = e + 40
	if uint32(i) < uint32(g) {
		e = i
		goto j
	}
	goto d
k:
	Fn19982(m, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto n
	}
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if u != 0 {
		goto o
	}
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	if w != 0 {
		goto p
	}
q:
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto c
o:
	Fn19856(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
p:
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25702016
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = B - y
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = D - 1
	goto q
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if O != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	if Q != 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
r:
	Fn19856(m, b, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
s:
	R = *(*int32)(unsafe.Add(a, _consts[99]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25702016
	V = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = V - S
	W = 25702052
	X = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = X - 1
	goto t
}
func Fn19941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, I, J, i, K, u, j, o, v, p, w, x, L, N, O int32
	var P, Q, R, y, S, d, g, T, U, V, W, X, Y, z, Z, aa int32
	var ab, ac, ad, ae, k, af, A, ag, B, l, ah, ai, aj, ak, q, C int32
	var c, e, al, n, am, an, ao, f, r int32
	var s, D, E, t, h, F, ap, G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if i <= 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if i < j {
		goto h
	}
	o = j
i:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	s = base.I64_extend_i32_s(i)
	D = s * base.I64_extend_i32_u(l1)
	E = D - s
	t = base.I64_extend_i32_s(j)
	p = base.I32_wrap_i64(E)
	h = E
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	F = base.I64_div_s(h, t)
	x = base.I32_wrap_i64(F)
	L = *(*int32)(unsafe.Add(a, _consts[102]))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Q = base.I32_div_u_s(L, P)
	if x == Q {
		f = w
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+220))
	y = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, x+1, b+12, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if T&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(U) < uint32(V) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if W == 0 {
		A = d
		goto k
	}
	X = Fn19946(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
e:
	if k != 0 {
		c = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = af
k:
	ap = base.I64_rem_s(h, s)
	ag = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = ag - base.I32_wrap_i64(t*F) + p
	if o != 0 {
		goto l
	}
m:
	l = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(l)
	if l3 != 0 {
		c = l
		goto b
	}
	if h != 0 {
		c = l
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	C = 8
	*(*int32)(unsafe.Add(a, uint32(B+28))) = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(C)%32)) ^ base.I32_rotr(q, C)
	c = l
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		f = c
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if al&32 != 0 {
		goto n
	}
	Fn19910(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = c
c:
	if f != 0 {
		r = f
		goto f
	}
	G = h + t
	if G < D {
		p = p + j
		h = G
		goto j
	}
	r = f
f:
	m.G0 = b + 16
	return r
g:
	r = 0
	goto f
h:
	o = i
	goto i
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if z != 0 {
		c = z
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+156))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if uint32(aa) < uint32(Z) {
		goto o
	}
	ad = Fn19948(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = ad
	goto e
o:
	ab = Fn19947(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
	goto e
l:
	base.MemoryCopy(m, B, l2+base.I32_wrap_i64(ap), o)
	goto m
n:
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = an - 1
	f = c
	goto c
}
func Fn20014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, r, s, t, u, v, w, x, y, z, b, A, e, B, C int32
	var D, f, g, h, i, E, c, F int32
	var G, H, I, J, K, L, N, j, O, k, P, Q, l, R, S, n int64
	var T, o, p int64
	switch l1 {
	case 0, 11:
		r = 1
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(r)
		return
	case 1:
		G = int64(*(*int8)(unsafe.Add(a, uint32(l0))))
		s = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(s)
		*(*int64)(unsafe.Add(a, uint32(l2))) = G
		return
	case 2:
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		u = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		v = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(v)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(t | u<<8)
		return
	case 3:
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		y = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		z = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(z)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(w | (x<<8 | y<<16))
		return
	case 4:
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		A = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(A)
		e = 8
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(e)%32)) ^ base.I32_rotr(b, e))
		return
	case 5:
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		C = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		I = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		J = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		D = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(D)
		*(*int64)(unsafe.Add(a, uint32(l2))) = H | (J<<16 | K<<24 | I<<8) | base.I64_extend_i32_u(B|C<<8)<<32
		return
	case 6, 7:
		L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
		N = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		j = 16
		O = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		k = 24
		P = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		Q = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
		l = P<<(uint(j)%64) | Q<<(uint(k)%64)
		R = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		S = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		n = 8
		T = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
		o = L | (N<<(uint(j)%64) | O<<(uint(k)%64) | (l|(R|S<<(uint(n)%64)))<<32) | T<<(uint(n)%64)
		if l1 != 6 {
			f = 8
			if o&4503599627370495 != 0 {
				g = 1
			} else {
				g = f
			}
			p = 2146435072
			if l&p != p {
				h = f
			} else {
				h = g
			}
			i = h
		} else {
			i = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
		*(*int64)(unsafe.Add(a, uint32(l2))) = o
		return
	case 8, 9:
		E = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(E)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l1 - 8)
		return
	case 10:
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
		q = 1025
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(q)
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l0
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32(l1-12) >> (uint(c) % 32))
		F = int32(*(*uint16)(unsafe.Add(a, uint32(l1&c<<(uint(c)%32))+uint32(_consts[103]))))
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(F)
		return
	}
}
func Fn20096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var c, w, e, j, k, l, x, n, y, h, o, p, z, q, A, f int32
	var r, i, B, C, D, E, s, F, t, g, G, H, u, b, I, J int32
	var K, v, L, d int32
	c = l2
	w = m.G0
	e = w - 16
	m.G0 = e
	if l1 == 0 {
		goto c
	}
	if l7 != 0 {
		goto g
	}
	j = 0
h:
	if j != 0 {
		goto c
	}
	k = 0
	if base.B2i32(l7 == k) == base.B2i32(l6 != k) {
		goto c
	}
	if uint32(c-1001) < 4294966294 {
		goto c
	}
	l = 0
	if base.B2i32(l8 == l)^base.B2i32(l9 == l) != 0 {
		goto c
	}
	x = Fn27955(m, l1)
	a = m.M
	if x&1073741568 == 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 189341
	*(*int32)(unsafe.Add(a, uint32(e))) = 8796037
	n = 21
	Fn19851(m, n, 9005116, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = n
b:
	m.G0 = e + 16
	return d
i:
	h = l3 & 54003712
	o = l3 & 7
	switch o - 1 {
	case 0, 1, 2:
		f = o
		goto d
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	f = 1
d:
	r = 0
	i = Fn20098(m, l0, l1, c, f, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C&3 != f {
		goto e
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	if c != D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if E != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto f
	}
	g = t
m:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g)+152)))
	H = G&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(g)+152)) = uint16(H)
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u != 0 {
		g = u
		goto m
	}
f:
	b = Fn20098(m, l0, l1, c, f, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	Fn19978(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l10 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l10
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	if l5 != 0 {
		goto q
	}
	v = l6
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L&3 | h ^ 2097152
	d = 0
	goto b
g:
	j = l5
	goto h
a:
	return 0
k:
	p = Fn20096(m, l0, l1, c, h|1, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = Fn20096(m, l0, l1, c, h|2, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	f = 3
	goto d
j:
	f = 2
	goto d
e:
	if l5|l7 == 0 {
		d = r
		goto b
	}
	goto f
l:
	s = 5
	Fn19930(m, l0, s, 8504416, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = s
	goto b
n:
	d = 7
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(l10))) = K + 1
	goto p
q:
	v = l5
	goto r
}
func Fn20399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, d, w, x, y, h, z, A, B, b, C int32
	var D, E, F, G, H, I, J, K, L, N, i, j, O, P, Q, e int32
	var R, S, k, T, U, V, W, X, Y, Z, aa, ab, ac, ad, l, ae int32
	var af, n, f, ag int32
	var g, o, c, p int64
	_, _, _, _ = G, I, Y, aa
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	o = base.I64_extend_i32_u(l1)
	if uint64(o) < uint64(g) {
		goto g
	}
	c = o + g + 10
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Q - 8
	R = Fn19861(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	if U != 0 {
		goto l
	}
m:
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	af = ae | l
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(af)
	f = 7
b:
	ag = m.G0
	m.G0 = ag + 32
	return f
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = g << 1
	goto h
c:
	f = n
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	n = 0
	goto c
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if t != 0 {
		n = 1
		goto c
	}
	u = Fn19861(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	y = x | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(y)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto p
	}
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = B - 8
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	if 2 <= uint64(p) {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if C != 0 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	f = 7
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	i = d + 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto v
	}
w:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto d
a:
	return 0
n:
	d = Fn19863(m, c+9)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	goto o
p:
	Fn19997(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = p - 1
	goto e
s:
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25702016
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = H - E
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = J - 1
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i, O, j)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 8
	goto d
j:
	k = Fn19865(m, e, c+9)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if k != 0 {
		goto x
	}
	goto k
l:
	V = *(*int32)(unsafe.Add(a, _consts[99]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25702016
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = Z - W
	aa = 25702052
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ab - 1
	goto m
}
func Fn20639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, c, d, V, x, i, j, W, X, Y, Z, e, y, b, z, aa int32
	var ab, k, A, f, l, ac, n, o, p, q, B, ad, C, D, ae, af int32
	var E, ag, ah, F, g, G, H, h, r, I, J, ai, s, t, aj, ak int32
	var K, al, am, an, u, ao, L, ap, aq, ar, v, as, N, at, au int32
	var O, P, Q, R, w, av, S, T int64
	var aw float64
	_, _, _, _ = X, am, ap, at
	U = m.G0
	c = U - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if V&8 != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = c + 16
	O = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 48 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ab|32 != 120 {
		goto c
	}
	k = 1
i:
	A = 1
	f = k + A
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+k+A))))
	if l == 48 {
		k = f
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[104]))))
	if ac&8 == 0 {
		goto j
	}
	n = l
	o = f
	P = O
k:
	p = 1
	Q = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(n<<(uint(p)%32)))>>7)&9+n)&15) | P<<4
	q = o + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+o+p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[104]))))
	if ad&8 != 0 {
		n = B
		o = q
		P = Q
		goto k
	}
	C = q
	R = Q
	D = b + q
l:
	*(*int64)(unsafe.Add(a, uint32(z))) = R
	if 16 < C-f {
		F = 2
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	g = base.B2i32(ae != 0)
m:
	if g == 2 {
		goto e
	}
	G = 0
	if base.B2i32(l2 != G)|base.B2i32(g != 3) == G {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if l2 == 0 {
		goto f
	}
	if w != int64(-9223372036854775807-1) {
		goto f
	}
e:
	if b == 0 {
		goto a
	}
	H = 8421966
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h == 0 {
		s = h
		t = H
		goto g
	}
	if h == 48 {
		goto n
	}
	I = h
	J = H
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[105]))))
	s = ai
	t = J
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[105]))))
	if s != ak {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l2 != 0 {
		goto r
	}
	K = 9355702
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn19917(m, l0, 9029983, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != 0 {
		goto t
	}
	i = x
u:
	j = *(*int32)(unsafe.Add(a, uint32(d)+108))
	W = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if W <= j {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j + 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = Z + j*20
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 73
	goto a
t:
	i = 0 - x
	goto u
v:
	X = Fn20060(m, d, 73, i, l3, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto a
	}
b:
	return
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Fn19876(m, ar, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if v != 0 {
		goto w
	}
x:
	N = 0
	at = Fn20477(m, d, 74, N, l3, N, v, -14)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
d:
	g = F
	goto m
c:
	af = Fn27962(m, b, 9158554)
	a = m.M
	E = af & 1073741823
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	ah = Fn20042(m, b, z, E+base.B2i32(ag != 0), 1)
	a = m.M
	F = ah
	goto d
j:
	C = f
	R = O
	D = b + f
	goto l
p:
	am = Fn20121(m, b, c+24)
	a = m.M
	if l2 != 0 {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Fn19876(m, an, 8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if u != 0 {
		goto A
	}
B:
	L = 0
	ap = Fn20477(m, d, 154, L, l3, L, u, -13)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if r == 0 {
		goto C
	}
	if r&223 == 88 {
		goto q
	}
	I = r
	J = 8421967
	goto o
C:
	s = 0
	t = 8421967
	goto g
r:
	K = 9225772
	goto s
y:
	aw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_neg(aw)
	goto z
A:
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u))) = av
	goto B
w:
	if g == 3 {
		goto D
	}
	S = 0 - w
E:
	if l2 != 0 {
		goto F
	}
	T = w
G:
	*(*int64)(unsafe.Add(a, uint32(v))) = T
	goto x
D:
	S = int64(-9223372036854775807 - 1)
	goto E
F:
	T = S
	goto G
}
func Fn20785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, H, b, c, t, u, I, J, K, L, d, i, v, N, l, w int32
	var x, e, f, j, O, n, o, p, y, z, P, Q, R, A, S, q int32
	var r, T, U, B, V, C, W, X, Y, D, k, s, E, Z, aa, F int32
	var g, ab, ac, G, ad, ae, af int32
	_ = ae
	h = 0
	H = m.G0
	b = H - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == h {
		d = h
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	u = 514
	if t&u != u {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if I != 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = J
c:
	if d != 0 {
		goto h
	}
	i = 9355702
i:
	v = 8573793
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(N)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w <= 0 {
		g = v
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = h
j:
	f = x + e<<4
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	n = i
	o = O
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == y {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[105]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[105]))))
	if X != Y {
		goto m
	}
n:
	D = 1
	n = n + D
	o = o + D
	goto k
f:
	if t&1 != 0 {
		d = h
		goto c
	}
	K = Fn19870(m, c, 1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = K
		goto c
	}
b:
	return
h:
	i = d
	goto i
g:
	m.G0 = b + 144
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ab = Fn19882(m, 128, b+16, g, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = Fn19921(m, ad, ab, -1, G, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto g
o:
	g = 8567440
	goto a
e:
	goto o
d:
	F = e + 1
	if F != w {
		e = F
		goto j
	}
	g = v
	goto a
m:
	if e != 0 {
		goto d
	}
	k = 0
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	if s == E {
		goto q
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))))
	if Z != aa {
		goto d
	}
r:
	k = k + 1
	goto p
l:
	if p != 0 {
		goto n
	}
	if uint32(e) < 2 {
		goto e
	}
	z = 8929287
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if P != 0 {
		g = z
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Q != 0 {
		g = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+28))
	A = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if A != 0 {
		goto s
	}
t:
	Fn19977(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	Fn19955(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto g
s:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = A
u:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if S == T {
		goto v
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B != 0 {
		q = B
		goto u
	}
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = U
	goto w
q:
	if s != 0 {
		goto r
	}
	goto e
	goto e
}
func Fn20974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, y, c, o, z, A, B, d, p, q, C, D, E, F, e, j int32
	var f, r, s, G, H, I, J, h, t, u, K, L, g, N, k, v int32
	var w, O, P, Q, x, l, R, b, S, T, i, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	_, _, _ = A, Y, aa
	n = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	if uint32(l1-3) <= 4294967293 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		e = n
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	q = 514
	if p&q != q {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if C != 1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = D
c:
	if l1 == 1 {
		goto i
	}
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f == j {
		h = j
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	s = 514
	if r&s != s {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if G != 1 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = H
d:
	t = h
	u = e
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	g = Fn21209(m, L, u, t, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if Q&1 != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = T
n:
	if i == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	if U != 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ac].(func(*base.Module, int32))(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn19921(m, z, 9254415, -1, o, -1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto g
	}
a:
	return
e:
	if p&1 != 0 {
		e = n
		goto c
	}
	E = Fn19870(m, d, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto c
i:
	t = e
	u = 8675452
	goto j
f:
	if r&1 != 0 {
		h = j
		goto d
	}
	I = Fn19870(m, f, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
	goto d
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto q
	}
	v = 8720658
r:
	w = -1
	Fn19995(m, l0, v, w, 1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = k
	goto n
q:
	v = k
	goto r
l:
	switch g - 100 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if g == 516 {
		b = 9086583
		goto b
	}
	x = 8589549
	l = g & 255
	if 28 < uint32(l) {
		b = x
		goto b
	}
	if int32(1)<<(uint(l)%32)&21037060 != 0 {
		b = x
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[107])))
	b = R
b:
	Fn19995(m, l0, b, -1, 1, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
t:
	b = 8838729
	goto b
s:
	b = 8838418
	goto b
o:
	V = *(*int32)(unsafe.Add(a, _consts[99]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25702016
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = Z - W
	aa = 25702052
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ab - 1
	goto p
}
func Fn21002(m *base.Module, l0 int32) int32 {
	a := m.M
	var ak, h, c, al, x, am, an, ao, ap, y, aq, f, z, ar, as, at int32
	var A, B, au, C, av, aw, D, E, F, ax, ay, az, G, i, H, I int32
	var J, b, o, K, L, N, p, O, P, Q, d, q, R, S, T, r int32
	var U, g, V, j, W, s, X, Y, t, k, Z, aa, ab, ac, ad, ae int32
	var aA, af, e, aB, l, n, ag, ah, u, v, ai, w, aC, aj int32
	var aD int64
	ak = m.G0
	h = ak - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Fn19905(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	switch x - 100 {
	case 0:
		goto g
	case 1:
		w = 3
		goto c
	default:
		aj = x
	}
h:
	m.G0 = h + 16
	return aj
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aC | w
	aj = 0
	goto h
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = Fn19906(m, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn20021(m, ap, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto i
	}
	as = Fn19983(m, 23766712)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	i = as
j:
	H = 78
	if y <= 0 {
		w = H
		goto c
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= J {
		goto k
	}
	v = i
	ai = I
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c+ai<<2)+24)) = i + y - v
	w = H
	goto c
b:
	return 0
e:
	av = Fn19983(m, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if E == 0 {
		goto m
	}
n:
	ay = Fn19916(m, D, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	G = ay
o:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	i = av
	goto j
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = 25
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = B
	Fn19925(m, A, B)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	C = 23766712
	goto e
i:
	z = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if z == 0 {
		goto f
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	if uint32(ar) < 2 {
		goto f
	}
	C = z + 40
	goto e
m:
	F = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ax == F {
		G = F
		goto o
	}
	goto n
k:
	b = i
	o = c + 24
	K = I
	L = 0
p:
	N = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	p = N & 255
	if 0 <= N {
		goto q
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	P = O & 255
	if 0 <= O {
		goto r
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= Q {
		goto s
	}
	d = h + 8
	q = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= q {
		goto t
	}
	R = 255
	S = q & R
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	r = T & R
	if 0 <= T {
		goto u
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	g = (U&127 | S<<14) & 2080895
	if 0 <= U {
		goto v
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	j = (r<<14 | V&127) & 2080895
	if 0 <= V {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	s = W | g<<14
	X = base.I32_extend8_s(W)
	if 0 <= X {
		goto x
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	t = Y&255 | j<<14
	k = j | g<<7
	if 0 <= Y {
		goto y
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aa = Z&255 | s<<14
	if 0 <= Z {
		goto z
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ad = ac&255 | t<<14
	ae = aa & 2080895
	if 0 <= ac {
		goto A
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	af = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ad<<8&532709120|(aA|ae<<(uint(af)%32))) | base.I64_extend_i32_u(int32(uint32(X)>>3)&af|k<<4)<<32
	e = 9
a:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = e
	n = aB & 2147483647
d:
	ag = n + L
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	ah = b + l
	u = K + 1
	if u < J-1 {
		b = ah
		o = o + 4
		K = u
		L = ag
		goto p
	}
	v = ah
	ai = u
	goto l
q:
	l = 1
	n = p
	goto d
r:
	l = 2
	n = p<<7&16256 | P
	goto d
s:
	l = 3
	n = P<<7&16256 | p<<14&2080768 | Q
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(q) & 255
	e = 1
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(S<<7&16256 | r)
	e = 2
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(g | r<<7&16256)
	e = 3
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j | g<<7)
	e = 4
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(s|j<<7) | base.I64_extend_i32_u(int32(uint32(g)>>18))<<32
	e = 5
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t|s<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	e = 6
	goto a
z:
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aa&-266354561|t<<(uint(ab)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
	e = ab
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ad&-266354561|ae<<7) | base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
	e = 8
	goto a
}
func Fn21133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, e, c, v, w, d, x, y, z, A, k, l, B, n, C, D int32
	var E, F, G, H, I, J, K, L, N, o, O, P, f, Q, R, S int32
	var p, T, U, g, V, W, X, Y, Z, aa, b, h, ab, q, ac, i int32
	var ad, ae, af, ag, ah, j int32
	var ai, r, s, aj, t int64
	_, _, _ = G, I, Z
	u = m.G0
	e = u - 16
	m.G0 = e
	if l2 == 1 {
		goto c
	}
	c = l0 + 84
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
	d = Fn19881(m, 9247849, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y == 0 {
		goto h
	}
	if d == 0 {
		goto b
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if C != 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[K].(func(*base.Module, int32))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	O = Fn20025(m, o, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	r = base.I64_extend_i32_s(l1)
	f = *(*int32)(unsafe.Add(a, uint32(o)+100))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if Q&144 != 0 {
		goto l
	}
	S = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(f))) = r
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Fn20025(m, p, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
	s = base.I64_extend_i32_s(l2)
	g = *(*int32)(unsafe.Add(a, uint32(p)+100))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+57)))
	if V&144 != 0 {
		goto m
	}
	X = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = s
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Fn19905(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aj {
		goto o
	}
p:
	q = Fn19915(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(ad)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ae = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if q == i {
		goto q
	}
f:
	ag = Fn19916(m, h, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = ag
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
c:
	m.G0 = e + 16
	return
a:
	return
h:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = 0
	l = Fn19904(m, A, d, -1, 133, k, c, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 1 {
		goto r
	}
	n = l
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	goto i
r:
	n = 11
	goto s
j:
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25702016
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = H - E
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = J - 1
	goto k
l:
	Fn19920(m, f, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
m:
	Fn19920(m, g+40, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
n:
	j = 0
	goto g
o:
	Fn19914(m, h, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if af == 0 {
		j = 0
		goto g
	}
	goto f
	goto f
}
func Fn21165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aT, k, aU, aV, aW, P, Q, b, R, aX, aY, d, z, S, T, U int32
	var A, V, l, W, p, X, B, Y, Z, C, q, aa, ab, ac, ad, ae int32
	var af, aZ, ag, e, r, D, ah, E, ai, aj, ak, f, g, F, al, am int32
	var an, G, ao, n, ap, s, aq, H, ar, as, I, t, at, au, av, aw int32
	var ax, ay, a0, az, h, a1, u, c, a2, aA, J, aB, aC, aD, i, K int32
	var aE, aF, aG, L, aH, o, aI, v, aJ, N, aK, aL, O, w, aM, aN int32
	var aO, aP, aQ, aR, a3, aS, j, a4, x, y, a5 int32
	aT = m.G0
	k = aT - 16
	m.G0 = k
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	if aW != 2 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a2) <= uint32(c) {
		goto i
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	J = aA & 255
	if 0 <= aA {
		x = J
		y = 1
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aC = aB & 255
	if 0 <= aB {
		goto j
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aD {
		goto k
	}
	i = k + 8
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= K {
		goto l
	}
	aE = 255
	aF = K & aE
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	L = aG & aE
	if 0 <= aG {
		goto m
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (aH&127 | aF<<14) & 2080895
	if 0 <= aH {
		goto n
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	v = (L<<14 | aI&127) & 2080895
	if 0 <= aI {
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = aJ | o<<14
	aK = base.I32_extend8_s(aJ)
	if 0 <= aK {
		goto p
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	O = aL&255 | v<<14
	w = v | o<<7
	if 0 <= aL {
		goto q
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aN = aM&255 | N<<14
	if 0 <= aM {
		goto r
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aQ = aP&255 | O<<14
	aR = aN & 2080895
	if 0 <= aP {
		goto s
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aS = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aQ<<8&532709120|(a3|aR<<(uint(aS)%32))) | base.I64_extend_i32_u(int32(uint32(aK)>>3)&aS|w<<4)<<32
	j = 9
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = a4 & 2147483647
	y = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + y
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + a5 - 2
e:
	m.G0 = k + 16
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(P) < uint32(Q) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
v:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	E = ah & 255
	if 0 <= ah {
		goto w
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	aj = ai & 255
	if 0 <= ai {
		goto x
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 0 <= ak {
		goto y
	}
	f = b + 1
	g = k + 8
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= F {
		goto z
	}
	al = 255
	am = F & al
	an = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	G = an & al
	if 0 <= an {
		goto A
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	n = (ao&127 | am<<14) & 2080895
	if 0 <= ao {
		goto B
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	s = (G<<14 | ap&127) & 2080895
	if 0 <= ap {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	H = aq | n<<14
	ar = base.I32_extend8_s(aq)
	if 0 <= ar {
		goto D
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	I = as&255 | s<<14
	t = s | n<<7
	if 0 <= as {
		goto E
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	au = at&255 | H<<14
	if 0 <= at {
		goto F
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ax = aw&255 | I<<14
	ay = au & 2080895
	if 0 <= aw {
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	az = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ax<<8&532709120|(a0|ay<<(uint(az)%32))) | base.I64_extend_i32_u(int32(uint32(ar)>>3)&az|t<<4)<<32
	h = 9
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 & 2147483647
	u = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + u + 1
	goto e
t:
	b = P
H:
	R = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if R == 1 {
		goto v
	}
	if 0 <= R {
		r = 1
		goto g
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= aX {
		r = 2
		goto g
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= aY {
		r = 3
		goto g
	}
	d = k + 8
	z = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= z {
		goto I
	}
	S = 255
	T = z & S
	U = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	A = U & S
	if 0 <= U {
		goto J
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	l = (V&127 | T<<14) & 2080895
	if 0 <= V {
		goto K
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	p = (A<<14 | W&127) & 2080895
	if 0 <= W {
		goto L
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	B = X | l<<14
	Y = base.I32_extend8_s(X)
	if 0 <= Y {
		goto M
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	C = Z&255 | p<<14
	q = p | l<<7
	if 0 <= Z {
		goto N
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ab = aa&255 | B<<14
	if 0 <= aa {
		goto O
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ae = ad&255 | C<<14
	af = ab & 2080895
	if 0 <= ad {
		goto P
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ag = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae<<8&532709120|(aZ|af<<(uint(ag)%32))) | base.I64_extend_i32_u(int32(uint32(Y)>>3)&ag|q<<4)<<32
	e = 9
c:
	r = e
g:
	D = r + b
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if uint32(D) < uint32(Q) {
		b = D
		goto H
	}
	goto u
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(z) & 255
	e = 1
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(T<<7&16256 | A)
	e = 2
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(l | A<<7&16256)
	e = 3
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | l<<7)
	e = 4
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B|p<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	e = 5
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C|B<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	e = 6
	goto c
O:
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ab&-266354561|C<<(uint(ac)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	e = ac
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae&-266354561|af<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	e = 8
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	u = 1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E<<7&16256 | aj
	u = 2
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj<<7&16256 | E<<14&2080768 | ak
	u = 3
	goto f
z:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(F) & 255
	h = 1
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(am<<7&16256 | G)
	h = 2
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(n | G<<7&16256)
	h = 3
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(s | n<<7)
	h = 4
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H|s<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	h = 5
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	h = 6
	goto b
F:
	av = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(au&-266354561|I<<(uint(av)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
	h = av
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ax&-266354561|ay<<7) | base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
	h = 8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
j:
	x = J<<7&16256 | aC
	y = 2
	goto d
k:
	x = aC<<7&16256 | J<<14&2080768 | aD
	y = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(K) & 255
	j = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aF<<7&16256 | L)
	j = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(o | L<<7&16256)
	j = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(v | o<<7)
	j = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|v<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	j = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O|N<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	j = 6
	goto a
r:
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aN&-266354561|O<<(uint(aO)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	j = aO
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aQ&-266354561|aR<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	j = 8
	goto a
}
func Fn21203(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, c, e, x, y, z, k, A, B, b, l, n, o, f int32
	var p, q, g, C, D, E, F, G, H, I, J, K, L, N, h, r int32
	var O, P, Q, R, S, T, U, V, W, X, i, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, d, j, s, ai, aj int32
	var t int64
	_, _, _, _, _, _, _ = A, G, I, S, U, ac, ae
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l - n
	if n < l {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < o {
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	if O != 0 {
		goto g
	}
h:
	W = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto i
	}
j:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t
	j = w << 3
	s = base.B2i32(j == d)
	if s == d {
		goto k
	}
l:
	if s == 0 {
		goto m
	}
n:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn21059(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn21060(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if k != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	goto d
a:
	return
o:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	A = Fn20067(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto p
e:
	f = b + 40
	p = 0
	q = o
q:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto r
	}
	h = q
s:
	r = p + 1
	if r < h {
		f = f + 12
		p = r
		q = h
		goto q
	}
	goto f
r:
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if C != 0 {
		goto t
	}
u:
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = N
	goto s
t:
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25702016
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = H - E
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = J - 1
	goto u
g:
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25702016
	T = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = T - Q
	U = 25702052
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = V - 1
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, _consts[97]))
	if Y != 0 {
		goto v
	}
w:
	ag = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[ag].(func(*base.Module, int32))(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
v:
	Z = *(*int32)(unsafe.Add(a, _consts[99]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25702016
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = ad - aa
	ae = 25702052
	af = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = af - 1
	goto w
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryFill(m, ai, int32(0), j)
	goto l
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryFill(m, aj, int32(0), j)
	goto n
}
func Fn21209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, e, v, w, x, y, f, z, g, h, c, A, B, i, C int32
	var D, E, F, j, G, k, l, H, n, I, o, p, q, J, K, L int32
	var r, s, N, O, P, t, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var d, ae, af int64
	_, _, _, _ = x, U, X, aa
	u = m.G0
	b = u - 80
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn21211(m, b+28, 9266709, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	f = 7
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == f {
		goto g
	}
	g = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	h = -1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = Fn21211(m, b+28, 9062669, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	i = h + B
	C = base.I32_div_s(i, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if i <= 1 {
		goto j
	}
	E = Fn19905(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 100 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if j == 0 {
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(G) < 2 {
		goto d
	}
	n = j + 40
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p == 0 {
		goto l
	}
m:
	K = Fn19916(m, o, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = K
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = base.I32_wrap_i64(int64(base.Ui64(int64(1347440720))>>(uint(base.I64_extend_i32_u(I&63))%64))) & 1
c:
	s = Fn19911(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s == 11 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < O {
		goto o
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	U = Fn19911(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = Fn19911(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = Fn19911(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
		m.G0 = b + 80
		return ad
	}
a:
	return 0
f:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	x = Fn19911(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1 - w
	goto i
g:
	g = f
	goto h
j:
	Fn21212(m, b+28, 8849938, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 25
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = l
	Fn19925(m, k, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 23766712
	goto k
l:
	q = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if J == q {
		r = q
		goto n
	}
	goto m
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto q
	}
e:
	ae = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	Fn21214(m, b+28, 8889507, ae)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	af = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	Fn21214(m, b+28, 8462598, af)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
q:
	t = 0
	Fn21213(m, b+28, t, t, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, c, G, n, H, I, J, s, h, t, K, L, u, N, O int32
	var P, Q, v, R, w, S, o, i, x, j, T, k, U, y, z, f int32
	var V, W, X, Y, A, p, g, Z, aa, ab, B, C, q, ac, D, ad int32
	var ae, af, r, E, ag, ah, d, e, ai, aj, l int32
	_, _, _ = O, ae, ah
	F = m.G0
	b = F - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = Fn27895(m, l1, 8425703)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c == 0 {
		goto g
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if H < n {
		goto h
	}
	J = Fn27882(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if J == 0 {
		h = s
		goto e
	}
	Fn27883(m, c)
	a = m.M
	h = s
e:
	if h < 0 {
		goto i
	}
	t = h
j:
	K = Fn12035(m, t, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		l = n
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u&61440 != 32768 {
		l = n
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = Fn27885(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = 0
	R = Fn12051(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = Fn21768(m, l0, b+176, 41)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w != 0 {
		d = w
		e = v
		goto b
	}
	o = b + 224
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	i = 0
	x = Fn27955(m, l1)
	a = m.M
	if x == i {
		f = i
		goto d
	}
	j = x
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l1-1)))))
	if T == 47 {
		goto l
	}
	z = j - 1
	if z != 0 {
		j = z
		goto k
	}
	f = i
d:
	V = Fn22102(m, b+224, l1, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto m
	}
n:
	d = 27
	e = 0
b:
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[ai].(func(*base.Module, int32))(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = d
c:
	m.G0 = b + 240
	return l
a:
	return 0
g:
	d = 23
	e = 0
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = I
	goto e
i:
	*(*int32)(unsafe.Add(a, _consts[46])) = 8
	t = -1
	goto j
l:
	k = j
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l1-1)))))
	if U != 47 {
		goto p
	}
	y = k - 1
	if y != 0 {
		k = y
		goto o
	}
	f = i
	goto d
p:
	f = k
	goto d
f:
	A = 27
	p = *(*int32)(unsafe.Add(a, uint32(b+224)))
	if p == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 176
	g = Fn21620(m, 8626729, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[aa].(func(*base.Module, int32))(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		d = A
		e = 0
		goto b
	}
	B = 384
	if Q != R {
		goto r
	}
	C = u | B
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	q = Fn12033(m, g, 268455936, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q != -1 {
		goto t
	}
u:
	d = 23
	e = g
	goto b
m:
	if f == 0 {
		goto f
	}
	X = Fn22102(m, b+224, 9215187, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	goto n
q:
	d = A
	e = 0
	goto b
r:
	C = B
	goto s
t:
	D = Fn27877(m, q, 8425703)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	if D != 0 {
		goto v
	}
	ae = Fn12021(m, q)
	a = m.M
	af = m.G0
	r = af - 16
	m.G0 = r
	E = Fn27732(m, g, r+12, 25709156, 25709160, 1)
	a = m.M
	if E == -1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
	ah = Fn27728(m, E, ag)
	a = m.M
x:
	m.G0 = r + 16
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	l = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	goto x
}
func Fn21451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, q, b, r, l, s, t, u, v, w, x, y, z, A, B, C int32
	var c, D, E, F, d, n, o, G, H, I, J, f, K, L, h, N int32
	var O, p, i, j, P, Q, R int32
	var g, k int64
	e = 0
	q = m.G0
	b = q - 2144
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if r&8 == e {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	if u <= 0 {
		c = e
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= k {
		goto f
	}
	if 0 <= g {
		goto g
	}
	B = Fn21616(m, b+96, 2048, 9293349, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
b:
	if l1 != 0 {
		goto h
	}
	d = c
i:
	if l2 == 0 {
		f = d
		goto c
	}
	n = 2048 - d
	o = b + 96 + d
	if 0 < l3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	I = Fn21616(m, o, n, 9293366, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I + d
c:
	K = Fn21612(m, b+96+f, 2048-f, l4, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K + f
	if 2046 <= uint32(h) {
		goto k
	}
	p = h
	i = h + 1
l:
	j = b + 96
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(P)
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(Q)
	Fn21448(m, l0, j, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 2144
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if s <= 0 {
		c = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < t {
		goto e
	}
	c = e
	goto b
f:
	if 0 <= g {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	x = Fn21616(m, b+96, 2048, 9293356, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	v = Fn21616(m, b+96, 2048, 9293399, b+48)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto b
	}
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	z = Fn21616(m, b+96, 2048, 9293389, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = Fn21616(m, b+96+c, 2048-c, 9293366, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E + c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	G = Fn21616(m, o, n, 9293412, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G + d
	goto c
k:
	N = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+2141)) = uint8(N)
	O = 11822
	*(*uint16)(unsafe.Add(a, uint32(b)+2139)) = uint16(O)
	p = 2046
	i = 2047
	goto l
}
func Fn21557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var B, k, C, e, D, f, E, c, F, d, G, g, h, r, s, H int32
	var I, J, K, t, j, u, L, b, N, n, v, o, w, p, x, q int32
	var y, z, A, l, i int32
	B = l5
	k = 0
	if l0 != 0 {
		goto j
	}
	e = k
k:
	if l1 != 0 {
		goto l
	}
	f = k
m:
	if l2 != 0 {
		goto n
	}
	c = k
o:
	if l3 != 0 {
		goto p
	}
	d = k
q:
	if l4 != 0 {
		goto r
	}
	g = 0
s:
	h = *(*int32)(unsafe.Add(a, uint32(l6)))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != 0 {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn22114(m, h, H+36)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
e:
	if l0 != 0 {
		goto b
	}
	if l1 != 0 {
		goto b
	}
	if c != 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	t = 0
	if g == t {
		l = t
		goto d
	}
b:
	j = 43
	if 8000000 < uint32(e) {
		i = j
		goto a
	}
	if 8000000 < uint32(f) {
		i = j
		goto a
	}
	if 8000000 < uint32(c) {
		i = j
		goto a
	}
	if 8000000 < uint32(d) {
		i = j
		goto a
	}
	if 8000000 < uint32(g) {
		i = j
		goto a
	}
	u = e + f + c + d + g
	L = *(*int32)(unsafe.Add(a, _consts[109]))
	b = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 1, u+40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if b == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 4
	n = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if e == 0 {
		goto f
	}
	v = e + 1
	if v == 0 {
		goto f
	}
	base.MemoryCopy(m, n, l0, v)
f:
	o = n + e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if f == 0 {
		goto g
	}
	w = f + 1
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, o, l1, w)
g:
	p = o + f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if c == 0 {
		goto h
	}
	x = c + 1
	if x == 0 {
		goto h
	}
	base.MemoryCopy(m, p, l2, x)
h:
	q = p + c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if d == 0 {
		goto i
	}
	y = d + 1
	if y == 0 {
		goto i
	}
	base.MemoryCopy(m, q, l3, y)
i:
	z = q + d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if g == 0 {
		l = b
		goto d
	}
	A = g + 1
	if A == 0 {
		l = b
		goto d
	}
	base.MemoryCopy(m, z, l4, A)
	l = b
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	i = 0
a:
	return i
j:
	C = Fn27955(m, l0)
	a = m.M
	e = C
	goto k
l:
	D = Fn27955(m, l1)
	a = m.M
	f = D
	goto m
n:
	E = Fn27955(m, l2)
	a = m.M
	c = E
	goto o
p:
	F = Fn27955(m, l3)
	a = m.M
	d = F
	goto q
r:
	G = Fn27955(m, l4)
	a = m.M
	g = G
	goto s
t:
	s = r - 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	if s != 0 {
		goto e
	}
	goto u
c:
	return 0
v:
	return 27
}
func Fn21778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, z, A, B, C, D, E, F, G, H, n, I, c, J, o int32
	var K, p, L, N, O, P, d, Q, R, j, S, q, T, U, V, W int32
	var e, X, Y, Z, aa, ab, ac, ad, ae, af, f, b, ag, ah, r, ai int32
	var aj, s, ak, g, k, t, l, u, al, am, an, ao, v int32
	var i, w, x int64
	h = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	z = y & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(z)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+157)))
	B = A & 63620
	*(*uint16)(unsafe.Add(a, uint32(l0)+157)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = n
	I = m.G0
	c = I - 16
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+277)))
	if J&128 == n {
		f = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if K&8 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[110]))
	if O <= 0 {
		goto b
	}
f:
	Fn21456(m, l1, 8520600, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	if o != 0 {
		goto g
	}
h:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+277)))
	U = T & 65407
	*(*uint16)(unsafe.Add(a, uint32(l1)+277)) = uint16(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+279)))
	W = V & 223
	*(*uint8)(unsafe.Add(a, uint32(l1)+279)) = uint8(W)
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if e == 0 {
		f = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.T0[Z].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[ab].(func(*base.Module, int32))(m, e)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto i
	}
a:
	return 0
c:
	m.G0 = c + 16
	if f != 0 {
		goto d
	}
	b = l0 + 92
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	if ag&4 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if al == am {
		goto d
	}
	Fn21272(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
d:
	return f
e:
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if L <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	if 0 < N {
		goto f
	}
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	Fn21447(m, l1, 8961238, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = j
	goto c
g:
	d = o
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	j = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q != 0 {
		d = q
		goto n
	}
	goto h
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	aj = ai | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(aj)
	return f
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = s
	l = ak
	g = k
	t = l
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if u != 0 {
		k = u
		l = g
		g = k
		t = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto l
}
func Fn22318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, I, f, J, K, g, L, b, h, n, N, o, O, P, Q, p int32
	var R, S, T, U, q, r, s, c, d, i, t, e, u, v, w, x int32
	var V, W, X, y, Y, Z, aa, j, z, A, ab, ac, ad, B, ae, af int32
	var C, k, D, E, ag, F, ah, G, ai, aj, ak, al, am, H, an, ao int32
	var ap int32
	l = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l < J {
		goto d
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < af {
		goto f
	}
c:
	ao = Fn22317(m, l0, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.G0 = f + 16
	return ao
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = L
	h = l
g:
	n = h << 2
	N = *(*int32)(unsafe.Add(a, uint32(g+152+n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+28))
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, N, o*O, o, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(S) < uint32(K-1) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(U, q)
	if r != 0 {
		goto i
	}
	s = q
j:
	c = s
k:
	if c <= 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = l1 + n
	t = 0
	if c != 1 {
		goto l
	}
	z = t
m:
	if d == 0 {
		goto b
	}
	A = z << 2
	ab = *(*int32)(unsafe.Add(a, uint32(p+A)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+A)))
	base.MemoryCopy(m, ab, ad, d)
b:
	B = h + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B < ae {
		b = b + 84
		h = B
		goto g
	}
	goto e
a:
	return 0
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = T
	goto k
i:
	s = r
	goto j
l:
	e = 0
	u = t
n:
	v = e + p
	w = 0
	x = base.B2i32(d == w)
	if x == w {
		goto o
	}
p:
	if x == 0 {
		goto q
	}
r:
	j = u + 2
	if c&2147483646 != j {
		e = e + 8
		u = j
		goto n
	}
	if c&1 == 0 {
		goto b
	}
	z = j
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W+e)))
	base.MemoryCopy(m, V, X, d)
	goto p
q:
	y = 4
	Y = *(*int32)(unsafe.Add(a, uint32(v+y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+e+y)))
	base.MemoryCopy(m, Y, aa, d)
	goto r
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	k = l0 + 248
	D = 0
s:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ag << 2
	ah = *(*int32)(unsafe.Add(a, uint32(C+152+F)))
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ah, G*ai, G, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+F))) = al
	H = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if H < an {
		k = k + 4
		D = H
		goto s
	}
	goto c
	goto c
}
func Fn22321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, J, f, K, L, g, N, b, h, n, O, o, P, Q, R, p int32
	var S, T, U, V, q, r, s, c, W, t, d, i, u, e, v, w int32
	var x, y, X, Y, Z, z, aa, ab, ac, j, A, B, ad, ae, af, C int32
	var ag, ah, D, k, E, F, ai, G, aj, H, ak, al, am, an, ao, I int32
	var ap, aq, ar int32
	l = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l < K {
		goto d
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < ah {
		goto f
	}
c:
	aq = Fn22317(m, l0, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = f + 16
	return aq
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = N
	h = l
g:
	n = h << 2
	O = *(*int32)(unsafe.Add(a, uint32(g+152+n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	p = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, O, o*P, o, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(T) < uint32(L-1) {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(V, q)
	if r != 0 {
		goto i
	}
	s = q
j:
	c = s
k:
	if c <= 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = 1
	d = W << (uint(t) % 32)
	i = l1 + n
	u = 0
	if c != t {
		goto l
	}
	A = u
m:
	if d == 0 {
		goto b
	}
	B = A << 2
	ad = *(*int32)(unsafe.Add(a, uint32(p+B)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+B)))
	base.MemoryCopy(m, ad, af, d)
b:
	C = h + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C < ag {
		b = b + 84
		h = C
		goto g
	}
	goto e
a:
	return 0
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = U
	goto k
i:
	s = r
	goto j
l:
	e = 0
	v = u
n:
	w = e + p
	x = 0
	y = base.B2i32(d == x)
	if y == x {
		goto o
	}
p:
	if y == 0 {
		goto q
	}
r:
	j = v + 2
	if c&2147483646 != j {
		e = e + 8
		v = j
		goto n
	}
	if c&1 == 0 {
		goto b
	}
	A = j
	goto m
o:
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+e)))
	base.MemoryCopy(m, X, Z, d)
	goto p
q:
	z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(w+z)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+e+z)))
	base.MemoryCopy(m, aa, ac, d)
	goto r
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	k = l0 + 248
	E = 0
s:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = ai << 2
	aj = *(*int32)(unsafe.Add(a, uint32(D+152+G)))
	H = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+28))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aj, H*ak, H, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+G))) = an
	I = E + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if I < ap {
		k = k + 4
		E = I
		goto s
	}
	goto c
	goto c
}
func Fn22336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, D, b, E, c, h, i, j, k, F, G, l, H, I, d int32
	var n, o, f, g, p, J, K, L, q, N, O, P, r, s, Q, R int32
	var t, S, u, v, w, x, T, U, y, V, z, A, B, W, X, Y int32
	e = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < e {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14993
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if I <= 0 {
		goto b
	}
	d = 248
	n = e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+24))
	g = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 4 <= uint32(g) {
		goto f
	}
g:
	if 4 <= uint32(f) {
		goto h
	}
i:
	r = b + 84 + g<<2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto j
	}
	u = s
k:
	v = 0
	base.MemoryFill(m, u, v, int32(1028))
	w = b + 100 + f<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == v {
		goto l
	}
	z = x
m:
	A = 0
	base.MemoryFill(m, z, A, int32(1028))
	*(*int32)(unsafe.Add(a, uint32(d+b-220))) = A
	B = n + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if B < W {
		d = d + 4
		n = B
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	Y = m.G0
	m.G0 = Y + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14991
	E = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if E <= 0 {
		goto b
	}
	c = 248
	h = e
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn22334(m, l0, 1, k, b+52+k<<2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn22334(m, l0, 0, j, b+68+j<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+b-220))) = 0
	l = h + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if l < H {
		c = c + 4
		h = l
		goto n
	}
	goto b
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 50
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 50
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.T0[O].(func(*base.Module, int32))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = t
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	y = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	z = y
	goto m
}
func Fn22571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, H, I, J, K, n, o, L, N, O, P, Q, R, S, T, b int32
	var d, U, c, V, p, W, X, Y, Z, aa, ab, ac, ad, q, r, s int32
	var e, t, u, ae, af, ag, ah, ai, f, g, h, v, i, aj, ak, al int32
	var j, k, w, am, x, y, z, an, A, B, C, D, ao, ap, E, aq int32
	var F, G, ar int32
	l = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < l {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o <= n {
		goto f
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	G = 0
h:
	ar = m.G0
	m.G0 = ar + 32
	return G
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < S {
		goto i
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	E = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(E) < uint32(aq) {
		goto k
	}
	F = 4
l:
	G = F
	goto h
f:
	if n != o {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(N) < uint32(L) {
		goto c
	}
	goto g
a:
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = T
	d = l
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if U == 0 {
		goto b
	}
	c = d << 2
	V = *(*int32)(unsafe.Add(a, uint32(K+96+c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, V, p*W, p, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(ab) < uint32(J-1) {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(ad, q)
	if r != 0 {
		goto o
	}
	s = q
p:
	e = s
q:
	if e <= 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	u = t + c
	ae = *(*int32)(unsafe.Add(a, uint32(u)+24))
	af = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if uint32(af) < uint32(ae) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+c)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	f = ai
	g = 0
	h = t
r:
	v = c + h
	i = *(*int32)(unsafe.Add(a, uint32(v)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if uint32(aj) < uint32(i) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	j = al + i<<7
	k = 0
	w = i
t:
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b, j, f, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = w + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	an = *(*int32)(unsafe.Add(a, uint32(z+c)+64))
	if uint32(y) <= uint32(an) {
		j = j + 128
		k = x + k
		w = y
		goto t
	}
	A = z
	B = x
u:
	C = g + 1
	if C != e {
		f = f + B<<2
		g = C
		h = A
		goto r
	}
b:
	D = d + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D < ao {
		b = b + 84
		d = D
		goto m
	}
	goto j
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ac
	goto q
o:
	s = r
	goto p
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = h
	B = ak
	goto u
k:
	F = 3
	goto l
}
func Fn22576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, H, I, J, K, n, o, L, N, O, P, Q, R, S, T, b int32
	var d, U, c, V, p, W, X, Y, Z, aa, ab, ac, ad, q, r, s int32
	var e, t, u, ae, af, ag, ah, ai, f, g, h, v, i, aj, ak, al int32
	var j, k, w, am, x, y, z, an, A, B, C, D, ao, ap, E, aq int32
	var F, G, ar int32
	l = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < l {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o <= n {
		goto f
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	G = 0
h:
	ar = m.G0
	m.G0 = ar + 32
	return G
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < S {
		goto i
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	E = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(E) < uint32(aq) {
		goto k
	}
	F = 4
l:
	G = F
	goto h
f:
	if n != o {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(N) < uint32(L) {
		goto c
	}
	goto g
a:
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = T
	d = l
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if U == 0 {
		goto b
	}
	c = d << 2
	V = *(*int32)(unsafe.Add(a, uint32(K+96+c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, V, p*W, p, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(ab) < uint32(J-1) {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(ad, q)
	if r != 0 {
		goto o
	}
	s = q
p:
	e = s
q:
	if e <= 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	u = t + c
	ae = *(*int32)(unsafe.Add(a, uint32(u)+24))
	af = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if uint32(af) < uint32(ae) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	f = ai
	g = 0
	h = t
r:
	v = c + h
	i = *(*int32)(unsafe.Add(a, uint32(v)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if uint32(aj) < uint32(i) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	j = al + i<<7
	k = 0
	w = i
t:
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b, j, f, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = w + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	an = *(*int32)(unsafe.Add(a, uint32(z+c)+64))
	if uint32(y) <= uint32(an) {
		j = j + 128
		k = x + k
		w = y
		goto t
	}
	A = z
	B = x
u:
	C = g + 1
	if C != e {
		f = f + B<<2
		g = C
		h = A
		goto r
	}
b:
	D = d + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D < ao {
		b = b + 84
		d = D
		goto m
	}
	goto j
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ac
	goto q
o:
	s = r
	goto p
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = h
	B = ak
	goto u
k:
	F = 3
	goto l
}
func Fn22890(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) float64 {
	a := m.M
	var h, i, j, k, l, n, o, b, f, p, g, q, r, s, t, u float64
	var v, c, w, x, d, y, e, z float64
	var A, B, C, D, E, F, G, H, I int32
	if l4 != 0 {
		goto b
	}
	h = float64(-6.283185307179586)
c:
	i = base.F64_mul(l3, float64(8.64e+07))
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = m.T0[B].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = base.F64_sub(l2, j)
	l = float64(6.283185307179586)
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = base.F64_div(base.F64_mul(i, base.F64_add(h, base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(k, l)), float64(-6.283185307179586)), k))), l)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(n, base.F64_ceil(o))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(D)
	b = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = b
	f = o
	p = j
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = m.T0[F].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = float64(3.141592653589793)
	r = base.F64_add(base.F64_sub(g, p), q)
	s = float64(6.283185307179586)
	t = float64(-6.283185307179586)
	u = float64(-3.141592653589793)
	v = base.F64_add(base.F64_sub(l2, g), q)
	c = base.F64_mul(base.F64_abs(base.F64_div(f, base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(r, s)), t), r), u))), base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(v, s)), t), v), u))
	if base.F64_gt(base.F64_abs(c), base.F64_abs(f)) != 0 {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(y, base.F64_ceil(c))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(I)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = e
	if base.F64_gt(base.F64_abs(c), float64(60000)) != 0 {
		f = c
		p = g
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(l0)))
	return z
b:
	h = float64(0)
	goto c
a:
	return float64(0)
f:
	w = base.F64_ceil(base.F64_mul(i, float64(0.125)))
	if l4 != 0 {
		goto g
	}
	x = base.F64_neg(w)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(n, x)
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(H)
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = d
	goto d
g:
	x = w
	goto h
}
func Fn23053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, c, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, f, H, I, d, g, h, e, J, i, j, k, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, l, n, o, X, Y, Z int32
	var aa, ab, ac, ad, ae, b, af int32
	var ag float64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto e
	}
f:
	b = -1
a:
	af = m.G0
	m.G0 = af + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto g
	}
	switch l1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4, 5:
		goto l
	case 6:
		goto m
	case 7, 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12, 20:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	case 18:
		goto x
	case 19:
		goto y
	case 21:
		goto z
	case 22:
		goto A
	case 23:
		goto B
	default:
	}
	switch l1 - 4096 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	b = -1
	goto a
C:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	b = ae
	goto a
G:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+740)))
	b = ad
	goto a
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	b = ac
	goto a
A:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = ab
	goto a
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Z != 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b = aa
	goto a
E:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	b = Y
	goto a
D:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+456)))
	b = X
	goto a
u:
	l = *(*int32)(unsafe.Add(a, uint32(c)+736))
	n = 0
	if n < l {
		goto I
	}
	o = n
J:
	b = o
	goto a
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+224))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	b = V
	goto a
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+208))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	b = R
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+136))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j = 0
	if j < i {
		goto K
	}
	k = j
L:
	b = k
	goto a
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b = J
	goto a
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto M
	}
	d = f + 8
N:
	g = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if g != 1 {
		e = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if h == 0 {
		e = 1
		goto c
	}
	ag = Fn27848(m, float64(10), base.F64_convert_i32_s(h))
	a = m.M
	e = base.I32_trunc_sat_f64_s(ag)
c:
	b = e
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)+3488))
	b = G
	goto a
x:
	F = *(*int32)(unsafe.Add(a, uint32(c)+3468))
	b = F
	goto a
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if D != -1 {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b = base.B2i32(E != -1)
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = C
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = B
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = A
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = z
	goto a
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	b = y
	goto a
i:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+76)))
	b = x
	goto a
h:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+96)))
	b = w
	goto a
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+100))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto a
	}
b:
	return 0
O:
	b = 1
	goto a
M:
	H = Fn23578(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	d = H
	goto N
K:
	k = i
	goto L
I:
	o = l
	goto J
H:
	b = 0
	goto a
}
func Fn24299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, h, B, C, ah, ai, o, aj, d, p, e, f, q, r, D int32
	var ak, al, E, F, G, am, an, b, ao, H, I, ap, aq, x, J, K int32
	var g, L, y, i, s, j, t, N, O, ar, as, P, at, au, c, av int32
	var Q, R, aw, ax, z, S, T, A, U, V, ay, u, W, X, v, Y int32
	var Z, aa, w, ab, ac, ad, ae, af, k int32
	var ag int64
	l = 0
	n = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == l {
		k = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B&12 != 0 {
		goto f
	}
	o = 3071
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aj != 0 {
		goto h
	}
	V = 1
i:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = 0
j:
	W = l2 + u
	X = u + (h + ay<<1)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(o) < uint32(v) {
		goto k
	}
	Y = 0
l:
	if 4095 < uint32(v) {
		goto m
	}
	Z = Y
n:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(Z)
	aa = 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(X+aa))))
	if uint32(o) < uint32(w) {
		goto o
	}
	ab = 0
p:
	if 4095 < uint32(w) {
		goto q
	}
	ac = ab
r:
	*(*uint16)(unsafe.Add(a, uint32(W+aa))) = uint16(ac)
	ad = u + 4
	if ad != 768 {
		u = ad
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = 0
	if V&base.B2i32(ae&2 == af) == af {
		goto s
	}
t:
	k = ae | o<<16
a:
	return k
f:
	C = int32(uint32(B)>>4)&7 + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(ah) <= uint32(C) {
		k = n
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h+C<<1))))
	o = ai
	goto g
h:
	d = 4096
	p = 0
	e = l
	f = l
	q = l
u:
	r = 0
	if d < r {
		b = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d < D {
		goto v
	}
	if d&2147483640 != 4096 {
		b = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = 1
	F = al + D<<(uint(E)%32) + d<<(uint(E)%32) + -8192
w:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if G == 0 {
		b = r
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+G<<1))))
	b = an << 16
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>24)))))
	I = 0
	if base.B2i32(2 <= uint32(b))&base.B2i32(H == I) == I {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(b) < uint32(ap) {
		goto y
	}
	K = b
z:
	g = K
A:
	if d == 4100 {
		goto B
	}
	if g == 0 {
		i = p
		s = e
		j = f
		t = q
		goto c
	}
	if uint32(g) < uint32(e) {
		k = n
		goto a
	}
	if p == 0 {
		y = f
		goto d
	}
	if f != 0 {
		y = f
		goto d
	}
	if e == q {
		goto C
	}
	L = 0
D:
	y = L
d:
	i = p
	s = g
	j = y
	t = q
c:
	N = d + 1
	if N != 4104 {
		d = N
		p = i
		e = s
		f = j
		q = t
		goto u
	}
	O = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 25 < ar {
		goto E
	}
	c = O
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>24)))))
	R = 0
	if base.B2i32(2 <= uint32(c))&base.B2i32(Q == R) == R {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(c) < uint32(aw) {
		goto G
	}
	T = c
H:
	A = T
I:
	if uint32(A) < uint32(s) {
		k = n
		goto a
	}
	if j != 0 {
		goto J
	}
	U = A
K:
	V = base.B2i32(uint32(i) < uint32(U)) & base.B2i32(uint32(t) < uint32(i))
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = ak + d<<1
	goto w
x:
	g = b&16777215 | H<<24
	goto A
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = aq
L:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(J) <= uint32(b|65535) {
		x = x + 4
		goto L
	}
	K = J<<24 + b
	goto z
B:
	i = g
	s = e
	j = f
	t = e
	goto c
C:
	L = g
	goto D
M:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(as+50))))
	if P == 0 {
		c = O
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at+P<<1))))
	c = au << 16
	goto e
E:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	goto M
F:
	A = c&16777215 | Q<<24
	goto I
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = ax
N:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(S) <= uint32(c|65535) {
		z = z + 4
		goto N
	}
	T = S<<24 + c
	goto H
J:
	U = j
	goto K
k:
	Y = v & 4088
	goto l
m:
	Z = v & 64512
	goto n
o:
	ab = w & 4088
	goto p
q:
	ac = w & 64512
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l2+112))) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l2+104))) = ag
	*(*int64)(unsafe.Add(a, uint32(l2+96))) = ag
	goto t
}
func Fn24433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, N, b, O, P, f, Q, t, l, R, u, v, S, g, d, n int32
	var h, T, U, w, i, V, W, e, o, X, Y, Z, x, y, z, A int32
	var aa, ab, j, k, B, ac, ad, p, C, D, E, q, F, G, H, ae int32
	var af, ag, ah, ai, aj, ak, al int32
	var I, J int64
	var c, K, r, L float64
	_, _, _, _, _, _ = X, aa, ac, ae, ai, ak
	s = 0
	N = m.G0
	b = N - 304
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if O == s {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = Fn26643(m, b+240, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	I = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	t = 23988876
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t
	l = Fn23174(m, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto f
	}
	g = v
	d = s
	n = u + 4
	h = -1
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+121)))
	if T == 0 {
		j = d
		k = h
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+122)))
	if U == 0 {
		j = d
		k = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 23988876
	w = 0
	i = Fn23174(m, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn24109(m, g, f, b+108, float64(1.7592186044416e+13), w, w, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d < e {
		goto h
	}
	z = d
	A = h
i:
	aa = Fn23181(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = z
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		g = B
		d = j
		n = n + 4
		h = k
		goto g
	}
	p = j
	C = k
j:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = p + D
	if 0 < p {
		H = -1
		goto k
	}
	E = D
	q = C
l:
	F = 0
	if F < q {
		goto m
	}
	G = F
n:
	H = G + E
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = H
	ae = Fn23178(m, l2, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ag != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto b
	}
	J = base.I64_reinterpret_f64(c)
	if 9218868437227405312 < uint64(J&9223372036854775807) {
		r = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	K = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(c), K) != 0 {
		r = K
		goto d
	}
	if J < 0 {
		goto o
	}
	r = base.F64_floor(c)
d:
	L = r
p:
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_ge(c, float64(-2.147483648e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, L) != 0 {
		goto b
	}
	Fn23188(m, l2, base.I32_trunc_sat_f64_s(c))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ai = Fn23181(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26647(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
q:
	m.G0 = b + 304
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	goto q
a:
	return
f:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E = S
	q = -1
	goto l
r:
	ac = Fn23181(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = e
	C = o
	goto j
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	X = Fn23178(m, l, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if x < 0 {
		goto s
	}
	y = x >> 5
t:
	if e == y {
		goto r
	}
	z = e
	A = o
	goto i
s:
	y = Z
	goto t
m:
	G = q
	goto n
o:
	L = base.F64_ceil(c)
	goto p
}
func Fn24537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, e, j, k, c, f, l, n, g, r, s, o, t, u int32
	var v, h, d, w, x, y, i, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _ = u, B
	p = m.G0
	b = p - 496
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q <= 0 {
		goto c
	}
d:
	m.G0 = b + 496
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 23934144
	k = 0
	if k <= l2 {
		goto e
	}
	c = k
f:
	f = 1
	l = int32(uint32(j)>>(uint(f)%32)) & f
	if j&f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23942832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+420)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 24307284
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+480)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = x
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn24494(m, b+8, z, e, l3, i, b+492, i, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn25056(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E&-4096 == 61440 {
		goto i
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, l3, 23934389, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
e:
	c = l1 + l2<<1
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23942760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)+44))
	o = 1
	Fn24494(m, b+8, s, e, l3, o, b+492, o, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn24171(m, b+8)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto h
	}
a:
	return
i:
	Fn24538(m, l0, l1, c, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24664(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, b, aQ, cE, Q, aR, aS, cF, aT, aU, aV, aW, aX, e, aY, cG int32
	var R, y, S, aZ, h, cH, a0, cI, T, U, a1, a2, V, a3, W, a4 int32
	var a5, a6, a7, a8, i, X, cJ, a9, z, A, ba, cK, Y, B, Z, bb int32
	var bc, bd, j, cL, be, cM, aa, ab, bf, bg, ac, bh, ad, bi, bj, bk int32
	var bl, bm, k, bn, f, bo, cN, ae, C, af, bp, l, cO, bq, cP, ag int32
	var ah, br, bs, ai, bt, aj, bu, bv, bw, bx, by, n, ak, cQ, bz, D int32
	var E, bA, cR, al, F, am, bB, bC, bD, o, cS, bE, cT, an, ao, bF int32
	var bG, ap, bH, aq, bI, bJ, bK, bL, bM, p, ar, cU, bN, G, H, bO int32
	var cV, as, I, at, bP, bQ, bR, q, cW, bS, cX, au, av, bT, bU, aw int32
	var bV, ax, bW, bX, bY, bZ, b0, r, d, b1, b2, cY, ay, J, az, b3 int32
	var s, cZ, b4, c0, aA, aB, b5, b6, aC, b7, aD, b8, b9, ca, cb, cc int32
	var t, K, c1, cd, L, N, ce, c2, aE, O, aF, cf, cg, ch, u, c3 int32
	var ci, c4, aG, aH, cj, ck, aI, cl, aJ, cm, cn, co, cp, cq, v, cr int32
	var g, cs, c5, aK, P, aL, ct, w, c6, cu, c7, aM, aN, cv, cw, aO int32
	var cx, aP, cy, cz, cA, cB, cC, x, c int32
	cD = m.G0
	b = cD - 32
	m.G0 = b
	aQ = 5
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto k
	}
	aR = Q >> (uint(aQ) % 32)
l:
	switch aR - 1 {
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
	default:
	}
b:
	c = -1
a:
	m.G0 = b + 32
	return c
q:
	cr = 0
	g = 5
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if cs&1 != 0 {
		x = 255
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = base.I32_extend16_s(cs)
	if aK < 0 {
		goto r
	}
	P = aK >> 5
s:
	if cr < P {
		goto t
	}
	aL = P
u:
	ct = P - aL
	if g < ct {
		goto v
	}
	w = ct
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cu = 23938168
	c7 = base.B2i32(w < g)
	aM = base.B2i32(g < w) - c7
	if w < g {
		goto x
	}
	aN = g
y:
	if aN <= 0 {
		x = aM
		goto c
	}
	if aK&2 != 0 {
		goto z
	}
	cv = c6
A:
	cw = aL<<1 + cv
	if cw == cu {
		x = aM
		goto c
	}
	aO = cw
	cx = aN + 1
	aP = cu
B:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if cy == cz {
		goto C
	}
	x = int32(uint32(cy-cz)>>15) | 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23938168
	if base.I32_extend8_s(x) == 0 {
		c = aQ
		goto a
	}
	goto b
p:
	d = 4
	b1 = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b2&1 != 0 {
		t = 255
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = base.I32_extend16_s(b2)
	if ay < 0 {
		goto D
	}
	J = ay >> 5
E:
	if b1 < J {
		goto F
	}
	az = J
G:
	b3 = J - az
	if d < b3 {
		goto H
	}
	s = b3
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = 23938148
	c0 = base.B2i32(s < d)
	aA = base.B2i32(d < s) - c0
	if s < d {
		goto J
	}
	aB = d
K:
	if aB <= 0 {
		t = aA
		goto d
	}
	if ay&2 != 0 {
		goto L
	}
	b5 = cZ
M:
	b6 = az<<1 + b5
	if b6 == b4 {
		t = aA
		goto d
	}
	aC = b6
	b7 = aB + 1
	aD = b4
N:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if b8 == b9 {
		goto O
	}
	t = int32(uint32(b8-b9)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23938148
	if base.I32_extend8_s(t) == 0 {
		c = d
		goto a
	}
	K = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if cd < K {
		goto P
	}
	L = cd >> 5
Q:
	N = 4
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ce&1 != 0 {
		v = 255
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = base.I32_extend16_s(ce)
	if aE < 0 {
		goto R
	}
	O = aE >> 5
S:
	if K < O {
		goto T
	}
	aF = O
U:
	cf = O - aF
	if L < cf {
		goto V
	}
	cg = cf
W:
	ch = 0
	if ch <= L {
		goto X
	}
	u = ch
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ci = 23938158
	c4 = base.B2i32(u < N)
	aG = base.B2i32(N < u) - c4
	if u < N {
		goto Z
	}
	aH = N
aa:
	if aH <= 0 {
		v = aG
		goto e
	}
	if aE&2 != 0 {
		goto ab
	}
	cj = c3
ac:
	ck = aF<<1 + cj
	if ck == ci {
		v = aG
		goto e
	}
	aI = ck
	cl = aH + 1
	aJ = ci
ad:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if cm == cn {
		goto ae
	}
	v = int32(uint32(cm-cn)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23938158
	if base.I32_extend8_s(v) != 0 {
		goto b
	}
	c = K
	goto a
o:
	bn = 0
	f = 3
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bo&1 != 0 {
		n = 255
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = base.I32_extend16_s(bo)
	if ae < 0 {
		goto af
	}
	C = ae >> 5
ag:
	if bn < C {
		goto ah
	}
	af = C
ai:
	bp = C - af
	if f < bp {
		goto aj
	}
	l = bp
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = 23938124
	cP = base.B2i32(l < f)
	ag = base.B2i32(f < l) - cP
	if l < f {
		goto al
	}
	ah = f
am:
	if ah <= 0 {
		n = ag
		goto f
	}
	if ae&2 != 0 {
		goto an
	}
	br = cO
ao:
	bs = af<<1 + br
	if bs == bq {
		n = ag
		goto f
	}
	ai = bs
	bt = ah + 1
	aj = bq
ap:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bu == bv {
		goto aq
	}
	n = int32(uint32(bu-bv)>>15) | 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23938124
	if base.I32_extend8_s(n) == 0 {
		goto ar
	}
	ak = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bz < ak {
		goto as
	}
	D = bz >> 5
at:
	E = 3
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bA&1 != 0 {
		p = 255
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = base.I32_extend16_s(bA)
	if al < 0 {
		goto au
	}
	F = al >> 5
av:
	if ak < F {
		goto aw
	}
	am = F
ax:
	bB = F - am
	if D < bB {
		goto ay
	}
	bC = bB
az:
	bD = 0
	if bD <= D {
		goto aA
	}
	o = bD
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = 23938132
	cT = base.B2i32(o < E)
	an = base.B2i32(E < o) - cT
	if o < E {
		goto aC
	}
	ao = E
aD:
	if ao <= 0 {
		p = an
		goto g
	}
	if al&2 != 0 {
		goto aE
	}
	bF = cS
aF:
	bG = am<<1 + bF
	if bG == bE {
		p = an
		goto g
	}
	ap = bG
	bH = ao + 1
	aq = bE
aG:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if bI == bJ {
		goto aH
	}
	p = int32(uint32(bI-bJ)>>15) | 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23938132
	if base.I32_extend8_s(p) == 0 {
		goto aI
	}
	ar = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bN < ar {
		goto aJ
	}
	G = bN >> 5
aK:
	H = 3
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bO&1 != 0 {
		r = 255
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = base.I32_extend16_s(bO)
	if as < 0 {
		goto aL
	}
	I = as >> 5
aM:
	if ar < I {
		goto aN
	}
	at = I
aO:
	bP = I - at
	if G < bP {
		goto aP
	}
	bQ = bP
aQ:
	bR = 0
	if bR <= G {
		goto aR
	}
	q = bR
aS:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = 23938140
	cX = base.B2i32(q < H)
	au = base.B2i32(H < q) - cX
	if q < H {
		goto aT
	}
	av = H
aU:
	if av <= 0 {
		r = au
		goto h
	}
	if as&2 != 0 {
		goto aV
	}
	bT = cW
aW:
	bU = at<<1 + bT
	if bU == bS {
		r = au
		goto h
	}
	aw = bU
	bV = av + 1
	ax = bS
aX:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if bW == bX {
		goto aY
	}
	r = int32(uint32(bW-bX)>>15) | 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23938140
	if base.I32_extend8_s(r) != 0 {
		goto b
	}
	c = 3
	goto a
n:
	aX = 0
	e = 2
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if aY&1 != 0 {
		i = 255
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = base.I32_extend16_s(aY)
	if R < 0 {
		goto aZ
	}
	y = R >> 5
a0:
	if aX < y {
		goto a1
	}
	S = y
a2:
	aZ = y - S
	if e < aZ {
		goto a3
	}
	h = aZ
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = 23938112
	cI = base.B2i32(h < e)
	T = base.B2i32(e < h) - cI
	if h < e {
		goto a5
	}
	U = e
a6:
	if U <= 0 {
		i = T
		goto i
	}
	if R&2 != 0 {
		goto a7
	}
	a1 = cH
a8:
	a2 = S<<1 + a1
	if a2 == a0 {
		i = T
		goto i
	}
	V = a2
	a3 = U + 1
	W = a0
a9:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if a4 == a5 {
		goto ba
	}
	i = int32(uint32(a4-a5)>>15) | 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23938112
	if base.I32_extend8_s(i) == 0 {
		goto bb
	}
	X = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if a9 < X {
		goto bc
	}
	z = a9 >> 5
bd:
	A = 2
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ba&1 != 0 {
		k = 255
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = base.I32_extend16_s(ba)
	if Y < 0 {
		goto be
	}
	B = Y >> 5
bf:
	if X < B {
		goto bg
	}
	Z = B
bh:
	bb = B - Z
	if z < bb {
		goto bi
	}
	bc = bb
bj:
	bd = 0
	if bd <= z {
		goto bk
	}
	j = bd
bl:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = 23938118
	cM = base.B2i32(j < A)
	aa = base.B2i32(A < j) - cM
	if j < A {
		goto bm
	}
	ab = A
bn:
	if ab <= 0 {
		k = aa
		goto j
	}
	if Y&2 != 0 {
		goto bo
	}
	bf = cL
bp:
	bg = Z<<1 + bf
	if bg == be {
		k = aa
		goto j
	}
	ac = bg
	bh = ab + 1
	ad = be
bq:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bi == bj {
		goto br
	}
	k = int32(uint32(bi-bj)>>15) | 1
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938118
	if base.I32_extend8_s(k) != 0 {
		goto b
	}
	c = 7
	goto a
m:
	aS = 6
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q&2 != 0 {
		goto bs
	}
	aT = cF
bt:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if aU == 49 {
		goto bu
	}
	aV = -1
bv:
	if aU == 48 {
		goto bw
	}
	aW = aV
bx:
	c = aW
	goto a
k:
	aR = cE
	goto l
bs:
	aT = l0 + aS
	goto bt
bu:
	aV = 7
	goto bv
bw:
	aW = aS
	goto bx
aZ:
	y = cG
	goto a0
a1:
	S = aX
	goto a2
a3:
	h = e
	goto a4
a5:
	U = h
	goto a6
a7:
	a1 = l0 + 6
	goto a8
ba:
	a6 = 2
	a7 = 1
	a8 = a3 - a7
	if a7 < a8 {
		V = V + a6
		a3 = a8
		W = W + a6
		goto a9
	}
	i = T
	goto i
bb:
	c = 6
	goto a
bc:
	z = cJ
	goto bd
be:
	B = cK
	goto bf
bg:
	Z = X
	goto bh
bi:
	bc = z
	goto bj
bk:
	j = bc
	goto bl
bm:
	ab = j
	goto bn
bo:
	bf = l0 + 6
	goto bp
br:
	bk = 2
	bl = 1
	bm = bh - bl
	if bl < bm {
		ac = ac + bk
		bh = bm
		ad = ad + bk
		goto bq
	}
	k = aa
	goto j
af:
	C = cN
	goto ag
ah:
	af = bn
	goto ai
aj:
	l = f
	goto ak
al:
	ah = l
	goto am
an:
	br = l0 + 6
	goto ao
aq:
	bw = 2
	bx = 1
	by = bt - bx
	if bx < by {
		ai = ai + bw
		bt = by
		aj = aj + bw
		goto ap
	}
	n = ag
	goto f
ar:
	c = 1
	goto a
as:
	D = cQ
	goto at
au:
	F = cR
	goto av
aw:
	am = ak
	goto ax
ay:
	bC = D
	goto az
aA:
	o = bC
	goto aB
aC:
	ao = o
	goto aD
aE:
	bF = l0 + 6
	goto aF
aH:
	bK = 2
	bL = 1
	bM = bH - bL
	if bL < bM {
		ap = ap + bK
		bH = bM
		aq = aq + bK
		goto aG
	}
	p = an
	goto g
aI:
	c = 2
	goto a
aJ:
	G = cU
	goto aK
aL:
	I = cV
	goto aM
aN:
	at = ar
	goto aO
aP:
	bQ = G
	goto aQ
aR:
	q = bQ
	goto aS
aT:
	av = q
	goto aU
aV:
	bT = l0 + 6
	goto aW
aY:
	bY = 2
	bZ = 1
	b0 = bV - bZ
	if bZ < b0 {
		aw = aw + bY
		bV = b0
		ax = ax + bY
		goto aX
	}
	r = au
	goto h
D:
	J = cY
	goto E
F:
	az = b1
	goto G
H:
	s = d
	goto I
J:
	aB = s
	goto K
L:
	b5 = l0 + 6
	goto M
O:
	ca = 2
	cb = 1
	cc = b7 - cb
	if cb < cc {
		aC = aC + ca
		b7 = cc
		aD = aD + ca
		goto N
	}
	t = aA
	goto d
P:
	L = c1
	goto Q
R:
	O = c2
	goto S
T:
	aF = K
	goto U
V:
	cg = L
	goto W
X:
	u = cg
	goto Y
Z:
	aH = u
	goto aa
ab:
	cj = l0 + 6
	goto ac
ae:
	co = 2
	cp = 1
	cq = cl - cp
	if cp < cq {
		aI = aI + co
		cl = cq
		aJ = aJ + co
		goto ad
	}
	v = aG
	goto e
r:
	P = c5
	goto s
t:
	aL = cr
	goto u
v:
	w = g
	goto w
x:
	aN = w
	goto y
z:
	cv = l0 + 6
	goto A
C:
	cA = 2
	cB = 1
	cC = cx - cB
	if cB < cC {
		aO = aO + cA
		cx = cC
		aP = aP + cA
		goto B
	}
	x = aM
	goto c
}
func Fn24729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bm, b, bn, bo, bp, aw, k, l, E, n, bq, F, br, o, ax, ay int32
	var G, az, aA, aB, aC, aD, aE, c, H, bs, e, bt, aF, I, p, J int32
	var aG, aH, aI, K, aJ, L, N, bu, bv, O, bw, aK, q, r, P, aL int32
	var aM, s, bx, Q, by, t, aN, aO, R, f, aP, aQ, aR, u, aS, S int32
	var aT, bz, v, aU, g, T, bA, w, aV, bB, U, V, bC, bD, d, aW int32
	var x, bE, bF, W, X, bG, h, bH, aX, Y, y, Z, aY, aZ, a0, aa int32
	var a1, ab, ac, bI, bJ, bK, bL, bM, bN, ad, bO, i, bP, a2, ae, z int32
	var af, a3, a4, a5, ag, a6, ah, ai, bQ, bR, aj, bS, a7, A, B, ak int32
	var a8, bT, al, am, bU, C, a9, ba, an, bb, bc, bd, be, bf, bg, ao int32
	var bV, bW, ap, aq, bX, j, bY, bh, ar, D, as, bi, bj, bk, at, bl int32
	var au, av, bZ, b0, b1, b2, b3, b4 int32
	_, _, _, _, _, _, _, _, _, _ = bu, bE, bI, bK, bM, bQ, bV, bZ, b1, b3
	bm = m.G0
	b = bm - 80
	m.G0 = b
	Fn26629(m, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bo {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aw < 0 {
		goto l
	}
	k = aw >> 5
m:
	l = k & (k >> 31)
	E = k - l
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n&1 != 0 {
		c = -1
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto o
	}
	F = bq
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 0 {
		goto q
	}
	o = n >> 5
r:
	if l < o {
		goto s
	}
	ax = o
t:
	ay = 0
	if ay <= l {
		goto u
	}
	G = ay
v:
	az = o - G
	if E < az {
		goto w
	}
	aA = az
x:
	aB = 0
	if aB <= E {
		goto y
	}
	aC = aB
z:
	aD = Fn26890(m, F+G<<1, aC, 23939138, 2)
	a = m.M
	if aD != 0 {
		goto A
	}
	aE = -1
B:
	c = aE
n:
	if c < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4718664
	H = 0
	bs = m.G0
	e = bs - 16
	m.G0 = e
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	I = base.I32_extend16_s(aF)
	if I < H {
		goto D
	}
	p = I >> 5
E:
	if H < p {
		goto F
	}
	J = p
G:
	if aF&17 == 0 {
		goto H
	}
I:
	L = -2
	N = l0 + 6
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N + J<<1
	bu = Fn26636(m, b+12, 0, e+12, L)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bv
	m.G0 = e + 16
	O = b + 12
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if aK < 0 {
		goto J
	}
	q = aK >> 5
K:
	r = q & (q >> 31)
	P = q - r
	aL = -1
	aM = b + 76
	if aM == 0 {
		x = aL
		goto g
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if s&1 != 0 {
		x = aL
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if s&2 != 0 {
		goto L
	}
	Q = bx
M:
	by = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if s < 0 {
		goto N
	}
	t = s >> 5
O:
	if r < t {
		goto P
	}
	aN = t
Q:
	aO = 0
	if aO <= r {
		goto R
	}
	R = aO
S:
	f = Q + R<<1
	aP = t - R
	if P < aP {
		goto T
	}
	aQ = aP
U:
	aR = 0
	if aR <= P {
		goto V
	}
	u = aR
W:
	if aM == 0 {
		goto X
	}
	if f == 0 {
		goto Y
	}
	if u < -1 {
		goto Z
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b+78))))
	if u < 0 {
		goto aa
	}
	v = u
ab:
	if v < 2 {
		goto ac
	}
	if v == 1 {
		goto ad
	}
	aU = f + v<<1
	g = aU
ae:
	T = g - 2
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if bA != aS {
		goto d
	}
	w = 0
af:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(g+w-4))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(w+(b+80-4)))))
	if aV != bB {
		goto d
	}
	U = w - 2
	if -2 != U {
		w = U
		goto af
	}
	V = g + U - 2
	if f == V {
		goto h
	}
	if aV&64512 != 56320 {
		goto h
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if bC&64512 == 55296 {
		goto d
	}
h:
	if g == aU {
		goto e
	}
	if aS&64512 != 55296 {
		goto e
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bD&64512 != 56320 {
		goto e
	}
d:
	if T != f+2 {
		g = T
		goto ae
	}
	d = 0
b:
	if d != 0 {
		goto ag
	}
	aW = -1
ah:
	x = aW
g:
	bE = Fn26647(m, b+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 0 <= x {
		goto ai
	}
	ad = 0
	bO = m.G0
	i = bO - 16
	m.G0 = i
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ae = base.I32_extend16_s(a2)
	if ae < ad {
		goto aj
	}
	z = ae >> 5
ak:
	if ad < z {
		goto al
	}
	af = z
am:
	if a2&17 == 0 {
		goto an
	}
ao:
	ah = -2
	ai = l0 + 6
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + af<<1
	bQ = Fn26636(m, b+12, 0, i+12, ah)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bR
	m.G0 = i + 16
	aj = b + 12
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if a7 < 0 {
		goto ap
	}
	A = a7 >> 5
aq:
	B = A & (A >> 31)
	ak = A - B
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if a8&1 != 0 {
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = base.I32_extend16_s(a8)
	if al&2 != 0 {
		goto as
	}
	am = bT
at:
	bU = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if al < 0 {
		goto au
	}
	C = al >> 5
av:
	if B < C {
		goto aw
	}
	a9 = C
ax:
	ba = 0
	if ba <= B {
		goto ay
	}
	an = ba
az:
	bb = C - an
	if ak < bb {
		goto aA
	}
	bc = bb
aB:
	bd = 0
	if bd <= ak {
		goto aC
	}
	be = bd
aD:
	bf = Fn26895(m, am+an<<1, 72, be)
	a = m.M
	if bf != 0 {
		goto aE
	}
	bg = -1
aF:
	ao = bg
aG:
	bV = Fn26647(m, b+12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 0 <= ao {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
c:
	m.G0 = b + 80
	return
a:
	return
l:
	k = bp
	goto m
o:
	F = l0 + 6
	goto p
q:
	o = br
	goto r
s:
	ax = l
	goto t
u:
	G = ax
	goto v
w:
	aA = E
	goto x
y:
	aC = aA
	goto z
A:
	aE = (aD - F) >> 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
D:
	p = bt
	goto E
F:
	J = H
	goto G
H:
	aG = p - J
	if c < aG {
		goto aI
	}
	aH = aG
aJ:
	aI = 0
	if aI <= c {
		goto aK
	}
	K = aI
aL:
	if I&2 != 0 {
		goto aM
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ != 0 {
		L = K
		N = aJ
		goto f
	}
	goto I
aI:
	aH = c
	goto aJ
aK:
	K = aH
	goto aL
aM:
	L = K
	N = l0 + 6
	goto f
J:
	q = bw
	goto K
L:
	Q = b + 18
	goto M
N:
	t = by
	goto O
P:
	aN = r
	goto Q
R:
	R = aN
	goto S
T:
	aQ = P
	goto U
V:
	u = aQ
	goto W
X:
	d = f
	goto b
Y:
	d = 0
	goto b
Z:
	d = 0
	goto b
e:
	d = V
	goto b
aa:
	S = 0
aN:
	aT = S + 2
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f+S))))
	if bz != 0 {
		S = aT
		goto aN
	}
	v = (aT - 2) >> 1
	goto ab
ac:
	d = 0
	goto b
ad:
	d = 0
	goto b
ag:
	aW = (d - Q) >> 1
	goto ah
ai:
	W = 0
	X = x + 2
	bG = m.G0
	h = bG - 16
	m.G0 = h
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	Y = base.I32_extend16_s(aX)
	if Y < W {
		goto aO
	}
	y = Y >> 5
aP:
	if W < y {
		goto aQ
	}
	Z = y
aR:
	if aX&17 == 0 {
		goto aS
	}
aT:
	ab = -2
	ac = l0 + 6
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac + Z<<1
	bI = Fn26636(m, b+12, 0, h+12, ab)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bJ
	m.G0 = h + 16
	bK = Fn26641(m, l1, b+12, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26647(m, b+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
aO:
	y = bH
	goto aP
aQ:
	Z = W
	goto aR
aS:
	aY = y - Z
	if X < aY {
		goto aU
	}
	aZ = aY
aV:
	a0 = 0
	if a0 <= X {
		goto aW
	}
	aa = a0
aX:
	if Y&2 != 0 {
		goto aY
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 != 0 {
		ab = aa
		ac = a1
		goto j
	}
	goto aT
aU:
	aZ = X
	goto aV
aW:
	aa = aZ
	goto aX
aY:
	ab = aa
	ac = l0 + 6
	goto j
aj:
	z = bP
	goto ak
al:
	af = ad
	goto am
an:
	a3 = z - af
	if c < a3 {
		goto aZ
	}
	a4 = a3
a0:
	a5 = 0
	if a5 <= c {
		goto a1
	}
	ag = a5
a2:
	if ae&2 != 0 {
		goto a3
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 != 0 {
		ah = ag
		ai = a6
		goto i
	}
	goto ao
aZ:
	a4 = c
	goto a0
a1:
	ag = a4
	goto a2
a3:
	ah = ag
	ai = l0 + 6
	goto i
ap:
	A = bS
	goto aq
ar:
	ao = -1
	goto aG
as:
	am = b + 18
	goto at
au:
	C = bU
	goto av
aw:
	a9 = B
	goto ax
ay:
	an = a9
	goto az
aA:
	bc = ak
	goto aB
aC:
	be = bc
	goto aD
aE:
	bg = (bf - am) >> 1
	goto aF
aH:
	ap = 0
	aq = ao + 1
	bX = m.G0
	j = bX - 16
	m.G0 = j
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ar = base.I32_extend16_s(bh)
	if ar < ap {
		goto a4
	}
	D = ar >> 5
a5:
	if ap < D {
		goto a6
	}
	as = D
a7:
	if bh&17 == 0 {
		goto a8
	}
a9:
	au = -2
	av = l0 + 6
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av + as<<1
	bZ = Fn26636(m, b+12, 0, j+12, au)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b0
	m.G0 = j + 16
	b1 = Fn26641(m, l1, b+12, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn26647(m, b+12)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto c
a4:
	D = bY
	goto a5
a6:
	as = ap
	goto a7
a8:
	bi = D - as
	if aq < bi {
		goto ba
	}
	bj = bi
bb:
	bk = 0
	if bk <= aq {
		goto bc
	}
	at = bk
bd:
	if ar&2 != 0 {
		goto be
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl != 0 {
		au = at
		av = bl
		goto k
	}
	goto a9
ba:
	bj = aq
	goto bb
bc:
	at = bj
	goto bd
be:
	au = at
	av = l0 + 6
	goto k
}
func Fn25545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, D, c, E, F, G, q, r, l, s, t, H, k, u, v, I int32
	var w, x, J, e, K, f, i, L, n, N, O, P, b, Q, y, d int32
	var R, o, S, z, A, T, p, U, V, W, B, j, X, Y, Z, g int32
	var aa, C int64
	h = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < E {
		g = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch F {
	case 0:
		g = h
		goto a
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	return g
e:
	s = 64
	t = Fn27947(m, l, s)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H == s {
		goto i
	}
	k = 0
j:
	if k == 0 {
		g = h
		goto a
	}
	u = 61
	v = Fn27947(m, l, u)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I == u {
		goto k
	}
	w = 0
l:
	if uint32(k) < uint32(w) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	g = h
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if q != 0 {
		goto n
	}
	r = 9355702
o:
	l = r
	goto e
g:
	l = l0 + 19
	goto e
n:
	r = q
	goto o
i:
	k = t
	goto j
k:
	w = v
	goto l
m:
	x = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	J = Fn27955(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	e = 0
	K = m.G0
	f = K - 32
	m.G0 = f
	i = c + 24
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 33
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L <= e {
		goto p
	}
q:
	m.G0 = f + 32
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < O {
		j = e
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P == 0 {
		j = e
		goto c
	}
	b = Fn25405(m, 120)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if b != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	j = e
c:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if X == 0 {
		g = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn25407(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	g = j
	goto a
p:
	n = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n))) = 23948564
	C = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	Fn26423(m, f+8, n, 0, l1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto q
	}
b:
	return 0
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 23951044
	if d == o {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		goto d
	}
	z = 0
	if z <= d {
		goto s
	}
	A = z
t:
	if A == 0 {
		goto u
	}
	Fn24872(m, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = Fn25405(m, d+1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
f:
	j = b
	goto c
d:
	goto f
s:
	A = y
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto d
v:
	if d != 0 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(V+d))) = uint8(W)
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B != 0 {
		goto x
	}
	goto w
y:
	base.MemoryCopy(m, p, y, d)
	goto z
}
func Fn25614(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, D, b, c, f, E, p, q, F, h, G, r, s, i, j, t int32
	var u, H, I, J, K, L, v, w, N, e, d, O, k, P, x, y int32
	var l, n, z, A, Q, R, S, T, U, o, B, V, g int32
	C = l3
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F <= b {
		goto g
	}
h:
	if 32767 < b {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	v = L
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = w + 1
	*(*float64)(unsafe.Add(a, uint32(v+w<<3))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < N {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O <= e {
		goto k
	}
	o = e
	B = d
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	g = V + o<<4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
f:
	f = Fn25405(m, 80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	return
a:
	return
m:
	p = 8
	base.MemoryFill(m, f+p, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = f + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	v = q
	goto j
g:
	if b <= 0 {
		goto d
	}
	h = Fn25405(m, b<<4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b < s {
		goto n
	}
	i = s
o:
	j = b << 1
	if i < j {
		goto p
	}
	t = j
q:
	u = t << 3
	if u != 0 {
		goto r
	}
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 0 {
		goto t
	}
u:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto h
n:
	i = b
	goto o
p:
	t = i
	goto q
r:
	base.MemoryCopy(m, h, r, u)
	goto s
t:
	Fn25407(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto u
k:
	if e <= 0 {
		goto c
	}
	k = Fn25405(m, e<<5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e < y {
		goto v
	}
	l = y
w:
	n = e << 1
	if l < n {
		goto x
	}
	z = n
y:
	A = z << 4
	if A != 0 {
		goto z
	}
A:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q != 0 {
		goto B
	}
e:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = U
	B = T
	goto l
v:
	l = e
	goto w
x:
	z = l
	goto y
z:
	base.MemoryCopy(m, k, x, A)
	goto A
B:
	Fn25407(m, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, ab, ac, e, ad, D, E, f, k, ae, F, h, af, i, l, ag int32
	var s, t, G, n, H, ah, u, I, J, ai, aj, v, w, K, o, ak int32
	var L, al, am, N, an, x, ao, ap, O, y, z, aq, ar, P, as, A int32
	var p, at, B, j, au, Q, R, b, S, av, g, aw, ax, ay, az, aA int32
	var aB, aC, q, T, U, V, r, W, C, X, aD, Y, c, aE, aF, Z int32
	var aa, aG int32
	d = l2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab <= 1 {
		goto i
	}
j:
	if d != 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = l1&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(ao)
	ap = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ap)
	O = x + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	if uint32(d) < 2 {
		aa = O
		goto e
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG - 2
	return 1
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ad - D
	f = E >> 1
	if f < -1 {
		goto g
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if k&16 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = k & 2
	if F != 0 {
		goto m
	}
	h = ae
n:
	if f == -1 {
		goto o
	}
	if f < h {
		goto p
	}
	G = h
q:
	n = G
r:
	if n <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	H = k | -32
t:
	ah = H & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ah)
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 2
	J = f + I
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if aj&I != 0 {
		goto u
	}
	v = ai << 1
v:
	if v < J {
		goto w
	}
	w = v
x:
	if w <= 256 {
		goto y
	}
	K = w
z:
	o = Fn26651(m, u, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	if o == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + (ac - D)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(L)+12))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if am&2 != 0 {
		goto C
	}
	N = al
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N - f
	goto j
m:
	h = 29
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F != 0 {
		goto E
	}
	i = af
F:
	if h <= 0 {
		t = i
		goto h
	}
	l = i
G:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		t = l
		goto h
	}
	s = l + 2
	if uint32(s) < uint32(i+h<<1) {
		l = s
		goto G
	}
	t = s
h:
	n = (t - i) >> 1
	goto r
E:
	i = e + 6
	goto F
p:
	G = f
	goto q
s:
	H = k&31 | n<<5
	goto t
u:
	v = 58
	goto v
w:
	w = J
	goto x
y:
	K = 256
	goto z
A:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return 0
C:
	N = 29
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	goto f
H:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	z = y - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aq&64512 != 56320 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(ar) {
		goto a
	}
	P = y - 4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if as&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
a:
	A = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) <= uint32(at) {
		r = A
		goto b
	}
	B = p - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	j = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if j&64512 != 56320 {
		b = j
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= uint32(au) {
		b = j
		goto c
	}
	Q = p - 4
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if R&64512 != 55296 {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	b = j + R<<10 - 56613888
c:
	if b&-1024 == 55296 {
		r = A
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if uint32(b) < uint32(av) {
		r = A
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(S)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(b) <= 65535 {
		goto I
	}
	if uint32(b) <= 1114111 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = aC - 1
d:
	T = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aw+q<<(uint(T)%32)))))
	if 64511 < uint32(U) {
		goto K
	}
	V = 0
L:
	r = V
b:
	if uint32(d) < uint32(r&255) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1) < 65536 {
		goto M
	}
	C = 2
N:
	X = C << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W + X
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = W
O:
	c = Y - 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(c+X))) = uint16(aE)
	if aD != c {
		Y = c
		goto O
	}
	if 65535 < l1 {
		goto P
	}
	Z = l1
Q:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	if 1 < uint32(d) {
		goto f
	}
	aa = c + C<<1
	goto e
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(d) < uint32(an) {
		goto H
	}
	goto l
I:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+int32(uint32(b)>>5)&134217726))))
	q = ay + b&63
	goto d
J:
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(az <= b) {
		aB = Fn26316(m, g, b)
		a = m.M
		q = aB
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = aA - 2
	goto d
K:
	V = int32(uint32(U) >> (uint(T) % 32))
	goto L
M:
	C = 1
	goto N
P:
	aF = l1&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(aF)
	Z = int32(uint32(l1)>>10) - 10304
	goto Q
}
func Fn26064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, i, j, r, k, b, s, J, g, K, L, N, l, n, o, t int32
	var d, f, u, v, w, c, O, x, h, y, P, Q, R, p, q, z int32
	var A, B, C, S, D, e, E, T, F, G, H int32
	if l2 != 0 {
		goto e
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	i = I
	j = l1 + 2
f:
	r = i + 1
	if 5 <= i {
		goto g
	}
	u = r
	v = j
h:
	w = u + 1
	c = v
i:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if O == l3 {
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	D = S & 32767
	if uint32(D) < 16384 {
		e = c + 4
		goto b
	}
	if D != 32767 {
		e = c + 6
		goto b
	}
	e = c + 8
b:
	E = w - 1
	if 2 < E {
		w = E
		c = e
		goto i
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if T == l3 {
		goto k
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = G
l:
	return H
e:
	i = l2
	j = l1
	goto f
g:
	k = r
	b = j
m:
	s = int32(uint32(k) >> 1)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l3 < J {
		goto n
	}
	o = k - s
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(t) < 64512 {
		goto o
	}
	if t == 65535 {
		goto p
	}
	d = o
	f = b + 6
a:
	if 5 < d {
		k = d
		b = f
		goto m
	}
	u = d
	v = f
	goto h
n:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(g) < 64512 {
		l = g
		n = b + 4
		goto c
	}
	if g == 65535 {
		goto q
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	l = N | g<<16 + 67108864
	n = b + 6
c:
	d = s
	f = n + l<<1
	goto a
q:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	l = K | L<<16
	n = b + 8
	goto c
o:
	d = o
	f = b + 4
	goto a
p:
	d = o
	f = b + 8
	goto a
j:
	x = c + 2
	h = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if h < 0 {
		goto r
	}
	y = h & 65535
	if uint32(h) < 16384 {
		p = y
		q = c + 4
		goto d
	}
	if h != 32767 {
		goto s
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = Q | R<<16
	q = c + 8
d:
	z = 1
	A = q + p<<(uint(z)%32)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if 64 <= uint32(B) {
		goto t
	}
	C = z
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	return C
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	return 2
s:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = P | y<<16 - 1073741824
	q = c + 6
	goto d
t:
	C = int32(uint32(B)>>15) ^ 3
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(F) < 64 {
		H = 1
		goto l
	}
	return int32(uint32(F)>>15) ^ 3
}
func Fn26218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, N, b, f, g, O, o, P, Q, h, p, q, r, R, s, t int32
	var u, i, j, v, S, k, w, x, y, z, A, c, d, T, B, U int32
	var C, V, D, W, E, X, F, Y, G, Z, H, aa, I, J, ab, ac int32
	var ad, K, l, n, L int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 8 <= N {
		goto d
	}
	L = -9
e:
	return L
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(b) {
		goto f
	}
	g = b + 2
	if uint32(f) < uint32(g) {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = Q | h<<8
	if h&248 == 216 {
		goto h
	}
	K = p
i:
	l = K
	n = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	L = l
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	return 65535
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(O)
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + o
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(P)+36)) = uint8(o)
	return 65535
h:
	if h&4 != 0 {
		goto b
	}
	q = b + 4
	if uint32(q) <= uint32(f) {
		goto j
	}
	s = f - b
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(s)
	t = e + 37
	u = s & 7
	if u == 0 {
		goto k
	}
	i = t
	j = b
	v = u
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	k = 1
	w = i + k
	x = j + k
	y = v - k
	if y != 0 {
		i = w
		j = x
		v = y
		goto l
	}
	z = w
	A = x
m:
	if uint32(b-f) <= 4294967288 {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	l = 65535
	n = f
	goto a
b:
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	K = 65535
	goto i
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r&252 != 220 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = R | r<<8 + p<<10 - 56613888
	n = q
	goto a
k:
	z = t
	A = b
	goto m
n:
	c = z
	d = A
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	B = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(U)
	C = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+C))))
	*(*uint8)(unsafe.Add(a, uint32(c+C))) = uint8(V)
	D = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+D))))
	*(*uint8)(unsafe.Add(a, uint32(c+D))) = uint8(W)
	E = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(X)
	F = 5
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+F))))
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(Y)
	G = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+G))) = uint8(Z)
	H = 7
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(aa)
	I = 8
	J = d + I
	if J != f {
		c = c + I
		d = J
		goto o
	}
	goto c
	goto c
}
func Fn26222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, N, b, f, g, O, o, P, Q, h, p, q, r, R, s, t int32
	var u, i, j, v, S, k, w, x, y, z, A, c, d, T, B, U int32
	var C, V, D, W, E, X, F, Y, G, Z, H, aa, I, J, ab, ac int32
	var ad, K, l, n, L int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if 8 <= N {
		goto d
	}
	L = -9
e:
	return L
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(b) {
		goto f
	}
	g = b + 2
	if uint32(f) < uint32(g) {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = Q | h<<8
	if h&248 == 216 {
		goto h
	}
	K = p
i:
	l = K
	n = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	L = l
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	return 65535
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(O)
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + o
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(P)+36)) = uint8(o)
	return 65535
h:
	if h&4 != 0 {
		goto b
	}
	q = b + 4
	if uint32(q) <= uint32(f) {
		goto j
	}
	s = f - b
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(s)
	t = e + 37
	u = s & 7
	if u == 0 {
		goto k
	}
	i = t
	j = b
	v = u
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	k = 1
	w = i + k
	x = j + k
	y = v - k
	if y != 0 {
		i = w
		j = x
		v = y
		goto l
	}
	z = w
	A = x
m:
	if uint32(b-f) <= 4294967288 {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	l = 65535
	n = f
	goto a
b:
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	K = 65535
	goto i
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if r&252 != 220 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = R | r<<8 + p<<10 - 56613888
	n = q
	goto a
k:
	z = t
	A = b
	goto m
n:
	c = z
	d = A
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	B = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(U)
	C = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+C))))
	*(*uint8)(unsafe.Add(a, uint32(c+C))) = uint8(V)
	D = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+D))))
	*(*uint8)(unsafe.Add(a, uint32(c+D))) = uint8(W)
	E = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(X)
	F = 5
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+F))))
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(Y)
	G = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+G))) = uint8(Z)
	H = 7
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(aa)
	I = 8
	J = d + I
	if J != f {
		c = c + I
		d = J
		goto o
	}
	goto c
	goto c
}
func Fn26470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, l, y, z, A, B, f, b, n, C, D, g, o, E, p int32
	var F, G, H, I, h, c, q, J, K, r, s, L, t, N, O, P int32
	var Q, i, d, u, R, S, j, v, e, k int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		e = 0
	}
a:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return 1
l:
	if l2 < 0 {
		goto m
	}
	t = l2
n:
	if t != 2 {
		goto c
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((N&223-65)&255) < 26) == 0 {
		goto o
	}
p:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(uint32((P&223-65)&255) < 26) == 0 {
		goto c
	}
	k = 1
	goto b
k:
	if l2 < 0 {
		goto q
	}
	p = l2
r:
	if p != 2 {
		goto d
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((F&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((H&223-65)&255) < 26 {
		e = 1
		goto a
	}
d:
	if l2 < 0 {
		goto u
	}
	h = l2
v:
	if 5 < uint32(h-3) {
		goto w
	}
	c = l1
	q = h
x:
	J = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if uint32((J&223-65)&255) < 26 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((K-48)&255) <= 9 {
		goto e
	}
	return 0
j:
	if l2 < 0 {
		goto y
	}
	l = l2
z:
	if l != 2 {
		goto f
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((y&223-65)&255) < 26) == 0 {
		goto A
	}
B:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(uint32((A&223-65)&255) < 26) != 0 {
		k = 1
		goto b
	}
f:
	if l2 < 0 {
		goto C
	}
	f = l2
D:
	if 5 < uint32(f-3) {
		goto E
	}
	b = l1
	n = f
F:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if uint32((C&223-65)&255) < 26 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((D-48)&255) <= 9 {
		goto g
	}
	return 0
y:
	x = Fn27955(m, l1)
	a = m.M
	l = x
	goto z
A:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((z-48)&255) {
		goto f
	}
	goto B
C:
	B = Fn27955(m, l1)
	a = m.M
	f = B
	goto D
E:
	return 0
G:
	e = g
	goto a
g:
	g = 1
	o = n - g
	if o != 0 {
		b = b + g
		n = o
		goto F
	}
	goto G
q:
	E = Fn27955(m, l1)
	a = m.M
	p = E
	goto r
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((G-48)&255) {
		goto d
	}
	goto t
u:
	I = Fn27955(m, l1)
	a = m.M
	h = I
	goto v
w:
	return 0
H:
	k = 2
	goto b
e:
	r = 1
	s = q - r
	if s != 0 {
		c = c + r
		q = s
		goto x
	}
	goto H
c:
	if l2 < 0 {
		goto I
	}
	i = l2
J:
	if 5 < uint32(i-3) {
		goto K
	}
	d = l1
	u = i
L:
	R = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if uint32((R&223-65)&255) < 26 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((S-48)&255) <= 9 {
		goto h
	}
	return 0
m:
	L = Fn27955(m, l1)
	a = m.M
	t = L
	goto n
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((O-48)&255) {
		goto c
	}
	goto p
I:
	Q = Fn27955(m, l1)
	a = m.M
	i = Q
	goto J
K:
	return 0
i:
	e = j
	goto a
h:
	j = 1
	v = u - j
	if v != 0 {
		d = d + j
		u = v
		goto L
	}
	goto i
	goto i
}
func Fn26500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bt, p, bu, aM, aN, S, G, aO, aP, aQ, aR, T, U, bv, V, aS int32
	var W, X, aT, aU, Y, bw, bx, by, bz, Z, v, aa, g, h, H, ab int32
	var w, aV, ac, ad, x, aW, aX, aY, aZ, ae, af, ag, I, ah, a0, a1 int32
	var bA, ai, aj, bB, a2, bC, a3, ak, a4, al, J, bD, y, z, a5, am int32
	var a6, an, K, bE, A, B, a7, ao, a8, ap, L, bF, q, i, N, a9 int32
	var ba, C, aq, b, c, j, bb, bc, bd, r, be, bG, bH, bf, O, D int32
	var ar, s, bI, E, as, bg, bh, bi, t, bj, bJ, bK, bk, P, F, at int32
	var au, av, bl, aw, ax, ay, az, aA, aB, bm, Q, aC, aD, bn, bo, bp int32
	var aE, aF, bq, br, bs, aG, aH, aI, R, aJ, u, k, l, n, o, d int32
	var e, f, bL, aK, bM, aL int32
	_ = bv
	bt = m.G0
	p = bt - 160
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = l0 + bu
	aN = aM + 2
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if uint32(S) <= 1 {
		goto l
	}
	G = int32(uint32(l1) >> 5)
	aO = 0
	aP = S
	aQ = 0
	aR = S
m:
	T = int32(uint32(aO+aP) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aN+T*6))))
	bv = base.B2i32(uint32(G) < uint32(U))
	if uint32(G) < uint32(U) {
		goto n
	}
	V = aR
o:
	aS = V & 65535
	if uint32(G) < uint32(U) {
		goto p
	}
	W = T
q:
	X = W & 65535
	if X < aS-1 {
		aO = X
		aP = aS
		aQ = W
		aR = V
		goto m
	}
	aT = G
	aU = X * 6
r:
	Y = aU + aN
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bw == aT {
		goto s
	}
	aK = 0
	if l4 == aK {
		aL = aK
		goto d
	}
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bM)
	aL = aK
d:
	m.G0 = p + 160
	return aL
l:
	aT = int32(uint32(l1) >> 5)
	aU = 0
	goto r
n:
	V = T
	goto o
p:
	W = aQ
	goto q
s:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	Z = 0
	v = Z
	aa = Z
	g = p
	h = p + 80
	H = Z
	ab = bx + (l0 + by + bz<<16)
t:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 12 <= uint32(aa&65535) {
		goto u
	}
	if 191 < uint32(w) {
		goto v
	}
	ac = int32(uint32(w&240) >> 4)
w:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	ad = v + ac
	x = w & 15
	if 11 < uint32(x) {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ad)
	aX = 4
	ae = ad + x
	af = x
	ag = g + aX
	I = H + 2
	ah = h + aX
e:
	a0 = ab + 1
	if uint32(I&65535) < 32 {
		v = ae
		aa = af
		g = ag
		h = ah
		H = I
		ab = a0
		goto t
	}
	a1 = l1 << 1 & 62
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(a1+(p+80)))))
	ai = a0 + bA
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(a1+p))))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if l2&-3 == 0 {
		q = ai
		i = aj
		goto b
	}
	if uint32(a2&65535) < 60 {
		goto f
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if bC == 65535 {
		goto f
	}
	d = l3
	e = l4
	f = 0
a:
	if e&65535 != 0 {
		goto y
	}
z:
	aL = f & 65535
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	aY = w&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aY)
	aZ = 2
	ae = v + aY
	af = 0
	ag = g + aZ
	I = H + 1
	ah = h + aZ
	goto e
u:
	aV = 4
	ac = aa<<(uint(aV)%32)&48 | int32(uint32(w&240)>>(uint(aV)%32)) + 12
	goto w
x:
	aW = 2
	ae = ad
	af = x
	ag = g + aW
	I = H + 1
	ah = h + aW
	goto e
b:
	if i&65535 == 0 {
		goto A
	}
	N = l0 + 18
	a9 = l0 + bB
	ba = a2 & 65535
	C = q
	aq = i
	b = l3
	c = l4
	j = 0
B:
	bb = 1
	bc = C + bb
	bd = aq - bb
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(ba) <= uint32(r) {
		goto C
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(N+r<<1))))
	if be == 65534 {
		goto D
	}
	O = bc
	D = bd
	ar = be
E:
	if ar != 65535 {
		goto F
	}
	if r != 59 {
		goto G
	}
	if l2 != 2 {
		d = b
		e = c
		f = j
		goto a
	}
	if j&65535 != 0 {
		d = b
		e = c
		f = j
		goto a
	}
	s = 0
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if bI != 65535 {
		d = b
		e = c
		f = s
		goto a
	}
	if D&65535 == 0 {
		d = b
		e = c
		f = s
		goto a
	}
	E = O
	as = D
H:
	bg = 1
	bh = E + bg
	bi = as - bg
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(ba) <= uint32(t) {
		goto I
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(N+t<<1))))
	if bj == 65534 {
		goto J
	}
	P = bh
	F = bi
	at = bj
K:
	if at != 65535 {
		goto L
	}
	if t != 59 {
		goto M
	}
	if F&65535 != 0 {
		E = P
		as = F
		goto H
	}
	d = b
	e = c
	f = s
	goto a
f:
	if aj == 0 {
		goto N
	}
	a3 = aj
	ak = ai
O:
	a4 = 1
	al = ak + a4
	J = a3 - a4
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bD == 59 {
		y = al
		z = J
		goto g
	}
	if J&65535 != 0 {
		a3 = J
		ak = al
		goto O
	}
	y = al
	z = J
g:
	if l2 < 2 {
		q = y
		i = z
		goto b
	}
	if z&65535 == 0 {
		goto P
	}
	a5 = z
	am = y
Q:
	a6 = 1
	an = am + a6
	K = a5 - a6
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bE == 59 {
		A = an
		B = K
		goto h
	}
	if K&65535 != 0 {
		a5 = K
		am = an
		goto Q
	}
	A = an
	B = K
h:
	if l2 == 2 {
		q = A
		i = B
		goto b
	}
	if B&65535 == 0 {
		goto R
	}
	a7 = B
	ao = A
S:
	a8 = 1
	ap = ao + a8
	L = a7 - a8
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bF == 59 {
		q = ap
		i = L
		goto b
	}
	if L&65535 != 0 {
		a7 = L
		ao = ap
		goto S
	}
	q = ap
	i = L
	goto b
N:
	y = ai
	z = 0
	goto g
P:
	A = y
	B = 0
	goto h
R:
	q = A
	i = 0
	goto b
A:
	d = l3
	e = l4
	f = 0
	goto a
T:
	d = l
	e = n
	f = o
	goto a
c:
	if k&65535 != 0 {
		C = u
		aq = k
		b = l
		c = n
		j = o
		goto B
	}
	goto T
i:
	if aI == 59 {
		d = b
		e = c
		f = R
		goto a
	}
	if c&65535 == 0 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	aJ = 1
	u = aG
	k = aH
	l = b + aJ
	n = c - aJ
	o = R + aJ
	goto c
C:
	aG = bc
	aH = bd
	aI = r
	R = j
	goto i
D:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(N+r<<9+bG<<1))))
	bf = 2
	O = C + bf
	D = aq - bf
	ar = bH
	goto E
j:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(a9+aB))))
	if bm == 0 {
		u = ay
		k = az
		l = b
		n = c
		o = aA
		goto c
	}
	Q = b
	aC = c
	aD = aB + (a9 + 1)
	bn = aA
	bo = bm
V:
	if aC&65535 != 0 {
		goto W
	}
	aE = Q
	aF = 0
X:
	bq = 1
	br = bn + bq
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bs != 0 {
		Q = aE
		aC = aF
		aD = aD + bq
		bn = br
		bo = bs
		goto V
	}
	u = ay
	k = az
	l = aE
	n = aF
	o = br
	goto c
F:
	ay = O
	az = D
	aA = j
	aB = ar
	goto j
k:
	if c&65535 == 0 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bl)
	ax = 1
	u = au
	k = av
	l = b + ax
	n = c - ax
	o = aw + ax
	goto c
G:
	au = O
	av = D
	bl = r
	aw = j
	goto k
I:
	aG = bh
	aH = bi
	aI = t
	R = s
	goto i
J:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(N+t<<9+bJ<<1))))
	bk = 2
	P = E + bk
	F = as - bk
	at = bK
	goto K
L:
	ay = P
	az = F
	aA = s
	aB = at
	goto j
M:
	au = P
	av = F
	bl = t
	aw = s
	goto k
Y:
	u = au
	k = av
	l = b
	n = 0
	o = aw + 1
	goto c
W:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bo)
	bp = 1
	aE = Q + bp
	aF = aC - bp
	goto X
U:
	u = aG
	k = aH
	l = b
	n = 0
	o = R + 1
	goto c
y:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bL)
	goto z
}
func Fn26920(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, y, o, e, z, A, B, C, D, E, F, G, H, I, i, f int32
	var p, q, J, K, L, N, O, r, P, h, s, Q, t, b, R, S int32
	var T, U, V, j, W, X, Y, Z, aa, ab, k, u, l, v, ac, ad int32
	var ae, af, ag, ah, ai, aj, n, w, ak int32
	var al, am, x, an, ao, ap, c, aq, ar, d int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < g {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	H = m.T0[G].(func(*base.Module, int32, int64, int32) int32)(m, l0, x, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if H == 0 {
		b = i
		goto c
	}
	f = i - 1
	p = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(q+f<<1))))
	if J&64512 != 56320 {
		goto h
	}
	if p <= 1 {
		goto i
	}
	h = f
	s = q
j:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(s+h<<1-2))))
	if Q&64512 != 55296 {
		goto k
	}
	t = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	b = t
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= R {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	ap = m.T0[T].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = V
	c = ap
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W <= j {
		goto n
	}
	k = j
o:
	u = 1
	l = k + u
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(v+k<<(uint(u)%32)))))
	if ac&64512 != 55296 {
		d = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad <= l {
		goto p
	}
	n = l
	w = v
q:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<1))))
	if ak&64512 != 56320 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	d = c
b:
	return d
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = 1
	e = g - o
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y+e<<(uint(o)%32)))))
	if z&64512 == 56320 {
		f = e
		p = g
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e <= A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+40))
	am = m.T0[C].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + 1
	return am
r:
	al = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	return al + base.I64_extend_i32_u(e)
a:
	return 0
e:
	if x == 0 {
		d = 0
		goto b
	}
	goto f
h:
	b = f
	goto c
i:
	an = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = m.T0[L].(func(*base.Module, int32, int64, int32) int32)(m, l0, an, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		h = r
		s = P
		goto j
	}
	b = r
	goto c
k:
	b = h
	goto c
l:
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	j = b
	c = ao + base.I64_extend_i32_s(b)
	goto m
n:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	Z = m.T0[Y].(func(*base.Module, int32, int64, int32) int32)(m, l0, aq, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = ab
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	ag = m.T0[af].(func(*base.Module, int32, int64, int32) int32)(m, l0, ar, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		d = c
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = aj
	w = ai
	goto q
}
func Fn27128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, z, o, e, b, f, h, i, A, p, q, g, aa, ab, ac, ad int32
	var ae, B, C, c, d, D, af, E, ag, F, ah, G, ai, H, aj, I int32
	var ak, J, al, K, am, r, s, t, L, N, O, u, v, P, an, w int32
	var Q, R, S, T, U, V, W, ao, X, ap, Y, Z, l, j, k, n int32
	var x, aq int32
	_ = ab
	y = 0
	z = Fn27941(m, l2, y, l3)
	a = m.M
	if z != 0 {
		goto d
	}
	o = l3
e:
	if l4 != 0 {
		goto f
	}
g:
	if o != 0 {
		goto h
	}
	x = l1
i:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aq)
	return x - l1
d:
	o = z - l2
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto g
h:
	e = l2
	b = l1
	f = o
	h = y
j:
	i = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= i {
		goto k
	}
	g = Fn27288(m, l5, e, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto c
	}
	if uint32(l5) <= 41 {
		goto l
	}
	B = 1
m:
	if B == -1 {
		goto c
	}
	if g <= 0 {
		l = e
		j = b
		k = f
		n = h
		goto b
	}
	C = g & 7
	if 8 <= uint32(g) {
		goto n
	}
	N = e
	O = b
o:
	u = N
	v = O
	P = C
p:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(an)
	w = 1
	Q = v + w
	R = u + w
	S = P - w
	if S != 0 {
		u = R
		v = Q
		P = S
		goto p
	}
	T = R
	U = Q
q:
	l = T
	j = U
	k = f - g
	n = h
b:
	if k != 0 {
		e = l
		b = j
		f = k
		h = n
		goto j
	}
	x = j
	goto i
k:
	if l6|base.B2i32(i != 92) != 0 {
		goto r
	}
	A = 0
s:
	if A == 0 {
		goto t
	}
	p = b
u:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(i)
	q = 1
	l = e + q
	j = p + q
	k = f - q
	n = h
	goto b
r:
	A = base.B2i32(i != 39)
	goto s
t:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	p = b + 1
	goto u
c:
	if l4 != 0 {
		goto v
	}
w:
	V = 0
	if h|base.B2i32(l0 == V) == V {
		goto x
	}
	X = h
y:
	ap = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ap)
	if l5 == 6 {
		goto z
	}
	Y = -115
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = 1
	l = e + Z
	j = b + 2
	k = f - Z
	n = X
	goto b
a:
	return 0
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l5*28)+uint32(_consts[111])))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = ad
	goto m
n:
	c = e
	d = b
	D = g & 2147483640
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	E = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(ag)
	F = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(ah)
	G = 3
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(ai)
	H = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	*(*uint8)(unsafe.Add(a, uint32(d+H))) = uint8(aj)
	I = 5
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(ak)
	J = 6
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	*(*uint8)(unsafe.Add(a, uint32(d+J))) = uint8(al)
	K = 7
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(am)
	r = 8
	s = c + r
	t = d + r
	L = D - r
	if L != 0 {
		c = s
		d = t
		D = L
		goto B
	}
	if C == 0 {
		T = s
		U = t
		goto q
	}
	N = s
	O = t
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto w
x:
	if uint32(f) < uint32(g) {
		goto C
	}
	W = 8601589
D:
	Fn27161(m, l0, W, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	X = 1
	goto y
C:
	W = 8601558
	goto D
z:
	Y = -64
	goto A
}
func Fn27361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, d, ab, c, ac, P, Q, j, G, k, ad, H, l, R, I int32
	var ae, af, S, ag, ah, T, ai, U, V, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, J, W, K, L, N, az, aA int32
	var aB, aC, aD, aE, aF, aG, O, n, aH, aI, aJ, aK, o, p, q, aL int32
	var r, s, e, aM, t, u, aN, v, w, aO, x, y, z, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, X, a5, a6 int32
	var a7, a8, A, g, B, a9, C, h, f, ba, D, bb, E, bc, F, i int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, Y, Z int64
	aa = m.G0
	b = aa - 304
	m.G0 = b
	d = b - -64
	ab = m.G0
	c = ab - 176
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	P = 4
	bt = *(*int64)(unsafe.Add(a, uint32(l3+P)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bt
	Q = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	j = c
	G = Q
	k = P
	for {
		if k&3 != 0 {
			T = G
		} else {
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>2))+uint32(_consts[112]))))
			H = 24
			l = base.I32_rotl(G, H)
			R = 8
			I = 255
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(R)%32))&I)+uint32(_consts[113]))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(l&I)+uint32(_consts[113]))))
			S = 16
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(S)%32))&I)+uint32(_consts[113]))))
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(H)%32)))+uint32(_consts[113]))))
			T = ad ^ (ae<<(uint(R)%32) | af | ag<<(uint(S)%32) | ah<<(uint(H)%32))
		}
		ai = *(*int32)(unsafe.Add(a, uint32(j)))
		U = T ^ ai
		*(*int32)(unsafe.Add(a, uint32(j+16))) = U
		V = k + 1
		if V != 44 {
			j = j + 4
			G = U
			k = V
			continue
		}
		break
		break
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	bu = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d+20))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(d+28))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(d+36))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(d+44))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(d+52))) = bA
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = al
	bB = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(d+68))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(d+76))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(d+84))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(d+92))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(d+100))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(d+108))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(d+116))) = bH
	am = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(d+124))) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(d+128))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(d+132))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(d+136))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(d+140))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(d+144))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(d+148))) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(d+152))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(d+156))) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(d+160))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(d+164))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(d+168))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(d+172))) = ay
	m.G0 = c + 176
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2+2))))
	W = 4
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2+W))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2+6))))
	az = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N ^ (az ^ aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K ^ (aB ^ aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l1+W)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = J ^ (aD ^ aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = L ^ (aF ^ aG)
	O = 0
	for {
		n = b - -64 + O
		aH = *(*int32)(unsafe.Add(a, uint32(n+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = aH ^ J
		aI = *(*int32)(unsafe.Add(a, uint32(n+16)))
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = aI ^ L
		aJ = *(*int32)(unsafe.Add(a, uint32(n+28)))
		*(*int32)(unsafe.Add(a, uint32(b)+268)) = aJ ^ N
		aK = *(*int32)(unsafe.Add(a, uint32(n+24)))
		*(*int32)(unsafe.Add(a, uint32(b)+264)) = aK ^ K
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
		o = b + 272
		p = b + 48
		q = b + 32
		aL = *(*int32)(unsafe.Add(a, uint32(q)))
		r = *(*int32)(unsafe.Add(a, uint32(p)+12))
		s = 22
		e = 1020
		aM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32))&e)+uint32(_consts[114])))
		t = *(*int32)(unsafe.Add(a, uint32(p)+8))
		u = 14
		aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(u)%32))&e)+uint32(_consts[115])))
		v = *(*int32)(unsafe.Add(a, uint32(p)+4))
		w = 6
		aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32))&e)+uint32(_consts[116])))
		x = *(*int32)(unsafe.Add(a, uint32(p)))
		y = 255
		z = 2
		aP = *(*int32)(unsafe.Add(a, uint32(x&y<<(uint(z)%32))+uint32(_consts[117])))
		*(*int32)(unsafe.Add(a, uint32(o))) = aL ^ (aM ^ (aN ^ (aO ^ aP)))
		aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
		aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(s)%32))&e)+uint32(_consts[114])))
		aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(u)%32))&e)+uint32(_consts[115])))
		aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(w)%32))&e)+uint32(_consts[116])))
		aU = *(*int32)(unsafe.Add(a, uint32(v&y<<(uint(z)%32))+uint32(_consts[117])))
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = aQ ^ (aR ^ (aS ^ (aT ^ aU)))
		aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
		aW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(s)%32))&e)+uint32(_consts[114])))
		aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(u)%32))&e)+uint32(_consts[115])))
		aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(w)%32))&e)+uint32(_consts[116])))
		aZ = *(*int32)(unsafe.Add(a, uint32(t&y<<(uint(z)%32))+uint32(_consts[117])))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = aV ^ (aW ^ (aX ^ (aY ^ aZ)))
		a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
		a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(s)%32))&e)+uint32(_consts[114])))
		a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(u)%32))&e)+uint32(_consts[115])))
		a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(w)%32))&e)+uint32(_consts[116])))
		a4 = *(*int32)(unsafe.Add(a, uint32(r&y<<(uint(z)%32))+uint32(_consts[117])))
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = a0 ^ (a1 ^ (a2 ^ (a3 ^ a4)))
		bN = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
		X = O + 16
		if X != 144 {
			O = X
			continue
		}
		break
		break
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a5 ^ J
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a6 ^ L
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a7 ^ N
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a8 ^ K
	bP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	A = b + 272
	g = 16
	B = b + g
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = 8
	f = 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&f)+uint32(_consts[113]))))
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D&f)+uint32(_consts[113]))))
	E = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&f)+uint32(_consts[113]))))
	F = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i = 24
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32)))+uint32(_consts[113]))))
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 ^ (ba<<(uint(h)%32) | bb | bc<<(uint(g)%32) | bd<<(uint(i)%32))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C&f)+uint32(_consts[113]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&f)+uint32(_consts[113]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&f)+uint32(_consts[113]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32)))+uint32(_consts[113]))))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = be ^ (bf | bg<<(uint(h)%32) | bh<<(uint(g)%32) | bi<<(uint(i)%32))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E&f)+uint32(_consts[113]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&f)+uint32(_consts[113]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&f)+uint32(_consts[113]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32)))+uint32(_consts[113]))))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bj ^ (bk | bl<<(uint(h)%32) | bm<<(uint(g)%32) | bn<<(uint(i)%32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F&f)+uint32(_consts[113]))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&f)+uint32(_consts[113]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&f)+uint32(_consts[113]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32)))+uint32(_consts[113]))))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bo ^ (bp | bq<<(uint(h)%32) | br<<(uint(g)%32) | bs<<(uint(i)%32))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = Z
	m.G0 = b + 304
	return
}
func Fn27648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var e, I, J, K, L, N, O, aB, p, P, Q, R, aC, u, S, T int64
	var aD, c int64
	var aE, b, d, U, aF, aG, h, v, aH, aI, q, V, r, aJ, W, aK int32
	var X, aL, aM, aN, aO, i, Y, aP, aQ, Z, w, x, aR, j, y, z int32
	var aa, ab, ac, ad, aS, s, ae, k, aT, af, aU, ag, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, A, ah, B, C, f, ai, a4, aj, ak, al, a5 int32
	var am, a6, a7, a8, a9, ba, bb, D, an, bc, bd, E, be, l, ao, bf int32
	var bg, ap, g, bh, n, F, G, aq, ar, as, at, bi, t, au, o, bj int32
	var av, bk, aw, bl, bm, bn, bo, ax, bp, ay, H, az, aA, bq, br, bs int32
	var bt int32
	e = 0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	switch l4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		c = e
		goto a
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	case 14:
		goto l
	}
	aD = Fn27643(m, l0, l2, l3, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	c = aD
a:
	m.G0 = b + 112
	return c
k:
	if l1 == 0 {
		c = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn27978(m, bs)
	a = m.M
	Fn27978(m, l1)
	a = m.M
	c = e
	goto a
j:
	aA = l1 + 16
	if 8 <= uint64(l3) {
		goto m
	}
	T = -1
n:
	c = T
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = -1
	ax = 16
	*(*int64)(unsafe.Add(a, uint32(b+ax))) = 85899345925
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
	bp = m.G0
	ay = bp - ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b
	H = b
	u = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
o:
	az = H + 4
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	S = int64(*(*int32)(unsafe.Add(a, uint32(H))))
	if 0 <= S {
		H = az
		u = u | int64(1)<<(uint(S)%64)
		goto o
	}
	c = u
	goto a
i:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(bo)
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R | 128
	if R&8 == 0 {
		c = e
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aC - 12
	c = e
	goto a
h:
	p = Fn27651(m, l0, l2, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if p < 0 {
		goto p
	}
	g = l1 + 4
	bh = m.G0
	n = bh - 16
	m.G0 = n
	if p != 0 {
		goto q
	}
r:
	m.G0 = n + 16
	c = p
	goto a
g:
	d = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 878082192
	*(*int64)(unsafe.Add(a, uint32(d))) = 2541551403134113400
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = Fn27955(m, U)
	a = m.M
	I = base.I64_extend_i32_u(aF)
	aG = m.G0
	h = aG - 16
	m.G0 = h
	if I != 0 {
		goto s
	}
t:
	m.G0 = h + 16
	L = Fn27651(m, l0, b+100, 12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if L < 0 {
		goto u
	}
	if L != 12 {
		goto v
	}
	x = b + 100
	aR = m.G0
	j = aR - 16
	m.G0 = j
	y = x
	N = 12
	z = x
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if x != 0 {
		goto x
	}
	ad = aa
y:
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(ad)
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	s = -1
	ae = j + 15
	k = 1
	aT = Fn13275(m, aS^s, ae, k)
	a = m.M
	af = aT ^ s
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = (aU+af&255)*134775813 + k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	aV = int32(uint32(ag) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = Fn13275(m, aW^s, ae, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX ^ s
	O = N - 1
	if O != 0 {
		y = y + k
		N = O
		z = z + k
		goto w
	}
	m.G0 = j + 16
	aY = Fn27656(m, l0, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY < 0 {
		c = e
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a0&32 == 0 {
		c = e
		goto a
	}
	a1 = Fn27637(m, l0, b+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 <= 0 {
		goto z
	}
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if an == bc {
		c = e
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if bd == an {
		c = e
		goto a
	}
	E = l1 + 16
	if E != 0 {
		goto B
	}
c:
	c = -1
	goto a
s:
	v = U
	J = I
C:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	q = -1
	V = h + 15
	r = 1
	aJ = Fn13275(m, aI^q, V, r)
	a = m.M
	W = aJ ^ q
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = (aK+W&255)*134775813 + r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	aL = int32(uint32(X) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = Fn13275(m, aM^q, V, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN ^ q
	K = J - 1
	if K != 0 {
		v = v + r
		J = K
		goto C
	}
	goto t
b:
	return 0
u:
	i = l1 + 16
	if l0 == 0 {
		goto D
	}
	Y = Fn27625(m, l0)
	a = m.M
	if i == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = aQ
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
d:
	c = -1
	goto a
D:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	Z = 0
	goto E
v:
	w = l1 + 16
	if w != 0 {
		goto F
	}
G:
	c = -1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 17
	goto G
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = aa ^ int32(uint32((ab&65533^3)*(ab|2))>>8)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ac)
	ad = ac
	goto y
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a3&16 == 0 {
		c = e
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	A = b + 28
	ah = l1 + 16
	B = m.G0
	C = B + -64
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+56)) = aB
	f = Fn27786(m, B+-8, B+-56)
	a = m.M
	if f == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj <= 79 {
		goto I
	}
	al = aj
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = 5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = a5<<(uint(am)%32) + a6<<11 + int32(uint32(a7)>>1)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = a9 + (al<<9 + ba<<(uint(am)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(bb)
	D = 0
e:
	m.G0 = C - -64
	if D < 0 {
		goto c
	}
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(A))) = 2162688
	ai = -1
	if ah == 0 {
		D = ai
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn27552(m, ah, 18, a4)
	a = m.M
	D = ai
	goto e
I:
	ak = 80
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	al = ak
	goto J
B:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 27
	goto c
p:
	l = l1 + 16
	if l0 == 0 {
		goto K
	}
	ao = Fn27625(m, l0)
	a = m.M
	if l == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bg
L:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ap
f:
	c = -1
	goto a
K:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 18
	ap = 0
	goto L
q:
	F = l2
	P = p
	G = l2
M:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if l2 != 0 {
		goto N
	}
	at = aq
O:
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(at)
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	t = -1
	au = n + 15
	o = 1
	bj = Fn13275(m, bi^t, au, o)
	a = m.M
	av = bj ^ t
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = (bk+av&255)*134775813 + o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	bl = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = Fn13275(m, bm^t, au, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn ^ t
	Q = P - 1
	if Q != 0 {
		F = F + o
		P = Q
		G = G + o
		goto M
	}
	goto r
N:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = aq ^ int32(uint32((ar&65533^3)*(ar|2))>>8)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(as)
	at = as
	goto O
m:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = br
	T = 8
	goto n
}
func Fn27782(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var u, v, w, X, c, x, Y, d, j, y, Z, e, k, z, aa, f int32
	var b, l, n, A, o, B, C, D, p, E, g, F, ab, G, H, I int32
	var J, K, h, ac, L, N, ad, O, q int32
	var P, Q, R, r, s, S, t, i, T, U, V, W int64
	_ = X
	u = -1
	if uint64(l0-67908586878892801) < 18310926899920143615 {
		q = u
	} else {
		v = 3
		P = l0 - 951868800
		Q = 86400
		R = base.I64_div_s(P, Q)
		r = P - R*Q
		s = r>>63 + R
		S = 146097
		t = base.I64_div_s(s, S)
		i = s - t*S
		w = base.I32_wrap_i64(i)
		X = base.B2i32(i < 0)
		if i < 0 {
			c = w + 146097
		} else {
			c = w
		}
		x = 36524
		Y = base.I32_div_u_s(c, x)
		if uint32(c-146096) < uint32(x) {
			d = v
		} else {
			d = Y
		}
		j = d*-36524 + c
		y = 1461
		Z = base.I32_div_s(j, y)
		if uint32(j-36525) < uint32(y) {
			e = 24
		} else {
			e = Z
		}
		k = e*-1461 + j
		z = 365
		aa = base.I32_div_s(k, z)
		if uint32(k-1460) < uint32(z) {
			f = v
		} else {
			f = aa
		}
		b = f*-365 + k
		T = base.I64_rem_s(s+3, int64(7))
		U = 32
		if i < 0 {
			V = (t<<(uint(U)%64) - 4294967296) >> (uint(U) % 64)
		} else {
			V = t
		}
		l = 0
		if f != 0 {
			n = l
		} else {
			if e != 0 {
				n = 1
			} else {
				n = base.B2i32(d == 0)
			}
		}
		A = 31
		if A <= b {
			o = l
			B = b
			C = A
			for {
				D = o + 1
				p = B - C
				E = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))))
				if E <= p {
					o = D
					B = p
					C = E
					continue
				}
				break
				break
			}
			g = D
			F = p
		} else {
			g = l
			F = b
		}
		ab = base.B2i32(9 < uint32(g))
		W = base.I64_extend_i32_s(d*100+e<<2+f) + V*400 + base.I64_extend_i32_u(ab)
		if uint64(W-2147483548) < 18446744069414584320 {
			q = u
		} else {
			G = 306
			if b < G {
				H = b + n + 59
			} else {
				H = b - G
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = H
			I = base.I32_wrap_i64(T)
			if T < 0 {
				J = I + 7
			} else {
				J = I
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = J
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F + 1
			K = base.I32_wrap_i64(r)
			if r < 0 {
				h = K + 86400
			} else {
				h = K
			}
			ac = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(W) + 100
			L = 60
			N = base.I32_div_u_s(h, L)
			ad = base.I32_rem_u_s(N, L)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
			if 9 < uint32(g) {
				O = -10
			} else {
				O = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = O + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - N*60
			q = 0
		}
	}
	return q
}
