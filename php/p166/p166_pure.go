//go:build !arm64 && !amd64

package p166

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p165"
	"unsafe"
)

func Fn193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, n, o, A, B, C, p, q, c, D, E, r int32
	var f, F, g, G, H, h, I int32
	var s, e, J, K, i, j, d, L, k, t, u, l, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b+n))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if y == 8 {
		goto c
	}
	o = 0
d:
	A = Fn9566(m, x, o, 8702551, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
c:
	o = l0 + n
	goto d
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	q = p - 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
		goto g
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	e = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	J = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	K = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	i = base.I64_rem_s(e, int64(100))
	j = base.I64_rem_s(e, int64(400))
	if e&3 == 0 {
		goto h
	}
i:
	f = 9367408
b:
	d = 7
	L = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	k = 63
	t = i>>(uint(k)%64)&100 + i
	F = base.I32_div_u_s(base.I32_wrap_i64(j>>(uint(k)%64)&400+j)&65535, int32(100))
	u = base.I64_rem_s(L+(t+int64(uint64(t)>>2)-base.I64_extend_i32_u(F<<1))+d, d)
	l = u>>(uint(k)%64)&d + u
	if 4 < l {
		goto j
	}
	v = l
k:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = J*d + K - v - 7
	Fn343(m, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn151(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
h:
	r = 9367344
	if i != 0 {
		f = r
		goto b
	}
	if j == 0 {
		f = r
		goto b
	}
	goto i
j:
	v = l - d
	goto k
}
func Fn262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, h, v, i, w, j, k, x, l, n, o, p, y, b, z int32
	var A, B, C, D, q, r, d, e, s, E, f, F, G, H, I, J int32
	var K, L, N, t, O, P int32
	var g, Q int64
	_, _ = H, O
	u = m.G0
	c = u - 16
	m.G0 = c
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto e
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	l = k
	n = 9
	o = 6
	p = 1
g:
	Fn9530(m, n, p, 0, o, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn9573(m, b, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if C == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if D == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 999999999 < uint32(d) {
		goto a
	}
	e = b - 16
	g = base.I64_extend_i32_u(r)
	if 9223372035 < uint64(g) {
		goto h
	}
	if 999999999 < uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	s = 0
	E = (base.B2i32(d != s) | base.B2i32(g != 0)) & base.B2i32(q == 3)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(E)
	f = s
d:
	if f != 0 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	if 2147483648 <= uint64(Q) {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if J == base.B2i32(K == 3) {
		goto c
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 16
	t = 0
	O = Fn10008(m, t, t, 8490315, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = h
		o = 0
		p = j
		goto g
	}
b:
	return
h:
	f = 10
	goto d
i:
	f = 11
	goto d
j:
	Fn263(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
k:
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn9987(m, G, 9231871, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, x, h, i, j, k, l, y, n, o, p, q, z, A, r int32
	var B, C, s, d, t, u, D, E, F, G, e, H, b, I, v, c int32
	var w int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	if f == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 3 {
		goto g
	}
	switch i - 1 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	j = 1
	k = l0 + 48
	l = Fn9550(m, k, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 2 {
		goto i
	}
	n = k
	o = 9
	p = j
	q = 3
j:
	Fn9530(m, o, p, 0, q, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	if c != 0 {
		goto k
	}
	w = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
d:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 179
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if H != 0 {
		c = e
		goto b
	}
	b = Fn9465(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = b
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = e
	goto b
g:
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	e = base.B2i32(G == 179)
	goto d
e:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if u == 0 {
		c = d
		goto b
	}
	Fn11524(m, u)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn9443(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	c = d
	goto b
i:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.B2i32(C == 179)
	if l != 0 {
		e = s
		goto d
	}
	d = s
	goto e
h:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	d = base.B2i32(B == 179)
	goto e
c:
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if A == 179 {
		goto m
	}
	r = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
f:
	g = 1
	Fn9529(m, 0, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = 0
		n = h
		o = g
		p = h
		q = 0
		goto j
	}
a:
	return
m:
	r = 3
	goto n
k:
	w = 3
	goto l
}
func Fn634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, i, j, H, t, a, u, v, k, l, w, I, x, n, y int32
	var z, o, A, B, c, C, d, e, f, J, K, L, N, p, D, E int32
	var q, r, F, s, G, O, P int32
	g = 0
	h = *(*int32)(unsafe.Add(b, _consts[6]))
	if h <= g {
		q = l0
		r = g
		goto a
	}
	i = g
	j = 9769648
b:
	H = *(*int32)(unsafe.Add(b, uint32(j)))
	if l0 <= H {
		a = i
		goto c
	}
	t = i + 1
	if h != t {
		i = t
		j = j + 4
		goto b
	}
	a = h
c:
	u = l1 + a
	if a <= 0 {
		F = l0
		s = a
		G = u
		goto d
	}
	v = a & 3
	if v == 0 {
		goto e
	}
	k = l0
	l = a
	w = v
f:
	I = k&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+l))) = uint8(I)
	x = 1
	n = l - x
	y = int32(uint32(k) >> 6)
	z = w - x
	if z != 0 {
		k = y
		l = n
		w = z
		goto f
	}
	o = y
	A = n
	B = l1 + n
g:
	if uint32(a) < 4 {
		q = o
		r = a
		goto a
	}
	c = o
	C = A + 4
	d = B
h:
	e = 63
	f = 128
	J = c&e | f
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(J)
	K = int32(uint32(c)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(d-1))) = uint8(K)
	L = int32(uint32(c)>>12)&e | f
	*(*uint8)(unsafe.Add(b, uint32(d-2))) = uint8(L)
	N = int32(uint32(c)>>18)&e | f
	*(*uint8)(unsafe.Add(b, uint32(d-3))) = uint8(N)
	p = 4
	D = int32(uint32(c) >> 24)
	E = C - p
	if p < E {
		c = D
		C = E
		d = d - p
		goto h
	}
	q = D
	r = a
a:
	F = q
	s = r
	G = l1
d:
	O = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[7])))
	P = O | F
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(P)
	return s + 1
e:
	o = l0
	A = a
	B = u
	goto g
}
func Fn652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, h, q, P, d, b, Q, f, R, S, T, U, V, r, W, s int32
	var X, t, Y, u, Z, v, w, aa, ab, ac, ad, ae, af, x, i, e int32
	var c, ag, g, ah, ai, aj, ak, al, y, am, z, an, A, ao, B, ap int32
	var C, D, aq, ar, as, at, au, av, E, j, k, aw, F, ax, G, ay int32
	var az, H, o, aA, aB, I, l, n, aC, J, aD, aE, aF, K, L, p int32
	var N int32
	O = m.G0
	h = O - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto f
	}
	N = q
g:
	m.G0 = h + 16
	return N
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = h + 8
	if b != 0 {
		goto h
	}
	i = 4
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h + 12
	if c != 0 {
		goto i
	}
	j = 4
d:
	k = 0
	aw = base.B2i32(i < k)
	if base.B2i32(aw == k)&base.B2i32(k <= j) == k {
		goto j
	}
	G = Fn9498(m, P+1, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = l0
	o = az
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	I = o + 2
	l = Fn28022(m, I)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	J = n + 16
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(G+aA<<10+aB<<2))) = n
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l+J))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = aE + aF
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	L = H - 1
	if L != 0 {
		H = L
		o = K
		goto k
	}
	p = G
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	N = p
	goto g
h:
	if d == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if Q != 1346589253 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if f&1 == 0 {
		goto q
	}
	switch int32(19) {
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
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	case 16:
		goto H
	case 17:
		goto I
	case 18:
		goto J
	case 19:
		goto K
	case 20:
		goto L
	case 21:
		goto M
	case 22:
		goto N
	case 23:
		goto O
	case 24:
		goto P
	case 25:
		goto Q
	case 26:
		goto R
	default:
		x = -34
	}
S:
	i = x
	goto c
o:
	i = -51
	goto c
p:
	i = -31
	goto c
q:
	i = -32
	goto c
a:
	x = 0
	goto S
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	goto a
L:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 112
	goto a
I:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto a
J:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto a
H:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	goto a
G:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	goto a
F:
	w = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != -1 {
		goto a
	}
	i = -55
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>13) & 1
	goto a
C:
	if f&128 != 0 {
		goto T
	}
	v = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>7) & 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>10) & 1
	goto a
Q:
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != -1 {
		goto a
	}
	i = -55
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>11) & 1
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>22) & 1
	goto a
P:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y<<3 + 88
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = (d + 20) & (f << 25 >> 31)
	goto a
w:
	if f&16 != 0 {
		goto V
	}
	t = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto a
x:
	if f&16 != 0 {
		goto X
	}
	s = int32(uint32(f)>>8) & 2
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto a
R:
	W = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	goto a
M:
	r = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != -1 {
		goto a
	}
	i = -55
	goto c
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto a
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	goto a
t:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	goto a
r:
	R = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto a
X:
	s = 1
	goto Y
V:
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	t = X
	goto W
T:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	v = Z
	goto U
i:
	if e == 0 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ag != 1346589253 {
		goto aa
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if g&1 == 0 {
		goto ab
	}
	switch int32(18) {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 15:
		goto ar
	case 16:
		goto as
	case 17:
		goto at
	case 18:
		goto au
	case 19:
		goto av
	case 20:
		goto aw
	case 21:
		goto ax
	case 22:
		goto ay
	case 23:
		goto az
	case 24:
		goto aA
	case 25:
		goto aB
	case 26:
		goto aC
	default:
		E = -34
	}
aD:
	j = E
	goto d
Z:
	j = -51
	goto d
aa:
	j = -31
	goto d
ab:
	j = -32
	goto d
b:
	E = 0
	goto aD
ay:
	av = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto b
aw:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 112
	goto b
at:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	goto b
au:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto b
as:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	goto b
ar:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	goto b
aq:
	D = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != -1 {
		goto b
	}
	j = -55
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>13) & 1
	goto b
an:
	if g&128 != 0 {
		goto aE
	}
	C = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>7) & 1
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>10) & 1
	goto b
aB:
	B = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != -1 {
		goto b
	}
	j = -55
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>11) & 1
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>22) & 1
	goto b
aA:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao<<3 + 88
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = (e + 20) & (g << 25 >> 31)
	goto b
ah:
	if g&16 != 0 {
		goto aG
	}
	A = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto b
ai:
	if g&16 != 0 {
		goto aI
	}
	z = int32(uint32(g)>>8) & 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
aC:
	am = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	goto b
ax:
	y = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != -1 {
		goto b
	}
	j = -55
	goto d
ag:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	goto b
af:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto b
ae:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	goto b
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	goto b
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	goto b
aI:
	z = 1
	goto aJ
aG:
	an = *(*int32)(unsafe.Add(a, uint32(e)+88))
	A = an
	goto aH
aE:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+92))
	C = ap
	goto aF
j:
	if i < k {
		goto aK
	}
	F = j
aL:
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	Fn8929(m, 0, 2, 8956346, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	p = 0
	goto n
aK:
	F = i
	goto aL
e:
	return 0
l:
	base.MemoryCopy(m, J, I, l)
	goto m
}
func Fn729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, j, u, v, c, w, x, k, y, b, l, z, n, A, d, e int32
	var o, p, f, B, C, D, E, F, g, h, q, r, G, H, I, i int32
	var s, J, K, L int32
	t = m.G0
	j = t - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if w != 0 {
		goto d
	}
e:
	k = 0
	Fn11878(m, k, 8916504, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	return
c:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if b == 0 {
		goto g
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if 0 < n {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if G != 0 {
		goto j
	}
k:
	i = c - 4
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if x != 0 {
		goto f
	}
	goto e
g:
	l = 0
	Fn11878(m, l, 8916344, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = 16
	e = A
	o = 0
	p = n
n:
	f = d + e
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if B&144 == 0 {
		goto o
	}
p:
	Fn20049(m, f-16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = F
	h = E
q:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(d+g))) = uint16(q)
	r = o + q
	if r < h {
		d = d + 40
		e = g
		o = r
		p = h
		goto n
	}
	goto i
o:
	C = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if C == 0 {
		g = e
		h = p
		goto q
	}
	goto p
j:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	I = H&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(I)
	goto k
l:
	Fn11320(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9487(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto m
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, n, G, H, I, o, J, h, i, p, q, r, d, s, K int32
	var j, L, N, O, t, e, f, P, u, Q, R, S, T, U, V, W int32
	var v, X, Y, Z, aa, ab, ac, c, w, x, y, ad, ae, af, z, ag int32
	var k, l, A, B, C, g, D, E int32
	_ = N
	F = m.G0
	b = F - 16
	m.G0 = b
	n = 1
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 == G {
		d = n
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = H + I
	if o == 0 {
		d = n
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = J
	i = o - 1
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = base.B2i32(p == 0)
	if p != 0 {
		d = q
		goto b
	}
	r = 1
	if i != 0 {
		h = h + r
		i = i - r
		goto e
	}
	d = q
b:
	if d != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L + 1
	N = Fn886(m, l0, l1, b+12, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = l4 + K
	if uint32(t) < uint32(s) {
		goto f
	}
	e = t
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 != 0 {
		goto h
	}
	v = Fn904(m, f, l1, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn895(m, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	Z = Fn911(m, l0, v, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn895(m, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	Fn895(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l4) < uint32(w) {
		goto j
	}
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = 1
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	if c == ad {
		g = y
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ae + af
	if z == 0 {
		g = y
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ag
	l = z - 1
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	B = base.B2i32(A == 0)
	if A != 0 {
		g = B
		goto c
	}
	C = 1
	if l != 0 {
		k = k + C
		l = l - C
		goto l
	}
	g = B
c:
	if g == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
d:
	m.G0 = b + 16
	return d ^ 1
a:
	return 0
f:
	e = s
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P + 1
	u = Fn904(m, f, l1, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn895(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	S = Fn911(m, l0, u, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn895(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	Fn895(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn895(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
j:
	x = l4
	goto k
}
func Fn943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, c, f, g, h, q, i, r, s, t, j, k, u int32
	var l, d, e, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	c = l0 << 5
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	g = f + 1
	h = Fn11264(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn11264(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11270(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11270(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 1
	if f <= j {
		goto b
	}
	k = f
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	l = 0
	d = 4
d:
	e = l + 1
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	Fn9589(m, b+16, e, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	y = *(*int32)(unsafe.Add(a, uint32(x+d)))
	Fn9589(m, b, e, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != k {
		l = e
		d = d + 4
		goto d
	}
	Fn9584(m, l1, 8535102, 6, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9584(m, l1, 8535096, 12, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	Fn9577(m, l1, 8735184, 14, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	Fn9582(m, l1, 8823835, 7, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	Fn9582(m, l1, 8705668, 9, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	k = j
	goto c
}
func Fn998(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, n, o, p, q, c, g, r, f, d, s, e, h int32
	var t, u int32
	var b int64
	i = Fn9498(m, 1, 100)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	k = Fn9498(m, 1, 56)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	n = Fn9498(m, 1, 56)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	p = Fn9498(m, 1, 48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b
	g = Fn9462(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = g
	f = 0
	base.MemoryFill(m, l0+192, f, int32(264))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 633
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	e = s + 28
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 634
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn11260(m, t+56, 4, 635, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+472)) = 0
		return
	}
a:
	return
}
func Fn1016(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var q int64
	var d, b, e, i, r, f, s, c, t, u, g, v, w, h, x, y int32
	var j, z, k, A, B, C, l, D, E, n, F, o, G, p int32
	q = l1
	d = m.G0
	b = d + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		goto d
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(i)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = r + i
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if s&f == 0 {
		h = e
		goto b
	}
	c = Fn9474(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryCopy(m, c, u, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if v&64 != 0 {
		h = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	h = c
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 0
	Fn10039(m, h, x, y, b, 3, d+-48, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(k)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A == k {
		goto e
	}
	Fn986(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 4 {
		goto f
	}
	Fn11880(m, 9087504, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	n = 2
g:
	Fn11805(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = n
h:
	Fn11805(m, d+-48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = o
i:
	m.G0 = b - -64
	return p
d:
	p = 2
	goto i
a:
	return 0
e:
	o = 2
	goto h
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) < 3 {
		n = l
		goto g
	}
	Fn11882(m, 9087504, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, S, c, A, T, B, U, C, d, b, V, k, e, W, D, X int32
	var l, n, E, F, G, f, H, g, I, Y, o, h, Z, J, aa, ab int32
	var K, L, p, q, i, ac, N, ad, ae, af, ag, O, r, P, s, Q int32
	var t, ah, u, R, ai, v, w, x, y, z, aj int32
	_ = af
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	A = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != A {
		goto f
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[15]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto g
	}
	u = b
h:
	R = 1
	if u == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = R
	w = 3
	x = d
	y = ai + 16
	z = 0
c:
	Fn9530(m, w, v, y, z, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
f:
	B = 1
	Fn9529(m, B, B)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		C = 0
		v = C
		w = A
		x = j
		y = j
		z = C
		goto c
	}
a:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		o = k
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if e == b {
		o = k
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto j
	}
	G = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(f == b)
	if f == b {
		g = H
		goto b
	}
	if f != 0 {
		G = f
		goto k
	}
	g = H
b:
	I = g
l:
	if I == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
e:
	h = o - 52
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = Fn11264(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	Fn11270(m, J)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = c + 12
	if K != 0 {
		goto n
	}
	L = h + 24
o:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	if p != 0 {
		goto p
	}
	q = 0
q:
	if q == 0 {
		goto d
	}
	i = q
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ac != 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn11308(m, ae, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = c + 12
	if O != 0 {
		goto u
	}
	r = h + 24
v:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto x
	}
	Q = 0
y:
	t = Q
z:
	if t != 0 {
		i = t
		goto r
	}
	goto d
m:
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	u = ah
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if D == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = X
	n = D - 1
B:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = base.B2i32(E == b)
	if E == b {
		g = F
		goto b
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto B
	}
	g = F
	goto b
A:
	I = 0
	goto l
n:
	L = K
	goto o
p:
	q = p + 8
	goto q
s:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
	goto t
u:
	r = O
	goto v
w:
	t = 0
	goto z
x:
	Q = s + 8
	goto y
i:
	v = R
	w = 9
	x = d
	y = j
	z = 18
	goto c
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, c, n, D, o, E, d, F, G, p, q, H, r, s, t int32
	var u, I, e, v, f, w, J, K, L, g, b, x, y, h, N, i int32
	var z, O, P, Q, R, S, j, T, U, V, A, W, X, Y, B, Z int32
	var aa, k, ab, ac int32
	l = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != n {
		goto e
	}
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	p = 1
	q = Fn9547(m, d, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto c
	}
	r = 9
	s = d
	t = p
	u = 4
g:
	Fn9530(m, r, t, 0, u, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = v - 16
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	b = e + 16
	if b == 0 {
		goto i
	}
	x = 1
	y = 0
	h = Fn12324(m, b, -1, y)
	a = m.M
	if h == y {
		i = x
		goto d
	}
	if b == h {
		i = x
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(N&255 != 0)
d:
	z = i
j:
	if z != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P == 13 {
		goto l
	}
	B = 0
	Z = Fn12496(m, g, B, b, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Z
m:
	if k == 0 {
		goto n
	}
	Fn1511(m, k, l1, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		r = n
		s = l
		t = l
		u = 0
		goto g
	}
a:
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = G
	goto c
h:
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn11878(m, 0, 9036108, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	z = -1
	goto j
k:
	Fn1206(m, 5, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = Fn11711(m, b, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn1347(m, R+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j != 0 {
		goto o
	}
	A = b
p:
	W = Fn12498(m, g, U, A, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = W
	goto m
o:
	A = j
	goto p
n:
	Fn1206(m, 11, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, b, o, p, q, r, s, d, e, t, u, v, f, g, h int32
	var i, j, w, x, y, z, k, A, B, C, D, E, l, F, G int32
	_ = y
	c = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	p = Fn9565(m, o, 8702523, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d - 12
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto e
	}
f:
	j = 9909848
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if x&4 != 0 {
		goto h
	}
	k = c
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(f)+60))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, f, w&1, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if G&4 != 0 {
		goto j
	}
k:
	if l == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b + 48
	return
a:
	return
c:
	Fn9543(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 9036108, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		j = i
		goto g
	}
	goto f
h:
	y = 25697584
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = 1
	k = z
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[16])) = k
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, c, j, p, H, I, J, d, q, r, s, t int32
	var K, f, L, N, u, O, k, v, l, n, w, P, x, g, o, Q int32
	var y, e, R, S, z, A, h, B, T, C, i, U, V, W int32
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	F = Fn9565(m, E, 8580686, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = c - 16
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if q == 0 {
		goto j
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	s = 2
	t = base.B2i32(r == s)
	if r != s {
		f = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K != 0 {
		f = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	f = 1
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = Fn12550(m, d, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	Fn1511(m, u, l1, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
a:
	m.G0 = b + 48
	return
c:
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn11878(m, 0, 9036108, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto a
j:
	f = 0
	goto d
k:
	if f != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = 9213899
	if k == v {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = v
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != P {
		goto o
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto n
	}
	g = 1
e:
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto b
	}
	if o != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if y == 0 {
		goto b
	}
	e = y
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S == 0 {
		goto f
	}
	i = e
g:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	Fn1559(m, d, i, l1, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto a
l:
	g = 1
	goto e
m:
	g = 0
	goto e
o:
	g = 0
	goto e
b:
	i = 0
	goto g
s:
	A = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if A == 0 {
		goto b
	}
	h = A
t:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == 0 {
		goto h
	}
	T = Fn12692(m, o, B)
	a = m.M
	if T == 0 {
		goto h
	}
	i = h
	goto g
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		goto s
	}
	goto q
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		e = z
		goto r
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		h = C
		goto t
	}
	goto b
	goto b
}
func Fn2100(m *base.Module, l0 int32) {
	a := m.M
	var o, b, G, H, I, p, c, h, q, r, d, e, s, J, K, t int32
	var u, v, w, L, i, x, y, N, z, f, j, O, A, g, k, B int32
	var P, Q, l, C, D, R, n, E, F int32
	o = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if G != 0 {
		if b <= 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
			p = b
			c = H
			h = o
			for {
				if 2 <= c {
					q = 2
					r = *(*int32)(unsafe.Add(a, uint32(I+h<<(uint(q)%32))))
					d = r
					e = r + c<<(uint(q)%32) - 4
					s = 0
					for {
						J = *(*int32)(unsafe.Add(a, uint32(d)))
						K = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(d))) = K
						*(*int32)(unsafe.Add(a, uint32(e))) = J
						t = 4
						u = 1
						v = s + u
						w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if v < w>>(uint(u)%32) {
							d = d + t
							e = e - t
							s = v
							continue
						}
						break
						break
					}
					L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = L
					x = w
				} else {
					i = p
					x = c
				}
				y = h + 1
				if y < i {
					p = i
					c = x
					h = y
					continue
				}
				break
				break
			}
		}
	} else {
		if b <= 0 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			z = b
			f = N
			j = o
			for {
				if 2 <= f {
					O = *(*int32)(unsafe.Add(a, uint32(l0)))
					A = *(*int32)(unsafe.Add(a, uint32(O+j<<2)))
					g = A + f - 1
					k = 0
					for {
						B = k + A
						P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
						Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
						*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(P)
						l = 1
						C = k + l
						D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if C < D>>(uint(l)%32) {
							g = g - l
							k = C
							continue
						}
						break
						break
					}
					R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					n = R
					E = D
				} else {
					n = z
					E = f
				}
				F = j + 1
				if F < n {
					z = n
					f = E
					j = F
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn2351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, y, z, A, e, f, g, n, h, B, i, C, j, D, k int32
	var o, E, l, p, q, F, G, r, s, t, u, v, H, w, I, J int32
	var K, x, d int32
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -12
	z = Fn9565(m, y, 9288472, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto f
	}
g:
	m.G0 = b - -64
	return
a:
	return
f:
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(F) < 64 {
		r = n
		s = f
		t = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	Fn8929(m, 0, 2, 8518263, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = 16
	H = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = Fn2350(m, c+-20, u+v, H, s+v, t, 0, r, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2345(m, w, 20813664, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == -1 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	d = 4
	goto b
h:
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if h != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	if i != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	if j != 0 {
		goto m
	}
d:
	k = 9165880
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	l = k
	p = o
	q = E
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	r = l
	s = p
	t = q
	goto c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if B != 0 {
		l = h
		p = f
		q = g
		goto n
	}
	goto j
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		k = i
		goto e
	}
	goto l
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D != 0 {
		k = j
		goto e
	}
	goto d
	goto d
}
func Fn2410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, w, b, x, h, y, i, z, d, A, B, j, k, C, l, n int32
	var o, p, D, e, q, E, F, G, H, I, J, f, r, K, s, L int32
	var t, N, O, P, u, g, Q, R, S, T, U, v int32
	_ = E
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != h {
		goto d
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	j = 1
	k = Fn9547(m, d, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 4
f:
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	v = -1
g:
	m.G0 = b + 16
	return v
a:
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 157 <= uint32(q) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = f - 16
	Fn2376(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = f - 8
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 0 {
		goto i
	}
	if q != 0 {
		goto j
	}
	O = Fn2387(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = O
k:
	g = f - 12
	Q = Fn25006(m, u, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[22])) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T <= 0 {
		v = 0
		goto g
	}
	Fn2384(m, r, 8588085)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = h
	n = c
	o = c
	p = 0
	goto f
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = B
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	E = Fn11852(m, b+12, 0, 8518154, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2381(m, 1, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	t = 0
	Fn11878(m, t, 8906650, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	u = e + 16
	goto k
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, h, o, b, p, q, r, i, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, j, d, H, I, J, K, L, N int32
	var O, P, Q, k, e, l, R, S, T, U, V, W, X, Y, Z, n int32
	var aa, g int32
	_, _ = s, R
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	h = Fn26193(m, l2, f+-4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b == -122 {
		goto g
	}
	if b <= 0 {
		goto e
	}
	if l0 != 0 {
		goto h
	}
	if uint32(b) <= 31 {
		goto i
	}
	if uint32(b+128) <= 8 {
		goto j
	}
	if uint32(b-65536) <= 34 {
		goto k
	}
	if uint32(b-65792) <= 32 {
		goto l
	}
	if uint32(b-66048) <= 13 {
		goto m
	}
	if uint32(b-66304) <= 21 {
		goto n
	}
	if uint32(b-66560) <= 8 {
		goto o
	}
	if b&-2 == 66816 {
		goto p
	}
	k = 9007263
q:
	e = k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	l = 0
	R = Fn11852(m, f+-8, l, 8579272, f+-48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Fn2381(m, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Fn9443(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = l
d:
	m.G0 = c - -64
	return g
a:
	return 0
e:
	if l0 != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto t
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	g = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	p = Fn26201(m, h, f+-8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 0 < r {
		goto u
	}
	i = p
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	s = Fn11852(m, f+-12, 0, 8567388, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn2381(m, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn9443(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
u:
	i = 9236288
	goto v
h:
	if uint32(b) <= 31 {
		goto w
	}
	if uint32(b+128) <= 8 {
		goto x
	}
	if uint32(b-65536) <= 34 {
		goto y
	}
	if uint32(b-65792) <= 32 {
		goto z
	}
	if uint32(b-66048) <= 13 {
		goto A
	}
	if uint32(b-66304) <= 21 {
		goto B
	}
	if uint32(b-66560) <= 8 {
		goto C
	}
	if b&-2 == 66816 {
		goto D
	}
	j = 9007263
E:
	d = j
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	Fn2456(m, l0, b, 8577432, f+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	goto d
w:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	d = z
	goto c
x:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	d = A
	goto c
y:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	d = B
	goto c
z:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	d = C
	goto c
A:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	d = D
	goto c
B:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	d = E
	goto c
C:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	d = F
	goto c
D:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	j = G
	goto E
i:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	e = I
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	e = J
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	e = K
	goto b
l:
	L = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	e = L
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	e = N
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	e = O
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	e = P
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	k = Q
	goto q
r:
	Y = Fn2468(m, l0, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		g = 0
		goto d
	}
	goto s
t:
	Fn26195(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, b, y, i, j, z, e, A, B, k, C, D, f, E, l int32
	var n, F, G, o, p, q, r, s, t, H, I, g, c, u, v, h int32
	var w int32
	d = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	Fn2376(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 4 {
		goto e
	}
	k = 1
	C = Fn9553(m, e, b+12, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		o = e
		p = k
		goto f
	}
g:
	if i == 1 {
		goto h
	}
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto i
	}
	n = 2
	F = Fn9553(m, f, b+8, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
	o = f
	p = n
f:
	q = 9
	r = o
	s = p
k:
	t = 0
	Fn9530(m, q, s, t, t, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	v = base.I32_extend8_s(g)
	if 34 < uint32((v-2)&255) {
		h = u
		goto c
	}
	if uint32(v) <= uint32(c) {
		h = u
		goto c
	}
	if c <= 9 {
		w = c + 48
		goto m
	}
	h = c + 87
c:
	w = h
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto l
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = I
	goto b
d:
	j = 1
	Fn9529(m, j, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = j
	r = d
	s = d
	goto k
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto g
h:
	g = 10
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = l
	goto b
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, H, c, b, I, J, g, i, K, f, j, q, r, d, s, L int32
	var h, N, O, P, t, u, v, w, x, k, Q, y, z, e, R, S int32
	var T, U, V, A, W, B, X, C int32
	var Y, Z, aa, ab, ac, l, D, n, E, F, G, o, ad, ae, af int64
	_ = U
	p = 0
	H = m.G0
	c = H - 160
	m.G0 = c
	b = c + 32
	base.MemoryFill(m, b, p, int32(128))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	Y = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ab
	I = Fn2919(m, c+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	C = 0
e:
	m.G0 = c + 160
	return C
a:
	return 0
d:
	g = c + 32
	i = c + 8
	K = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ac = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	l = 1
	f = *(*int32)(unsafe.Add(a, uint32(g)+28))
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(j) <= uint32(f) {
		o = l
		goto c
	}
	q = j - f
	r = q & 3
	if uint32(f-j) <= 4294967292 {
		goto f
	}
	w = f
	E = l
g:
	x = r
	k = w
	F = E
h:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	G = F + base.I64_extend_i32_u(base.B2i32(-65 < Q))
	y = 1
	z = x - y
	if z != 0 {
		x = z
		k = k + y
		F = G
		goto h
	}
	o = G
c:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = o
	if l3&4194304 == 0 {
		goto i
	}
	e = Fn2936(m, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[35]))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = Fn9987(m, S, e+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	B = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto j
	}
	Fn9443(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	C = -1
	goto e
f:
	d = f
	D = l
	s = q & -4
k:
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	h = -65
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	n = base.I64_extend_i32_u(base.B2i32(h < L)) + (base.I64_extend_i32_u(base.B2i32(h < N)) + (base.I64_extend_i32_u(base.B2i32(h < O)) + (D + base.I64_extend_i32_u(base.B2i32(h < P)))))
	t = 4
	u = d + t
	v = s - t
	if v != 0 {
		d = u
		D = n
		s = v
		goto k
	}
	if r == 0 {
		o = n
		goto c
	}
	w = u
	E = n
	goto g
i:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, _consts[36])) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[37])) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[38])) = af
	goto b
j:
	Fn28045(m, e)
	a = m.M
	goto b
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, u, v, i, w, j, c, x, y, k, l, d, n, z, A int32
	var o, B, p, e, C, D, q, r, s, t, f, E, F, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(l1) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(z) {
		goto e
	}
	if 4294967263 < uint32(b) {
		goto f
	}
	o = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = b + 32
	e = Fn3535(m, B, p<<(uint(o)%32))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = D
	r = e
g:
	s = (q - l1) << 2
	if s != 0 {
		goto h
	}
i:
	f = 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E+l1<<2))) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F + f
	g = 0
b:
	return g
d:
	h = l1 - b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) < uint32(u) {
		goto j
	}
	if uint32(-2-h) < uint32(b) {
		goto k
	}
	i = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = l1 + 1
	c = Fn3535(m, w, j<<(uint(i)%32))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = y
	l = c
l:
	d = h + 1
	n = d << 2
	if n == 0 {
		f = d
		goto c
	}
	base.MemoryFill(m, l+k<<2, int32(0), n)
	f = d
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = b
	l = v
	goto l
k:
	return 2
a:
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = b
	r = A
	goto g
f:
	return 2
h:
	t = r + l1<<2
	base.MemoryCopy(m, t+4, t, s)
	goto i
}
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, g, h, b, i, v, j, w, x, y int32
	var k, z, A, c, B, C, D, E, F, l, G, n, H, d, I, J int32
	var K, L, N, e, O, f, P int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.I32_rem_u_s(r, u)
	h = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
	if h != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn2968(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		e = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	J = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, L, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = n
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O+g<<2))) = e
	f = e
b:
	P = m.G0
	m.G0 = P + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	b = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 17 <= uint32(i) {
		goto i
	}
	j = b
j:
	if l3 != i {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, j, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	f = b
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn2968(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
m:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	f = l
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v
	goto j
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		b = k
		goto h
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	C = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, E, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = c
	goto b
g:
	e = d
	goto c
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, p, q, r, s, C, D, E, F, t, G, H, I, h, n int32
	var u, v, i, j, e, J, w, x, f, K, o, y, z, d, c, A int32
	var b, g, L, N, B int32
	var O float64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch k - 43 {
	case 0, 2:
		goto i
	default:
	}
	if uint32((k-48)&255) < 10 {
		goto f
	}
	q = k
	r = l2
j:
	if q&255 != 46 {
		goto c
	}
	s = r + 1
	if uint32(l3) <= uint32(s) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((C-48)&255) {
		goto c
	}
f:
	D = Fn3092(m, l0, l1, l2+1, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(F)
	O = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(O)
	return D
c:
	t = l2 + 3
	if uint32(l3) < uint32(t) {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if G != 45 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if H != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 17
	return t
i:
	l = l2 + 1
	if uint32(l3) <= uint32(l) {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 10 <= uint32((p-48)&255) {
		q = p
		r = l
		goto j
	}
	goto f
g:
	return 0
d:
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto k
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	u = base.I32_extend8_s(n)
	if 0 <= u {
		goto l
	}
	d = 1
	c = Fn3083(m, h+12, l3)
	a = m.M
	if c == 2097151 {
		b = d
		goto a
	}
	if uint32(c) <= 12271 {
		goto m
	}
	if uint32(c) < 12289 {
		goto b
	}
	if uint32(c) <= 64975 {
		goto n
	}
	if uint32(c) < 65008 {
		goto b
	}
	if uint32(c) < 65534 {
		b = d
		goto a
	}
	if uint32(c-65536) < 1048576 {
		b = d
		goto a
	}
b:
	A = c - 8204
	if 53 <= uint32(A) {
		goto o
	}
	b = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(A)) % 64)))
a:
	m.G0 = h + 16
	if b&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 45
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	return l2 + B
k:
	b = 0
	goto a
l:
	if n != 92 {
		goto q
	}
	o = 1
	y = l2 + o
	if uint32(l3) <= uint32(y) {
		b = o
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 14 <= uint32(z) {
		b = o
		goto a
	}
	b = int32(base.Ui32(int32(3071)) >> (uint(z) % 32))
	goto a
q:
	if n != 45 {
		f = u
		goto e
	}
	v = l2 + 1
	if uint32(l3) <= uint32(v) {
		goto r
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	j = base.I32_extend8_s(i)
	if j < 0 {
		f = j
		goto e
	}
	if j == 45 {
		goto s
	}
	e = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))))
	if J == e {
		b = e
		goto a
	}
	if i == 0 {
		b = e
		goto a
	}
	if i != 92 {
		f = j
		goto e
	}
	w = l2 + 2
	if uint32(l3) <= uint32(w) {
		b = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 13 < uint32(x) {
		b = e
		goto a
	}
	if int32(1)<<(uint(x)%32)&13312 == 0 {
		b = e
		goto a
	}
	f = 92
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[39]))))
	b = base.B2i32(f == 0) | base.B2i32(K == 1)
	goto a
r:
	b = 0
	goto a
s:
	b = 1
	goto a
m:
	if uint32(c) <= 8191 {
		goto t
	}
	if uint32(c) < 8304 {
		goto b
	}
	if 4294964624 <= uint32(c-11264) {
		goto b
	}
	b = d
	goto a
t:
	if 894 < uint32(c) {
		b = d
		goto a
	}
	if 645 <= uint32(c-248) {
		goto b
	}
	b = d
	goto a
n:
	if 4294960896 <= uint32(c-63744) {
		goto b
	}
	b = d
	goto a
o:
	b = 0
	goto a
p:
	g = Fn3088(m, l0, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	if g == 0 {
		goto u
	}
	if uint32(l3) <= uint32(g) {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != 40 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	return g + 1
u:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	return g
}
func Fn3221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, w, k, x, l, n, o, p, e, d, f, b, g, q, h int32
	var y, i, r, s, t, u, v int32
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = x
	n = c
	o = j - k
	p = k
c:
	e = p
	d = l
	f = n
	b = o
a:
	if e == 0 {
		goto d
	}
	h = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = y | b<<8
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	if b&16777208 != 216 {
		v = i
		goto f
	}
	u = 220
	if b&u == u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if uint32(h) < uint32(l2) {
		goto h
	}
i:
	v = 3145727
f:
	return v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c
	n = w
	o = c
	p = 0
	goto c
j:
	e = 1
	d = g
	b = q
	goto a
h:
	e = 0
	f = h
	goto a
d:
	g = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(g) < uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto i
e:
	s = i - 56320
	if !(uint32(s) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + 1
		return 2097151
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	return t
g:
	return 2097151
}
func Fn3222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, w, k, x, l, n, o, p, e, d, f, g, h, q, i int32
	var y, b, r, s, t, u, v int32
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = x
	n = c
	o = j - k
	p = k
c:
	e = p
	d = l
	f = n
	g = o
a:
	if e == 0 {
		goto d
	}
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b = y<<8 + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	if b&-2048 != 55296 {
		v = b
		goto f
	}
	u = 56320
	if b&u == u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	if uint32(i) < uint32(l2) {
		goto h
	}
i:
	v = 3145727
f:
	return v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c
	n = w
	o = c
	p = 0
	goto c
j:
	e = 1
	d = h
	g = q
	goto a
h:
	e = 0
	f = i
	goto a
d:
	h = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(h) < uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto i
e:
	s = b - 56320
	if !(uint32(s) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + 1
		return 2097151
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	return t
g:
	return 2097151
}
func Fn3376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, d, e, o, b, x, p, y, q, f, r, s, g int32
	var h, t, c, z, u, A, v, i, w int32
	j = 60
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != j {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(s) < uint32(g+1) {
		goto c
	}
	v = j
	i = g
d:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + w
	return l1 + w
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	return l1
b:
	l = 33
	if k != l {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(n) < uint32(d+1) {
		goto h
	}
	q = l
	f = d
i:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2523
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + r
	return l1 + r
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = n - e + 4097
	b = Fn3535(m, e, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + o
	p = b + (d - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = y
	f = p
	goto i
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = s - h + 4097
	c = Fn3535(m, h, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + t
	u = c + (g - h)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = A
	i = u
	goto d
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, j, d, e, k, b, r, f, s, l, n, g, h, o, c, t int32
	var i, u, p, v int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q - 45 {
	case 0:
		goto b
	default:
	case 15:
		goto c
	case 17:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	return l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	return l1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(n) < uint32(g+1) {
		goto g
	}
	i = g
h:
	u = 60
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(u)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2561
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	return l1 + p
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(j) < uint32(d+1) {
		goto i
	}
	f = d
j:
	s = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + l
	return l1 + l
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = j - e + 4097
	b = Fn3535(m, e, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + k
	f = b + (d - e)
	goto j
a:
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = n - h + 4097
	c = Fn3535(m, h, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + o
	i = c + (g - h)
	goto h
}
func Fn3617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, j, w, k, x, g, y, z, l, n, A, o, p, q int32
	var r, B, s, f, C, t, D, h, E, c, F, G, d, e, H, u int32
	var I int32
	i = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	l = 1
	n = Fn9547(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		s = n
		goto c
	}
	o = g
	p = 9
	q = l
	r = 4
f:
	Fn9530(m, p, q, 0, r, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	f = s + 16
	C = Fn28022(m, f)
	a = m.M
	t = Fn3940(m, f, C)
	a = m.M
	if t == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if h != 0 {
		goto h
	}
i:
	c = 0
j:
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn8929(m, 0, 2, 9279763, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto f
	}
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	s = z
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9538(m, 1, 8684265, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
m:
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(I)
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E != 0 {
		c = h
		goto j
	}
	goto i
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F != 0 {
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, u, c, d)
	goto o
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, g, c, h, i, j, q, r, l, s, n, k, o, p, t, d int32
	var e, b int32
	a = 0
	if l1 == a {
		goto d
	}
	g = l0 + l1
	c = l0
	h = a
e:
	i = c + 1
	j = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	if j == 27 {
		goto f
	}
	k = base.I32_extend8_s(j)
	if k&-2 == 14 {
		b = a
		goto a
	}
	if h != 3 {
		goto c
	}
	if 93 < uint32((k-33)&255) {
		goto c
	}
	if i == g {
		b = a
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(f, uint32(c)+1)))
	if 93 < uint32((o-33)&255) {
		b = a
		goto a
	}
	p = j*94 + o - 3102
	if 7840 < uint32(p) {
		b = a
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(f, uint32(p<<1)+uint32(_consts[40]))))
	if t == 0 {
		b = a
		goto a
	}
	d = c + 2
	e = 3
b:
	if uint32(d) < uint32(g) {
		c = d
		h = e
		goto e
	}
	b = base.B2i32(e == 0)
a:
	return b
d:
	return 1
f:
	if g-i < 2 {
		b = a
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(f, uint32(c)+1)))
	switch q - 36 {
	case 0:
		goto g
	default:
		b = a
		goto a
	case 4:
	}
	s = int32(*(*uint8)(unsafe.Add(f, uint32(c)+2)))
	n = c + 3
	switch s - 66 {
	case 0:
		goto h
	default:
		b = a
		goto a
	case 8:
		d = n
		e = 1
		goto b
	}
g:
	r = int32(*(*uint8)(unsafe.Add(f, uint32(c)+2)))
	if r&253 != 64 {
		b = a
		goto a
	}
	l = 3
	d = c + l
	e = l
	goto b
h:
	d = n
	e = 0
	goto b
c:
	if k < 0 {
		b = a
		goto a
	}
	d = i
	e = h
	goto b
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, e, j, k, l, n, o, p, q, r, g, s, t, u int32
	var v, w, x, h, i, y, z, A, B, C, D, E, F, G, H, I int32
	var J, b, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d != 1 {
		goto c
	}
	if c == 63 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 63
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	b = I
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = K + 1
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	switch d - 1 {
	case 0:
		goto d
	case 1:
	case 2:
		goto e
	default:
		b = 0
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l0 != -1 {
		goto f
	}
	F = m.T0[h].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = F
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l0 != -1 {
		goto g
	}
	w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
	goto a
g:
	e = -1
	j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 38, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 35, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		b = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 120, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = e
		goto a
	}
	g = Fn3933(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g < 0 {
		b = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 59, l1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u >> 31
		goto a
	}
b:
	return 0
f:
	i = -1
	y = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 85, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y < 0 {
		b = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 43, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 0 {
		b = i
		goto a
	}
	D = Fn3933(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = D
	goto a
}
func Fn3972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, h, q, i, r, s, e, f, t int32
	var u, v, w, x, y, z, d, A, B, C, D, j, E, F, G, H int32
	var I int32
	_ = H
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9566(m, k, g, 8719932, c+-32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if uint32(B) <= uint32(h) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if q == 8 {
		goto i
	}
	i = 2
j:
	Fn9538(m, i, 9212670, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D == 8 {
		goto k
	}
	j = 2
l:
	Fn9538(m, j, 8482156, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	j = 1
	goto l
}
func Fn4000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, c, d, r, s, t, u, v int32
	var w, x, f, y, g, z, A, h, B, C, D, E, F, G, i int32
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 72
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9566(m, k, e, 8533331, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(u) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f < 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+76))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, f, B, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	i = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b + 80
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11878(m, 0, 8916315, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y == 8 {
		goto j
	}
	g = 2
k:
	Fn9538(m, g, 9212670, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	g = 1
	goto k
h:
	i = 2
	goto i
}
func Fn4001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, q, e, f, r, s, t, u, v int32
	var w, x, y, h, z, A, B, i, C, D, j int32
	var d int64
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9566(m, k, g, 9069318, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+88))
	d = m.T0[A].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == -1 {
		goto g
	}
	if uint64(d) <= 2147483646 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	i = Fn11854(m, 0, 8429447, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11878(m, 0, 8916315, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(d)
	goto b
i:
	j = 6
	goto j
}
func Fn4059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, d, e, s, t, u, v, w int32
	var x, y, h, i, z, A, B, C, D, E, F, f, G, c, H, I int32
	var j, J int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if n == 8 {
		goto d
	}
	g = 0
e:
	p = Fn9566(m, l, g, 9069318, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+104))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11878(m, 0, 8916315, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	c = Fn9498(m, 1, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	j = Fn4122(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(j-8))) = c
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = Fn4108(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	goto c
	goto c
}
func Fn4122(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, bh, n, bi, o, bj, Z, aa, bk, e, ab, bl, bm, G, H, bn int32
	var ac, I, ad, p, q, bo, ae, bp, bq, af, J, ag, K, r, br, ah int32
	var L, bs, ai, s, N, bt, aj, bu, bv, ak, t, al, bw, f, g, am int32
	var bx, O, an, ao, by, ap, bz, aq, ar, as, u, at, v, au, av, aw int32
	var ax, ay, az, b, c, aA, aB, aC, aD, aE, aF, aG, aH, aI, h, bA int32
	var aJ, bB, P, Q, aK, aL, aM, w, aN, x, aO, aP, i, bC, aQ, bD int32
	var R, S, aR, aS, aT, y, aU, z, aV, aW, j, bE, aX, bF, T, U int32
	var aY, aZ, a0, A, a1, B, a2, a3, k, bG, a4, bH, V, W, a5, a6 int32
	var a7, C, a8, D, a9, l, bI, ba, bJ, X, Y, bb, bc, bd, E, be int32
	var F, bf, d int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	_, _ = bk, bl
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn9490(m, (bg-int32(uint32(bh^-1)>>30)&1)<<4+56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	o = l0
m:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bj != 1 {
		goto n
	}
o:
	aa = 0
	bk = 25540312
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == aa {
		goto p
	}
	G = ab
q:
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	bn = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = *(*int32)(unsafe.Add(a, uint32(H+(bn|G)<<2)))
	if ac == -1 {
		goto r
	}
	I = ac + H
	ad = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ad == e {
		K = I
		goto j
	}
	p = I
	q = ad
s:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bo != G {
		goto b
	}
	if q == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != bp {
		goto b
	}
	bq = Fn28009(m, q+16, e+16, ae)
	a = m.M
	if bq == 0 {
		K = p
		goto j
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if af == -1 {
		goto t
	}
	J = af + H
	ag = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ag != e {
		p = J
		q = ag
		goto s
	}
	K = J
j:
	r = K
k:
	if r != 0 {
		goto u
	}
	ah = aa
v:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	L = n + 8
	Fn11602(m, L, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto i
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == ai {
		goto c
	}
	N = n + 40
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bt&2 == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aj == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, _consts[46]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+aj)))
	ak = bv
w:
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = t + s<<4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bw != 1 {
		goto x
	}
	as = s & 3
	if as != 0 {
		goto y
	}
	ay = N
	az = t
z:
	if uint32((s-1)&268435455) < 3 {
		goto c
	}
	b = ay
	c = az
A:
	bM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	aA = 24
	bO = *(*int64)(unsafe.Add(a, uint32(c+aA)))
	*(*int64)(unsafe.Add(a, uint32(b+aA))) = bO
	aB = 16
	bP = *(*int64)(unsafe.Add(a, uint32(c+aB)))
	*(*int64)(unsafe.Add(a, uint32(b+aB))) = bP
	aC = 40
	bQ = *(*int64)(unsafe.Add(a, uint32(c+aC)))
	*(*int64)(unsafe.Add(a, uint32(b+aC))) = bQ
	aD = 32
	bR = *(*int64)(unsafe.Add(a, uint32(c+aD)))
	*(*int64)(unsafe.Add(a, uint32(b+aD))) = bR
	aE = 48
	bS = *(*int64)(unsafe.Add(a, uint32(c+aE)))
	*(*int64)(unsafe.Add(a, uint32(b+aE))) = bS
	aF = 56
	bT = *(*int64)(unsafe.Add(a, uint32(c+aF)))
	*(*int64)(unsafe.Add(a, uint32(b+aF))) = bT
	aG = -64
	aH = c - aG
	if aH != al {
		b = b - aG
		c = aH
		goto A
	}
c:
	aI = 25540360
	h = *(*int32)(unsafe.Add(a, _consts[47]))
	if l0 == h {
		d = aI
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bA&1 != 0 {
		goto B
	}
	aM = l0
C:
	w = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = base.B2i32(w == h)
	if w == h {
		x = aN
		goto d
	}
	if w != 0 {
		aM = w
		goto C
	}
	x = aN
d:
	aO = x
D:
	if aO != 0 {
		d = aI
		goto a
	}
	aP = 25540468
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	if l0 == i {
		d = aP
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bC&1 != 0 {
		goto E
	}
	aT = l0
F:
	y = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(y == i)
	if y == i {
		z = aU
		goto e
	}
	if y != 0 {
		aT = y
		goto F
	}
	z = aU
e:
	aV = z
G:
	if aV != 0 {
		d = aP
		goto a
	}
	aW = 25540576
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	if l0 == j {
		d = aW
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bE&1 != 0 {
		goto H
	}
	a0 = l0
I:
	A = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = base.B2i32(A == j)
	if A == j {
		B = a1
		goto f
	}
	if A != 0 {
		a0 = A
		goto I
	}
	B = a1
f:
	a2 = B
J:
	if a2 != 0 {
		d = aW
		goto a
	}
	a3 = 25540684
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	if l0 == k {
		d = a3
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bG&1 != 0 {
		goto K
	}
	a7 = l0
L:
	C = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = base.B2i32(C == k)
	if C == k {
		D = a8
		goto g
	}
	if C != 0 {
		a7 = C
		goto L
	}
	D = a8
g:
	a9 = D
M:
	if a9 != 0 {
		d = a3
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	if l != l0 {
		goto N
	}
O:
	d = 25540792
a:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = d
	return L
i:
	return 0
n:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Z != 0 {
		o = Z
		goto m
	}
	goto o
p:
	bl = Fn11774(m, e)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = bm
	goto q
r:
	r = 0
	goto k
t:
	r = 0
	goto k
u:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = br
	goto v
l:
	ak = l0 + 32
	goto w
x:
	f = N
	g = t
P:
	am = 4
	bx = *(*int32)(unsafe.Add(a, uint32(g+am)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	an = 8
	ao = *(*int32)(unsafe.Add(a, uint32(g+an)))
	*(*int32)(unsafe.Add(a, uint32(f+an))) = ao
	*(*int32)(unsafe.Add(a, uint32(f+am))) = bx
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if ao&65280 != 0 {
		goto Q
	}
R:
	ap = 12
	bz = *(*int32)(unsafe.Add(a, uint32(g+ap)))
	*(*int32)(unsafe.Add(a, uint32(f+ap))) = bz
	aq = 16
	ar = g + aq
	if ar != al {
		f = f + aq
		g = ar
		goto P
	}
	goto c
Q:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = by + 1
	goto R
y:
	u = N
	at = as
	v = t
S:
	bK = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bL
	au = 16
	av = u + au
	aw = v + au
	ax = at - 1
	if ax != 0 {
		u = av
		at = ax
		v = aw
		goto S
	}
	ay = av
	az = aw
	goto z
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aJ == 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	P = bB
	Q = aJ - 1
U:
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	aL = base.B2i32(aK == h)
	if aK == h {
		x = aL
		goto d
	}
	if Q != 0 {
		P = P + 4
		Q = Q - 1
		goto U
	}
	x = aL
	goto d
T:
	aO = 0
	goto D
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aQ == 0 {
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	R = bD
	S = aQ - 1
W:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = base.B2i32(aR == i)
	if aR == i {
		z = aS
		goto e
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto W
	}
	z = aS
	goto e
V:
	aV = 0
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aX == 0 {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	T = bF
	U = aX - 1
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = base.B2i32(aY == j)
	if aY == j {
		B = aZ
		goto f
	}
	if U != 0 {
		T = T + 4
		U = U - 1
		goto Y
	}
	B = aZ
	goto f
X:
	a2 = 0
	goto J
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if a4 == 0 {
		goto Z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	V = bH
	W = a4 - 1
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	a6 = base.B2i32(a5 == k)
	if a5 == k {
		D = a6
		goto g
	}
	if W != 0 {
		V = V + 4
		W = W - 1
		goto aa
	}
	D = a6
	goto g
Z:
	a9 = 0
	goto M
N:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bI&1 != 0 {
		goto ab
	}
	bd = l0
ac:
	E = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = base.B2i32(E == l)
	if E == l {
		F = be
		goto h
	}
	if E != 0 {
		bd = E
		goto ac
	}
	F = be
h:
	bf = F
ad:
	if bf == 0 {
		d = 25540896
		goto a
	}
	goto O
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if ba == 0 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	X = bJ
	Y = ba - 1
af:
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = base.B2i32(bb == l)
	if bb == l {
		F = bc
		goto h
	}
	if Y != 0 {
		X = X + 4
		Y = Y - 1
		goto af
	}
	F = bc
	goto h
ae:
	bf = 0
	goto ad
}
func Fn4124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, l, H, I, af, ag, n, o, ah, J, p, K, d, e, ai int32
	var L, aj, ak, N, q, O, r, s, P, t, Q, al, am, u, v, an int32
	var R, w, S, f, g, ao, T, ap, aq, U, x, V, y, h, ar, as int32
	var at, au, W, av, z, aw, ax, ay, A, X, az, aA, B, C, aB, Y int32
	var D, Z, i, j, aC, aa, aD, aE, ab, E, ac, F, k, aF, aG, aH int32
	var aI, ad, aJ, G, aK, aL, aM, aN, c int32
	_, _, _ = af, al, az
	ae = m.G0
	b = ae - 16
	m.G0 = b
	l = l0 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto p
	}
	n = I
q:
	o = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(o+(ah|n)<<2)))
	if J == -1 {
		goto r
	}
	p = J + o
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if K == l1 {
		r = p
		goto f
	}
	d = p
	e = K
s:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai != n {
		goto c
	}
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if L != aj {
		goto c
	}
	ak = Fn28009(m, e+16, l1+16, L)
	a = m.M
	if ak == 0 {
		r = d
		goto f
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N == -1 {
		goto t
	}
	q = N + o
	O = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if O != l1 {
		d = q
		e = O
		goto s
	}
	r = q
f:
	s = r
g:
	if s != 0 {
		goto u
	}
	aM = Fn11592(m, l0, l1, l2, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = base.B2i32(aM != 0)
b:
	m.G0 = b + 16
	return c
p:
	af = Fn11774(m, l1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ag
	goto q
r:
	s = 0
	goto g
t:
	s = 0
	goto g
u:
	P = 1
	switch l2 - P {
	case 0:
		goto v
	case 1:
		c = P
		goto b
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto w
	}
	B = X
x:
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C+(aB|B)<<2)))
	if Y == -1 {
		goto y
	}
	D = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z == l1 {
		F = D
		goto i
	}
	i = D
	j = Z
z:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aC != B {
		goto d
	}
	if j == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != aD {
		goto d
	}
	aE = Fn28009(m, j+16, l1+16, aa)
	a = m.M
	if aE == 0 {
		F = i
		goto i
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == -1 {
		goto A
	}
	E = ab + C
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac != l1 {
		i = E
		j = ac
		goto z
	}
	F = E
i:
	k = F
j:
	if k == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l0-8, b, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto B
	}
	c = 0
	goto b
v:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		goto C
	}
	u = Q
D:
	v = *(*int32)(unsafe.Add(a, uint32(t)+16))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	R = *(*int32)(unsafe.Add(a, uint32(v+(an|u)<<2)))
	if R == -1 {
		goto E
	}
	w = R + v
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S == l1 {
		y = w
		goto l
	}
	f = w
	g = S
F:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ao != u {
		goto e
	}
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != ap {
		goto e
	}
	aq = Fn28009(m, g+16, l1+16, T)
	a = m.M
	if aq == 0 {
		y = f
		goto l
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U == -1 {
		goto G
	}
	x = U + v
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V != l1 {
		f = x
		g = V
		goto F
	}
	y = x
l:
	h = y
m:
	if h == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0-8, b, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto H
	}
	c = 0
	goto b
n:
	aw = Fn11668(m, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn11805(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = aw
	goto b
H:
	z = b
	goto n
k:
	W = Fn11558(m, l0, l1, 3, l3, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if W != 25638056 {
		z = W
		goto n
	}
	c = 0
	goto b
C:
	al = Fn11774(m, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = am
	goto D
E:
	h = 0
	goto m
G:
	h = 0
	goto m
a:
	return 0
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	Fn11805(m, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = base.B2i32(aK != 1)
	goto b
B:
	G = b
	goto o
h:
	ad = Fn11558(m, l0, l1, 3, l3, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ad != 25638056 {
		G = ad
		goto o
	}
	c = 0
	goto b
w:
	az = Fn11774(m, l1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = aA
	goto x
y:
	k = 0
	goto j
A:
	k = 0
	goto j
}
func Fn4205(m *base.Module, l0 int32) {
	a := m.M
	var t, u, f, v, g, h, w, x, y, z, A, c, i, B, d, j int32
	var k, l, C, n, o, D, p, E, e, q, F, G, H, r, I, b int32
	var J, K, s, L int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 2 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&128 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+264)))
	if A != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[50]))
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i <= 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	d = B
	j = i
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(l0) < uint32(l) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(l+C) <= uint32(l0) {
		goto e
	}
	o = 1
h:
	if o == 0 {
		goto c
	}
	Fn4236(m, l0, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
a:
	return
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if u&2 == 0 {
		goto a
	}
	f = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if f == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v
j:
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	w = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(h)+288)) = w + 96
	Fn4236(m, l0, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
i:
	g = 0
	goto j
b:
	return
c:
	p = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if p == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	e = E
l:
	if e == 0 {
		goto m
	}
	r = Fn11333(m, 25545976, base.I32_rotl(e+8, int32(29)))
	a = m.M
	if r == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	b = I
o:
	if b == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
d:
	o = 0
	goto h
e:
	n = j - 1
	if n != 0 {
		d = d + 4
		j = n
		goto g
	}
	goto d
k:
	e = 0
	goto l
m:
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	F = *(*int32)(unsafe.Add(a, uint32(q)+288))
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = F + 160
	Fn4209(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn4236(m, l0, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return
n:
	b = 0
	goto o
}
func Fn4345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, c, s, g, t, u, b, e, v, w, h, x, y, z, A int32
	var B, i, d, C, j, D, E, F, G, H, I, J, K, k, L, N int32
	var O, l, n, o, p, q, P int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(u-8)))
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	h = 1
	x = Fn9553(m, e, c+12, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		n = e
		o = 9
		p = h
		goto b
	}
g:
	z = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto j
	}
	k = 2
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = Fn4334(m, b, L, l0 - -64, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
c:
	m.G0 = c + 16
	return
b:
	q = 0
	Fn9530(m, o, p, q, q, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
e:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		n = f
		o = 1
		p = f
		goto b
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	goto g
h:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == i {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&-1008 != 0 {
		goto d
	}
	Fn11215(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto i
m:
	Fn11600(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	l = 3
	goto l
}
func Fn4393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, e, l, n, c, g, o, p, q, r, d, s, h, t, b, i int32
	var u, j, v, w, x, y, z, A, B, C, D, E, f, F, G, H int32
	var I, J, K, L, N, O, P int32
	k = m.G0
	e = k - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = c - 24
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto f
	}
	d = c - 74
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s&16 != 0 {
		goto g
	}
	b = c - 88
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if u == 0 {
		goto c
	}
	f = c - 80
	F = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+40))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto h
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	P = O & 65534
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = e + 16
	return
e:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 16
	Fn11878(m, 0, 8895041, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	h = 0
	Fn11878(m, h, 8760074, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if A != 0 {
		goto i
	}
j:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	E = D & 65534
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	B = Fn4392(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	goto j
h:
	K = Fn28015(m, f, 9211274)
	a = m.M
	if K != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4332(m, L, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, c, b, w, x, y, z, A, e, B, C, p, D, f, g, h int32
	var i, E, j, k, l, q, r, s, n, t, o, u, F, d int32
	var G, H int64
	v = m.G0
	c = v - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 11 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if G^8247308598697620849|(H^7453010373643565426) != 0 {
		goto d
	}
	x = Fn11558(m, b+88, l1, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	m.G0 = c + 16
	return d
d:
	z = Fn11703(m, l1, c+12, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 4 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p <= 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = D
	g = 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == l1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == E {
		goto i
	}
j:
	u = g + 1
	if p != u {
		f = f + 12
		g = u
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	d = l4
	goto c
a:
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B <= e {
		goto b
	}
	Fn4373(m, b, l4, e, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = l4
	goto c
k:
	Fn4373(m, b, l4, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l4 != 0 {
		d = l4
		goto c
	}
	goto b
e:
	goto k
i:
	j = 0
	if i == j {
		o = j
		goto f
	}
	k = h + 16
	l = l1 + 16
	q = i
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto m
	}
	o = r - s
f:
	if o == 0 {
		goto e
	}
	goto j
m:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto l
	}
	o = j
	goto f
}
func Fn4500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, q, k, r, c, d, s, l, t, i, u, v, w, f, g int32
	var x, e, n, o, y, p, z, h, A, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = Fn27181(m, j, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn28022(m, k)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto d
	}
e:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(t)
	i = q + l1*12
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = Fn27185(m, u, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	if f == g {
		h = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = 0
	if base.B2i32(l1 < n)&base.B2i32(o <= l1) == o {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p == 0 {
		h = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p+l1*28)+24))
	h = z
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = Fn27184(m, A, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(D+l1<<2))) = B
	return 1
c:
	return 0
a:
	return 0
d:
	base.MemoryCopy(m, l, k, c)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n - 1
	Fn27145(m, f+100, 8954085, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = g
	goto b
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, c, p, q, r, b, f, s, g, t, u int32
	var v, h, w, x, y, z, A, d, B, C, D, e int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if i == 2 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if b != 0 {
		goto d
	}
e:
	h = Fn9188(m, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	d = 2
	B = A | d
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(B)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	D = C | d
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
g:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	k = Fn9255(m, j, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
		o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
		c = 2
		p = o | c
		*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(p)
		q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
		r = q | c
		*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(r)
		*(*int32)(unsafe.Add(a, uint32(l1)+72)) = c
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 438
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
		goto g
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	v = u << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(v)
	goto e
h:
	Fn28045(m, b)
	a = m.M
	goto b
f:
	x = Fn9499(m, 8832312)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	return -1
}
func Fn4972(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var e, k, t, d, f, u, l, n, v, g, o, w, c int64
	var x, b, p, q, h, y, z, A, B, r, i, j, C, D, E, F int32
	var s, G, H int32
	e = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	k = e
d:
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, b+16, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A != 0 {
		c = e
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = t<<(uint(base.I64_extend_i32_u(h<<3))%64) | k
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = B + h
	if uint32(r) < 8 {
		h = r
		k = d
		goto d
	}
	if l1 == -1 {
		goto e
	}
	f = l1 + 1
	if f&l1 == 0 {
		goto f
	}
	u = base.I64_rem_u_s(int64(-1), f)
	l = -2 - u
	if uint64(d) <= uint64(l) {
		o = d
		goto c
	}
	i = 1
g:
	j = 0
	n = 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, b+16, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
		c = e
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	g = v<<(uint(base.I64_extend_i32_u(j<<3))%64) | n
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = F + j
	if uint32(s) < 8 {
		j = s
		n = g
		goto h
	}
	if uint64(g) <= uint64(l) {
		o = g
		goto c
	}
	if i != 50 {
		i = i + 1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 50
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn11878(m, G, 8501934, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = e
a:
	m.G0 = b + 32
	return c
b:
	return 0
e:
	c = d
	goto a
f:
	c = l1 & d
	goto a
c:
	w = base.I64_rem_u_s(o, f)
	c = w
	goto a
}
func Fn4982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, b, s, t, u, k, v, w, x, y, c, d, l, e int32
	var f, n, g, h, i, o int32
	var z, A, j int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if s == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	k = 8
	v = Fn4941(m, b+k, k, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto d
	}
	A = Fn4980(m, 25547750)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = A
e:
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(y)
	c = base.I32_wrap_i64(j)
	d = base.I32_wrap_i64(int64(uint64(j) >> 32))
f:
	l = base.I32_div_s(d, int32(52774))
	e = (d+l*-52774)*40692 + l*-3791
	if e < 0 {
		goto g
	}
	f = e
h:
	*(*int32)(unsafe.Add(a, _consts[56])) = f
	n = base.I32_div_s(c, int32(53668))
	g = (n*-53668+c)*40014 + n*-12211
	if g < 0 {
		goto i
	}
	h = g
j:
	*(*int32)(unsafe.Add(a, _consts[55])) = h
	m.G0 = b + 16
	i = h - f
	if i <= 0 {
		goto k
	}
	o = i
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(o)), float64(4.656613e-10))
	return
b:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	c = t
	d = u
	goto f
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = z
	goto e
g:
	f = e + 2147483399
	goto h
i:
	h = g + 2147483563
	goto j
k:
	o = i + 2147483562
	goto l
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, u, b, j, v, e, w, x, k, l, y, n, o, p, q, r int32
	var s, z, f, g, h, i, A, c, B, C, D, E, F, G, t int32
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto f
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	f = e
	g = k
	h = 4
	i = 9
d:
	Fn9530(m, i, g, 0, h, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = -1
h:
	m.G0 = b + 16
	return t
b:
	Fn5445(m, b, c|2, 9131594, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn5486(m, b, n, l1, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn5483(m, b, l0 - -64, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	t = 0
	goto h
j:
	c = base.B2i32(s != 0)
	goto b
k:
	c = 0
	goto b
f:
	Fn9529(m, 2, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = d
		g = d
		h = d
		i = 1
		goto d
	}
a:
	return 0
c:
	if j == 2 {
		c = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if o == 3 {
		c = 1
		goto b
	}
	p = 2
	if o == p {
		goto k
	}
	q = 3
	r = l0 + 80
	s = Fn9550(m, r, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if s != 2 {
		goto j
	}
	f = r
	g = q
	h = p
	i = 9
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	n = x
	goto c
i:
	Fn5446(m, b, 9017890, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, b, j, w, e, x, y, k, l, z, n, o, p, q, r int32
	var s, A, f, g, h, i, B, d, C, D, E, t, F, G, u int32
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto e
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto f
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	f = e
	g = k
	h = 4
	i = 9
d:
	Fn9530(m, i, g, 0, h, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = -1
g:
	m.G0 = b + 16
	return u
b:
	Fn5445(m, b, 2, 9053844, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn5486(m, b, n, l1, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn5483(m, b, l0 - -64, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	t = -559038242
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	u = c
	goto g
j:
	d = base.B2i32(s != 0)
	goto b
k:
	d = 0
	goto b
e:
	Fn9529(m, 2, 3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = c
		g = c
		h = c
		i = 1
		goto d
	}
a:
	return 0
c:
	if j == 2 {
		d = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if o == 3 {
		d = 1
		goto b
	}
	p = 2
	if o == p {
		goto k
	}
	q = 3
	r = l0 + 80
	s = Fn9550(m, r, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if s != 2 {
		goto j
	}
	f = r
	g = q
	h = p
	i = 9
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = y
	goto c
h:
	t = 0
	goto i
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, f, v, w, c, g, h int32
	var x, d, y, z, A, B, C, i, j, k, D, E, F, G, e int32
	var H int64
	_ = F
	l = m.G0
	b = l - 48
	m.G0 = b
	n = Fn5461(m, l2, b+44)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto c
	}
d:
	Fn11320(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9487(m, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if t == 0 {
		goto e
	}
	Fn9593(m, l3, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 48
	return e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if D == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = Fn11309(m, E, b+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	e = 0
	goto b
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == q {
		goto f
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	c = w
	g = f
k:
	h = c + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != 0 {
		goto l
	}
m:
	k = g - 1
	if k != 0 {
		c = c + (v<<1&8 ^ 24)
		g = k
		goto k
	}
	goto h
l:
	d = Fn5463(m, l2, b+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	i = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = i
o:
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5464(m, l2, d, z, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = C
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4
	goto j
}
func Fn5574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, h, i, j, k, l, d, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, f, E int32
	var F, G int64
	c = m.G0
	b = c + -64
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g != 1 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967336
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9192670
	h = Fn5476(m, l0, 0, c+-4, 9136418, 9040108, c+-32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = Fn5451(m, l0, j, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto c
	}
	d = Fn5463(m, l0, c+-8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	Fn9443(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 1 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967391
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 8885191
	t = Fn5476(m, l0, 0, c+-4, 9084379, 9040108, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = Fn5451(m, l0, v, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto d
	}
	e = Fn5463(m, l0, c+-8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(z)
	Fn9443(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 1 {
		goto b
	}
	f = 0
	Fn8929(m, f, 2, 8723846, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
}
func Fn5602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, e, p, q, f, r, s, c, t, u, g, v int32
	var h, d, i, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var j, J, K int32
	_ = H
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	if n == 8 {
		goto d
	}
	e = 0
e:
	p = Fn9566(m, l, e, 9069318, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 8 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if c == 0 {
		goto b
	}
	t = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if g == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto c
	}
	h = 0
	d = h
	i = h
f:
	w = Fn11261(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+d+4)))
	Fn9577(m, b+8, 8418710, 5, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+80))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+d)))
	Fn9577(m, b+8, 8784536, 5, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11308(m, G, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) < uint32(K) {
		d = d + 8
		i = j
		goto f
	}
c:
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	e = l0 + 16
	goto e
a:
	return
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, d, f, n, o, p, q, r, s, g, t, h, u int32
	var v, w, x, y, z, A, c, B, e, C, i, D, E, F, G, H int32
	var I int64
	_ = G
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = n
	o = *(*int32)(unsafe.Add(a, uint32(f)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	q = Fn5525(m, d, p, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+120)))
	if A != 1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[60])))
	G = Fn11308(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto f
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 10 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if i&65280 != 0 {
		goto h
	}
i:
	Fn11805(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	goto i
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, c, r, d, s, e, t int32
	var u, v, w, x, y, f, z, g, A, B, C, D, E int32
	var F, G, H int64
	_ = w
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[61])))
	if i != 42 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	if F < 0 {
		goto b
	}
	j = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	n = Fn5534(m, l, b, G)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if y == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D != 1 {
		goto e
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+120)))
	if q != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[60])))
	w = Fn11308(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if e&65280 != 0 {
		goto h
	}
i:
	Fn11805(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn6019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, e, u, g, v, w, h, x, y, i, z, j, A int32
	var B, k, l, n, c, C, o, D, E, F, f, p, d, G, H, q int32
	_ = E
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if u == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if y == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-32)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if j == 0 {
		goto a
	}
	A = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, b+12, b+8, b+4, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		goto e
	}
	c = l
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C&268435456 != 0 {
		goto g
	}
	o = 25551368
h:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = Fn9574(m, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f-16))) = c
	*(*int32)(unsafe.Add(a, uint32(f-12))) = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = q
a:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	if v == w {
		goto a
	}
	goto l
e:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if n == 0 {
		goto a
	}
	c = n
	goto f
g:
	o = 25551364
	goto h
i:
	q = 6
	goto j
}
func Fn6243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, S, s, t, T, U, u, V, W, X, v, w, Y, d, x int32
	var Z, g, aa, y, h, z, A, k, B, l, e, f, n, ab, ac, C int32
	var D, E, i, j, ad, ae, af, b, F, ag, G, H, I, o, p, J int32
	var ah, K, ai, L, q, N, r, aj, c, ak, al, am, O, P int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if s == 0 {
		goto j
	}
	W = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if w == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = Y
	x = w * 24
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if Z == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aa != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+324))
	if y == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(s)+20))
	k = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if B == k {
		i = A
		j = k
		goto c
	}
	l = z + 1
	e = A
	f = B
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 0 {
		goto m
	}
	if f == n {
		goto e
	}
	ab = Fn27873(m, f)
	a = m.M
	ac = Fn27873(m, n)
	a = m.M
	if ab == ac {
		goto e
	}
	i = e
	j = f
c:
	ad = Fn27873(m, j)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = Fn27873(m, ae)
	a = m.M
	if ad-af != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if b != ag {
		c = h
		goto f
	}
	G = 16
	H = F + G
	I = h + G
	if H == I {
		goto n
	}
	if b == 0 {
		goto g
	}
	o = H
	p = I
	J = b
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[64]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[64]))))
	if K == L {
		goto p
	}
	r = K - L
h:
	if r != 0 {
		c = h
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aj
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 == 0 {
		goto q
	}
r:
	Fn9596(m, l1, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
a:
	O = 24
	P = x - O
	if P != 0 {
		d = d + O
		x = P
		goto k
	}
d:
	return
i:
	Fn9528(m)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
b:
	return
j:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t != 0 {
		goto s
	}
t:
	u = 0
	Fn11878(m, u, 8491231, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	return
s:
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	if T == U {
		goto d
	}
	goto t
u:
	i = D
	j = k
	goto c
m:
	i = e
	j = f
	goto c
e:
	C = 1
	D = e + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E != 0 {
		l = l + C
		e = D
		f = E
		goto l
	}
	goto u
n:
	r = 0
	goto h
g:
	r = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto h
p:
	q = 1
	N = J - q
	if N != 0 {
		o = o + q
		p = p + q
		J = N
		goto o
	}
	goto g
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	goto r
}
func Fn6494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, e, w, g, x, y, d int32
	var z, j, b, A, h, f, B, i, C, D, E, k, F, G, H, I int32
	var J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	_ = J
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9565(m, o, 8580701, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 32 {
		goto d
	}
	e = Fn9471(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = m.G0
	d = y + -64
	m.G0 = d
	z = m.G0
	j = 208
	b = z - j
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	N = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn27422(m, b, x, 32)
	a = m.M
	Fn27424(m, b, d)
	a = m.M
	m.G0 = b + j
	V = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	A = m.G0
	h = A - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	f = 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(B+f))) = uint8(i)
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+f+1))) = uint8(i)
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(D+f+2))) = uint8(i)
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+f+3))) = uint8(i)
	k = f + 4
	if 64 != k {
		f = k
		goto e
	}
	F = Fn27510(m, e+48, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = d - -64
	if F != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(L)
b:
	m.G0 = c + 16
	return
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6481(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, u, 1, 8749957, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	Fn9443(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	J = Fn9987(m, I, 8591181, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, f, s, t, d, u, v, w, g, h int32
	var i, j, e, c, x, y, z, A, B, C, D, k int32
	_, _ = v, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	o = Fn9565(m, n, 8703352, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f&-7 != 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 3221225447 <= uint32(d) {
		goto e
	}
	g = base.I32_div_u_s(d, int32(3))
	h = g*-3 + d
	if f&2 != 0 {
		goto f
	}
	i = 4
g:
	if h&3 != 0 {
		goto h
	}
	j = 0
i:
	e = j + g<<2
	c = Fn9490(m, e&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = Fn27544(m, c+16, e+1, y, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D&64 != 0 {
		goto j
	}
	k = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6481(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, s, 2, 8605833, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	v = Fn9987(m, u, 8424513, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = h + 1
	goto g
h:
	j = i
	goto i
j:
	k = 6
	goto k
}
func Fn6587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[74]))
	v = Fn9574(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2148(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9530(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9529(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9553(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2148(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, z, 1, 8772612, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	v = Fn9574(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2148(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9530(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9529(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9553(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2148(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, z, 1, 8772612, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	v = Fn9574(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2148(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9530(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9529(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9553(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2148(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, z, 1, 8772612, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	v = Fn9574(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2148(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9530(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9529(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9553(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2148(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, z, 1, 8772612, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, b, d, k, l, n, e, o, p, q, f, g, r, s, t int32
	var h, u, i, v, w, x int32
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	l = Fn9565(m, k, 9031684, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto c
	}
	f = 44
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto e
	}
	h = 34
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn7442(m, u, 3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == -500 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d-4056))) = i
	*(*uint8)(unsafe.Add(a, uint32(d-4059))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d-4060))) = uint8(f)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 1 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		f = q
		goto d
	}
	Fn9538(m, 1, 8602337, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 1 {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = t
		goto f
	}
	Fn9538(m, 2, 8602337, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d-4052))) = uint8(x)
	goto h
}
func Fn6847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, c, r, h, s, t, u, i, v, w, d, x, e int32
	var y, z, A, B, C, j, D, f, g, k, l, E, F, G, n, H int32
	var I, J int32
	_ = E
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c-24)))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(s) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		d = i
		goto b
	}
	v = Fn11542(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
b:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = Fn11264(m, x+2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11328(m, e, d, 1894)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6891(m, B, 8537559, 5, e, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if h != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6891(m, I, 8441400, 6, e, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
g:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto g
	}
a:
	return
d:
	t = Fn11503(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
e:
	f = h
	g = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = f + 8
	E = Fn11310(m, j, g, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if G != 0 {
		goto i
	}
j:
	if k != 0 {
		f = k
		g = g + 1
		goto h
	}
	goto f
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	goto j
}
func Fn7017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, f, I, s, J, K, L, N, O, P, Q, g int32
	var R, t, S, u, e, j, h, T, k, l, d, v, n, w, o, x int32
	var p, y, z, A, q, U, B, r, C, D, i, V, c, W, X, Y int32
	var Z, aa int32
	_, _, _ = P, X, Z
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	G = Fn9565(m, F, 8389924, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if I == -1 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f-39))))
	if K&1 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if R != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(f-16)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j <= 47 {
		goto i
	}
j:
	k = e + 16
	l = b + 44
	d = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = base.B2i32(v == 45)
	w = k + n
	o = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		c = d
		goto a
	}
	x = h - n
	if 10 < x {
		c = d
		goto a
	}
	if base.B2i32(x == 10)&base.B2i32(51 <= o) != 0 {
		c = d
		goto a
	}
	p = o - 48
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if v == 45 {
		goto k
	}
	y = 1
l:
	if h != y {
		goto m
	}
	i = p
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 45 {
		goto o
	}
	if i < 0 {
		c = d
		goto a
	}
p:
	c = 1
a:
	if c == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn11310(m, u, W, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
b:
	return
e:
	s = 0
	Fn11878(m, s, 8923822, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	P = Fn10008(m, O, 0, 9231555, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	goto h
d:
	Z = Fn11293(m, u, e, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto c
i:
	if j != 45 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((T-58)&255) < 246 {
		goto d
	}
	goto j
k:
	y = 2
	goto l
m:
	z = n ^ -1 + h
	A = p
	q = w + 1
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = (U - 48) & 255
	if 9 < uint32(B) {
		c = d
		goto a
	}
	r = A*10 + B
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	C = 1
	D = z - C
	if D != 0 {
		z = D
		A = r
		q = q + C
		goto q
	}
	i = r
	goto n
o:
	if i-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - i
	goto p
}
func Fn7022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, f, r, j, s, b, d, k, l, t, g, e int32
	var u, v, w, x, y, z, A, B, C, D, h, i int32
	_, _ = v, y
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9565(m, o, 8720096, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if r == -1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = 1
	k = b & d
	l = 2
	if uint32(l) <= uint32(int32(uint32(b)>>(uint(d)%32))&d+k+int32(uint32(b)>>(uint(l)%32))&d+int32(uint32(b)>>3)&d) {
		goto g
	}
	g = f - 40
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto c
	}
	if e&1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	v = Fn9987(m, u, 8836770, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
f:
	j = 0
	Fn11878(m, j, 8923822, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	Fn9538(m, 1, 9060784, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	if b&8 != 0 {
		goto d
	}
	if e&8 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	y = Fn9987(m, x, 8836720, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	if b&256 == 0 {
		h = b
		i = e
		goto e
	}
	if e&256 != 0 {
		h = b
		i = e
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f-16)))
	Fn11323(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	h = D
	i = C
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = h&65535 | i&-65536
	goto b
}
func Fn7189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, d, h, p, q, i, f, r, s, t, b, u, v, w, j int32
	var x, k, y, l, z, A, B, C, D, n, E, F, e, g, G, H int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if q&8 == 0 {
		goto d
	}
	i = 10
e:
	f = 0
	Fn9530(m, i, d, f, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[81]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+27)))
	if t&2 != 0 {
		goto f
	}
	l = l0 + 48
	z = Fn10057(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 7 {
		goto g
	}
	n = d
h:
	E = Fn11264(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	e = 1
	g = l
i:
	G = Fn7190(m, z, l1, g, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	if e != d {
		e = e + 1
		g = g + 16
		goto i
	}
	goto b
c:
	h = 1
	Fn9529(m, h, -1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = h
		goto e
	}
a:
	return
f:
	b = Fn10026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn11878(m, 0, 8403329, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	Fn28045(m, b)
	a = m.M
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	n = D
	goto h
}
func Fn7374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, w, g, h, i, x, b, y, z, A, B, j, k, l, n int32
	var o, p, q, r, C, s, t, D, u, E, F, c, G, H, d, I int32
	var v, J int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto f
	}
	if e == 0 {
		goto b
	}
	h = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 9 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == A {
		goto c
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	j = 1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto i
	}
	l = 9
j:
	if k != 0 {
		goto k
	}
	n = 15
l:
	o = l
	p = h
	q = j
	r = n
m:
	Fn9530(m, o, q, 0, r, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if G&64 == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Fn11507(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	if v == d {
		goto o
	}
p:
	return
b:
	t = 0
	Fn8929(m, t, 8192, 8935752, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	if u == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c = F
	goto d
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		c = s
		goto d
	}
	goto b
f:
	f = 1
	Fn9529(m, 0, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = 0
		o = f
		p = g
		q = 0
		r = g
		goto m
	}
a:
	return
g:
	if i != 1 {
		goto h
	}
	goto b
i:
	l = j
	goto j
k:
	n = 0
	goto l
q:
	Fn11880(m, 8931361, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	Fn9537(m, 1, 8869190, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
o:
	if d != 0 {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	goto p
r:
	Fn11505(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, y, b, k, z, l, A, c, B, n, o, C, p, D, d, q int32
	var r, E, g, h, i, j, F, s, t, G, u, v, H, I, w, J int32
	var e, K, L, N, O, P, x int32
	_ = L
	f = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	k = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != k {
		goto e
	}
	c = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		d = p
		goto d
	}
	D = *(*int32)(unsafe.Add(a, 12))
	s = 0
	t = D
g:
	if t == 0 {
		goto h
	}
	u = s + 16
	v = Fn12057(m, u, 8623239)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	w = Fn9190(m, v, 8992232)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = Fn9257(m, w, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9235(m, w, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&64 != 0 {
		goto j
	}
	x = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
b:
	m.G0 = b + 16
	return
c:
	Fn9530(m, h, j, 0, i, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = f
		h = k
		i = f
		j = f
		goto c
	}
a:
	return
d:
	q = 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = Fn28022(m, d+q)
	a = m.M
	if r == E {
		s = d
		t = r
		goto g
	}
	g = c
	h = 9
	i = q
	j = 1
	goto c
f:
	n = 1
	o = Fn9547(m, c, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto d
	}
	g = c
	h = 9
	i = 16
	j = n
	goto c
h:
	Fn9543(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn8929(m, 0, 2, 9265405, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	x = 6
	goto k
}
func Fn7415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, y, i, z, j, k, A, B, d, C, D, E, F, l, n, o int32
	var p, q, r, s, G, b, H, t, I, e, u, f, v, J, c, g int32
	var K, L, w, N, O, P, Q, R, x int32
	h = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != h {
		goto d
	}
	k = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto g
	}
	n = 9
h:
	if l != 0 {
		goto i
	}
	o = 14
j:
	p = o
	q = n
	r = k
	s = 1
k:
	Fn9530(m, q, s, 0, p, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if H&128 != 0 {
		goto l
	}
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == e {
		c = e
		g = 1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if f == 0 {
		c = e
		g = 1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+24))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	c = f
	g = 0
c:
	Fn9213(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if L&1 != 0 {
		goto m
	}
	w = 67
n:
	N = Fn9235(m, b, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9214(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
p:
	if N != 0 {
		goto q
	}
	x = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
d:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		p = j
		q = h
		r = 0
		s = j
		goto k
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[83]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
g:
	n = 1
	goto h
i:
	o = 0
	goto j
l:
	t = 0
	Fn8929(m, t, 2, 8916247, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	w = 83
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn11505(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
q:
	x = 2
	goto r
}
func Fn7417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, f, u, g, h, v, w, c, x, y, z, A, i, j, k int32
	var l, n, o, p, B, d, q, b, r, C, D, E, F, G, H, I int32
	var J, K, L, s, N, O int32
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto e
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto h
	}
	j = 9
i:
	if i != 0 {
		goto j
	}
	k = 14
k:
	l = k
	n = h
	o = j
	p = 1
l:
	Fn9530(m, o, p, 0, l, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if q == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
	Fn9213(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn11507(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	Fn9214(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11505(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	return
e:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 0
		l = g
		n = 0
		o = e
		p = g
		goto l
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	j = 1
	goto i
j:
	k = 0
	goto k
c:
	Fn9213(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn11507(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = s
	Fn9214(m, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, v, b, j, w, k, x, c, y, l, n, z, A, e, o, B int32
	var p, C, f, g, h, i, D, E, F, G, H, q, r, s, t, u int32
	var I, J, K, L int32
	d = 0
	v = m.G0
	b = v - 4208
	m.G0 = b
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	e = A
f:
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + o
	C = Fn28022(m, p)
	a = m.M
	if B == C {
		goto g
	}
	f = c
	g = 9
	h = o
	i = 1
c:
	Fn9530(m, g, i, 0, h, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 4208
	return
g:
	E = Fn8910(m, p, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	G = Fn8912(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 52
	q = *(*int32)(unsafe.Add(a, _consts[87]))
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	if r == 0 {
		goto j
	}
	t = r
k:
	if uint32(q) <= 76 {
		goto l
	}
	u = 0
m:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[89]))))
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	K = Fn27883(m, I+24459168, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = d
		g = j
		h = d
		i = d
		goto c
	}
a:
	return
e:
	l = 1
	n = Fn9547(m, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto f
	}
	f = c
	g = 9
	h = 16
	i = l
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	s = 25711880
	*(*int32)(unsafe.Add(a, _consts[88])) = s
	t = s
	goto k
l:
	u = q
	goto m
}
func Fn7453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, v, b, j, w, k, x, c, y, l, n, z, A, e, o, B int32
	var p, C, f, g, h, i, D, E, F, G, H, q, r, s, t, u int32
	var I, J, K, L int32
	d = 0
	v = m.G0
	b = v - 4208
	m.G0 = b
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	e = A
f:
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + o
	C = Fn28022(m, p)
	a = m.M
	if B == C {
		goto g
	}
	f = c
	g = 9
	h = o
	i = 1
c:
	Fn9530(m, g, i, 0, h, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 4208
	return
g:
	E = Fn8910(m, p, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	G = Fn8912(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 52
	q = *(*int32)(unsafe.Add(a, _consts[87]))
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	if r == 0 {
		goto j
	}
	t = r
k:
	if uint32(q) <= 76 {
		goto l
	}
	u = 0
m:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[89]))))
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	K = Fn27883(m, I+24459168, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = d
		g = j
		h = d
		i = d
		goto c
	}
a:
	return
e:
	l = 1
	n = Fn9547(m, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto f
	}
	f = c
	g = 9
	h = 16
	i = l
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	s = 25711880
	*(*int32)(unsafe.Add(a, _consts[88])) = s
	t = s
	goto k
l:
	u = q
	goto m
}
func Fn7655(m *base.Module, l0 int32) {
	a := m.M
	var p, q, f, c, g, r, s, d, h, t, e, i, b, u, v, w int32
	var j, x, y, k, z, A, B, l, n, C, o, D, E, F, G, H int32
	_ = v
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	f = l0 - 12
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = s
	h = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if t != 0 {
		goto g
	}
h:
	l = h - 1
	if l != 0 {
		d = d + (r<<1&8 ^ 24)
		h = l
		goto f
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto k
	}
c:
	Fn11604(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = m.G0
	m.G0 = H + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = e - 8
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	v = Fn11319(m, u, base.I32_rotl(e-56, int32(29)))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	x = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if x != 0 {
		goto d
	}
	Fn11320(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if z&1 != 0 {
		goto l
	}
	Fn9443(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
d:
	*(*int64)(unsafe.Add(a, uint32(e-16))) = -4294967296
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e-24))) = uint8(B)
	goto h
a:
	return
l:
	Fn28045(m, k)
	a = m.M
	goto m
i:
	Fn9132(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	Fn11320(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9443(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, f, i, u, j, v, e, k, b, l, w, n, x, y, o, z int32
	var A, B, c, g, p, h, C, q, D, d, r, s int32
	t = m.G0
	f = t - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto d
	}
	s = 0
e:
	m.G0 = f + 16
	return s
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1 + 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = v
	k = i
	b = 0
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 0 {
		d = b
		goto a
	}
	if l == 10 {
		goto g
	}
	n = e
h:
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	o = Fn11512(m, n, 8702188, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if o == 0 {
		d = b
		goto a
	}
	A = Fn9143(m, o, 536870915, f+12, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == -1 {
		d = b
		goto a
	}
	if 1023 < c {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = j + g<<2
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < c {
		goto k
	}
l:
	d = b + 1
a:
	r = k - 1
	if r != 0 {
		e = e + (u<<1&8 ^ 24)
		k = r
		b = d
		goto f
	}
	s = base.B2i32(d != 0)
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	n = w + 8
	goto h
b:
	return 0
i:
	h = j
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == c {
		goto c
	}
	q = h + 4
	if uint32(q) < uint32(p) {
		h = q
		goto m
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto l
}
func Fn7824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, x, i, j, k, l, n, o, p, q, y, b, d, z int32
	var A, B, r, C, D, E, F, G, H, I, J, s, t, K, e, L int32
	var u, N, O, P, f, Q, v, w int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto e
	}
	if g == 1 {
		b = c
		goto b
	}
	j = l0 - -64
	k = 9
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if l == k {
		goto f
	}
	if l == 1 {
		b = c
		goto b
	}
	n = j
	o = 15
	p = k
	q = 2
g:
	Fn9530(m, p, q, 0, o, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 6 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	E = Fn11649(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
h:
	Fn9213(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if s != 0 {
		e = s
		goto d
	}
	t = Fn9271(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = t
	e = t
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 0
	N = Fn9264(m, L+16, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9214(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = N
k:
	if f != 0 {
		goto l
	}
	w = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
c:
	return
e:
	h = 1
	Fn9529(m, h, 2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = 0
		n = i
		o = c
		p = h
		q = i
		goto g
	}
a:
	return
f:
	b = j
	goto b
i:
	A = *(*int32)(unsafe.Add(a, _consts[82]))
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	r = Fn11512(m, d, 8702188, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+40))
	f = D
	goto k
j:
	H = *(*int32)(unsafe.Add(a, _consts[91]))
	I = Fn11511(m, b, 8435396, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Q != 0 {
		goto n
	}
	v = 3
o:
	w = v
	goto m
n:
	v = 2
	goto o
}
func Fn7891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, u, i, v, f, w, x, j, k, y, l, n, o, p, z int32
	var b, c, A, q, r, B, C, d, D, s, E, e, F, t int32
	g = 0
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	k = Fn9547(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto b
	}
	l = f
	n = 9
	o = j
	p = 4
f:
	Fn9530(m, n, o, 0, p, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[92]))))
	if r == q {
		goto h
	}
	d = Fn9490(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(E)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	return
d:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	b = x
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	return
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
		e = b
		goto c
	}
	e = b
	goto c
i:
	base.MemoryCopy(m, s, b+16, c)
	goto j
k:
	t = 6
	goto l
}
func Fn7892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, u, i, v, f, w, x, j, k, y, l, n, o, p, z int32
	var b, c, A, q, r, B, C, d, D, s, E, e, F, t int32
	g = 0
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	k = Fn9547(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto b
	}
	l = f
	n = 9
	o = j
	p = 4
f:
	Fn9530(m, n, o, 0, p, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto g
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q&255)+uint32(_consts[64]))))
	if r == q {
		goto h
	}
	d = Fn9490(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(E)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	return
d:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	b = x
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	return
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
		e = b
		goto c
	}
	e = b
	goto c
i:
	base.MemoryCopy(m, s, b+16, c)
	goto j
k:
	t = 6
	goto l
}
func Fn8037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, s, Q, R, k, S, t, T, u, U, v, V, f, l, w int32
	var W, x, n, y, h, i, X, z, Y, Z, A, o, B, p, q, C int32
	var D, aa, E, b, c, F, ab, ac, ad, G, ae, H, af, I, J, j int32
	var ag, ah, K, r, g, L, N, ai, aj, ak, al, am, an, ao, O, ap int32
	var d int32
	_, _ = al, an
	P = m.G0
	e = P - 16
	m.G0 = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q + 1
	if s != 10 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aa == D {
		goto k
	}
	E = l1
l:
	b = E
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	F = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab&4 != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(af|c)<<2)))
	if I == -1 {
		r = F
		goto c
	}
	J = I
n:
	j = J + H
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ag != c {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ah != 0 {
		goto e
	}
	g = j
f:
	if g != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = Fn11307(m, l0, c, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto g
	}
	an = Fn11307(m, l0, c+1, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
	d = 0
b:
	m.G0 = e + 16
	return d
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R != 8 {
		d = 0
		goto b
	}
	if l2 != 0 {
		b = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S != 1 {
		b = l1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if t != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = *(*int32)(unsafe.Add(a, uint32(u)+232))
	if U != 0 {
		b = l1
		goto a
	}
	v = u + 44
	V = *(*int32)(unsafe.Add(a, _consts[94]))
	f = *(*int32)(unsafe.Add(a, uint32(V)+268))
	l = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l+(w|W)<<2)))
	if x == -1 {
		goto r
	}
	n = x + l
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y == f {
		p = n
		goto h
	}
	h = n
	i = y
s:
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != w {
		goto d
	}
	if i == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != Y {
		goto d
	}
	Z = Fn28009(m, i+16, f+16, z)
	a = m.M
	if Z == 0 {
		p = h
		goto h
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == -1 {
		goto t
	}
	o = A + l
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B != f {
		h = o
		i = B
		goto s
	}
	p = o
h:
	q = p
i:
	if q != 0 {
		b = l1
		goto a
	}
	d = 0
	goto b
p:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T != 1 {
		b = l1
		goto a
	}
	goto q
r:
	q = 0
	goto i
t:
	q = 0
	goto i
k:
	E = C + D
	goto l
c:
	g = r
	goto f
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(ac) {
		goto u
	}
v:
	g = 0
	goto f
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = ad + c<<4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ae != 0 {
		r = G
		goto c
	}
	goto v
w:
	r = F
	goto c
e:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K != -1 {
		J = K
		goto n
	}
	goto w
o:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 10 {
		goto x
	}
	N = -1
	if L == N {
		d = N
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aj
	goto b
x:
	d = L
	goto b
g:
	return 0
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, e, u, k, v, f, l, c, n, w, x, y, z, o, g int32
	var h, d, p, A, B, C, D, q, i, r, s, E, F, G, H, j int32
	t = m.G0
	b = t - 16
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	G = Fn9499(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
b:
	m.G0 = b + 16
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	e = Fn28022(m, l2)
	a = m.M
	Fn11750(m, b, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto d
	}
e:
	f = e + k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn28022(m, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto f
	}
g:
	Fn11750(m, b, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = y
	g = z
h:
	if c != 0 {
		goto i
	}
j:
	h = c + g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = Fn28022(m, l1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto k
	}
l:
	Fn11750(m, b, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = C
	i = D
m:
	if d != 0 {
		goto n
	}
o:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == r {
		j = r
		goto b
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(s+i+d))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	j = F
	goto b
a:
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, v+k, l2, e)
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(c) < uint32(w-f) {
		o = n
		g = f
		goto h
	}
	goto g
i:
	base.MemoryCopy(m, o+g, l, c)
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d) < uint32(A-h) {
		q = p
		i = h
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, q+i, l1, d)
	goto o
}
func Fn8431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, i, v, w, x, y, c, j, z, k, f, A int32
	var l, B, n, o, C, D, e, E, g, F, G, p, H, I, J, h int32
	var d, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if t == 8 {
		goto e
	}
	i = 0
f:
	v = Fn9566(m, s, i, 8556841, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	c = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if c == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn13209(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == -1 {
		d = -1
		goto b
	}
	if k != 0 {
		goto h
	}
	n = f
i:
	if c == 0 {
		d = -1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
k:
	if e == 0 {
		d = -1
		goto b
	}
	if e == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = E
m:
	if g == 0 {
		d = -1
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F != 6 {
		d = -1
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn12685(m, G, 9155984)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p < 0 {
		h = -1
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12592(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = p + n
d:
	d = h
b:
	if d == -1 {
		goto n
	}
	q = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = b + 32
	return
e:
	i = l0 + 16
	goto f
a:
	return
g:
	j = 0
	Fn11878(m, j, 8490611, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	l = Fn13202(m, c, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == -1 {
		h = -1
		goto d
	}
	n = l + f
	goto i
j:
	e = 0
	goto k
l:
	g = 0
	goto m
n:
	q = 2
	goto o
}
func Fn8527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, t, u, v, j, e, w, x, y, z, A, k, l int32
	var f, B, g, n, C, o, D, h, c, d, E, p, F int32
	var q int64
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	t = Fn9565(m, s, 8702515, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(v-32)))
	if j != 0 {
		goto d
	}
e:
	Fn11882(m, 8491047, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = Fn27660(m, e, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q&2147483648 != 0 {
		goto h
	}
	k = b + 20
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	B = m.G0
	g = B - 16
	m.G0 = g
	n = Fn27608(m, e, q&2147483647, l, f)
	a = m.M
	if n == f {
		h = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+56))
	o = Fn27738(m, C, g+12, l, e+8)
	a = m.M
	if o == 0 {
		h = f
		goto c
	}
	if k != 0 {
		goto i
	}
j:
	h = o
c:
	m.G0 = g + 16
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn9490(m, c&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(F)
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto f
	}
	goto e
g:
	Fn9543(m, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	goto j
k:
	base.MemoryCopy(m, p, h, c)
	goto l
}
func Fn8662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, p, q, r, e, s, t, d, u, f, g, h, i, v, w int32
	var c, x, y, j, z, A, B, k, l, C, D, E, F, G, H, I int32
	var J, K, n int32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+212))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, l0, b+24, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		goto c
	}
d:
	d = Fn8661(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	f = 9357320
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto g
	}
	h = 9357320
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 != 0 {
		goto i
	}
	i = 8564284
j:
	v = Fn11852(m, b+20, 0, i, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if d != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = H
p:
	m.G0 = b + 32
	return n
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s)+16)) = uint8(t)
	goto d
e:
	f = d
	goto f
g:
	h = g + 16
	goto h
i:
	i = 8564249
	goto j
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l)+556))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, l, 2008, 9210829, 8397365)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 1
	goto p
}
func Fn8760(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, x, y, f, b, z, e, A, k, B, l, C, D, E, g, n int32
	var F, G, c, o, p, h, q, r, H, s, I, J, K, i, t, L int32
	var u, N, O, P, v, Q, R, S, w, d, T int32
	_ = C
	j = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < j {
		goto d
	}
	f = 1
	if l0 == 0 {
		d = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		d = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 0 {
		d = f
		goto a
	}
	e = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 3 {
		goto e
	}
	g = k
f:
	if 4 <= uint32(g) {
		goto g
	}
	w = g
h:
	if uint32(w) < 2 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	d = e
a:
	T = m.G0
	m.G0 = T + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = l
	C = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = E
		goto f
	}
b:
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n)+64))
	m.T0[F].(func(*base.Module, int32))(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto i
	}
	u = o
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+140))
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+104))
	m.T0[Q].(func(*base.Module, int32))(m, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = S
	goto h
i:
	h = 0
	q = p
	r = j
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = H + h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if I == 1 {
		goto l
	}
	i = q
m:
	t = r + 1
	if uint32(t) < uint32(i) {
		h = h + 24
		q = i
		r = t
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	u = L
	goto j
l:
	Fn11805(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = K
	goto m
}
func Fn8986(m *base.Module, l0 int32) {
	a := m.M
	var e, o, p, g, q, h, r, s, b, c, t, i, u, v, w, x int32
	var d, y, j, z, A, B, C, D, k, l, E int32
	var n, f int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s&1 != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		goto e
	}
	m.T0[k].(func(*base.Module, int32))(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	return
a:
	return
f:
	Fn9443(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&-1008 != 0 {
		goto d
	}
	Fn11215(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	Fn9628(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn9443(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	Fn11600(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
k:
	Fn11600(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, k, l, y, z, n, o, A, h, B, C, p, D, E, c int32
	var F, G, H, q, d, r, I, b, J, K, s, t, u, L, e, N int32
	var i, v, w, j, O, f int32
	x = m.G0
	g = x - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = -1
	y = Fn9143(m, l0, 0, g+12, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == -1 {
		f = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = I
j:
	if l1 != 0 {
		goto k
	}
	O = Fn12047(m, b)
	a = m.M
	f = O
c:
	m.G0 = g + 16
	return f
b:
	return 0
g:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if A == 1 {
		goto l
	}
	p = o
m:
	D = Fn27955(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		f = l
		goto c
	}
	goto h
l:
	h = 0
	Fn7456(m, h, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	p = C
	goto m
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if F < 0 {
		goto n
	}
	H = Fn27949(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H == 0 {
		d = q
		goto d
	}
	Fn27950(m, c)
	a = m.M
	d = q
d:
	if d < 0 {
		goto o
	}
	r = d
p:
	b = r
	goto j
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d = G
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[87])) = 8
	r = -1
	goto p
k:
	J = base.B2i32(b < 0)
	if b < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	if K <= b {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[99]))
	if s == 0 {
		goto q
	}
	t = s + b*20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= u {
		e = u
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if L != 1 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 8
	j = -1
f:
	f = j
	goto c
a:
	N = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	a = m.M
	i = N & 65535
	if i != 0 {
		goto r
	}
	w = 0
s:
	j = w
	goto f
e:
	if J == 0 {
		e = b
		goto a
	}
	j = -1
	goto f
q:
	e = b
	goto a
r:
	if i == 76 {
		goto t
	}
	v = i
u:
	*(*int32)(unsafe.Add(a, _consts[87])) = v
	w = -1
	goto s
t:
	v = 8
	goto u
}
func Fn9341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, p, e, f, h, q, i, r, s, t, j, u, k, v, w int32
	var x, l, y, n, z, A, B, C, D, E, o, F, d, c int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e = p + l1*24
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&1022 == b {
		c = b
		goto a
	}
	if f&1 != 0 {
		c = b
		goto a
	}
	if f&1020 == 0 {
		goto c
	}
	if f&1018 == 0 {
		goto d
	}
	if f&1014 == 0 {
		goto e
	}
	if f&1006 != 0 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&1 == 0 {
		c = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if D != 0 {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if E != 0 {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != F {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	d = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	c = l2
a:
	return c
c:
	h = 1
	q = *(*int32)(unsafe.Add(a, uint32(g)+40))
	i = *(*int32)(unsafe.Add(a, uint32(q+l1<<5)+8))
	if i < 0 {
		d = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+68))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+i*28)+24)))
	if t != 124 {
		d = h
		goto b
	}
	c = b
	goto a
d:
	j = 2
	u = *(*int32)(unsafe.Add(a, uint32(g)+40))
	k = *(*int32)(unsafe.Add(a, uint32(u+l1<<5)+8))
	if k < 0 {
		d = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+68))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+k*28)+24)))
	if x != 124 {
		d = j
		goto b
	}
	c = b
	goto a
e:
	l = 3
	y = *(*int32)(unsafe.Add(a, uint32(g)+40))
	n = *(*int32)(unsafe.Add(a, uint32(y+l1<<5)+8))
	if n < 0 {
		d = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+n*28)+24)))
	if B != 124 {
		d = l
		goto b
	}
	c = b
	goto a
}
func Fn9521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, E, d, i, j, e, f, k, l, F, n, o, p, q, r, s int32
	var t, b, c, u, v, G, w, x, H, y, z, I, A, B, J, C int32
	var D, g int32
	var K, L, N, O, P int64
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	E = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(E) < uint32(l0) {
		g = -1
	} else {
		d = 0
		if l0 == d {
			g = d
		} else {
			i = h + 48
			j = l0 & 3
			if j == 0 {
				r = l1
				s = i
				t = l0
			} else {
				e = l1
				f = i
				k = j
				for {
					K = *(*int64)(unsafe.Add(a, uint32(f)))
					l = 8
					F = *(*int32)(unsafe.Add(a, uint32(f+l)))
					*(*int32)(unsafe.Add(a, uint32(e+l))) = F
					*(*int64)(unsafe.Add(a, uint32(e))) = K
					n = 16
					o = f + n
					p = e + n
					q = k - 1
					if q != 0 {
						e = p
						f = o
						k = q
						continue
					}
					break
					break
				}
				r = p
				s = o
				t = l0 & -4
			}
			if uint32(l0) < 4 {
				g = d
			} else {
				b = r
				c = s
				u = t
				for {
					L = *(*int64)(unsafe.Add(a, uint32(c)))
					v = 8
					G = *(*int32)(unsafe.Add(a, uint32(c+v)))
					*(*int32)(unsafe.Add(a, uint32(b+v))) = G
					*(*int64)(unsafe.Add(a, uint32(b))) = L
					w = 16
					N = *(*int64)(unsafe.Add(a, uint32(c+w)))
					x = 24
					H = *(*int32)(unsafe.Add(a, uint32(c+x)))
					*(*int32)(unsafe.Add(a, uint32(b+x))) = H
					*(*int64)(unsafe.Add(a, uint32(b+w))) = N
					y = 32
					O = *(*int64)(unsafe.Add(a, uint32(c+y)))
					z = 40
					I = *(*int32)(unsafe.Add(a, uint32(c+z)))
					*(*int32)(unsafe.Add(a, uint32(b+z))) = I
					*(*int64)(unsafe.Add(a, uint32(b+y))) = O
					A = 48
					P = *(*int64)(unsafe.Add(a, uint32(c+A)))
					B = 56
					J = *(*int32)(unsafe.Add(a, uint32(c+B)))
					*(*int32)(unsafe.Add(a, uint32(b+B))) = J
					*(*int64)(unsafe.Add(a, uint32(b+A))) = P
					C = -64
					D = u - 4
					if D != 0 {
						b = b - C
						c = c - C
						u = D
						continue
					}
					break
					break
				}
				g = d
			}
		}
	}
	return g
}
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, d, r, s, b, k, t, K, u, l, v, g, n, L, h, N int32
	var w, x, o, y, p, e, f, q, O, P, z, A, B, i, j, Q int32
	var R, S, c, C, T, D, E, F int32
	var G, U, H, V, I, W int64
	J = m.G0
	d = J - 32
	m.G0 = d
	if l1 != 0 {
		goto e
	}
f:
	m.G0 = d + 32
	return
e:
	r = 24
	s = l0 + l1*r
	b = l0
	k = l0 + r
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if K != 0 {
		goto a
	}
	u = t
h:
	l = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if l == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto a
	}
	g = l
	n = v
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	switch L - 1 {
	case 0, 2:
		goto j
	default:
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if D != 0 {
		g = g + 16
		n = D
		goto i
	}
a:
	E = 24
	F = b + E
	if uint32(F) < uint32(s) {
		b = F
		k = k + E
		goto g
	}
	goto f
j:
	h = k
l:
	if uint32(s) <= uint32(h) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	w = h + 24
	x = *(*int32)(unsafe.Add(a, uint32(N)+20))
	o = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == o {
		i = x
		j = o
		goto b
	}
	p = n + 1
	e = x
	f = y
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q == 0 {
		goto n
	}
	if f == q {
		goto c
	}
	O = Fn27873(m, f)
	a = m.M
	P = Fn27873(m, q)
	a = m.M
	if O == P {
		goto c
	}
	i = e
	j = f
b:
	Q = Fn27873(m, j)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = Fn27873(m, R)
	a = m.M
	if Q-S != 0 {
		h = w
		goto l
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c = w - 24
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if T == 0 {
		u = C
		goto h
	}
	goto a
d:
	i = A
	j = o
	goto b
n:
	i = e
	j = f
	goto b
c:
	z = 1
	A = e + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 0 {
		p = p + z
		e = A
		f = B
		goto m
	}
	goto d
	goto d
}
func Fn9753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, P, c, Q, o, R, f, S, T, p, q, U, g, h, V, W int32
	var r, s, X, i, j, Y, t, u, Z, aa, ab, b, ac, v, w, d int32
	var x, e, k, y, z, l, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, ad int32
	n = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 3 {
		goto f
	}
	f = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto g
	}
	p = 1
	q = Fn9547(m, f, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if q == 0 {
		F = f
		G = p
		goto b
	}
	g = q
h:
	h = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 6 {
		goto i
	}
	r = 2
	s = Fn9547(m, h, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if s == 0 {
		F = h
		G = r
		goto b
	}
	i = s
j:
	j = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto k
	}
	u = 3
	Z = Fn9553(m, j, c+12, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		H = j
		I = u
		J = 0
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = ab
l:
	if b < 0 {
		goto m
	}
	v = 16
	w = g + v
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = i + v
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w == x {
		goto n
	}
	if uint32(d) < uint32(e) {
		goto o
	}
	k = e
p:
	if uint32(b) < uint32(k) {
		goto q
	}
	y = k
r:
	z = Fn28009(m, w, x, y)
	a = m.M
	if z != 0 {
		goto s
	}
	if uint32(b) < uint32(e) {
		goto t
	}
	l = e
u:
	if uint32(d) < uint32(l) {
		goto v
	}
	A = 1
w:
	if uint32(b) < uint32(d) {
		goto x
	}
	B = d
y:
	if B != l {
		goto z
	}
	C = 0
A:
	D = C
B:
	E = D
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
d:
	m.G0 = c + 16
	return
e:
	Fn9530(m, O, N, 0, K, L)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
f:
	o = 3
	Fn9529(m, o, o)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		K = 0
		L = n
		N = n
		O = 1
		goto e
	}
a:
	return
c:
	K = J
	L = H
	N = I
	O = 9
	goto e
b:
	H = F
	I = G
	J = 4
	goto c
g:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = T
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	i = W
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	b = t
	goto l
m:
	Fn9538(m, 3, 9212670, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
n:
	E = 0
	goto C
o:
	k = d
	goto p
q:
	y = b
	goto r
s:
	D = z
	goto B
t:
	l = b
	goto u
v:
	A = -1
	goto w
x:
	B = b
	goto y
z:
	C = A
	goto A
}
func Fn9755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, U, c, V, t, W, f, X, Y, u, v, Z, g, h, aa, ab int32
	var w, x, ac, i, j, ad, y, z, ae, af, ag, b, ah, A, B, d int32
	var C, e, k, l, n, o, D, ai, E, aj, F, p, G, q, H, I int32
	var J, r, K, L, N, O, P, Q, R, S, T, ak int32
	s = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 3 {
		goto h
	}
	f = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto i
	}
	u = 1
	v = Fn9547(m, f, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if v == 0 {
		K = f
		L = u
		goto b
	}
	g = v
j:
	h = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto k
	}
	w = 2
	x = Fn9547(m, h, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x == 0 {
		K = h
		L = w
		goto b
	}
	i = x
l:
	j = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto m
	}
	z = 3
	ae = Fn9553(m, j, c+12, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		N = j
		O = z
		P = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = ag
n:
	if b < 0 {
		goto o
	}
	A = 16
	B = g + A
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = i + A
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == C {
		goto p
	}
	if uint32(d) < uint32(e) {
		goto q
	}
	k = e
r:
	if uint32(b) < uint32(k) {
		goto s
	}
	l = k
t:
	if l == 0 {
		goto d
	}
	n = B
	o = C
	D = l
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[64]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[64]))))
	if E == F {
		goto v
	}
	r = E - F
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
f:
	m.G0 = c + 16
	return
g:
	Fn9530(m, T, S, 0, Q, R)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
h:
	t = 3
	Fn9529(m, t, t)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		Q = 0
		R = s
		S = s
		T = 1
		goto g
	}
a:
	return
c:
	Q = P
	R = N
	S = O
	T = 9
	goto g
b:
	N = K
	O = L
	P = 4
	goto c
i:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Y
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ab
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	b = y
	goto n
o:
	Fn9538(m, 3, 9212670, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
p:
	r = 0
	goto e
d:
	if uint32(b) < uint32(e) {
		goto w
	}
	q = e
x:
	if uint32(d) < uint32(q) {
		goto y
	}
	H = 1
z:
	if uint32(b) < uint32(d) {
		goto A
	}
	I = d
B:
	if I != q {
		goto C
	}
	J = 0
D:
	r = J
	goto e
q:
	k = d
	goto r
s:
	l = b
	goto t
v:
	p = 1
	G = D - p
	if G != 0 {
		n = n + p
		o = o + p
		D = G
		goto u
	}
	goto d
w:
	q = b
	goto x
y:
	H = -1
	goto z
A:
	I = b
	goto B
C:
	J = H
	goto D
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, T, e, B, C, U, c, V, D, W, X, E, Y, Z, l, F int32
	var d, G, aa, ab, n, o, ac, H, p, I, g, h, ad, J, ae, af int32
	var K, q, L, r, s, ag, ah, ai, aj, ak, al, am, i, an, ao, ap int32
	var aq, b, t, N, ar, as, u, v, at, O, w, P, j, k, au, Q int32
	var av, aw, R, x, S, y, z, ax, ay, az, aA, aB, aC, f int32
	_, _, _, _ = aa, ar, az, aB
	A = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	U = *(*int32)(unsafe.Add(a, _consts[100]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	D = base.B2i32(U&32768 == A) & int32(uint32(V)>>2)
	if D == A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	E = Fn11291(m, C, B, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E == 0 {
		l = 0
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	l = Z
e:
	if l == 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ai&8 != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11385(m, c, l2, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	if D == 0 {
		goto o
	}
	aB = Fn11316(m, t, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	f = 0
b:
	m.G0 = e + 16
	return f
k:
	W = Fn11313(m, C, l0, B)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		l = W
		goto e
	}
a:
	return 0
l:
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto p
	}
	n = G
q:
	o = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(o+(ac|n)<<2)))
	if H == -1 {
		goto r
	}
	p = H + o
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I == d {
		r = p
		goto g
	}
	g = p
	h = I
s:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != n {
		goto c
	}
	if h == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != ae {
		goto c
	}
	af = Fn28009(m, h+16, d+16, J)
	a = m.M
	if af == 0 {
		r = g
		goto g
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == -1 {
		goto t
	}
	q = K + o
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if L != d {
		g = q
		h = L
		goto s
	}
	r = q
g:
	s = r
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn9545(m, 64, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
p:
	aa = Fn11774(m, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ab
	goto q
r:
	s = 0
	goto h
t:
	s = 0
	goto h
m:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if aj != 1 {
		f = c
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11616(m, c, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = c
	goto b
n:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if ao != 1 {
		f = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11616(m, i, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = i
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == 0 {
		goto u
	}
	u = N
v:
	v = *(*int32)(unsafe.Add(a, uint32(t)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v+(at|u)<<2)))
	if O == -1 {
		goto w
	}
	w = O + v
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if P == b {
		y = w
		goto i
	}
	j = w
	k = P
x:
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if au != u {
		goto d
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != av {
		goto d
	}
	aw = Fn28009(m, k+16, b+16, Q)
	a = m.M
	if aw == 0 {
		y = j
		goto i
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R == -1 {
		goto y
	}
	x = R + v
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S != b {
		j = x
		k = S
		goto x
	}
	y = x
i:
	z = y
j:
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = Fn11313(m, ax, z, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
u:
	ar = Fn11774(m, b)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = as
	goto v
w:
	z = 0
	goto j
y:
	z = 0
	goto j
}
func Fn10115(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, t, u, v, w, x, b, y, g, z, A, l, e, d, n int32
	var h, o, p, i, c, B, q, C, f, j, r, D int32
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 92 {
		goto c
	}
	w = Fn11259(m, k, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
d:
	if b == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	A = *(*int32)(unsafe.Add(a, uint32(z+g)))
	if A != 0 {
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = (l + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(n-h) {
		goto g
	}
	o = e + 16
	p = n - d
	if uint32(p) < uint32(o) {
		goto h
	}
	i = p
i:
	c = Fn9490(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + c
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + e
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = q
	j = C
j:
	if j != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
a:
	return b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn11257(m, k, l0+17, t-1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto d
	}
b:
	return 0
e:
	if g == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + e
	f = h
	j = l
	goto j
h:
	i = o
	goto i
k:
	base.MemoryFill(m, f, int32(0), j)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(D+r))) = f
	return b
}
func Fn10116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, l, u, v, w, x, b, y, g, z, A, n, e, d, o int32
	var h, p, q, i, c, B, r, C, f, j, s, D int32
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 92 {
		goto c
	}
	w = Fn11257(m, k, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
d:
	if b == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	A = *(*int32)(unsafe.Add(a, uint32(z+g)))
	if A != 0 {
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = (n + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(o-h) {
		goto g
	}
	p = e + 16
	q = o - d
	if uint32(q) < uint32(p) {
		goto h
	}
	i = q
i:
	c = Fn9490(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + c
	r = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = r + e
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = r
	j = C
j:
	if j != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
a:
	return b
c:
	l = 1
	u = Fn11257(m, k, l0+l, l1-l)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto d
	}
b:
	return 0
e:
	if g == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + e
	f = h
	j = n
	goto j
h:
	i = p
	goto i
k:
	base.MemoryFill(m, f, int32(0), j)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(D+s))) = f
	return b
}
func Fn10358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, i, j, b, s, e, k, t, u, v, c, w, x, y int32
	var z, d, A, f, B, C, g, l, D, E, h, F, n, G, o, H int32
	var I, J, K int32
	_ = y
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + r
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch s {
	case 0:
		goto f
	default:
		c = b
	case 10:
		goto g
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[104])))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, c, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + C
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if l&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = m.G0
	m.G0 = K + 32
	return J + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10105(m, j, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = e + 8
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t == 0 {
		c = k
		goto b
	}
	Fn10354(m, e, i, l1, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = k
		goto h
	}
a:
	return 0
}
func Fn10430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, h, i, j, q, d, r, e, s, t, u, v int32
	var c, f, w, x, g, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 4 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch r {
	case 0:
		goto d
	default:
		c = d
	case 10:
		goto e
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 != 0 {
		goto f
	}
g:
	Fn11702(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A + 28
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i + 1
	if j < i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
j:
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto j
d:
	Fn10099(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	c = d
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11182(m, e, l0+t, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
k:
	c = e + 8
	goto b
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto g
}
func Fn10432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, h, i, j, q, d, r, e, s, t, u, v int32
	var c, f, w, x, g, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 4 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch r {
	case 0:
		goto d
	default:
		c = d
	case 10:
		goto e
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 != 0 {
		goto f
	}
g:
	Fn11704(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A + 28
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i - 1
	if i <= j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
j:
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto j
d:
	Fn10099(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	c = d
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11182(m, e, l0+t, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
k:
	c = e + 8
	goto b
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto g
}
func Fn10568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, u, e, v, w, c, h, i, x, y, d, j, k, z, l int32
	var A, B, f, C, b, n, o, D, E, F, G, H, p, I, J, g int32
	var K, q, L, r, N, O, P, Q int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 12 {
		goto e
	}
	c = e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x == 0 {
		goto g
	}
	d = i
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 8 {
		goto i
	}
	l = c
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 6 {
		goto k
	}
	f = Fn11650(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = f
	n = f
l:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, o, n, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if K == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = m.G0
	m.G0 = Q + 32
	return P + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	c = w
	goto f
g:
	Fn10105(m, h, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = 25638056
		goto h
	}
b:
	return 0
i:
	if j != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if z != 8 {
		goto a
	}
	l = k + 8
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	b = 0
	n = B
	goto l
}
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, x, y, b, k, f, h, l, z, d, i, n, j, A, B int32
	var e, C, D, E, o, p, F, G, H, q, I, J, K, L, g, N int32
	var r, s, t, c, u, O int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 0 {
		goto e
	}
	b = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 8 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, q, b, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = base.B2i32(K != 0)
a:
	u = c
h:
	O = m.G0
	m.G0 = O + 32
	return u
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10101(m, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = 25638056
		goto f
	}
b:
	return 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if g < 0 {
		goto i
	}
	t = g
j:
	if uint32(t) < uint32(r) {
		c = 1
		goto a
	}
k:
	u = 0
	goto h
g:
	f = 0
	if k != 6 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 4 {
		goto l
	}
	p = b
m:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	g = F
	goto c
n:
	G = Fn11642(m, d, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = G
	goto c
l:
	if h == 10 {
		goto o
	}
	d = b
	i = h
p:
	n = i & 255
	if 6 <= uint32(n) {
		goto q
	}
	o = i
r:
	if o&255 != 4 {
		goto n
	}
	p = d
	goto m
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	d = l + 8
	i = z
	goto p
q:
	if n != 6 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < A {
		c = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = 0
	C = Fn11638(m, j+16, B, e, e, e, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 4 {
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	o = E
	goto r
i:
	s = r + g
	if s < 0 {
		goto k
	}
	t = s
	goto j
}
func Fn10799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, y, z, c, l, d, h, n, A, e, i, o, j, B, C int32
	var f, D, E, F, p, q, G, H, I, r, J, K, L, N, g, s int32
	var t, u, k, O, b, v, P int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 0 {
		goto e
	}
	c = l1
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, r, c, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = base.B2i32(L == 0)
a:
	v = b
h:
	P = m.G0
	m.G0 = P + 32
	return v
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10101(m, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = 25638056
		goto f
	}
b:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g < 0 {
		goto i
	}
	k = g
j:
	if uint32(t) <= uint32(k) {
		b = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+s)+16)))
	v = base.B2i32(O == 48)
	goto h
g:
	d = 1
	if l != 6 {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 4 {
		goto k
	}
	q = c
l:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	g = G
	goto c
m:
	H = Fn11642(m, e, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	g = H
	goto c
k:
	if h == 10 {
		goto n
	}
	e = c
	i = h
o:
	o = i & 255
	if 6 <= uint32(o) {
		goto p
	}
	p = i
q:
	if p&255 != 4 {
		goto m
	}
	q = e
	goto l
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	e = n + 8
	i = A
	goto o
p:
	if o != 6 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < B {
		b = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = 0
	D = Fn11638(m, j+16, C, f, f, f, f, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 4 {
		b = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	p = F
	goto q
i:
	u = t + g
	if u < 0 {
		b = d
		goto a
	}
	k = u
	goto j
}
func Fn10899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, e, r, s, t, u, c, f, v, w, x int32
	var g, h, y, z, A, i, j, B, k, l, C, D int32
	_, _ = w, z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t != 0 {
		goto d
	}
	c = n & 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	w = 25493620
	x = *(*int32)(unsafe.Add(a, _consts[105]))
	g = x - 1
	*(*int32)(unsafe.Add(a, _consts[105])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto g
	}
h:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if y != 1 {
		k = h
		goto b
	}
	l = h
i:
	C = Fn10127(m, l0, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
c:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	return u
b:
	return k
j:
	if c == 0 {
		goto k
	}
	z = 25493620
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	i = A - 1
	*(*int32)(unsafe.Add(a, _consts[105])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto l
	}
m:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if B == 1 {
		l = j
		goto i
	}
	k = j
	goto b
e:
	if f == 34 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = c | 2
	return l1 + 28
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[105])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[105])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn11107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 1
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h != 0 {
		goto i
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[105]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[105])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10105(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25638056
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v != 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[105])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10127(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 1
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h == 0 {
		goto i
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[105]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[105])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10105(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25638056
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v != 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[105])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10127(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, f, x, y, b, c, z, A, B, k, C, l, D, n, o int32
	var g, E, F, p, i, d, q, r, s, G, j, t, H, h, I, u int32
	var J, K, L, N, O, P, v int32
	var Q int64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x == 7 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10591(m, f, e, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = P
f:
	return v + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10088(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10587(m, f, e, 14, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y != 4 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z&4 != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+(D|b)<<2)))
	if n != -1 {
		goto i
	}
j:
	i = 0
k:
	if i == 0 {
		goto b
	}
	d = i
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&65280 == 0 {
		h = d
		goto d
	}
	if q&255 == 10 {
		goto m
	}
	j = d
n:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	h = j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(u))) = Q
	v = l1
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(A) <= uint32(b) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B + b<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 0 {
		d = k
		goto l
	}
	goto b
i:
	o = n
o:
	g = o + l
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E != b {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == 0 {
		i = g
		goto k
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p != -1 {
		o = p
		goto o
	}
	goto j
m:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = r + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if G == 0 {
		h = s
		goto d
	}
	j = s
	goto n
a:
	return 0
}
func Fn11173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, n, o, p, q, b, r, h, s, t, c, u, v, i, j int32
	var w, e, f, x, y, g, k, z int32
	var A int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(n)>>(uint(o<<1+6)%32))&3 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + w
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = d + y
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
a:
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch r {
	case 0:
		goto c
	default:
	case 10:
		goto d
	}
e:
	c = Fn9465(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	i = c
g:
	j = d + p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = t
	goto g
f:
	return 0
}
func Fn11340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, r, k, s, f, g, t, l, n, u, h, i, v, o, p int32
	var e, w, q, d, x, y, z, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = r & 4
	if k != 0 {
		goto c
	}
	if uint32(b) < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	return
b:
	if uint32(c) <= uint32(e) {
		goto e
	}
	if k != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = w + e*24
	d = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if d != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	j = 4
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = b
	i = u + b*24 + 8
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != 0 {
		e = h
		goto b
	}
	o = 1
	p = h + o
	if c != p {
		h = p
		i = i + 24
		goto i
	}
	j = o
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = b
	g = s + b<<4 + 8
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != 0 {
		e = f
		goto b
	}
	l = 1
	n = f + l
	if c != n {
		f = n
		g = g + 16
		goto k
	}
	j = l
	goto a
c:
	if uint32(b) < uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn11394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, c, w, b, x, d, e, l, f, y, g, z, A, n, B, o int32
	var p, q, r, C, s, D, t, E, h, F, i, G, j, H, I, J int32
	var u, k, K, L int32
	var N int64
	_, _ = z, H
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w&33554431 == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	b = Fn9853(m, c+8, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
	g = d
e:
	z = Fn11745(m, l0, g, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = g
	p = n
	q = B
f:
	if d != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	t = D - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	if l3 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(G) {
		u = h
		k = i
		goto k
	}
	j = i
l:
	H = Fn11745(m, l0, j, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = J
	k = j
k:
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(u+k+15))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = k
c:
	m.G0 = c + 16
	return
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = l + d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(y) {
		o = f
		p = e
		q = l
		goto f
	}
	g = f
	goto e
g:
	r = 16
	base.MemoryCopy(m, p+q+r, b+r, d)
	goto h
i:
	Fn28045(m, b)
	a = m.M
	goto b
j:
	j = 1
	goto l
}
func Fn11494(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, h, q, r, e, c, i, d, s, t int32
	var u, v, f, w, x, y, z, A, B, C, g int32
	_, _, _, _, _ = k, o, w, z, B
	j = m.G0
	b = j - 320
	m.G0 = b
	k = 25642792
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	if l == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[107]))
	if h <= 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	e = q + r*(h-1)
h:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(c == 123)&base.B2i32(l0 != 125) != 0 {
		goto b
	}
	if base.B2i32(c == 91)&base.B2i32(l0 != 93) != 0 {
		goto b
	}
	if l0 == 41 {
		goto c
	}
	if c != 40 {
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	d = Fn27984(m, b - -64, 256, 9269165, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[111]))
	if t != i {
		goto i
	}
	f = d
j:
	if l0 != 0 {
		goto k
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	z = Fn9987(m, y, b - -64, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
e:
	m.G0 = b + 320
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	o = Fn10008(m, n, 0, 9269179, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = -1
		goto e
	}
a:
	return 0
c:
	B = 25642792
	C = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = C - 1
	g = 0
	goto e
g:
	e = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	u = Fn27984(m, b - -64 + d, 256-d, 8958762, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u + d
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	w = Fn27984(m, b - -64 + f, 256-f, 9269086, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11600(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, f, r, s, t, u, g, v, h, w, c, d, x int32
	var y, z, A, i, B, C, j, e, D, E, F, G, H, k, I, l int32
	var J, K, L, N, n, O int32
	_, _, _ = E, G, K
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&15 == 1 {
		goto b
	}
	if b&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b | 256
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f == 7275 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = g
g:
	if h != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[112]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w+c<<2))) = l0 | 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&512 == 0 {
		goto h
	}
	i = d
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1024 <= uint32(i) {
		goto j
	}
k:
	Fn9443(m, l0-C)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25638688
	L = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(N+c<<2))) = L<<(uint(n)%32) | n
b:
	O = m.G0
	m.G0 = O + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v
	goto g
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if s == 0 {
		goto c
	}
	goto f
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d | 512
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = A
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j & 1023
	e = int32(uint32(j)>>10) & 1048575
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	if 524288 <= uint32(D) {
		goto l
	}
	E = 25641976
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	G = 25641992
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	k = 1
	*(*int32)(unsafe.Add(a, _consts[116])) = H - k
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(I+e<<(uint(l)%32)))) = F<<(uint(l)%32) | k
m:
	goto k
l:
	Fn11218(m, l0, e)
	a = m.M
	goto m
}
func Fn11614(m *base.Module) {
	a := m.M
	var A, g, B, b, c, d, C, D, h, i, j, E, k, l, n, o int32
	var p, F, q, r, e, s, G, t, u, v, H, f, w, x, I, y int32
	var J, z int32
	_ = A
	A = 25638388
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
	B = *(*int32)(unsafe.Add(a, _consts[81]))
	if g != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[81])) = B
	return
c:
	b = g
e:
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d&1 != 0 {
		goto f
	}
	h = d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 1 {
		goto h
	}
	j = 25643192
i:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 2
	l = *(*int32)(unsafe.Add(a, _consts[119]))
	n = l << (uint(k) % 32)
	o = h + E<<(uint(k)%32) + n
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p {
	case 0, 2:
		f = c
		w = i
		goto j
	default:
	}
	m.T0[p].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 1 {
		goto b
	}
	q = 4
	r = n - q
	e = o + q
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto b
	}
	m.T0[s].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 4
	u = r - t
	if u != 0 {
		r = u
		e = e + t
		goto k
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	f = v
	w = H
j:
	if w&255 == 1 {
		goto l
	}
	x = f + 60
m:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	J = *(*int32)(unsafe.Add(a, uint32(f)+44))
	z = *(*int32)(unsafe.Add(a, uint32(b+I<<(uint(y)%32)+J<<(uint(y)%32)+32)))
	if z != 0 {
		b = z
		goto e
	}
	goto d
f:
	C = *(*int32)(unsafe.Add(a, _consts[46]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	h = D
	goto g
h:
	j = 25643196
	goto i
a:
	return
l:
	x = b + 28
	goto m
}
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = n | o<<4&240
	if e != 68 {
		goto c
	}
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto d
	case 1:
		d = f
		goto b
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
e:
	h = base.I32_div_s(c, b)
	if c == h*b {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
a:
	j = 5
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
b:
	return d
h:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
l:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
c:
	switch e - 69 {
	case 0:
		goto h
	default:
		d = 2
		goto b
	case 15:
		goto j
	case 16:
		goto l
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto g
m:
	return 1
k:
	return 1
i:
	return 1
}
func Fn11680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, S, f, T, q, C, g, h, U, r, s, t, u, D, E, F int32
	var v, G, i, j, V, W, H, I, J, X, Y, k, b, c, l, K int32
	var n, o, Z, w, x, y, z, L, N, O, A, P, p, d, aa, ab int32
	var Q, ac, ad, ae, R, af, e int32
	B = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if S == 6 {
		goto g
	}
	j = Fn11655(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 6 {
		goto h
	}
	H = j
	I = j
i:
	J = Fn11655(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = H
	b = I
	c = J
	l = J
j:
	if k == l {
		goto k
	}
	K = 16
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = base.B2i32(uint32(n) < uint32(o))
	if uint32(n) < uint32(o) {
		goto l
	}
	w = o
m:
	x = 0
	if w == x {
		p = x
		goto d
	}
	y = k + K
	z = l + K
	L = w
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if N == O {
		goto o
	}
	p = N - O
d:
	if p != 0 {
		d = p
		goto e
	}
	d = base.B2i32(uint32(o) < uint32(n)) - Z
e:
	if b == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	if c == 0 {
		e = d
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		e = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	R = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = d
		goto b
	}
	Fn9443(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = d
b:
	return e
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j
	b = j
	c = B
	l = Y
	goto j
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if T != 6 {
		H = f
		I = 0
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == f {
		goto p
	}
	C = 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	U = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto q
	}
	r = h
r:
	s = 0
	if r == s {
		i = s
		goto f
	}
	t = f + C
	u = q + C
	D = r
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if E == F {
		goto t
	}
	i = E - F
f:
	if i != 0 {
		e = i
		goto b
	}
	return base.B2i32(uint32(h) < uint32(g)) - U
p:
	return 0
q:
	r = g
	goto r
t:
	v = 1
	G = D - v
	if G != 0 {
		t = t + v
		u = u + v
		D = G
		goto s
	}
	i = s
	goto f
a:
	return 0
k:
	d = B
	goto e
l:
	w = n
	goto m
o:
	A = 1
	P = L - A
	if P != 0 {
		y = y + A
		z = z + A
		L = P
		goto n
	}
	p = x
	goto d
}
func Fn11690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, k, d, e, l, n, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch i - 1 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
		g = l0
	case 5:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
i:
	m.G0 = b + 16
	return g
a:
	g = l1
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+72))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, 19)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if j < 58 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = 0
	e = Fn11638(m, c+16, k, l1, l1, 1, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	if e != 0 {
		goto a
	}
	goto n
b:
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11872(m, 2, 8565988, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z&254 == 4 {
		goto a
	}
	goto c
	goto c
}
func Fn11733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, g, z, l, A, c, b, B, C, D, h, n, o, E, F int32
	var p, G, H, i, I, d, q, J, j, e, r, s, k, t, u, f int32
	var K, L, v, w, N int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(z) < 1073741824 {
		c = g
		goto b
	}
	l = Fn11500(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	w = 0
e:
	N = m.G0
	m.G0 = N + 32
	return w
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn9474(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + h
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(base.B2i32(l2 != n))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23224604
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	o = Fn11732(m, c, h, h, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(base.B2i32(F == 0))
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	i = m.T0[H].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(d)
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == d {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = J + 8
	e = d
	r = q * 24
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s != 0 {
		goto g
	}
	k = e
h:
	t = 24
	u = r - t
	if u != 0 {
		j = j + t
		e = k
		r = u
		goto f
	}
	f = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	K = Fn11282(m, i, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		v = 0
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
		w = b
		goto e
	}
a:
	return 0
g:
	if s != 12 {
		f = e
		goto c
	}
	k = e + 1
	goto h
}
func Fn11826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, U, V, b, q, W, X, Y, r, Z, s, aa, t, u, e, ab int32
	var ac, v, j, f, w, c, x, ad, g, y, ae, z, d, A, af, ag int32
	var ah, B, ai, C, aj, D, E, h, ak, al, F, k, l, G, am, an int32
	var ao, H, ap, aq, I, J, K, ar, as, at, L, au, N, av, O, P int32
	var i, aw, ax, Q, n, o, R, ay, az, aA, S, aB, aC, T, aD int32
	_ = V
	p = 25639280
	U = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[122])) = U
	V = 25639232
	b = int32(uint32(l0) >> 3)
	q = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if W&4 != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	t = *(*int32)(unsafe.Add(a, uint32(s+(aa|b)<<2)))
	if t == -1 {
		j = q
		goto b
	}
	u = t
m:
	e = u + s
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab != b {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ac != 0 {
		goto e
	}
	f = e
f:
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	c = w & -4
	switch w&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	T = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	aD = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aD - T) >> 4
	return
b:
	f = j
	goto f
l:
	X = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(b) < uint32(X) {
		goto p
	}
q:
	f = 0
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, _consts[124]))
	r = Y + b<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Z != 0 {
		j = r
		goto b
	}
	goto q
r:
	j = q
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != -1 {
		u = v
		goto m
	}
	goto r
n:
	K = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar&4 != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(av|b)<<2)))
	if O == -1 {
		n = K
		goto c
	}
	P = O
t:
	i = P + N
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw != b {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ax != 0 {
		goto g
	}
	o = i
h:
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	ay = *(*int32)(unsafe.Add(a, _consts[127]))
	if R == ay {
		goto u
	}
	S = R
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	aB = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 13
	aC = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = aC + 16
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = ad
	y = x * 24
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ae == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z&3 != 1 {
		goto i
	}
	d = z & -4
	A = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af&4 != 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+(aj|b)<<2)))
	if D == -1 {
		k = A
		goto d
	}
	E = D
y:
	h = E + C
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != b {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if al != 0 {
		goto j
	}
	l = h
k:
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	am = *(*int32)(unsafe.Add(a, _consts[127]))
	if G == am {
		goto z
	}
	H = G
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 13
	aq = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = aq + 16
i:
	I = 24
	J = y - I
	if J != 0 {
		g = g + I
		y = J
		goto w
	}
	goto a
d:
	l = k
	goto k
x:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(b) < uint32(ag) {
		goto B
	}
C:
	l = 0
	goto k
B:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ah + b<<4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ai != 0 {
		k = B
		goto d
	}
	goto C
D:
	k = A
	goto d
j:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != -1 {
		E = F
		goto y
	}
	goto D
z:
	Fn11225(m, p)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[122]))
		H = ao
		goto A
	}
E:
	return
c:
	o = n
	goto h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b) < uint32(as) {
		goto F
	}
G:
	o = 0
	goto h
F:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = at + b<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if au != 0 {
		n = L
		goto c
	}
	goto G
H:
	n = K
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != -1 {
		P = Q
		goto t
	}
	goto H
u:
	Fn11225(m, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, _consts[122]))
	S = aA
	goto v
}
func Fn11827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, e, l, F, n, o, G, p, q, H, I, d int32
	var i, f, r, J, K, L, s, N, t, O, u, v, g, P, Q, w int32
	var j, c, R, S, T, U, x, y, z, V, k, A, W, h, X int32
	var Y int64
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	D = Fn9565(m, C, 8389974, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 10 {
		goto h
	}
	p = e
	q = n
i:
	if q&255 != 8 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = I - 48
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	f = int32(uint32(i) >> 3)
	r = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J&4 != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(O|f)<<2)))
	if u == -1 {
		j = r
		goto c
	}
	v = u
l:
	g = v + t
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if P != f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if Q != 0 {
		goto d
	}
	c = g
e:
	if c == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		h = c
		goto f
	}
	if x&255 == 10 {
		goto n
	}
	k = c
o:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	h = k
f:
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
b:
	m.G0 = b + 32
	return
a:
	return
g:
	l = 0
	Fn11878(m, l, 8631748, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = G
	goto i
j:
	Fn11880(m, 8491535, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	c = j
	goto e
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(K) {
		goto p
	}
q:
	c = 0
	goto e
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = L + f<<4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 0 {
		j = s
		goto c
	}
	goto q
r:
	j = r
	goto c
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		v = w
		goto l
	}
	goto r
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn11878(m, 0, 8631773, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if V == 0 {
		h = z
		goto f
	}
	k = z
	goto o
}
func Fn11832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, z, n, o, A, e, B, g, p, C, D, E, q, F int32
	var r, G, s, t, h, H, I, u, i, f, b, v, J, K, w, x int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, c int32
	var j, Y, y float64
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto g
	}
	n = l1
	o = k
h:
	if o&255 != 8 {
		goto i
	}
	e = l0 - 48
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	g = int32(uint32(B) >> 3)
	p = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C&4 != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+(G|g)<<2)))
	if s == -1 {
		i = p
		goto c
	}
	t = s
k:
	h = t + r
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if H != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		goto d
	}
	f = h
e:
	if f == 0 {
		c = d
		goto a
	}
	if l2 != 0 {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	c = base.B2i32(X != 1)
a:
	return c
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = z
	goto h
i:
	Fn11880(m, 8491535, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return 0
	}
f:
	return 0
c:
	f = i
	goto e
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(g) < uint32(D) {
		goto m
	}
n:
	f = 0
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = E + g<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if F != 0 {
		i = q
		goto c
	}
	goto n
o:
	i = p
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != -1 {
		t = u
		goto k
	}
	goto o
l:
	b = f
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v == 10 {
		W = *(*int32)(unsafe.Add(a, uint32(b)))
		b = W + 8
		goto p
	}
	switch v - 3 {
	case 0:
		goto b
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
	default:
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	return base.B2i32(V != 0)
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if R == 3283 {
		c = 1
		goto a
	}
	S = Fn11669(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	return S
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	return base.B2i32(O != 0)
b:
	return 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 1 < uint32(x) {
		goto b
	}
	if x == 0 {
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L == 48 {
		c = d
		goto a
	}
	goto b
r:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	y = j
w:
	if base.F64_ne(y, float64(0)) != 0 {
		goto b
	}
	c = d
	goto a
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	return base.B2i32(J != 0)
v:
	Fn11645(m, 18)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	y = Y
	goto w
}
func Fn11939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, b, c, h, i, t, u, v, w, x, y, z, A, B, C int32
	var j, k, d, l, D, E, F, G, H, n, o, e, p, q, I, f int32
	var J, K, r int32
	var L int64
	_ = B
	g = 0
	s = m.G0
	b = s - 224
	m.G0 = b
	c = g
	h = -1
	i = g
c:
	if h != 1 {
		goto d
	}
	d = c
	l = i
e:
	if l == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[128])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn11770(m, b+180)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	F = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn11940(m, l1, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
h:
	m.G0 = b + 224
	return r
a:
	H = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = Fn28022(m, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if u != v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn11763(m, b+180, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+209)) = uint8(A)
	B = 25638312
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = b + 16
	j = b + 16
	k = b + 12
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	d = C
	l = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	w = Fn11937(m, l0, l1, 400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	r = w
	goto h
l:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn8949(m, b+180)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
i:
	n = int32(L)
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	p = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == p {
		goto m
	}
	f = 0
n:
	if f != 0 {
		goto o
	}
	Fn12165(m, e, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f = q
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c = J
	h = f
	i = o
	goto c
}
func Fn12062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, i, j, u, k, g, l, c, n, b, o, d, v, p, w int32
	var x, y, h, q, e, r, z, s int32
	f = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if t == f {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[132]))
	if l0 == 0 {
		goto a
	}
	if l0 < c {
		goto d
	}
	if c <= 0 {
		goto a
	}
	n = c & 3
	if 4 <= uint32(c) {
		goto e
	}
	q = f
f:
	e = q << 2
	r = n
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(e+l1))) = z
	s = r - 1
	if s != 0 {
		e = e + 4
		r = s
		goto g
	}
a:
	return c
b:
	i = 64
	j = m.Gophper.User_ids(m, int32(25667136), i)
	a = m.M
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(u)
	k = 0
	if k < j {
		goto h
	}
	g = k
i:
	if 64 <= g {
		goto j
	}
	l = g
k:
	*(*int32)(unsafe.Add(a, _consts[132])) = l
	goto c
h:
	g = j
	goto i
j:
	l = i
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[87])) = 28
	return -1
e:
	b = 0
	o = f
l:
	d = b + l1
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	p = 4
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(d+p))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = y
	h = o + p
	if c&2147483644 != h {
		b = b + 16
		o = h
		goto l
	}
	if n == 0 {
		goto a
	}
	q = h
	goto f
}
func Fn12087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, a, e, f, c, d, h, i int64
	var k, l, g, n, o, p, q int32
	j = 0
	if 62 < uint32(l0-1) {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	switch l0 - 9 {
	case 0, 10:
		goto a
	default:
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	if l1 == 0 {
		goto g
	}
	l = 136
	base.MemoryCopy(m, l0*l+25688080, l1, l)
	g = 25688352
	a = 1
	e = j
	f = j
h:
	n = *(*int32)(unsafe.Add(b, uint32(g-136)))
	if n == 3205 {
		goto i
	}
	if n == 0 {
		c = e
		d = f
		goto b
	}
	c = int64(1)<<(uint(a)%64) | e
	d = f
b:
	if a != 63 {
		goto j
	}
	m.Gophper.Sig_watch(m, c, d)
	b = m.M
	p = *(*int32)(unsafe.Add(b, _consts[137]))
	if p != 8634 {
		goto k
	}
	q = 0
l:
	return q
a:
	*(*int32)(unsafe.Add(b, _consts[87])) = 28
	return -1
e:
	k = 136
	base.MemoryCopy(m, l2, l0*k+25688080, k)
	goto f
g:
	return 0
i:
	c = e
	d = f | int64(1)<<(uint(a)%64)
	goto b
j:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o != 3205 {
		goto m
	}
	h = c
	i = d | int64(2)<<(uint(a)%64)
c:
	g = g + 272
	a = a + 2
	e = h
	f = i
	goto h
m:
	if o == 0 {
		h = c
		i = d
		goto c
	}
	h = int64(2)<<(uint(a)%64) | c
	i = d
	goto c
k:
	*(*int32)(unsafe.Add(b, _consts[137])) = 8634
	*(*int32)(unsafe.Add(b, _consts[138])) = p
	q = 0
	goto l
}
func Fn12125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, A, k, B, f, C, D, l, E, F, G, n, g, o, h int32
	var H, i, I, J, p, K, b, q, r, s, c, L, N, O, t, P int32
	var u, v, w, x, d, Q, R, S, T, y, U, V, z int32
	_, _, _ = I, N, R
	j = l2 + 5
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto b
	}
	f = j
c:
	C = Fn11745(m, l0, f, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f != -1 {
		goto d
	}
	l = 0
e:
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		i = 4
		goto g
	}
	g = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = o + 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(H) {
		b = h
		q = g
		r = o
		goto i
	}
	i = h
g:
	I = Fn11745(m, l0, i, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = i
	q = p
	r = K
i:
	*(*int32)(unsafe.Add(a, uint32(q+r)+16)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	c = l2 + b
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) <= uint32(c) {
		goto j
	}
	u = b
	v = s
k:
	if l2 != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	x = 1
	d = c + x
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(d) {
		goto n
	}
	y = w
o:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d+y+15))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d
	z = x
p:
	return z
b:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = A + j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(B) {
		g = e
		goto h
	}
	f = k
	goto c
a:
	return 0
d:
	l = C
	goto e
f:
	Fn9518(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		z = 0
		goto p
	}
	Fn10012(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
j:
	N = Fn11745(m, l0, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = P
	v = t
	goto k
l:
	base.MemoryCopy(m, u+v+16, l1, l2)
	goto m
n:
	R = Fn11745(m, l0, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = T
	goto o
}
func Fn12292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, u, e, o, f, p, g, q, b, r, v, w, x, y, h int32
	var z, i, A, s, c, j, t, k, l int32
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = u - 1
	o = e & l4
	f = n + o*20
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == d {
		goto h
	}
	g = 0
	q = p
	b = f
i:
	if q != l4|-2147483648 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto b
	}
	if l1 != r {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != l2 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == l3 {
		goto c
	}
b:
	y = Fn28015(m, r, l1)
	a = m.M
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	z = Fn28015(m, h, l2)
	a = m.M
	if z == 0 {
		goto e
	}
a:
	s = g + (o + 1)
	if s&e != 0 {
		goto j
	}
	c = n
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		k = c
		l = d
		goto f
	}
	t = g + 1
	if uint32(t) <= uint32((s-j)&e) {
		g = t
		q = j
		b = c
		goto i
	}
	k = c
	l = d
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	return f
c:
	k = b
	l = 1
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l3 == 0 {
		goto g
	}
	if i == 0 {
		goto g
	}
	A = Fn28015(m, i, l3)
	a = m.M
	if A != 0 {
		goto a
	}
	goto c
d:
	if l2|h != 0 {
		goto a
	}
	goto e
g:
	if l3|i != 0 {
		goto a
	}
	goto c
j:
	c = b + 20
	goto k
}
func Fn12301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, c, k, B, l, n, d, C, o, b, p, D, q, r, s int32
	var t, E, F, u, v, w, x, f, g, G, h, e, H, I, y, J int32
	var z, A, K int32
	i = 0
	if l0 == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = c + j*20
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto e
	}
	l = c
f:
	n = l + 20
	if uint32(n) < uint32(k) {
		goto g
	}
	d = c
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		l = d
		goto f
	}
	o = d
i:
	b = o
	p = i
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12372(m, q, l1, r, s, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto a
	}
	u = s
	v = t
	w = r
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != g {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != u {
		goto m
	}
	if h == v {
		goto a
	}
	e = h
d:
	Fn12372(m, x, l1, g, f, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		u = f
		v = e
		w = g
		goto k
	}
a:
	y = b + 20
	if uint32(k) <= uint32(y) {
		goto n
	}
	z = y
o:
	A = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(K) {
		b = z
		p = A
		goto j
	}
b:
	return
e:
	o = c
	goto i
g:
	d = n
	goto h
c:
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = G
	goto d
m:
	e = h
	goto d
n:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = J
	goto o
}
func Fn12330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, f, d, c, h, e, g, n, o, i, j, p, q, r, k, s int32
	var a int32
	l = m.G0
	f = l - 16
	m.G0 = f
	d = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if -65 < d {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32(c) <= 223 {
		goto d
	}
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
	if -65 < h {
		goto b
	}
	if uint32(c) <= 239 {
		goto e
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
	if -65 < o {
		goto b
	}
	if c == 240 {
		goto f
	}
	i = 4
	if uint32(c) < 244 {
		a = i
		goto a
	}
	if c != 244 {
		goto b
	}
	if uint32(d) < 4294967184 {
		a = i
		goto a
	}
b:
	j = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p)+52)))
	if q&32 != 0 {
		a = j
		goto a
	}
	Fn12392(m, l0, 81)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(b, uint32(k)+52))
	*(*int32)(unsafe.Add(b, uint32(k)+52)) = s | 32
	a = j
a:
	m.G0 = f + 16
	return a
d:
	if uint32(c) < 194 {
		goto b
	}
	a = 2
	goto a
e:
	e = 3
	switch c - 224 {
	case 0:
		goto g
	default:
		a = e
		goto a
	case 13:
		goto h
	case 15:
	}
	if d != -65 {
		a = e
		goto a
	}
	if uint32(h) < 4294967230 {
		a = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = l2
	g = 0
	Fn12393(m, l0, 1, 9, 3, g, g, g, g, 8580673, f)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	a = e
	goto a
h:
	if 4294967199 < uint32(d) {
		goto b
	}
	a = e
	goto a
g:
	if uint32(d) < 4294967200 {
		goto b
	}
	a = e
	goto a
c:
	return 0
f:
	if uint32(d) < 4294967184 {
		goto b
	}
	a = 4
	goto a
}
func Fn12333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, v, b, w, x, y, z, A, B, c, g, r, s, C, D int32
	var E, l, q, F, d, G, H, I, J, K, L, e, k, N, h, n int32
	var O, P, Q, i, R, t, o, S, p, T, j int32
	u = m.G0
	f = u - 32
	m.G0 = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if v&16 == 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if s != 0 {
		goto l
	}
	l = 0
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 1 {
		h = l
		n = q
		goto g
	}
	if l != 0 {
		h = l
		n = q
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if F&16 == 0 {
		goto n
	}
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch G - 97 {
	case 0:
		goto o
	default:
		e = d
	case 6:
		goto p
	case 11:
		goto q
	case 16:
		goto r
	}
a:
	k = e
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = k
	n = N
g:
	if n != 1 {
		i = h
		goto i
	}
	if h != 0 {
		i = h
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O != l0 {
		goto h
	}
	P = Fn12439(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	i = P
i:
	if i != 0 {
		goto s
	}
h:
	Fn12320(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	j = 0
c:
	m.G0 = f + 32
	return j
j:
	b = 0
	if l1 == b {
		c = b
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch w - 97 {
	case 0:
		goto t
	default:
		c = b
	case 6:
		goto u
	case 11:
		goto v
	case 16:
		goto w
	}
b:
	g = c
f:
	if g != 0 {
		j = g
		goto c
	}
	goto k
w:
	B = Fn12692(m, l1, 8454078)
	a = m.M
	if B == 0 {
		c = b
		goto b
	}
	c = 25498320
	goto b
t:
	z = Fn12692(m, l1, 8628297)
	a = m.M
	if z != 0 {
		goto x
	}
	A = Fn12692(m, l1, 8523330)
	a = m.M
	if A == 0 {
		c = b
		goto b
	}
	g = 25498240
	goto f
u:
	y = Fn12692(m, l1, 8479061)
	a = m.M
	if y == 0 {
		c = b
		goto b
	}
	g = 25498080
	goto f
v:
	x = Fn12692(m, l1, 8473308)
	a = m.M
	if x == 0 {
		c = b
		goto b
	}
	g = 25498000
	goto f
x:
	g = 25498160
	goto f
s:
	t = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if t == 3 {
		goto y
	}
	if l2 == 0 {
		j = i
		goto c
	}
	if t != 2 {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	p = 0
	Fn12393(m, l0, 1, 29, 3, l1, p, p, p, 9346610, f+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	j = p
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.T0[s].(func(*base.Module, int32, int32) int32)(m, C, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		l = D
		goto m
	}
e:
	return 0
n:
	h = 0
	n = 1
	goto g
r:
	L = Fn12692(m, l1, 8454078)
	a = m.M
	if L == 0 {
		e = d
		goto a
	}
	e = 25498320
	goto a
o:
	J = Fn12692(m, l1, 8628297)
	a = m.M
	if J != 0 {
		goto z
	}
	K = Fn12692(m, l1, 8523330)
	a = m.M
	if K == 0 {
		e = d
		goto a
	}
	k = 25498240
	goto d
p:
	I = Fn12692(m, l1, 8479061)
	a = m.M
	if I == 0 {
		e = d
		goto a
	}
	k = 25498080
	goto d
q:
	H = Fn12692(m, l1, 8473308)
	a = m.M
	if H == 0 {
		e = d
		goto a
	}
	k = 25498000
	goto d
z:
	k = 25498160
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	o = 0
	Fn12393(m, l0, 1, 28, 3, l1, o, o, o, 9310437, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	j = o
	goto c
}
func Fn12376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, d, F, q, e, j, r, G, s, t, f, u, k, v int32
	var b, c, w, x, y, z, H, g, h, I, A, i, B, C, l, D int32
	var E, J int32
	_ = I
	n = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	o = n - l1
	if 0 < l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = o
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	q = n
d:
	e = q - 1
	j = F + e*20
	r = *(*int32)(unsafe.Add(a, uint32(p+e<<3)))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = t & (f - 1)
	k = s + u<<3
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		goto f
	}
	b = k
	c = 0
	w = u
	x = v
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 2147483647 {
		goto h
	}
	if x != t {
		g = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(p+y<<3)))
	if H == r {
		E = b
		goto i
	}
	g = c
a:
	h = w + 1
	I = base.B2i32(h == f)
	if h == f {
		goto j
	}
	A = h
k:
	if h == f {
		goto l
	}
	i = b + 8
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		b = i
		c = g
		w = A
		x = B
		goto g
	}
	C = i
	l = g
n:
	if l != 0 {
		goto o
	}
	D = C
p:
	E = D
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = J
q:
	if o < e {
		q = e
		goto d
	}
	goto c
e:
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	goto q
f:
	C = k
	l = 0
	goto n
h:
	if c != 0 {
		goto r
	}
	z = b
s:
	g = z
	goto a
r:
	z = c
	goto s
j:
	A = 0
	goto k
l:
	i = s
	goto m
o:
	D = l
	goto p
}
func Fn12606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, r, s, b, t, u, e, f, v, g, h, w, i, j, x int32
	var y, z, A, B, k, C, D, l, E, F, n, G, H, I, o, p int32
	var J int32
	var c int64
	d = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	o = d
f:
	p = o
g:
	J = m.G0
	m.G0 = J + 32
	return p
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	p = b
	goto g
b:
	Fn12516(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12602(m, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n != 0 {
		goto r
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	goto f
h:
	f = Fn12689(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		goto b
	}
	goto i
j:
	h = Fn12689(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if h == 0 {
		goto b
	}
	goto k
l:
	j = Fn12603(m, 0, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	goto m
n:
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto o
p:
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[E].(func(*base.Module, int32))(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto q
r:
	Fn12868(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bB, i, j, am, an, b, ao, k, r, bC, s, bD, ap, aq, ar int32
	var as, D, at, au, av, E, aw, ax, ay, az, t, F, aA, G, aB, aC int32
	var aD, H, aE, aF, I, J, K, aG, aH, L, N, O, aI, bE, bF, bG int32
	var d, aJ, l, u, v, bH, w, bI, aK, aL, aM, aN, P, aO, aP, aQ int32
	var Q, aR, aS, aT, aU, x, R, aV, S, aW, aX, aY, T, aZ, a0, U int32
	var V, W, a1, a2, X, Y, Z, a3, bJ, bK, bL, e, a4, n, y, o int32
	var bM, z, bN, a5, a6, a7, a8, aa, a9, ba, bb, ab, bc, bd, be, bf int32
	var bg, ac, bh, bi, ad, ae, af, bj, bO, bP, bQ, f, bk, p, A, q int32
	var bR, B, bS, bl, bm, bn, bo, ag, bp, bq, br, ah, bs, bt, bu, bv int32
	var bw, ai, bx, by, aj, ak, al, bz, bT, bU, bV, g, bA, C, bW, bX int32
	var c int32
	_ = bW
	h = 0
	bB = m.G0
	i = bB - 16
	m.G0 = i
	if l0 == h {
		c = h
		goto a
	}
	if l1 == 0 {
		c = h
		goto a
	}
	if l2 == 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		c = h
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if an == am {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if b == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if k == 0 {
		goto h
	}
	r = 0
	bC = m.G0
	s = bC - 16
	m.G0 = s
	if k == r {
		d = r
		goto c
	}
	if j == 0 {
		d = r
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD == 0 {
		d = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aq = base.I32_rotl(ap, int32(15))
	ar = ap ^ 15104
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as != 0 {
		goto l
	}
	ay = aq
	az = ar
m:
	t = az * 9
	F = base.I32_rotl(ay+t, int32(7)) * 5
	if b == 0 {
		I = F
		J = t
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aA == 0 {
		I = F
		J = t
		goto i
	}
	G = b + 1
	aB = aA
	aC = F
	aD = t
n:
	H = (aD + aB&255) * 9
	aE = base.I32_rotl(H+aC, int32(7)) * 5
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aF != 0 {
		G = G + 1
		aB = aF
		aC = aE
		aD = H
		goto n
	}
	I = aE
	J = H
i:
	K = 0
	aG = J * 9
	aH = 5
	L = base.I32_rotl(I+aG, int32(7)) * aH
	N = L ^ aG + base.I32_rotl(L, int32(14))
	O = N ^ L + base.I32_rotl(N, int32(26))
	aI = O ^ N + base.I32_rotl(O, aH)
	bE = Fn12292(m, k, j, b, K, aI^O+base.I32_rotl(aI, int32(24)), s+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bF == K {
		d = K
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	d = bG
c:
	m.G0 = s + 16
	if d != 0 {
		c = d
		goto a
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aJ == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = 0
	bH = m.G0
	w = bH - 16
	m.G0 = w
	if l == v {
		e = v
		goto d
	}
	if u == 0 {
		e = v
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bI == 0 {
		e = v
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aL = base.I32_rotl(aK, int32(15))
	aM = aK ^ 15104
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aN != 0 {
		goto o
	}
	aT = aL
	aU = aM
p:
	x = aU * 9
	R = base.I32_rotl(aT+x, int32(7)) * 5
	if b == 0 {
		U = R
		V = x
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aV == 0 {
		U = R
		V = x
		goto j
	}
	S = b + 1
	aW = aV
	aX = R
	aY = x
q:
	T = (aY + aW&255) * 9
	aZ = base.I32_rotl(T+aX, int32(7)) * 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a0 != 0 {
		S = S + 1
		aW = a0
		aX = aZ
		aY = T
		goto q
	}
	U = aZ
	V = T
j:
	W = 0
	a1 = V * 9
	a2 = 5
	X = base.I32_rotl(U+a1, int32(7)) * a2
	Y = X ^ a1 + base.I32_rotl(X, int32(14))
	Z = Y ^ X + base.I32_rotl(Y, int32(26))
	a3 = Z ^ Y + base.I32_rotl(Z, a2)
	bJ = Fn12292(m, l, u, b, W, a3^Z+base.I32_rotl(a3, int32(24)), w+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bK == W {
		e = W
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	e = bL
d:
	m.G0 = w + 16
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = e
a:
	m.G0 = i + 16
	return c
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a4 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	if n == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 0
	bM = m.G0
	z = bM - 16
	m.G0 = z
	if n == o {
		f = o
		goto e
	}
	if y == 0 {
		f = o
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bN == 0 {
		f = o
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 != 0 {
		goto r
	}
	be = a6
	bf = a7
s:
	bg = bf * 9
	ac = 0
	bh = bg * 9
	bi = 5
	ad = base.I32_rotl(base.I32_rotl(be+bg, int32(7))*5+bh, int32(7)) * bi
	ae = ad ^ bh + base.I32_rotl(ad, int32(14))
	af = ae ^ ad + base.I32_rotl(ae, int32(26))
	bj = af ^ ae + base.I32_rotl(af, bi)
	bO = Fn12292(m, n, y, o, ac, bj^af+base.I32_rotl(bj, int32(24)), z+12)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bP == ac {
		f = ac
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	f = bQ
e:
	m.G0 = z + 16
	if f != 0 {
		c = f
		goto a
	}
k:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bk == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	if p == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 0
	bR = m.G0
	B = bR - 16
	m.G0 = B
	if p == q {
		g = q
		goto f
	}
	if A == 0 {
		g = q
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bS == 0 {
		g = q
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bm = base.I32_rotl(bl, int32(15))
	bn = bl ^ 15104
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bo != 0 {
		goto t
	}
	bu = bm
	bv = bn
u:
	bw = bv * 9
	ai = 0
	bx = bw * 9
	by = 5
	aj = base.I32_rotl(base.I32_rotl(bu+bw, int32(7))*5+bx, int32(7)) * by
	ak = aj ^ bx + base.I32_rotl(aj, int32(14))
	al = ak ^ aj + base.I32_rotl(ak, int32(26))
	bz = al ^ ak + base.I32_rotl(al, by)
	bT = Fn12292(m, p, A, q, ai, bz^al+base.I32_rotl(bz, int32(24)), B+12)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bU == ai {
		g = ai
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	g = bV
f:
	m.G0 = B + 16
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = g
	goto a
l:
	D = j + 1
	at = as
	au = aq
	av = ar
v:
	E = (av + at&255) * 9
	aw = base.I32_rotl(E+au, int32(7)) * 5
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ax != 0 {
		D = D + 1
		at = ax
		au = aw
		av = E
		goto v
	}
	ay = aw
	az = E
	goto m
o:
	P = u + 1
	aO = aN
	aP = aL
	aQ = aM
w:
	Q = (aQ + aO&255) * 9
	aR = base.I32_rotl(Q+aP, int32(7)) * 5
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != 0 {
		P = P + 1
		aO = aS
		aP = aR
		aQ = Q
		goto w
	}
	aT = aR
	aU = Q
	goto p
r:
	aa = y + 1
	a9 = a8
	ba = a6
	bb = a7
x:
	ab = (bb + a9&255) * 9
	bc = base.I32_rotl(ab+ba, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bd != 0 {
		aa = aa + 1
		a9 = bd
		ba = bc
		bb = ab
		goto x
	}
	be = bc
	bf = ab
	goto s
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	C = 0
	bW = Fn12600(m, l0, l2, 534, 2, bA, C, C, C, 9311002, i)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto y
	}
	c = C
	goto a
t:
	ag = A + 1
	bp = bo
	bq = bm
	br = bn
z:
	ah = (br + bp&255) * 9
	bs = base.I32_rotl(ah+bq, int32(7)) * 5
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bt != 0 {
		ag = ag + 1
		bp = bt
		bq = bs
		br = ah
		goto z
	}
	bu = bs
	bv = ah
	goto u
y:
	return 0
}
func Fn12683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, f, x, n, g, y, z, A, o, i, B, b, C, D, E int32
	var F, j, G, H, I, k, c, J, p, l, K, L, q, r, s, N int32
	var h, t, O, P, u, Q, R, S, v, d int32
	w = m.G0
	e = w - 16
	m.G0 = e
	f = -1
	if l0 == 0 {
		d = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		d = f
		goto a
	}
	n = 4000
	if l1 <= n {
		goto h
	}
	g = l1
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		b = o
		goto c
	}
	i = Fn12199(m, 6000)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	if i != 0 {
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	d = f
a:
	m.G0 = e + 16
	return d
h:
	g = n
	goto i
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		d = t
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P != 0 {
		goto l
	}
	u = g
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	Q = Fn12249(m, l0, e+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != 0 {
		goto n
	}
	v = S
o:
	d = v
	goto a
j:
	t = 0
	goto e
c:
	C = Fn12204(m, b, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C < 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	if b == j {
		k = j
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if G&3 != 0 {
		k = j
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = H + I
f:
	c = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, F, k, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 < c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8867
	if 0 <= c {
		goto g
	}
	if c == -1 {
		goto q
	}
	p = 0 - c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
s:
	d = -1
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = A
	goto c
b:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	d = f
	goto a
g:
	l = -1
	if b == 0 {
		h = l
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if K&7 != 0 {
		h = l
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(L-q) < uint32(c) {
		h = l
		goto d
	}
	r = c + q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(N+r))) = uint8(s)
	h = s
d:
	if 0 <= h {
		t = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	goto s
q:
	p = 1500
	goto r
l:
	u = -1
	goto m
n:
	v = -1
	goto o
}
func Fn12708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, n, u, f, o, p, q, F, v, w, g, x, h, r, i, j int32
	var s, k, t, G, y, z, d, A, B, C, D, E, e, H, l, I int32
	var J, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l1|l2 < 0 {
		b = a
		goto a
	}
	if 0 < l1 {
		goto d
	}
	h = l0
e:
	if l2 < 0 {
		b = a
		goto a
	}
	if l2 != 0 {
		goto f
	}
	e = 0
g:
	H = *(*int32)(unsafe.Add(c, _consts[139]))
	l = m.T0[H].(func(*base.Module, int32) int32)(m, e+1)
	c = m.M
	I = m.ExcPending
	if I != 0 {
		goto h
	}
	if l == 0 {
		b = a
		goto a
	}
	if e != 0 {
		goto i
	}
j:
	J = 0
	*(*uint8)(unsafe.Add(c, uint32(e+l))) = uint8(J)
	b = l
a:
	return b
d:
	n = l0
	u = a
k:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if f == 0 {
		b = a
		goto a
	}
	o = n + 1
	if 0 <= base.I32_extend8_s(f) {
		g = o
		goto c
	}
	if f&64 == 0 {
		g = o
		goto c
	}
	p = o
	q = f
l:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	if F == 0 {
		b = a
		goto a
	}
	v = 1
	w = p + v
	if q&32 != 0 {
		p = w
		q = q << (uint(v) % 32)
		goto l
	}
	g = w
c:
	x = u + 1
	if x != l1 {
		n = g
		u = x
		goto k
	}
	h = g
	goto e
f:
	r = l2
	i = h
m:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if j == 0 {
		B = i
		goto n
	}
	s = i + 1
	if 0 <= base.I32_extend8_s(j) {
		d = s
		goto b
	}
	if j&64 == 0 {
		d = s
		goto b
	}
	k = s
	t = j
o:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if G == 0 {
		d = k
		goto b
	}
	y = 1
	z = k + y
	if t&32 != 0 {
		k = z
		t = t << (uint(y) % 32)
		goto o
	}
	d = z
b:
	A = 1
	if A < r {
		r = r - A
		i = d
		goto m
	}
	B = d
n:
	C = B - h
	D = 0
	if D < C {
		goto p
	}
	E = D
q:
	e = E
	goto g
p:
	E = C
	goto q
h:
	return 0
i:
	base.MemoryCopy(m, l, h, e)
	goto j
}
func Fn12856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, r, i, d, b, s, j, t, u, f, k, v, e, c, l int32
	var g, n, o, w, x, y, z, A, B, C, p, D, E int32
	h = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(i+l2<<2)))
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(s-1) < 2 {
		goto a
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == j {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u <= 0 {
		goto a
	}
	f = 12
	k = h
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = v + f
	c = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if c < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if l < 0 {
		goto h
	}
	g = l
i:
	n = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if n == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	Fn12855(m, l0, d, n, B, g, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
b:
	p = k + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p < D {
		f = f + 20
		k = p
		goto g
	}
a:
	E = m.G0
	m.G0 = E + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto f
h:
	g = l3
	goto i
j:
	if l1 == c {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= o {
		goto k
	}
	Fn12856(m, l0, l1, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w+c<<2)))
	Fn12855(m, l0, d, 0, x, -1, o)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
c:
	return
}
func Fn12942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, d, o, f, p, g, q, r, s, h, t, u, v, w, x int32
	var y, z, e, A, i, j, B, k, C, D, E, F, G, H, I, J int32
	var b, l int32
	if l1 != 0 {
		goto c
	}
d:
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[w].(func(*base.Module, int32))(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b+l<<2))) = l1
	goto d
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y < z {
		b = c
		goto b
	}
	e = Fn12687(m, c, 4, l0+76, 40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	b = e
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 171798691840
	n = *(*int32)(unsafe.Add(a, _consts[139]))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	if d != 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto i
	}
	g = 0
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, f, g, r, 19, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h != 0 {
		b = h
		goto b
	}
	goto f
a:
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = p
	goto j
h:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == i {
		goto k
	}
	k = i
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, j, k, D, 19, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[I].(func(*base.Module, int32))(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = B
	goto l
}
func Fn13048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, j, o, p, q, r, s, k, t, b, d, g, e, l, n int32
	var h, u, i, v, w int32
	f = 0
	c = l1
f:
	if c == 0 {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 26 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		c = k
		goto f
	}
	b = f
a:
	d = l1
h:
	g = 0
	if d == g {
		i = g
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 26 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		d = n
		goto h
	}
	i = g
c:
	v = Fn13003(m, l0, b, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	return v
k:
	b = 9003429
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = t
	goto a
l:
	if j != 2000 {
		b = f
		goto a
	}
	goto d
g:
	switch j - 1 {
	case 0:
		goto k
	case 1, 2, 5, 6, 7, 8, 9, 10, 11, 12, 18, 19, 20:
		b = f
		goto a
	case 3, 4:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16, 21, 22, 23:
	case 17:
		goto d
	default:
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = s
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b = r
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b = q
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b = p
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b = o
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(d+h)))
	i = u
	goto c
e:
	if e != 2000 {
		i = g
		goto c
	}
	h = 12
	goto b
q:
	h = 16
	goto b
r:
	h = 8
	goto b
i:
	if 24 < uint32(e) {
		goto e
	}
	l = int32(1) << (uint(e) % 32)
	if l&114738 != 0 {
		goto r
	}
	if l&29491200 != 0 {
		goto q
	}
	if e != 18 {
		goto e
	}
	h = 4
	goto b
j:
	return 0
}
func Fn13231(m *base.Module, l0 int32) {
	a := m.M
	var i, c, j, d, e, k, v, l, n, w, x, y, b, o, z, p int32
	var A, f, q, B, g, h, C, D, E, F, r, G, H, s, I, t int32
	var J, K, u, L, N, O, P int32
	i = 0
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto h
	}
	if c <= 0 {
		goto b
	}
	f = 28
	q = i
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = B + f
	h = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g-28)))
	if C == 11 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[E].(func(*base.Module, int32))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto k
	}
l:
	s = q + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s < I {
		f = f + 40
		q = s
		goto i
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u != 0 {
		goto o
	}
d:
	O = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[O].(func(*base.Module, int32))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	if 0 < c {
		goto p
	}
	p = j
q:
	Fn12220(m, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
p:
	d = 24
	e = c
	k = i
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = v + d
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		b = e
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l-24)))
	if w != 11 {
		b = e
		goto e
	}
	Fn13232(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = y
e:
	o = k + 1
	if o < b {
		d = d + 40
		e = b
		k = o
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = z
	goto q
a:
	return
j:
	Fn13232(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[G].(func(*base.Module, int32))(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	J = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[J].(func(*base.Module, int32))(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
o:
	L = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[L].(func(*base.Module, int32))(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, o, j, k, p, e, q, r, s, f, t, u, v, b int32
	var w, l, n, x, y, z, g, A, B, C int32
	var d int64
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == h {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	j = 9357320
e:
	k = Fn12689(m, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	return f
b:
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto i
	}
c:
	return h
d:
	j = l1
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+132))
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12269(m, q, 0, r, 12, e+136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
j:
	return 0
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	if l1 != 0 {
		goto k
	}
	l = 9357320
l:
	n = Fn12689(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
k:
	l = l1
	goto l
m:
	return b
i:
	A = *(*int32)(unsafe.Add(a, uint32(g)+132))
	B = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12269(m, A, 0, B, 12, g+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, i, f, d, j, q, r, k, s, b, t, g int32
	var u, v, w, h, x int32
	var e int64
	l = m.G0
	c = l - 32
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r - 1
	h = d
d:
	Fn13234(m, l0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503873
	Fn13230(m, l0, 12, 9315432, c+16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8592135
	Fn13230(m, l0, 23, 9315432, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	k = 0
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		h = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+132))
	v = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12269(m, u, 0, v, 12, g+136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = k
	goto d
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	h = b
	goto d
}
func Fn13313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, j, E, q, F, G, d, H, I, J, K, L, N, k, O int32
	var P, e, r, s, Q, b, R, S, l, T, t, U, V, f, W, X int32
	var Y, Z, aa, ab, n, ac, ad, g, u, v, ae, w, af, ag, ah, x int32
	var ai, c, aj, ak, o, al, y, am, an, h, ao, ap, aq, ar, as, at int32
	var p, au, av, i, z, A, aw, B, ax, ay, az, aA, aB int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch E - 10 {
	case 0:
		goto h
	case 1:
		goto d
	default:
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != -1 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != -1 {
		goto m
	}
n:
	if e == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = aA - 1
d:
	aB = m.G0
	m.G0 = aB + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = G + q*40
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H != 10 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != 6 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = N - 4
	if 9 < uint32(k) {
		goto a
	}
	if int32(base.Ui32(int32(519))>>(uint(k)%32))&1 == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[141]))))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if 4999 < r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = r + 1
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = Q + s*40
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	switch T - 10 {
	case 0:
		goto p
	case 1:
		goto e
	default:
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != -1 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != -1 {
		goto u
	}
v:
	if g == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+212))
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = ag - 1
e:
	ah = m.G0
	m.G0 = ah + 32
	goto l
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = V + t*40
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W != 10 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X != 6 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y != -1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = ab - 4
	if 9 < uint32(n) {
		goto b
	}
	if int32(base.Ui32(int32(519))>>(uint(n)%32))&1 == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[141]))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if 4999 < u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = u + 1
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn13313(m, l0, ae+v*40)
	a = m.M
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn13313(m, l0, af+w*40)
	a = m.M
	goto v
m:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = ai + x*40
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < 0 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	switch al - 10 {
	case 0:
		goto x
	case 1:
		goto f
	default:
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto y
	}
z:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != -1 {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != -1 {
		goto C
	}
D:
	if i == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+212))
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = ay - 1
f:
	az = m.G0
	m.G0 = az + 32
	goto n
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == -1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am != -1 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = an + y*40
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao != 10 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ap != 6 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq != -1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ar != 1 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = at - 4
	if 9 < uint32(p) {
		goto c
	}
	if int32(base.Ui32(int32(519))>>(uint(p)%32))&1 == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[141]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	goto c
y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+212))
	if 4999 < z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = z + 1
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn13313(m, l0, aw+A*40)
	a = m.M
	goto B
C:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn13313(m, l0, ax+B*40)
	a = m.M
	goto D
}
func Fn13564(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, e, s, k, t, u, v, w, l, x, f, y, z, g, A int32
	var B, C, D, E, F, G, H, I, n, J, K, L, N, O, d, P int32
	var Q, h, R, o, p, q, i, j, c int32
	r = m.G0
	b = r - 32
	m.G0 = b
	e = -1
	if l0 == 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = base.B2i32(k == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = t
	if k == 1 {
		c = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto g
	}
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		g = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = z
c:
	if g == 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2979, 8641549)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 20, 407, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	i = e
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = j
	c = i
b:
	m.G0 = b + 32
	return c
g:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2960, 8641549)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 20, 276, l, l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto i
	}
a:
	return 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if P != 1 {
		c = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		c = d
		goto b
	}
	h = Fn15018(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		i = d
		j = 2
		goto d
	}
	o = 2
	if h&-8388608 == 16777216 {
		goto j
	}
	p = 1
k:
	if h < 0 {
		goto l
	}
	q = p
m:
	i = d
	j = q
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+60))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto e
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2017)))
	if A&1 == 0 {
		goto f
	}
	B = Fn14275(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = Fn13552(m, l0, b+12, 9086)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto e
j:
	p = o
	goto k
l:
	q = o
	goto m
}
func Fn13835(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, u, d, n, v, e, o, w, f, p, x, g, q, y, h int32
	var r, z, i, s, A, j, t, B, k, C, D, E, c int32
	b = 1
	l = l0 + 2459
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	d = u + b
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d)
	if d&255 == d {
		c = b
		goto a
	}
	n = l0 + 2458
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e = v + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	if e&255 == e {
		c = b
		goto a
	}
	o = l0 + 2457
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = w + 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	if f&255 == f {
		c = b
		goto a
	}
	p = l0 + 2456
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	g = x + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(g)
	if g&255 == g {
		c = b
		goto a
	}
	q = l0 + 2455
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = y + 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(h)
	if h&255 == h {
		c = b
		goto a
	}
	r = l0 + 2454
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	i = z + 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(i)
	if i&255 == i {
		c = b
		goto a
	}
	s = l0 + 2453
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	j = A + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(j)
	if j&255 == j {
		c = b
		goto a
	}
	t = l0 + 2452
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	k = B + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(k)
	if k&255 == k {
		c = b
		goto a
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn15027(m, 8980751, 2075, 8581771)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn13798(m, l0, 80, 327)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = 0
a:
	return c
b:
	return 0
}
func Fn14136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, g, q, r, h, s, t, c, i, j, k, u, v, w, l int32
	var x, y, d, n, z, A, B, o, C, D, e, f int32
	p = m.G0
	b = p - 16
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	g = 0
g:
	if g == 0 {
		goto h
	}
	if l1 == 6 {
		goto i
	}
	n = Fn14149(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch A - 1 {
	case 0, 4:
		e = l0
		goto c
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		e = l0
		goto c
	}
	o = 0
	Fn14196(m, b+12, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = D
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
j:
	f = 1
b:
	m.G0 = b + 16
	return f
f:
	g = base.B2i32(l1 != 1)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch q - 1 {
	case 0, 4:
		c = l0
		goto d
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		c = l0
		goto d
	}
	h = 0
	Fn14196(m, b+4, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = t
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		goto k
	}
	i = 0
l:
	if l1 == 1 {
		goto m
	}
	j = l2
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	f = 1
	goto b
a:
	return 0
k:
	i = 255
	goto l
m:
	j = i
	goto n
i:
	k = Fn16151(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch v - 1 {
	case 0, 4:
		d = l0
		goto e
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		d = l0
		goto e
	}
	l = 0
	Fn14196(m, b+8, l, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = y
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 6
	goto j
}
func Fn14357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, d, s, b, t, u, v, e, w, x, f, y, c, g int32
	var h, z, i, j, k, l, A, B, C, D, E, F, G, n, o int32
	var H, I int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if p&2 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & -16
	if l2 <= 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if h == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn14502(m, C, l2+f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = I
	return l2
c:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8981483, 222, 8787915)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 32, 126, d, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return -1
	}
a:
	return 0
d:
	return 0
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8981483, 229, 8787915)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 32, 786690, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return -1
f:
	base.MemoryCopy(m, i, h, j)
	goto g
h:
	return -1
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryCopy(m, G+f, l1, l2)
	goto j
}
func Fn15117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, aY, n, A, q, aZ, B, K, aj, a0, ak, al, am, k, C, a1 int32
	var a2, L, i, r, N, O, an, ao, ap, aq, a3, a4, D, a5, a6, P int32
	var Q, a7, a8, a9, ar, b, f, s, as, ba, at, bb, bc, R, bd, S int32
	var T, be, bf, bg, au, av, aw, ax, bh, bi, bj, E, bk, U, V, bl int32
	var bm, bn, ay, d, g, bo, az, aA, F, t, W, aB, G, u, v, bp int32
	var aC, aD, aE, l, H, bq, br, aF, X, j, w, Y, Z, aG, aH, aI int32
	var aJ, bs, bt, I, bu, bv, aa, ab, bw, bx, by, aK, x, y, aL, aM int32
	var aN, bz, c, z, o, aO, aP, bA, bB, ac, bC, ad, ae, bD, bE, bF int32
	var aQ, aR, aS, aT, bG, bH, bI, J, bJ, af, ag, bK, bL, bM, aU, e int32
	var h, bN, ah, aV, aW, aX, ai int32
	p = 0
	aY = m.G0
	n = aY - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if l4 <= p {
		ai = p
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		q = 48 - A
		if l4 < q {
			if l4 != 0 {
				base.MemoryCopy(m, l0+A+4, l3, l4)
			} else {
			}
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + l4
			ai = 1
		} else {
			if A == 0 {
				F = l1
				t = l3
				W = l4
				aB = p
			} else {
				B = l0 + 4
				if q != 0 {
					base.MemoryCopy(m, A+B, l3, q)
				} else {
				}
				K = 0
				*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
				aj = 48
				if l0 == K {
					k = 23377120
					C = 23376864
				} else {
					a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
					ak = a0 & 2
					if ak != 0 {
						al = 23376608
					} else {
						al = 23377120
					}
					if ak != 0 {
						am = 23376352
					} else {
						am = 23376864
					}
					k = al
					C = am
				}
				a1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
				a2 = base.I32_div_s(a1, int32(4))
				L = a2 * 3
				i = l1
				r = 0
				N = K
				for {
					O = B + r
					an = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
					ao = 2
					ap = int32(*(*uint8)(unsafe.Add(a, uint32(O+ao))))
					aq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
					a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C+aq))))
					*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a3)
					a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+ap))))
					*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(a4)
					D = 4
					a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aq<<(uint(D)%32)&48+int32(uint32(an)>>(uint(D)%32))))))
					*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(a5)
					a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+an<<(uint(ao)%32)&60+int32(uint32(ap)>>6)))))
					*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(a6)
					P = N + D
					Q = i + D
					if l0 == 0 {
						b = Q
						f = P
					} else {
						a7 = base.I32_rem_s(r+(L+3), int32(48))
						if a7 != 0 {
							b = Q
							f = P
						} else {
							a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if a8&1 != 0 {
								b = Q
								f = P
							} else {
								a9 = 10
								*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a9)
								ar = 5
								b = i + ar
								f = N + ar
							}
						}
					}
					s = r + 3
					if r+5 < aj {
						i = b
						r = s
						N = f
						continue
					}
					break
					break
				}
				as = 45
				ba = base.I32_rem_u_s(as, int32(3))
				switch s ^ -1 + aj {
				case 0:
					at = int32(*(*uint8)(unsafe.Add(a, uint32(B+s))))
					bb = 15677
					*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bb)
					bc = int32(*(*uint8)(unsafe.Add(a, uint32(at+C))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
					R = 4
					bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+at<<(uint(R)%32)&48))))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bd)
					S = f + R
					T = b + R
					if l0 == 0 {
						d = S
						g = T
					} else {
						be = base.I32_rem_s(s+L+1, int32(48))
						if be != 0 {
							d = S
							g = T
						} else {
							bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if bf&1 != 0 {
								d = S
								g = T
							} else {
								bg = 10
								*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bg)
								au = 5
								d = f + au
								g = b + au
							}
						}
					}
				case 1:
					av = B + s
					aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
					bh = 61
					*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bh)
					bi = int32(*(*uint8)(unsafe.Add(a, uint32(ax+C))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bi)
					bj = int32(*(*uint8)(unsafe.Add(a, uint32(k+aw<<2&60))))
					*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bj)
					E = 4
					bk = int32(*(*uint8)(unsafe.Add(a, uint32(k+ax<<(uint(E)%32)&48+int32(uint32(aw)>>(uint(E)%32))))))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bk)
					U = f + E
					V = b + E
					if l0 == 0 {
						d = U
						g = V
					} else {
						bl = base.I32_rem_s(as-ba+5+L, int32(48))
						if bl != 0 {
							d = U
							g = V
						} else {
							bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if bm&1 != 0 {
								d = U
								g = V
							} else {
								bn = 10
								*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bn)
								ay = 5
								d = f + ay
								g = b + ay
							}
						}
					}
				default:
					d = f
					g = b
				}
				bo = 0
				*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bo)
				az = 0
				*(*int32)(unsafe.Add(a, uint32(l0))) = az
				aA = l1 + d
				*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
				F = aA
				t = l3 + q
				W = l4 - q
				aB = d
			}
			G = 0
			*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
			u = base.I32_rem_s(W, int32(48))
			v = W - u
			if l0 == G {
				l = 23377120
				H = 23376864
			} else {
				bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
				aC = bp & 2
				if aC != 0 {
					aD = 23376608
				} else {
					aD = 23377120
				}
				if aC != 0 {
					aE = 23376352
				} else {
					aE = 23376864
				}
				l = aD
				H = aE
			}
			bq = *(*int32)(unsafe.Add(a, uint32(n+8)))
			br = base.I32_div_s(bq, int32(4))
			aF = 3
			X = br * aF
			if v < aF {
				c = F
				z = 0
				o = G
				aO = 2
			} else {
				j = F
				w = 0
				Y = G
				for {
					Z = t + w
					aG = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
					aH = 2
					aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aH))))
					aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
					bs = int32(*(*uint8)(unsafe.Add(a, uint32(H+aJ))))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bs)
					bt = int32(*(*uint8)(unsafe.Add(a, uint32(l+aI))))
					*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(bt)
					I = 4
					bu = int32(*(*uint8)(unsafe.Add(a, uint32(l+aJ<<(uint(I)%32)&48+int32(uint32(aG)>>(uint(I)%32))))))
					*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bu)
					bv = int32(*(*uint8)(unsafe.Add(a, uint32(l+aG<<(uint(aH)%32)&60+int32(uint32(aI)>>6)))))
					*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(bv)
					aa = Y + I
					ab = j + I
					if l0 == 0 {
						x = ab
						y = aa
					} else {
						bw = base.I32_rem_s(w+(X+3), int32(48))
						if bw != 0 {
							x = ab
							y = aa
						} else {
							bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if bx&1 != 0 {
								x = ab
								y = aa
							} else {
								by = 10
								*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(by)
								aK = 5
								x = j + aK
								y = Y + aK
							}
						}
					}
					aL = w + 3
					if w+5 < v {
						j = x
						w = aL
						Y = y
						continue
					}
					break
					break
				}
				aM = 3
				aN = v - aM
				bz = base.I32_rem_u_s(aN, aM)
				c = x
				z = aL
				o = y
				aO = aN - bz + 5
			}
			switch z ^ -1 + v {
			case 0:
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(t+z))))
				bA = 15677
				*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bA)
				bB = int32(*(*uint8)(unsafe.Add(a, uint32(aP+H))))
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bB)
				ac = 4
				bC = int32(*(*uint8)(unsafe.Add(a, uint32(l+aP<<(uint(ac)%32)&48))))
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bC)
				ad = o + ac
				ae = c + ac
				if l0 == 0 {
					e = ad
					h = ae
				} else {
					bD = base.I32_rem_s(z+X+1, int32(48))
					if bD != 0 {
						e = ad
						h = ae
					} else {
						bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
						if bE&1 != 0 {
							e = ad
							h = ae
						} else {
							bF = 10
							*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bF)
							aQ = 5
							e = o + aQ
							h = c + aQ
						}
					}
				}
			case 1:
				aR = t + z
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
				bG = 61
				*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bG)
				bH = int32(*(*uint8)(unsafe.Add(a, uint32(aT+H))))
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
				bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+aS<<2&60))))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bI)
				J = 4
				bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+aT<<(uint(J)%32)&48+int32(uint32(aS)>>(uint(J)%32))))))
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bJ)
				af = o + J
				ag = c + J
				if l0 == 0 {
					e = af
					h = ag
				} else {
					bK = base.I32_rem_s(aO+X, int32(48))
					if bK != 0 {
						e = af
						h = ag
					} else {
						bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
						if bL&1 != 0 {
							e = af
							h = ag
						} else {
							bM = 10
							*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bM)
							aU = 5
							e = o + aU
							h = c + aU
						}
					}
				}
			default:
				e = o
				h = c
			}
			bN = 0
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bN)
			ah = 0
			*(*uint8)(unsafe.Add(a, uint32(F+e))) = uint8(ah)
			aV = e + aB
			if ah <= aV {
				if u == 0 {
				} else {
					if u == 0 {
					} else {
						base.MemoryCopy(m, l0+4, t+v, u)
					}
				}
				*(*int32)(unsafe.Add(a, uint32(l0))) = u
				aW = 1
				aX = aV
			} else {
				aW = ah
				aX = p
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = aX
			ai = aW
		}
	}
	m.G0 = n + 16
	return ai
}
func Fn15362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var f, o, a, h, c, i, p, q, g, r, s, j, k, d, t, u int32
	var v, w, l, x, y, n, z, A, e int32
	f = 0
	o = m.G0
	a = o - 176
	m.G0 = a
	if f < l4 {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	r = Fn14335(m, l0, 8580673, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		e = f
		goto b
	}
	if l3 == 0 {
		goto c
	}
	j = g + 4
	k = 1
	d = 0
g:
	if d&15 != 0 {
		goto d
	}
	t = 10
	*(*uint8)(unsafe.Add(b, uint32(a)+32)) = uint8(t)
	if j != 0 {
		goto h
	}
i:
	u = Fn14309(m, l0, a+32, g+5)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 < u {
		goto d
	}
	e = 0
b:
	m.G0 = a + 176
	return e
e:
	h = 128
	if uint32(h) <= uint32(l4) {
		goto j
	}
	c = l4
k:
	if c != 0 {
		goto l
	}
m:
	p = Fn14309(m, l0, a+32, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		e = f
		goto b
	}
	g = c
	goto f
j:
	c = h
	goto k
l:
	i = 32
	base.MemoryFill(m, a+i, i, c)
	goto m
a:
	return 0
c:
	z = Fn14309(m, l0, 9356698, 1)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = base.B2i32(0 < z)
	goto b
n:
	e = 0
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2+d))))
	if d == l3-k {
		goto o
	}
	l = 9159778
p:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(a))) = w
	x = Fn14335(m, l0, 8558377, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < x {
		goto q
	}
	goto n
h:
	base.MemoryFill(m, a+32|k, int32(32), j)
	goto i
o:
	l = 9357320
	goto p
q:
	n = d + 1
	if l3 == n {
		goto c
	}
	d = n
	goto g
}
func Fn15452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, h, i, p, q, j, r, k, s, l, c, e, t, u int32
	var v, n, w, x, y, z, A, B, C, D, E, F, G, H, f, I int32
	var d int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if h != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8983828, 106, 8855701)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 123, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
b:
	m.G0 = b + 32
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = 32
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	switch l - 1034 {
	case 0:
		c = k
		goto c
	case 1:
		goto g
	default:
	}
	if l == 1087 {
		c = k
		goto c
	}
	c = 57
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = Fn14206(m, b+16, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn16134(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Fn14171(m, l0, z, -1, 0, B, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, E, e, 8983828, 122)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8983828, 123, 8855701)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 524301, f, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = f
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if i != 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	c = 56
	goto c
h:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8983828, 116, 8855701)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 16, 524301, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn15483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, b, k, s, t, u, v, w, g, x, l, d, y, h, n int32
	var z, i, A, o, p, B, f, C, D, j, E, F, q, G, H, I int32
	var J, e int32
	c = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if l0 == c {
		e = c
		goto b
	}
	k = b + 60
	if k != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = Fn16143(m, b, 50, u, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		e = c
		goto b
	}
	g = Fn14169(m, l0, b+68)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g <= 0 {
		e = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	d = Fn15002(m, b+76, 9062501, 8638262, b, 135, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	if d == h {
		i = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		i = h
		goto c
	}
	z = Fn16528(m, n)
	a = m.M
	i = z
c:
	if i == 0 {
		goto h
	}
	f = d
i:
	C = Fn14964(m, f, b+72, b - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		q = f
		goto j
	}
	j = f
d:
	E = Fn15482(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	q = j
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn15910(m, G, g, 8974298, 112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14989(m, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = J
b:
	m.G0 = b + 80
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	goto f
a:
	return 0
g:
	j = 0
	goto d
h:
	Fn14989(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	p = Fn15002(m, b+76, 9062501, 8638262, o, 135, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p == 0 {
		j = o
		goto d
	}
	f = p
	goto i
}
func Fn15677(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, az, p, aA, N, O, aB, P, aC, c, q, aD, r, aE, Q int32
	var R, aF, S, aG, d, s, aH, t, aI, T, U, aJ, V, aK, e, u int32
	var aL, v, aM, W, X, aN, Y, aO, f, w, aP, x, aQ, Z, aa, aR int32
	var ab, aS, g, y, aT, z, aU, ac, ad, aV, ae, aW, h, A, aX, B int32
	var aY, af, ag, aZ, ah, a0, i, C, a1, D, a2, ai, aj, a3, ak, a4 int32
	var j, E, a5, F, a6, al, am, a7, an, a8, k, G, a9, H, ba, ao int32
	var ap, bb, aq, bc, l, I, bd, J, be, ar, as, bf, at, bg, n, K int32
	var bh, L, bi, au, av, bj, aw, bk, bl, bm, ax, bn, bo, bp, bq, br int32
	var ay int32
	b = l0
	o = 9134332
b:
	az = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	p = Fn15868(m, az)
	a = m.M
	aA = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	N = Fn15868(m, aA)
	a = m.M
	if p != N {
		P = N
		goto c
	}
	O = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB != 0 {
		b = b + O
		o = o + O
		goto b
	}
	P = p
c:
	if p-P == 0 {
		goto d
	}
	c = l0
	q = 9040261
e:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	r = Fn15868(m, aD)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	Q = Fn15868(m, aE)
	a = m.M
	if r != Q {
		S = Q
		goto f
	}
	R = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 0 {
		c = c + R
		q = q + R
		goto e
	}
	S = r
f:
	if r-S == 0 {
		goto g
	}
	d = l0
	s = 9129200
h:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = Fn15868(m, aH)
	a = m.M
	aI = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	T = Fn15868(m, aI)
	a = m.M
	if t != T {
		V = T
		goto i
	}
	U = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ != 0 {
		d = d + U
		s = s + U
		goto h
	}
	V = t
i:
	if t-V == 0 {
		goto j
	}
	e = l0
	u = 9160673
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	v = Fn15868(m, aL)
	a = m.M
	aM = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	W = Fn15868(m, aM)
	a = m.M
	if v != W {
		Y = W
		goto l
	}
	X = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aN != 0 {
		e = e + X
		u = u + X
		goto k
	}
	Y = v
l:
	if v-Y == 0 {
		goto m
	}
	f = l0
	w = 9163849
n:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = Fn15868(m, aP)
	a = m.M
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Z = Fn15868(m, aQ)
	a = m.M
	if x != Z {
		ab = Z
		goto o
	}
	aa = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aR != 0 {
		f = f + aa
		w = w + aa
		goto n
	}
	ab = x
o:
	if x-ab == 0 {
		goto p
	}
	g = l0
	y = 9160650
q:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	z = Fn15868(m, aT)
	a = m.M
	aU = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ac = Fn15868(m, aU)
	a = m.M
	if z != ac {
		ae = ac
		goto r
	}
	ad = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aV != 0 {
		g = g + ad
		y = y + ad
		goto q
	}
	ae = z
r:
	if z-ae == 0 {
		goto s
	}
	h = l0
	A = 9163828
t:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	B = Fn15868(m, aX)
	a = m.M
	aY = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	af = Fn15868(m, aY)
	a = m.M
	if B != af {
		ah = af
		goto u
	}
	ag = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aZ != 0 {
		h = h + ag
		A = A + ag
		goto t
	}
	ah = B
u:
	if B-ah == 0 {
		goto v
	}
	i = l0
	C = 9191706
w:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	D = Fn15868(m, a1)
	a = m.M
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ai = Fn15868(m, a2)
	a = m.M
	if D != ai {
		ak = ai
		goto x
	}
	aj = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a3 != 0 {
		i = i + aj
		C = C + aj
		goto w
	}
	ak = D
x:
	if D-ak == 0 {
		goto y
	}
	j = l0
	E = 9093927
z:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	F = Fn15868(m, a5)
	a = m.M
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	al = Fn15868(m, a6)
	a = m.M
	if F != al {
		an = al
		goto A
	}
	am = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a7 != 0 {
		j = j + am
		E = E + am
		goto z
	}
	an = F
A:
	if F-an == 0 {
		goto B
	}
	k = l0
	G = 9093900
C:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	H = Fn15868(m, a9)
	a = m.M
	ba = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ao = Fn15868(m, ba)
	a = m.M
	if H != ao {
		aq = ao
		goto D
	}
	ap = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bb != 0 {
		k = k + ap
		G = G + ap
		goto C
	}
	aq = H
D:
	if H-aq == 0 {
		goto E
	}
	l = l0
	I = 9014704
F:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	J = Fn15868(m, bd)
	a = m.M
	be = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	ar = Fn15868(m, be)
	a = m.M
	if J != ar {
		at = ar
		goto G
	}
	as = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bf != 0 {
		l = l + as
		I = I + as
		goto F
	}
	at = J
G:
	if J-at == 0 {
		goto H
	}
	n = l0
	K = 9134417
I:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	L = Fn15868(m, bh)
	a = m.M
	bi = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	au = Fn15868(m, bi)
	a = m.M
	if L != au {
		aw = au
		goto J
	}
	av = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj != 0 {
		n = n + av
		K = K + av
		goto I
	}
	aw = L
J:
	if L-aw == 0 {
		goto K
	}
	bl = Fn16139(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ax = Fn15488(m, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ax != 0 {
		goto L
	}
	bo = Fn16140(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn15488(m, bo)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ay = bq
M:
	return ay
d:
	aC = *(*int32)(unsafe.Add(a, _consts[142]))
	return aC
g:
	aG = *(*int32)(unsafe.Add(a, _consts[143]))
	return aG
j:
	aK = *(*int32)(unsafe.Add(a, _consts[144]))
	return aK
m:
	aO = *(*int32)(unsafe.Add(a, _consts[145]))
	return aO
p:
	aS = *(*int32)(unsafe.Add(a, _consts[146]))
	return aS
s:
	aW = *(*int32)(unsafe.Add(a, _consts[147]))
	return aW
v:
	a0 = *(*int32)(unsafe.Add(a, _consts[148]))
	return a0
y:
	a4 = *(*int32)(unsafe.Add(a, _consts[149]))
	return a4
B:
	a8 = *(*int32)(unsafe.Add(a, _consts[150]))
	return a8
E:
	bc = *(*int32)(unsafe.Add(a, _consts[151]))
	return bc
H:
	bg = *(*int32)(unsafe.Add(a, _consts[152]))
	return bg
K:
	bk = *(*int32)(unsafe.Add(a, _consts[153]))
	return bk
a:
	return 0
L:
	ay = ax
	goto M
}
func Fn15992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, o, f, p, q, r, s, g, t, b, u, v, w, x, h int32
	var y, i, z, c, d, A, j, k, B, C, l, D, E int32
	if l1|l3 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 != q {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = base.B2i32(b == 0)
	if l3 != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto i
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto j
	}
	c = b + (base.B2i32(l4 == 4) | u)
	d = Fn15905(m, c, 8978721, 1364)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = c
	k = d
l:
	if uint32(j) < uint32(b) {
		goto m
	}
	if b == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, k, E, b)
b:
	return 1
c:
	e = l0
	goto d
e:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1337, 8717558)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 15, 786690, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 0
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1341, 8717558)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 15, 129, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto h
i:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1356, 8717558)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 786690, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
j:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = z
	k = i
	goto l
k:
	return 0
m:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1373, 8717558)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 116, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
}
func Fn16233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, k, l, n, g, o, p, q, r, s, e, t, h, u, v, i int32
	var w, x, y, z, b, A, B, C, D, j, E, F, d, G, H, I int32
	var J, K, L, f int32
	c = Fn14198(m, 23542492)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	p = Fn16134(m, 158)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	r = Fn14159(m, l1, 23567732, c+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	h = 32
g:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8987604, h, 8768271)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 35, 524301, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14193(m, c, 23542492)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
d:
	if b == 0 {
		goto b
	}
	if l2 != 0 {
		goto h
	}
i:
	if l4 != 0 {
		goto j
	}
k:
	if l0 == 0 {
		f = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto l
	}
	d = Fn16511(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto b
	}
	H = Fn16524(m, d, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		f = b
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16515(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	Fn16225(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
c:
	return f
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8987604, 27, 8768271)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 35, 524301, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	y = Fn16134(m, 152)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	b = e
	goto d
f:
	e = Fn14198(m, 23542568)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	h = 36
	goto g
h:
	A = Fn16231(m, b, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	goto i
j:
	C = Fn16230(m, b, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	goto k
l:
	E = Fn16524(m, j, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	f = b
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10283
	goto n
}
func Fn16244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, f, n, o, p, q, r, s, t, u, v, w, x, g, y int32
	var z, A, B, C, D, E, b, F, G, h, H, e, I, J, K, i int32
	var L, c, N, O, d, P, j int32
	_, _, _ = q, u, B
	if l0 == -1 {
		goto d
	}
	q = Fn15030(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn15192(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	B = Fn15031(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15576(m, l0, l4, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = D
b:
	if b == 0 {
		goto f
	}
	e = Fn16237(m, b, 23329804, l2, l3, l5, l6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	c = Fn15906(m, 8, 8987041, 83)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	d = c
c:
	if d != 0 {
		goto i
	}
	Fn14239(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
j:
	return j
d:
	if l1 == 0 {
		goto k
	}
	o = Fn14641(m, l1, l4, -1, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
k:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8987041, 27, 8419376)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 35, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
e:
	u = Fn15033(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	z = Fn14641(m, l1, l4, l0, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
l:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8987041, 37, 8419376)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 35, 786690, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8987041, 48, 8419376)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 35, 524301, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
g:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987041, 79, 8420426)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 35, 103, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	goto c
h:
	Fn14151(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = 0
	goto c
i:
	j = d
	goto j
}
func Fn16276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, e, p, q, f, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, g, E, h, i, j, F, b, G, H, k, I, J int32
	var K, c, L, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn16144(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988950, 66, 8703801)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 33, 110, c, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = c
e:
	return l
a:
	return 0
d:
	if d == 22 {
		goto f
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8988950, 60, 8703801)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 33, 104, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
c:
	if d == 22 {
		goto g
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8988950, 45, 8703801)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 33, 104, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	if l2 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = Fn16144(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 21 {
		l = l2
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	Fn14151(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 0
	return l2
h:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988950, 32, 8703801)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 33, 122, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
i:
	return 0
f:
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		b = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j == 0 {
		b = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b = base.B2i32(F == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	return b
}
func Fn16556(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, e, n, f, o, c, p, g, q, r, s, h, d, i, t int32
	var u, v, w, x, j, y, z, A, k, B, C, D int32
	_, _ = q, y
	l = m.G0
	a = l - 4160
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = 0
b:
	e = Fn15017(m, 0, a+4152, a+4140, a+4144, a+4148, a+4136)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	m.G0 = a + 4160
	return
a:
	return
c:
	f = 0
	base.MemoryFill(m, a+32, f, int32(4096))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))))
	if o&2 == f {
		goto e
	}
f:
	c = Fn15929(m, a+4156, 4, 0)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	g = 9140878
h:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	q = Fn14337(m, a+32, 4096, 9158616, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	h = a + 32
	d = Fn28022(m, h)
	b = m.M
	i = d + h
	Fn15020(m, e, s, i, 4096-d)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn28022(m, i)
	b = m.M
	v = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(b, uint32(a))) = v
	w = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = w
	x = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = x
	j = u + d
	y = Fn14337(m, j+(a+32), 4096-j, 9310153, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15908(m, c, 8980546, 41)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = a + 32
	B = Fn28022(m, k)
	b = m.M
	C = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, k, B, l1)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = 9357320
	goto f
g:
	g = c
	goto h
}
func Fn16636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, d, p, q, j, e, f, r, s, t, b, g, u, v, w int32
	var x, y, z, A, B, k, C, l, D, E, n, F, G, H, I, J int32
	var K, L, i, N, h int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = Fn14198(m, 23554136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8978646, 66, 9039347)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 34, 524301, i, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 16
	return h
a:
	return 0
g:
	if l2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = q
i:
	if j <= 0 {
		h = d
		goto b
	}
	e = 0
j:
	f = 0
	if l2 == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	b = t
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 67 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if v != 65 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if w != 0 {
		goto d
	}
	x = Fn16861(m, b, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
f:
	Fn14193(m, d, 23554136)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	goto b
h:
	j = -1
	goto i
k:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978646, 78, 9039347)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 34, 106, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 9156747
	Fn15024(m, 4, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
e:
	k = e + 1
	if l2 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = C
m:
	if k < l {
		e = k
		goto j
	}
	h = d
	goto b
d:
	z = Fn28015(m, g, 8686681)
	a = m.M
	if z != 0 {
		goto k
	}
	A = Fn16862(m, b, d+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	goto e
l:
	l = -1
	goto m
}
func Fn16830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, s, t, u, v, w, j, x, y, k, z, l, c, d, g int32
	var A, B, C, e, D, h, E, F, G, H, I, J, K, n, o, p int32
	var L, q, i int32
	var r int64
	_, _, _, _ = v, x, F, J
	f = m.G0
	b = f + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn14096(m, f+-8, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	v = Fn14335(m, l2, 9141385, f+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z
h:
	if l <= 0 {
		i = 1
		goto c
	}
	c = 0
i:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == d {
		e = d
		goto b
	}
	if c < 0 {
		e = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A <= c {
		e = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	e = C
b:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	h = Fn16858(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	F = Fn14335(m, l2, 9297512, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15908(m, h, 8977975, 84)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = Fn16593(m, l2, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 1
	o = c + n
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L
l:
	if o < q {
		c = o
		goto i
	}
	i = n
c:
	m.G0 = b - -64
	return i
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	j = base.I32_wrap_i64(r)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j + 1
	x = Fn14335(m, l2, 9245321, f+-32)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto f
	}
a:
	return 0
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 18446744069414584320 < uint64(r-2147483647) {
		goto m
	}
	goto e
g:
	l = -1
	goto h
j:
	i = 0
	goto c
k:
	q = -1
	goto l
}
func Fn16970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, k, y, l, z, q, e, h, A, B, C, f, D, E int32
	var F, r, G, s, n, H, o, I, t, g, i, J, K, L, b, N int32
	var O, p, P, Q, R, S, u, T, U, v, V, w, d int32
	var W, X, Y, Z int64
	j = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == j {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 20 {
		d = j
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l0 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = I
h:
	if t <= 0 {
		d = j
		goto a
	}
	g = 0
i:
	i = 0
	if l0 == i {
		b = i
		goto c
	}
	if g < 0 {
		b = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= g {
		b = i
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+g<<2)))
	b = L
c:
	if b != 0 {
		goto j
	}
k:
	v = g + 1
	if l0 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = V
m:
	if v < w {
		g = v
		goto i
	}
n:
	d = 0
a:
	m.G0 = c + 32
	return d
f:
	l = 0
	if l0 == l {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = z
p:
	if q <= 0 {
		n = l
		goto e
	}
	e = l
q:
	h = 0
	if l0 == h {
		f = h
		goto d
	}
	if e < 0 {
		f = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A <= e {
		f = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+e<<2)))
	f = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(f)+40))
	E = Fn16890(m, D, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto r
	}
	r = e + 1
	if l0 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = G
t:
	if r < s {
		e = r
		goto q
	}
	n = 0
e:
	d = n
	goto a
o:
	q = -1
	goto p
r:
	n = f
	goto e
b:
	return 0
s:
	s = -1
	goto t
g:
	t = -1
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	O = *(*int32)(unsafe.Add(a, uint32(b)+220))
	p = Fn15101(m, N, 9203405, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	Q = Fn17027(m, b, p, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn15079(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if Q == 0 {
		d = 0
		goto a
	}
	u = 16
	T = *(*int32)(unsafe.Add(a, uint32(o+u)))
	U = *(*int32)(unsafe.Add(a, uint32(c+u)))
	W = *(*int64)(unsafe.Add(a, uint32(o)))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = *(*int64)(unsafe.Add(a, uint32(o+8)))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.I64_extend_i32_u(T^U)|(W^X|(Y^Z)) == 0 {
		d = b
		goto a
	}
	goto k
l:
	w = -1
	goto m
}
func Fn16985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, J, B, b, C, D, K, c, L, N, O, p, q, E, P, d int32
	var e, Q, j, R, S, k, T, U, r, V, W, s, t, F, X, f int32
	var Y, Z, u, aa, g, ab, l, ac, ad, n, ae, af, v, w int32
	var G, ag, ah, ai, aj, ak, h, H, x, y, al, am, an, ao, i, I int64
	var z, A int64
	_ = L
	o = 0
	J = m.G0
	B = 16
	b = J - B
	m.G0 = b
	C = 8
	D = b + C
	K = m.G0
	c = K - B
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	G = 1000000000
	L = Fn27780(m, o, G, c+C)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ah = base.I64_div_u_s(ag, G)
	if D != 0 {
		goto k
	}
l:
	m.G0 = c + 16
	if l0 == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if N&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch O - 23 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	s = m.G0
	t = s + -64
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = am
	F = s + -56
	an = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	X = Fn14581(m, an, F)
	a = m.M
	if X != 0 {
		goto o
	}
	f = 0
p:
	if f == 0 {
		goto q
	}
	if l1 == 0 {
		goto e
	}
	g = 0
	ab = m.G0
	l = ab - 16
	m.G0 = l
	ac = Fn14580(m, f, l+8)
	a = m.M
	if ac == g {
		n = g
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l)+8))
	i = ao + base.I64_extend_i32_s(g)*86400
	if 0 < i {
		goto r
	}
	z = base.I64_extend_i32_s(l1)
	if i == 0 {
		A = z
		goto f
	}
	if z < int64(-9223372036854775807-1)-i {
		n = g
		goto b
	}
	A = z
f:
	ad = Fn14581(m, i+A, f)
	a = m.M
	n = ad
b:
	m.G0 = l + 16
	if n != 0 {
		goto e
	}
	v = 0
g:
	m.G0 = t - -64
	w = v
h:
	m.G0 = b + 16
	return w
k:
	*(*int64)(unsafe.Add(a, uint32(D))) = ah
	goto l
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = Fn14585(m, l0, al, 0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = V
	goto h
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = m.G0
	q = p + -64
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = ai
	E = p + -56
	aj = *(*int64)(unsafe.Add(a, uint32(p+-8)))
	P = Fn14581(m, aj, E)
	a = m.M
	if P != 0 {
		goto s
	}
	d = 0
t:
	if d == 0 {
		r = o
		goto i
	}
	if l1 != 0 {
		goto u
	}
v:
	T = Fn14590(m, l0, d, 23)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = T
i:
	m.G0 = q - -64
	w = r
	goto h
s:
	d = E
	goto t
u:
	e = 0
	Q = m.G0
	j = Q - 16
	m.G0 = j
	R = Fn14580(m, d, j+8)
	a = m.M
	if R == e {
		k = e
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(j)+8))
	h = ak + base.I64_extend_i32_s(e)*86400
	if 0 < h {
		goto w
	}
	x = base.I64_extend_i32_s(l1)
	if h == 0 {
		y = x
		goto j
	}
	if x < int64(-9223372036854775807-1)-h {
		k = e
		goto c
	}
	y = x
j:
	S = Fn14581(m, h+y, d)
	a = m.M
	k = S
c:
	m.G0 = j + 16
	if k == 0 {
		r = o
		goto i
	}
	goto v
w:
	H = base.I64_extend_i32_s(l1)
	if H <= h^9223372036854775807 {
		y = H
		goto j
	}
	k = e
	goto c
a:
	return 0
o:
	f = F
	goto p
q:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8986458, 320, 8726771)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 13, 173, u, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = u
	goto g
e:
	ae = Fn14590(m, l0, f, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = ae
	goto g
r:
	I = base.I64_extend_i32_s(l1)
	if I <= i^9223372036854775807 {
		A = I
		goto f
	}
	n = g
	goto b
}
func Fn17144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, g, p, e, q, r, s, t, u, h int32
	var v, w, x, y, z, A, B, C, f, i, D, E, F, G, H, I int32
	var J, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l1 == d {
		goto c
	}
	if l5 != 0 {
		goto c
	}
	k = Fn16008(m, l1, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	if l4 == 0 {
		goto d
	}
	n = Fn16008(m, l4, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	c = 0
	goto b
a:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		c = 1
		goto b
	}
h:
	if l2 == 0 {
		goto e
	}
	y = Fn16008(m, l2, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	c = 0
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn15563(m, l7, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15554(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
	h = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Fn15565(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		c = 0
		goto b
	}
	goto h
i:
	t = Fn15553(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = t
	goto j
e:
	if l3 == 0 {
		f = l6
		goto f
	}
	if l6 != 0 {
		f = l6
		goto f
	}
	A = Fn16008(m, l3, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = C
f:
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = Fn17143(m, D, E, f, F, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15554(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = i
	goto b
k:
	c = 0
	goto b
l:
	c = 1
	goto b
}
func Fn17533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, F, b, e, q, f, j, r, k, G, d, s, t, u, H, I int32
	var J, K, g, l, L, n, N, v, w, O, x, P, h, o, Q, p int32
	var R, y, z, S, A, B, T, U, V, C, D, W, X, E, Y, c int32
	i = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l0 == i {
		goto c
	}
	e = 1
	if l1 == 0 {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		c = e
		goto b
	}
	f = l1
	j = q
	r = i
	k = i
e:
	G = Fn28015(m, 8879039, j)
	a = m.M
	if G != 0 {
		goto f
	}
	if k != 0 {
		goto g
	}
	d = f
	s = f
h:
	t = f + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		f = t
		j = u
		r = d
		k = s
		goto e
	}
	if d == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 4 {
		goto c
	}
	I = Fn16008(m, d, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = K
	l = 9131709
j:
	L = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	n = Fn15868(m, L)
	a = m.M
	N = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	v = Fn15868(m, N)
	a = m.M
	if n != v {
		x = v
		goto k
	}
	w = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O != 0 {
		g = g + w
		l = l + w
		goto j
	}
	x = n
k:
	if n-x != 0 {
		goto l
	}
	B = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = B
	c = e
b:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8978210, D, 8529390)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, C, E, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
g:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8966274, 38, 8611546)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	goto b
f:
	d = r
	s = k
	goto h
a:
	return 0
i:
	C = 103
	D = 220
	goto d
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = P
	o = 9116386
n:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	p = Fn15868(m, Q)
	a = m.M
	R = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = Fn15868(m, R)
	a = m.M
	if p != y {
		A = y
		goto o
	}
	z = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S != 0 {
		h = h + z
		o = o + z
		goto n
	}
	A = p
o:
	if p-A == 0 {
		B = 1
		goto m
	}
	C = 104
	D = 228
	goto d
}
func Fn17678(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, c, s, t, u, v, w, e, f, j, x, g, h, i, k int32
	var l, y, z, A, B, C, n, D, E, F, o, G, H, I, p, J int32
	var K, L, N, q, b int32
	d = 0
	r = m.G0
	c = r - 192
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if t == 0 {
		goto e
	}
f:
	v = Fn17689(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		b = d
		goto a
	}
	base.MemoryFill(m, c+16, int32(0), int32(168))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(j)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	g = int32(uint32(1600-x<<(uint(j)%32)) >> 3)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
	if f != 0 {
		goto g
	}
	h = 2
h:
	if e != 0 {
		goto i
	}
	i = 2
j:
	k = 2
	l = base.I32_rem_u_s(h+i+k, g)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn15090(m, z, c+14, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		b = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto k
	}
	n = 23642524
l:
	D = Fn15090(m, C, n, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		b = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto m
	}
	o = 23642524
n:
	G = Fn15090(m, F, o, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto o
	}
	p = 0
p:
	J = Fn15090(m, I, c+16, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	b = d
a:
	m.G0 = c + 192
	return b
d:
	b = 1
	goto a
c:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = q
	b = q
	goto a
q:
	L = Fn17689(m, l0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	b = d
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if u == 0 {
		goto q
	}
	goto f
b:
	return 0
g:
	h = f
	goto h
i:
	i = e
	goto j
k:
	n = y
	goto l
m:
	o = l0 + 20
	goto n
o:
	p = g - l
	goto p
}
func Fn17734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, w, b, x, y, z, A, B, C, l, e, n, g, o, D, E int32
	var h, p, q, i, r, F, f, s, t, j, u, v, c, G int32
	var H, k int64
	d = 0
	w = m.G0
	b = w - 144
	m.G0 = b
	x = Fn15085(m, l3, l4, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 1 {
		c = d
		goto a
	}
	z = Fn15090(m, l3, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 1 {
		c = d
		goto a
	}
	B = Fn15095(m, l3, b, 136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 1 {
		c = d
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	base.MemoryFill(m, l0, int32(0), int32(1024))
	l = 256 - l5
	if 255 < uint32(l) {
		c = 1
		goto a
	}
	e = l
	n = 8
	k = H
c:
	g = n
d:
	if g == 136 {
		goto e
	}
	h = g
f:
	p = h + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	if uint32(e) < uint32(q) {
		g = p
		goto d
	}
	i = 2
	r = l0 + q<<(uint(i)%32)
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l0+e<<(uint(i)%32)))) = F
	f = 1
	s = base.I32_wrap_i64(k) << (uint(f) % 32) & i
	t = f - s
	j = t >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	u = j ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(r))) = u&t | j&(s^8380418)
	v = e + f
	if v != 256 {
		e = v
		n = p
		k = int64(uint64(k) >> 1)
		goto c
	}
	c = f
a:
	Fn15911(m, b, 136)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 144
		return c
	}
b:
	return 0
e:
	o = 0
	D = Fn15095(m, l3, b, 136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		c = o
		goto a
	}
	h = o
	goto f
}
func Fn17788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, t int64
	var e, g, p, f, u, d, b, h, q, i, r, j, s, k, c, l int32
	if l2 == 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	o = n + base.I64_extend_i32_u(l2)<<3
	if uint64(o) < uint64(n) {
		goto d
	}
e:
	e = l0 + 80
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g != 0 {
		goto f
	}
	d = l1
	b = l2
g:
	if uint32(b) < 128 {
		k = d
		c = b
		goto b
	}
	if d&7 != 0 {
		goto h
	}
	Fn17787(m, l0, d, int32(uint32(b)>>7))
	a = m.M
	s = b & 127
	k = d + b - s
	c = s
b:
	if c == 0 {
		goto a
	}
	if c == 0 {
		l = c
		goto c
	}
	base.MemoryCopy(m, e, k, c)
	l = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l
a:
	return 1
d:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = t + 1
	goto e
f:
	p = g + e
	f = 128 - g
	if uint32(l2) < uint32(f) {
		goto i
	}
	if f != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	Fn17787(m, l0, e, 1)
	a = m.M
	d = l1 + f
	b = l2 - f
	goto g
i:
	if l2 != 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	l = u + l2
	goto c
l:
	base.MemoryCopy(m, p, l1, l2)
	goto m
j:
	base.MemoryCopy(m, p, l1, f)
	goto k
h:
	h = d
	q = b
n:
	i = 128
	base.MemoryCopy(m, e, h, i)
	Fn17787(m, l0, e, 1)
	a = m.M
	r = h + i
	j = q - i
	if 127 < uint32(j) {
		h = r
		q = j
		goto n
	}
	k = r
	c = j
	goto b
}
func Fn17993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, o, p, q, d, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int64
	e = m.G0
	b = e - 144
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	c = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	f = Fn17988(m, b+16, b+80, 64, l4, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	i = Fn17994(m, l0, l2, b+48, l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15911(m, b+80, 64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	d = 1
d:
	Fn15911(m, b+16, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 144
	return d
b:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1478, 8631537)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn15028(m, 15, 786691, 8662090, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = 0
		goto d
	}
a:
	return 0
c:
	Fn15911(m, b+80, 64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18691(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, e int32
	var f, d, g, y, z, h, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	var P, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 48, 8985557, 87)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn17145(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn17145(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = Fn17145(m, u, v, b+28, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	e = 4
	f = b + e
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	i = 1
g:
	if i != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
		P = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
		return b
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17135(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, E, F, 8985557, 134)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15910(m, H, I, 8985557, 135)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15910(m, K, L, 8985557, 136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn15908(m, b, 8985557, 124)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	y = Fn15129(m, g)
	a = m.M
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = z
		goto f
	}
	i = 0
	goto g
}
func Fn18750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, g, z int32
	var A, B, C, D, E, F, G, b, h, i, j, c, H, I, J, K int32
	var d, e, L, N, O, P, Q, R, S, T, f int32
	if l1 != 0 {
		goto g
	}
	n = Fn15945(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		return 0
	}
h:
	p = Fn18739(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	if l13 == 0 {
		goto c
	}
	r = Fn18735(m, l0, 3, l13, l14)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	return 0
g:
	k = Fn15942(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	return 0
a:
	return 0
i:
	return 0
c:
	if l11 == 0 {
		goto j
	}
	t = Fn18735(m, l0, 2, l11, l12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		return 0
	}
j:
	if l15 == 0 {
		goto k
	}
	v = Fn18736(m, l0, 2, l15)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		return 0
	}
k:
	if l9 == 0 {
		goto l
	}
	x = Fn18735(m, l0, 1, l9, l10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		return 0
	}
l:
	if l7 != 0 {
		goto m
	}
n:
	if l5 == 0 {
		goto d
	}
	B = Fn18734(m, l0, -1, l5, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	return 0
b:
	return f
m:
	g = 0
	z = Fn18735(m, l0, g, l7, l8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		f = g
		goto b
	}
	goto n
d:
	D = Fn18739(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	F = Fn18736(m, l0, -1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto p
	}
	if l16 == 0 {
		goto e
	}
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == b {
		goto q
	}
	c = h
r:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H&1 != 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = c + K
f:
	e = d
t:
	*(*int32)(unsafe.Add(a, uint32(l16))) = e
	if e != 0 {
		goto e
	}
	return 0
o:
	return 0
p:
	return 0
e:
	L = Fn18734(m, l0, -1, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto u
	}
	O = Fn18740(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto v
	}
	Q = Fn18740(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		f = 0
		goto b
	}
	S = Fn15947(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = base.B2i32(S != 0)
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		d = b
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		d = b
		goto f
	}
	c = j
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = c + I - J
	goto t
u:
	return 0
v:
	return 0
}
func Fn19160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, h, k, i, f, d, e, s, t, u, l, v, w, x, b int32
	var c, n, o, y, z, A, B, C, p, D, E, q, F, G, g int32
	j = 0
	r = m.G0
	h = r - 16
	m.G0 = h
	if l0 == j {
		goto g
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	i = l1
	f = k
	d = j
	e = j
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch s - 98 {
	case 0:
		goto i
	default:
		b = d
		c = e
	case 17:
		goto j
	}
c:
	n = i + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		i = n
		f = o
		d = b
		e = c
		goto h
	}
	if c == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = Fn15781(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn15981(m, c, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	g = 0
d:
	m.G0 = h + 16
	return g
g:
	g = 0
	goto d
b:
	g = 1
	goto d
f:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8965291, l, 8614200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	Fn15028(m, 57, 252, 8909657, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	goto d
j:
	u = Fn28015(m, 8775263, f+1)
	a = m.M
	if u != 0 {
		b = d
		c = e
		goto c
	}
	if e == 0 {
		b = d
		c = i
		goto c
	}
	l = 74
	goto f
i:
	t = Fn28015(m, 8773922, f+1)
	a = m.M
	if t != 0 {
		b = d
		c = e
		goto c
	}
	if d == 0 {
		b = i
		c = e
		goto c
	}
	l = 50
	goto f
a:
	return 0
e:
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 0 {
		goto k
	}
	q = 0
l:
	F = Fn15976(m, b, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = 0
		goto d
	}
	goto b
k:
	D = Fn15177(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = D
	goto l
}
func Fn19957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, h, aE, E, k, aF, aG, aH, d, F, l, G, aI, H, I, r int32
	var aJ, J, K, s, aK, L, t, aL, N, O, u, aM, P, Q, v, aN int32
	var R, w, aO, S, T, U, x, aP, V, e, f, aQ, aR, i, aS, y int32
	var n, W, z, X, c, A, Y, Z, aa, ab, ac, ad, ae, af, ag, aT int32
	var ah, aU, aV, B, g, aW, aX, o, C, ai, aj, ak, aY, al, p, am int32
	var aZ, a0, an, ao, ap, a1, aq, D, ar int32
	var j, q, as, at, au, av, aw, ax, ay, az, aA, aB, b, aC int64
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 246 <= uint32((aE-58)&255) {
		goto j
	}
	aV = Fn28022(m, l0)
	a = m.M
	B = aV & 1073741823
	g = 0
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
	if B != aW {
		goto e
	}
	if B != 0 {
		goto l
	}
g:
	if l1 == 0 {
		goto f
	}
	if uint32(g) <= 5 {
		goto f
	}
e:
	aq = g + 1
	if aq != 8 {
		g = aq
		goto k
	}
	D = l2
h:
	m.G0 = h + 16
	return D & 255
j:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 45 {
		goto m
	}
	switch k - 43 {
	case 0:
		goto n
	default:
		y = l0
		n = k
		as = j
	case 5:
		goto o
	}
p:
	if uint32((n-58)&255) < 246 {
		goto c
	}
	if n&255 == 48 {
		goto q
	}
	c = y
	A = n
r:
	if 10 <= uint32((A-48)&255) {
		b = j
		goto a
	}
	at = base.I64_extend_i32_u(A) & 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((Y-48)&255) {
		b = at
		goto a
	}
	au = at*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((Z-48)&255) {
		b = au
		goto a
	}
	av = au*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((aa-48)&255) {
		b = av
		goto a
	}
	aw = av*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((ab-48)&255) {
		b = aw
		goto a
	}
	ax = aw*10 + base.I64_extend_i32_u(ab)&15
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((ac-48)&255) {
		b = ax
		goto a
	}
	ay = ax*10 + base.I64_extend_i32_u(ac)&15
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((ad-48)&255) {
		b = ay
		goto a
	}
	az = ay*10 + base.I64_extend_i32_u(ad)&15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((ae-48)&255) {
		b = az
		goto a
	}
	aA = az*10 + base.I64_extend_i32_u(ae)&15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((af-48)&255) {
		b = aA
		goto a
	}
	aB = aA*10 + base.I64_extend_i32_u(af)&15
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((ag-48)&255) {
		b = aB
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aT-48)&255) < 10 {
		goto c
	}
	b = aB*10 + base.I64_extend_i32_u(ag)&15
a:
	if 2147483647 < b+as {
		goto c
	}
	if k == 45 {
		goto s
	}
	aC = b
t:
	ah = base.I32_wrap_i64(aC)
u:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ah
c:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = aU
	goto h
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = i
	n = aS
	as = q
	goto p
m:
	i = l0 + 1
	q = -1
	goto d
n:
	i = l0 + 1
	q = j
	goto d
o:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aF|32 != 120 {
		i = l0
		q = j
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[161]))))
	if aH&8 == 0 {
		i = l0
		q = j
		goto d
	}
	d = l0
v:
	F = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if l == 48 {
		d = F
		goto v
	}
	G = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[161]))))
	if aI&8 == G {
		e = G
		f = E
		goto b
	}
	H = 1
	I = (int32(uint32(base.I32_extend8_s(l<<(uint(H)%32)))>>7)&9 + l) & 15
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[161]))))
	if aJ&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 4
	K = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | I<<(uint(J)%32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[161]))))
	if aK&8 == 0 {
		goto w
	}
	L = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | K<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[161]))))
	if aL&8 == 0 {
		e = L
		f = 3
		goto b
	}
	N = 4
	O = (int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15 | L<<(uint(N)%32)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[161]))))
	if aM&8 == 0 {
		e = O
		f = N
		goto b
	}
	P = 7
	Q = (int32(uint32(base.I32_extend8_s(u<<1))>>(uint(P)%32))&9+u)&15 | O<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+P))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[161]))))
	if aN&8 == 0 {
		goto x
	}
	R = (int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15 | Q<<4
	ar = 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+ar))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[161]))))
	if aO&ar == 0 {
		e = R
		f = 6
		goto b
	}
	S = 7
	T = 9
	U = (int32(uint32(base.I32_extend8_s(w<<1))>>(uint(S)%32))&T+w)&15 | R<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+T))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[161]))))
	if aP&8 == 0 {
		e = U
		f = S
		goto b
	}
	V = U << 4
	if V < 0 {
		goto c
	}
	e = V | (int32(uint32(base.I32_extend8_s(x<<1))>>7)&9+x)&15
	f = 8
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F+f+1))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[161]))))
	if aR&8 == 0 {
		ah = e
		goto u
	}
	goto c
w:
	e = K
	f = 2
	goto b
x:
	e = Q
	f = 5
	goto b
q:
	W = y
y:
	z = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X == 48 {
		W = z
		goto y
	}
	c = z
	A = X
	goto r
s:
	aC = 0 - b
	goto t
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[162]))))
	D = a1
	goto h
i:
	if an != ao {
		goto e
	}
	ap = 0
	if base.B2i32(l1 == ap)|base.B2i32(uint32(g) < 6) == ap {
		goto e
	}
	goto f
z:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[163]))))
	an = 0
	ao = a0
	goto i
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[164]))))
	o = l0
	C = aX + 23786848
	ai = B + 1
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj == 0 {
		goto z
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[163]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[163]))))
	if ak != al {
		an = ak
		ao = al
		goto i
	}
	p = 1
	am = ai - p
	if uint32(p) < uint32(am) {
		o = o + p
		C = C + p
		ai = am
		goto A
	}
	goto g
	goto g
}
func Fn20000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, p, d, q, e, r, s, t, u, v, f, w, x int32
	var y, z, A, g, B, h, C, i, j, c, D, k int32
	l = m.G0
	b = l - 112
	m.G0 = b
	n = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(e)
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == e {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if s&4 != 0 {
		goto c
	}
	t = Fn19946(m, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = t
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if w != 7 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y != 0 {
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < A {
		goto e
	}
f:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(g)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = B + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if h == g {
		goto a
	}
	Fn19984(m, h, 8397351, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	j = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if j == 0 {
		goto a
	}
	c = j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if k != 0 {
		c = k
		goto g
	}
a:
	m.G0 = b + 112
	return f
b:
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = v
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto f
}
func Fn20200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, v, w, d, h, i, j, k, l, x, y, z, n, o int32
	var A, B, C, D, E, F, G, H, I, J, K, L, p, e, q, r int32
	var s, t, N, O, P, u, Q, R, S, f int32
	_ = H
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn12047(m, v)
	a = m.M
	if w != 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if B&8 == 0 {
		f = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, _consts[165]))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, c+-4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = Fn12047(m, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = *(*int32)(unsafe.Add(a, _consts[166]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	if q == 0 {
		goto e
	}
	s = q
f:
	if uint32(e) <= 76 {
		goto g
	}
	t = 0
h:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[89]))))
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	P = Fn27883(m, N+24459168, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = P
	if p != 0 {
		goto i
	}
	u = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8799028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 44145
	Fn19918(m, 4106, 8579304, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	S = R & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(S)
	f = g
b:
	m.G0 = b - -64
	return f
d:
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	if i == 0 {
		goto k
	}
	k = i
l:
	if uint32(d) <= 76 {
		goto m
	}
	l = 0
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[89]))))
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	z = Fn27883(m, x+24459168, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = z
	if h != 0 {
		goto o
	}
	n = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8964663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 44131
	o = 1034
	Fn19918(m, o, 8579304, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = o
	goto b
k:
	j = 25711880
	*(*int32)(unsafe.Add(a, _consts[88])) = j
	k = j
	goto l
m:
	l = d
	goto n
o:
	n = h
	goto p
a:
	return 0
e:
	r = 25711880
	*(*int32)(unsafe.Add(a, _consts[88])) = r
	s = r
	goto f
g:
	t = e
	goto h
i:
	u = p
	goto j
}
func Fn20293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, c, b, i, e, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, d, h int32
	_, _ = y, A
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto g
	}
h:
	return
g:
	c = l1
	b = f
i:
	if l2 < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != l2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 0 {
		goto b
	}
	if 31 < uint32(e) {
		goto d
	}
	if int32(uint32(l3)>>(uint(e)%32))&1 != 0 {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(n) <= uint32(b) {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(o) <= uint32(b) {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(q) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	d = c
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		c = d
		b = h
		goto i
	}
	goto h
b:
	d = b + 16
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[g].(func(*base.Module, int32))(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto k
	}
c:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[167]))
	if u != 0 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if s == 0 {
		goto e
	}
	Fn19923(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	d = c
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	d = c
	goto a
m:
	v = *(*int32)(unsafe.Add(a, _consts[169]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = B - 1
	goto n
}
func Fn20362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, h, p, i, q, j, r, g, b, s, t, u, k, l int32
	var v, d, w, e, x, y, z, f int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(o) < uint32(l1) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+220))
	j = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, c+12, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != l1 {
		goto f
	}
g:
	l = Fn20286(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if w&32 != 0 {
		goto h
	}
	Fn19977(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = l
b:
	m.G0 = c + 16
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75617
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	h = 11
	Fn19918(m, h, 9006668, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = h
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = j
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	f = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	if l1 == 1 {
		goto j
	}
	k = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(k)
	goto g
j:
	k = 100
	goto k
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = y - 1
	goto i
}
func Fn20512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, c, h, i, j, k, e, f, l, n, o, b, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _ = A, C
	if l2 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn20629(m, l0, l1, g, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = k * 48
	if e != 0 {
		goto f
	}
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	o = l | n&64
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(p) <= uint32(l2) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(q) <= uint32(l2) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l2) < uint32(s) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
	return c
d:
	return l1
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20386(m, i, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return l1
f:
	f = 8
	base.MemoryCopy(m, c+d*48+f, l2+f, e)
	goto g
b:
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	if w != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[E].(func(*base.Module, int32))(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if u == 0 {
		goto b
	}
	Fn19923(m, b, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return c
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	return c
i:
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25704416
	B = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = B - y
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = D - 1
	goto j
}
func Fn20520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, c, h, f, i, j, k, l, n, o, p, q, r, s, t int32
	var u, b, v, w, x, y int32
	var d int64
	_ = j
	g = m.G0
	e = g - 16
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto e
	}
f:
	j = Fn20582(m, l0, 14112, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	return
d:
	Fn20133(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	return
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if l&1 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if o == 167 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	Fn19984(m, l0, 9257481, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	Fn20133(m, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i != 0 {
		goto g
	}
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s < r {
		goto h
	}
	b = Fn19943(m, c, 52)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if b == 0 {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(x)
	y = 146
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	goto a
h:
	Fn19984(m, l0, 8797126, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn20133(m, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
i:
	Fn20133(m, c, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, i, d, b, k, e, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, g, D, E, F, c int32
	_, _ = x, z
	h = 0
	j = Fn28022(m, l1)
	a = m.M
	i = Fn28010(m, l1, 95, j+1)
	a = m.M
	if i == 0 {
		c = h
		goto b
	}
	d = i - l1
	b = Fn19943(m, l0, base.I64_extend_i32_s(d)+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if d != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(e)
	f = Fn20122(m, l0, b, e)
	a = m.M
	if l0 == e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(b) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(b) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	g = 0
	if f == g {
		c = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if D != 1 {
		c = g
		goto b
	}
	E = Fn20694(m, l0, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
b:
	return c
a:
	return 0
f:
	base.MemoryCopy(m, b, l1, d)
	goto g
d:
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	if t != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r == 0 {
		goto d
	}
	Fn19923(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
i:
	u = *(*int32)(unsafe.Add(a, _consts[169]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = A - 1
	goto j
}
func Fn20664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, p, d, h, q, b, r, i, s, t, u, j, v, w, k, x int32
	var l, f, y, n, z, o, A, B, e int32
	var c int64
	g = l2
	p = m.G0
	d = p - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 177 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = x + g<<4 + 8
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(y) {
		goto e
	}
	if f != 0 {
		n = f
		goto c
	}
f:
	e = 0
a:
	m.G0 = d + 16
	return e
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	A = Fn20565(m, z, n, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = A
	goto a
d:
	if h != 139 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, q, 52)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	s = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(s)
	t = 178
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if j <= i {
		goto h
	}
	k = 131072
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	e = b
	goto a
g:
	n = l1
	goto c
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	Fn19984(m, l0, 9244169, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = w | 131072
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	e = f
	goto a
}
func Fn20894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, p, q, c, j, f, r int64
	var d, g, s, t, k, e, u, v, w, x, b, y, l, z, A, B int32
	var C, D, n, o, E, F, G, H, I int32
	var h float64
	_, _ = x, E
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g&36 != 0 {
		goto d
	}
	if g&8 != 0 {
		goto e
	}
	if g&18 == 0 {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		c = i
		goto a
	}
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	x = Fn20109(m, u, e+8, v, w)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + k
	c = q
a:
	j = 0
	if j < c {
		goto f
	}
	f = j
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = int64(*(*int32)(unsafe.Add(a, uint32(y)+120)))
	if uint64(f) <= uint64(r) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	E = Fn19988(m, b, 8766842, -1, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if H&1 != 0 {
		goto i
	}
c:
	return
d:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	c = p
	goto a
e:
	h = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(h, float64(-9.223372036854775e+18)) != 0 {
		goto j
	}
	if base.F64_gt(h, float64(9.223372036854775e+18)) != 0 {
		goto k
	}
	c = base.I64_trunc_sat_f64_s(h)
	goto a
j:
	c = int64(-9223372036854775807 - 1)
	goto a
k:
	c = 9223372036854775807
	goto a
f:
	f = c
	goto g
h:
	l = base.I32_wrap_i64(f)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 == 0 {
		goto l
	}
m:
	Fn20049(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
n:
	C = 1040
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	n = 0
	if n < l {
		goto o
	}
	o = n
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	return
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto n
	}
	goto m
b:
	return
o:
	o = l
	goto p
i:
	Fn20062(m, l0, 8766842, -1, 1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20898(m *base.Module, l0 int32) {
	a := m.M
	var h, l, n, o, p, b, q, r, i, s, t, u, c, v, w, x int32
	var y, d, z, A, B, C, e, D, E, F int32
	var G, j int64
	var f, k, g float64
	_ = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(h)+16)))
	if 0 <= l {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = p
d:
	if b == 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if G <= 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if q != 0 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if D&144 != 0 {
		goto f
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(e))) = j
a:
	return
c:
	n = Fn20083(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
b:
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if r != 0 {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(k)<<1) <= 18437736874454810623 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if z&144 != 0 {
		goto i
	}
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(B)
j:
	if base.F64_ne(f, f) != 0 {
		goto a
	}
	C = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(C)
	*(*float64)(unsafe.Add(a, uint32(d))) = f
	return
g:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn19988(m, s, 8424199, -1, i, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
h:
	g = base.F64_add(k, f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if v&144 != 0 {
		goto k
	}
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(x)
l:
	if base.F64_ne(g, g) != 0 {
		goto a
	}
	y = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(y)
	*(*float64)(unsafe.Add(a, uint32(c))) = g
	return
k:
	Fn19989(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto l
i:
	Fn19989(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto j
f:
	Fn19987(m, e, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
}
func Fn21295(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var b, e, f, l, n, g, o, h, p, i, d, q, c, r, s, j int32
	var t, u, v, w, x, y, z, A, B int32
	var k float64
	var C, D, E int64
	_ = x
	b = l2
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if e != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto e
	}
	h = l0 + b<<2
	p = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = p + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto a
	}
	d = i
f:
	k = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(k, l1) == 0 {
		goto g
	}
h:
	if e == 0 {
		goto a
	}
	c = Fn21316(m, l0, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = c - s
	if j <= 95 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = Fn21298(m, v, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l1
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(z)
	return l0 + 40
c:
	A = Fn21316(m, l0, l1, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return A
d:
	f = l0 + b<<2
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = l + 1
	d = l0 + 40
	goto f
e:
	g = l0 + b<<2
	o = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = o + 1
	goto a
g:
	if base.F64_ne(l1, k) != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uint32(q) <= uint32(b) {
		goto c
	}
	goto h
b:
	return 0
i:
	return 0
j:
	t = base.I32_div_s(j, int32(6))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(t+l0+68))) = u
	goto k
}
func Fn21350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, C, c, r, d, s, t, D, e, E, F, u, f, j, k, G int32
	var H, v, w, l, x, g, b, n, o, y, h, z, p, I, A, B int32
	var i int32
	q = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == q {
		goto a
	}
	d = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(t) <= uint32(s) {
		goto f
	}
	u = d
	f = s
	j = t
g:
	if uint32(j) <= uint32(f) {
		goto a
	}
	k = Fn21368(m, l1, u+f+16, j-f, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + l
	g = l
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == o {
		p = 0
		goto d
	}
	y = n - o
	if uint32(y) < uint32(g) {
		goto k
	}
	h = g
l:
	z = h + o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if z != n {
		p = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	p = h
d:
	Fn21347(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	A = g - p
	if A != 0 {
		g = A
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		d = B
		goto e
	}
a:
	i = 0
c:
	m.G0 = c + 16
	return i
f:
	Fn21347(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = e
	f = F
	j = E
	goto g
b:
	return 0
h:
	if k != 81 {
		i = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != 0 {
		goto m
	}
	v = 81
n:
	i = v
	goto c
m:
	v = 0
	goto n
i:
	if w != 0 {
		goto o
	}
	x = 81
p:
	i = x
	goto c
o:
	x = 0
	goto p
k:
	h = y
	goto l
}
func Fn21548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, o, p, d, q, j, r, s, t, u, e, k, b, l, v int32
	var w, x, y, f, n, z, A, B, C, D, c, E, F, G, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		goto c
	}
	j = i
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = j + t<<2
	k = e
e:
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
		goto f
	}
	l = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, v, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		k = b
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
i:
	g = l3
b:
	return g
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		g = h
		goto b
	}
	j = d
	goto d
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, _consts[173]))
	c = m.T0[D].(func(*base.Module, int32) int32)(m, l2+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l2 != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	goto i
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, l, z, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
j:
	base.MemoryCopy(m, c+16, l1, l2)
	goto k
}
func Fn21726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, d, b, o, h, p, q, r, i, s, t, u, v, w, x int32
	var j, y, f, k, z, g, A, B, l, C, D, c int32
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if h == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+488)))
	if q&32 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if i != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	x = *(*int32)(unsafe.Add(a, _consts[173]))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+232)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = k
	g = f
i:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g)+488)))
	B = A | 32
	*(*uint16)(unsafe.Add(a, uint32(g)+488)) = uint16(B)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l)+232))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l)+236))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	c = 0
b:
	m.G0 = d + 16
	return c
c:
	Fn21514(m, l0, 8835511, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = 2
		goto b
	}
a:
	return 0
d:
	Fn21514(m, l0, 9212275, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 2
	goto b
e:
	Fn21514(m, l0, 8896291, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 81
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(h) <= uint32(s) {
		g = b
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[t].(func(*base.Module, int32))(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+232)) = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	Fn21514(m, l0, 8540470, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 27
	goto b
}
func Fn21783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, T, j, k, t, U, V, W, X, Y, l, Z, aa, ab, ac int32
	var ad, ae, u, v, w, c, d, af, b, ag, e, x, y, z, A, B int32
	var C, D, n, E, F, G, H, f, g, I, ah, ai, aj, ak, al, am int32
	var J, K, h, an int32
	var L, N, ao, ap, o, p, q, r, O, i, P, Q, s int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(T)+216))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+944))
	if L == 0 {
		goto h
	}
	N = L
i:
	k = l0 + 1056
	Fn22200(m, k)
	a = m.M
	t = l1 + 16
	ao = *(*int64)(unsafe.Add(a, uint32(k)))
	ap = *(*int64)(unsafe.Add(a, uint32(t)))
	o = ao - ap
	if 9223372036854774 < o {
		goto j
	}
	if o < -9223372036854774 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = base.I32_div_s(U-V, int32(1000))
	p = base.I64_extend_i32_s(W) + o*1000
e:
	q = N - p
	X = Fn21760(m, l0)
	a = m.M
	r = Fn21448(m, l0, X)
	a = m.M
	if q < r {
		goto l
	}
	O = r
m:
	if r == 0 {
		goto n
	}
	i = O
o:
	if i <= 0 {
		goto p
	}
	l = 1
	Z = Fn21389(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		g = l
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ab != 0 {
		g = l
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 0 {
		goto q
	}
	ad = Fn21389(m, l0, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		g = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto r
	}
	v = -1
s:
	if u != 0 {
		goto t
	}
	w = j
u:
	c = v
	d = w
v:
	P = 1000
	if uint64(P) <= uint64(i) {
		goto w
	}
	Q = i
x:
	if l2 != 0 {
		goto y
	}
	s = 0
z:
	af = m.G0
	b = af - 32
	m.G0 = b
	if d&c == -1 {
		goto A
	}
	if d == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = 1
C:
	if c != -1 {
		goto D
	}
	y = e
E:
	z = Fn21856(m, b, y, s)
	a = m.M
	if z <= 0 {
		f = z
		goto c
	}
	if d == -1 {
		goto F
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	C = base.B2i32(B&12289 != 0)
	if B&16896 != 0 {
		goto G
	}
	D = C
H:
	n = D
	E = 1
I:
	if c == -1 {
		f = n
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+E<<3)+6)))
	G = n | F&2
	if F&29184 != 0 {
		goto J
	}
	H = G
K:
	f = H
c:
	m.G0 = b + 32
	g = f
b:
	if l2 != 0 {
		goto L
	}
M:
	switch g + 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
d:
	an = m.G0
	m.G0 = an + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = 60000
	goto i
j:
	p = 9223372036854775807
	goto e
k:
	p = int64(-9223372036854775807 - 1)
	goto e
l:
	O = q
	goto m
n:
	i = q
	goto o
p:
	Fn21514(m, l0, 8437635, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		h = 28
		goto d
	}
a:
	return 0
q:
	c = j
	d = -1
	goto v
r:
	v = j
	goto s
t:
	w = -1
	goto u
w:
	Q = P
	goto x
y:
	s = Q
	goto z
A:
	ag = Fn22204(m, s)
	a = m.M
	f = ag
	goto c
B:
	e = 0
	goto C
D:
	x = b + e<<3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	y = e + 1
	goto E
F:
	A = 0
	n = A
	E = A
	goto I
G:
	D = C | 4
	goto H
J:
	H = G | 4
	goto K
f:
	h = K
	goto d
L:
	I = Fn21775(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto f
	}
	goto M
O:
	if l3 != 0 {
		goto P
	}
	J = 0
Q:
	K = J
	goto f
N:
	Fn21514(m, l0, 8590999, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = 27
	goto d
P:
	J = 28
	goto Q
}
func Fn21784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, v, l, g, w, b, x, c, y, z, A, n, B, o, h, p int32
	var C, D, E, e, q, i, j, F, G, r, H, s, t, k, d, u int32
	var I, J int64
	f = 0
	v = m.G0
	l = 16
	g = v - l
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	w = m.G0
	b = w - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == f {
		goto c
	}
	c = l1 + 32
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	n = Fn21684(m, c, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if n == 2 {
		goto f
	}
	o = 27
g:
	if n != 0 {
		goto h
	}
	h = 0
i:
	if h != 0 {
		d = h
		goto a
	}
	p = Fn22169(m, c, 9352412, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if p != 0 {
		d = p
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	E = D | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+80)) = uint8(E)
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Fn21397(m, l0, q, i, e, q, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if j != 81 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = f
k:
	Fn21513(m, l0, 2, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != e {
		goto l
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	k = l0 + 1056
	Fn22200(m, k)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = J
	d = t
a:
	u = 16
	m.G0 = b + u
	m.G0 = g + u
	return d
c:
	d = 55
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	goto e
b:
	return 0
f:
	o = 100
	goto g
h:
	h = o
	goto i
j:
	if j != 0 {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = G
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e - s
	d = 0
	goto a
}
func Fn22127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, c, l, n, o, p, f, g, q, h, r, s, i, t int32
	var u, v, w, x, j, y, z, A, e, B, C int32
	var D, E, F int64
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 256 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	}
a:
	m.G0 = d + 16
	return 0
b:
	if e != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 30
	*(*uint8)(unsafe.Add(a, uint32(B)+456)) = uint8(C)
	goto a
e:
	e = 104 - f
	goto b
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if u&1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if v&8 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 25521180 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto f
	}
g:
	j = b + 48
	E = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	Fn21768(m, l1, 6, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	A = z | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(A)
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l != 0 {
		goto a
	}
	n = Fn28015(m, 9206621, c)
	a = m.M
	if n == 0 {
		goto i
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 104 {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if g != 50 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = 0 - q
k:
	if h == 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if i != 51 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = 0 - t
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 11
	*(*uint8)(unsafe.Add(a, uint32(o)+456)) = uint8(p)
	goto a
j:
	h = 50 - g
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 20
	*(*uint8)(unsafe.Add(a, uint32(r)+456)) = uint8(s)
	goto a
m:
	e = 51 - i
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto a
	}
	goto g
h:
	return 0
}
func Fn22138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, f, k, g, t, l, u, c, d, h, i, v, w, x, y int32
	var n, o, p, z, A, j, q, r, e, B, C int32
	_ = y
	s = m.G0
	b = s - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[175]))
	k = *(*int32)(unsafe.Add(a, _consts[176]))
	if k == 23810788 {
		goto c
	}
	g = k
d:
	t = *(*int32)(unsafe.Add(a, _consts[177]))
	if g != t {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
h:
	m.G0 = b + 224
	return 0
c:
	g = f
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[177])) = g
	l = 25705104
	u = 0
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(u)
	if f != 0 {
		goto i
	}
	r = l
j:
	*(*int32)(unsafe.Add(a, _consts[179])) = r - 25705104
	goto f
i:
	c = l
	d = f
	h = 25521176
k:
	i = *(*int32)(unsafe.Add(a, _consts[177]))
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, b+16, 200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto l
	}
	j = c
m:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		c = j
		d = q
		h = h + 4
		goto k
	}
	r = j
	goto j
a:
	return 0
l:
	y = base.B2i32(d == i)
	if d == i {
		goto n
	}
	n = 9260179
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == i {
		goto p
	}
	o = 9260380
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if c == 25705104 {
		goto r
	}
	p = 9300121
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	z = Fn21683(m, c, 25705304-c, 8558717, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z + c
	goto m
n:
	n = 9357320
	goto o
p:
	o = 9357320
	goto q
r:
	p = 9357320
	goto s
g:
	e = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(e) < uint32(l1) {
		goto t
	}
	if l1 != 0 {
		goto u
	}
b:
	goto h
t:
	if e != 0 {
		goto v
	}
w:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+e))) = uint8(B)
	goto b
v:
	base.MemoryCopy(m, l0, int32(25705104), e)
	goto w
u:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	goto b
}
func Fn22157(m *base.Module, l0 int32) {
	a := m.M
	var d, o, p, c, e, q, b, r, f, g, h, s, i, j, t, u int32
	var v, k, w, x, y, z, A, B, C, D, l, n, E, F, G, H int32
	var I, J int32
	d = 0
	if l0 == d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 922961 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	return
d:
	c = 108
	e = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = q + c
	Fn21637(m, b-96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = b - 80
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto g
	}
h:
	i = b - 108
	*(*int32)(unsafe.Add(a, uint32(b-76))) = 0
	j = b - 104
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = b - 100
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = C & 254
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b-4))) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	n = e + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(E) {
		c = c + 112
		e = n
		goto f
	}
	goto e
a:
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(b-76)))
	if h != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, k, f, d, b, v, w, x, g, c, l, n, o, p, e int32
	var q, y, h, z, A, B, C, i, D, r, s, j, E int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = k + l2
	d = f + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < uint32(d) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	n = 32
	if uint32(d) <= uint32(n) {
		goto f
	}
	o = d
g:
	if uint32(b) < 32 {
		goto h
	}
	p = o
i:
	e = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != g {
		goto k
	}
	i = q
l:
	if l2 != 0 {
		goto m
	}
	r = i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(s)
	j = s
a:
	E = m.G0
	m.G0 = E + 32
	return j
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		j = 100
		goto a
	}
b:
	return 0
e:
	c = g
o:
	if uint32(c) < uint32(d) {
		c = c << 1
		goto o
	}
	if uint32(c) < uint32(b) {
		goto p
	}
	l = b
q:
	e = l
	goto j
p:
	l = c
	goto q
f:
	o = n
	goto g
h:
	p = b
	goto i
k:
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = h
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[B].(func(*base.Module, int32))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	j = 27
	goto a
m:
	if l2 != 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = D
	goto n
r:
	base.MemoryCopy(m, i+k, l1, l2)
	goto s
}
func Fn22356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, w, i, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				w = *(*int32)(unsafe.Add(a, uint32(f)))
				i = g << 2
				x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				y = *(*int32)(unsafe.Add(a, uint32(i+x)))
				z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z+i)))
				B = *(*int32)(unsafe.Add(a, uint32(l2)))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				j = y
				b = w + 3
				k = C
				l = A
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b-d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, w, i, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				w = *(*int32)(unsafe.Add(a, uint32(f)))
				i = g << 2
				x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				y = *(*int32)(unsafe.Add(a, uint32(i+x)))
				z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z+i)))
				B = *(*int32)(unsafe.Add(a, uint32(l2)))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				j = y
				b = w + 1
				k = C
				l = A
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, J, K, d, k, l, n, o, p, q, f, g, h, r, s, t int32
	var u, v, w, x, c, y, b, z, A, B, i, C, D, E, F, G int32
	var L, H, j, N, I, O, P, Q int32
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		k = d & 3
		if k != 0 {
			l = l2
			n = d
			o = l4
			p = k
			q = e
			for {
				f = o + 4
				g = l + 2
				h = int32(*(*int16)(unsafe.Add(a, uint32(g))))
				*(*int32)(unsafe.Add(a, uint32(f))) = h - q
				r = 1
				s = n - r
				t = p - r
				if t != 0 {
					l = g
					n = s
					o = f
					p = t
					q = h
					continue
				}
				break
				break
			}
			u = g
			v = s
			w = f
			x = h
		} else {
			u = l2
			v = d
			w = l4
			x = e
		}
		if uint32(l5-2) < 3 {
		} else {
			c = u
			y = v
			b = w + 16
			z = x
			for {
				A = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = A - z
				B = 8
				i = 4
				C = int32(*(*int16)(unsafe.Add(a, uint32(c+i))))
				*(*int32)(unsafe.Add(a, uint32(b-B))) = C - A
				D = int32(*(*int16)(unsafe.Add(a, uint32(c+6))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = D - C
				E = c + B
				F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
				*(*int32)(unsafe.Add(a, uint32(b))) = F - D
				G = y - i
				if G != 0 {
					c = E
					y = G
					b = b + 16
					z = F
					continue
				}
				break
				break
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if L == 0 {
	} else {
		H = K + l1<<2
		j = H + 52
		N = *(*int32)(unsafe.Add(a, uint32(j)))
		I = N - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		if I != 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			P = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Q = base.I32_div_u_s(O, P)
			*(*int32)(unsafe.Add(a, uint32(j))) = Q
			*(*int32)(unsafe.Add(a, uint32(H+12))) = 15044
		}
	}
	return
}
func Fn22445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, J, K, d, k, l, n, o, p, q, f, g, h, r, s, t int32
	var u, v, w, x, c, y, b, z, A, B, i, C, D, E, F, G int32
	var L, H, j, N, I, O, P, Q int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		k = d & 3
		if k != 0 {
			l = l2
			n = d
			o = l4
			p = k
			q = e
			for {
				f = o + 4
				g = l + 2
				h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
				*(*int32)(unsafe.Add(a, uint32(f))) = h - q
				r = 1
				s = n - r
				t = p - r
				if t != 0 {
					l = g
					n = s
					o = f
					p = t
					q = h
					continue
				}
				break
				break
			}
			u = g
			v = s
			w = f
			x = h
		} else {
			u = l2
			v = d
			w = l4
			x = e
		}
		if uint32(l5-2) < 3 {
		} else {
			c = u
			y = v
			b = w + 16
			z = x
			for {
				A = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = A - z
				B = 8
				i = 4
				C = int32(*(*uint16)(unsafe.Add(a, uint32(c+i))))
				*(*int32)(unsafe.Add(a, uint32(b-B))) = C - A
				D = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = D - C
				E = c + B
				F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
				*(*int32)(unsafe.Add(a, uint32(b))) = F - D
				G = y - i
				if G != 0 {
					c = E
					y = G
					b = b + 16
					z = F
					continue
				}
				break
				break
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if L == 0 {
	} else {
		H = K + l1<<2
		j = H + 52
		N = *(*int32)(unsafe.Add(a, uint32(j)))
		I = N - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		if I != 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			P = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Q = base.I32_div_u_s(O, P)
			*(*int32)(unsafe.Add(a, uint32(j))) = Q
			*(*int32)(unsafe.Add(a, uint32(H+12))) = 15055
		}
	}
	return
}
func Fn22542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, I, f, g, h, i, j, b, k, t, J, u, l, n, c, v int32
	var o, d, w, p, e, x, y, z, A, q, B, C, D, E, F, r int32
	var G, K, s int32
	if 0 < l4 {
		H = *(*int32)(unsafe.Add(a, uint32(l1)))
		I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		f = l2
		g = l3
		h = l4
		i = I
		for {
			j = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
			b = *(*int32)(unsafe.Add(a, uint32(g)))
			if b&3 != 0 {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				t = 3
				J = k<<(uint(t)%32)&2016 | int32(uint32(k)>>(uint(t)%32)) | k<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(J)
				u = 1
				l = b + 2
				n = j + u
				c = i - u
			} else {
				l = b
				n = j
				c = i
			}
			v = int32(uint32(c) >> 1)
			if v != 0 {
				o = l
				d = n
				w = v
				for {
					p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					e = 3
					x = 2016
					y = 8
					z = 63488
					A = 1
					q = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
					*(*int32)(unsafe.Add(a, uint32(o))) = p<<(uint(e)%32)&x | int32(uint32(p)>>(uint(e)%32)) | p<<(uint(y)%32)&z | (q<<(uint(y)%32)&z|q<<(uint(e)%32)&x|int32(uint32(q)>>(uint(e)%32)))<<16
					B = d + 2
					C = o + 4
					D = w - A
					if D != 0 {
						o = C
						d = B
						w = D
						continue
					}
					break
					break
				}
				E = C
				F = B
			} else {
				E = l
				F = n
			}
			if c&1 != 0 {
				r = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				G = 3
				K = r<<(uint(G)%32)&2016 | int32(uint32(r)>>(uint(G)%32)) | r<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(K)
			} else {
			}
			s = 1
			if uint32(s) < uint32(h) {
				f = f + s
				g = g + 4
				h = h - s
				i = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, G, f, g, h, i, j, b, k, u, H, l, n, c, v, o int32
	var d, w, p, e, x, q, y, r, z, A, B, C, D, s, E, I int32
	var t int32
	if 0 < l4 {
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		f = l2
		g = l3
		h = l4
		i = G
		for {
			j = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
			b = *(*int32)(unsafe.Add(a, uint32(g)))
			if b&3 != 0 {
				k = int32(*(*int16)(unsafe.Add(a, uint32(j))))
				u = 3
				H = k<<(uint(u)%32)&2016 | int32(uint32(k)>>(uint(u)%32)) | k<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
				l = b + 4
				n = j + 2
				c = i - 1
			} else {
				l = b
				n = j
				c = i
			}
			v = int32(uint32(c) >> 1)
			if v != 0 {
				o = l
				d = n
				w = v
				for {
					p = int32(*(*int16)(unsafe.Add(a, uint32(d))))
					e = 3
					x = 2016
					q = 8
					y = 63488
					r = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
					*(*int32)(unsafe.Add(a, uint32(o))) = p<<(uint(e)%32)&x | int32(uint32(p)>>(uint(e)%32)) | p<<(uint(q)%32)&y | (r<<(uint(e)%32)&x|int32(uint32(r)>>(uint(e)%32))|r<<(uint(q)%32)&y)<<16
					z = d + 4
					A = o + q
					B = w - 1
					if B != 0 {
						o = A
						d = z
						w = B
						continue
					}
					break
					break
				}
				C = A
				D = z
			} else {
				C = l
				D = n
			}
			if c&1 != 0 {
				s = int32(*(*int16)(unsafe.Add(a, uint32(D))))
				E = 3
				I = s<<(uint(E)%32)&2016 | int32(uint32(s)>>(uint(E)%32)) | s<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(I)
			} else {
			}
			t = 1
			if uint32(t) < uint32(h) {
				f = f + t
				g = g + 4
				h = h - t
				i = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, G, f, g, h, i, j, b, k, u, H, l, n, c, v, o int32
	var d, w, p, e, x, q, y, r, z, A, B, C, D, s, E, I int32
	var t int32
	if 0 < l4 {
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		f = l2
		g = l3
		h = l4
		i = G
		for {
			j = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
			b = *(*int32)(unsafe.Add(a, uint32(g)))
			if b&3 != 0 {
				k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
				u = 3
				H = k<<(uint(u)%32)&2016 | int32(uint32(k)>>(uint(u)%32)) | k<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
				l = b + 4
				n = j + 2
				c = i - 1
			} else {
				l = b
				n = j
				c = i
			}
			v = int32(uint32(c) >> 1)
			if v != 0 {
				o = l
				d = n
				w = v
				for {
					p = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
					e = 3
					x = 2016
					q = 8
					y = 63488
					r = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					*(*int32)(unsafe.Add(a, uint32(o))) = (p<<(uint(e)%32)&x|int32(uint32(p)>>(uint(e)%32))|p<<(uint(q)%32)&y)<<16 | (r<<(uint(e)%32)&x | int32(uint32(r)>>(uint(e)%32)) | r<<(uint(q)%32)&y)
					z = d + 4
					A = o + q
					B = w - 1
					if B != 0 {
						o = A
						d = z
						w = B
						continue
					}
					break
					break
				}
				C = A
				D = z
			} else {
				C = l
				D = n
			}
			if c&1 != 0 {
				s = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
				E = 3
				I = s<<(uint(E)%32)&2016 | int32(uint32(s)>>(uint(E)%32)) | s<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(I)
			} else {
			}
			t = 1
			if uint32(t) < uint32(h) {
				f = f + t
				g = g + 4
				h = h - t
				i = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, l, n, o, p, d, e, h, f, q, D, E, b, F, G int32
	var r, H, s, t, I, u, v, w, J, K, c, L, N, x, O, y int32
	var z, i, P, j, A, B, C int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if k <= g {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		if l == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l3)))
			o = 1
			p = k
			d = l
			e = g
			h = g
			for {
				if o != 0 {
					f = l2 + h<<2
					q = *(*int32)(unsafe.Add(a, uint32(f)))
					if d != 0 {
						D = *(*int32)(unsafe.Add(a, uint32(f-4)))
						E = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
						b = 0
						for {
							F = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
							G = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
							r = 1
							H = int32(uint32(F+G*3+r) >> 2)
							*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(H)
							s = b + r
							t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
							if uint32(s) < uint32(t) {
								b = s
								continue
							}
							break
							break
						}
						I = *(*int32)(unsafe.Add(a, uint32(f)))
						u = I
						v = t
					} else {
						u = q
						v = d
					}
					if v == 0 {
						i = 0
					} else {
						w = 4
						J = *(*int32)(unsafe.Add(a, uint32(f+w)))
						K = *(*int32)(unsafe.Add(a, uint32(n+e<<2+w)))
						c = 0
						for {
							L = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
							N = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
							x = 2
							O = int32(uint32(L+N*3+x) >> (uint(x) % 32))
							*(*uint8)(unsafe.Add(a, uint32(c+K))) = uint8(O)
							y = c + 1
							z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
							if uint32(y) < uint32(z) {
								c = y
								continue
							}
							break
							break
						}
						i = z
					}
					P = *(*int32)(unsafe.Add(a, uint32(l0)+312))
					j = P
					A = i
					B = i
				} else {
					j = p
					A = d
					B = 0
				}
				C = e + 2
				if C < j {
					o = B
					p = j
					d = A
					e = C
					h = h + 1
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn23349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, v, b, w, n, c, x, o, y, j, d, z, p, A, e, f int32
	var B, q, C, k, g, D, r, E, h, s, t, u, l int32
	i = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < w {
		l = i
	} else {
		n = l0 + 719162
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		if 0^base.B2i32(n < l0) != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
			l = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if 0 <= c {
				x = base.I32_div_u_s(c, int32(146097))
				j = x
			} else {
				o = -1
				y = base.I32_div_u_s(c^o, int32(146097))
				j = y ^ o
			}
			d = j*-146097 + c
			if 0 <= d {
				z = base.I32_div_u_s(d, int32(36524))
				e = z
			} else {
				p = -1
				A = base.I32_div_u_s(d^p, int32(36524))
				e = A ^ p
			}
			f = e*-36524 + d
			if 0 <= f {
				B = base.I32_div_u_s(f, int32(1461))
				k = B
			} else {
				q = -1
				C = base.I32_div_u_s(f^q, int32(1461))
				k = C ^ q
			}
			g = k*-1461 + f
			if 0 <= g {
				D = base.I32_div_u_s(g, int32(365))
				h = D
			} else {
				r = -1
				E = base.I32_div_u_s(g^r, int32(365))
				h = E ^ r
			}
			s = 4
			t = base.B2i32(e != s) & base.B2i32(h != s)
			if t != 0 {
				u = h*65171 + g + 1
			} else {
				u = 366
			}
			*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(u)
			l = e*100 + j*400 + k<<2 + h + t
		}
	}
	m.G0 = b + 16
	return l
}
func Fn23361(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var x, g, y, z, h, A, i int32
	var j, e, k, B, l, C, f, n, o, a, d, p, q, r, s, t int64
	var u, v, w, b int64
	Fn24990(m, 10, 15924)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = Fn22960(m, 25705548, l0, l1)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(c, uint32(l1)))
	if z <= 0 {
		goto e
	}
f:
	i = 0
g:
	return i
b:
	return 0
e:
	if g != 0 {
		i = g
		goto g
	}
	j = base.I64_extend_i32_s(l0)
	e = j*235 - 234
	k = 19
	if 0 <= e {
		goto h
	}
	l = 1
	C = base.I64_div_s(e+l, k)
	f = C - l
i:
	n = f*13753 + 12084
	o = base.I64_div_s(n, int64(25920))
	a = o + f*29
	d = base.I64_rem_s(a, int64(7))
	if 6 < uint64(d) {
		goto c
	}
	if int64(1)<<(uint(d)%64)&84 == 0 {
		goto c
	}
	b = a + 1
a:
	if uint64(b+2147483648) <= 4294967295 {
		goto j
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 1
	goto f
c:
	p = n - o*25920
	if p < 16405 {
		goto d
	}
	if d != 1 {
		goto d
	}
	q = 12
	r = base.I64_rem_s(j*q+17, int64(19))
	if r < 0 {
		goto k
	}
	s = q
l:
	if r < s {
		goto m
	}
	t = a
n:
	b = t
	goto a
h:
	B = base.I64_div_s(e, k)
	f = B
	goto i
d:
	if p < 23270 {
		b = a
		goto a
	}
	if d != 0 {
		b = a
		goto a
	}
	u = 12
	v = base.I64_rem_s(base.I64_extend_i32_s(l0-1)*u+17, int64(19))
	if v < 0 {
		goto o
	}
	w = u
p:
	b = a + base.I64_extend_i32_u(base.B2i32(w <= v))
	goto a
k:
	s = -7
	goto l
m:
	t = a + 2
	goto n
o:
	w = -7
	goto p
j:
	h = base.I32_wrap_i64(b)
	Fn22961(m, 25705548, l0, h, l1)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return h
}
func Fn23947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, p, f, q, r, d, s, c, t, u, g, b, h, i, j int32
	var v, k, w, x, y, l, n, z int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 1 {
		goto a
	}
	if e&112 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if q != 0 {
		goto d
	}
	d = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s <= d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	n = 1024
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n | z
f:
	return
a:
	c = e & -128
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch u {
	case 0:
		goto h
	default:
	case 5, 7:
		goto b
	case 6:
		goto i
	}
c:
	l = c | 64
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = 2592
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = f - r + 1
	goto e
b:
	g = l0 + 9
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if 2 <= b {
		goto k
	}
	i = b
	j = g
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[185]))))
	k = 1
	w = v - k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x - y + k
	l = c
	goto j
h:
	if c&255 != 0 {
		goto b
	}
	goto c
i:
	if c&255 != 0 {
		goto c
	}
	goto b
k:
	h = b - 1
	if h != 0 {
		goto m
	}
n:
	i = 1
	j = l0 + b + 8
	goto l
m:
	base.MemoryFill(m, g, int32(9), h)
	goto n
}
func Fn23957(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var l, b, c, n, d, o, e, p, q, r, s, g, h, t, i, j int32
	var f, u, v, w, x, y int32
	var k, z int64
	l = m.G0
	b = l - 48
	m.G0 = b
	k = base.I64_reinterpret_f64(l1)
	if 18437736874454810624 <= uint64(k<<1) {
		goto c
	}
	Fn23595(m, l1, b+16, 23, b+15, b+8, b+4)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c <= 34 {
		goto d
	}
	d = Fn25472(m, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q != 0 {
		goto f
	}
g:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	g = d
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	Fn23942(m, g, b+16, l0+60)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i&1 != 0 {
		goto h
	}
	if i == 0 {
		goto i
	}
	j = 16
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u + (v - w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	y = x | base.I32_wrap_i64(int64(uint64(k)>>56))&128
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(y)
k:
	m.G0 = b + 48
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = n
	h = 34
	goto b
a:
	return
e:
	g = e
	h = c
	goto b
f:
	Fn25474(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	j = 65808
	goto j
}
func Fn24437(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var i, o int64
	var j, c, k, b, p, e, f, l, q, r, s, t, g, u, d, n int32
	var v, h int32
	i = int64(uint64(l1) >> 32)
	j = base.I32_wrap_i64(i)
	c = base.I32_wrap_i64(l1)
	if l1&281470698455295 != 0 {
		goto d
	}
	k = int32(uint32(c)>>8)&255 | int32(uint32(c)>>16) | j
	if k != 1 {
		h = k
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 < b {
		goto e
	}
f:
	if -1 <= b {
		goto g
	}
h:
	r = Fn27102(m, l0+40, b+1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	if r == 0 {
		d = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = t
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(u+g<<3))) = l1
	d = b
c:
	n = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < v {
		h = n
		goto a
	}
	if 524288 <= d {
		goto k
	}
	h = d<<13 | 454
a:
	return h
d:
	if l1&1099511627775 == 83887360 {
		goto l
	}
	if i != 0 {
		goto b
	}
	if c&255 != 0 {
		goto b
	}
	return c | 194
l:
	return j | 193
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = p
	f = 0
m:
	o = *(*int64)(unsafe.Add(a, uint32(e)))
	if o == l1 {
		goto n
	}
	l = f + 1
	if b != l {
		e = e + 8
		f = l
		goto m
	}
	goto f
n:
	d = f
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b < q {
		g = b
		goto j
	}
	goto h
i:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	return 0
}
func Fn24452(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, G, p, q, H, r, g, b, c, h, i, s, t, I, d, e int32
	var j, k, u, v, J, w, x, y, K, l, n, z, o, A, B, C int32
	var D, E, F int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if f < G {
		goto a
	}
	F = -1
b:
	return F
a:
	p = l0 + f<<4
	q = p + 56
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	g = p + 44
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = c << 3
	i = 32 - h
	s = int32(uint32(b)>>(uint(i)%32)) & 255
	t = l0 + c<<2
	I = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if uint32(s) < uint32(I) {
		goto d
	}
	d = t + 20
	e = i
	j = h
	k = c
	u = b
e:
	v = 4
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	w = j - 8
	x = k - 1
	if k < v {
		goto f
	}
	y = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(d-16)))
	l = int32(int64(int32(int64(int32(-256)<<(uint(e)%32))|int64(y))&u) | int64(K<<(uint(e)%32)))
	n = e + 8
	z = int32(uint32(l)>>(uint(n)%32)) & 255
	if uint32(J) <= uint32(z) {
		d = d - v
		e = n
		j = w
		k = x
		u = l
		goto e
	}
	o = n
	A = w
	B = x
	C = z
	D = l
h:
	if B < 4 {
		goto i
	}
	E = 0
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(int32(int64(int32(-256)<<(uint(o)%32))|int64(E))&D) | int64((C+1)<<(uint(o)%32)))
	F = b
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = f + 1
	return b
d:
	o = i
	A = h
	B = c
	C = s
	D = b
	goto h
f:
	y = int32(base.Ui32(int32(-1)) >> (uint(j) % 32))
	goto g
i:
	E = int32(base.Ui32(int32(-1)) >> (uint(A) % 32))
	goto j
}
func Fn24518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, k, l, n, e, g, o, p, b, q, r, s, h, i, t int32
	var u, c, v, w, d, x, y, z, A, B, C, D, E, F, G, H int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	f = Fn12170(m, l1, 23943072, 23943152, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if l != n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s < 2 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	return
b:
	if l1 == 0 {
		goto g
	}
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
c:
	Fn27072(m, d, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(y)
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h != 0 {
		d = h
		goto c
	}
	i = Fn25472(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	c = Fn27066(m, i, 15819, 0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	d = c
	goto c
a:
	return
f:
	g = Fn25472(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	b = Fn27066(m, g, 15819, 0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	d = b
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn24588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, v, c, b, w, x, l, g, h, i, n, o, p, j, q, k int32
	var r, y, z, s, d, A, B, C, D, E, t, F, f, G, H, I int32
	var e, J, K, L, N int32
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		goto b
	}
	if 0 <= l2 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
b:
	return
c:
	if l2 == 1 {
		goto i
	}
	c = l2
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == c {
		goto k
	}
l:
	r = l0 + 8
	if c != 1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != -1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b == s {
		goto b
	}
	d = Fn24372(m, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	Fn24349(m, d, s, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Fn24366(m, C, d, d+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	return
f:
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(v != 103)
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = c << 2
	g = 0
	if l == g {
		k = g
		goto e
	}
	h = l1
	i = x
	n = l
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == p {
		goto o
	}
	k = o - p
e:
	if k == 0 {
		goto b
	}
	goto l
o:
	j = 1
	q = n - j
	if q != 0 {
		h = h + j
		i = i + j
		n = q
		goto n
	}
	k = g
	goto e
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E < 2 {
		goto p
	}
	t = Fn25472(m, 824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	f = Fn24348(m, t, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn26018(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I + 1
	e = f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24352(m, e, J, l1, c, l3)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		N = Fn24366(m, L, e, e+56)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = N
		goto b
	}
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
p:
	e = b
	goto q
}
func Fn24759(m *base.Module) int32 {
	a := m.M
	var j, k, b, l, n, o, e, p, q, r, s, t, u, v, w, x int32
	var y, z, f, g, A, B, c, C, D, d, E, F, h, G int32
	var i int64
	_, _ = t, y
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[187]))
	if b != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = e
	*(*int32)(unsafe.Add(a, _consts[187])) = e
	p = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if p != 0 {
		goto e
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, _consts[191])) = i
	*(*int64)(unsafe.Add(a, _consts[192])) = i
	g = 0
	*(*int32)(unsafe.Add(a, _consts[193])) = g
	*(*int32)(unsafe.Add(a, _consts[194])) = g
	A = *(*int32)(unsafe.Add(a, _consts[195]))
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[196])) = c
	*(*int32)(unsafe.Add(a, _consts[195])) = c
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	C = *(*int32)(unsafe.Add(a, _consts[198]))
	Fn25474(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[199])) = d
	*(*int32)(unsafe.Add(a, _consts[198])) = d
	*(*int32)(unsafe.Add(a, _consts[200])) = d
	E = *(*int32)(unsafe.Add(a, _consts[201]))
	Fn25474(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = h
	*(*int32)(unsafe.Add(a, _consts[201])) = h
	G = m.G0
	m.G0 = G + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	return 0
e:
	q = 25707036
	r = *(*int32)(unsafe.Add(a, _consts[190]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25706900
	w = *(*int32)(unsafe.Add(a, _consts[203]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[204])) = f
	*(*uint8)(unsafe.Add(a, _consts[189])) = uint8(f)
	goto f
}
func Fn24797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, b, d int32
	var C, h, i, c, e, f, D, E, F, g, j, G, k, l, H, I int32
	var n int32
	o = Fn24799(m, l0+188, 1, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = o
	q = Fn24799(m, l0+252, 2, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+812)) = q
	s = Fn24799(m, l0+316, 1, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = s
	u = Fn24799(m, l0+380, 2, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = u
	w = Fn24799(m, l0+444, 0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = w
	y = Fn24799(m, l0+508, 0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < A {
		goto b
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+832)) = uint8(B)
	b = 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+808+b<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C <= 0 {
		goto e
	}
	i = 0
	c = i
	e = i
f:
	f = 0
	if c < f {
		g = f
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D <= c {
		g = f
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	g = F
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j != 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	k = 0
i:
	l = c + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l < H {
		c = l
		e = k
		goto f
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	if I != 0 {
		goto b
	}
	n = b + 1
	if n != 6 {
		b = n
		goto c
	}
b:
	return
a:
	return
e:
	h = b + 1
	if h == 6 {
		goto b
	}
	b = h
	goto c
g:
	if e == 0 {
		k = base.B2i32(j == 1)
		goto i
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+832)) = uint8(G)
	return
}
func Fn25060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c, J, K, L, N, O int32
	_ = N
	d = m.G0
	b = d - 16
	m.G0 = b
	switch l1 - 3 {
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
	case 8:
		goto i
	case 16:
		goto j
	}
	if l0 == 0 {
		goto b
	}
	c = Fn12170(m, l0, 23917656, 23894368, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+148))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+140))
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+116))
	m.T0[E].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+120))
	m.T0[y].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+116))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	m.T0[p].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+108))
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	return
}
func Fn25285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, c, g, h, i, j, k, l, d, e, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _, _ = r, t, v, x
	f = m.G0
	a = f - 272
	m.G0 = a
	c = Fn25472(m, 84)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 24309316
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 0
	h = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+8)) = uint16(h)
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = 3
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+52))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+212)) = uint16(d)
	e = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+208)) = e
	*(*uint16)(unsafe.Add(b, uint32(a)+148)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+144)) = e
	*(*uint16)(unsafe.Add(b, uint32(a)+84)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = e
	Fn25163(m, k, a+208, a+144, a+80, a+79)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+16)) = uint16(o)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 24309316
	Fn25164(m, a+208, a+144, a+80, a+12)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn25286(m, l0, a+12, a+208, a+144, a+80, c, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26714(m, a+12)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26714(m, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26714(m, a+144)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26714(m, a+208)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = a + 272
	return
a:
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	goto c
}
func Fn25672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, e, s, t, ab, j, u, v, ac, w, ad, x, b, y, c, k int32
	var f, ae, z, A, af, B, g, C, D, l, E, F, G, H, n, I int32
	var J, ag, o, p, K, L, N, ah, O, ai, P, d, h, aj, Q, R int32
	var ak, S, i, T, U, q, V, W, X, Y, r, Z, al int32
	aa = m.G0
	e = aa - 16
	m.G0 = e
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
		if l2 < 16 {
			b = l2
		} else {
			s = 15
			t = l2 - s
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
			if j < 0 {
				u = ab
			} else {
				u = j >> 5
			}
			if uint32(u) <= uint32(t) {
				b = s
			} else {
				v = 14
				ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if j&2 != 0 {
					w = l0 + v
				} else {
					w = ac
				}
				ad = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+w))))
				if ad&64512 == 56320 {
					x = v
				} else {
					x = 15
				}
				b = x
			}
		}
		y = 8
		c = l0 + y
		k = l2 - b
		f = l1 + y
		ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
		z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if z&2 != 0 {
			A = l0 + 14
		} else {
			A = ae
		}
		af = *(*int32)(unsafe.Add(a, uint32(c)+8))
		B = base.I32_extend16_s(z)
		if B < 0 {
			g = af
		} else {
			g = B >> 5
		}
		if k < g {
			C = k
		} else {
			C = g
		}
		D = 0
		if D <= k {
			l = C
		} else {
			l = D
		}
		E = A + l<<1
		if f == E {
		} else {
			F = g - l
			if b < F {
				G = b
			} else {
				G = F
			}
			H = 0
			if H <= b {
				n = G
			} else {
				n = H
			}
			if n <= 0 {
			} else {
				I = n << 1
				if I == 0 {
				} else {
					base.MemoryCopy(m, f, E, I)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
		J = 0
		*(*uint16)(unsafe.Add(a, uint32(f+b<<1))) = uint16(J)
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
		if o < J {
			p = ag
		} else {
			p = o >> 5
		}
		K = p - l2
		if K < 16 {
			d = K
		} else {
			L = l2 + 14
			if uint32(p) <= uint32(L) {
				d = 15
			} else {
				N = 14
				ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if o&2 != 0 {
					O = l0 + N
				} else {
					O = ah
				}
				ai = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1+O))))
				if ai&64512 == 55296 {
					P = N
				} else {
					P = 15
				}
				d = P
			}
		}
		h = l1 + 40
		aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if Q&2 != 0 {
			R = l0 + 14
		} else {
			R = aj
		}
		ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
		S = base.I32_extend16_s(Q)
		if S < 0 {
			i = ak
		} else {
			i = S >> 5
		}
		if l2 < i {
			T = l2
		} else {
			T = i
		}
		U = 0
		if U <= l2 {
			q = T
		} else {
			q = U
		}
		V = R + q<<1
		if h == V {
		} else {
			W = i - q
			if d < W {
				X = d
			} else {
				X = W
			}
			Y = 0
			if Y <= d {
				r = X
			} else {
				r = Y
			}
			if r <= 0 {
			} else {
				Z = r << 1
				if Z == 0 {
				} else {
					base.MemoryCopy(m, h, V, Z)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
		al = 0
		*(*uint16)(unsafe.Add(a, uint32(h+d<<1))) = uint16(al)
	} else {
	}
	m.G0 = e + 16
	return
}
func Fn25760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, C, e, k, l, D, d, n, o, b, c, E, F, G, H, I int32
	var f, J, p, K, q, r, h, s, t, L, i, u, v, N, w, O int32
	var x, P, g, Q, j, R, y, z, A, S, T, U, V, W int32
	_ = U
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto c
	}
	e = l1
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if l&1 != 0 {
		goto e
	}
	d = k
	n = 4
f:
	o = 1
	b = int32(uint32(d) >> (uint(o) % 32))
	if d&o != 0 {
		goto g
	}
h:
	U = Fn26600(m, l2, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 0 <= base.I32_extend16_s(l) {
		e = e + n
		goto d
	}
	W = m.G0
	m.G0 = W + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	d = D | k&63<<16
	n = 6
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) <= 131071 {
		goto i
	}
	if uint32(d) <= 2228223 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = P - 1
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(E+g<<1))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(j) < uint32(y) {
		goto k
	}
	z = R + (j - y)
l:
	A = Q + z&65534
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	Fn25760(m, l0, A+S&31<<1+2, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+int32(uint32(d)>>6)&65534))))
	g = G + b&63
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H <= b {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if J != 0 {
		goto n
	}
	p = 2040
o:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+b>>14<<1+p))))
	q = int32(*(*int16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>8)&62+K<<1))))
	r = q & 65535
	h = int32(uint32(b) >> 4)
	s = h & 31
	if 0 <= q {
		goto p
	}
	i = 1
	u = 2
	v = f + r&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(s)>>(uint(u)%32))&6
	N = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = h & 7 << (uint(i) % 32)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(v+w)+2)))
	x = N<<(uint(w+u)%32)&196608 | O
q:
	g = x + b&15
	goto a
m:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = I - 2
	goto a
n:
	p = 128
	goto o
p:
	t = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f+s<<(uint(t)%32)+r<<(uint(t)%32)))))
	x = L
	goto q
k:
	z = j
	goto l
b:
	return
}
func Fn25843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, j, k, l, n, g, o, p, e, q, r, s, t, u, v int32
	var c, w, x, y, h, b, z, f, A, B, C, D, E, F, G, H int32
	d = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < d {
		goto f
	}
	if l1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	Fn26561(m, 25708648)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto b
	}
	g = Fn25472(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	e = Fn26922(m, g, 15819, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, _consts[205]))
	Fn27846(m, v)
	a = m.M
	c = Fn25472(m, 8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		b = l1
		goto c
	}
	h = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	b = h
c:
	Fn26561(m, 25708712)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A != 0 {
		goto k
	}
	Fn27071(m, f, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	D = *(*int32)(unsafe.Add(a, _consts[206]))
	Fn27846(m, D)
	a = m.M
	if b != 0 {
		goto m
	}
e:
	H = m.G0
	m.G0 = H + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 24040700
	if l1 != 0 {
		b = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x <= 0 {
		h = d
		goto j
	}
	b = d
	goto c
k:
	Fn27072(m, f, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25901(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, e, p, f, c, g, q, r, s, t, d int32
	var h, i, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _, _, _, _, _, _ = u, w, y, A, C, E, G, I, K, N, P
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24041256
	b = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if b != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if 0 < f {
		goto g
	}
h:
	u = Fn26607(m, l0+2096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26607(m, l0+1944)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26607(m, l0+1792)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26607(m, l0+1640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26607(m, l0+1488)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26607(m, l0+1336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26607(m, l0+1184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26607(m, l0+1032)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26607(m, l0+880)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26607(m, l0+728)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26714(m, l0+40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = m.G0
	m.G0 = R + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	return 0
e:
	Fn26438(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = 0
	goto f
g:
	c = f
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0+312+c<<2)))
	if g != 0 {
		goto j
	}
	d = c
k:
	h = 1
	i = d - h
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = i
	if h < d {
		c = i
		goto i
	}
	goto h
j:
	q = Fn25893(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24939(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	d = t
	goto k
}
func Fn26220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, g, q, r, s, h, i, t, d, u, c, v, w, x, y int32
	var b, j, k, z, A, l, B, n, C, D, E, F, G, o, H, I int32
	var J, K, e int32
	f = 0
	if l1 == f {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		goto c
	}
	r = Fn26221(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
d:
	return 0
b:
	return e
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[207]))
	if i != 0 {
		goto e
	}
f:
	c = Fn26221(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		e = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < w {
		e = h
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x != 0 {
		goto g
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[207]))
	if k == j {
		goto h
	}
	o = k
i:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn26445(m, o, I+4, c, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = b + 16
	return c
a:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K + 1
	e = d
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = Fn26443(m, i, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	goto f
g:
	return c
h:
	z = Fn26253(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	B = int32(*(*uint16)(unsafe.Add(a, _consts[208])))
	if z != 0 {
		goto l
	}
	n = l
m:
	C = Fn26435(m, 15831, 15832, l, n&65535<<1, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = C
	Fn26192(m, 21, 17905)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[207]))
	o = G
	goto i
l:
	n = B
	goto m
}
func Fn26244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	if 2 < l5 {
		goto b
	}
	if l5 != 0 {
		goto d
	}
	if l4 <= 8202 {
		goto e
	}
	switch l4 - 8203 {
	case 0, 1, 2, 3, 4, 31, 32, 33, 34, 35:
		goto a
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30:
		goto c
	default:
	}
	if l4 == 12644 {
		goto a
	}
c:
	b = l4 & -16
	if b == 8288 {
		goto a
	}
	if b == 65024 {
		goto a
	}
	if l4 == 65279 {
		goto a
	}
	if l4 == 65440 {
		goto a
	}
	if l4&-4096 == 917504 {
		goto a
	}
	if uint32(l4-119155) < 8 {
		goto a
	}
	if uint32(l4-65520) < 9 {
		goto a
	}
	if l4&-4 != 113824 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	return
b:
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	Fn26232(m, l1, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto h
	}
	goto b
e:
	if l4 <= 6067 {
		goto i
	}
	if uint32(l4-6155) < 5 {
		goto a
	}
	if 2 <= uint32(l4-6068) {
		goto c
	}
	goto a
i:
	if l4 <= 4446 {
		goto j
	}
	if 2 <= uint32(l4-4447) {
		goto c
	}
	goto a
j:
	if l4 == 173 {
		goto a
	}
	if l4 == 847 {
		goto a
	}
	if l4 != 1564 {
		goto c
	}
	goto a
f:
	if l5 != 0 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 105 {
		goto b
	}
	goto g
h:
	return
}
func Fn26376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b int32
	if uint32(l0-192) <= 127 {
		goto c
	}
	if uint32(l0-592) < 128 {
		goto d
	}
	if uint32(l0-880) < 128 {
		goto e
	}
	if uint32(l0-1328) < 128 {
		goto f
	}
	if uint32(l0-12352) < 128 {
		goto g
	}
	if uint32(l0-12448) < 128 {
		goto h
	}
	if uint32(l0-65376) < 128 {
		goto i
	}
	c = -1
	if uint32(l0) < 128 {
		b = c
		goto a
	}
	if uint32(l0-118784) < 12288 {
		goto b
	}
	if uint32(l0) < 13312 {
		goto b
	}
	if l0&-16384 != 65536 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 & 130944
	return int32(uint32(l0) >> 7)
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 192
	return 249
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 592
	return 250
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 880
	return 251
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1328
	return 252
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12352
	return 253
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12448
	return 254
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65376
	return 255
a:
	return b
j:
	if l0 == 65279 {
		b = c
		goto a
	}
	if 8175 < uint32(l0-57344) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 & 65408
	b = int32(uint32(l0-44032) >> 7)
	goto a
}
func Fn26501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, q, d, f, r, g, s, h, t, i, e, u, v, j, k int32
	var w, l, x, n, o, y int32
	var p int64
	c = m.G0
	b = c + -64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < q {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	if l1 != 0 {
		goto b
	}
c:
	if l2 != 0 {
		goto d
	}
e:
	if l3 != 0 {
		goto f
	}
g:
	if l4 == 0 {
		goto h
	}
	e = c + -48
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = 23950596
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	j = e
	k = v
i:
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if w != 0 {
		goto j
	}
	l = 0
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if x != 0 {
		goto l
	}
	n = 0
m:
	if k&1 != 0 {
		goto n
	}
	o = 0
o:
	Fn26497(m, b, l, n, o, j, l5, l6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto p
	}
a:
	m.G0 = b - -64
	return
b:
	f = c + -12
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = 23950596
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r)
	goto c
d:
	g = c + -24
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 23950596
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
	goto e
f:
	h = c + -36
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = 23950596
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	goto g
h:
	i = 0
	j = i
	k = base.B2i32(l3 != i)
	goto i
j:
	l = c + -12
	goto k
l:
	n = c + -24
	goto m
n:
	o = c + -36
	goto o
p:
	return
}
func Fn26619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, I, l, x, y, J, n, o, K, p, c, z, d, q, A, L int32
	var N, O, B, P, b, C, h, r, D, s, Q, R, S, T, t, U int32
	var u, e, V, E, F, i, G, v, W, j, k, H, f, w int32
	_ = W
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < g {
		goto f
	}
	x = l >> 5
g:
	switch x - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		w = g
		goto c
	}
	L = Fn27080(m, A, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	return base.B2i32(0 <= L)
c:
	return w
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		goto k
	}
	s = C
l:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, s, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	return S
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto m
	}
	B = O
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	b = P
	goto e
i:
	y = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < y {
		goto o
	}
	o = n >> 5
p:
	if uint32(o) <= uint32(y) {
		d = 65535
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto q
	}
	p = K
r:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p+0))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto s
	}
	d = c
a:
	q = d
t:
	if 65535 < q {
		b = q
		goto e
	}
	goto j
f:
	x = I
	goto g
o:
	o = J
	goto p
q:
	p = l1 + 6
	goto r
s:
	if 1 == o {
		d = c
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if z&64512 != 56320 {
		d = c
		goto a
	}
	q = c<<10 + z - 56613888
	goto t
d:
	return 0
m:
	B = l1 + 6
	goto n
u:
	if 1114111 < uint32(b) {
		w = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if b < U {
		f = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = u - 1
	if u < 2 {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+u<<2-8)))
	if V <= b {
		f = e
		goto b
	}
	E = int32(uint32(e) >> 1)
	if E == 0 {
		f = e
		goto b
	}
	F = 0
	i = E
	G = e
v:
	v = *(*int32)(unsafe.Add(a, uint32(t+i<<2)))
	W = base.B2i32(b < v)
	if b < v {
		goto w
	}
	j = i
x:
	if b < v {
		goto y
	}
	k = G
z:
	H = int32(uint32(j+k) >> 1)
	if j != H {
		F = j
		i = H
		G = k
		goto v
	}
	f = k
b:
	w = f & 1
	goto c
k:
	h = l0
A:
	r = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if r == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if D == 0 {
		h = r + 4
		goto A
	}
	s = D
	goto l
w:
	j = F
	goto x
y:
	k = i
	goto z
}
func Fn27687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, p, b, f, g, q, r, h, i, s, j, k, t, l, u int32
	var v, e, n, w, x, y, z, A, B, o int32
	if l1 == 0 {
		goto c
	}
	if 4294967293 < uint32(l2) {
		goto b
	}
	if l2&65535 == 8 {
		goto b
	}
	d = l0 + 8
	if d != 0 {
		goto d
	}
e:
	return 0
c:
	c = l0 + 8
	if c != 0 {
		goto f
	}
g:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn28044(m, 8240)
	a = m.M
	if b != 0 {
		goto h
	}
i:
	e = l0 + 8
	if e != 0 {
		goto j
	}
k:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	goto e
l:
	n = Fn27707(m, l0, l1, 18429, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.T0[z].(func(*base.Module, int32))(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn28045(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn28045(m, b)
	a = m.M
	o = 0
n:
	return o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l3 != 0 {
		goto o
	}
	f = 25527068
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(g)
	q = base.B2i32(4294967293 < uint32(l2))
	r = l3 & q
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	h = 1
	i = l3 & h
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	s = int32(uint32(p)>>2) & h
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(s)
	if 4294967293 < uint32(l2) {
		goto q
	}
	j = l2
r:
	if i != 0 {
		goto s
	}
	k = 25527068
t:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, j&65535, l4, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = l
	if l != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn28045(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn28045(m, b)
	a = m.M
	goto i
o:
	f = 25527028
	goto p
q:
	j = 8
	goto r
s:
	k = 25527028
	goto t
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto k
m:
	o = n
	goto n
}
func Fn27877(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, G, g, t, b, u, d, v, c, w, h, i, x, e, j, f int32
	var k, y, z, A, B, H, I, l, J, n, K, C, L, o, p, D int32
	var E, q, N, F, r int32
	s = 24461616
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 0 {
		goto e
	}
	g = s
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b = s
	u = 117
g:
	if t == 0 {
		z = b
		goto a
	}
	d = t
	v = u
	c = g
	w = b
b:
	h = d | 32
	if 244 < uint32((d-59)&255) {
		e = c
		j = h
		goto c
	}
	if 228 < uint32((h-124)&255) {
		e = c
		j = h
		goto c
	}
	i = c + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x != 0 {
		d = x
		c = i
		goto b
	}
	e = i
	j = 32
c:
	if j&255 != v {
		goto d
	}
	f = w + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if k == 0 {
		z = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		d = k
		v = y
		c = e + 1
		w = f
		goto b
	}
	A = k
	B = f
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if A != H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if I != 0 {
		goto i
	}
	C = b
j:
	return C - 24461615
e:
	g = l0
	goto f
k:
	return -1
d:
	L = Fn28022(m, b)
	a = m.M
	o = L + b
	p = o + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D == 0 {
		goto l
	}
	F = p
	r = D
m:
	if r != 0 {
		b = F
		u = r
		goto g
	}
	goto k
a:
	A = 0
	B = z
	goto h
i:
	l = b
n:
	J = Fn28022(m, l)
	a = m.M
	n = J + l + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if K != 0 {
		l = n
		goto n
	}
	C = n
	goto j
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if 128 < uint32(E) {
		goto o
	}
	q = p + E*-5 + 322
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	F = q
	r = N
	goto m
o:
	q = o + 3
	goto p
}
func Fn27940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, n, e, i, f, j, o, p, c, g, u, q, k, l, v int32
	var h, r, w, s, x, d int32
	t = m.G0
	b = t - 16
	m.G0 = b
	n = l2 & 8
	if l2&1 != 0 {
		goto f
	}
	if n == 0 {
		goto c
	}
	h = 0
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if r != 47 {
		goto h
	}
	w = Fn27942(m, l0, -1, l1, h, l2)
	a = m.M
	if w != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 16
	return d
f:
	e = l0
	i = l1
i:
	f = 0
j:
	j = i + f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o != 0 {
		goto k
	}
	p = 0
l:
	if p != 0 {
		goto m
	}
	c = e
n:
	g = Fn27941(m, c, -1, b+12, l2)
	a = m.M
	if g == 0 {
		goto d
	}
	if g == 47 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = c + u
	goto n
k:
	p = base.B2i32(o != 47)
	goto l
m:
	f = f + 1
	goto j
o:
	q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if g == q {
		goto e
	}
	k = 0
	if base.B2i32(n == k)|base.B2i32(q == k) == k {
		goto e
	}
	d = 1
	goto a
d:
	goto o
e:
	l = Fn27942(m, e, c-e, i, f, l2)
	a = m.M
	if g == 0 {
		d = l
		goto a
	}
	if l != 0 {
		d = l
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c + v
	i = j + 1
	goto i
c:
	s = -1
	x = Fn27942(m, l0, s, l1, s, l2)
	a = m.M
	d = x
	goto a
b:
	h = h + 1
	goto g
h:
	if r == 0 {
		goto c
	}
	goto b
	goto b
}
