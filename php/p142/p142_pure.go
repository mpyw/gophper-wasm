//go:build !arm64 && !amd64

package p142

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p141"
	"math"
	"unsafe"
)

func Fn303(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var r, b, g, s, t, u, e, D, v, w, h, c, E, d, f, i int32
	var j, k, l, n, x, F, y, G, z, o, A, p, H, B, I int32
	var C, J, q int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = r
	g = r
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 9 {
	case 0, 23, 36, 38:
		goto e
	default:
	}
	if uint32((s&223-65)&255) <= 25 {
		goto f
	}
	w = b
g:
	h = w - g
	c = Fn9498(m, 1, h+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
i:
	d = 9385784
	f = 8438533
	C = 0
j:
	i = Fn28022(m, c)
	a = m.M
	j = Fn28022(m, f)
	a = m.M
	if c == f {
		goto k
	}
	if uint32(i) < uint32(j) {
		goto l
	}
	k = j
m:
	if k == 0 {
		goto b
	}
	l = c
	n = f
	x = k
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[0]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[0]))))
	if y == z {
		goto o
	}
	p = y - z
c:
	if p == 0 {
		goto p
	}
	q = C
q:
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if B != 0 {
		d = d + 12
		f = B
		C = q
		goto j
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return q
e:
	t = 1
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	b = u
	g = g + t
	goto d
f:
	e = b + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = e + 1
	if uint32((D&223-65)&255) < 26 {
		e = v
		goto r
	}
	w = v - 1
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, c, b, h)
	goto i
k:
	p = 0
	goto c
b:
	p = i - j
	goto c
l:
	k = i
	goto m
o:
	o = 1
	A = x - o
	if A != 0 {
		l = l + o
		n = n + o
		x = A
		goto n
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(d-4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	q = J
	goto q
}
func Fn401(m *base.Module, l0 int32) {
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
	Fn371(m, G)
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
	Fn373(m, l0)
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
	Fn373(m, l0)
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
	Fn9443(m, b)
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
	B = Fn372(m, p)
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
	Fn371(m, J)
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
	Fn9443(m, c)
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
	O = Fn372(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	Fn373(m, l0)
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
	Fn9443(m, d)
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
	V = Fn372(m, y)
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
func Fn471(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9547(m, c, 1)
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
	Fn9530(m, 5, 1, Z+16, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 1, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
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
	ac = Fn9550(m, F, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 2 {
		goto c
	}
	G = 2
	Fn9530(m, 9, G, 0, G, F)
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
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
c:
	s = Fn530(m, j, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if s == 0 {
		goto r
	}
	H = Fn16938(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = 0
	k = Fn14296(m, 23331388)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k == 0 {
		l = I
		goto f
	}
	ai = Fn16190(m, k, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		l = I
		goto f
	}
	ak = Fn556(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
f:
	am = Fn14297(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15665(m, H)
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
	ax = Fn9574(m, l1, aw)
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
	Fn17088(m, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
u:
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
	*(*int32)(unsafe.Add(a, _consts[3])) = L
	d = L
	goto y
A:
	au = base.I32_rem_s(base.I32_extend8_s(n+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = au
	goto B
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, h, u, v, b, w, c, x, i, y, z, j, A, B int32
	var d, C, e, D, k, E, l, F, G, n, H, I, J, K, f, L int32
	var g, N, o, O, p int32
	var q int64
	var P float64
	r = Fn20090(m, l1, l2)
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
	l = Fn20087(m, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	f = Fn20088(m, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = Fn9490(m, f&-8+24)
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
	j = Fn19994(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	d = Fn20088(m, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn9490(m, d&-8+24)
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
	P = Fn20089(m, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = P
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 5
	return
c:
	q = Fn19973(m, l1, l2)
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
	h = Fn19994(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	b = Fn20088(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9490(m, b&-8+24)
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
	Fn697(m, l0, 7, 8397238, 0)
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
	Fn697(m, l0, 7, 8397238, 0)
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
	H = Fn20170(m, n)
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
	Fn697(m, l0, 7, 8397238, 0)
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
func Fn871(m *base.Module, l0 int32, l1 int32) {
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
	aG = Fn909(m, b+L, f)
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
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = Fn9490(m, (aP-int32(uint32(aQ^-1)>>30)&1)<<4 - -64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(g))) = ax
	w = g + 16
	Fn11602(m, w, e)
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
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9530(m, aw, z, 0, z, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
i:
	C = 1
	Fn9529(m, 0, C)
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
	Fn11882(m, 8844718, 0)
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
	aB = Fn9553(m, s, b+12, 1)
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
	Fn9538(m, 1, 8959838, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
n:
	Fn11882(m, 9212486, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn895(m, b+8)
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
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, q, E, F, j, r, f, g, s, t, u, n, h, k, v int32
	var w, x, G, d, e, H, I, y, z, A, J, o, l, K, b, L int32
	var B, C, N, O, i, P, Q, R, p int32
	D = m.G0
	c = D - 32
	m.G0 = c
	if 4294957297 <= uint32(l0-10000) {
		goto c
	}
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	m.G0 = c + 32
	return p
c:
	if 1000 <= uint32(l0) {
		goto e
	}
	f = l0
	g = c
f:
	if uint32(f) < 400 {
		goto g
	}
	s = f - 799
	if uint32(s) <= uint32(f) {
		goto h
	}
	t = 0
i:
	u = base.I32_div_u_s((t+399)&65535, int32(400))
	n = u + 1
	if n != 0 {
		goto j
	}
k:
	h = f + u*-400 - 400
	k = g + n
l:
	if 100 <= uint32(h) {
		goto m
	}
	d = h
	e = k
n:
	if uint32(d-15) <= 1 {
		goto o
	}
	if 10 <= uint32(d) {
		goto p
	}
	o = d
	l = e
q:
	if o == 0 {
		b = l
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	b = l + 1
b:
	if l1&8 == 0 {
		i = b
		goto a
	}
	switch b - g {
	case 0:
		i = b
		goto a
	case 1:
		goto r
	default:
	}
	B = 1
	C = b - B
	N = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	O = 34
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(O)
	i = b + B
a:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(P)
	Q = Fn9500(m, c, i-c+1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto s
	}
	p = Q
	goto d
e:
	q = base.I32_div_u_s(l0&65535, int32(1000))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	if l1&2 != 0 {
		goto t
	}
	j = c | 1
u:
	if l1&4 != 0 {
		goto v
	}
	r = j
w:
	f = (l0 - q*1000) & 65535
	g = r
	goto f
t:
	F = 39
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(F)
	j = c | 2
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(j))) = 9268788347068448
	r = j + 7
	goto w
g:
	h = f
	k = g
	goto l
h:
	t = s
	goto i
j:
	base.MemoryFill(m, g, int32(250), n)
	goto k
m:
	v = 65535
	w = 100
	x = base.I32_div_u_s(h&v, w)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(G)
	d = (h - x*w) & v
	e = k + 1
	goto n
o:
	H = 232
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(I)
	b = e + 2
	goto b
p:
	y = 255
	z = 10
	A = base.I32_div_u_s(d&y, z)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(J)
	o = (d - A*z) & y
	l = e + 1
	goto q
r:
	L = 39
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	i = b + 1
	goto a
s:
	return 0
}
func Fn1034(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, 3, 1, T+16, 0, n)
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
	Fn9529(m, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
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
	B = Fn9547(m, r, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if B != 0 {
		s = B
		goto f
	}
	Fn9530(m, 9, 2, 0, 4, r)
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
	Fn9530(m, 9, 1, 0, 18, n)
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
	aa = Fn21543(m, E, t, b+12, b+8, 2)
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
	g = Fn9490(m, f&-8+24)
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
	Fn21468(m, d)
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
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, E, F, G, i, q, r, j, H, k, s, I, t, u int32
	var J, v, K, l, L, d, N, w, O, P, Q, R, x, f, S, T int32
	var U, y, V, W, z, X, Y, A, Z, B, aa, ab, ac, ad, ae, af int32
	var ag, ah, n, ai, aj, ak, h, al, C, am, an, ao, g, o, D, ap int32
	var p, aq, ar int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -36
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -32
	F = Fn9565(m, E, 8580676, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto h
	}
	q = 1
	r = 0
	j = Fn12324(m, i, -1, r)
	a = m.M
	if j == r {
		k = q
		goto d
	}
	if i == j {
		k = q
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = base.B2i32(H&255 != 0)
d:
	s = k
i:
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u != 0 {
		goto k
	}
	B = Fn12465(m, t, c+-20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		goto l
	}
	n = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = Fn12496(m, n, n, ai, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
m:
	if h == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 0 {
		goto o
	}
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ao - 16
	o = 0
	if g == o {
		p = o
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		p = o
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	p = ap
e:
	if p != 0 {
		goto q
	}
f:
	Fn397(m, g, h, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
h:
	s = -1
	goto i
j:
	Fn1206(m, 5, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = Fn1555(m, t, c+-16, c+-20, u, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v != 0 {
		f = 0
		goto c
	}
	l = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = Fn12496(m, l, l, L, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		f = d
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		f = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = Fn1557(m, d, w, c+-24, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = 1
	if uint32(x) < uint32(R-x) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
g:
	f = d
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[T].(func(*base.Module, int32))(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y != 0 {
		goto r
	}
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		h = f
		goto m
	}
	if f != 0 {
		goto t
	}
	A = z
u:
	Fn1206(m, A, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[V].(func(*base.Module, int32))(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
t:
	Fn12477(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = Y
	goto u
l:
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ac].(func(*base.Module, int32))(m, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn1206(m, 14, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	Fn1206(m, 11, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12541(m, h, am, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
q:
	Fn402(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, Z, b, p, aa, ab, ac, v, ad, ae, af, ag, ah, q, ai, aj int32
	var ak, al, r, am, an, w, ao, h, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, x, az, aA, aB, e, aC, aD, i, aE, s, aF, y, j, t int32
	var aG, z, aH, aI, A, k, B, aJ, f, g, C, aK, u, D, E, aL int32
	var F, aM, G, H, I, l, J, n, K, L, N, O, P, Q, c, d int32
	var R, S, T, U, V, W, X, Y int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	_ = az
	o = 0
	Z = m.G0
	b = Z - 4176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 4164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 4168
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4172
	ab = Fn9565(m, aa, 9289117, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	if p&255 == 8 {
		goto h
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ah != 0 {
		goto j
	}
	w = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	h = Fn1722(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	at = Fn1767(m, h, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != -1 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	Fn8929(m, 0, 2, 9275522, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn1766(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	if p&255 != 8 {
		goto f
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, _consts[17])) = base.I64_rotl(aO, int64(32))
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	if ay != 0 {
		goto f
	}
	x = 0
	az = Fn9987(m, x, 8924986, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4176
	return
a:
	return
h:
	v = b + 56
	if v != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	Fn1766(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ag-8))) = 0
	goto i
n:
	aN = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_rotl(aN, int64(32))
	goto o
m:
	if p&255 == 8 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = Fn9490(m, (aC-int32(uint32(aD^-1)>>30)&1)<<4+56)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	s = i + 8
	Fn11602(m, s, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = y
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == y {
		goto d
	}
	t = i + 40
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if aG&2 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if z == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	A = aI
q:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = k + j<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ != 1 {
		goto r
	}
	I = j & 3
	if I != 0 {
		goto s
	}
	P = t
	Q = k
t:
	if uint32((j-1)&268435455) < 3 {
		goto d
	}
	c = P
	d = Q
u:
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	R = 24
	aU = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = aU
	S = 16
	aV = *(*int64)(unsafe.Add(a, uint32(d+S)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = aV
	T = 40
	aW = *(*int64)(unsafe.Add(a, uint32(d+T)))
	*(*int64)(unsafe.Add(a, uint32(c+T))) = aW
	U = 32
	aX = *(*int64)(unsafe.Add(a, uint32(d+U)))
	*(*int64)(unsafe.Add(a, uint32(c+U))) = aX
	V = 48
	aY = *(*int64)(unsafe.Add(a, uint32(d+V)))
	*(*int64)(unsafe.Add(a, uint32(c+V))) = aY
	W = 56
	aZ = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(c+W))) = aZ
	X = -64
	Y = d - X
	if Y != B {
		c = c - X
		d = Y
		goto u
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if q == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai == 0 {
		goto e
	}
	aj = Fn8912(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	r = 0
	am = Fn8908(m, al, b - -64, r, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	w = b - -64
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn8929(m, 0, 2, 9226597, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
p:
	aP = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, _consts[17])) = base.I64_rotl(aP, int64(32))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aB-8))) = h
	goto b
g:
	A = e + 32
	goto q
r:
	f = t
	g = k
v:
	C = 4
	aK = *(*int32)(unsafe.Add(a, uint32(g+C)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	D = 8
	E = *(*int32)(unsafe.Add(a, uint32(g+D)))
	*(*int32)(unsafe.Add(a, uint32(f+D))) = E
	*(*int32)(unsafe.Add(a, uint32(f+C))) = aK
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if E&65280 != 0 {
		goto w
	}
x:
	F = 12
	aM = *(*int32)(unsafe.Add(a, uint32(g+F)))
	*(*int32)(unsafe.Add(a, uint32(f+F))) = aM
	G = 16
	H = g + G
	if H != B {
		f = f + G
		g = H
		goto v
	}
	goto d
w:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aL + 1
	goto x
s:
	l = t
	J = I
	n = k
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aR
	K = 16
	L = l + K
	N = n + K
	O = J - 1
	if O != 0 {
		l = L
		J = O
		n = N
		goto y
	}
	P = L
	Q = N
	goto t
}
func Fn1909(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, 3, 1, Y+16, 0, h)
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
	Fn9529(m, z, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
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
	ac = Fn9553(m, p, b+44, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	G = 0
	Fn9530(m, 9, 2, G, G, p)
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
	W = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, 9, 1, 0, 18, h)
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
	ah = Fn9553(m, q, b+40, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	H = 0
	Fn9530(m, 9, 3, H, H, q)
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
	am = Fn9553(m, r, b+36, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	I = 0
	Fn9530(m, 9, 4, I, I, r)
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
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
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
	Fn9538(m, 2, 9238263, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = L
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
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, j, s, t, L, N, u, k, O, P, v, w, Q, R, l int32
	var S, n, T, x, U, o, V, y, z, A, B, C, W, c, e, D int32
	var d, E, p, f, F, G, X, Y, H, Z, aa, q, g, I, J, r int32
	var ab, ac, h, i int32
	K = m.G0
	b = K - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	s = j + l2
	t = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if s < t {
		c = j
		e = s
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if L != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	u = l1 + N
	k = 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u-k))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u-1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(P)
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = j - t + v
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = k
	w = k
g:
	Q = Fn2058(m, b+15, 1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if Q != 1 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	S = base.B2i32(l == 0)
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	if l == 0 {
		goto a
	}
	n = Fn2058(m, l1+w, l, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if n != x {
		goto a
	}
	if x == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	o = U + n
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = o
	V = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	y = V + n<<3
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	A = z + l2
	if A <= y {
		c = z
		e = A
		goto b
	}
	if o <= 25 {
		w = o
		goto g
	}
	i = -1
c:
	m.G0 = b + 16
	return i
b:
	if 2240 < e {
		goto h
	}
	if l2 <= 0 {
		goto i
	}
	D = 0
	if l2 == 1 {
		goto j
	}
	d = 0
	E = D
k:
	p = d + c
	f = 1
	F = p + f
	G = 8
	X = base.I32_div_s(F, G)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	H = 7
	Z = base.I32_div_s(p, G)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	q = int32(int64(int32(uint32(Y)>>(uint(F&H)%32))&f<<(uint(d+f)%32)) | int64(int32(int64(int32(uint32(aa)>>(uint(p&H)%32))&f<<(uint(d)%32))|int64(E))))
	g = d + 2
	if g != l2&2147483646 {
		d = g
		E = q
		goto k
	}
	if l2&1 == 0 {
		h = q
		goto d
	}
	I = g
	J = q
	r = g + c
l:
	ab = base.I32_div_s(r, int32(8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab))))
	h = int32(int64(int32(uint32(ac)>>(uint(r&7)%32))&1<<(uint(I)%32)) | int64(J))
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = e
	i = h
	goto c
f:
	i = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+288)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	C = B + l2
	W = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if C <= W {
		c = B
		e = C
		goto b
	}
	i = -1
	goto c
a:
	goto m
e:
	return 0
h:
	h = -1
	goto d
i:
	h = 0
	goto d
j:
	I = 0
	J = D
	r = c
	goto l
}
func Fn2144(m *base.Module, l0 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if I == o {
		c = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = Fn9503(m, d, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = p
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
	Fn9443(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = 4294967296
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if D < B {
		c = C
		goto b
	}
	f = l0 + D&255<<2
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+1040))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+2064))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = Y<<16 + Z<<24 + aa<<8 + ab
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
	Fn9443(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = H
	c = H
	goto b
c:
	b = g
h:
	r = b << 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(r+K)))
	i = Fn9502(m, h<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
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
	Fn9443(m, U)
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
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	Fn9443(m, ad)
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
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	G = af
	goto g
}
func Fn2403(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[27]))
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
	w = Fn9566(m, t, h, 8514542, b)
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
	Fn2376(m, f)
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
	Fn2368(m, c+-20, c+-28, E, F, g)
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
	Fn2368(m, c+-24, c+-32, J, K, g)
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
	V = Fn24383(m, Q, R, S, T, U)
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
	*(*int32)(unsafe.Add(a, _consts[28])) = B
	Fn2384(m, f, 8895340)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn11878(m, j, 8895340, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[28])) = k
	Fn2384(m, f, 9174386)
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
	Fn9443(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
h:
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	Fn2384(m, f, 9174428)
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
	Fn9443(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto o
p:
	Fn9443(m, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
i:
	Fn9443(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
k:
	Fn9443(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, f, t, g, u, v, w, x, y, z, A, h, B int32
	var C, D, i, E, j, F, k, G, l, e, H, b, I, J, K, L int32
	var N, n, O, o, P, Q, R, p, c int32
	var S, T, U, V, W, X int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r != 8 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = Fn2369(m, j+16, F, d+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < l {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if N == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	o = O - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R&64 != 0 {
		goto h
	}
	p = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	c = l1
a:
	m.G0 = d + 16
	return c
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
		c = l0
		goto a
	}
	c = l0
	goto a
b:
	return 0
e:
	Fn11805(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	if z != 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if A == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	c = l0
	goto a
j:
	c = 0
	goto a
k:
	c = l0
	goto a
f:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	if C != 0 {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if D == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	c = l0
	goto a
l:
	c = 0
	goto a
m:
	c = l0
	goto a
g:
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn2376(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	b = Fn9470(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(J)
	S = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	K = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+63)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 219043332096
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11805(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
	goto a
h:
	p = 6
	goto i
}
func Fn3597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, y, z, A, e, f, t, j, B, u, C, ac, D, k, l int32
	var E, n, o, F, G, H, I, J, g, K, p, ad, L, N, c, q int32
	var O, d, r, ae, af, P, ag, ah, ai, v, aj, w, Q, R, S, T int32
	var U, h, V, W, s, X, ak, Y, Z, al, x, aa, ab int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = base.B2i32(i == 0)
	if i == 0 {
		goto h
	}
	z = l2 & 255
	if i == z {
		d = b
		r = y
		goto a
	}
	A = i
	e = b
i:
	f = A & 255
	switch f - 34 {
	case 0, 5:
		goto j
	default:
	}
	if l0 != 0 {
		goto k
	}
l:
	g = 1
b:
	K = g
	p = e
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ad == 0 {
		c = p
		goto c
	}
	L = 1
	N = K - L
	if N != 0 {
		K = N
		p = p + L
		goto m
	}
	c = g + e
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = base.B2i32(q == 0)
	if q == 0 {
		d = c
		r = O
		goto a
	}
	if q != z {
		A = q
		e = c
		goto i
	}
	d = c
	r = O
a:
	if r != 0 {
		goto n
	}
	ah = Fn9500(m, b, d-b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	v = l2 & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == aj {
		goto p
	}
	ab = d
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	return ah
h:
	d = b
	r = y
	goto a
j:
	t = e + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	B = base.B2i32(j == 0)
	if j == 0 {
		n = t
		o = B
		goto d
	}
	if j == f {
		n = t
		o = B
		goto d
	}
	u = t
	C = j
r:
	if C&255 == 92 {
		goto s
	}
t:
	D = 1
u:
	k = D + u
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	E = base.B2i32(l == 0)
	if l == 0 {
		n = k
		o = E
		goto d
	}
	if l != f {
		u = k
		C = l
		goto r
	}
	n = k
	o = E
d:
	c = n + (o ^ 1)
	goto c
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ac == f {
		D = 2
		goto u
	}
	goto t
v:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(F+f))))
	if J == 0 {
		c = e
		goto c
	}
	g = J
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 0 {
		goto v
	}
	G = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H&G != 0 {
		g = G
		goto b
	}
	I = 4
	if H&I != 0 {
		g = I
		goto b
	}
	goto l
n:
	ae = Fn9499(m, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l1)))
		ag = Fn28022(m, P)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1))) = ag + P
		return ae
	}
o:
	return 0
p:
	w = d
f:
	if l0 != 0 {
		goto w
	}
g:
	h = 1
e:
	V = h + w
	W = h
	s = w
x:
	X = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak == X {
		x = s
		aa = X
		goto y
	}
	Y = 1
	Z = W - Y
	if Z != 0 {
		W = Z
		s = s + Y
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	x = V
	aa = al
y:
	if aa&255 == v {
		w = x
		goto f
	}
	ab = x
	goto q
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(Q+v))))
	if U == 0 {
		goto f
	}
	h = U
	goto e
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		goto z
	}
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S&R != 0 {
		h = R
		goto e
	}
	T = 4
	if S&T != 0 {
		h = T
		goto e
	}
	goto g
	goto g
}
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, e, v, w, h, x, y, z, i, A, k, B, C int32
	var c, l, D, n, E, o, p, q, f, g, j, r, F, d, G, H int32
	var I int32
	var J, K int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if t == 0 {
		goto g
	}
	if uint32(l0) <= 2 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	if l0 != 3 {
		goto a
	}
	c = l1
i:
	if c == 0 {
		goto a
	}
	if l0 == 2 {
		q = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = Fn9500(m, l+16, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l0 != 3 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = p
	f = c
	g = n
	j = p
d:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	K = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	d = Fn3699(m, b+8, b+32, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	if d != 0 {
		goto k
	}
	if j != 0 {
		goto e
	}
f:
	Fn9443(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
e:
	Fn9443(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
g:
	Fn9069(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	f = q
	g = 22054432
	j = 1
	goto d
h:
	e = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 775
	*(*int32)(unsafe.Add(a, _consts[46])) = e
	Fn9094(m, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[47])) = 775
	*(*int32)(unsafe.Add(a, _consts[48])) = e
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A == 0 {
		goto a
	}
	k = Fn9499(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	q = k
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[50])) = 775
	*(*int32)(unsafe.Add(a, _consts[51])) = e
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if h == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x == 0 {
		goto a
	}
	y = Fn9499(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto i
j:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = o
	f = c
	g = n
	j = o
	goto d
k:
	switch l0 - 2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = d
	goto f
o:
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[44])) = d
	goto e
}
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var o, t, p, q, h, i, f, g, r, e, d, u, v, w, j, k int32
	var x, y, z, A, b, a, l, s, n int32
	o = *(*int32)(unsafe.Add(c, uint32(l0)))
	t = *(*int32)(unsafe.Add(c, uint32(l1)))
	p = o + t
	if t == 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	q = l2
	h = o
f:
	i = h + 1
	f = int32(*(*int8)(unsafe.Add(c, uint32(h))))
	g = f & 255
	if 0 <= f {
		goto g
	}
	if g == 128 {
		goto h
	}
	if g != 255 {
		goto i
	}
	b = 63733
	a = i
a:
	*(*int32)(unsafe.Add(c, uint32(q))) = b
	l = q + 4
	if uint32(p) <= uint32(a) {
		s = l
		n = a
		goto e
	}
	if uint32(l) < uint32(l2+l3<<2) {
		q = l
		h = a
		goto f
	}
	s = l
	n = a
e:
	*(*int32)(unsafe.Add(c, uint32(l0))) = n
	*(*int32)(unsafe.Add(c, uint32(l1))) = p - n
	return (s - l2) >> 2
d:
	s = l2
	n = o
	goto e
g:
	b = g
	a = i
	goto a
h:
	b = 8364
	a = i
	goto a
i:
	r = -1
	if uint32(p) <= uint32(i) {
		b = r
		a = i
		goto a
	}
	e = h + 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(h)+1)))
	if d == 127 {
		b = r
		a = e
		goto a
	}
	if uint32((d+1)&255) < 65 {
		b = r
		a = e
		goto a
	}
	if 6 <= uint32((f+86)&255) {
		goto j
	}
	if uint32(d) < 161 {
		goto b
	}
k:
	if 4294967287 < uint32(f) {
		goto l
	}
	v = -170
m:
	b = (v+g)*94 + d + 57183
	a = e
	goto a
b:
	w = g*192 + d
	j = w - 24832
	if uint32(j) < 6443 {
		goto c
	}
	k = w - 24768
	if uint32(j) <= 7870 {
		goto n
	}
	if uint32(j) < 16698 {
		goto c
	}
	if uint32(j) <= 16702 {
		goto o
	}
	if 80 < uint32(k-24080) {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(c, uint32(k<<1)+uint32(_consts[54]))))
	b = z
	a = e
	goto a
j:
	if base.B2i32(160 < uint32(d))&base.B2i32(4294967288 <= uint32(f)) != 0 {
		goto k
	}
	if 6 < uint32((f+95)&255) {
		goto b
	}
	if 160 < uint32(d) {
		goto b
	}
	if base.I32_extend8_s(d) < 0 {
		goto p
	}
	u = -64
q:
	b = g*96 + d + u + 43110
	a = e
	goto a
p:
	u = -65
	goto q
l:
	v = -242
	goto m
c:
	A = int32(*(*uint16)(unsafe.Add(c, uint32(j<<1)+uint32(_consts[55]))))
	b = A
	a = e
	goto a
n:
	x = int32(*(*uint16)(unsafe.Add(c, uint32(k<<1)+uint32(_consts[56]))))
	b = x
	a = e
	goto a
o:
	y = int32(*(*uint16)(unsafe.Add(c, uint32(k<<1)+uint32(_consts[57]))))
	b = y
	a = e
	goto a
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, x, y, z, A, B, C, q, ab, ac, D, E, r, s int32
	var t, F, b, c, e, d, G, H, I, J, K, L, u, ad, ae, N int32
	var O, f, P, Q, R, af, ag, ah, v, o, p, S, T, U, V, W int32
	var X, w, ai, aj, Y, Z, g, h, aa, i, j int32
	k = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(k) {
		goto d
	}
	r = n
	s = l
e:
	if l1 == 0 {
		i = r
		j = s
		goto a
	}
	t = l0
	F = l1
	b = r
	c = s
	e = k + 2
f:
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(d) <= 65535 {
		goto g
	}
	if uint32(d) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2906, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	v = e - 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) <= uint32(o-p) {
		g = p
		h = o
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = o - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(v) < uint32(V) {
		goto i
	}
	W = v
j:
	X = W + U
	w = Fn9507(m, S, T, X, 17)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if w == 0 {
		i = p
		j = o
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	Y = 16
	Z = w + Y
	g = Z + (p - aj) - Y
	h = Z + X
c:
	aa = F - 1
	if aa != 0 {
		t = t + 4
		F = aa
		b = g
		c = h
		e = e - 2
		goto f
	}
	i = g
	j = h
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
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
	q = Fn9507(m, x, y, C, 17)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if q == 0 {
		i = n
		j = l
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	D = 16
	E = q + D
	r = E + (n - ac) - D
	s = C + E
	goto e
k:
	B = A
	goto l
b:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	g = b + 2
	h = c
	goto c
h:
	if uint32(c-b) < uint32(e) {
		goto m
	}
	f = b
	P = c
n:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(d)
	Q = int32(uint32(d)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Q)
	R = 8
	af = int32(uint32(d)>>(uint(R)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(af)
	ag = int32(uint32(Q)>>(uint(R)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ag)
	g = f + 4
	h = P
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = c - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(e) < uint32(J) {
		goto o
	}
	K = e
p:
	L = K + I
	u = Fn9507(m, G, H, L, 17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if u == 0 {
		i = b
		j = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	N = 16
	O = u + N
	f = b - ae + O - N
	P = O + L
	goto n
o:
	K = J
	goto p
i:
	W = V
	goto j
}
func Fn3953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, P, Q, R, u, S, T, U, V, W, c, v, X, Y, h int32
	var i, Z, w, j, x, e, f, aa, y, ab, ac, z, k, A, l, g int32
	var ad, B, ae, b, af, C, ag, ah, ai, aj, ak, D, n, al, am, an int32
	var ao, E, ap, aq, ar, as, at, o, p, au, q, F, G, r, H, av int32
	var aw, ax, ay, az, s, I, J, t, K, aA, aB, aC, aD, aE, d, aF int32
	var aG, L, aH, aI int32
	_, _, _, _, _, _, _ = P, U, W, X, ar, aA, aC
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto h
	}
	if 2 <= l2 {
		goto i
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if R == 0 {
		goto k
	}
	W = 25638516
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto l
	}
	h = v
m:
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	w = *(*int32)(unsafe.Add(a, uint32(i+(Z|h)<<2)))
	if w == -1 {
		goto n
	}
	j = w + i
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x == c {
		l = j
		goto c
	}
	e = j
	f = x
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aa != h {
		goto b
	}
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != ab {
		goto b
	}
	ac = Fn28009(m, f+16, c+16, y)
	a = m.M
	if ac == 0 {
		l = e
		goto c
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == -1 {
		goto p
	}
	k = z + i
	A = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if A != c {
		e = k
		f = A
		goto o
	}
	l = k
c:
	g = l
d:
	if g == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[60]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ad != ae {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(B)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+176))
	m.T0[ah].(func(*base.Module, int32))(m, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if aj != 1 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = 0
	al = *(*int32)(unsafe.Add(a, uint32(D)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+208))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, n, n, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, E, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
q:
	aC = 25541260
	aD = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = aD - 1
e:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aE)
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto s
	}
t:
	aI = m.G0
	m.G0 = aI + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = 25541252
	Q = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = Q - 1
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, u, l1)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto r
	}
a:
	return
l:
	X = Fn11774(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = Y
	goto m
n:
	g = 0
	goto d
p:
	g = 0
	goto d
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o < p {
		goto u
	}
	q = p - -64
	F = o + 1
	if F < q {
		goto v
	}
	G = F
w:
	r = q + (p^-1+G)&-64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av == 1 {
		goto x
	}
	ay = Fn9495(m, H, 4, r, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = ay
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = I
	t = s + I<<2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 4
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + K
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	aA = 25541264
	aB = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = aB + K
	goto q
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = o
	t = au
	goto z
v:
	G = q
	goto w
x:
	aw = Fn9496(m, H, 4, r, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = aw
	goto y
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&64 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	L = aG - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	Fn9443(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto t
}
func Fn3997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, r, b, s, t, u, k, v, w, x, g, h, y, z, A, B int32
	var C, D, E, l, F, G, H, I, n, c, J, K, o, p, L, N int32
	var O, P, d, Q, R, S, f, T, U, e, V, q, W, X, i int32
	j = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if t == 8 {
		goto e
	}
	k = j
f:
	v = Fn9566(m, s, k, 8556841, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(B) <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = Fn9493(m, 2, n, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	p = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	O = *(*int32)(unsafe.Add(a, uint32(o)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, p, L, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto c
	}
	f = Fn9495(m, c, 1, d, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U & -513
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
b:
	m.G0 = b + 80
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn11878(m, 0, 8916315, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
c:
	e = Fn9490(m, d&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = d + 1
	if q != 0 {
		goto j
	}
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		i = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X - 1
	i = e
	goto d
j:
	base.MemoryCopy(m, e+16, p, q)
	goto k
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, x, l, y, z, b, e, n, A, o, B, C, D, g, E int32
	var f, F, p, G, H, j, h, I, q, i, r, J, s, K, t, L int32
	var c, u, N, v, O, P, w, Q, R, S, T, U int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(k) <= uint32(d) {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	y = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if uint32(y) <= uint32(d) {
		goto h
	}
i:
	b = l2 + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(n) <= uint32(e) {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	B = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(B) <= uint32(e) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + l2
	Fn4198(m, b, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto c
	}
	if g&1 != 0 {
		goto n
	}
	i = g + l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r | 64
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K & -257
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L & -33
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(u) <= uint32(c) {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	O = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if uint32(O) <= uint32(c) {
		goto s
	}
e:
	w = c + l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	Fn4189(m, w, l1, l2, 3177, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	Fn4202(m, b+28, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	return
t:
	Fn4241(m, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn12165(m, T, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(k+x) {
		goto b
	}
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if uint32(d) < uint32(z) {
		goto b
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(n+A) {
		goto b
	}
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if uint32(e) < uint32(C) {
		goto b
	}
	goto m
a:
	return
n:
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	f = E + g&-2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if F != 0 {
		goto u
	}
	p = Fn4243(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == p {
		goto v
	}
	q = p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	goto c
v:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = H + 17
	h = Fn4227(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	if j != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(h))) = 2018634629121
	q = h
	goto w
x:
	base.MemoryCopy(m, h, f, j)
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r | 320
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c) <= uint32(u+N) {
		goto d
	}
	goto r
s:
	P = *(*int32)(unsafe.Add(a, uint32(v)+132))
	if uint32(c) < uint32(P) {
		goto d
	}
	goto e
	goto e
}
func Fn4638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, k, O, P, u, Q, R, f, b, S, T, g, U, v, V, l int32
	var n, w, x, y, h, z, i, A, W, o, X, Y, Z, p, aa, ab int32
	var B, ac, ad, ae, C, af, D, E, ag, F, G, H, ah, ai, I, j int32
	var q, aj, c, e, ak, al, J, am, an, K, r, ao, ap, aq, s, ar int32
	var as, at, L, d, N, au int32
	_ = ap
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto h
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[69]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto i
	}
	o = b
j:
	if o == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, Y+16, 0, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
l:
	N = 0
	Fn11878(m, N, 8479709, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
e:
	q = I + 16
	aj = m.G0
	c = aj - 144
	m.G0 = c
	e = -1
	if j == 0 {
		d = e
		goto b
	}
	if q == 0 {
		d = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if ak != 0 {
		d = e
		goto b
	}
	al = Fn28015(m, q, 8632298)
	a = m.M
	if al == 0 {
		goto m
	}
	r = q
n:
	ao = Fn28022(m, r)
	a = m.M
	if uint32(ao-101) < 4294967167 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	ap = Fn27382(m, c+16, 24331936, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = Fn27164(m, j, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if s == 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+28))
	Fn27143(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 1 {
		goto o
	}
	L = 0
p:
	d = L
b:
	m.G0 = c + 144
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
f:
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	H = 0
	Fn8929(m, H, 8192, 8911708, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if G == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G-16)))
	I = F
	j = ai
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(af-16)))
	if D != 0 {
		I = C
		j = D
		goto e
	}
	E = 0
	Fn11878(m, E, 8916859, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
q:
	Fn9529(m, 1, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
h:
	if t != 1 {
		goto q
	}
	k = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto r
	}
	u = Fn9547(m, k, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u != 0 {
		F = u
		goto f
	}
	Fn9530(m, 9, 1, 0, 4, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
r:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	F = P
	goto f
a:
	return
c:
	p = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto s
	}
	B = Fn9547(m, p, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B != 0 {
		C = B
		goto g
	}
	Fn9530(m, 9, 2, 0, 4, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
i:
	if b == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if g == b {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto t
	}
	y = g
u:
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == b)
	if h == b {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto u
	}
	i = z
d:
	A = i
v:
	if A != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	o = W
	goto j
t:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = V
	n = v - 1
x:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(w == b)
	if w == b {
		i = x
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto x
	}
	i = x
	goto d
w:
	A = 0
	goto v
k:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
s:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ab
	goto g
m:
	J = Fn27370(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 41 < uint32(J) {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(J<<3)+uint32(_consts[71])))
	K = an
z:
	r = K
	goto n
y:
	K = 9357320
	goto z
o:
	L = -1
	goto p
}
func Fn4641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, e, q, j, L, N, r, O, P, f, b, Q, R, g, S, s int32
	var T, k, l, t, u, v, h, w, i, x, U, n, V, W, X, o int32
	var Y, Z, y, aa, ab, ac, z, ad, A, B, ae, C, D, E, af, ag int32
	var d, F, G, ah, ai, aj, ak, al, p, c, am, an, H, ao, I, J int32
	var ap, aq int32
	K = m.G0
	e = K - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 2 {
		goto j
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[69]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 8 {
		goto k
	}
	n = b
l:
	if n == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, W+16, 0, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn9443(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
p:
	J = 0
	Fn11878(m, J, 8479709, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	G = F + 16
	ah = Fn28022(m, G)
	a = m.M
	ai = Fn27174(m, d, G, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < ai {
		goto n
	}
	if d == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+732))
	if ak == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+724))
	p = al
g:
	c = Fn4572(m, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 16
	Fn8929(m, 0, 2, 8576053, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto c
	}
	if H&128 == 0 {
		goto o
	}
	Fn28045(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	E = 0
	Fn8929(m, E, 8192, 8911708, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D-16)))
	d = ag
	F = C
	goto f
i:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	if A != 0 {
		d = A
		F = z
		goto f
	}
	B = 0
	Fn11878(m, B, 8916859, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	Fn9529(m, 1, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	if q != 1 {
		goto s
	}
	j = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto t
	}
	r = Fn9547(m, j, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 0 {
		C = r
		goto h
	}
	Fn9530(m, 9, 1, 0, 4, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	C = N
	goto h
a:
	return
d:
	o = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 6 {
		goto u
	}
	y = Fn9547(m, o, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto i
	}
	Fn9530(m, 9, 2, 0, 4, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
k:
	if b == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if g == b {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S&1 != 0 {
		goto v
	}
	v = g
w:
	h = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(h == b)
	if h == b {
		i = w
		goto e
	}
	if h != 0 {
		v = h
		goto w
	}
	i = w
e:
	x = i
x:
	if x != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[69]))
	n = U
	goto l
v:
	s = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if s == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = T
	l = s - 1
z:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = base.B2i32(t == b)
	if t == b {
		i = u
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto z
	}
	i = u
	goto e
y:
	x = 0
	goto x
m:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
u:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	z = Z
	goto i
q:
	p = 9328803
	goto g
r:
	p = 9303208
	goto g
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, K, b, r, L, s, N, t, O, u, v, w, x, P, e, y int32
	var Q, R, z, S, A, c, B, f, C, T, U, V, g, D, E, F int32
	var W, X, G, Y, Z, d, h, aa, l, ab, n, H, i, ac, I, o int32
	var j, p, ad, ae, af, J, ag, ah, q int32
	k = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != r {
		goto e
	}
	t = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 7 {
		goto f
	}
	u = 9
	v = t
	w = 6
	x = 1
g:
	Fn9530(m, u, x, 0, w, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = -1
b:
	m.G0 = b + 16
	return q
f:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y == 0 {
		q = -1
		goto b
	}
	Q = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, y<<1, l2, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z != 0 {
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	q = 0
	goto b
e:
	s = 1
	Fn9529(m, s, s)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		u = r
		v = k
		w = k
		x = 0
		goto g
	}
a:
	return 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = 0
	c = S
	B = A
	f = A
	C = z
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T&4 != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = U
	D = V
	E = f
	F = c + 24
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch W {
	case 0:
		goto m
	default:
		G = c
	case 10:
		goto n
	}
o:
	if g != 0 {
		goto p
	}
	Z = m.G0
	d = Z - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	h = Fn9116(m, d+16, 64, 8963206, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if l == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = ab + h
	H = 1
	i = Fn9498(m, n+H, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	o = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if o != 0 {
		goto r
	}
s:
	if h == 0 {
		j = i
		p = n
		goto c
	}
	base.MemoryCopy(m, i+o, d+16, h)
	j = i
	p = n
c:
	Fn5446(m, b, j, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l != 0 {
		goto t
	}
d:
	m.G0 = d + 80
u:
	Fn5483(m, b, G, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	J = C - 1
	if J != 0 {
		c = F
		B = g
		f = E
		C = J
		goto j
	}
	goto i
k:
	g = B
	D = f
	E = f + 1
	F = c + 16
	goto l
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	G = X + 8
	goto o
p:
	Fn5486(m, b, g, l1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
q:
	j = d + 16
	p = h
	goto c
r:
	base.MemoryCopy(m, i, I+16, o)
	goto s
t:
	Fn9443(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5578(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn5550(m, E)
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
	Fn8929(m, t, 2, 8839801, t)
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
	Fn5574(m, d, h+12)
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
	c = Fn9490(m, v&-8+24)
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
	O = Fn5476(m, d, 0, b+12, 9084122, 9053415, b)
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
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn5451(m, d, S, O)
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
	Fn8929(m, z, 2, 8596610, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, X)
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
	u = 22814576
	goto l
m:
	base.MemoryCopy(m, w, u, f)
	goto n
o:
	base.MemoryCopy(m, f+w, l1+o, k)
	goto p
q:
	Fn28045(m, c)
	a = m.M
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, Z)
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
	Fn9443(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = 0
	goto i
r:
	g = Fn5463(m, d, b+8)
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
	Fn9443(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6128(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9547(m, i, y)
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
	Fn9530(m, B, C, 0, D, A)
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
	l = Fn10044(m, j)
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
	Fn11805(m, F)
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
	Fn9530(m, s, r, 0, u, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
q:
	q = 1
	Fn9529(m, q, q)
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
	Fn9529(m, w, w)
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
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	ad = Fn10008(m, ac, -1, 8440695, d)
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
func Fn6333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, i, r, s, t, u, v, w, x, y, z, c int32
	var j, f, A, g, B, k, C, D, E, F, G, d, h, H, I, l int32
	var J, K, e, L, N int32
	_, _ = s, x
	n = m.G0
	b = n - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	p = Fn9565(m, o, 9291181, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	if r == 2 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if v != 1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if w&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9122862
	x = Fn9116(m, b+48, 256, 8462247, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn6320(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 304
	return
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	d = i
d:
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	if h == 0 {
		e = d
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if H&64 != 0 {
		e = d
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		e = d
		goto e
	}
	Fn9443(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = K
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[73])) = e
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9122862
	s = Fn9116(m, b+48, 256, 8776953, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn6322(m, 2, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	j = c + 16
	f = Fn28022(m, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	d = i
	goto d
k:
	g = Fn9490(m, f&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	k = g + 16
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = D
	goto d
m:
	base.MemoryCopy(m, k, j, f)
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	d = i
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto j
}
func Fn6441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, c, o, p, d, e, q, r, s int32
	var f, t, u, v, w int32
	g = m.G0
	b = g - 352
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	base.MemoryFill(m, b+20, int32(0), int32(332))
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8469116, 16, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 22854224
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = Fn9623(m, b+20, 0, 536870912)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn9624(m, c, 3, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 4920
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 4921
	d = 25551964
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = d
	base.MemoryCopy(m, d, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[82])) = 4922
	*(*int32)(unsafe.Add(a, _consts[83])) = 4923
	*(*int32)(unsafe.Add(a, _consts[84])) = 4924
	*(*int32)(unsafe.Add(a, _consts[85])) = 4925
	*(*int32)(unsafe.Add(a, _consts[86])) = 4926
	*(*int32)(unsafe.Add(a, _consts[87])) = 4927
	*(*int32)(unsafe.Add(a, _consts[88])) = 4928
	*(*int32)(unsafe.Add(a, _consts[89])) = 4929
	*(*int32)(unsafe.Add(a, _consts[90])) = 4930
	*(*int32)(unsafe.Add(a, _consts[91])) = 4931
	*(*int32)(unsafe.Add(a, _consts[92])) = 4932
	*(*int32)(unsafe.Add(a, _consts[93])) = 4933
	*(*int32)(unsafe.Add(a, _consts[94])) = 4934
	*(*int32)(unsafe.Add(a, _consts[95])) = 72
	*(*int32)(unsafe.Add(a, _consts[96])) = 4935
	*(*int32)(unsafe.Add(a, _consts[97])) = 4936
	*(*int32)(unsafe.Add(a, _consts[98])) = 4937
	e = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = e
	base.MemoryFill(m, b+20, e, int32(332))
	q = *(*int32)(unsafe.Add(a, _consts[80]))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8586916, 17, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = Fn9623(m, b+20, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = t
	v = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn395(m, v, 4938)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 352
		return 0
	}
a:
	return 0
}
func Fn6490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, b, p, y, z, A, B, C, q, D, E, F, j, G, H int32
	var I, r, J, K, L, N, O, P, c, Q, R, S, T, U, k, s int32
	var t, g, l, V, W, n, u, X, Y, Z, d, v, w, aa, h, f int32
	var ab, i, ac, ad, ae, x, af int32
	_, _, _ = E, H, O
	o = 0
	e = m.G0
	b = (e - 448) & -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	p = 32
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 56
	z = Fn9565(m, y, 8703148, b+p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(q-65) <= 4294967246 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto b
	}
	if 4294967246 < uint32(j-65) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	H = Fn9987(m, G, 8736253, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = e
		return
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn6481(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = e
	return
f:
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	E = Fn9987(m, D, 8736410, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = e
	return
b:
	r = b - -64
	base.MemoryFill(m, r, int32(0), int32(384))
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = Fn27418(m, r, J, j, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = U + 448
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) < uint32(s) {
		goto i
	}
	t = k
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g != 0 {
		goto k
	}
	X = Fn9452(m, c, 18)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1649267441664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = 16
	w = b - -64
	base.MemoryCopy(m, d+v, w, int32(384))
	aa = m.G0
	h = aa - v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	f = 0
l:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+f))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+f+1))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ad+f+2))) = uint8(i)
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ae+f+3))) = uint8(i)
	x = f + 4
	if 384 != x {
		f = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(af)
	m.G0 = e
	return
g:
	N = *(*int32)(unsafe.Add(a, _consts[101]))
	O = Fn9987(m, N, 8591181, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = e
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+208))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, 448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto c
i:
	t = s
	goto j
m:
	Fn9440(m, 8904480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	d = g
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)+444))
	n = V ^ (W ^ (g + 444))
	u = 8
	if l != int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(n, u) {
		goto m
	}
	goto d
	goto d
}
func Fn6719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, h, N, O, l, r, n, y, P, z, Q, s, R, A, t, u int32
	var v, S, o, B, C, D, E, b, T, i, U, F, V, W, c, X int32
	var Y, d, e, w, x, G, H, j, k, Z, I, aa, J, p, f, q int32
	var ab, ac, g, ad, ae, K, af int32
	L = m.G0
	h = L - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = l - 4152
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	if n == 0 {
		goto j
	}
	z = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l-4148)))
	if Q != z {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l-4128)))
	if s == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 23127440 {
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	t = h + 12
	u = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if u == A {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if v == 0 {
		goto e
	}
	if t == 0 {
		D = v
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+60))
	B = S
	C = v
l:
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	D = C
k:
	E = D
m:
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b == 0 {
		goto n
	}
	i = Fn9490(m, b&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	F = i + 16
	if b != 0 {
		goto o
	}
p:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b+F))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	d = i
	e = W
f:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == w {
		p = d
		f = e
		q = w
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(G) <= uint32(x) {
		p = d
		f = e
		q = w
		goto d
	}
	H = x + 1
	j = G - H
	k = Fn9490(m, j&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	I = k + 16
	if j != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(j+I))) = uint8(aa)
	g = d
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ad&64 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	K = ae - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
a:
	m.G0 = h + 16
	return
i:
	Fn9528(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto a
	}
b:
	return
j:
	y = 0
	Fn11878(m, y, 8895340, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ab&64 != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	if q != 0 {
		goto a
	}
	g = p
	goto g
h:
	p = 0
	f = J
	q = z
	goto d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l-4160)))
	if c == 0 {
		J = n
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		d = c
		e = n
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	d = c
	e = n
	goto f
e:
	o = 0
	if t == o {
		E = o
		goto m
	}
	B = o
	C = o
	goto l
n:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	J = T
	goto h
o:
	base.MemoryCopy(m, F, E, b)
	goto p
q:
	base.MemoryCopy(m, I, e+H+16, j)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	if q == 0 {
		g = p
		goto g
	}
	goto a
	goto a
}
func Fn6863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, e, D, E, F, d, G, n, H, I, g, f, o, J, K int32
	var L, p, j, q, N, c, r, s, O, P, h, t, Q, u, v, w int32
	var R, k, x, S, i, T, U, y, V, W, X, z, Y, Z, aa, ab int32
	var A, l, ac, ad, ae, af, ag, B, ah, ai, aj int32
	var ak int64
	_ = aa
	C = m.G0
	b = C - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	E = Fn9565(m, D, 8745616, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	d = e - 16
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G != 0 {
		goto b
	}
	n = e - 8
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 0
b:
	m.G0 = b + 32
	return
a:
	return
f:
	f = e - 12
	o = Fn9504(m, g, 16, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	K = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if q == p {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = N
	r = 0
	s = q
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if O&4 != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = P
	t = c + 24
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q == 0 {
		goto d
	}
	if h == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if X != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = Fn11291(m, Z, h, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	A = s - 1
	if A != 0 {
		c = t
		r = h
		s = A
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == g {
		goto m
	}
	if l == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = Fn9491(m, ac, l<<4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = ad
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9573(m, e, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn11805(m, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9443(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	goto n
h:
	h = r
	t = c + 16
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		i = c
		goto e
	}
	if u&255 == 10 {
		goto o
	}
	k = c
p:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	i = k
e:
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	y = T + U<<4
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(y))) = ak
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
	goto d
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if R == 0 {
		i = w
		goto e
	}
	k = w
	goto p
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	goto l
}
func Fn7307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, p, W, q, X, r, i, Y, s, Z, t, u, v, w, aa int32
	var j, ab, d, ac, ad, k, ae, e, af, x, ag, y, ah, z, A, ai int32
	var l, aj, f, ak, B, n int32
	var al, o, g float64
	var C, D, E, F, G, H, I, am, J, an, ao, K, ap, aq, h, L int64
	var N, ar, O, P, Q, R, as, at, au, S, T, U, V, av int64
	_ = ac
	c = m.G0
	b = c + -64
	m.G0 = b
	p = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != p {
		goto e
	}
	i = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 5 {
		goto f
	}
	s = 1
	o = Fn9556(m, i, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		g = o
		goto c
	}
	t = s
	u = i
	v = 9
	w = 20
g:
	Fn9530(m, v, t, 0, w, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	j = c + -32
	ab = m.G0
	d = ab - 16
	m.G0 = d
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	k = c + -16
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[103]))
	x = Fn27780(m, af, 1, e+8)
	a = m.M
	if x != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	am = G - I*H
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(am)
k:
	m.G0 = e + 16
	if base.F64_le(g, float64(1.8446744073e+10))&base.F64_ge(g, float64(0)) == 0 {
		goto l
	}
	J = base.I64_trunc_sat_f64_u(base.F64_mul(g, float64(1e+09)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	K = an*1000 + ao*1000000000
	if uint64(J) < uint64(K) {
		goto m
	}
	ap = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	h = J - K
	L = 1000000000
	N = base.I64_div_u_s(h, L)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	ar = h - N*L
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(ar)
	z = Fn27774(m, c+-48)
	a = m.M
	if z != 0 {
		goto n
	}
	A = 0
o:
	if A == 0 {
		goto d
	}
p:
	ai = *(*int32)(unsafe.Add(a, _consts[104]))
	if ai != 27 {
		goto q
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	l = c + -16
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[103]))
	B = Fn27780(m, ak, 1, f+8)
	a = m.M
	if B != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Q = 1000000000
	R = base.I64_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(l))) = R
	as = P - R*Q
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(as)
s:
	m.G0 = f + 16
	at = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	S = at - ap + (au-aq)*1000000000
	if uint64(h) <= uint64(S) {
		goto d
	}
	T = h - S
	U = 1000000000
	V = base.I64_div_u_s(T, U)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	av = T - V*U
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(av)
	n = Fn27774(m, c+-48)
	a = m.M
	if n != 0 {
		goto t
	}
u:
	if n != 0 {
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		r = 0
		t = r
		u = 0
		v = p
		w = r
		goto g
	}
a:
	return
f:
	al = *(*float64)(unsafe.Add(a, uint32(i)))
	g = al
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ac = Fn27780(m, 0, 1000, d+8)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(d)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(j))) = E
	ad = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(ad)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 18446744073
	Fn9538(m, 1, 8429425, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	y = 0
	Fn8929(m, y, 2, 8821071, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[104])) = z
	A = -1
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[104])) = B
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[104])) = n
	goto u
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[105])))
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
func Fn7518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, O, x, P, p, Q, R, y, z, S, q, A, T, r, s, t int32
	var u, U, B, V, d, e, W, b, X, f, C, Y, D, E, F, g int32
	var c, G, H, Z, I, aa, h, v, J, ab, ac, ad, w, ae, i, K int32
	var L, j, k, af, N, ag, l, n, ah, ai, aj, ak, al, am int32
	var an, ao int64
	o = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 2 {
		goto e
	}
	p = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 6 {
		goto f
	}
	y = 1
	z = Fn9547(m, p, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z != 0 {
		q = z
		goto c
	}
	r = 4
	s = p
	t = y
	u = 9
d:
	Fn9530(m, u, t, 0, r, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
g:
	B = 16
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = Fn9493(m, W, B, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f == 0 {
		l = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f != 1 {
		goto h
	}
	j = d
	k = C
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if af == 0 {
		l = j
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(k)))
	N = b + j<<4
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(N))) = ao
	l = j + 1
b:
	n = Fn7514(m, q+B, V, b, l, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if n != 0 {
		goto j
	}
k:
	return
e:
	x = 2
	Fn9529(m, x, x)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = o
		s = o
		t = o
		u = 1
		goto d
	}
a:
	return
c:
	A = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 7 {
		goto g
	}
	r = 6
	s = A
	t = 2
	u = 9
	goto d
f:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	q = R
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = 1
	E = Y << (uint(D) % 32) & 8
	F = E ^ 24
	g = d
	c = C
	G = f & -2
l:
	H = c + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if Z != 0 {
		goto m
	}
	h = g
n:
	v = c + (0 - E)
	J = v + 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ab != 0 {
		goto o
	}
	i = h
p:
	K = c + F + F
	L = G - 2
	if L != 0 {
		g = i
		c = K
		G = L
		goto l
	}
	if f&D == 0 {
		l = i
		goto b
	}
	j = i
	k = K
	goto i
m:
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	I = b + g<<4
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	h = g + 1
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(v+24)))
	ad = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = b + h<<4
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	i = h + 1
	goto p
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = Fn8990(m, n+16, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9443(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto k
}
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, E, h, b, F, G, p, d, q, e, H, r, I, J, i, j int32
	var K, L, ag, N, O, k, s, P, Q, ah, R, ai, t, u, v, w int32
	var S, T, U, aj, V, l, x, W, X, ak, Y, al, Z, aa, ab, am int32
	var f, y, z, A, ac, ad, ae, an, B, C, ao, c, ap, n, D, aq int32
	var g, af int32
	o = Fn28022(m, l2)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto e
	}
f:
	return
e:
	h = E
	b = l1
g:
	if o == 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F == 0 {
		goto i
	}
	G = 1
	p = b + G
	d = l2
	q = o - G
	e = F
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e != H {
		i = d
		j = e
		goto c
	}
	if H == 0 {
		i = d
		j = e
		goto c
	}
	if q == 0 {
		i = d
		j = e
		goto c
	}
	r = 1
	I = d + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J != 0 {
		p = p + r
		d = I
		q = q - r
		e = J
		goto j
	}
	i = I
	j = 0
c:
	K = i
	L = j
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = L - ag
l:
	if N != 0 {
		goto m
	}
	t = b + o
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 9 {
		goto d
	}
	if u == 32 {
		goto d
	}
	if u != 58 {
		goto o
	}
	v = h
	w = b
p:
	S = v & 255
	if int32(1)<<(uint(S)%32)&9217 != 0 {
		goto q
	}
	T = 0
r:
	if T != 0 {
		goto s
	}
	U = w + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	v = aj
	w = U
	goto p
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if af != 0 {
		h = af
		b = g
		goto g
	}
	goto f
h:
	N = 0
	goto l
i:
	K = l2
	L = 0
	goto k
m:
	O = h
	k = b
t:
	s = O & 255
	if int32(1)<<(uint(s)%32)&9217 != 0 {
		goto u
	}
	P = 0
v:
	if P == 0 {
		goto w
	}
	R = base.B2i32(s == 13)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R+k))))
	g = k + (R + base.B2i32(ai == 10))
	goto b
u:
	P = base.B2i32(uint32(s) <= 13)
	goto v
w:
	Q = k + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	O = ah
	k = Q
	goto t
s:
	Z = v
	aa = w
x:
	ab = aa + base.B2i32(Z&255 == 13)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	f = ab + base.B2i32(am == 10)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch y {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8:
		c = b
		goto a
	case 9:
		goto z
	default:
	}
	if y != 32 {
		c = b
		goto a
	}
z:
	z = y
	A = f
A:
	ac = z & 255
	if int32(1)<<(uint(ac)%32)&9217 != 0 {
		goto B
	}
	ad = 0
C:
	if ad != 0 {
		Z = z
		aa = A
		goto x
	}
	ae = A + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	z = an
	A = ae
	goto A
o:
	V = h
	l = b
D:
	x = V & 255
	if int32(1)<<(uint(x)%32)&9217 != 0 {
		goto E
	}
	W = 0
F:
	if W == 0 {
		goto G
	}
	Y = base.B2i32(x == 13)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Y+l))))
	g = l + (Y + base.B2i32(al == 10))
	goto b
d:
	t = t + 1
	goto n
q:
	T = base.B2i32(uint32(S) <= 13)
	goto r
E:
	W = base.B2i32(uint32(x) <= 13)
	goto F
G:
	X = l + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	V = ak
	l = X
	goto D
a:
	ap = Fn28022(m, f)
	a = m.M
	n = ap + 1
	D = 0
	aq = base.B2i32(n == D)
	if aq == D {
		goto H
	}
I:
	if n == D {
		g = c
		goto b
	}
	base.MemoryCopy(m, c, f, n)
	g = c
	goto b
J:
	if uint32(b) <= uint32(l1) {
		c = b
		goto a
	}
	B = b
K:
	C = B - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch ao - 10 {
	case 0, 3:
		goto L
	default:
		c = B
		goto a
	}
y:
	goto J
B:
	ad = base.B2i32(uint32(ac) <= 13)
	goto C
M:
	c = l1
	goto a
L:
	if uint32(l1) < uint32(C) {
		B = C
		goto K
	}
	goto M
H:
	base.MemoryCopy(m, l0+(c-l1), l0+(f-l1), n)
	goto I
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, Q, d, s, t, R, l, S, T, U, V, W, i, u, X, Y int32
	var Z, n, v, w, aa, f, o, ab, ac, ad, x, y, z, j, g, A int32
	var ae, B, C, af, D, ag, E, ah, F, ai, aj, ak, p, G, q, H int32
	var k, al, e, am, an, ao, I, J, ap, K, aq, ar, as, L, at, au int32
	var av, aw, ax, ay, az, N, aA, aB, aC, r, O, h, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, P, b int32
	var aM int64
	_ = R
	c = 23096680
	Q = m.G0
	d = Q - 96
	m.G0 = d
	s = 2
	if l0 == 0 {
		b = s
		goto a
	}
	t = 0
	if base.B2i32(l1 == t) == base.B2i32(l2 != t) {
		b = s
		goto a
	}
	R = 23096680
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[106]))
	if S == 0 {
		i = l
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	if T == 0 {
		i = l
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[108]))
	if U == 0 {
		i = l
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	if V == 0 {
		i = l
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	i = base.B2i32(W != 0)
d:
	if i != 1 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	A = Fn8231(m, l0, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if A != 0 {
		b = A
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = B
	b = B
a:
	m.G0 = d + 96
	return b
m:
	b = 10
	goto a
o:
	C = Fn8231(m, l0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if C != 0 {
		b = C
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = D
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ag == D {
		goto p
	}
q:
	if l0 == 0 {
		goto r
	}
	F = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		p = F
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		p = F
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(ak != 0)
g:
	G = p
s:
	if G == 1 {
		goto t
	}
	if l1 != l2 {
		q = l1
		goto h
	}
	b = 0
	goto a
n:
	if l0 == 0 {
		goto u
	}
	u = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		n = u
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		n = u
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = base.B2i32(Z != 0)
i:
	v = n
v:
	if l1 == 0 {
		goto w
	}
	if l2 == 0 {
		goto x
	}
	w = 1
	if v != w {
		goto j
	}
	if uint32(l2) <= uint32(l1) {
		goto y
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 47 {
		goto j
	}
	g = 0
c:
	if g != 0 {
		goto o
	}
	b = 1
	goto a
u:
	v = 0
	goto v
w:
	g = 0
	goto c
x:
	g = 0
	goto c
j:
	if uint32(l2) <= uint32(l1) {
		j = w
		goto e
	}
	f = l1
z:
	o = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ab - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		x = f
		goto k
	default:
		j = o
	case 4:
		goto A
	}
e:
	g = j
	goto c
y:
	g = 0
	goto c
B:
	j = y
	goto e
k:
	y = 1
	z = x + y
	if uint32(z) < uint32(l2) {
		f = z
		goto z
	}
	goto B
A:
	if l2-f < 3 {
		goto C
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ac - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto D
	default:
		j = o
		goto e
	}
C:
	g = 0
	goto c
D:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch ad - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		x = f + 2
		goto k
	default:
		j = o
		goto e
	}
b:
	return 0
p:
	E = Fn8263(m, l0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		b = E
		goto a
	}
	goto q
h:
	H = 3
	k = l2 - q
	if 4294967291 < uint32(k) {
		b = H
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[106]))
	e = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, k+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if e == 0 {
		b = H
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(an)
	ao = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ao)
	I = e + 3
	if k != 0 {
		goto E
	}
F:
	J = k + I
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ap)
	K = Fn8273(m, d+12, e, J, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if K != 0 {
		goto G
	}
	L = Fn8263(m, d+12, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if L != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aM = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	Fn8272(m, d+12, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ay].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if l0 == 0 {
		goto I
	}
	N = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 0 {
		r = N
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB != 0 {
		r = N
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = base.B2i32(aC != 0)
l:
	O = r
J:
	if O == 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aD != aE {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[aG].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
f:
	aI = Fn8241(m, l0, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto K
	}
	aK = Fn8242(m, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto L
	}
	P = 3
M:
	b = P
	goto a
r:
	G = 0
	goto s
t:
	q = l1 + 1
	goto h
E:
	base.MemoryCopy(m, I, q, k)
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ar].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	b = K
	goto a
H:
	Fn8272(m, d+12, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[av].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b = L
	goto a
I:
	O = 0
	goto J
K:
	b = 3
	goto a
L:
	P = 0
	goto M
}
func Fn8346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, ag, ah, ai, aj, l, I, J, K, ak, L, N, al, am, an int32
	var O, c, ao, ap, e, aq, ar, as, at, au, P, av, aw, ax, ay, u int32
	var az, aA, aB, aC, v, aD, w, aE, aF, aG, aH, Q, n, x, R, y int32
	var S, z, f, g, A, aI, aJ, T, U, V, o, p, aK, aL, aM, W int32
	var B, X, C, h, i, D, aN, aO, Y, Z, aa, q, r, aP, aQ, aR int32
	var ab, E, ac, F, j, k, G, aS, aT, ad, ae, af, s, t, aU, aV int32
	var aW, H, aX, aY, aZ, a0, a1, a2 int32
	d = m.G0
	b = d + -64
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + -12
	ai = Fn9565(m, ag, 8389722, d+-32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if uint32(I-2) < 3 {
		goto h
	}
	if I == 6 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if J == 10 {
		goto n
	}
	L = l
	N = J
o:
	switch N&255 - 2 {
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
		O = 8710982
	}
C:
	c = O
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8929(m, 0, 2, 8680482, d+-48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch aq - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	default:
	}
	Fn9538(m, 2, 8470332, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
p:
	O = 8705109
	goto C
w:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493992
	goto b
A:
	c = 8896023
	goto b
z:
	c = 8891287
	goto b
t:
	c = 8414685
	goto b
y:
	c = 8839066
	goto b
x:
	c = 8839331
	goto b
v:
	c = 8869551
	goto b
s:
	c = 8758555
	goto b
r:
	c = 8494133
	goto b
q:
	c = 8459864
	goto b
u:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = an + 16
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ak
	goto o
I:
	Fn9538(m, 3, 8762968, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = Fn11668(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(a0)
	goto d
E:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aE != 6 {
		goto J
	}
	Q = w
K:
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = n + 16
	R = 9206933
	y = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S == y {
		o = R
		p = y
		goto e
	}
	z = n + 17
	f = R
	g = S
L:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		goto M
	}
	if g == A {
		goto i
	}
	aI = Fn27873(m, g)
	a = m.M
	aJ = Fn27873(m, A)
	a = m.M
	if aI == aJ {
		goto i
	}
	o = f
	p = g
e:
	aK = Fn27873(m, p)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aM = Fn27873(m, aL)
	a = m.M
	if aK-aM == 0 {
		H = 23098464
		goto j
	}
	W = 9090209
	B = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X == B {
		q = W
		r = B
		goto f
	}
	C = n + 17
	h = W
	i = X
N:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		goto O
	}
	if i == D {
		goto k
	}
	aN = Fn27873(m, i)
	a = m.M
	aO = Fn27873(m, D)
	a = m.M
	if aN == aO {
		goto k
	}
	q = h
	r = i
f:
	aP = Fn27873(m, r)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aR = Fn27873(m, aQ)
	a = m.M
	if aP-aR == 0 {
		H = 23098476
		goto j
	}
	ab = 9165880
	E = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ac == E {
		s = ab
		t = E
		goto g
	}
	F = n + 17
	j = ab
	k = ac
P:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G == 0 {
		goto Q
	}
	if k == G {
		goto l
	}
	aS = Fn27873(m, k)
	a = m.M
	aT = Fn27873(m, G)
	a = m.M
	if aS == aT {
		goto l
	}
	s = j
	t = k
g:
	aU = Fn27873(m, t)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aW = Fn27873(m, aV)
	a = m.M
	if aU-aW != 0 {
		goto I
	}
	H = 23098488
j:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e-276))) = aX
	goto d
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if az == 4 {
		goto R
	}
	aB = Fn11642(m, u, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = aB
S:
	if 0 <= v {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn8929(m, 0, 2, 9023259, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
H:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e-10))))
	if au == 1 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = Fn11668(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-9))) = uint8(ax)
	goto d
G:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	as = Fn11668(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-11))) = uint8(as)
	goto d
U:
	P = 0
	Fn11878(m, P, 8754602, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
R:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aA
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e-28))) = v
	goto d
J:
	aF = Fn11649(m, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Q = aH
	goto K
V:
	o = U
	p = y
	goto e
M:
	o = f
	p = g
	goto e
i:
	T = 1
	U = f + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != 0 {
		z = z + T
		f = U
		g = V
		goto L
	}
	goto V
W:
	q = Z
	r = B
	goto f
O:
	q = h
	r = i
	goto f
k:
	Y = 1
	Z = h + Y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa != 0 {
		C = C + Y
		h = Z
		i = aa
		goto N
	}
	goto W
m:
	s = ae
	t = E
	goto g
Q:
	s = j
	t = k
	goto g
l:
	ad = 1
	ae = j + ad
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if af != 0 {
		F = F + ad
		j = ae
		k = af
		goto P
	}
	goto m
	goto m
}
func Fn8398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, x, y, z, A, b, o, B, C, c, p, D, E, q, l int32
	var F, G, H, I, J, K, L, N, e, n, g, O, r, P, j, Q int32
	var R, s, S, T, U, V, W, X, Y, k, d, h, f, Z, aa, t int32
	var ab, u, v, ac, ad, ae, af int32
	_ = X
	i = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < i {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if b == 0 {
		goto f
	}
	if b == 0 {
		k = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		k = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		n = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C == 0 {
		k = i
		goto b
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(p)+212))
	if 1 < D {
		e = c
		goto c
	}
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E != 0 {
		n = c
		goto d
	}
	q = c
l:
	l = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if F == 0 {
		q = l
		goto l
	}
	e = c
c:
	if e != 0 {
		n = e
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	h = Fn28022(m, d)
	a = m.M
	f = Fn9504(m, h, 1, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if h != 0 {
		goto n
	}
o:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+t))) = uint8(ab)
	u = f
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ac].(func(*base.Module, int32))(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	af = m.G0
	m.G0 = af + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9528(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
b:
	d = k
	goto e
d:
	g = Fn12662(m, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	Fn12809(m, b, g, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if s != 0 {
		goto s
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = Fn12201(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn12663(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = V
	goto b
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = N
	goto c
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G < H {
		e = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I == 3 {
		e = c
		goto c
	}
	J = Fn12797(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != 3 {
		goto k
	}
	goto u
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto v
	}
	j = 0
	Fn12269(m, j, j, j, 1, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
v:
	Fn12391(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12392(m, S, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aa
	v = 6
	goto p
n:
	base.MemoryCopy(m, t, d, h)
	goto o
}
func Fn8558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	C = Fn28014(m, l1, B)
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if D != 0 {
		goto k
	}
	G = l1
l:
	o = G
	p = 0
c:
	af = Fn27873(m, p)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ah = Fn27873(m, ag)
	a = m.M
	H = Fn28022(m, n)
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
	f = Fn28022(m, q)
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
	g = Fn7859(m, q, r, y, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn8912(m, d+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto q
	}
	K = 16
	b = Fn27663(m, d+K, K, d+12)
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
	L = 8629524
	N = 8878296
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aq = Fn28022(m, L)
	a = m.M
	O = Fn11258(m, ap, L, aq)
	a = m.M
	if O == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	as = Fn28022(m, N)
	a = m.M
	at = Fn11258(m, ar, N, as)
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
	Fn8929(m, S, 2, 8878065, S)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	T = 0
	t = Fn27643(m, b, n+1, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t != 0 {
		goto w
	}
	aH = Fn27593(m, b)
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
	Fn9443(m, g)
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
	u = 9215611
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
	ad = Fn27873(m, i)
	a = m.M
	ae = Fn27873(m, w)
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
	Fn28045(m, aw)
	a = m.M
	if z == 0 {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == 0 {
		goto g
	}
	P = Fn28018(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	if P != 0 {
		A = 0
		goto f
	}
	Fn27619(m, b+8, 14, 0)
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
	k = Fn9464(m)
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
	W = 23111108
F:
	X = Fn9233(m, W, k, 0, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l4 == 0 {
		j = X
		goto e
	}
	l = Fn9490(m, (f+24)&8184)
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
	W = 23111072
	goto F
G:
	base.MemoryCopy(m, Y, q, f)
	goto H
}
func Fn9204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, T, b, B, C, p, e, q, f, r, U, V, s, D, E, F int32
	var k, l, W, X, Y, G, H, t, g, u, h, v, Z, aa, w, I int32
	var J, K, n, o, ab, ac, ad, L, i, ae, af, N, j, ag, ah, ai int32
	var O, aj, x, P, ak, al, am, an, ao, ap, aq, ar, y, as, at, au int32
	var av, aw, ax, ay, z, az, aA, aB, aC, aD, A, Q, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, R, S, aR, c int32
	_, _ = aj, aF
	d = 0
	T = m.G0
	b = T - 480
	m.G0 = b
	if l1 == d {
		c = d
		goto b
	}
	if l2 == 0 {
		c = d
		goto b
	}
	B = 9215624
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C != 0 {
		goto f
	}
	F = B
g:
	k = F
	l = 0
c:
	W = Fn27873(m, l)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Y = Fn27873(m, X)
	a = m.M
	G = 9215624
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if H != 0 {
		goto h
	}
	K = G
i:
	n = K
	o = 0
d:
	ab = Fn27873(m, o)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = Fn27873(m, ac)
	a = m.M
	if W-Y != 0 {
		goto j
	}
	L = 7
k:
	i = l1 + L
	ae = Fn8912(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		c = d
		goto b
	}
	if ab-ad != 0 {
		goto l
	}
	N = 7
m:
	j = l2 + N
	ag = Fn8912(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = d
		goto b
	}
	ai = Fn27815(m, i, j)
	a = m.M
	if ai == -1 {
		goto n
	}
	R = 1
	S = 0
	Fn7456(m, R, S, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = R
b:
	m.G0 = b + 480
	return c
f:
	p = l1 + 1
	e = B
	q = 6
	f = C
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 0 {
		k = e
		l = f
		goto c
	}
	if q == 0 {
		k = e
		l = f
		goto c
	}
	if f != r {
		goto p
	}
q:
	s = 1
	D = e + s
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		p = p + s
		e = D
		q = q - s
		f = E
		goto o
	}
	F = D
	goto g
p:
	U = Fn27873(m, f)
	a = m.M
	V = Fn27873(m, r)
	a = m.M
	if U != V {
		k = e
		l = f
		goto c
	}
	goto q
h:
	t = l2 + 1
	g = G
	u = 6
	h = H
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 0 {
		n = g
		o = h
		goto d
	}
	if u == 0 {
		n = g
		o = h
		goto d
	}
	if h != v {
		goto s
	}
t:
	w = 1
	I = g + w
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != 0 {
		t = t + w
		g = I
		u = u - w
		h = J
		goto r
	}
	K = I
	goto i
s:
	Z = Fn27873(m, h)
	a = m.M
	aa = Fn27873(m, v)
	a = m.M
	if Z != aa {
		n = g
		o = h
		goto d
	}
	goto t
j:
	L = 0
	goto k
a:
	return 0
l:
	N = 0
	goto m
n:
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	if O == 75 {
		goto u
	}
	aO = Fn8977(m, O, b+224, 256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9220(m, l0, l4, l3, 2, 1, 25, 8580673, b - -64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = d
	goto b
u:
	aj = 25494704
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = 63
	P = 0
	ak = Fn7440(m, i, j, P, P)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[104]))
	aL = Fn8977(m, aK, b+224, 256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn9220(m, l0, l4, l3, 2, 0, 32, 8580673, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[115])) = x & 511
	c = d
	goto b
v:
	am = Fn12073(m, i, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, _consts[104]))
	aH = Fn8977(m, aG, b+224, 256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9220(m, l0, l4, l3, 2, 0, 28, 8580673, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = x & 511
	c = d
	goto b
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aq = Fn12078(m, j, ao, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto x
	}
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ax = Fn12076(m, j, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto z
	}
A:
	aD = m.G0
	A = aD - 16
	m.G0 = A
	Q = Fn27799(m, i, A+12, 25711556, 25711560, 1)
	a = m.M
	if Q == -1 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, _consts[116]))
	aF = Fn27795(m, Q, aE)
	a = m.M
C:
	m.G0 = A + 16
	*(*int32)(unsafe.Add(a, _consts[115])) = x & 511
	c = 1
	goto b
x:
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	as = Fn8977(m, y, b+224, 256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	au = base.B2i32(y != 63)
	Fn9220(m, l0, l4, l3, 2, au, 31, 8580673, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if y != 63 {
		goto e
	}
	goto y
z:
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	az = Fn8977(m, z, b+224, 256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aB = base.B2i32(z != 63)
	Fn9220(m, l0, l4, l3, 2, aB, 31, 8580673, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if z != 63 {
		goto e
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[104])) = 44
	goto C
}
func Fn9339(m *base.Module, l0 int32, l1 int32) {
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
	Fn9354(m, b, o+af<<4, base.B2i32(ah&48 != 16))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn9343(m, l0, l0, aj, b)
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
	Fn11804(m, an)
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
	Fn9354(m, b, S+U<<4, base.B2i32(X&48 != 16))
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
func Fn9698(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9699(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9694(m, l0, l1, 0, l2)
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
	ad = Fn11745(m, l0, p, 0)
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
	Fn9698(m, l0, G, l2)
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
	X = Fn11745(m, l0, j, 0)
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
	R = Fn11745(m, l0, f, 0)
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
func Fn10349(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9443(m, b)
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
	Fn10105(m, j, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		e = 25638056
		goto h
	}
a:
	return 0
m:
	h = Fn11650(m, g)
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
	Fn10105(m, u, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 25638056
v:
	Fn10322(m, d, w, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	c = 25638056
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
	Fn10105(m, q, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	g = 25638056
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
func Fn10386(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9465(m)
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
	Fn11215(m, E)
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
	Fn11804(m, ah)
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
	Fn11878(m, j, 8491473, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
	f = 25638056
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
	Fn11804(m, b)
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
func Fn10450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, c, p, q, E, F, G, r, H, I, d, e, J, K, f int32
	var L, s, g, h, i, t, u, v, j, w, k, N, O, P, Q, x int32
	var R, S, y, z, T, U, V, W, A, X, Y, B, C, Z, aa, ab int32
	var ac, l int32
	var ad, ae, af, ag, n, o float64
	_, _ = R, X
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != G {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto j
	}
	X = 25493620
	Y = *(*int32)(unsafe.Add(a, _consts[118]))
	B = Y - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto k
	}
l:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if Z != 1 {
		l = C
		goto e
	}
	aa = Fn10127(m, l0, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	return aa
e:
	return l
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto m
	}
	return l1 + 56
n:
	P = Fn11716(m, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P != 0 {
		goto b
	}
	goto a
d:
	N = Fn10451(m, l0, l1, c, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	l = N
	goto e
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if J <= 57 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != L {
		goto a
	}
	s = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + s
	i = e + s
	t = f
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto s
	}
	k = u - v
g:
	if k == 0 {
		goto b
	}
	goto a
f:
	if base.F64_eq(o, n) != 0 {
		goto b
	}
	goto a
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	n = af
	o = ag
	goto f
h:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto d
	}
i:
	if q != 5 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(E)
	o = ad
	goto f
u:
	if r != 4 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ae
	o = base.F64_convert_i32_s(H)
	goto f
p:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K < 58 {
		goto n
	}
	goto q
s:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto r
	}
	k = g
	goto g
c:
	return 0
m:
	if x != 18 {
		W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 2
		return l1 + 28
	}
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[118]))
	y = S - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto v
	}
w:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if T != 1 {
		l = z
		goto e
	}
	U = Fn10127(m, l0, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	return U
v:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 3
	return l1 + 28
j:
	if A != 18 {
		goto x
	}
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn10453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, c, p, q, F, G, H, r, I, J, d, e, K, L int32
	var f, N, s, g, h, i, t, u, v, j, w, k, O, P, Q, R int32
	var x, S, T, y, z, U, V, W, X, A, Y, Z, B, C, aa, ab int32
	var ac, ad, l int32
	var ae, af, ag, ah, n, o float64
	_, _ = S, Y
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + E
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != H {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto j
	}
	Y = 25493620
	Z = *(*int32)(unsafe.Add(a, _consts[118]))
	B = Z - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto k
	}
l:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if aa != 1 {
		l = C
		goto e
	}
	ab = Fn10127(m, l0, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	return ab
e:
	return l
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto m
	}
	return l1 + 56
n:
	Q = Fn11716(m, d, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto b
	}
	goto a
d:
	O = Fn10451(m, l0, l1, c, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = O
	goto e
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if K <= 57 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != N {
		goto a
	}
	s = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + s
	i = e + s
	t = f
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto s
	}
	k = u - v
g:
	if k == 0 {
		goto b
	}
	goto a
f:
	if base.F64_eq(o, n) != 0 {
		goto b
	}
	goto a
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	ah = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ag
	o = ah
	goto f
h:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto d
	}
i:
	if q != 5 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(F)
	o = ae
	goto f
u:
	if r != 4 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	n = af
	o = base.F64_convert_i32_s(I)
	goto f
p:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if L < 58 {
		goto n
	}
	goto q
s:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto r
	}
	k = g
	goto g
c:
	return 0
m:
	if x != 18 {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 2
		return l1 + 28
	}
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[118]))
	y = T - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto v
	}
w:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if U != 1 {
		l = z
		goto e
	}
	V = Fn10127(m, l0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	return V
v:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	return l1 + 28
j:
	if A != 18 {
		goto x
	}
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn10479(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9490(m, o&-8+24)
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
	Fn9443(m, b)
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
func Fn10628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, y, c, z, A, B, C, b, f, g, q, r, D, s, h, E int32
	var F, t, G, d, j, H, I, k, J, K, L, e, N, O, i, P int32
	var Q, R, S, T, l, u, n, U, V, W, X, v, Y, Z, aa, o int32
	var ab, w, ac, x, ad, ae, af int32
	var ag int64
	p = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + C
	f = l0 + B
	g = l0 + A
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 8 {
		goto g
	}
	s = g
h:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 6 {
		goto i
	}
	t = Fn11655(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = t
	j = t
j:
	H = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	k = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 1, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ab == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return af + 28
f:
	Fn10322(m, g, f, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	u = z & 3
	if u == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if U&33554431 == 0 {
		goto a
	}
	Fn10104(m, b, l, n, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
g:
	if q != 10 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if D != 8 {
		goto f
	}
	s = r + 8
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	d = p
	j = F
	goto j
b:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 1, c, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if b == e {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	if S == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P != 1 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	Fn9486(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, L, f, N, O, u, v, P, Q, l, R, S, T, U, c, b int32
	var w, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, n, ag, ah, x int32
	var ai, aj, ak, y, z, g, al, A, am, o, p, B, C, D, h, E int32
	var i, F, an, q, j, k, ao, G, ap, aq, H, I, J, r, ar, s int32
	var as, at, d, K, au, av, aw, e int32
	t = 0
	L = m.G0
	f = L - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(N+O)))
	if u == t {
		goto h
	}
	c = u
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if b == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 8 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == aa {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&4 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	Fn11878(m, 0, 9253225, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ae
b:
	m.G0 = f + 16
	return e
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	l = Fn10055(m, P, Q, 512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(T+U))) = l
	c = l
	goto i
a:
	return 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = S
	goto b
j:
	w = 0
	Fn11878(m, w, 8584271, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = W
	goto b
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n&1 != 0 {
		goto l
	}
	x = n
m:
	if x != 0 {
		goto e
	}
	Fn10117(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&16 != 0 {
		q = c
		j = t
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 8 {
		goto g
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if c == g {
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if al&1 != 0 {
		goto o
	}
	D = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(h == c)
	if h == c {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto p
	}
	i = E
d:
	F = i
q:
	if F == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = an
	j = y
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = k + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap != 1 {
		goto r
	}
	J = G
s:
	r = J << 4
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(ar-s) < uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = s + r
	d = s
	K = j
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	e = l1 + 28
	goto b
l:
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+n)))
	x = ah
	goto m
g:
	Fn10092(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aw
	goto b
n:
	q = z
	j = y
	goto f
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = am
	p = A - 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = base.B2i32(B == c)
	if B == c {
		i = C
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	i = C
	goto d
v:
	F = 0
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(H) < uint32(k) {
		goto x
	}
	I = k
y:
	J = aq + G - I
	goto s
x:
	I = H
	goto y
t:
	as = Fn10060(m, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	K = j | 262144
	goto u
}
func Fn10791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, K, i, L, c, N, O, b, t, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, o, aa, ab, u, ac, ad, ae, v, w, j, af, x int32
	var ag, p, q, y, z, A, k, B, l, C, ah, ai, aj, ak, D, E int32
	var al, am, f, e, n, an, F, ao, ap, G, H, I, r, aq, s, ar int32
	var as, d, J, at, g int32
	h = 0
	K = m.G0
	i = K - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn10051(m, h, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if b == 0 {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if R != 8 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == U {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&4 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	Fn11878(m, 0, 9253225, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Y
b:
	m.G0 = i + 16
	return g
a:
	return 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto b
h:
	t = 0
	Fn11878(m, t, 8584271, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Q
	goto b
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o&1 != 0 {
		goto i
	}
	u = o
j:
	if u != 0 {
		goto f
	}
	Fn10117(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&16 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 1
	if uint32(D) < uint32(ak&15-D) {
		f = c
		e = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if al != 8 {
		f = E
		e = h
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f = am
	e = h
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = n + an + 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 1 {
		goto l
	}
	I = F
m:
	r = I << 4
	aq = *(*int32)(unsafe.Add(a, _consts[120]))
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(aq-s) < uint32(r) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = s + r
	d = s
	J = e
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = at
	g = l1 + 28
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	u = ab
	goto j
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ae != 8 {
		goto p
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if c == j {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if af&1 != 0 {
		goto r
	}
	A = j
s:
	k = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(k == c)
	if k == c {
		l = B
		goto e
	}
	if k != 0 {
		A = k
		goto s
	}
	l = B
e:
	C = l
t:
	if C != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = ah
		e = v
		goto c
	}
p:
	Fn10092(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aj
	goto b
q:
	f = w
	e = v
	goto c
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if x == 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = ag
	q = x - 1
v:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = base.B2i32(y == c)
	if y == c {
		l = z
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto v
	}
	l = z
	goto e
u:
	C = 0
	goto t
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(G) < uint32(n) {
		goto w
	}
	H = n
x:
	I = ap + F - H
	goto m
w:
	H = G
	goto x
n:
	ar = Fn10060(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	J = e | 262144
	goto o
}
func Fn10903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, j, k, l, D, E, e, F, G, H, I, g, J, c int32
	var n, o, K, p, L, N, O, P, f, Q, R, q, S, b, T, h int32
	var U, r, V, s, W, X, Y, Z, t, aa, u, ab, ac, v, w, ad int32
	var ae, af, x, y, ag, z, ah, ai, i, d, aj int32
	_, _ = ab, ae
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + C
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if D == 0 {
		goto h
	}
	e = l
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F != 8 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H == 6 {
		goto k
	}
	g = Fn11650(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		b = 0
		goto b
	}
	c = g
	n = g
l:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = K & 1
	L = *(*int32)(unsafe.Add(a, uint32(o)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, p, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O ^ p
	if c == 0 {
		b = f
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		b = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		b = f
		goto b
	}
	Fn9443(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = f
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	s = V - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	if Y != 0 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto n
	}
	if b != 0 {
		goto o
	}
	ab = 25493620
	ac = *(*int32)(unsafe.Add(a, _consts[118]))
	v = ac - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto p
	}
q:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if ad == 1 {
		z = w
		goto e
	}
	i = w
f:
	d = i
c:
	aj = m.G0
	m.G0 = aj + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10105(m, k, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = 25638056
		goto i
	}
a:
	return 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = G & 1
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	n = I
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Z
	goto c
e:
	ah = Fn10127(m, l0, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = ah
	goto f
r:
	if b == 0 {
		goto s
	}
	ae = 25493620
	af = *(*int32)(unsafe.Add(a, _consts[118]))
	x = af - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto t
	}
u:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if ag != 1 {
		i = y
		goto f
	}
	z = y
	goto e
n:
	if t == 34 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto v
	}
	u = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = u
	d = l1 + 28
	goto c
v:
	u = 3
	goto w
o:
	d = l1 + 56
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
s:
	d = l1 + 56
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, g, j, k, D, E, e, l, n, F, o, G, H, I int32
	var J, h, K, c, p, q, L, r, N, O, P, Q, f, R, S, s int32
	var T, b, U, V, t, W, u, X, Y, v, w, Z, aa, ab, x, y int32
	var ac, z, ad, ae, i, d, af int32
	_, _ = X, aa
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if D == 0 {
		goto g
	}
	e = k
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 8 {
		goto i
	}
	o = g
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G != 6 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	p = H
l:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = L & 1
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, p, r, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P ^ r
	if c == 0 {
		b = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		b = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		b = f
		goto a
	}
	Fn9443(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = f
a:
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	if U != 0 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto n
	}
	if b != 0 {
		goto o
	}
	X = 25493620
	Y = *(*int32)(unsafe.Add(a, _consts[118]))
	v = Y - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto p
	}
q:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if Z == 1 {
		z = w
		goto d
	}
	i = w
e:
	d = i
c:
	af = m.G0
	m.G0 = af + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10105(m, j, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = 25638056
		goto h
	}
b:
	return 0
k:
	h = Fn11650(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h == 0 {
		b = 0
		goto a
	}
	c = h
	p = h
	goto l
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = J & 1
	goto a
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = I & 1
	goto a
i:
	if l != 10 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto s
	}
	o = n + 8
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = V
	goto c
d:
	ad = Fn10127(m, l0, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	i = ad
	goto e
t:
	if b == 0 {
		goto u
	}
	aa = 25493620
	ab = *(*int32)(unsafe.Add(a, _consts[118]))
	x = ab - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if ac != 1 {
		i = y
		goto e
	}
	z = y
	goto d
n:
	if t == 34 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto x
	}
	u = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = u
	d = l1 + 28
	goto c
x:
	u = 3
	goto y
o:
	d = l1 + 56
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
u:
	d = l1 + 56
	goto c
v:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
}
func Fn10987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, E, k, l, F, G, n, H, I, J, e, K, o, L, p int32
	var N, O, P, q, Q, R, S, f, T, r, U, s, V, W, X, Y int32
	var c, t, u, d, v, Z, w, aa, g, b, ab, ac, ad, h, ae, x int32
	var af, y, ag, ah, i, ai, aj, ak, al, am, z, an, ao, ap, j, aq int32
	var A, ar, B, as, at, au, av int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	c = Y
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u == 1 {
		i = t
		goto e
	}
	d = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 6 {
		i = d
		goto e
	}
	if u != 8 {
		g = d
		goto g
	}
	if v != 0 {
		g = d
		goto g
	}
	Fn10099(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	w = 25638056
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if aa == 6 {
		i = w
		goto e
	}
	g = w
g:
	b = Fn11650(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if b != 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ac&6 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	return av
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = Fn10051(m, 0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		c = q
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R&6 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if T == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if k != 0 {
		c = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = Fn10055(m, F, G, 512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if n != 0 {
		c = n
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if I&6 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if K == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto a
	}
b:
	return 0
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ao&6 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aq == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	return au + 28
j:
	Fn11588(m, c, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11588(m, c, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11168(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10587(m, j, e, 14, l1, l0)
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
	Fn11804(m, au)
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
	Fn10088(m, b)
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
	Fn10591(m, J, e, l1, l0)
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
func Fn11350(m *base.Module, l0 int32) int32 {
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
	c = Fn9467(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23161624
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
	Fn9438(m, v, 9229820, d)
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
	e = Fn11648(m, z)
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
	ab = Fn11293(m, c, l, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, X, g, y, z, Y, l, n, A, Z, B, aa, ab, ac, f, C int32
	var o, D, E, p, c, ad, b, F, e, G, ae, H, I, af, J, K int32
	var ag, d, L, ah, ai, q, r, aj, N, s, O, h, i, ak, P, al int32
	var am, Q, t, R, u, j, an, S, T, ao, U, V, ap, v, k, W int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var w int64
	_ = ah
	x = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if z == x {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	l = Y
	n = z - 1
i:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = base.B2i32(A == y)
	if A == y {
		goto j
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto i
	}
j:
	B = Z
k:
	if B == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	Fn11874(m, 1, 8821243, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = 0
	goto k
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 1 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, _consts[123]))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 24 <= uint32(C-o) {
		goto n
	}
	D = 40
	E = C - f
	if uint32(E) <= uint32(D) {
		goto o
	}
	p = E
p:
	c = Fn9490(m, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[123])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 40
	b = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	F = 0
	e = l1 + 44
	G = Fn11258(m, e, 8884281, 6)
	a = m.M
	if G != 0 {
		goto q
	}
	H = x
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = Fn11258(m, e, 8893144, 5)
	a = m.M
	if I != 0 {
		goto s
	}
	J = F
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = 0
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	d = *(*int32)(unsafe.Add(a, uint32(ag)+96))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == K {
		goto u
	}
	q = L
v:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r+(aj|q)<<2)))
	if N == -1 {
		goto w
	}
	s = N + r
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if O == d {
		u = s
		goto f
	}
	h = s
	i = O
x:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != q {
		goto b
	}
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P != al {
		goto b
	}
	am = Fn28009(m, i+16, d+16, P)
	a = m.M
	if am == 0 {
		u = h
		goto f
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == -1 {
		goto y
	}
	t = Q + r
	R = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if R != d {
		h = t
		i = R
		goto x
	}
	u = t
f:
	j = u
g:
	if j != 0 {
		goto z
	}
	S = K
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = Fn11258(m, e, 8462621, 7)
	a = m.M
	if T != 0 {
		goto B
	}
	U = F
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = Fn11258(m, e, 8436253, 4)
	a = m.M
	if V != 0 {
		goto D
	}
	v = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	if k == 3179 {
		goto a
	}
	if k == 0 {
		goto a
	}
	if k == 8504 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W)+256))
	if aq != k {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if as == l1 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au == l1 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if aw == l1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if ay == l1 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az != l1 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 8504
c:
	m.G0 = g + 16
	return 0
m:
	ab = Fn9441(m, 24)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		b = ab
		goto e
	}
d:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 24
	b = o
	goto e
o:
	p = D
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae
	goto r
s:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	J = af
	goto t
u:
	ah = Fn11774(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ai
	goto v
w:
	j = 0
	goto g
y:
	j = 0
	goto g
z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	S = an
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	U = ao
	goto C
D:
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	v = ap
	goto E
}
func Fn11687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, P, b, w, Q, R, x, y, S, T, z, U, A, k, V, l int32
	var c, B, C, D, W, X, E, F, G, H, e, f, Y, n, o, p int32
	var q, I, J, K, r, L, g, s, d int32
	var N int64
	var t, Z, aa, ab, h, u, i, j, O float64
	v = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	w = l0 + 16
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 0
	y = Fn11638(m, w, R, b+20, b+8, x, b+28, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	if y == 0 {
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < T {
		goto a
	}
	z = 16
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 0
	k = Fn11638(m, l1+z, U, b+z, b, A, b+24, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	if c != l {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(t, Z), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(c == 1)&base.F64_gt(t, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if c != -1 {
		goto c
	}
	if base.F64_lt(t, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	B = 5
	C = base.B2i32(y == B)
	D = 0
	if base.B2i32(C == D)&base.B2i32(k != B) == D {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = base.B2i32(H < G) - base.B2i32(G < H)
b:
	m.G0 = b + 32
	return d
a:
	if l0 == l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto i
	}
	n = f
j:
	o = 0
	if n == o {
		g = o
		goto g
	}
	p = w
	q = l1 + 16
	I = n
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J == K {
		goto l
	}
	g = J - K
g:
	if g != 0 {
		goto m
	}
	s = base.B2i32(uint32(f) < uint32(e)) - Y
n:
	if s == 0 {
		goto f
	}
	d = s>>31 | 1
	goto b
e:
	return 0
h:
	if C == 0 {
		goto o
	}
	if k != 5 {
		goto p
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, u) != 0 {
		i = h
		j = u
		goto d
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	i = h
	j = u
d:
	O = base.F64_sub(i, j)
	if base.F64_lt(O, float64(0)) != 0 {
		goto q
	}
	E = 1
r:
	if base.F64_ne(O, float64(0)) != 0 {
		goto s
	}
	F = 0
t:
	d = F
	goto b
o:
	if l == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aa = *(*float64)(unsafe.Add(a, uint32(b)))
		i = base.F64_convert_i32_s(W)
		j = aa
		goto d
	}
	d = 0 - l
	goto b
p:
	if c != 0 {
		d = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+8))
	i = ab
	j = base.F64_convert_i32_s(X)
	goto d
q:
	E = -1
	goto r
s:
	F = E
	goto t
f:
	d = 0
	goto b
i:
	n = e
	goto j
l:
	r = 1
	L = I - r
	if L != 0 {
		p = p + r
		q = q + r
		I = L
		goto k
	}
	g = o
	goto g
m:
	s = g
	goto n
}
func Fn11783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, W, X, Y, Z, aa, ab, ac, ad, e, A, B int32
	var C, g, c, d, D, ae, h, E, af, i, F, ag, j, G, ah, k int32
	var H, ai, l, I, aj, J, K, ak, n, L, N, al, O, P, o, am int32
	var p, an, q, r, s, Q, R, S, t, T, u, U, f, ao, V, ap int32
	var v int32
	w = 5381
	if 8 <= uint32(l1) {
		goto j
	}
	c = l0
	d = w
	D = l1
k:
	switch D - 1 {
	case 0:
		J = c
		K = d
		goto a
	case 1:
		l = c
		I = d
		goto b
	case 2:
		k = c
		H = d
		goto c
	case 3:
		j = c
		G = d
		goto d
	case 4:
		i = c
		F = d
		goto e
	case 5:
		h = c
		E = d
		goto f
	case 6:
		goto l
	default:
		n = d
	}
m:
	L = n | -2147483648
	N = *(*int32)(unsafe.Add(a, _consts[125]))
	al = *(*int32)(unsafe.Add(a, _consts[126]))
	O = *(*int32)(unsafe.Add(a, uint32(N+(n|al)<<2)))
	if O != -1 {
		goto n
	}
o:
	f = Fn9494(m, l1, 1, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto p
	}
	if f == 0 {
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	V = f + 16
	if l1 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+V))) = uint8(ap)
	v = f
g:
	return v
j:
	b = l0
	x = w
	y = l1
s:
	z = 7
	W = int32(*(*int8)(unsafe.Add(a, uint32(b+z))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	A = W + (X+(Y+(Z+(aa+(ab+(ac+(ad+x*e)*e)*e)*e)*e)*e)*e)*e
	B = 8
	C = b + B
	g = y - B
	if uint32(z) < uint32(g) {
		b = C
		x = A
		y = g
		goto s
	}
	c = C
	d = A
	D = g
	goto k
a:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	n = ak + K*33
	goto m
b:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	J = l + 1
	K = aj + I*33
	goto a
c:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	I = ai + H*33
	goto b
d:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	H = ah + G*33
	goto c
e:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	G = ag + F*33
	goto d
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	F = af + E*33
	goto e
l:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = c + 1
	E = ae + d*33
	goto f
n:
	P = O
t:
	o = P + N
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != L {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an != l1 {
		goto h
	}
	q = 0
	if l1 == q {
		u = q
		goto i
	}
	r = p + 16
	s = l0
	Q = l1
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R == S {
		goto v
	}
	u = R - S
i:
	if u == 0 {
		v = p
		goto g
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U != -1 {
		P = U
		goto t
	}
	goto o
v:
	t = 1
	T = Q - t
	if T != 0 {
		r = r + t
		s = s + t
		Q = T
		goto u
	}
	u = q
	goto i
p:
	return 0
q:
	base.MemoryCopy(m, V, l0, l1)
	goto r
}
func Fn12113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, J, b, h, i, s, K, t, L, u, v, w, x, j, y, N int32
	var z, O, c, P, Q, A, R, n, S, B, d, T, U, C, V, W int32
	var X, Y, D, e, Z, aa, o, ab, ac, k, ad, E, f, ae, af, p int32
	var ag, g, ah, ai, q, aj, ak, F, al, G, am, an, ao, ap, aq, r int32
	var H, ar int32
	var as, I int64
	_ = W
	l = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if h != 0 {
		goto e
	}
	w = l
f:
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto g
	}
	y = 9357320
h:
	if j != 0 {
		goto i
	}
	z = l
j:
	O = m.Gophper.Fn_call(m, l0, x, y, z)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	n = Fn12114(m, O, x, b+8, b+7, b+6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if B == 114 {
		goto m
	}
	Fn12115(m, B, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n + 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 1
	e = b + 20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z == D {
		goto o
	}
p:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ab)
	k = 0
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad + k*12
	if k != 0 {
		goto r
	}
s:
	Fn9443(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if an == 1 {
		goto t
	}
u:
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[128]))
	if H != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = h
b:
	m.G0 = b + 32
	return base.B2i32(r == 0)
e:
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	if i != 0 {
		goto y
	}
	v = l
z:
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	w = v
	goto f
y:
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if K == 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if L == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = t
c:
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	v = u
	goto z
g:
	y = j + 16
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = N
	goto j
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto l
a:
	return 0
m:
	d = b + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 0 {
		goto A
	}
B:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
C:
	W = Fn12128(m, b+8, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 4
	goto C
A:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 3 < uint32(U-C) {
		goto D
	}
	goto B
E:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 4
	k = ac
	goto q
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 3 < uint32(aa-o) {
		goto E
	}
	goto p
r:
	E = k
F:
	f = b + 20
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ae == 0 {
		goto G
	}
H:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ag)
	I = 0
I:
	g = b + 20
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah == 0 {
		goto J
	}
K:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aj)
	F = 0
L:
	Fn12137(m, I, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = E - 1
	if G != 0 {
		E = G
		goto F
	}
	goto s
M:
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 8
	I = as
	goto I
G:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 7 < uint32(af-p) {
		goto M
	}
	goto H
N:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 4
	F = ak
	goto L
J:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 3 < uint32(ai-q) {
		goto N
	}
	goto K
t:
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if ao != 0 {
		goto O
	}
P:
	Fn10012(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
O:
	Fn9985(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto P
v:
	*(*int32)(unsafe.Add(a, _consts[129])) = w
	*(*int32)(unsafe.Add(a, uint32(H))) = 25638744
	goto w
x:
	Fn9979(m, r, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	F = Fn12475(m, E, l1, l2, l3)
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
	P = *(*int32)(unsafe.Add(a, _consts[130]))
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
	S = Fn12312(m, l0, b)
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
	Fn12351(m, l0, l2, l3)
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
	Fn12410(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn12391(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn12410(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	Fn12391(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
l:
	V = Fn12583(m, l3)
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
	Fn12410(m, e)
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
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ak].(func(*base.Module, int32))(m, u)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, S, T, U, u, v, w, l, x, V, n, W, y, j, z, g int32
	var e, c, A, B, C, D, o, X, E, Y, Z, aa, ab, b, h, F int32
	var i, G, p, H, I, J, K, ac, f, ad, ae, q, af, r, L, N int32
	var O, s, P, Q, t, R, ag, k int32
	d = 0
	if l0 == d {
		k = d
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	u = Fn28022(m, l0)
	a = m.M
	v = 0
	if v < u {
		goto g
	}
	w = v
h:
	l = w
i:
	if l == 0 {
		k = d
		goto c
	}
	x = l + 20
	V = *(*int32)(unsafe.Add(a, _consts[130]))
	n = m.T0[V].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if n == 0 {
		k = d
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y == 0 {
		goto j
	}
	j = l0
	z = y
	g = n
	e = d
	c = x
k:
	if c-e <= 3 {
		goto l
	}
	b = z
	h = g
	F = c
m:
	if uint32((b-48)&255) < 10 {
		f = b
		goto a
	}
	if uint32((b+-64)&255) < 27 {
		f = b
		goto a
	}
	if uint32((b-97)&255) < 26 {
		f = b
		goto a
	}
	i = b & 255
	switch i - 33 {
	case 0, 6, 7, 8, 9, 12, 13, 62:
		f = b
		goto a
	case 1, 2, 3, 4, 5, 10, 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto n
	default:
	}
	if i == 126 {
		f = b
		goto a
	}
n:
	if l1 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		goto d
	}
	p = l1
	H = G
o:
	if i == H {
		goto p
	}
	I = p + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 0 {
		p = I
		H = J
		goto o
	}
d:
	K = 0
q:
	if K == 0 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f = ac
a:
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(f)
	s = e + 1
s:
	P = j + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q != 0 {
		j = P
		z = Q
		g = h
		e = s
		c = F
		goto k
	}
	t = h
	R = s
t:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(t+R))) = uint8(ag)
	k = t
c:
	return k
e:
	T = Fn12689(m, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return T
	}
b:
	return 0
f:
	l = 0
	goto i
g:
	w = u
	goto h
j:
	t = n
	R = d
	goto t
r:
	q = h + e
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(af)
	r = b & 15
	if uint32(r) < 10 {
		goto u
	}
	L = r + 55
v:
	*(*uint8)(unsafe.Add(a, uint32(q+2))) = uint8(L)
	N = int32(uint32(i) >> 4)
	if uint32(i) < 160 {
		goto w
	}
	O = N + 55
x:
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(O)
	s = e + 3
	goto s
y:
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ad].(func(*base.Module, int32))(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	return 0
l:
	if 0 < c {
		goto z
	}
	o = 1
A:
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	E = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if E == 0 {
		goto B
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	b = ab
	h = E
	F = o
	goto m
z:
	if 999999999 < uint32(c) {
		goto y
	}
	A = 1000000000
	B = 1
	C = int32(uint32(c+B) >> (uint(B) % 32))
	if uint32(A-C) < uint32(c) {
		goto C
	}
	D = C + c
D:
	o = D
	goto A
C:
	D = A
	goto D
B:
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[Z].(func(*base.Module, int32))(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	return 0
p:
	K = p
	goto q
u:
	L = r | 48
	goto v
w:
	O = N | 48
	goto x
}
func Fn12617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aI = Fn28015(m, ad, l1)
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
	aM = *(*int32)(unsafe.Add(a, _consts[130]))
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
	ah = Fn12689(m, l1)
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
	aS = Fn12305(m, aq, aR, 8846)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	aU = Fn12294(m, ag, l1, b)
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
	a6 = Fn12532(m, a5, 0)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[a9].(func(*base.Module, int32))(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return -1
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	q = Fn12285(m, 0)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn12668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, C, c, D, g, E, F, j, G, H, p, q, I, e, k, b int32
	var J, l, r, f, s, n, K, L, t, N, O, P, Q, R, u, v int32
	var S, T, o, U, w, V, W, X, Y, x, Z, aa, y, z, ab, A int32
	var ac, ad, B, h, i, ae, af int32
	var ag int64
	_, _, _, _ = Q, V, aa, ac
	d = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	Fn12462(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l0 == 0 {
		h = d
		i = d
		goto d
	}
	g = Fn12574(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 0 {
		p = l0
		q = d
		goto e
	}
	j = Fn12571(m, l0, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		p = j
		q = j
		goto e
	}
	Fn12563(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = d
	i = d
d:
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ae].(func(*base.Module, int32))(m, i)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = c + 32
		return h
	}
a:
	return 0
f:
	b = Fn12662(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	B = d
j:
	h = B
	i = k
	goto d
h:
	e = l0
	k = d
	goto f
e:
	Fn12563(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = p
	k = q
	goto f
i:
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	if l <= 0 {
		goto c
	}
	r = 1
	f = l<<4 + 25697856
	s = l + r
k:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 8859 {
		goto l
	}
	if n == 0 {
		goto b
	}
	W = m.T0[n].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 0 {
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	ac = Fn12663(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = A
	goto j
b:
	y = 1
	z = s - y
	if uint32(y) < uint32(z) {
		f = f - 16
		s = z
		goto k
	}
	goto c
n:
	aa = Fn12030(m, u)
	a = m.M
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if K != 45 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if L != 0 {
		goto g
	}
	t = Fn12043(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if !(0 <= t) {
		goto b
	}
o:
	if base.B2i32(8 < uint32(l2-r)) == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[130]))
	o = m.T0[T].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8861
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	goto c
g:
	O = Fn12666(m, e, 1, c+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	Q = Fn27984(m, c+13, 15, 8951107, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = Fn13374(m, u, c+13)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8855
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8860
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto c
q:
	V = Fn12030(m, w)
	a = m.M
	goto b
m:
	h = b
	i = k
	goto d
}
func Fn12757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, S, T, U, V, W, X, o, G, g, h, i, Y, p, q, r int32
	var Z, b, s, aD, aE, aa, t, ab, ac, H, c, I, j, ad, J, ae int32
	var af, u, v, ag, ah, aF, K, ai, aj, L, d, N, k, ak, O, al int32
	var am, w, x, an, ao, aG, ap, y, aq, ar, l, as, aH, n, at, au int32
	var av, P, aw, ax, ay, az, Q, aA, z, aB, aI, aC, aJ, A, B, C int32
	var R, D, e, E, aK, F int32
	f = 0
	if uint32(l1) < 2 {
		F = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 25 < uint32(S|32-97) {
		F = f
		goto a
	}
	T = S & 63 * 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[133]))))
	if U == 0 {
		F = f
		goto a
	}
	V = 1
	W = l1 - V
	X = int32(*(*uint16)(unsafe.Add(a, uint32(T)+uint32(_consts[134]))))
	o = X
	G = X + U
	g = f
	h = V
	i = f
h:
	Y = 1
	p = int32(uint32(G-o)>>(uint(Y)%32)) + o
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(Y)%32))+uint32(_consts[135]))))
	r = q + 23260304
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[136]))))
	b = Z & 63
	s = l0 + h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[137]))))
	aa = aD - aE
	if aa != 0 {
		y = aa
		goto e
	}
	t = q + 23260306
	ab = s + 1
	if uint32(l1) < uint32(b) {
		goto i
	}
	ai = b - 1
	if ai == 0 {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aj == 0 {
		goto k
	}
	L = s + 2
	d = t
	N = ai - 1
	k = aj
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != ak {
		w = d
		x = k
		goto b
	}
	if ak == 0 {
		w = d
		x = k
		goto b
	}
	if N == 0 {
		w = d
		x = k
		goto b
	}
	O = 1
	al = d + O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if am != 0 {
		L = L + O
		d = al
		N = N - O
		k = am
		goto l
	}
	w = al
	x = 0
b:
	an = w
	ao = x
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ap = ao - aG
n:
	y = ap
e:
	if y < 0 {
		goto o
	}
	if y != 0 {
		goto p
	}
	aq = 0
	ar = base.I32_extend8_s(Z)
	l = b + h
	as = base.B2i32(uint32(l1) <= uint32(l))
	if as == aq {
		goto q
	}
	n = aq
r:
	at = base.B2i32(uint32(n|32-123) < 4294967270) & base.B2i32(uint32(n-58) < 4294967286)
	au = base.B2i32(n == 59)
	if au == 0 {
		goto s
	}
t:
	P = b + r + 1
	aw = 2
	ax = au + l
u:
	az = P
	Q = P
	aA = aw
	z = ax
v:
	if ar&64 == 0 {
		e = Q
		E = z
		goto c
	}
	aB = Q + aA
	if at|as != 0 {
		e = aB
		E = z
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aC = p + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+r)+2)))
	A = aC
	B = aC + aJ
	C = aB
	R = l
	D = z
f:
	if uint32(A) < uint32(B) {
		o = A
		G = B
		g = C
		h = R
		i = D
		goto h
	}
	e = C
	E = D
c:
	if e == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	F = e + 1
a:
	return F
i:
	if W == 0 {
		goto x
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		goto y
	}
	H = s + 2
	c = t
	I = W - 1
	j = ac
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != ad {
		u = c
		v = j
		goto d
	}
	if ad == 0 {
		u = c
		v = j
		goto d
	}
	if I == 0 {
		u = c
		v = j
		goto d
	}
	J = 1
	ae = c + J
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if af != 0 {
		H = H + J
		c = ae
		I = I - J
		j = af
		goto z
	}
	u = ae
	v = 0
d:
	ag = u
	ah = v
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	K = ah - aF
B:
	if K != 0 {
		y = K
		goto e
	}
	e = g
	E = i
	goto c
x:
	K = 0
	goto B
y:
	ag = t
	ah = 0
	goto A
j:
	ap = 0
	goto n
k:
	an = t
	ao = 0
	goto m
o:
	A = o
	B = p
	C = g
	R = h
	D = i
	goto f
p:
	A = p + 1
	B = G
	C = g
	R = h
	D = i
	goto f
q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l))))
	n = aH
	goto r
g:
	az = ay
	Q = g
	aA = 0
	z = i
	goto v
C:
	av = b + r + 1
	if base.B2i32(n != 61)&at == 0 {
		ay = av
		goto g
	}
	P = av
	aw = 2
	ax = l
	goto u
s:
	if 0 <= ar {
		goto D
	}
	if l2 != 0 {
		goto C
	}
	goto t
D:
	ay = b + r + 1
	goto g
w:
	return 0
}
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, y, f, p, z, q, r, d, A, B, j, C, D, s, E, t int32
	var u, e, F, G, k, H, h, I, v, o, J, K, w, L, l, N int32
	var O, b, P, n, Q, x, R, i, S, c int32
	g = 0
	y = m.G0
	f = y - 32
	m.G0 = f
	if l1 == g {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 3 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h <= I {
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(R+x<<2))) = b
	c = b
b:
	m.G0 = f + 32
	return c
c:
	p = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 9082254
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	d = 0
	A = Fn12280(m, d, d, d, d, d, 14, p, 3, d, r, q, d, z-q, 9314194, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	j = 0
	Fn12269(m, j, j, j, 14, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = g
		goto b
	}
a:
	return 0
d:
	s = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8551294
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	e = 0
	F = Fn12280(m, e, e, e, e, e, 14, s, 3, e, u, t, e, E-t, 9314194, f+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	Fn12269(m, k, k, k, 14, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	i = 0
	Fn12269(m, i, i, i, 14, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = i
	goto b
e:
	if h <= 0 {
		goto i
	}
	if 536870911 < uint32(h) {
		goto h
	}
	v = 1
	o = int32(uint32(h+v)>>(uint(v)%32)) + h
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	K = *(*int32)(unsafe.Add(a, _consts[131]))
	w = m.T0[K].(func(*base.Module, int32, int32) int32)(m, J, o<<2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = w
	goto f
i:
	o = 4
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	Fn12269(m, l, l, l, 14, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12269(m, n, n, n, 14, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn13153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, t, b, u, f, v, n, c, w, x, d, y, z, A, o int32
	var p, B, i, q, C, j, D, E, F, G, g, H, I, r, k, J int32
	var K, L, N, l int32
	var h int64
	_ = F
	s = m.G0
	e = s - 32
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	base.MemoryFill(m, b+4, int32(0), int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9003429
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 6
	switch l1 - n {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 20, 27, 28, 42, 43:
		goto f
	default:
		r = 256
	case 18, 24, 26:
		goto g
	case 44, 45:
		k = l0
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	k = l0
c:
	J = *(*int32)(unsafe.Add(a, _consts[138]))
	K = Fn12295(m, J, k, 9003429, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	l = b
d:
	m.G0 = e + 32
	return l
a:
	return 0
e:
	f = 0
	Fn12269(m, f, f, f, 15, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	goto d
f:
	r = 16640
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 64
	c = Fn12979(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1011
	x = *(*int32)(unsafe.Add(a, _consts[130]))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 33
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	o = 0
	p = Fn27984(m, o, o, 9211325, e+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = p + 1
	C = *(*int32)(unsafe.Add(a, _consts[130]))
	j = m.T0[C].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	F = Fn27984(m, j, q, 9211325, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p - 3
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H | 134217728
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = I
	goto c
j:
	g = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	goto b
l:
	Fn12981(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	goto b
i:
	Fn12982(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	goto d
}
func Fn13315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[131]))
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
	Fn12269(m, A, 0, B, 12, f+136)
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
	Fn12269(m, D, 0, E, 12, g+136)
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
	H = Fn12225(m, t, l7, -1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+K*40)+24)) = H
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[L].(func(*base.Module, int32))(m, l7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = Fn12225(m, O, l8, -1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(R+S*40)+28)) = P
	T = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn13495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var B, h, e, s, C, t, D, f, i, E, j, F, G, H, k, I int32
	var J, d, u, b, p, l, K, L, v, N, O, w, q, n, P, Q int32
	var R, x, o, y, S, T, r, z, g, U, V, A, W, X, Y, Z int32
	var aa, c int32
	B = m.G0
	h = B - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1)+716))
	if e == 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
p:
	if l2 == 0 {
		goto q
	}
	if l3 == 0 {
		goto r
	}
	I = Fn13493(m, l0, e, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I == 0 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if d <= 127 {
		goto t
	}
	if d <= 511 {
		goto u
	}
	if d == 512 {
		goto v
	}
	if d == 1024 {
		goto w
	}
	if d == 2048 {
		goto x
	}
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	if l4 != 0 {
		goto y
	}
z:
	if l5 != 0 {
		w = u
		goto i
	}
j:
	q = 1
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto A
	}
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q != 0 {
		goto l
	}
	if n == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = R
D:
	if x&2097152 != 0 {
		goto l
	}
	c = 0
a:
	m.G0 = h + 16
	return c
n:
	c = 0
	goto a
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = s
	C = *(*int32)(unsafe.Add(a, uint32(l1)+712))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	t = Fn15829(m, s, 21)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if t == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
		goto f
	}
	i = Fn16522(m, f, h+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if i < 0 {
		goto f
	}
	j = 0
	if f == j {
		k = j
		goto g
	}
	if i < 0 {
		k = j
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= i {
		k = j
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+i<<2)))
	k = H
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
f:
	if l2|l3 == 0 {
		c = 1
		goto a
	}
	goto p
c:
	return 0
q:
	c = 0
	goto a
r:
	c = 0
	goto a
s:
	c = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	goto j
b:
	p = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+840))
	if l == p {
		q = p
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if K != 0 {
		goto E
	}
	v = 1
F:
	if v == 0 {
		q = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if l4 != 0 {
		goto G
	}
H:
	if l5 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+900))
	w = O
	goto i
x:
	b = 13
	goto b
w:
	b = 12
	goto b
I:
	b = 9
	goto b
v:
	b = 8
	goto b
J:
	b = 6
	goto b
K:
	b = 5
	goto b
L:
	b = 4
	goto b
M:
	b = 3
	goto b
N:
	b = 2
	goto b
O:
	b = 1
	goto b
t:
	switch d {
	case 0:
		goto I
	case 1:
		b = 0
		goto b
	case 2:
		goto O
	default:
		goto h
	case 4:
		goto N
	case 8:
		goto M
	case 16:
		goto L
	case 32:
		goto K
	}
u:
	if d == 128 {
		goto J
	}
	if d != 256 {
		goto h
	}
	b = 7
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto z
E:
	L = Fn15087(m, l)
	a = m.M
	v = L
	goto F
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+676))
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	goto H
A:
	Fn13575(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	c = 0
	goto a
B:
	c = 0
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if l4 == 0 {
		goto m
	}
	if o == 64 {
		goto m
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S == y {
		c = y
		goto a
	}
m:
	if l7 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(T-1024) < 4294967041 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r != 128 {
		goto P
	}
	switch o - 2 {
	case 0:
		g = 9203319
		goto e
	default:
		c = 1
		goto a
	case 14:
		goto Q
	}
C:
	x = 0
	goto D
d:
	c = 1
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	A = Fn13607(m, U, g, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if A == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn13575(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn13574(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	goto d
Q:
	g = 9172384
	goto e
R:
	g = 9172360
	goto e
P:
	if r != 64 {
		goto S
	}
	switch o - 2 {
	case 0:
		g = 9203297
		goto e
	default:
		c = 1
		goto a
	case 14:
		goto R
	}
S:
	if r != 4 {
		goto d
	}
	z = 1
	if o != z {
		c = z
		goto a
	}
	g = 9176604
	goto e
}
func Fn13633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, i, S, d, T, b, c, U, V, W, v, X, Y, o, j int32
	var l, Z, aa, ab, n, ac, ad, w, e, x, y, ae, z, p, A, af int32
	var ag, B, C, D, ah, E, ai, aj, g, q, ak, al, am, an, F, ao int32
	var ap, aq, ar, as, at, au, av, f, G, H, aw, I, r, J, ax, ay int32
	var K, L, N, az, O, aA, aB, h, P, aC, aD, aE, aF, aG, aH, aI int32
	var Q, aJ, k, aK, s, R, aL, aM, aN, aO int32
	_, _, _, _, _ = ac, af, ai, ax, aA
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u != 0 {
		d = u
		goto g
	}
	i = Fn16511(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	if i != 0 {
		d = i
		goto g
	}
	return 0
g:
	T = m.G0
	b = T - 1216
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1212)) = 0
	c = Fn15799(m, 9062, 9063)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	if c == 0 {
		goto p
	}
	if d == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
r:
	if 0 < o {
		goto s
	}
t:
	e = b + 1212
	if l1 != 0 {
		goto u
	}
	x = 0
v:
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		goto x
	}
	z = Fn28046(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z == 0 {
		goto y
	}
	p = Fn27814(m, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	if p != 0 {
		C = p
		goto h
	}
	af = 25711524
	ag = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn28045(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = ag
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	g = B
b:
	if g != 0 {
		goto z
	}
A:
	P = 0
	aC = *(*int32)(unsafe.Add(a, _consts[104]))
	if aC == P {
		goto B
	}
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1006, 8724700)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aF = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn15028(m, 2, aF, 9233628, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8976676, 1008, 8724700)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 20, 524290, Q, Q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = P
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1212))
	if aK != 0 {
		goto C
	}
D:
	Fn15801(m, c)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = b + 1216
		return k
	}
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9098
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9067
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9066
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9064
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9065
	goto o
p:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8976676, 958, 8724700)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 20, 524303, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = t
	goto c
q:
	o = -1
	goto r
s:
	j = t
E:
	l = 0
	if d == l {
		n = l
		goto e
	}
	if j < 0 {
		n = l
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z <= j {
		n = l
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+j<<2)))
	n = ab
e:
	ac = Fn15803(m, c, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = j + 1
	if o != w {
		j = w
		goto E
	}
	goto t
u:
	x = e
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
	g = 0
	goto b
h:
	D = Fn27765(m, C)
	a = m.M
	if D == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 4
	ai = Fn15923(m, ah+E, D+9, 4097)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = aj + E
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	C = ae
	goto h
y:
	*(*int32)(unsafe.Add(a, _consts[104])) = 48
	g = 0
	goto b
F:
	g = 0
	goto b
z:
	q = g
G:
	ak = Fn28022(m, l1)
	a = m.M
	al = Fn28022(m, q)
	a = m.M
	if uint32(ak+al-1023) <= 4294966270 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	ap = Fn14337(m, b+176, 1024, 8562068, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn12073(m, b+176, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto I
	}
J:
	if 4294966273 <= uint32(ap-1024) {
		goto K
	}
L:
	k = 0
	goto c
H:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8976676, 986, 8724700)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 20, 270, F, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = 0
	goto c
i:
	f = b + 1212
	if l1 != 0 {
		goto M
	}
	G = 0
N:
	if G == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto P
	}
	I = Fn28046(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I == 0 {
		goto Q
	}
	r = Fn27814(m, l1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	if r != 0 {
		L = r
		goto j
	}
	ax = 25711524
	ay = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn28045(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = ay
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	h = K
d:
	if h != 0 {
		q = h
		goto G
	}
	goto A
I:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at&61440 == 16384 {
		goto i
	}
	goto J
K:
	au = Fn13483(m, d, b+176, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto i
	}
	goto L
M:
	G = f
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
	h = 0
	goto d
j:
	N = Fn27765(m, L)
	a = m.M
	if N == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	O = 4
	aA = Fn15923(m, az+O, N+9, 4097)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	h = aB + O
	goto d
P:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	L = aw
	goto j
Q:
	*(*int32)(unsafe.Add(a, _consts[104])) = 48
	h = 0
	goto d
R:
	h = 0
	goto d
B:
	k = 1
	goto c
C:
	s = b + 1212
	if s == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = Fn27764(m, aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn28045(m, aN)
	a = m.M
	switch aM + 1 {
	case 0:
		goto f
	case 1:
		goto f
	default:
	}
k:
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
f:
	goto D
	goto f
}
func Fn13792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var y, b, z, k, A, d, l, B, C, D, E, F, G, g, H, h int32
	var I, J, K, L, n, N, O, f, i, P, o, Q, p, j, R, S int32
	var T, U, V, q, W, e, X, Y, Z, r, aa, ab, s, t, u, ac int32
	var ad, ae, af, ag, ah, v, ai, aj, ak, al, w, am, c int32
	var x, an, ao int64
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = Fn15905(m, l5, 8984097, 33)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2596)) = k
	d = -2
	if k == 0 {
		c = d
		goto b
	}
	l = Fn15905(m, l5, 8984097, 37)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2600)) = l
	if l == 0 {
		c = d
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	D = Fn15168(m, l8, 9082591)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l11 == 0 {
		goto d
	}
	if l10 != 855 {
		goto d
	}
	if D == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn15563(m, F, 9130039, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	Fn15565(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8984097, 49, 8789342)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 20, 786691, n, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 80
	return c
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	base.MemoryCopy(m, C, l4, l5)
	goto g
d:
	e = Fn15125(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2476)) = e
	if e == 0 {
		goto j
	}
	if l8 == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	s = ab & 983047
l:
	t = 0
	u = base.B2i32(z == 1)
	ac = Fn15127(m, e, l8, t, t, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto c
	}
	ae = Fn15141(m, e, 9, l5, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		goto c
	}
	if s == 7 {
		goto m
	}
e:
	v = 0
	ai = Fn15127(m, e, v, l2, v, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		goto c
	}
	c = 1
	goto b
n:
	Fn15565(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = b + 32
	i = Fn15176(m, l11)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	if i == o {
		p = o
		goto o
	}
	Q = Fn28022(m, i)
	a = m.M
	p = Q
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8445663
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(j))) = x
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	an = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ao
	S = Fn15557(m, h, l2, l3, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8984097, 57, 8789342)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 20, 786691, q, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
	goto b
h:
	h = Fn15553(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2480)) = h
	if h != 0 {
		goto n
	}
	goto i
p:
	c = 1
	goto b
j:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8984097, 65, 8789342)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 20, 786691, r, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = d
	goto b
k:
	s = 0
	goto l
c:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8984097, 80, 8789342)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 20, 786691, w, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = d
	goto b
m:
	ag = Fn15141(m, e, 17, l9, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn14045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, c, w, i, j, x, k, y, z, A, B, C, D, E, F int32
	var d, l, n, o, G, g, H, I, e, J, b, K, L, N, O, P int32
	var p, Q, q, R, S, r, s, T, U, V, W, X, t, Y, Z, h int32
	var f, aa int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if w == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if x&8 != 0 {
		d = c
		goto b
	}
	if c != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k < 772 {
		d = c
		goto b
	}
	if k == 65536 {
		d = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if y&32 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if z == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, 146)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = F
b:
	if d == 0 {
		goto c
	}
	l = 24
	n = 28
l:
	o = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(G)+116))
	H = *(*int32)(unsafe.Add(a, uint32(g+l)))
	I = *(*int32)(unsafe.Add(a, uint32(g+n)))
	e = l0 + 336
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, H, I, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = b
	L = Fn15951(m, l1, e, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(q)+116))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+40)))
	if S&8 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r < 772 {
		goto g
	}
	if r != 65536 {
		goto n
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	U = Fn13604(m, l0, 9077927, s+72, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		h = o
		goto f
	}
n:
	if 65 <= uint32(b) {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z == 0 {
		goto p
	}
	if b != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+896)) = b
s:
	h = 1
f:
	f = h
d:
	aa = m.G0
	m.G0 = aa + 32
	return f
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = 16
	n = 20
	goto l
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if A&16 == 0 {
		goto c
	}
	goto j
a:
	return 0
k:
	f = 0
	goto d
m:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8988631, 652, 8932858)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 786691, p, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	goto d
o:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8988631, 671, 8932858)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 80, 786691, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 0
	goto d
p:
	if b != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = b
	goto s
t:
	base.MemoryCopy(m, l0+764, e, b)
	goto u
q:
	base.MemoryCopy(m, l0+832, e, b)
	goto r
}
func Fn14395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, X, Y, o, b, p, c, q, r, s, Z, aa, t, u, v int64
	var ab, ac, w, x, y, ad, ae, z, A, B, C, D, af, ag, E, F int64
	var G, ah, ai, H, I, J, K, L int64
	var N, O, P, d, e, Q, R, f, g, h, S, T, i, j, U, V int32
	var k, W int32
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	n = l * l
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(n)
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	o = X * Y
	b = 32
	p = o + int64(uint64(n)>>(uint(b)%64))
	c = 4294967295
	q = p&c + o
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(q)
	N = base.I32_wrap_i64(int64(uint64(q) >> (uint(b) % 64)))
	O = N + base.I32_wrap_i64(int64(uint64(p)>>(uint(b)%64)))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	s = base.I64_extend_i32_u(O) + r*r
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	t = Z * aa
	u = s&c + t
	v = u&c + t
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(v)
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	w = ab * ac
	P = base.I32_wrap_i64(int64(uint64(s) >> (uint(b) % 64)))
	d = P + base.B2i32(uint32(O) < uint32(N))
	e = d + base.I32_wrap_i64(int64(uint64(u)>>(uint(b)%64)))
	Q = e + base.I32_wrap_i64(int64(uint64(v)>>(uint(b)%64)))
	x = w + base.I64_extend_i32_u(Q)
	y = x&c + w
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	z = ad * ae
	A = y&c + z
	B = A&c + z
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(B)
	R = base.B2i32(uint32(d) < uint32(P)) + base.B2i32(uint32(e) < uint32(d)) + base.B2i32(uint32(Q) < uint32(e))
	f = R + base.I32_wrap_i64(int64(uint64(x)>>(uint(b)%64)))
	g = f + base.I32_wrap_i64(int64(uint64(y)>>(uint(b)%64)))
	h = g + base.I32_wrap_i64(int64(uint64(A)>>(uint(b)%64)))
	S = h + base.I32_wrap_i64(int64(uint64(B)>>(uint(b)%64)))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	D = base.I64_extend_i32_u(S) + C*C
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	E = af * ag
	F = D&c + E
	G = F&c + E
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(G)
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	H = ah * ai
	T = base.B2i32(uint32(f) < uint32(R)) + base.B2i32(uint32(g) < uint32(f)) + base.B2i32(uint32(h) < uint32(g)) + base.B2i32(uint32(S) < uint32(h))
	i = T + base.I32_wrap_i64(int64(uint64(D)>>(uint(b)%64)))
	j = i + base.I32_wrap_i64(int64(uint64(F)>>(uint(b)%64)))
	U = j + base.I32_wrap_i64(int64(uint64(G)>>(uint(b)%64)))
	I = H + base.I64_extend_i32_u(U)
	J = I&c + H
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(J)
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	V = base.B2i32(uint32(i) < uint32(T)) + base.B2i32(uint32(j) < uint32(i)) + base.B2i32(uint32(U) < uint32(j))
	k = V + base.I32_wrap_i64(int64(uint64(I)>>(uint(b)%64)))
	W = k + base.I32_wrap_i64(int64(uint64(J)>>(uint(b)%64)))
	L = K*K + base.I64_extend_i32_u(W)
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(int64(uint64(L)>>(uint(b)%64))) + (base.B2i32(uint32(k) < uint32(V)) + base.B2i32(uint32(W) < uint32(k)))
	return
}
func Fn15064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, w, c, k, e, x, y, z, A, B, l, C, D, E, F int32
	var G, n, H, I, J, K, o, L, N, O, P, f, g, p, h, Q int32
	var q, r, R, S, i, T, U, V, s, W, X, Y, Z, aa, ab, ac int32
	var t, ad, ae, af, ag, u, ah, ai, aj, v, ak, al, am, d int32
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == j {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = w
e:
	if b == 0 {
		goto f
	}
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 4, 5, 6, 7, 8:
		goto i
	case 9:
		goto j
	case 10:
		goto c
	case 11:
		goto k
	case 12:
		goto l
	default:
	}
	switch l1 - 101 {
	case 0:
		goto m
	default:
	case 12:
		goto n
	case 28:
		goto o
	}
i:
	al = Fn14304(m, c, l1, l2, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
b:
	return d
d:
	c = 0
	goto e
f:
	return base.B2i32(l1 == 2)
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = Fn15144(m, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 1
	return v
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	return u
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa & -16
	ab = Fn14304(m, c, 101, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae | af&15
	return ab
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return Z
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	f = O
	g = P
q:
	if f != g {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 0 {
		goto s
	}
	U = Fn14304(m, c, 11, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X | Y&15
	return U
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = J - K
	if 0 < o {
		d = o
		goto b
	}
	L = Fn14304(m, c, 10, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = F - G
	if 0 < n {
		d = n
		goto b
	}
	H = Fn14304(m, c, 13, l2, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return H
h:
	l = 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C <= 0 {
		d = l
		goto b
	}
	if c == 0 {
		d = l
		goto b
	}
	D = Fn14304(m, c, 2, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = Fn15127(m, k, e, e, e, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = j
		goto b
	}
	A = Fn14304(m, c, 1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return A
	}
a:
	return 0
r:
	p = 0
	h = Fn15062(m, l0, p, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h < 0 {
		d = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g-f != q-r {
		f = r
		g = q
		goto q
	}
	d = h
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn15134(m, S, b+32, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if 0 < i {
		goto c
	}
	d = i
	goto b
p:
	return 0
}
func Fn15414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, d, z, A, e, B, C, f, D, E, g, F, G, j, H int64
	var I, h, J, K, i, L, N, b, c, k, l, n, o, p, q, r int64
	var s, t, u, v, w int64
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = x + y
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = z + A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	f = B + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	g = D + E
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	j = F + G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	h = H + I
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	i = J + K
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	L = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	b = 72057594037927935
	c = 56
	k = f&b + int64(uint64(e)>>(uint(c)%64))
	l = g&b + int64(uint64(f)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(k)>>(uint(c)%64)) + l&b
	n = e&b + int64(uint64(d)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k&b + int64(uint64(n)>>(uint(c)%64))
	o = i&b + int64(uint64(h)>>(uint(c)%64))
	p = L + N
	q = int64(uint64(i)>>(uint(c)%64)) + p&b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = int64(uint64(o)>>(uint(c)%64)) + q&b
	r = int64(uint64(p) >> (uint(c) % 64))
	s = d&b + r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n&b + int64(uint64(s)>>(uint(c)%64))
	t = int64(uint64(q) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t + s&b
	u = r + j
	v = h&b + int64(uint64(u)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = o&b + int64(uint64(v)>>(uint(c)%64))
	w = u&b + int64(uint64(g)>>(uint(c)%64)) + t
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v&b + int64(uint64(w)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w&b + int64(uint64(l)>>(uint(c)%64))
	return
}
func Fn16046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, h, C, D, E, j, F, k, l, n, f, o, G, H, p int32
	var q, i, r, I, J, s, K, d, t, L, N, O, u, v, P, w int32
	var Q, g, c, R, S, x, T, U, y, z, V, W, X, Y, e int32
	var A, Z, aa, ab, ac int64
	B = m.G0
	b = B - 32
	m.G0 = b
	h = Fn15829(m, l0, 1)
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
	c = Fn16049(m, l1, Q, g)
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
	Fn15908(m, T, 8986368, 800)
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
	z = Fn15919(m, x, 8986368, 804)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	if z != 0 {
		goto d
	}
	Fn16042(m, c)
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
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786691, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto b
g:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[139]))
	if n == 0 {
		i = l
		goto e
	}
	f = 23473312
	o = n
l:
	G = Fn28015(m, o, l1)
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
	N = Fn28015(m, L, l1)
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
	v = Fn16509(m, u, 10152, 10145)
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
	Fn16527(m, g, 10145)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10144
	goto t
k:
	e = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	X = Fn15023(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	e = c
	goto b
}
func Fn16480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, aR, aS, h, i, aT, o, ab, ac, p, j, aU, g, ad, aV, ae int32
	var aW, b, aX, aY, aZ, af, k, l, ag, ah, ai, a0, aj, a1, ak, a2 int32
	var x, a3, a4, a5, a6, a7, a8, a9, al, ba, am, y, bb, q, an, r int32
	var z, A, ao, ap, bc, bd, B, C, D, aq, be, bf, E, bg, bh, ar int32
	var as, at, au, bi, av, bj, aw, F, bk, s, ax, t, G, H, ay, az int32
	var bl, bm, I, J, K, aA, bn, bo, L, bp, bq, aB, aC, u, c, br int32
	var N, bs, bt, bu, bv, bw, aD, bx, by, aE, d, e, f, bz, bA, aF int32
	var bB, O, aG, aH, bC, aI, P, bD, v, aJ, w, Q, R, aK, aL, bE int32
	var bF, S, T, U, aM, bG, bH, V, bI, bJ, aN, aO, bK, bL, bM, n int32
	var bN, bO, bP, bQ, bR, bS, bT, aP, W int32
	var X, bU, aQ, Y, Z, bV, bW int64
	aa = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(aS == 1) == 0 {
		W = aa
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = 0
	i = 0
	if h == i {
		g = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT == 0 {
		g = i
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(bU) < uint64(X) {
		g = i
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if o == 0 {
		j = o
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab < 2 {
		j = o
		goto d
	}
	aQ = base.I64_extend_i32_u(ab)
	ac = o
	Y = aQ
	Z = aQ<<2 - 4
q:
	p = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_wrap_i64(int64(uint64(X)>>(uint(Z)%64)))&15<<2)))
	if p == 0 {
		j = p
		goto d
	}
	if 2 < uint64(Y) {
		ac = p
		Y = Y - 1
		Z = Z - 4
		goto q
	}
	j = p
d:
	if j == 0 {
		g = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(X)&15<<2)))
	g = aU
c:
	if g != 0 {
		W = g
		goto f
	}
	ad = 0
	if l1 != 0 {
		b = l1
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = Fn14379(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ae != 0 {
		b = ae
		goto g
	}
	n = 0
r:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if base.B2i32(bO == 1) == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bR = Fn16097(m, bQ, 0, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto t
	}
	aP = n
u:
	W = aP
f:
	return W
g:
	Fn14384(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn14386(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af == 0 {
		goto w
	}
	u = af
x:
	c = Fn14407(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if c != 0 {
		goto y
	}
	aE = 138
z:
	d = u
	e = aE
	f = 524291
b:
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8976826, e, 8764142)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aF = 0
	Fn15028(m, 4, f, aF, aF)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	O = d
	aG = aa
A:
	if b != 0 {
		goto B
	}
h:
	if b != l1 {
		goto C
	}
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bL != O {
		goto E
	}
F:
	n = aG
	goto r
a:
	return 0
v:
	d = ad
	e = 120
	f = 524291
	goto b
w:
	k = 140
	l = 127
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		d = ad
		e = l
		f = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ai == 0 {
		goto H
	}
	Fn14384(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = Fn14386(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ak = Fn14386(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = Fn14386(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	a4 = Fn14450(m, ak, ah, 23346280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto e
	}
	a6 = Fn14450(m, x, ai, 23346280)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto e
	}
	a8 = Fn14480(m, aj, ak, x, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto I
	}
e:
	if b != 0 {
		goto J
	}
i:
	d = 0
	e = l
	f = k
	goto b
G:
	d = 0
	e = l
	f = k
	goto b
H:
	d = 0
	e = l
	f = k
	goto b
I:
	at = 0
	au = Fn14463(m, at, ag, aj, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
j:
	if au == 0 {
		d = at
		e = l
		f = k
		goto b
	}
	u = au
	goto x
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if al != 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = ba - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(bb+am<<2)))
	if uint32(y) <= uint32(q) {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = y - q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an - r
	z = 1
	A = (an - z) & 15
	if r&z == 0 {
		B = r
		C = A
		goto l
	}
	ao = 1
	ap = r - ao
	if A != 0 {
		B = ap
		C = A - ao
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	B = ap
	C = 15
l:
	if y == q+z {
		goto k
	}
	D = C
	aq = B
M:
	if D == 0 {
		goto N
	}
	E = D - 1
O:
	if E != 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	ar = 15
Q:
	as = aq - 2
	if as != 0 {
		D = ar
		aq = as
		goto M
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al - 1
	goto i
N:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	E = 15
	goto O
P:
	ar = E - 1
	goto Q
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if av != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = bj - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(bk+aw<<2)))
	if uint32(F) <= uint32(s) {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = F - s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax - t
	G = 1
	H = (ax - G) & 15
	if t&G == 0 {
		I = t
		J = H
		goto n
	}
	ay = 1
	az = t - ay
	if H != 0 {
		I = az
		J = H - ay
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	I = az
	J = 15
n:
	if F == s+G {
		goto m
	}
	K = J
	aA = I
S:
	if K == 0 {
		goto T
	}
	L = K - 1
U:
	if L != 0 {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	aB = 15
W:
	aC = aA - 2
	if aC != 0 {
		K = aB
		aA = aC
		goto S
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av - 1
	goto j
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	L = 15
	goto U
V:
	aB = L - 1
	goto W
y:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	bs = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs&-4 | (bt&1 | 4) | 2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aD = Fn16434(m, 0, u, c, b, bv, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14406(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aD == 0 {
		aE = 149
		goto z
	}
	O = u
	aG = aD
	goto A
B:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = bC - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(bD+aI<<2)))
	if uint32(P) <= uint32(v) {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = P - v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ - w
	Q = 1
	R = (aJ - Q) & 15
	if w&Q == 0 {
		S = w
		T = R
		goto p
	}
	aK = 1
	aL = w - aK
	if R != 0 {
		S = aL
		T = R - aK
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	S = aL
	T = 15
p:
	if P == v+Q {
		goto o
	}
	U = T
	aM = S
Y:
	if U == 0 {
		goto Z
	}
	V = U - 1
aa:
	if V != 0 {
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	aN = 15
ac:
	aO = aM - 2
	if aO != 0 {
		U = aN
		aM = aO
		goto Y
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH - 1
	goto h
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	V = 15
	goto aa
ab:
	aN = V - 1
	goto ac
C:
	Fn14383(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto D
E:
	Fn14406(m, O)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto F
s:
	Fn16433(m, n)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	return 0
t:
	Fn16433(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aP = 0
	goto u
}
func Fn16523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, d, c, e, q, E, n, g, F, r, G, o, h, i, H int32
	var s, t, u, I, J, K, L, v, N, w, p, x, O, j, P, Q int32
	var f, R, y, S, T, k, z, A, U, V, W, X, B, Y, C, Z int32
	var aa, ab, b int32
	l = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = -1
	if l0 == l {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	if l1 == 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = Fn16130(m, d+12, P, e, 4, q, Q, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	if f == y {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(S+T<<2) <= uint32(f) {
		goto f
	}
	k = f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		goto h
	}
	W = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, d+12, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	B = W
i:
	if B != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y + 1
	C = k + 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(C) < uint32(Z+aa<<2) {
		k = C
		goto g
	}
c:
	if f == 0 {
		b = c
		goto a
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = (f - ab) >> 2
a:
	m.G0 = d + 16
	return b
d:
	if 0 < e {
		goto j
	}
k:
	if l2 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = c
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = E
	g = l
l:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == F {
		goto m
	}
	r = g + 1
	if e != r {
		n = n + 4
		g = r
		goto l
	}
	goto k
m:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		b = g
		goto a
	}
	b = g
	goto a
e:
	if 0 < e {
		goto n
	}
	j = c
o:
	if l2 == 0 {
		b = j
		goto a
	}
	if j != -1 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = -1
	goto a
n:
	o = 0
	h = l
	i = c
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = H + o
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		goto q
	}
	K = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, t, d+12, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	v = K
r:
	if v == 0 {
		goto s
	}
	p = i
t:
	x = h + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x < O {
		o = o + 4
		h = x
		i = p
		goto p
	}
	j = p
	goto o
q:
	I = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d+12, s)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		v = I
		goto r
	}
b:
	return 0
s:
	if l2 == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	if i == -1 {
		goto v
	}
	w = i
w:
	p = w
	goto t
u:
	b = h
	goto a
v:
	w = h
	goto w
h:
	U = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d+12, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	B = U
	goto i
}
func Fn17102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var g, ae, af, ag, e, h, ah, ai, aj, f int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l0 - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 14:
		goto g
	case 15:
		goto h
	case 16:
		goto i
	}
b:
	f = 1
d:
	return f
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	goto b
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	goto b
g:
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+220))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn15908(m, af, 8989387, 144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	if g == e {
		goto b
	}
	h = Fn15919(m, g, 8989387, 147)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	if h != 0 {
		goto b
	}
	f = e
	goto d
e:
	Fn15879(m, 3, b, b+116)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn17103(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn14151(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn16639(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn16653(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn16964(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn16624(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn16763(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn16527(m, W, 10527)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn16693(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn14151(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn15908(m, ac, 8989387, 98)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = c
	E = Fn15876(m, 3, b, b+116)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	f = d
	goto d
f:
	Fn15879(m, 3, b, b+116)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn17103(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn14151(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn16639(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn16653(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn16964(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn16624(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn16763(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn16527(m, y, 10527)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn16693(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn14151(m, C)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return 0
}
func Fn17333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn17737(m *base.Module, l0 int32) {
	a := m.M
	var N, b, f, c, g, t, h, i, O, d, u, v, w, x, j, k int32
	var y, e, z, l, A, n, B, o, C, D, E, p, q, F, r, G int32
	var H, s, I, J int32
	var K, L int64
	N = m.G0
	b = N - 16
	f = 256
	c = 1
	for {
		g = int32(uint32(f) >> 1)
		if g != 0 {
			t = 2
			h = 0
			i = l0
			for {
				O = *(*int32)(unsafe.Add(a, uint32(f&510<<(uint(t)%32)+23643344+(h^-1)<<2)))
				d = i
				u = c
				for {
					v = d + c<<(uint(t)%32)
					w = *(*int32)(unsafe.Add(a, uint32(v)))
					x = *(*int32)(unsafe.Add(a, uint32(d)))
					j = w + x
					k = 8380417
					y = j - k
					e = -1
					z = 31
					l = y & (j ^ e) >> (uint(z) % 32)
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
					A = l ^ e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
					*(*int32)(unsafe.Add(a, uint32(d))) = A&y | j&l
					K = base.I64_extend_i32_u(x-w+k) * base.I64_extend_i32_u(8380417-O)
					n = base.I32_wrap_i64(int64(uint64(K*4236238847&4294967295*8380417+K) >> 32))
					B = n - k
					o = B & (n ^ e) >> (uint(z) % 32)
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
					C = o ^ e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
					*(*int32)(unsafe.Add(a, uint32(v))) = C&B | n&o
					D = u - 1
					if D != 0 {
						d = d + 4
						u = D
						continue
					}
					break
					break
				}
				E = h + 1
				if E != g {
					h = E
					i = i + c<<3
					continue
				}
				break
				break
			}
			p = c << 1
		} else {
			p = c << 1
		}
		if p < 256 {
			f = g
			c = p
			continue
		}
		break
		break
	}
	q = 0
	for {
		F = l0 + q
		L = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
		r = base.I32_wrap_i64(int64(uint64(L*8395782&4294967294*8380417+L*41978) >> 32))
		G = r - 8380417
		H = -1
		s = G & (r ^ H) >> 31
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		I = s ^ H
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
		*(*int32)(unsafe.Add(a, uint32(F))) = G&I | r&s
		J = q + 4
		if J != 1024 {
			q = J
			continue
		}
		break
		break
	}
	return
}
func Fn18613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, v, O, w, x, y, P, Q, R, z, S, A, B, T, U int32
	var i, V, d, W, X, e, j, Y, k, Z, C, D, aa, E, ab, ac int32
	var f, l, ad, n, ae, F, G, af, H, ag, ah, g, o, ai, p, aj int32
	var I, J, ak, K, al, am, q, an, ao, ap, L, aq, ar, r, as, at int32
	var au, s, av, h, aw, ax, ay, az, t, aA, aB, aC, aD, aE, aF, u int32
	var aG, aH, aI, aJ, aK, aL, b int32
	N = m.G0
	c = N - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = O
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto d
	}
	y = l0 + 8
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = Fn17141(m, y, x, P, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = 1
	B = int32(uint32(S)>>(uint(A)%32)) & A
j:
	if B == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8985719, 307, 8529586)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 183, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = i
b:
	m.G0 = c + 16
	return b
f:
	w = 0
	goto g
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto k
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw != 0 {
		goto m
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD != 0 {
		goto o
	}
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aK = Fn16006(m, aJ, l1+32, l0+56, l0+60)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		b = base.B2i32(aK != 0)
		goto b
	}
a:
	return 0
h:
	b = 0
	goto b
i:
	B = 0
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 4 {
		goto p
	}
	ao = Fn15974(m, d, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8985719, 333, 8529586)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 57, 125, s, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = s
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto l
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = X
	j = 9121119
r:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	k = Fn15868(m, Y)
	a = m.M
	Z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	C = Fn15868(m, Z)
	a = m.M
	if k != C {
		E = C
		goto s
	}
	D = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 0 {
		e = e + D
		j = j + D
		goto r
	}
	E = k
s:
	if k-E == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f = ac
	l = 9010314
u:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	n = Fn15868(m, ad)
	a = m.M
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	F = Fn15868(m, ae)
	a = m.M
	if n != F {
		H = F
		goto v
	}
	G = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if af != 0 {
		f = f + G
		l = l + G
		goto u
	}
	H = n
v:
	if n-H == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	g = ah
	o = 9010416
x:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	p = Fn15868(m, ai)
	a = m.M
	aj = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	I = Fn15868(m, aj)
	a = m.M
	if p != I {
		K = I
		goto y
	}
	J = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak != 0 {
		g = g + J
		o = o + J
		goto x
	}
	K = p
y:
	if p-K == 0 {
		goto z
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8985719, 321, 8529586)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 125, q, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = q
	goto b
t:
	h = 0
	goto c
w:
	h = 1
	goto c
z:
	h = 2
	goto c
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(L) < 3 {
		h = L
		goto c
	}
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8985719, 328, 8529586)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 125, r, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = r
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, ax, ay, 8985719, 339)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = Fn15993(m, aA, l0+24, t, l0+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		b = t
		goto b
	}
	goto n
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, aE, 8985719, 347)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = Fn15993(m, aG, l0+16, u, l0+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = u
		goto b
	}
	goto e
	goto e
}
func Fn18866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, X, b, Y, Z, aa, ab, h, ac, ad, ae, af, e, ag, f, ah int32
	var ai, aj, ak, al, am, c, an, D, ao, ap, q, aq, ar, as, i, at int32
	var E, F, au, av, aw, ax, d, r, G, ay, j, s, H, az, aA, aB int32
	var aC, t, aD, aE, aF, aG, k, I, u, g, l, v, aH, w, aI, J int32
	var K, aJ, L, n, x, aK, y, aL, N, O, aM, P, o, z, aN, A int32
	var aO, Q, R, aP, S, B, T, U, aQ, aR, aS, aT, V, W, C, aU int32
	p = 0
	if l0 == p {
		C = p
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn14850(m, X, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		C = p
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if Z == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto h
	}
	if f == 0 {
		goto p
	}
	ah = Fn15931(m, f, 8914743)
	a = m.M
	if ah == 0 {
		goto q
	}
	aj = Fn15931(m, f, 8915227)
	a = m.M
	if aj == 0 {
		goto r
	}
	al = Fn15931(m, f, 8891173)
	a = m.M
	if al != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[140]))
	c = am
c:
	if c < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = c
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 0 {
		goto t
	}
	ar = Fn14840(m, b, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = base.B2i32(0 < ar)
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if at&3 == 0 {
		d = i
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto i
	}
	if i == 0 {
		goto v
	}
	au = Fn14829(m, b, E, F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = base.B2i32(au != 0)
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if r != -1 {
		goto w
	}
	u = d
x:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto y
	}
	W = u
z:
	if W == 0 {
		goto b
	}
	C = b
g:
	return C
b:
	Fn14824(m, b)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		return 0
	}
a:
	return 0
m:
	aa = Fn18867(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	goto b
n:
	if h == 0 {
		goto A
	}
	ac = Fn15931(m, h, 8476394)
	a = m.M
	if ac == 0 {
		goto B
	}
	ae = Fn15931(m, h, 8775802)
	a = m.M
	if ae != 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, _consts[141]))
	e = af
e:
	if e < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = e
	goto o
A:
	e = 1
	goto e
B:
	ad = *(*int32)(unsafe.Add(a, _consts[142]))
	e = ad
	goto e
C:
	e = -1
	goto e
p:
	c = 4
	goto c
q:
	ai = *(*int32)(unsafe.Add(a, _consts[143]))
	c = ai
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, _consts[144]))
	c = ak
	goto c
s:
	c = -1
	goto c
t:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8977466, 1255, 8624698)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 177, q, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = q
	goto u
i:
	if i == 0 {
		goto D
	}
	aw = Fn14827(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = base.B2i32(aw != 0)
	goto d
v:
	d = 0
	goto d
D:
	d = 0
	goto d
w:
	if d == 0 {
		goto b
	}
	G = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(r) {
		k = G
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if j == 0 {
		k = G
		goto f
	}
	s = 1
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if az != s {
		t = H
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 1 {
		t = H
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = base.B2i32(aC == 0)
j:
	if t != 0 {
		k = s
		goto f
	}
	if r == 1 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF & -4097
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 1
	k = s
f:
	I = k
F:
	u = base.B2i32(I != 0)
	goto x
E:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD | 4096
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 1
	I = 1
	goto F
y:
	if u == 0 {
		goto b
	}
	if g == 0 {
		goto G
	}
	l = g
	v = 8472840
H:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	w = Fn15868(m, aH)
	a = m.M
	aI = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	J = Fn15868(m, aI)
	a = m.M
	if w != J {
		L = J
		goto I
	}
	K = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aJ != 0 {
		l = l + K
		v = v + K
		goto H
	}
	L = w
I:
	if w-L == 0 {
		B = 23372112
		goto k
	}
	n = g
	x = 8923677
J:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = Fn15868(m, aK)
	a = m.M
	aL = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	N = Fn15868(m, aL)
	a = m.M
	if y != N {
		P = N
		goto K
	}
	O = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aM != 0 {
		n = n + O
		x = x + O
		goto J
	}
	P = y
K:
	if y-P == 0 {
		B = 23372120
		goto k
	}
	o = g
	z = 8441166
L:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = Fn15868(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	Q = Fn15868(m, aO)
	a = m.M
	if A != Q {
		S = Q
		goto M
	}
	R = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP != 0 {
		o = o + R
		z = z + R
		goto L
	}
	S = A
M:
	if A-S != 0 {
		goto N
	}
	B = 23372128
k:
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != -1 {
		U = T
		goto l
	}
N:
	V = 0
O:
	W = base.B2i32(V != 0)
	goto z
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ & -24577
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS | U
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT + 1
	V = 1
	goto O
G:
	U = 0
	goto l
}
func Fn19902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, b, l, n, o, p, x, N, O, P, q, y, z, e, Q int32
	var R, f, d, g, S, T, c, A, B, C, h, i, D, U, j, V int32
	var W, E, X, Y, Z, F, aa, ab, ac, G, ad, ae, af, r, s, t int32
	var k, H, ag, ah, ai, u, I, v, w, aj int32
	var ak, al, J int64
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto e
	}
	b = l0 + 208
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		w = -2
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = al + base.I64_extend_i32_u(l2)
	if 2305843009213693952 < uint64(J) {
		w = -1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	l = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if l == 0 {
		goto f
	}
	if l2 == 0 {
		v = l
		goto b
	}
	n = l1
	o = l2
	p = l
g:
	x = p + (b - -64)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	P = N ^ O
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(P)
	q = 1
	y = o - q
	z = n + q
	e = (p + q) & 15
	if e == 0 {
		goto h
	}
	if o != 1 {
		n = z
		o = y
		p = e
		goto g
	}
h:
	if e != 0 {
		v = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[Q].(func(*base.Module, int32, int32))(m, b - -64, l0+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	f = y
	d = z
i:
	g = f & -16
	if g != 0 {
		goto j
	}
	c = f
	A = d
k:
	if c == 0 {
		goto d
	}
	B = c & 3
	C = 0
	if 4 <= uint32(c) {
		goto l
	}
	s = C
m:
	t = d + (s + g)
	k = s + b - -64
	H = B
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ai = ag ^ ah
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	u = 1
	I = H - u
	if I != 0 {
		t = t + u
		k = k + u
		H = I
		goto n
	}
d:
	v = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = v
	w = 0
a:
	aj = m.G0
	m.G0 = aj + 32
	return base.B2i32(w == 0)
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = l2
	d = l1
	goto i
c:
	return 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[S].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, d, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	c = f & 15
	A = d + g
	goto k
l:
	h = C
o:
	i = h + b
	D = i - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	j = h + A
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = U ^ V
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(W)
	E = i + 65
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	Z = X ^ Y
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Z)
	F = i + 66
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	ac = aa ^ ab
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ac)
	G = i + 67
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	af = ad ^ ae
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(af)
	r = h + 4
	if c&-4 != r {
		h = r
		goto o
	}
	if B == 0 {
		goto d
	}
	s = r
	goto m
}
func Fn20081(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		F = int32(*(*uint16)(unsafe.Add(a, uint32(l1&c<<(uint(c)%32))+uint32(_consts[145]))))
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(F)
		return
	}
}
func Fn20285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, e, v, b, w, x, k, l, y, z, n, A, o, B, C, D int32
	var p, g, q, E, r, F, h, G, H, I, s, J, K, c, L, i int32
	var t, u, N, O, P, Q, d, R, f, S, T, U int32
	j = l2
	e = l3
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w != 0 {
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1:
		g = 0
		goto e
	default:
	}
	k = 2
	l = l1 - k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = base.I32_div_u_s(y, int32(5))
	n = 1
	A = base.I32_rem_u_s(l, z+n)
	o = l - A
	B = *(*int32)(unsafe.Add(a, _consts[146]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	D = base.I32_div_u_s(B, C)
	if o+n == D {
		goto f
	}
	p = k
g:
	g = p + o
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+220))
	r = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, g, b+44, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 0 {
		goto i
	}
	s = (l1 + (g ^ -1)) * 5
	if s < 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = K + s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == j {
		goto k
	}
l:
	u = Fn20023(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	if u != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	O = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(O)
	P = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(P)
	Q = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(Q)
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if R&32 != 0 {
		goto m
	}
	Fn19977(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 74300
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	Fn19918(m, 11, 9006668, b+32)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 11
		goto a
	}
b:
	return
f:
	p = 3
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74313
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	Fn19918(m, 11, 9006668, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 74318
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	Fn19918(m, 11, 9006668, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	goto c
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+1))
	t = 8
	if int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(i, t) == e {
		goto c
	}
	goto l
m:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = T - 1
	goto a
}
func Fn20376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, R, b, s, t, c, S, f, g, h, u, T, U, v, d int32
	var i, w, V, W, x, y, j, z, A, B, k, C, X, Y, D, E int32
	var F, G, H, I, J, e, Z, aa, l, n, o, K, ab, ac, L, N int32
	var p, O, P, Q int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < r {
		goto e
	}
f:
	Q = 0
g:
	return Q
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = q
h:
	s = base.B2i32(uint32(b) < 2)
	t = R + (b^s)<<4
	c = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if l2 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	f = S
	g = l2
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == u {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[147]))))
	if T != U {
		goto k
	}
l:
	v = 1
	f = f + v
	g = g + v
	goto i
b:
	P = b + 1
	if P != r {
		b = P
		goto h
	}
	goto f
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 0 {
		goto m
	}
	y = x
	j = l1 + 1
	z = 0
n:
	A = (z + y&223) * -1640531535
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B != 0 {
		y = B
		j = j + 1
		z = A
		goto n
	}
	k = A
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		goto p
	}
	E = c + 28
	F = c + 32
q:
	G = 25704900
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	if H == 0 {
		p = G
		goto c
	}
	I = F
	J = H
r:
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k != Z {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = aa
	n = l1
s:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o == K {
		goto t
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[147]))))
	if ab != ac {
		goto d
	}
u:
	L = 1
	l = l + L
	n = n + L
	goto s
k:
	if s != b {
		goto b
	}
	d = 0
v:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+l2))))
	if i == w {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[147]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))))
	if V != W {
		goto b
	}
x:
	d = d + 1
	goto v
j:
	if h != 0 {
		goto l
	}
	goto a
w:
	if i != 0 {
		goto x
	}
	goto a
m:
	k = 0
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = base.I32_rem_u_s(k, X)
	D = C + Y<<3
	E = D
	F = D + 4
	goto q
c:
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if O != 0 {
		Q = O
		goto g
	}
	goto b
y:
	p = G
	goto c
d:
	N = J - 1
	if N != 0 {
		I = e
		J = N
		goto r
	}
	goto y
t:
	if o != 0 {
		goto u
	}
	p = e
	goto c
}
func Fn20542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, i, s, t, u, v, j, w, x, y, c, z, A, B, C int32
	var D, f, E, F, G, g, H, I, J, K, h, b, k, l, L, N int32
	var n, O, P, Q, R, S, T, U, V, W int32
	var o, p, q, r int64
	_ = F
	d = l2
	e = l4
	if base.B2i32(d == 86)&base.B2i32(e == 89) != 0 {
		goto d
	}
	if d != 87 {
		goto g
	}
	switch e - 86 {
	case 0, 3:
		goto d
	default:
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	if u != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[150]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = J
j:
	if h == 0 {
		goto b
	}
	b = h
e:
	k = 0
	base.MemoryFill(m, b, k, int32(100))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(d)
	if l1 != 0 {
		goto k
	}
	l = 90
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(l)
	if l6 == 0 {
		goto m
	}
	n = l6
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(base.B2i32(l1 == k))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(n)
	O = Fn20703(m, l0, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	Q = Fn20703(m, l0, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	return b
b:
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
f:
	return 0
d:
	Fn19984(m, l0, 8665416, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	s = Fn19943(m, i, 100)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		h = s
		goto j
	}
a:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	j = m.T0[v].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(x) <= 99 {
		goto r
	}
s:
	o = *(*int64)(unsafe.Add(a, _consts[153]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[154])))
	if o-p <= q {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[150]))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[156]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[154]))
	f = B + D
	*(*int32)(unsafe.Add(a, _consts[154])) = f
	E = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(E) < uint32(f) {
		goto u
	}
v:
	F = 25704452
	G = *(*int32)(unsafe.Add(a, _consts[158]))
	g = G + 1
	*(*int32)(unsafe.Add(a, _consts[158])) = g
	H = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(g) <= uint32(H) {
		b = c
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = g
	b = c
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[152])) = 100
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[155])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[160]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, _consts[157])) = f
	goto v
k:
	l = l1
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+80))
	n = N << 30 >> 31 & 67
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, T, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, V, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, c, b, n, o, p, i, q, h, z, r, A, B, C, d, e int32
	var j, D, E, F, G, s, H, t, u, v, k, I, J, K, L, f int32
	var w, l, N, O, P, Q, g, x int32
	_, _ = J, O
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	b = 0
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b))))
	switch n - 105 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
		goto f
	default:
	}
	if n != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N <= l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = Q + l*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = 86
a:
	m.G0 = c + 16
	return
d:
	b = b + 1
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 4
	u = l1 + b
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if I <= k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = L + k*20
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = 73
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto i
	}
	i = 77
j:
	q = l1 + b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z <= h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = C + h*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(e)
	j = h
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if E != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j < 0 {
		goto m
	}
	s = j
n:
	Fn20118(m, l0, F+s*20, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	b = b + 1
	goto b
i:
	i = 118
	goto j
k:
	r = 0
	A = Fn20127(m, l0, i, r, q, r)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = A
		goto l
	}
c:
	return
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	s = G - 1
	goto n
h:
	J = Fn20127(m, l0, 73, v, u, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	b = b + 1
	goto b
g:
	O = Fn20127(m, l0, 86, l1, b, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn20695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, u, k, b, l, n, o, p, q, r, s, f, g, v, c, d int32
	var w, x, t, h, j, y, z, A, B, C, D, i int32
	e = 0
	u = m.G0
	k = u - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if t&32768 != 0 {
		goto d
	}
	h = 0
	if t&4096 == h {
		i = h
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+35)))
	if y&16 == 0 {
		i = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+404))
	if z != 0 {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+200))
	if A != 0 {
		i = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+384))
	if B <= 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+408))
	if C == 0 {
		i = h
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	Fn19984(m, l0, 8919598, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	i = 1
c:
	m.G0 = k + 16
	return i
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		goto h
	}
	if l&223 != 83 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if n == 0 {
		goto j
	}
	if n&223 != 81 {
		goto k
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o == 0 {
		goto l
	}
	if o&223 != 76 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if p == 0 {
		goto n
	}
	if p&223 != 73 {
		goto o
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q == 0 {
		goto p
	}
	if q&223 != 84 {
		goto q
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r == 0 {
		goto r
	}
	if r&223 != 69 {
		goto s
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if s == 0 {
		goto t
	}
	if s == 95 {
		goto d
	}
	f = s + 23764176
	g = 9006373
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = g
	d = v
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))))
	if d == x {
		goto d
	}
	goto f
h:
	c = 9006367
	d = e
	goto a
i:
	f = l + 23764176
	g = 9006367
	goto b
j:
	c = 9006368
	d = e
	goto a
k:
	f = n + 23764176
	g = 9006368
	goto b
l:
	c = 9006369
	d = e
	goto a
m:
	f = o + 23764176
	g = 9006369
	goto b
n:
	c = 9006370
	d = e
	goto a
o:
	f = p + 23764176
	g = 9006370
	goto b
p:
	c = 9006371
	d = e
	goto a
q:
	f = q + 23764176
	g = 9006371
	goto b
r:
	c = 9006372
	d = e
	goto a
s:
	f = r + 23764176
	g = 9006372
	goto b
t:
	c = 9006373
	d = e
	goto a
g:
	return 0
}
func Fn20706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[161]))))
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[161]))))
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
	H = 8422027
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[147]))))
	s = ai
	t = J
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[147]))))
	if s != ak {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l2 != 0 {
		goto r
	}
	K = 9357320
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn19984(m, l0, 9031535, c)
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
	X = Fn20127(m, d, 73, i, l3, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto a
	}
b:
	return
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Fn19943(m, ar, 8)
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
	at = Fn20544(m, d, 74, N, l3, N, v, -14)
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
	af = Fn28029(m, b, 9160106)
	a = m.M
	E = af & 1073741823
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	ah = Fn20109(m, b, z, E+base.B2i32(ag != 0), 1)
	a = m.M
	F = ah
	goto d
j:
	C = f
	R = O
	D = b + f
	goto l
p:
	am = Fn20188(m, b, c+24)
	a = m.M
	if l2 != 0 {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Fn19943(m, an, 8)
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
	ap = Fn20544(m, d, 154, L, l3, L, u, -13)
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
	J = 8422028
	goto o
C:
	s = 0
	t = 8422028
	goto g
r:
	K = 9227324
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
func Fn20908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, v, n, w, x, y, z, b, e, i, o, A, B, C, D int32
	var c, g, E, F, p, G, H, I, d, j, h, J, q, K, f, r int32
	var k, s, L, l, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y int64
	_, _, _ = B, R, T
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = int64(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	if int64(1)<<(uint(Y)%64)&-6148914691236517206 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(n)+16)))
	if 0 <= w {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = z
i:
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	o = 514
	if i&o == o {
		goto j
	}
	if i&1 != 0 {
		c = e
		goto d
	}
k:
	B = Fn19937(m, e, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = D
d:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if g&2 == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if E != 1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = F
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j - 1
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = K + d
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r <= f {
		goto m
	}
	k = r - f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != 0 {
		goto c
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
c:
	X = m.G0
	m.G0 = X + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = Fn20083(m, l0, 36)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto i
	}
a:
	return
j:
	if i&1 != 0 {
		c = e
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if A != 1 {
		goto k
	}
	c = e
	goto d
e:
	if g&16 != 0 {
		goto s
	}
	if g&1 != 0 {
		d = 0
		goto b
	}
	H = Fn20054(m, c, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto b
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g&1024 == 0 {
		d = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	d = G + p
	goto b
l:
	if j < 2 {
		f = d
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	q = j<<2 - 8
	if q != 0 {
		goto t
	}
u:
	f = d + J
	goto f
t:
	base.MemoryCopy(m, h, h+4, q)
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto p
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, s, f+s, k)
	goto o
q:
	N = *(*int32)(unsafe.Add(a, _consts[149]))
	if N != 0 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[V].(func(*base.Module, int32))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto r
v:
	O = *(*int32)(unsafe.Add(a, _consts[156]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = U - 1
	goto w
}
func Fn21041(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn21276(m, L, u, t, c+12)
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
	U = *(*int32)(unsafe.Add(a, _consts[149]))
	if U != 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, _consts[162]))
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
	A = Fn19988(m, z, 9256033, -1, o, -1)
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
	E = Fn19937(m, d, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto c
i:
	t = e
	u = 8676233
	goto j
f:
	if r&1 != 0 {
		h = j
		goto d
	}
	I = Fn19937(m, f, 1)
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
	v = 8721579
r:
	w = -1
	Fn20062(m, l0, v, w, 1, w)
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
		b = 9088135
		goto b
	}
	x = 8590136
	l = g & 255
	if 28 < uint32(l) {
		b = x
		goto b
	}
	if int32(1)<<(uint(l)%32)&21037060 != 0 {
		b = x
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[163])))
	b = R
b:
	Fn20062(m, l0, b, -1, 1, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
t:
	b = 8839872
	goto b
s:
	b = 8839561
	goto b
o:
	V = *(*int32)(unsafe.Add(a, _consts[156]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704416
	Z = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = Z - W
	aa = 25704452
	ab = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = ab - 1
	goto p
}
func Fn21069(m *base.Module, l0 int32) int32 {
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
	x = Fn19972(m, al)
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
	aD = Fn19973(m, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn20088(m, ap, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto i
	}
	as = Fn20050(m, 23768744)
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
	av = Fn20050(m, C)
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
	ay = Fn19983(m, D, E)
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
	Fn19992(m, A, B)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	C = 23768744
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
func Fn21092(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, aT, ai, aU, aV, b, aW, aj, aX, aY, ak, aZ, l, n, D, t int32
	var a0, E, F, a1, a2, al, am, i, G, u, an, a3, ao, ap, a4, a5 int32
	var a6, aq, v, ar, as, H, I, at, a7, J, au, K, f, a8, a9, ba int32
	var bb, bc, bd, be, bf, av, L, N, O, P, Q, R, aw, S, j, o int32
	var ax, h, bg, ay, az, bh, bi, aA, bj, T, aB, c, aC, bk, bl, bm int32
	var p, q, U, w, bn, V, W, bo, bp, aD, aE, k, X, x, aF, bq int32
	var aG, aH, br, bs, bt, aI, y, aJ, aK, Y, Z, aL, bu, aa, aM, ab int32
	var g, bv, bw, bx, by, bz, bA, bB, bC, aN, ac, z, A, B, ad, aO int32
	var aP, r, ae, af, bD, bE, aQ, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO int32
	var d, ag, aR, e, s, ah, aS int64
	_, _ = bJ, bL
	C = 0
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aU = Fn19928(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto e
	}
f:
	P = C
	Q = C
	R = 7
	aw = C
g:
	if 0 < ai {
		goto h
	}
	aP = P
	r = Q
	ae = R
i:
	if ae == 0 {
		goto j
	}
	aQ = ae
k:
	if r != 0 {
		goto l
	}
m:
	return aQ
n:
	if uint64(d) <= 127 {
		goto o
	}
	if uint64(d) <= 16383 {
		goto p
	}
	ak = 0
	if uint64(d) <= 72057594037927935 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	K = base.I32_wrap_i64(d)
	f = 128
	a8 = int32(uint32(K)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(a8)
	a9 = int32(uint32(K)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a9)
	ba = int32(uint32(K)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ba)
	bb = base.I32_wrap_i64(int64(uint64(d)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bb)
	bc = base.I32_wrap_i64(int64(uint64(d)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bc)
	bd = base.I32_wrap_i64(int64(uint64(d)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bd)
	be = base.I32_wrap_i64(int64(uint64(d)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(be)
	bf = base.I32_wrap_i64(int64(uint64(d)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bf)
	av = 9
r:
	L = ak
	N = 64
	O = av
b:
	P = O
	Q = b
	R = L
	aw = N
	goto g
a:
	return 0
e:
	b = Fn19932(m, 0, 64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if b != 0 {
		goto n
	}
	goto f
o:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	L = 0
	N = 64
	O = 1
	goto b
p:
	aj = base.I32_wrap_i64(d)
	aX = aj & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aX)
	aY = int32(uint32(aj)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	L = 0
	N = 64
	O = 2
	goto b
q:
	aZ = m.G0
	l = aZ - 16
	ag = d
	n = 1
	D = l + 3
	t = ak
s:
	a0 = base.I32_wrap_i64(ag) | 128
	*(*uint8)(unsafe.Add(a, uint32(t+(l+6)))) = uint8(a0)
	E = 1
	F = t + E
	aR = int64(uint64(ag) >> 7)
	if aR != 0 {
		ag = aR
		n = n + E
		D = D + E
		t = F
		goto s
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	a2 = a1 & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(a2)
	al = n & 3
	am = 0
	if 4 <= uint32(n) {
		goto t
	}
	ar = t
	as = am
u:
	H = b + as
	I = l + 6 + ar
	at = al
v:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a7)
	J = 1
	au = at - J
	if au != 0 {
		H = H + J
		I = I - J
		at = au
		goto v
	}
w:
	av = F
	goto r
t:
	i = D
	G = am
x:
	u = b + G
	an = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+an))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a3)
	ao = 1
	ap = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ap))))
	*(*uint8)(unsafe.Add(a, uint32(u+ao))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ao))))
	*(*uint8)(unsafe.Add(a, uint32(u+ap))) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(u+an))) = uint8(a6)
	aq = 4
	v = G + aq
	if n&-4 != v {
		i = i - aq
		G = v
		goto x
	}
	if al == 0 {
		goto w
	}
	ar = v ^ -1 + F
	as = v
	goto u
h:
	S = 0
	j = P
	o = Q
	ax = R
	h = aw
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int64)(unsafe.Add(a, uint32(bg+S<<3)))
	ay = j + 9
	if uint32(h) < uint32(ay) {
		goto z
	}
	T = o
	aB = h
A:
	c = j + T
	if uint64(e) <= 127 {
		goto B
	}
	if uint64(e) <= 16383 {
		goto C
	}
	if uint64(e) <= 72057594037927935 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	ab = base.I32_wrap_i64(e)
	g = 128
	bv = int32(uint32(ab)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bv)
	bw = int32(uint32(ab)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bw)
	bx = int32(uint32(ab)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bx)
	by = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(by)
	bz = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bz)
	bA = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bA)
	bB = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bB)
	bC = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bC)
	aN = 9
E:
	ac = aN
c:
	z = j + ac
	A = T
	B = ax
	ad = aB
d:
	aO = S + 1
	if aO != ai {
		S = aO
		j = z
		o = A
		ax = B
		h = ad
		goto y
	}
	aP = z
	r = A
	ae = B
	goto i
z:
	if h != 0 {
		goto F
	}
	az = 64
G:
	s = base.I64_extend_i32_s(az)
H:
	if uint64(s) < uint64(base.I64_extend_i32_u(ay)) {
		s = s << 1
		goto H
	}
	bh = Fn19928(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto I
	}
	aA = Fn19932(m, o, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aA == 0 {
		goto J
	}
	T = aA
	aB = base.I32_wrap_i64(s)
	goto A
F:
	az = h
	goto G
I:
	z = j
	A = o
	B = 7
	ad = h
	goto d
J:
	z = j
	A = o
	B = 7
	ad = h
	goto d
B:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	ac = 1
	goto c
C:
	aC = base.I32_wrap_i64(e)
	bk = aC & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bk)
	bl = int32(uint32(aC)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	ac = 2
	goto c
D:
	bm = m.G0
	p = bm - 16
	ah = e
	q = 1
	U = p + 3
	w = 0
K:
	bn = base.I32_wrap_i64(ah) | 128
	*(*uint8)(unsafe.Add(a, uint32(w+(p+6)))) = uint8(bn)
	V = 1
	W = w + V
	aS = int64(uint64(ah) >> 7)
	if aS != 0 {
		ah = aS
		q = q + V
		U = U + V
		w = W
		goto K
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	bp = bo & 127
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(bp)
	aD = q & 3
	aE = 0
	if 4 <= uint32(q) {
		goto L
	}
	aJ = w
	aK = aE
M:
	Y = c + aK
	Z = p + 6 + aJ
	aL = aD
N:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bu)
	aa = 1
	aM = aL - aa
	if aM != 0 {
		Y = Y + aa
		Z = Z - aa
		aL = aM
		goto N
	}
O:
	aN = W
	goto E
L:
	k = U
	X = aE
P:
	x = c + X
	aF = 3
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k+aF))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bq)
	aG = 1
	aH = 2
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k+aH))))
	*(*uint8)(unsafe.Add(a, uint32(x+aG))) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k+aG))))
	*(*uint8)(unsafe.Add(a, uint32(x+aH))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(x+aF))) = uint8(bt)
	aI = 4
	y = X + aI
	if q&-4 != y {
		k = k - aI
		X = y
		goto P
	}
	if aD == 0 {
		goto O
	}
	aJ = y ^ -1 + W
	aK = y
	goto M
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn21122(m, af, 1, r, aP)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(af)+44))
	*(*int32)(unsafe.Add(a, uint32(af)+44)) = 0
	aQ = bE
	goto k
l:
	bF = *(*int32)(unsafe.Add(a, _consts[149]))
	if bF != 0 {
		goto Q
	}
R:
	bN = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[bN].(func(*base.Module, int32))(m, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
Q:
	bG = *(*int32)(unsafe.Add(a, _consts[156]))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 25704416
	bK = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = bK - bH
	bL = 25704452
	bM = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = bM - 1
	goto R
}
func Fn21200(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn19948(m, 9249401, e)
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
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	if C != 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, _consts[162]))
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
	O = Fn20092(m, o, 0)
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
	T = Fn20092(m, p, 1)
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
	Z = Fn19972(m, Y)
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
	q = Fn19982(m, b)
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
	ag = Fn19983(m, h, q)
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
	l = Fn19971(m, A, d, -1, 133, k, c, k)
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
	D = *(*int32)(unsafe.Add(a, _consts[156]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25704416
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = H - E
	I = 25704452
	J = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = J - 1
	goto k
l:
	Fn19987(m, f, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
m:
	Fn19987(m, g+40, s)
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
	Fn19981(m, h, b)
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
func Fn21270(m *base.Module, l0 int32) {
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
	O = *(*int32)(unsafe.Add(a, _consts[149]))
	if O != 0 {
		goto g
	}
h:
	W = *(*int32)(unsafe.Add(a, _consts[162]))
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
	Fn21126(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn21127(m, c)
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
	A = Fn20134(m, k)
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
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	if C != 0 {
		goto t
	}
u:
	K = *(*int32)(unsafe.Add(a, _consts[162]))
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
	D = *(*int32)(unsafe.Add(a, _consts[156]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25704416
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = H - E
	I = 25704452
	J = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = J - 1
	goto u
g:
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25704416
	T = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = T - Q
	U = 25704452
	V = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = V - 1
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	if Y != 0 {
		goto v
	}
w:
	ag = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[ag].(func(*base.Module, int32))(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
v:
	Z = *(*int32)(unsafe.Add(a, _consts[156]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25704416
	ad = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = ad - aa
	ae = 25704452
	af = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = af - 1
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
func Fn21464(m *base.Module, l0 int32) {
	a := m.M
	var J, c, w, K, b, L, x, N, O, P, Q, R, k, y, d, S int32
	var T, U, z, V, W, X, Y, Z, l, A, B, aa, ab, ac, s, C int32
	var ad, ae, af, t, D, ag, ah, ai, aj int32
	var f, n, g, ak, al, am, u, o, E, an, h, e, ao, ap, aq, v int64
	var p, q, F, G, r, i, H, I, j int64
	J = m.G0
	c = J - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(K)+144))
	if b == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if L&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if x != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[164]))
	if P <= 0 {
		goto b
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	Fn21522(m, b, 8525469, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	k = w
m:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn21711(m, b, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn21460(m, b, d, c+31)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if U&8 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if z != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, _consts[164]))
	if X <= 0 {
		goto c
	}
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Fn21522(m, b, 8952329, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if A == 0 {
		goto d
	}
	B = A - 1
	*(*int32)(unsafe.Add(a, uint32(l)+444)) = B
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if aa == 1 {
		goto p
	}
	n = 0
	g = *(*int64)(unsafe.Add(a, uint32(d)+256))
	if g == n {
		i = n
		goto q
	}
	if g <= 0 {
		h = g
		e = n
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(d)+224))
	if ak == 0 {
		h = g
		e = n
		goto g
	}
	s = b + 1056
	Fn22200(m, s)
	a = m.M
	C = d + 224
	al = *(*int64)(unsafe.Add(a, uint32(s)))
	am = *(*int64)(unsafe.Add(a, uint32(C)))
	u = al - am
	if 9223372036854774 < u {
		goto r
	}
	if u < -9223372036854774 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(C)+8))
	af = base.I32_div_s(ad-ae, int32(1000))
	o = base.I64_extend_i32_s(af) + u*1000
h:
	if g == o {
		goto t
	}
	E = g - o
u:
	an = *(*int64)(unsafe.Add(a, uint32(d)+256))
	h = an
	e = E
g:
	if h == 0 {
		r = e
		goto e
	}
	if h <= 0 {
		r = e
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if ao == 0 {
		r = e
		goto e
	}
	t = b + 1056
	Fn22200(m, t)
	a = m.M
	D = d + 240
	ap = *(*int64)(unsafe.Add(a, uint32(t)))
	aq = *(*int64)(unsafe.Add(a, uint32(D)))
	v = ap - aq
	if 9223372036854774 < v {
		goto v
	}
	if v < -9223372036854774 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = base.I32_div_s(ag-ah, int32(1000))
	p = base.I64_extend_i32_s(ai) + v*1000
i:
	if h == p {
		goto x
	}
	q = h - p
y:
	if q < e {
		goto z
	}
	F = e
A:
	if e == 0 {
		goto B
	}
	G = F
C:
	r = G
e:
	i = r
q:
	if i == 0 {
		j = f
		goto j
	}
	if i < f {
		goto D
	}
	H = f
E:
	if f == 0 {
		goto F
	}
	I = H
G:
	j = I
j:
	if y != 0 {
		f = j
		k = y
		goto m
	}
	if j == 0 {
		goto f
	}
	Fn21724(m, b, j, 11)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if N <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[164]))
	if 0 < O {
		goto l
	}
	goto b
a:
	return
n:
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if V <= 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[164]))
	if 0 < W {
		goto o
	}
	goto c
p:
	Fn21636(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn21461(m, b, d, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = f
	goto j
r:
	o = 9223372036854775807
	goto h
s:
	o = int64(-9223372036854775807 - 1)
	goto h
t:
	E = -1
	goto u
v:
	p = 9223372036854775807
	goto i
w:
	p = int64(-9223372036854775807 - 1)
	goto i
x:
	q = -1
	goto y
z:
	F = q
	goto A
B:
	G = q
	goto C
D:
	H = i
	goto E
F:
	I = i
	goto G
}
func Fn21722(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var i, aJ, h, K, aj, L, N, ak, A, al, am, an, O, ao, aK, aL int32
	var P, ap, aM, aN, aO, aP, Q, aQ, v, aq, R, w, B, x, ar, aR int32
	var aS, as, aT, aU, aV, at, S, aW, aX, au, aY, av, aZ, aw, k, a0 int32
	var l, a1, T, e, U, n, a2, a3, C, a4, o, a5, a6, D, a7, b int32
	var a8, a9, ba, bb, V, W, bc, X, Y, bd, be, y, f, Z, aa, p int32
	var bf, bg, E, bh, q, bi, bj, F, bk, r, bl, bm, bn, bo, ab, bp int32
	var G, bq, br, ax, bs, ay, bt, z, d, bu, bv, bw, ac, g, ad, s int32
	var bx, by, H, bz, t, bA, bB, I, bC, c, bD, bE, bF, bG, ae, az int32
	var bH, bI, J int32
	var aA, aB, af, aC, aD, bJ, aE, bK, ag, bL, bM, bN, bO, ah, bP, bQ int64
	var ai, j, aF, bR, bS, bT, bU, aG, bV, bW, u, aH, bX, bY, aI int64
	_ = aM
	i = l1
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aA
	aB = 2147483647
	if aB <= l2 {
		goto s
	}
	af = l2
t:
	aC = 1000
	aD = base.I64_div_s(af, aC)
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	aE = aD + bJ
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE
	L = base.I32_wrap_i64(aA) + base.I32_wrap_i64(af-aD*aC)*1000
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	if 1000000 <= L {
		goto u
	}
v:
	N = l0 + 1868
	if 11 < uint32(i) {
		goto a
	}
	if 11 < uint32(i) {
		goto b
	}
	ak = l0 + 1868
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(A) {
		goto n
	}
	al = l0 + 1856
	if i != A {
		goto w
	}
	ao = ak
x:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i+al))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aK)
n:
	aL = Fn21944(m, l0)
	a = m.M
	if aL == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(uint32(ap) <= 11)&base.B2i32(ap == A) == 0 {
		goto y
	}
z:
	aO = Fn21944(m, l0)
	a = m.M
	if aO != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	bK = *(*int64)(unsafe.Add(a, uint32(l0+aP<<3)+1760))
	Fn21947(m, P+208, l0, bK)
	a = m.M
b:
	Q = l0 + 1760
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = Fn22202(m, h+16, aQ+216)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Q+i<<3))) = ag
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(v) {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(Q+v<<3)))
	if ag < bL {
		goto B
	}
	aq = v
C:
	R = aq + (l0 + 1856)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 12 <= uint32(w) {
		B = w
		x = R
		goto d
	}
	bM = *(*int64)(unsafe.Add(a, uint32(Q+w<<3)))
	if bM <= ag {
		aq = w
		goto C
	}
	B = w
	x = R
d:
	ar = l0 + i
	*(*uint8)(unsafe.Add(a, uint32(ar)+1856)) = uint8(B)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1856)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(i)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aS&8 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if as != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, _consts[165]))
	if aV <= 0 {
		goto a
	}
E:
	at = h + 16
	S = l0 + 1056
	Fn22200(m, S)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(at)))
	bO = *(*int64)(unsafe.Add(a, uint32(S)))
	ah = bN - bO
	if 9223372036853 < ah {
		goto F
	}
	if ah < -9223372036853 {
		goto G
	}
	bP = int64(*(*int32)(unsafe.Add(a, uint32(at)+8)))
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(S)+8)))
	ai = bP + ah*1000000 - bQ
o:
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	Fn21520(m, l0, i, 8499127, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto H
	}
a:
	if l0 != 0 {
		goto I
	}
	au = 0
J:
	if au&1 != 0 {
		goto K
	}
L:
	ax = K + 208
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	u = *(*int64)(unsafe.Add(a, uint32(l0+bs<<3)+1760))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bt = m.G0
	z = bt - 32
	d = l0 + 1728
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bu
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	bw = bv | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(bw)
	if ay != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	J = d
e:
	*(*int32)(unsafe.Add(a, uint32(ax))) = J
m:
	m.G0 = h + 32
	return
s:
	af = aB
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L - 1000000
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE + 1
	goto v
w:
	am = A
N:
	an = am + al
	O = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 12 <= uint32(O) {
		goto n
	}
	if i != O {
		am = O
		goto N
	}
	ao = an
	goto x
y:
	aM = Fn21948(m, P+208, l0)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(aN) {
		goto b
	}
	goto z
A:
	B = v
	x = N
	goto d
B:
	B = v
	x = N
	goto d
D:
	aT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if aT <= 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[165]))
	if 0 < aU {
		goto E
	}
	goto a
F:
	ai = 9223372036854775807
	goto o
G:
	ai = int64(-9223372036854775807 - 1)
	goto o
H:
	return
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	au = aX
	goto J
K:
	if i != aj {
		goto O
	}
P:
	av = K + 208
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	if aZ&1 != 0 {
		goto Q
	}
R:
	goto L
O:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aj == aY {
		goto m
	}
	goto P
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	k = l0 + 1728
	a0 = m.G0
	l = a0 - 32
	m.G0 = l
	if aw == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if a1&1 == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	T = l
	e = aw
	U = l
p:
	aF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if j < aF {
		goto S
	}
	if j <= aF {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto f
	}
	bS = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if j <= bS {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6 == 0 {
		b = o
		goto g
	}
	D = o
U:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = D
	a7 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	T = D
	e = a7
	goto p
c:
	m.G0 = l + 32
	goto R
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(U))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bT != j {
		goto c
	}
	if b != k {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		goto W
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == 0 {
		goto X
	}
	if Y != 0 {
		goto Y
	}
	ab = 0
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bp
	G = ab
h:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	br = bq & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(av))) = G
	goto c
aa:
	b = e
	goto g
f:
	goto aa
S:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto f
	}
	bR = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if bR <= j {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 == 0 {
		b = n
		goto g
	}
	C = n
ac:
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	e = a4
	U = C
	goto p
ab:
	C = e
	goto ac
T:
	D = e
	goto U
V:
	V = b
ad:
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W == 0 {
		goto c
	}
	if W != k {
		V = W
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	G = b
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bU
	G = X
	goto h
X:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = bd
	goto h
Y:
	be = m.G0
	y = be - 32
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	f = Y
	Z = y
	aa = y
q:
	aG = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if j < aG {
		goto ae
	}
	if j <= aG {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q == 0 {
		goto i
	}
	bW = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if j <= bW {
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bj == 0 {
		r = q
		goto j
	}
	F = q
ag:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = F
	bk = *(*int32)(unsafe.Add(a, uint32(F+4)))
	f = bk
	Z = F
	goto q
j:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bo
	ab = r
	goto Z
ah:
	r = f
	goto j
i:
	goto ah
ae:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto i
	}
	bV = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if bV <= j {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if bg == 0 {
		r = p
		goto j
	}
	E = p
aj:
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	f = bh
	aa = E
	goto q
ai:
	E = f
	goto aj
af:
	F = f
	goto ag
k:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bG
	aI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aI == u {
		goto ak
	}
	if u < aI {
		goto al
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	J = d
	goto e
l:
	c = g
	goto k
M:
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	ac = z
	g = ay
	ad = z
r:
	aH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if u < aH {
		goto am
	}
	if u <= aH {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t == 0 {
		goto l
	}
	bY = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if u <= bY {
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bB == 0 {
		c = t
		goto k
	}
	I = t
ao:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = I
	bC = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ac = I
	g = bC
	goto r
am:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto l
	}
	bX = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bX <= u {
		goto ap
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if by == 0 {
		c = s
		goto k
	}
	H = s
aq:
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	g = bz
	ad = H
	goto r
ap:
	H = g
	goto aq
an:
	I = g
	goto ao
ak:
	ae = c
ar:
	az = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if az != 0 {
		ae = az
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	J = c
	goto e
al:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	J = d
	goto e
}
func Fn22332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, g, D, o, c, E, p, F, G, H, e, q, I, J, K int32
	var L, h, N, r, s, O, t, P, Q, R, u, v, S, w, T, U int32
	var V, i, f, x, j, d, k, W, y, z, X, A, Y, Z, l, aa int32
	var n, B, ab, ac, ad, ae, af int32
	C = m.G0
	b = C - 1136
	m.G0 = b
	g = Fn22308(m, l0, l1, b+1040)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	Fn22232(m, l0, 8877649)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn22232(m, l0, 8999310)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22232(m, l0, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g+1041))) = uint8(o)
	c = g + 2
	if l2 != 0 {
		goto i
	}
	p = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	F = Fn22329(m, l0, 2052348020, b+4, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	if l0 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = 1951945850
	e = H + c
	*(*uint8)(unsafe.Add(a, uint32(b)+1131)) = uint8(e)
	q = 8
	I = int32(uint32(e) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1130)) = uint8(I)
	J = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+1129)) = uint8(J)
	K = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+1128)) = uint8(K)
	Fn22317(m, l0, b+1128, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2052348020
	h = 0
	N = Fn13342(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = N
	r = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	s = 768
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if O&32 != 0 {
		goto k
	}
	t = base.B2i32(r&2048 == 0)
l:
	if t == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	Q = Fn13342(m, P, b+1132, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = Q
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if c == 0 {
		goto b
	}
	Fn22317(m, l0, b+1040, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	v = 768
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if S&32 != 0 {
		goto n
	}
	w = base.B2i32(u&2048 == 0)
o:
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	U = Fn13342(m, T, b+1040, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 1024
	f = V
	x = l0 + 288
	j = b + 16
p:
	if uint32(i) < uint32(f) {
		goto q
	}
	d = f
r:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if l0 == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	Fn22317(m, l0, j, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	z = 768
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if X&32 != 0 {
		goto s
	}
	A = base.B2i32(y&2048 == 0)
t:
	if A == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	Z = Fn13342(m, Y, j, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = Z
c:
	l = f - d
	if l == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	i = aa
	f = l
	x = k
	j = k + 4
	goto p
i:
	E = Fn28022(m, l2)
	a = m.M
	p = E
	goto j
k:
	t = base.B2i32(r&s != s)
	goto l
n:
	w = base.B2i32(u&v != v)
	goto o
u:
	if l != 0 {
		goto g
	}
	if l0 != 0 {
		goto v
	}
e:
	m.G0 = b + 1136
	return
q:
	d = i
	goto r
s:
	A = base.B2i32(y&z != z)
	goto t
d:
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	n = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(B)%32)) ^ base.I32_rotr(n, B)
	Fn22317(m, l0, b+1128, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22470(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, d, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, e, ar int32
	var as, f, g, c, at int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch j {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto d
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 48
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(f == g-1)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto h
	}
i:
	at = m.G0
	m.G0 = at + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if ab == 0 {
		goto j
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.T0[ai].(func(*base.Module, int32, int32))(m, l0, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == 0 {
		goto l
	}
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
g:
	Fn22471(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn22472(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if T == 0 {
		goto n
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.T0[V].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l0, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
f:
	Fn22471(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn22472(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if n == 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 1 < E {
		goto q
	}
	d = 0
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[J].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if L != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	goto b
a:
	return
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	d = 3
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 1
	goto d
j:
	Fn22471(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn22472(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	goto i
}
func Fn22675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, ab, C, l int32
	var ac, d, D, ad, E, ae, F, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
			d = 1
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	} else {
	}
	return
}
func Fn22677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, ab, C, l int32
	var ac, d, D, ad, E, ae, F, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ac)
			d = 1
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	} else {
	}
	return
}
func Fn22678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, ab, C, l int32
	var ac, D, ad, E, ae, F, d, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ac)
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
			d = 1
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ar)
	} else {
	}
	return
}
func Fn22679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, d, ab, C int32
	var l, ac, D, ad, E, ae, F, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			d = 1
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ac)
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ar)
	} else {
	}
	return
}
func Fn22686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, Z, s, aa, t, ab, u, v, b, e, w, x, y, z, A, B int32
	var f, g, k, l, C, ac, c, D, ad, d, E, ae, n, af, ag, F int32
	var ah, ai, o, G, aj, ak, H, al, am, p, an, h, I, ao, q, J int32
	var ap, K, aq, ar, L, N, O, P, Q, R, S, T, U, as, i, r int32
	var at, V, W, au, av, X, aw, ax, Y, ay, az, aA, aB, aC int32
	j = l2 << 2
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aa+j)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(ab+j)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	w = *(*int32)(unsafe.Add(a, uint32(e)+52))
	x = *(*int32)(unsafe.Add(a, uint32(e)+48))
	y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = int32(uint32(A) >> 1)
	if B != 0 {
		f = u
		g = v
		k = s
		l = t
		C = B
		for {
			ac = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			c = 2
			D = ac << (uint(c) % 32)
			ad = *(*int32)(unsafe.Add(a, uint32(y+D)))
			d = 1
			E = b + ad<<(uint(d)%32)
			ae = int32(*(*int16)(unsafe.Add(a, uint32(f+c))))
			n = ae << (uint(d) % 32)
			af = int32(*(*int16)(unsafe.Add(a, uint32(E+n))))
			ag = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			F = ag << (uint(c) % 32)
			ah = *(*int32)(unsafe.Add(a, uint32(x+F)))
			ai = *(*int32)(unsafe.Add(a, uint32(D+w)))
			o = 16
			G = b + (ah+ai)>>(uint(o)%32)<<(uint(d)%32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			ak = *(*int32)(unsafe.Add(a, uint32(F+z)))
			H = b + ak<<(uint(d)%32)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			am = int32(*(*int16)(unsafe.Add(a, uint32(f))))
			p = am << (uint(d) % 32)
			an = int32(*(*uint16)(unsafe.Add(a, uint32(G+p))))
			h = 3
			I = 2016
			ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+H))))
			q = 8
			J = 63488
			ap = int32(*(*int16)(unsafe.Add(a, uint32(p+E))))
			K = int32(uint32(ap) >> (uint(h) % 32))
			aq = an<<(uint(h)%32)&I | ao<<(uint(q)%32)&J | K
			*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
			ar = int32(uint32((aj<<(uint(h)%32)&I|al<<(uint(q)%32)&J|int32(uint32(af)>>(uint(h)%32)))<<(uint(o)%32)|K) >> (uint(o) % 32))
			*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(ar)
			L = f + 4
			N = g + q
			O = k + c
			P = l + c
			Q = C - d
			if Q != 0 {
				f = L
				g = N
				k = O
				l = P
				C = Q
				continue
			}
			break
			break
		}
		R = L
		S = N
		T = O
		U = P
	} else {
		R = u
		S = v
		T = s
		U = t
	}
	if A&1 != 0 {
		as = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		i = 1
		r = as << (uint(i) % 32)
		at = int32(*(*int16)(unsafe.Add(a, uint32(T))))
		V = 2
		W = at << (uint(V) % 32)
		au = *(*int32)(unsafe.Add(a, uint32(x+W)))
		av = int32(*(*int16)(unsafe.Add(a, uint32(U))))
		X = av << (uint(V) % 32)
		aw = *(*int32)(unsafe.Add(a, uint32(w+X)))
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(r+(b+(au+aw)>>16<<(uint(i)%32))))))
		Y = 3
		ay = *(*int32)(unsafe.Add(a, uint32(W+z)))
		az = int32(*(*uint16)(unsafe.Add(a, uint32(b+ay<<(uint(i)%32)+r))))
		aA = *(*int32)(unsafe.Add(a, uint32(X+y)))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(b+aA<<(uint(i)%32)+r))))
		aC = ax<<(uint(Y)%32)&2016 | az<<8&63488 | int32(uint32(aB)>>(uint(Y)%32))
		*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aC)
	} else {
	}
	return
}
func Fn22860(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, w, b, x, y, z, A, B, o, C, d, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, p, c, W int32
	var X, Y, g, Z, aa, ab, ac, q, ad, ae, r, af, ag, h, j, ah int32
	var ai, s, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, t, f, i, aF, aG, u, v int32
	var aH, aI, aJ, k, aK, aL, aM, l, aN, aO, aP int32
	var aQ, aR int64
	_ = aa
	n = 0
	w = m.G0
	b = w - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	x = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn26512(m, b+148, b+8, b+204)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < z {
		l = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23885035
	aR = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn26494(m, b+84, A, b, b+204)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if C <= o {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn25639(m, b+20, W, 1, b+204)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if Y <= 0 {
		goto j
	}
	v = o
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aH != 0 {
		goto l
	}
m:
	k = v
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if aK == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25474(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	l = k
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if aN != 0 {
		goto o
	}
e:
	m.G0 = b + 208
	return l
c:
	return 0
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	D = Fn25481(m, d, 23888668)
	a = m.M
	if D == 0 {
		goto p
	}
	E = Fn25481(m, d, 8800897)
	a = m.M
	if E == 0 {
		goto q
	}
	F = Fn25481(m, d, 8443383)
	a = m.M
	if F == 0 {
		goto r
	}
	G = Fn25481(m, d, 8964330)
	a = m.M
	if G == 0 {
		goto s
	}
	H = Fn25481(m, d, 8688977)
	a = m.M
	if H == 0 {
		goto t
	}
	I = Fn25481(m, d, 8713347)
	a = m.M
	if I == 0 {
		goto u
	}
	J = Fn25481(m, d, 8970214)
	a = m.M
	if J == 0 {
		goto v
	}
	K = Fn25481(m, d, 8424882)
	a = m.M
	if K == 0 {
		goto w
	}
	L = Fn25481(m, d, 8800839)
	a = m.M
	if L == 0 {
		goto x
	}
	N = Fn25481(m, d, 8689108)
	a = m.M
	if N == 0 {
		goto y
	}
	O = Fn25481(m, d, 8969461)
	a = m.M
	if O == 0 {
		goto z
	}
	P = Fn25481(m, d, 8970066)
	a = m.M
	if P == 0 {
		goto A
	}
	Q = Fn25481(m, d, 8699371)
	a = m.M
	if Q == 0 {
		goto B
	}
	R = Fn25481(m, d, 9205399)
	a = m.M
	if R == 0 {
		goto C
	}
	S = Fn25481(m, d, 8730495)
	a = m.M
	if S == 0 {
		goto D
	}
	T = Fn25481(m, d, 9002019)
	a = m.M
	if T == 0 {
		goto E
	}
	U = Fn25481(m, d, 9003804)
	a = m.M
	if U == 0 {
		goto F
	}
	V = Fn25481(m, d, 9001619)
	a = m.M
	if V != 0 {
		goto G
	}
	p = 17
H:
	c = p
a:
	if c != -1 {
		k = c
		goto n
	}
	goto i
p:
	c = 0
	goto a
q:
	c = 1
	goto a
r:
	c = 2
	goto a
s:
	c = 3
	goto a
t:
	c = 4
	goto a
u:
	c = 5
	goto a
v:
	c = 6
	goto a
w:
	c = 7
	goto a
x:
	c = 8
	goto a
y:
	c = 9
	goto a
z:
	c = 10
	goto a
A:
	c = 11
	goto a
B:
	c = 12
	goto a
C:
	c = 13
	goto a
D:
	c = 14
	goto a
E:
	c = 15
	goto a
F:
	c = 16
	goto a
G:
	p = -1
	goto H
j:
	g = Fn26872(m, 0, 9000243, b+204)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = Fn26859(m, g, 9000469, g, b+204)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = Fn26859(m, g, ac, 0, b+204)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if g == 0 {
		h = q
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ae != 2 {
		h = q
		goto f
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	af = Fn26859(m, g, 9205710, r, b+204)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	h = af
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(j)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if j < ai {
		i = -1
		goto g
	}
	if h == 0 {
		i = -1
		goto g
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	aj = Fn26849(m, h, s, b+16, b+204)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25471(m, b+84, aj, al, b+204)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	an = Fn25481(m, e, 23888668)
	a = m.M
	if an == 0 {
		goto I
	}
	ao = Fn25481(m, e, 8800897)
	a = m.M
	if ao == 0 {
		goto J
	}
	ap = Fn25481(m, e, 8443383)
	a = m.M
	if ap == 0 {
		goto K
	}
	aq = Fn25481(m, e, 8964330)
	a = m.M
	if aq == 0 {
		goto L
	}
	ar = Fn25481(m, e, 8688977)
	a = m.M
	if ar == 0 {
		goto M
	}
	as = Fn25481(m, e, 8713347)
	a = m.M
	if as == 0 {
		goto N
	}
	at = Fn25481(m, e, 8970214)
	a = m.M
	if at == 0 {
		goto O
	}
	au = Fn25481(m, e, 8424882)
	a = m.M
	if au == 0 {
		goto P
	}
	av = Fn25481(m, e, 8800839)
	a = m.M
	if av == 0 {
		goto Q
	}
	aw = Fn25481(m, e, 8689108)
	a = m.M
	if aw == 0 {
		goto R
	}
	ax = Fn25481(m, e, 8969461)
	a = m.M
	if ax == 0 {
		goto S
	}
	ay = Fn25481(m, e, 8970066)
	a = m.M
	if ay == 0 {
		goto T
	}
	az = Fn25481(m, e, 8699371)
	a = m.M
	if az == 0 {
		goto U
	}
	aA = Fn25481(m, e, 9205399)
	a = m.M
	if aA == 0 {
		goto V
	}
	aB = Fn25481(m, e, 8730495)
	a = m.M
	if aB == 0 {
		goto W
	}
	aC = Fn25481(m, e, 9002019)
	a = m.M
	if aC == 0 {
		goto X
	}
	aD = Fn25481(m, e, 9003804)
	a = m.M
	if aD == 0 {
		goto Y
	}
	aE = Fn25481(m, e, 9001619)
	a = m.M
	if aE != 0 {
		goto Z
	}
	t = 17
aa:
	f = t
b:
	i = f
g:
	Fn26834(m, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	Fn26834(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if i != -1 {
		goto ab
	}
	u = 0
ac:
	v = u
	goto k
I:
	f = 0
	goto b
J:
	f = 1
	goto b
K:
	f = 2
	goto b
L:
	f = 3
	goto b
M:
	f = 4
	goto b
N:
	f = 5
	goto b
O:
	f = 6
	goto b
P:
	f = 7
	goto b
Q:
	f = 8
	goto b
R:
	f = 9
	goto b
S:
	f = 10
	goto b
T:
	f = 11
	goto b
U:
	f = 12
	goto b
V:
	f = 13
	goto b
W:
	f = 14
	goto b
X:
	f = 15
	goto b
Y:
	f = 16
	goto b
Z:
	t = -1
	goto aa
ab:
	u = i
	goto ac
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto m
o:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn25474(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn23283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var J, o, b, K, L, e, N, O, P, Q, p, R, q, S, T, r int32
	var U, f, s, d, g, V, W, t, u, X, h, v, Y, Z, w, x int32
	var aa, y, c, ab, z, i, j, k, l, ac, n, A, ad, B, ae, C int32
	var af, D, E, ag, F, G, H, I int32
	J = l6
	o = l5 - l4
	b = o + (l1 - l2)
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < K {
		goto a
	}
	if 0 < b {
		goto c
	}
	r = 0 - b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f = U + l1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = l1 - b
	g = (s - d) << 1
	if g != 0 {
		goto d
	}
	h = s
e:
	if d != h {
		goto f
	}
	y = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = y + b
	c = f
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ab {
		goto a
	}
	if o <= 0 {
		goto a
	}
	z = 1
	i = c << (uint(z) % 32)
	j = c
	k = l4
	l = l4 << (uint(z) % 32)
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if n < 0 {
		goto i
	}
	A = n >> 5
j:
	if uint32(k) < uint32(A) {
		goto k
	}
	C = 65535
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto m
	}
	E = l0 + 4
n:
	*(*uint16)(unsafe.Add(a, uint32(E+i))) = uint16(C)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if D != 0 {
		goto o
	}
	F = l0 + 84
p:
	*(*uint8)(unsafe.Add(a, uint32(F+j))) = uint8(J)
	G = 2
	H = 1
	I = k + H
	if l5 != I {
		i = i + G
		j = j + H
		k = I
		l = l + G
		goto h
	}
a:
	return b
c:
	if l1 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e = L - b
	if !(e < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
		N = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N + b
		c = e
		goto b
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != O {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto s
	}
	p = 40
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = R + l1
	if !(p-q < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		c = q
		goto b
	}
r:
	S = Fn23280(m, l0, l1, b, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto u
	}
	c = S
	goto b
s:
	p = P
	goto t
u:
	return 0
d:
	if g != 0 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = X
	goto e
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 0 {
		goto x
	}
	t = l0 + 4
y:
	u = f<<1 + t
	base.MemoryCopy(m, u, u+r<<1, g)
	goto w
x:
	t = V
	goto y
f:
	v = h - d
	if v != 0 {
		goto z
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	y = aa
	goto g
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 0 {
		goto B
	}
	w = l0 + 84
C:
	x = w + f
	base.MemoryCopy(m, x, x+r, v)
	goto A
B:
	w = Y
	goto C
i:
	A = ac
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if n&2 != 0 {
		goto D
	}
	B = ad
E:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(B+l))))
	C = ae
	goto l
D:
	B = l3 + 6
	goto E
m:
	E = af
	goto n
o:
	F = ag
	goto p
}
func Fn23424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var d, at, e, c, f, au int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto c
	}
	if 4294966995 <= uint32(l1-1601) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < as {
		c = b
		goto a
	}
	d = 11
	at = base.I32_rem_s(l1*d+14, int32(30))
	if at < d {
		goto e
	}
	e = 354
f:
	c = e
a:
	f = c
g:
	au = m.G0
	m.G0 = au + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+164))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		c = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+164))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 2, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+164))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 3, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < C {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+164))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 4, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+164))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 5, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		c = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+164))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 6, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		c = b
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+164))
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 7, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < X {
		c = b
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+164))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 8, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		c = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 9, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ah {
		c = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+164))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 10, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		c = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+164))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 11, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		c = b
		goto a
	}
	f = ap + (ak + (af + (aa + (V + (Q + (K + (F + (A + (v + (k + q))))))))))
	goto g
b:
	return 0
e:
	e = 355
	goto f
}
func Fn23679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, y, l, b, z, n, A, c, B, d, g, C, o, h, p, q int32
	var D, E, F, G, H, e, I, J, K, r, L, i, N, s, O, P int32
	var Q, R, S, T, t, u, U, j, V, v, W, X, Y, Z, w, x int32
	var aa, k, ab int32
	f = 0
	y = m.G0
	l = 16
	b = y - l
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + l
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != 2 {
		goto f
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O <= s {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = Fn23680(m, l0, b+8, R, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(S == t)&base.B2i32(u <= t) != 0 {
		goto c
	}
	if 0 < u {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V <= j {
		goto a
	}
	v = j
g:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(W+v<<2)))
	Y = Fn23680(m, l0, b+8, X, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(Y == w)&base.B2i32(x <= w) != 0 {
		goto c
	}
	if 0 < x {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k < ab {
		v = k
		goto g
	}
a:
	m.G0 = b + 16
	return
f:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < A {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == B {
		goto h
	}
i:
	e = Fn25472(m, 72)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(L+r<<2))) = e
	i = e
d:
	if i != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
h:
	if c == 8 {
		goto l
	}
	d = c << 1
m:
	if d <= 0 {
		i = f
		goto d
	}
	g = Fn25472(m, d<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g == 0 {
		i = f
		goto d
	}
	if c <= 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < o {
		goto n
	}
	h = o
o:
	if h < d {
		goto p
	}
	p = d
q:
	q = p << 2
	if q == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, g, D, q)
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if E != 0 {
		goto r
	}
s:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto i
l:
	d = 32
	goto m
b:
	return
n:
	h = c
	goto o
p:
	p = h
	goto q
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto s
j:
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	Fn23495(m, e+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
}
func Fn24489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, j, W, X, Y, Z, aa, x, y, z, A, k, ab, B, l int32
	var C, d, ac, ad, D, f, g, ae, c, n, af, E, ag, ah, F, ai int32
	var o, G, aj, ak, al, am, an, p, ao, h, H, I, ap, aq, ar, q int32
	var r, s, t, as, J, K, L, N, O, u, v, at, P, Q, e, R int32
	var au, av, aw, ax, S, w, ay, i, T, U, az, aA, aB, aC, aD int32
	_, _ = aq, aA
	V = m.G0
	b = V - 80
	m.G0 = b
	if l2 < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if j == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= l2 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	switch aa {
	case 0:
		l = 9357320
		goto d
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 80
	return
c:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	Fn26696(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto e
	}
a:
	return
f:
	d = Fn26705(m, b+16, C, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if D < 0 {
		goto i
	}
	f = D >> 5
j:
	g = Fn26718(m, d, f+1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= f {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, R, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	S = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	w = *(*int32)(unsafe.Add(a, uint32(b+S)))
	if w == 0 {
		goto m
	}
	i = Fn26959(m, w)
	a = m.M
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if i <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	U = T | -32
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = Fn26714(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
d:
	C = l
	goto f
g:
	l = l3 + 19
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		l = y
		goto d
	}
	z = 9357320
	A = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != 0 {
		goto q
	}
	k = z
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 64 {
		goto s
	}
	B = k
t:
	C = B
	goto f
q:
	k = A
	goto r
s:
	B = z
	goto t
i:
	f = ad
	goto j
k:
	c = f
u:
	n = c << 1
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(g+n))) = uint16(af)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	F = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F < 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, G, F, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	an = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if p == 0 {
		goto w
	}
	h = Fn26959(m, p)
	a = m.M
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if h <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	I = H | -32
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = Fn26714(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
b:
	if 0 <= e {
		c = e
		goto u
	}
	goto l
A:
	q = n + (g - 4)
	r = c
	s = n + (g - 2)
	t = c + 1
B:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if as == 95 {
		goto C
	}
	J = 2
	K = 1
	L = t - K
	if 3 <= L {
		q = q - J
		r = r - K
		s = s - J
		t = L
		goto B
	}
	e = o
	goto b
v:
	if c != 0 {
		goto D
	}
	o = -1
E:
	if 2 <= uint32(c) {
		goto A
	}
	e = o
	goto b
D:
	o = 0
	goto E
w:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	goto z
x:
	I = H&31 | h<<5
	goto y
C:
	N = t - 2
	if 0 < N {
		goto F
	}
	O = N
G:
	u = q
	v = r
H:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if at != 95 {
		goto I
	}
	P = 1
	Q = v - P
	if P < Q {
		u = u - 2
		v = Q
		goto H
	}
	e = O - 1
	goto b
F:
	O = 1
	goto G
I:
	e = v - 1
	goto b
m:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	goto p
n:
	U = T&31 | i<<5
	goto o
}
func Fn24500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn26710(m, b+240, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	I = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	t = 23990908
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = t
	l = Fn23241(m, b+120)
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
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 23990908
	w = 0
	i = Fn23241(m, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn24176(m, g, f, b+108, float64(1.7592186044416e+13), w, w, i)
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
	aa = Fn23248(m, i)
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
	ae = Fn23245(m, l2, l)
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
	Fn23255(m, l2, base.I32_trunc_sat_f64_s(c))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ai = Fn23248(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26714(m, f)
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
	ac = Fn23248(m, i)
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
	X = Fn23245(m, l, i)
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
func Fn24527(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, Z, e, s, F, aa, ab, ac, h, ad, ae, i, t, j, u, af int32
	var ag, ah, b, G, v, H, ai, aj, ak, c, I, al, am, an, d, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, J, ay, w, K, L, N, x int32
	var y, az, aA, aB, k, O, f, l, P, z, aC, aD, aE, n, g, o int32
	var aF, aG, Q, R, p, q, S, aH, aI, aJ, aK, aL, aM, A int32
	var B, r, T, U, V, W, X, aN, C, Y, D float64
	E = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == E {
		goto a
	}
	F = 0
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aa <= F {
		h = F
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+0)))
	h = ac
k:
	B = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(B, l1) == 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = ad
	Y = B
	R = ae
n:
	p = Q
	q = R
	D = Y
	S = 1
o:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if aH != aI {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if aJ != aK {
		goto d
	}
	if S == 0 {
		goto a
	}
	aL = Fn24527(m, l0, D, 0, l3, l4, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	A = aL
e:
	m.G0 = e + 16
	return A
a:
	A = 0
	goto e
f:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = j - 1
	if u < i {
		b = i
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if af <= u {
		b = i
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u<<2)))
	b = ah
g:
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(r, l1) != 0 {
		goto p
	}
	G = i
q:
	if G != 0 {
		o = b
		C = r
		goto h
	}
	if base.F64_ge(l1, r) != 0 {
		goto r
	}
	if j < 3 {
		o = b
		C = r
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = j - 2
	y = 0
	if x < y {
		k = y
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if az <= x {
		k = y
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+x<<2)))
	k = aB
i:
	W = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(W, l1) != 0 {
		g = b
		goto b
	}
	O = base.B2i32(l2 == 0)
	if O&base.F64_eq(l1, W) != 0 {
		g = b
		goto b
	}
	f = j - 3
	l = k
s:
	if f+1 < 2 {
		g = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	z = 0
	if f < z {
		n = z
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aC <= f {
		n = z
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+f<<2)))
	n = aE
j:
	X = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(X, l1) != 0 {
		g = l
		goto b
	}
	if O&base.F64_eq(l1, X) == 0 {
		f = f - 1
		l = n
		goto s
	}
	g = l
b:
	aN = *(*float64)(unsafe.Add(a, uint32(g)))
	o = g
	C = aN
h:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Q = aF
	Y = C
	R = aG
	goto n
l:
	if l2 == 0 {
		goto f
	}
	if base.F64_ne(l1, B) != 0 {
		goto f
	}
	goto m
p:
	G = l2
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v == 0 {
		goto a
	}
	H = 0
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ai <= H {
		c = H
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	c = ak
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if al <= 1 {
		d = 0
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+4)))
	d = an
u:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	as = m.T0[ar].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, ao, ap, l2, e+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+68))
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	J = m.T0[ax].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, d, l1, au, av, l2, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	if as|J == 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(e)+8))
	U = *(*float64)(unsafe.Add(a, uint32(e)))
	w = base.B2i32(J == 0) | base.F64_lt(T, U)
	if w != 0 {
		goto v
	}
	K = d
w:
	if w != 0 {
		goto x
	}
	V = U
y:
	if w != 0 {
		goto z
	}
	L = c
A:
	p = K
	q = L
	D = V
	S = E
	goto o
c:
	return 0
v:
	K = c
	goto w
x:
	V = T
	goto y
z:
	L = d
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	A = 1
	goto e
}
func Fn24796(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn26696(m, l1)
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
	aD = Fn26957(m, F+G<<1, aC, 23941170, 2)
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
	bu = Fn26703(m, b+12, 0, e+12, L)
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
	bE = Fn26714(m, b+12)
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
	bQ = Fn26703(m, b+12, 0, i+12, ah)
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
	bf = Fn26962(m, am+an<<1, 72, be)
	a = m.M
	if bf != 0 {
		goto aE
	}
	bg = -1
aF:
	ao = bg
aG:
	bV = Fn26714(m, b+12)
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
	bI = Fn26703(m, b+12, 0, h+12, ab)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bJ
	m.G0 = h + 16
	bK = Fn26708(m, l1, b+12, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26714(m, b+12)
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
	bZ = Fn26703(m, b+12, 0, j+12, au)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b0
	m.G0 = j + 16
	b1 = Fn26708(m, l1, b+12, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn26714(m, b+12)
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
func Fn25131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, x, y, f, p, i, z, A, B, q, k, C, g, j, d int32
	var b, r, D, l, s, E, F, G, t, u, n, H, c, e, I, v int32
	var h int32
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+472)))
	if 0 < o {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = f
	if f == i {
		k = f
		goto c
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(B)
	q = 1
f:
	if f != y {
		u = f
		n = f + 2
		goto g
	}
	if q != 0 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = i
	k = i
c:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = p
	g = k
	j = p
h:
	if g == j {
		h = -1
		goto a
	}
	d = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	b = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(b) < 192 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[166]))))
	if r == 0 {
		c = b
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[167])))
	if int32(uint32(D)>>(uint(b)%32))&1 == 0 {
		c = b
		e = d
		goto b
	}
	if b&65281 != 3841 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = g
	F = Fn25129(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	if F == 0 {
		h = -1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	u = t
	n = t + 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = n
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	c = H
	e = n
b:
	if c&64512 != 55296 {
		h = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if e == I {
		h = c
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if v&64512 != 56320 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e + 2
	return c<<10 + v - 56613888
a:
	return h
i:
	if b != 0 {
		c = b
		e = d
		goto b
	}
	if j != 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = g
	h = -1
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	g = x
	j = w
	goto h
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	q = base.B2i32(z == A)
	goto f
j:
	if d == j {
		c = b
		e = d
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(l) < 768 {
		c = b
		e = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>5))+uint32(_consts[168]))))
	if s == 0 {
		c = b
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[169])))
	if int32(uint32(E)>>(uint(l)%32))&1 == 0 {
		c = b
		e = d
		goto b
	}
	goto k
l:
	return 0
}
func Fn25544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, e, x, o, p, y, z, q, A, B, C, D, E, F, G, r int32
	var h, H, I, d, J, K, L, f, c, b, N, g, j, O, s, k int32
	var t, u, P, Q, R, S, T, U, v, V, W, X, l, Y, Z, n int32
	var aa, i, ab, ac, ad int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < x {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	q = o
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(A)
	B = Fn26444(m, q, l1, e+15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if D == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	r = G + B*12
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	if l2 <= 0 {
		goto k
	}
	if h != 0 {
		f = h
		goto c
	}
l:
	d = Fn25599(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	if d != 0 {
		i = d
		goto d
	}
a:
	m.G0 = e + 16
	return
h:
	if l2 <= 0 {
		goto a
	}
	p = Fn26433(m, 17516, 17517, 15622, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto a
	}
	q = p
	goto i
b:
	return
d:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == N {
		goto o
	}
	v = c
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26451(m, V, f, v, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < X {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z + l*12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	if 999 < uint32(l2) {
		goto a
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aa)
	goto a
j:
	if 0 < l2 {
		goto l
	}
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26452(m, H, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if h != 0 {
		i = h
		goto d
	}
	goto a
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K != 0 {
		f = d
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L == 0 {
		f = d
		goto c
	}
	goto n
e:
	i = f
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
o:
	if c < 50 {
		goto r
	}
	g = c << 2
s:
	j = Fn25472(m, g*12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if j == 0 {
		goto q
	}
	if c <= 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < s {
		goto t
	}
	k = s
u:
	if k < g {
		goto v
	}
	t = g
w:
	u = t * 12
	if u == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, j, P, u)
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q != 0 {
		goto x
	}
g:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = U
	goto p
r:
	g = 100
	goto s
t:
	k = c
	goto u
v:
	t = k
	goto w
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn26285(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26289(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var G, k, b, H, I, J, K, as, l, L, N, O, c, d, n, P int32
	var o, Q, p, at, R, q, au, S, T, r, s, e, f, g, t, u int32
	var h, v, U, V, W, X, Y, w, av, Z, aa, ab, i, ac, ad, ae int32
	var x, af, j, y, ag, ah, z, A, ai, aj, ak, al, B, C, D, E int32
	var aw, ax, am, an, F, ay, ao, ap, aq, ar, az int32
	G = 0
	k = l1 - 1
	b = k & 65535
	if b == G {
		r = l3
		s = 0
	} else {
		if k&1 == 0 {
			l = l3
			L = k
			N = b
		} else {
			H = 1
			I = b << (uint(H) % 32)
			J = int32(*(*uint16)(unsafe.Add(a, uint32(l0+I))))
			K = base.I32_div_u_s(l3, J)
			as = l3 - K*J
			*(*uint16)(unsafe.Add(a, uint32(l4+I))) = uint16(as)
			l = K
			L = l1 - 2
			N = b - H
		}
		if l1 == 2 {
			r = l
			s = b
		} else {
			O = N<<1 - 2
			c = l0 + O
			d = O + l4
			n = l
			P = L
			for {
				o = 2
				Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+o))))
				p = base.I32_div_u_s(n, Q)
				at = n - p*Q
				*(*uint16)(unsafe.Add(a, uint32(d+o))) = uint16(at)
				R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				q = base.I32_div_u_s(p, R)
				au = p - q*R
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
				S = 4
				T = P - o
				if T&65535 != 0 {
					c = c - S
					d = d - S
					n = q
					P = T
					continue
				}
				break
				break
			}
			r = q
			s = b
		}
	}
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(r)
	e = l2
	f = l5
	g = l6
	t = l7
	u = l8
	h = 0
	v = G
	for {
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(f))) = e
			U = f + 4
		} else {
			U = 0
		}
		V = h << 1
		W = l4 + V
		X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
		if X != 0 {
			Y = X
			w = e
			for {
				av = Fn28022(m, w)
				a = m.M
				Z = 1
				aa = av + w + Z
				ab = Y - Z
				if ab&65535 != 0 {
					Y = ab
					w = aa
					continue
				}
				break
				break
			}
			i = aa
		} else {
			i = e
		}
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g))) = i
			ac = g + 4
		} else {
			ac = 0
		}
		ad = i + 1
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		if ae == 0 {
			B = ad
			C = t
			D = u
			E = v
		} else {
			x = ad
			af = ae
			j = t
			y = u
			ag = v
			for {
				if y&65535 != 0 {
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
					ah = 1
					z = j + ah
					A = y - ah
				} else {
					z = j
					A = 0
				}
				ai = 1
				aj = ag + ai
				ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				al = x + ai
				if ak != 0 {
					x = al
					af = ak
					j = z
					y = A
					ag = aj
					continue
				}
				break
				break
			}
			B = al
			C = z
			D = A
			E = aj
		}
		if h != s {
			aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+V))))
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
			am = aw + (ax ^ -1)
			if am&65535 != 0 {
				an = am
				F = B
				for {
					ay = Fn28022(m, F)
					a = m.M
					ao = 1
					ap = ay + F + ao
					aq = an - ao
					if aq&65535 != 0 {
						an = aq
						F = ap
						continue
					}
					break
					break
				}
				ar = ap
			} else {
				ar = B
			}
			e = ar
			f = U
			g = ac
			t = C
			u = D
			h = h + 1
			v = E
			continue
		}
		break
		break
	}
	if D&65535 != 0 {
		az = 0
		*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(az)
	} else {
	}
	return E & 65535
}
func Fn26698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, o, e, E, p, f, d, F, q, g, G, r, h, s, t int32
	var i, j, u, v, w, b, x, c, y, k, z, l, A, H, B, C int32
	var I, J, K, L int32
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	if l2 <= n {
		goto d
	}
	if l2 < l1 {
		goto e
	}
	d = l2
f:
	if uint32(d) <= 29 {
		goto g
	}
	if 2147483637 < uint32(d) {
		goto a
	}
	q = (d<<1 + 20) & -16
	g = Fn25472(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	h = 4
	s = g + h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(q-h) >> (uint(r) % 32))
	t = s
	i = h
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	if i&2 != 0 {
		goto i
	}
	j = t
j:
	u = 7
	v = l2 & u
	w = 0
	if uint32(u) <= uint32(l2-1) {
		goto k
	}
	z = w
l:
	l = j + z<<1
	A = v
m:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(H)
	B = A - 1
	if B != 0 {
		l = l + 2
		A = B
		goto m
	}
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(l2) <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	J = C | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	return l0
a:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
c:
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
d:
	if l1 <= 29 {
		goto p
	}
	if 2147483637 < uint32(l1) {
		goto c
	}
	o = (l1<<1 + 20) & -16
	e = Fn25472(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	f = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(o-f) >> (uint(p) % 32))
	return l0
p:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	return l0
b:
	return 0
e:
	d = l1
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = F
	i = 2
	goto h
i:
	j = l0 + 6
	goto j
k:
	b = j
	x = w
q:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	y = 8
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	k = x + y
	if l2&2147483640 != k {
		b = b + 16
		x = k
		goto q
	}
	if v == 0 {
		goto n
	}
	z = k
	goto l
o:
	I = C&31 | l2<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(I)
	return l0
}
func Fn26900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, z, e, A, f, k, l, n, s, t, o, u, B, v, C, D int32
	var g, p, w, E, F, b, h, q, x, G, H, I, J, K, r, L int32
	var i, j, N, O, y, c int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < A {
		c = d
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if 0 <= l3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
a:
	m.G0 = e + 16
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		c = d
		goto a
	}
	if l3 < f {
		goto e
	}
	if 0 < f {
		goto f
	}
g:
	c = f
	goto a
d:
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	c = f
	goto a
f:
	k = l2
	l = 0
	n = d
	s = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+n)))
	g = D
j:
	if g&-268435456 == 1610612736 {
		goto k
	}
	if 268435455 < uint32(g) {
		goto l
	}
	if g != 0 {
		goto m
	}
	r = 24327680
n:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r + 4
	j = L
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	Fn26706(m, k, 1, e+12, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	y = s - 1
	if y != 0 {
		k = k - -64
		l = l + 2
		n = n + 4
		s = y
		goto h
	}
	goto g
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l+t))))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u <= o {
		goto p
	}
	v = o
q:
	g = v | 1610612736
	goto j
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = B + (o - u)
	goto q
k:
	p = g & 268435455
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p < w {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = F + (p-w)<<1
s:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if h&64512 != 56320 {
		goto t
	}
	if uint32(h) <= 57326 {
		goto u
	}
	if uint32(h) <= 57342 {
		goto v
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	i = b + 6
	j = I | J<<16
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = E + p<<1
	goto s
t:
	q = 0
w:
	x = q + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	if G != 0 {
		q = x
		goto w
	}
	i = b
	j = (x - 2) >> 1
	goto b
u:
	i = b + 2
	j = h & 1023
	goto b
v:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	i = b + 4
	j = H | h<<16 + 537985024
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	c = 0
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = K + g<<2
	goto n
o:
	return 0
}
func Fn27195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, z, o, e, b, f, h, i, A, p, q, g, aa, ab, ac, ad int32
	var ae, B, C, c, d, D, af, E, ag, F, ah, G, ai, H, aj, I int32
	var ak, J, al, K, am, r, s, t, L, N, O, u, v, P, an, w int32
	var Q, R, S, T, U, V, W, ao, X, ap, Y, Z, l, j, k, n int32
	var x, aq int32
	_ = ab
	y = 0
	z = Fn28008(m, l2, y, l3)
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
	g = Fn27355(m, l5, e, f)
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
	ac = *(*int32)(unsafe.Add(a, uint32(l5*28)+uint32(_consts[170])))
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
	W = 8602176
D:
	Fn27228(m, l0, W, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	X = 1
	goto y
C:
	W = 8602145
	goto D
z:
	Y = -64
	goto A
}
func Fn27378(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, Q, c, f, w, x, y, z, A, g, j, k, e, B, C, l int32
	var R, D, n, S, E, o, T, F, d, h, p, q, r, G, H, s int32
	var I, U, J, V, W, K, X int32
	var L, i, t, N, u, O, v, P int64
	b = 0
	Q = m.G0
	c = Q - 80
	m.G0 = c
	f = 8771809
	switch l1 - 88 {
	case 0:
		goto j
	default:
	case 12, 17:
		goto k
	case 23:
		g = f
		j = b
		k = b
		e = b
		goto c
	case 29:
		goto l
	case 32:
		goto m
	}
d:
	m.G0 = c + 80
	return
a:
	p = 0
	q = l6 - d
	if p < q {
		goto n
	}
	r = p
o:
	G = l4 - (d + r)
	H = 0
	if H < G {
		goto p
	}
	s = H
q:
	if l3 != 0 {
		goto r
	}
	I = s
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	Fn27380(m, l5, h, c+12, l8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	J = 0
	if J < q {
		goto t
	}
e:
	Fn27377(m, J-d+c+80, d, l8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= K {
		goto d
	}
	Fn27379(m, 32, 0-K, l8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto d
u:
	if k == 0 {
		goto v
	}
	v = l0
	o = b
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(v)&15))))
	*(*uint8)(unsafe.Add(a, uint32(o+(c+79)))) = uint8(T)
	F = o - 1
	P = int64(uint64(v) >> 4)
	if P != 0 {
		v = P
		o = F
		goto w
	}
	d = 0 - F
	h = e
	goto a
f:
	i = L
	l = b
x:
	t = 10
	N = base.I64_div_u_s(i, t)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(i-N*t)))))
	*(*uint8)(unsafe.Add(a, uint32(c+79+l))) = uint8(R)
	D = l - 1
	if base.B2i32(uint64(i) < uint64(t)) == 0 {
		i = N
		l = D
		goto x
	}
	d = 0 - D
	h = C
	goto a
c:
	if l6 != 0 {
		goto g
	}
	if l0 != 0 {
		goto g
	}
	if l7 != 0 {
		d = b
		h = e
		goto a
	}
g:
	if j == 0 {
		goto u
	}
	L = l0
	B = g
	C = e
	goto f
h:
	g = y
	j = A
	k = z
	e = b
	goto c
i:
	y = x
	z = 1
	A = 0
	goto h
l:
	y = f
	z = b
	A = 1
	goto h
k:
	if 0 <= l0 {
		goto y
	}
	L = 0 - l0
	B = f
	C = 45
	goto f
j:
	x = 9101675
	goto i
m:
	x = f
	goto i
y:
	if l2 != 0 {
		goto z
	}
	w = 0
A:
	g = f
	j = 1
	k = b
	e = w
	goto c
z:
	w = 43
	goto A
v:
	u = l0
	n = b
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(u)&7))))
	*(*uint8)(unsafe.Add(a, uint32(n+(c+79)))) = uint8(S)
	E = n - 1
	O = int64(uint64(u) >> 3)
	if O != 0 {
		u = O
		n = E
		goto B
	}
	d = 0 - E
	h = e
	goto a
n:
	r = q
	goto o
p:
	s = G
	goto q
r:
	I = p - s
	goto s
b:
	return
t:
	Fn27379(m, 48, r, l8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn27543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, c, f, a, u, o, A, v, B, C, D, E, F, G, j, H int32
	var ah, I, k, i, p, J, w, K, L, N, O, P, Q, ai, R, S int32
	var T, U, aj, V, W, X, Y, Z, x, y, aa, ab, z, l, n, q int32
	var r, ac, g, e, h, ad, ae, af, ag, s, t int32
	d = 0
	if l3 != 0 {
		goto f
	}
	ad = 0
	if l6 == ad {
		s = d
		t = ad
		goto b
	}
	ae = d
	af = d
	ag = d
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = l2 + ae
	s = af
	t = ag
b:
	if l5 != 0 {
		goto h
	}
i:
	return t
f:
	c = d
	f = d
	a = d
	u = d
j:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2+c))))
	A = 255
	v = (o&223 - 55) & A
	B = 65526
	C = 8
	D = int32(uint32(v+B^(v+65520)) >> (uint(C) % 32))
	E = o ^ 48
	F = int32(uint32(E+B) >> (uint(C) % 32))
	if (D|F)&A == 0 {
		goto k
	}
	if uint32(l1) <= uint32(a) {
		X = c
		Y = f
		goto d
	}
	U = v&D | F&E
	if f&255 == 0 {
		V = c
		W = U
		goto e
	}
	aj = U | u
	*(*uint8)(unsafe.Add(b, uint32(l0+a))) = uint8(aj)
	Z = c
	x = f ^ -1
	y = a + 1
	aa = u
l:
	ab = 1
	z = Z + ab
	if uint32(z) < uint32(l3) {
		c = z
		f = x
		a = y
		u = aa
		goto j
	}
	l = z
	n = ab
	q = x
	r = y
c:
	if q&255 != 0 {
		goto m
	}
	if n != 0 {
		goto n
	}
	ac = 0
o:
	g = l
	e = ac
	h = n - 1
a:
	if l6 != 0 {
		ae = g
		af = e
		ag = h
		goto g
	}
	if l3 == g {
		s = e
		t = h
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = 28
	s = e
	t = -1
	goto b
d:
	*(*int32)(unsafe.Add(b, _consts[104])) = 68
	l = X
	n = 0
	q = Y
	r = a
	goto c
p:
	X = i
	Y = 0
	goto d
e:
	Z = V
	x = 255
	y = a
	aa = W << 4
	goto l
q:
	if uint32(l1) <= uint32(a) {
		goto p
	}
	V = i
	W = w&N | O&P
	goto e
k:
	G = 1
	if l4 == 0 {
		l = c
		n = G
		q = f
		r = a
		goto c
	}
	if f&255 != 0 {
		l = c
		n = G
		q = f
		r = a
		goto c
	}
	j = 0
	H = Fn28014(m, l4, o)
	b = m.M
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ah == o&255 {
		goto r
	}
	I = j
s:
	if I == 0 {
		g = c
		e = a
		h = j
		goto a
	}
	k = c + 1
	if uint32(l3) <= uint32(k) {
		goto t
	}
	i = k
u:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
	J = 255
	w = (p&223 - 55) & J
	K = 65526
	L = 8
	N = int32(uint32(w+K^(w+65520)) >> (uint(L) % 32))
	O = p ^ 48
	P = int32(uint32(O+K) >> (uint(L) % 32))
	if (N|P)&J != 0 {
		goto q
	}
	Q = Fn28014(m, l4, p)
	b = m.M
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ai == p&255 {
		goto v
	}
	R = 0
w:
	if R == 0 {
		g = i
		e = a
		h = j
		goto a
	}
	S = i + 1
	if uint32(S) < uint32(l3) {
		i = S
		goto u
	}
	if uint32(k) < uint32(l3) {
		goto x
	}
	T = k
y:
	g = T
	e = a
	h = j
	goto a
r:
	I = H
	goto s
t:
	g = k
	e = a
	h = j
	goto a
v:
	R = Q
	goto w
x:
	T = l3
	goto y
m:
	*(*int32)(unsafe.Add(b, _consts[104])) = 28
	g = l - 1
	e = 0
	h = -1
	goto a
n:
	ac = r
	goto o
h:
	*(*int32)(unsafe.Add(b, uint32(l5))) = s
	goto i
}
func Fn27844(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, a7, D, Z, aa, a8, s, ab, E, ac, a9, F, ba, G, ad, e int32
	var bb, bc, t, b, ae, bd, af, u, ag, be, bf, ah, ai, H, bg, aj int32
	var ak, bh, al, bi, am, an, ao, I, ap, J, i, p, K, f, aq, bj int32
	var bk, ar, bl, bm, as, bn, L, at, g, bo, bp, v, c, au, bq, av int32
	var w, aw, br, bs, ax, ay, N, bt, az, aA, bu, aB, bv, aC, aD, aE int32
	var O, aF, P, j, q, Q, x, aG, aH, bw, bx, R, S, by, bz, k int32
	var aI, aJ, aK, aL, bA, y, bB, aM, bC, bD, bE, aN, bF, aO, bG, z int32
	var aP, aQ, A, aR, bH, bI, l, aS, bJ, T, aT, h, bK, bL, B, d int32
	var aU, bM, aV, C, aW, bN, bO, aX, aY, U, bP, aZ, a0, bQ, a1, bR int32
	var a2, a3, a4, V, a5, W, n, r, X, o, a6 int32
	Y = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a7&15 == Y {
		goto u
	}
v:
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab&15 == 0 {
		goto w
	}
	F = ab
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ba&15 == 0 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = 25711912
	bc = *(*int32)(unsafe.Add(a, _consts[171]))
	if bc != bb {
		goto z
	}
A:
	t = *(*int32)(unsafe.Add(a, _consts[172]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = b & 1073741823
	if t != ae {
		goto k
	}
	if e&8 == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bd {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	al = b & 1073741824
B:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bi == 0 {
		an = al
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	if e&4 != 0 {
		goto C
	}
	am = 10
D:
	p = am
e:
	K = p
E:
	if K != 10 {
		o = K
		goto d
	}
	f = l0 + 4
	aq = -100
F:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk != 0 {
		goto f
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ar
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl == ar {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bm != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	as = aq + 2
	if as != 0 {
		aq = as
		goto F
	}
f:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn&15 == 0 {
		goto G
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = 25711912
	bp = *(*int32)(unsafe.Add(a, _consts[171]))
	if bp != bo {
		goto H
	}
I:
	v = *(*int32)(unsafe.Add(a, _consts[172]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = c & 1073741823
	if v != au {
		goto n
	}
	if g&8 == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aB = c & 1073741824
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv == 0 {
		aD = aB
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	if g&4 != 0 {
		goto K
	}
	aC = 10
L:
	q = aC
g:
	Q = q
M:
	if Q != 10 {
		o = Q
		goto d
	}
N:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = x & 1073741823
	aH = 0
	if aG|base.B2i32(x != aH)&base.B2i32(F&4 == 0) == aH {
		goto i
	}
	if F&3 != 2 {
		goto j
	}
	bw = 25711912
	bx = *(*int32)(unsafe.Add(a, _consts[171]))
	if bx != bw {
		goto O
	}
P:
	bz = *(*int32)(unsafe.Add(a, _consts[172]))
	if aG != bz {
		goto j
	}
	o = 16
d:
	m.G0 = s + 16
	a6 = o
Q:
	return a6
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 0 {
		goto R
	}
	Z = 10
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	aa = 0
	if D == aa {
		a6 = aa
		goto Q
	}
	goto v
R:
	Z = D
	goto S
w:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 0 {
		goto T
	}
	ac = 10
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	if E == 0 {
		o = Y
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = a9
	goto x
T:
	ac = E
	goto U
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G != 0 {
		goto V
	}
	ad = 10
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	K = G & 10
	goto E
V:
	ad = G
	goto W
z:
	Fn27835(m)
	a = m.M
	goto A
a:
	p = i
	goto e
m:
	ao = 25711984
	I = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	ap = l0 + 16
	if I != ao {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[174])) = ap
	J = 0
	*(*int32)(unsafe.Add(a, _consts[173])) = J
	if an == J {
		i = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	i = 62
	goto a
k:
	u = 10
	if ae != 0 {
		i = u
		goto a
	}
	if e&4 != 0 {
		goto Z
	}
	ag = b
aa:
	if ag != 0 {
		i = u
		goto a
	}
	if e&128 != 0 {
		goto ab
	}
	ai = t
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = base.B2i32(H == b)
	if H == b {
		goto ad
	}
	aj = H
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	if bg == 0 {
		goto af
	}
	if e&8 == 0 {
		an = b
		goto m
	}
	al = b
	goto B
l:
	if e&3 != 1 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(af) {
		p = 6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + 1
	p = 0
	goto e
Z:
	ag = 0
	goto aa
ab:
	be = *(*int32)(unsafe.Add(a, _consts[175]))
	if be == 0 {
		goto ag
	}
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[173])) = l0 + 16
	if bf != 0 {
		goto ai
	}
	ah = t
aj:
	ai = ah
	goto ac
ag:
	*(*int32)(unsafe.Add(a, _consts[175])) = -12
	goto ah
ai:
	ah = t | -2147483648
	goto aj
ad:
	aj = ai | b&1073741824
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	ak = 12
	if e&ak != ak {
		i = u
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		i = u
		goto a
	}
	p = 56
	goto e
C:
	am = 56
	goto D
X:
	*(*int32)(unsafe.Add(a, uint32(I-4))) = ap
	goto Y
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L != 0 {
		goto ak
	}
	at = 10
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	Q = L & 10
	goto M
ak:
	at = L
	goto al
H:
	Fn27835(m)
	a = m.M
	goto I
b:
	q = j
	goto g
p:
	aE = 25711984
	O = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = l0 + 16
	if O != aE {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[174])) = aF
	P = 0
	*(*int32)(unsafe.Add(a, _consts[173])) = P
	if aD == P {
		j = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	j = 62
	goto b
n:
	w = 10
	if au != 0 {
		j = w
		goto b
	}
	if g&4 != 0 {
		goto ao
	}
	aw = c
ap:
	if aw != 0 {
		j = w
		goto b
	}
	if g&128 != 0 {
		goto aq
	}
	ay = v
ar:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = base.B2i32(N == c)
	if N == c {
		goto as
	}
	az = N
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	if bt == 0 {
		goto au
	}
	if g&8 == 0 {
		aD = c
		goto p
	}
	aB = c
	goto J
o:
	if g&3 != 1 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(av) {
		q = 6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + 1
	q = 0
	goto g
ao:
	aw = 0
	goto ap
aq:
	br = *(*int32)(unsafe.Add(a, _consts[175]))
	if br == 0 {
		goto av
	}
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[173])) = l0 + 16
	if bs != 0 {
		goto ax
	}
	ax = v
ay:
	ay = ax
	goto ar
av:
	*(*int32)(unsafe.Add(a, _consts[175])) = -12
	goto aw
ax:
	ax = v | -2147483648
	goto ay
as:
	az = ay | c&1073741824
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	aA = 12
	if g&aA != aA {
		j = w
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bu == 0 {
		j = w
		goto b
	}
	q = 56
	goto g
K:
	aC = 56
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(O-4))) = aF
	goto an
az:
	o = X
	goto d
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bJ&15 == 0 {
		goto aA
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = 25711912
	bL = *(*int32)(unsafe.Add(a, _consts[171]))
	if bL != bK {
		goto aB
	}
aC:
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = d & 1073741823
	if B != aU {
		goto q
	}
	if h&8 == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	a1 = d & 1073741824
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR == 0 {
		a3 = a1
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	if h&4 != 0 {
		goto aE
	}
	a2 = 10
aF:
	r = a2
h:
	X = r
aG:
	if X == 10 {
		goto N
	}
	goto az
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == k {
		goto aH
	}
	aI = k
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	if k != k {
		goto j
	}
	aJ = x | -2147483648
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK == x {
		goto aJ
	}
	aL = aK
aK:
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	bA = m.G0
	y = bA - 16
	m.G0 = y
	bB = 1
	aM = y + 12
	bC = 25711912
	bD = *(*int32)(unsafe.Add(a, _consts[171]))
	if bD != bC {
		goto aL
	}
aM:
	if aM != 0 {
		goto aN
	}
aO:
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(bB)
	aN = 0
	bF = m.G0
	aO = bF - 16
	m.G0 = aO
	if aN|f&3 != 0 {
		z = -28
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ != bG {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	R = 25711912
	*(*int32)(unsafe.Add(a, _consts[171])) = R
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	S = 8388608
	*(*int32)(unsafe.Add(a, _consts[178])) = S
	*(*int32)(unsafe.Add(a, _consts[179])) = S
	by = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[181])) = by
	*(*int32)(unsafe.Add(a, _consts[182])) = S
	*(*int32)(unsafe.Add(a, _consts[183])) = R
	*(*int32)(unsafe.Add(a, _consts[184])) = R
	goto P
aH:
	aI = k + 1
	goto aI
aJ:
	aL = aJ
	goto aK
aL:
	Fn27835(m)
	a = m.M
	goto aM
aN:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE
	goto aO
aQ:
	aP = aN - z
	if z&-17 == -27 {
		goto aR
	}
	aQ = 0
aS:
	if z != -73 {
		goto aT
	}
	A = aP
aU:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(aR) <= 2 {
		goto aV
	}
aW:
	m.G0 = y + 16
aX:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == l {
		goto aY
	}
	aS = l
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	if l != l {
		goto aX
	}
	if A == 27 {
		goto i
	}
	if A != 0 {
		o = A
		goto d
	}
	goto i
t:
	m.G0 = aO + 16
	goto aQ
aP:
	z = -6
	goto t
aR:
	aQ = aP
	goto aS
aT:
	A = aQ
	goto aU
aV:
	bH = 25711912
	bI = *(*int32)(unsafe.Add(a, _consts[171]))
	if bI != bH {
		goto a0
	}
a1:
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(aR)
	goto aW
a0:
	Fn27835(m)
	a = m.M
	goto a1
aY:
	aS = l - 1
	goto aZ
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		goto a2
	}
	aT = 10
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	X = T & 10
	goto aG
a2:
	aT = T
	goto a3
aB:
	Fn27835(m)
	a = m.M
	goto aC
c:
	r = n
	goto h
s:
	a4 = 25711984
	V = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	a5 = l0 + 16
	if V != a4 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[174])) = a5
	W = 0
	*(*int32)(unsafe.Add(a, _consts[173])) = W
	if a3 == W {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	n = 62
	goto c
q:
	C = 10
	if aU != 0 {
		n = C
		goto c
	}
	if h&4 != 0 {
		goto a6
	}
	aW = d
a7:
	if aW != 0 {
		n = C
		goto c
	}
	if h&128 != 0 {
		goto a8
	}
	aY = B
a9:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = base.B2i32(U == d)
	if U == d {
		goto ba
	}
	aZ = U
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	if bP == 0 {
		goto bc
	}
	if h&8 == 0 {
		a3 = d
		goto s
	}
	a1 = d
	goto aD
r:
	if h&3 != 1 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(aV) {
		r = 6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + 1
	r = 0
	goto h
a6:
	aW = 0
	goto a7
a8:
	bN = *(*int32)(unsafe.Add(a, _consts[175]))
	if bN == 0 {
		goto bd
	}
be:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[173])) = l0 + 16
	if bO != 0 {
		goto bf
	}
	aX = B
bg:
	aY = aX
	goto a9
bd:
	*(*int32)(unsafe.Add(a, _consts[175])) = -12
	goto be
bf:
	aX = B | -2147483648
	goto bg
ba:
	aZ = aY | d&1073741824
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	a0 = 12
	if h&a0 != a0 {
		n = C
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bQ == 0 {
		n = C
		goto c
	}
	r = 56
	goto h
aE:
	a2 = 56
	goto aF
a4:
	*(*int32)(unsafe.Add(a, uint32(V-4))) = a5
	goto a5
}
func Fn27854(m *base.Module, l0 int32) int64 {
	b := m.M
	var j, T, f, z, c, g, k, A, h, B, l, n, o, C, D, E int32
	var p, F, a, U, G, d, e, q, r, H, I, J, s, K, L, t int32
	var u, v, w, V, N, O, W int32
	var P, i, x, Q, R, y, S, X, Y, Z int64
	j = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	P = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	z = 12
	c = f + z
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(z) <= uint32(g) {
		goto e
	}
	i = P
	l = g
f:
	if uint64(i-2) <= 136 {
		goto g
	}
	x = i - 100
	Q = 400
	R = base.I64_div_s(x, Q)
	y = x - R*Q
	F = base.I32_wrap_i64(y)
	if y < 0 {
		goto h
	}
	a = F
i:
	if a != 0 {
		goto j
	}
	q = j
	r = 1
k:
	if c != 0 {
		s = r
		K = q
		L = j
		goto a
	}
	t = r
	u = q
	v = j
b:
	S = x*31536000 + base.I64_extend_i32_s(v+(u*24+(base.I32_wrap_i64(y>>63)+base.I32_wrap_i64(R))*97)-t)*86400 + 946771200
l:
	w = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[185])))
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if V != 0 {
		goto m
	}
	N = w
n:
	if 1 < l {
		goto o
	}
	O = w
p:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Z = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Z + (S + base.I64_extend_i32_s(O) + base.I64_extend_i32_s(W-1)*86400 + X*3600 + Y*60)
e:
	k = 12
	A = base.I32_div_s(g, k)
	h = g - A*k
	if h < 0 {
		goto q
	}
	B = h
r:
	i = base.I64_extend_i32_s(A+h>>31) + P
	l = B
	goto f
q:
	B = h + k
	goto r
g:
	n = base.I32_wrap_i64(i)
	o = (n - 68) >> 2
	if n&3 == 0 {
		goto s
	}
	if c == 0 {
		p = o
		goto c
	}
	D = o
	E = 0
t:
	*(*int32)(unsafe.Add(b, uint32(c))) = E
	p = D
c:
	S = base.I64_extend_i32_s(n*31536000 + p*86400 + 2087447296)
	goto l
s:
	C = o - 1
	if c == 0 {
		p = C
		goto c
	}
	D = C
	E = 1
	goto t
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	u = K
	v = L
	goto b
u:
	H = int32(uint32(e) >> 2)
	I = 0
	J = base.B2i32(e&3 == I)
	if c == I {
		t = J
		u = d
		v = H
		goto b
	}
	s = J
	K = d
	L = H
	goto a
h:
	a = F + 400
	goto i
j:
	if 200 <= a {
		goto v
	}
	U = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	G = a
x:
	d = U
	e = G
d:
	if e != 0 {
		goto u
	}
	q = d
	r = 0
	goto k
v:
	if !(300 <= uint32(a)) {
		d = 2
		e = a - 200
		goto d
	}
	d = 3
	e = a - 300
	goto d
w:
	G = a - 100
	goto x
m:
	N = w + 86400
	goto n
o:
	O = N
	goto p
}
func Fn27946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, k, q, r, c, s, I, f, J, t, u, v, K, l, d int32
	var L, N, w, O, P, h, x, Q, y, i, z, n, A, R, B, C int32
	var S, o, g, T, e, D, U, E, F, j, V, G, W, p int32
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = l2 - base.B2i32(k != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r != 0 {
		goto f
	}
	T = Fn12026(m, c, q, k)
	a = m.M
	e = T
g:
	D = 0
	if e <= D {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) <= uint32(F) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + (e - F)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if V != 0 {
		goto j
	}
k:
	p = l2
c:
	m.G0 = b + 16
	return p
f:
	s = 0
	I = m.G0
	f = I - 176
	m.G0 = f
	if c < s {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[186]))
	if J <= c {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, _consts[187]))
	if t == 0 {
		goto n
	}
	u = t + c*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		l = v
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if K != 1 {
		l = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 8
	l = -1
d:
	d = l
b:
	if d < 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[188]))
	if L <= d {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[189]))
	w = N + d*12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 1 {
		goto e
	}
	i = b
	z = 2
p:
	n = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if n == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	B = 2147483647
	if uint32(B) <= uint32(n) {
		goto r
	}
	C = n
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	o = m.Gophper.Sock_recv(m, d, R, C, S<<1&2, f+16, int32(159), f+12)
	a = m.M
	if 0 <= o {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0 - o
	g = -1
a:
	m.G0 = f + 176
	e = g
	goto g
l:
	d = c
	goto b
m:
	d = c
	goto b
n:
	d = c
	goto b
o:
	g = -1
	goto a
e:
	P = m.G0
	h = P - 16
	m.G0 = h
	x = Fn27782(m, d, b, 2, h+12)
	a = m.M
	if x != 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = Q
v:
	m.G0 = h + 16
	g = y
	goto a
u:
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	y = -1
	goto v
q:
	A = z - 1
	if A != 0 {
		i = i + 8
		z = A
		goto p
	}
	g = s
	goto a
r:
	C = B
	goto s
t:
	g = o
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto w
	}
	E = 16
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U | E
	p = D
	goto c
w:
	E = 32
	goto x
i:
	p = e
	goto c
j:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + G
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(l1+l2-G))) = uint8(W)
	goto k
}
