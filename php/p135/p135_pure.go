//go:build !arm64 && !amd64

package p135

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p134"
	"unsafe"
)

func Fn284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var q, e, h, r, s, t, u, v, K, w, i, L, x, j, k, b int32
	var y, z, l, N int32
	var f, O, P, g, Q, R, S, T, A, B, c, d, U, n, o, C int64
	var D, p, E, F, V, G, W, H, I, J int64
	q = 0
	f = l0 & 3
	if f != 0 {
		e = q
		goto a
	}
	O = base.I64_rem_s(l0, int64(100))
	if O != 0 {
		e = 1
		goto a
	}
	P = base.I64_rem_s(l0, int64(400))
	e = base.B2i32(P == 0)
a:
	g = l0 - 1
	if g&3 != 0 {
		h = q
		goto b
	}
	Q = base.I64_rem_s(g, int64(100))
	if Q != 0 {
		h = 1
		goto b
	}
	R = base.I64_rem_s(g, int64(400))
	h = base.B2i32(R == 0)
b:
	if f != 0 {
		goto g
	}
	r = 9367088
	A = base.I64_rem_s(l0, int64(400))
	if A == 0 {
		goto h
	}
	s = 9367152
i:
	B = base.I64_rem_s(l0, int64(100))
	if B != 0 {
		goto j
	}
	t = s
k:
	c = B
	d = A
	u = t
l:
	v = base.I32_wrap_i64(l1)
	K = *(*int32)(unsafe.Add(a, uint32(u+v<<2)))
	if f == 0 {
		goto m
	}
n:
	i = 9367408
c:
	U = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	n = 63
	o = c>>(uint(n)%64)&100 + c
	C = int64(uint64(o) >> 2)
	L = base.I32_div_u_s(base.I32_wrap_i64(d>>(uint(n)%64)&400+d)&65535, int32(100))
	D = base.I64_extend_i32_u(L << 1)
	p = 7
	E = base.I64_rem_s(U+(C+o-D)+p, p)
	F = E>>(uint(n)%64)&p + E
	if f == 0 {
		goto o
	}
p:
	j = 9367408
d:
	k = base.B2i32(2 < l1)&e + (K + base.I32_wrap_i64(l2))
	V = int64(*(*int32)(unsafe.Add(a, uint32(j+v<<2))))
	G = base.I64_rem_s(V+(o+l2+C-D)+6, int64(7))
	if F == 0 {
		goto q
	}
	b = base.I32_wrap_i64(F)
r:
	if b < 5 {
		goto e
	}
	if 8-b < k {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = g
	y = 0
	if base.B2i32(h&base.B2i32(b == 6) == y)&base.B2i32(b != 5) == y {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 52
f:
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	if l0 == W {
		goto t
	}
u:
	return
g:
	S = base.I64_rem_s(l0, int64(100))
	T = base.I64_rem_s(l0, int64(400))
	c = S
	d = T
	u = 9367152
	goto l
h:
	s = r
	goto i
j:
	t = r
	goto k
m:
	w = 9367344
	if c != 0 {
		i = w
		goto c
	}
	if d == 0 {
		i = w
		goto c
	}
	goto n
o:
	x = 9367344
	if c != 0 {
		j = x
		goto d
	}
	if d == 0 {
		j = x
		goto d
	}
	goto p
e:
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0
	goto f
q:
	b = 7
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 53
	goto f
t:
	if e != 0 {
		goto v
	}
	z = 365
w:
	H = G>>63&7 + G
	if H == 0 {
		goto x
	}
	l = base.I32_wrap_i64(H)
y:
	if z-k < 4-l {
		goto z
	}
	N = base.I32_div_s(b+k-l+6, int32(7))
	J = base.I64_extend_i32_s(N) - base.I64_extend_i32_u(base.B2i32(4 < b))
A:
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
	goto u
v:
	z = 367
	goto w
x:
	l = 7
	goto y
z:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0 + I
	J = I
	goto A
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, i, j, b, B, ah, C, D, ai, E, aj, ak, F, al, am, p int32
	var an, ao, ap, k, G, aq, H, ar, I, as, J, at, K, c, f, au int32
	var av, aw, e, l, q, r, s, t, ax, L, d, N, O, u, v, P int32
	var ay, Q, w, R, S, x, T, U, g, V, h, n, o, az, aA, aB int32
	var aC, y, W, X, z, A, Y, Z, aa, aD, aE, ab, ac, aF, aG, ad int32
	var aH, aI, aJ, ae, af, aK, aL int32
	ag = m.G0
	i = ag - 16
	m.G0 = i
	j = l0 + 20
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	B = j + int32(uint32(b)>>3)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = 1
	D = b & 7
	ai = int32(int64(ah) | int64(C<<(uint(D)%32)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ai)
	E = l1 + C
	if l3 == 0 {
		c = b
		f = E
		goto a
	}
	if uint32(b) < 192 {
		c = b
		f = E
		goto a
	}
	if b&32 == 0 {
		goto d
	}
	if b&16 == 0 {
		goto e
	}
	if b&8 == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	k = 63
	G = ap & k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	H = aq & k
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	I = ar & k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	J = as & k
	if b&4 == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	K = 6
	c = at&63 | (b<<30&1073741824 | J<<24 | I<<18 | H<<12 | G<<(uint(K)%32))
	f = l1 + K
a:
	if l2 == 0 {
		goto b
	}
	if l3|l4 != 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+c)+256)))
	af = j + int32(uint32(ae)>>3)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aL = int32(int64(aK) | int64(int32(1)<<(uint(ae&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aL)
b:
	m.G0 = i + 16
	return f
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b<<6&1984 | aj&63
	f = l1 + 2
	goto a
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	F = 63
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = ak&F | (b<<12&61440 | al&F<<6)
	f = l1 + 3
	goto a
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	p = 63
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	c = am&p | (an&p<<12 | D<<18 | ao&p<<6)
	f = l1 + 4
	goto a
g:
	c = b<<24&50331648 | J<<18 | I<<12 | H<<6 | G
	f = l1 + 5
	goto a
h:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[0]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<8+9813936+c&127<<1))))
	aw = *(*int32)(unsafe.Add(a, uint32(av*12)+uint32(_consts[1])))
	e = aw + c
	if l3 != 0 {
		goto i
	}
	if 255 < uint32(e) {
		goto b
	}
	ad = j + int32(uint32(e)>>3)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aI = int32(int64(aH) | int64(int32(1)<<(uint(e&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aI)
	goto b
i:
	l = i + 10
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r <= q {
		z = e
		A = q
		goto c
	}
	s = q
	t = 9769648
j:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if e <= ax {
		d = s
		goto k
	}
	L = s + 1
	if r != L {
		s = L
		t = t + 4
		goto j
	}
	d = r
k:
	N = l + d
	if d <= 0 {
		Y = e
		Z = d
		aa = N
		goto l
	}
	O = d & 3
	if O == 0 {
		goto m
	}
	u = e
	v = d
	P = O
n:
	ay = u&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l+v))) = uint8(ay)
	Q = 1
	w = v - Q
	R = int32(uint32(u) >> 6)
	S = P - Q
	if S != 0 {
		u = R
		v = w
		P = S
		goto n
	}
	x = R
	T = w
	U = l + w
o:
	if uint32(d) < 4 {
		z = x
		A = d
		goto c
	}
	g = x
	V = T + 4
	h = U
p:
	n = 63
	o = 128
	az = g&n | o
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(az)
	aA = int32(uint32(g)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(h-1))) = uint8(aA)
	aB = int32(uint32(g)>>12)&n | o
	*(*uint8)(unsafe.Add(a, uint32(h-2))) = uint8(aB)
	aC = int32(uint32(g)>>18)&n | o
	*(*uint8)(unsafe.Add(a, uint32(h-3))) = uint8(aC)
	y = 4
	W = int32(uint32(g) >> 24)
	X = V - y
	if y < X {
		g = W
		V = X
		h = h - y
		goto p
	}
	z = W
	A = d
c:
	Y = z
	Z = A
	aa = l
l:
	aD = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[3])))
	aE = aD | Y
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aE)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	ac = j + int32(uint32(ab)>>3)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aG = int32(int64(aF) | int64(int32(1)<<(uint(ab&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aG)
	goto b
m:
	x = e
	T = d
	U = N
	goto o
}
func Fn1271(m *base.Module, l0 int32, l1 int32) {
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
	av = Fn9565(m, au, 9291051, b+16)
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
	u = Fn12324(m, t, -1, L)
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
	R = 8709516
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
	B = Fn11711(m, aF, aG)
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
	U = Fn1223(m, H, c, aI, aJ)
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
	Fn11878(m, 0, 9036108, b)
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
	Fn1206(m, 5, 1)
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
	ao = 8527647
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
	aV = Fn12555(m, c, e, 9357320)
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
	aN = Fn12534(m, c, W, aM, W)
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
	aX = Fn12471(m, c, 9357320, e+ae+1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = 3
	goto c
G:
	ad = 9158602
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
	aT = Fn12471(m, c, 9357320, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto N
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	a1 = Fn1227(m, c, U, a0)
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
	Fn9443(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2661(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if v == 8 {
		goto f
	}
	l = 0
g:
	x = Fn9566(m, u, l, 8719932, c)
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
	Fn2376(m, n)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa <= 0 {
		goto d
	}
	Fn2384(m, n, 8783710)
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
	Fn11878(m, o, 8598123, o)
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
	j = Fn12170(m, b, 23917656, 23894368, 0)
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
	i = Fn12170(m, b, 23917656, 23894368, 0)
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
func Fn2939(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9547(m, j, B)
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
	Fn9530(m, t, v, 0, w, u)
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
	Fn9529(m, A, 3)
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
	am = Fn9553(m, l, b+12, E)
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
	ap = Fn9553(m, n, b+8, G)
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
	Fn9538(m, 3, 9247634, 0)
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
	*(*int64)(unsafe.Add(a, _consts[6])) = aa
	H = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = H
	*(*int64)(unsafe.Add(a, _consts[8])) = aa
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
	aE = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = aH
	au = Fn2919(m, b+32)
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
	*(*int64)(unsafe.Add(a, _consts[13])) = Z
	*(*int32)(unsafe.Add(a, _consts[7])) = 4
	*(*int64)(unsafe.Add(a, _consts[14])) = Z
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	g = b + 32
	aw = 25540056
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, _consts[7])) = ax
	aI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, _consts[6])) = aI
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
	*(*int64)(unsafe.Add(a, _consts[8])) = z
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
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var k, q, l, h, i, n, f, r, v, e, s, w, x, b, o, t int32
	var u, a, c, p, j, g int32
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	q = *(*int32)(unsafe.Add(d, uint32(l1)))
	l = k + q
	if q == 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	h = l2
	i = k
h:
	n = i + 1
	f = int32(*(*uint8)(unsafe.Add(d, uint32(i))))
	r = base.I32_extend8_s(f)
	if 0 <= r {
		goto i
	}
	if uint32((r+95)&255) <= 62 {
		goto j
	}
	if l == n {
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(d, uint32(i)+1)))
	e = i + 2
	s = 1
	w = int32(*(*uint16)(unsafe.Add(d, uint32(v<<(uint(s)%32))+uint32(_consts[16]))))
	x = int32(*(*uint16)(unsafe.Add(d, uint32(f<<(uint(s)%32))+uint32(_consts[17]))))
	b = w + x
	if uint32(b) <= 137 {
		goto l
	}
	if uint32(b-1128) <= 93 {
		o = b<<1 + 22137952
		goto c
	}
	if 7807 < uint32(b) {
		goto m
	}
d:
	o = b<<1 + 22056768
c:
	t = int32(*(*uint16)(unsafe.Add(d, uint32(o))))
	if t != 0 {
		a = e
		c = t
		goto a
	}
n:
	u = -1
	if uint32(f-253) < 3 {
		goto e
	}
	if f == 160 {
		goto e
	}
	if f != 128 {
		a = e
		c = u
		goto a
	}
e:
	a = n
	c = u
a:
	*(*int32)(unsafe.Add(d, uint32(h))) = c
	p = h + 4
	if uint32(l) <= uint32(a) {
		j = p
		g = a
		goto b
	}
	if uint32(p) < uint32(l2+l3<<2) {
		h = p
		i = a
		goto h
	}
	j = p
	g = a
b:
	*(*int32)(unsafe.Add(d, uint32(l0))) = g
	*(*int32)(unsafe.Add(d, uint32(l1))) = l - g
	return (j - l2) >> 2
f:
	j = l2
	g = k
	goto b
g:
	j = l2
	g = k
	goto b
i:
	a = n
	c = f
	goto a
j:
	a = n
	c = f + 65216
	goto a
k:
	*(*int32)(unsafe.Add(d, uint32(h))) = -1
	j = h + 4
	g = l
	goto b
o:
	if 1880 <= uint32(b-8836) {
		goto n
	}
	a = e
	c = b + 48508
	goto a
m:
	if uint32(b-8272) <= 375 {
		o = b<<1 + 22124192
		goto c
	}
	if 387 < uint32(b-10716) {
		goto o
	}
	o = b<<1 + 22120056
	goto c
l:
	switch b - 31 {
	case 0:
		a = e
		c = 65340
		goto a
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto d
	case 29:
		goto r
	case 49:
		goto s
	case 50:
		goto t
	default:
	}
	if b != 137 {
		goto d
	}
	a = e
	c = 65506
	goto a
t:
	a = e
	c = 65505
	goto a
s:
	a = e
	c = 65504
	goto a
r:
	a = e
	c = 65293
	goto a
q:
	a = e
	c = 8741
	goto a
p:
	a = e
	c = 65374
	goto a
}
func Fn3801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, v, b, h, i, j, w, x, k, y, z, c, l, n, o int32
	var p, A, B, C, D, q, E, F, G, H, r, I, J, K, L, s int32
	var N, O, P, Q, t, R, S, T, U, d, e, f, V int32
	g = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < g {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b&15 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	switch l0 - 14 {
	case 0:
		goto o
	case 1:
		d = g
		goto c
	default:
	case 13:
		goto p
	}
	h = b & 16
	if 93 < uint32(l0-33) {
		goto f
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 17
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
a:
	e = 0
d:
	f = e
g:
	V = m.G0
	m.G0 = V + 32
	return f
j:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = b + 2
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	if l0 == 67 {
		goto a
	}
	t = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, t, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if 0 <= T {
		goto a
	}
	e = t
	goto d
m:
	if l0 == 41 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	s = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, s, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto a
	}
	e = s
	goto d
l:
	if l0 == 36 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	r = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, r, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 <= K {
		goto a
	}
	e = r
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 16
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(c-33) <= 37 {
		goto s
	}
	if 93 < uint32(l0-33) {
		goto e
	}
	if c == 73 {
		goto e
	}
	if 56 <= uint32(c-71) {
		goto e
	}
	l = l0 + c*94 - 6674
	if 5202 < uint32(l) {
		goto h
	}
	n = l<<1 + 22315886
t:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		p = o
		goto u
	}
h:
	p = -1
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, p, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if 0 <= C {
		goto a
	}
	f = -1
	goto g
o:
	d = 16
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 127 < uint32(l0) {
		goto i
	}
	if h != 0 {
		goto i
	}
	w = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	f = -1
	goto g
i:
	k = -1
	y = m.T0[j].(func(*base.Module, int32, int32) int32)(m, k, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 0 <= y {
		goto a
	}
	e = k
	goto d
b:
	return 0
e:
	q = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, q, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if 0 <= G {
		goto a
	}
	e = q
	goto d
s:
	if 94 <= uint32(l0-33) {
		goto e
	}
	if base.B2i32(c == 34)&base.B2i32(102 <= uint32(l0)) != 0 {
		goto h
	}
	n = (c*190+l0)<<1 + 22289090
	goto t
r:
	d = b + 1
	goto c
q:
	d = b + 1
	goto c
}
func Fn3925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, t, u, g, h, i, j, v, k, w, x, y, c, l, f int32
	var z, A, B, C, n, o, D, E, F, G, H, I, J, K, p, q int32
	var r, d, b, L int32
	e = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < e {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch u {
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
	default:
		d = e
	}
b:
	b = d
a:
	L = m.G0
	m.G0 = L + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	d = e
	goto b
n:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(uint32(c)>>8) & 255
	f = int32(uint32(c) >> 24)
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>14)&1020|int32(uint32(l)>>4), z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if 0 <= B {
		goto d
	}
	b = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y | (l0&63 ^ 32)
	b = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = x | (l0<<8&16128 ^ 8192)
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w | (l0<<16&4128768 ^ 2097152)
	b = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0<<24&1056964608 ^ 536870912
	b = 0
	goto a
i:
	if l0 != 10 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	b = 0
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	v = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))))
	if v != l0 {
		goto p
	}
	if j != 5 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 2
	b = 0
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l0 != 98 {
		goto q
	}
	if g == 0 {
		*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 4294967297
		b = 0
		goto a
	}
q:
	if l0 != 10 {
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g + 1
		b = 0
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	b = h
	goto a
p:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = k
	b = k
	goto a
d:
	if uint32(c) < 33554432 {
		goto e
	}
	n = -1
	o = c & 255
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l<<4|int32(uint32(o)>>2), D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F < 0 {
		d = n
		goto b
	}
	if uint32(c) < 50331648 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0&63|o<<6^32, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J < 0 {
		d = n
		goto b
	}
e:
	if uint32(c) < 67108864 {
		goto r
	}
	p = 4
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	q = f - 3
	if uint32(q) <= uint32(f) {
		goto t
	}
	r = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r << 24
	b = 0
	goto a
c:
	return 0
r:
	p = 8
	goto s
t:
	r = q
	goto u
}
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, h, c, j, D, n, E, F, G, d, H, k, o, I, J int32
	var K, L, N, O, p, q, P, e, r, Q, R, s, S, t, T, U int32
	var V, l, W, u, X, i, v, Y, f, w, x, Z, aa, ab, ac, ad int32
	var y, ae, af, ag, ah, ai, z, aj, ak, al, am, an, A, ao, ap, aq int32
	var ar, as, b, at, au, g, av int32
	_, _, _, _, _ = N, ac, ah, am, ar
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto f
	}
	h = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		b = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if D == 0 {
		b = h
		goto b
	}
	switch l2 {
	case 0:
		goto g
	default:
		b = h
	case 2:
		goto h
	}
b:
	g = b
c:
	av = m.G0
	m.G0 = av + 32
	return g
f:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, at, l0, 9178067, 8869413)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = 0
	goto c
h:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if d == 10 {
		goto j
	}
	k = l1
k:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if o != 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+60))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, J, k, 6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 1
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= n {
		goto n
	}
o:
	F = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	g = 0
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if n < E {
		b = h
		goto b
	}
	goto o
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = H + 8
	goto k
p:
	p = 0
	switch o - 3 {
	case 0:
		goto q
	case 1:
		b = p
		goto b
	default:
		i = d
	}
e:
	if i&255 == 10 {
		goto r
	}
	f = l1
	w = i
s:
	switch w&255 - 2 {
	case 0, 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
		b = p
		goto b
	}
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if I != 1 {
		goto p
	}
	goto m
a:
	return 0
q:
	if d == 10 {
		goto x
	}
	e = l1
	r = d
y:
	if r&255 != 9 {
		i = d
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	s = Fn11512(m, e, 8702188, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	t = Fn9257(m, s, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn11805(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	if t != 0 {
		goto z
	}
	l = V
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if W&64 != 0 {
		goto B
	}
	u = 262
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	i = X
	goto e
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	e = q + 8
	r = P
	goto y
z:
	l = t
	goto A
B:
	u = 6
	goto C
d:
	b = 1
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, ao, f, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aj, f, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = 1
	goto c
u:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+60))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, ae, f, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, Z, f, 253)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	f = v + 8
	w = Y
	goto s
}
func Fn4627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, e, u, H, h, I, i, c, J, K, j, L, v, N, o, p int32
	var w, x, y, k, z, l, A, O, q, P, Q, R, r, S, T, U int32
	var V, B, W, C, D, X, E, Y, n, Z, b, aa, ab, ac, s, d int32
	var ad, ae, af, ag, ah, g, ai, aj, f, ak, F, al, am, t int32
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8192
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto h
	}
	i = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[24]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto i
	}
	q = c
j:
	if q == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9530(m, 3, 1, Q+16, 0, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
h:
	Fn9529(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	if u == 1 {
		goto d
	}
	r = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto l
	}
	U = Fn9553(m, r, e+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	B = 0
	Fn9530(m, 9, 2, B, B, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if j == c {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto m
	}
	y = j
n:
	k = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(k == c)
	if k == c {
		l = z
		goto e
	}
	if k != 0 {
		y = k
		goto n
	}
	l = z
e:
	A = l
o:
	if A != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[24]))
	q = O
	goto j
m:
	v = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if v == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+288))
	o = N
	p = v - 1
q:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(w == c)
	if w == c {
		l = x
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto q
	}
	l = x
	goto e
p:
	A = 0
	goto o
k:
	Fn9530(m, 9, 1, 0, 18, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = C - 8
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if X == 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n < 0 {
		goto s
	}
	b = Fn9490(m, n&2147483640+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = *(*int32)(unsafe.Add(a, uint32(C-4)))
	s = b + 16
	d = Fn27205(m, ab, ac, s, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d < 0 {
		goto t
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 1 {
		goto f
	}
	g = Fn9495(m, b, 1, d, 24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj & -513
	t = g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	goto d
r:
	E = 0
	Fn11878(m, E, 8916811, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	Fn9538(m, 2, 9213419, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
t:
	Fn9443(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	f = Fn9490(m, d&2147483640+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = d + 1
	if F != 0 {
		goto u
	}
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		t = f
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am - 1
	t = f
	goto g
u:
	base.MemoryCopy(m, f+16, s, F)
	goto v
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn9500(m, l0, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = Fn8910(m, b, 0)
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
	K = Fn9266(m, b, s, c, s)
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
	P = Fn28022(m, b)
	a = m.M
	u = Fn28010(m, b, 47, P+1)
	a = m.M
	if u == 0 {
		goto o
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(l)
	Z = Fn9266(m, b, l, c, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
p:
	Fn9443(m, b)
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
	j = Fn28030(m, l1, 8621089)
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
	h = Fn28030(m, l1, 8621089)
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
	Fn9443(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = 0
	goto d
h:
	Fn9443(m, f)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto g
	}
a:
	return 0
l:
	E = Fn28022(m, f)
	a = m.M
	F = Fn11258(m, 25547364, f, E)
	a = m.M
	if F != 0 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if G == 1 {
		goto v
	}
w:
	Fn9443(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
v:
	H = Fn28022(m, f)
	a = m.M
	I = Fn11258(m, 25547688, f, H)
	a = m.M
	if I != 0 {
		goto h
	}
	goto w
n:
	Fn9443(m, b)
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
	Fn9443(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = -1
	goto d
z:
	Fn9443(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
o:
	v = 0
	Q = Fn9266(m, b, v, c, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto p
	}
	g = Fn8910(m, b, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	w = Fn28030(m, g, b)
	a = m.M
	if w != 0 {
		goto A
	}
B:
	U = Fn28022(m, g)
	a = m.M
	x = Fn28010(m, g, 47, U+1)
	a = m.M
	if x == 0 {
		goto z
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(k)
	V = Fn9266(m, g, k, c, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn9443(m, g)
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
func Fn5033(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9011261, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5546(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5049(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9038984, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5050(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9093942, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5051(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9084122, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5053(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9087143, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5075(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5352(m, l0, b, 9065648, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5504(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5077(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5352(m, l0, b, 9065628, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5504(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5093(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5382(m, l0, b, 9062817, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5494(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9060063, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9108178, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9074014, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5101(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9108202, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5102(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9101119, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5103(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5402(m, l0, l1, b, 9108240, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5104(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5384(m, l0, b, 9021750, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5105(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5384(m, l0, b, 9067809, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5120(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9104314, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5121(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9104312, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9104303, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5127(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9102776, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5142(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5328(m, l0, b, 9115919, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5493(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5143(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5328(m, l0, b, 9108259, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5144(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5328(m, l0, b, 9115933, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5493(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5145(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5328(m, l0, b, 9108485, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5493(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5217(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9100738, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5248(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9111120, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5458(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5249(m *base.Module, l0 int32, l1 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn9987(m, I, 8413250, 0)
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
	P = Fn5311(m, l0, l1, b, 9113194, c, c+4, 0, c+8)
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
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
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
	Fn9443(m, h)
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
	i = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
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
	w = 9123169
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
	Fn9443(m, i)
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
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn8929(m, i, 2, 8504174, i)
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
	x = Fn9565(m, f, 8709944, a+80)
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
	Fn8929(m, r, 2, 9272474, r)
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
	*(*int32)(unsafe.Add(b, uint32(a+56))) = 9028236
	*(*int32)(unsafe.Add(b, uint32(a+60))) = 5
	C = *(*int32)(unsafe.Add(b, uint32(a)+116))
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = C
	D = *(*int32)(unsafe.Add(b, uint32(a)+112))
	*(*int32)(unsafe.Add(b, uint32(a+68))) = D
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = t
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = s
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	E = Fn5476(m, l1, l5, l3, l2, 8711163, a+32)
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
	A = Fn5476(m, l1, l5, l3, l2, 8509744, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = A
	goto k
}
func Fn5366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, I, b, i, J, j, K, L, p, q, N, r, s, t, u, v int32
	var O, k, l, n, P, Q, w, R, S, o, T, U, x, V, W, y int32
	var z, A, B, C, X, c, D, Y, E, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, F, G, d, e, f, g, ak, H int32
	h = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto h
	}
	j = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto i
	}
	p = 1
	q = Fn9547(m, j, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto d
	}
	d = j
	e = 4
	f = p
	g = 9
c:
	Fn9530(m, g, f, 0, e, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = -1
j:
	m.G0 = b + 32
	return H
h:
	Fn9529(m, 2, 5)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		d = h
		e = 0
		f = h
		g = 1
		goto c
	}
a:
	return 0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 3 {
		k = 1
		goto e
	}
	t = 2
	if s != t {
		goto k
	}
	k = 0
e:
	l = 0
	if i == 2 {
		c = l
		goto b
	}
	n = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	w = 3
	R = Fn9553(m, n, b+28, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		F = n
		G = w
		goto f
	}
m:
	if uint32(i) < 4 {
		c = l
		goto b
	}
	o = l0 + 96
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if T == 4 {
		goto n
	}
	x = 4
	V = Fn9553(m, o, b+24, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		F = o
		G = x
		goto f
	}
o:
	if i != 5 {
		c = l
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if y == 3 {
		c = 1
		goto b
	}
	z = 2
	if y != z {
		goto p
	}
	c = 0
b:
	D = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(D) < uint32(Y) {
		goto q
	}
	E = D
r:
	Fn5445(m, b+8, E|c, 9042707, 6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn5486(m, b+8, r, l1, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn5481(m, b+8, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(ac) {
		goto s
	}
t:
	if c != 0 {
		goto u
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	H = 0
	goto j
i:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	r = L
	goto d
k:
	u = l0 - -64
	v = Fn9550(m, u, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v != 2 {
		k = base.B2i32(v != 0)
		goto e
	}
	d = u
	e = 2
	f = t
	g = 9
	goto c
f:
	d = F
	e = 0
	f = G
	g = 9
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	goto o
v:
	c = base.B2i32(C != 0)
	goto b
p:
	A = 5
	B = l0 + 112
	C = Fn9550(m, B, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C != 2 {
		goto v
	}
	d = B
	e = z
	f = A
	g = 9
	goto c
q:
	E = 4
	goto r
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5481(m, b+8, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5481(m, b+8, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto t
u:
	Fn5446(m, b+8, 9028390, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5555(m *base.Module, l0 int32) {
	a := m.M
	var b, h, z, i, A, j, B, c, k, C, l, D, d, n, E, o int32
	var F, e, p, G, q, H, r, I, J, K, s, L, N, O, t, P int32
	var Q, R, S, u, T, f, v, U, w, V, g, x, W, y, X, Y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto k
	}
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 != 0 {
		goto l
	}
	Fn9443(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	if p&128 != 0 {
		goto m
	}
	Fn9443(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t != 0 {
		goto r
	}
s:
	Fn5442(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if u != 0 {
		goto t
	}
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f != 0 {
		goto v
	}
w:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g != 0 {
		goto x
	}
y:
	Fn9443(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
h:
	Fn28045(m, b)
	a = m.M
	goto b
a:
	return
i:
	Fn9443(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto j
k:
	Fn28045(m, c)
	a = m.M
	goto c
l:
	Fn28045(m, d)
	a = m.M
	goto d
m:
	Fn28045(m, e)
	a = m.M
	goto e
n:
	Fn11320(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto o
p:
	Fn11320(m, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn9443(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto q
r:
	Fn11320(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto s
t:
	Fn9443(m, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto u
v:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto f
	}
	if v&128 != 0 {
		goto z
	}
	Fn9443(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto w
z:
	Fn28045(m, f)
	a = m.M
	goto f
x:
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&64 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto g
	}
	if x&128 != 0 {
		goto A
	}
	Fn9443(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto y
A:
	Fn28045(m, g)
	a = m.M
	goto g
}
func Fn6356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, s, b, i, e, j, t, u, v, k, l, d, n, w, x, c int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, o, p, f, q, r, T, g, U, V int32
	var W int64
	_, _ = u, w
	h = 0
	s = m.G0
	b = s - 192
	m.G0 = b
	i = -1
	e = h
	j = h
c:
	if i != 1 {
		goto d
	}
	d = e
	n = j
e:
	if n == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	c = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn6309(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if z != 0 {
		goto i
	}
j:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if B != 0 {
		goto k
	}
l:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if D != 0 {
		goto m
	}
n:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if F != 0 {
		goto o
	}
p:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if H != 0 {
		goto q
	}
r:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if J != 0 {
		goto s
	}
t:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if L != 0 {
		goto u
	}
v:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if O != 0 {
		goto w
	}
x:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if Q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551848)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
y:
	m.G0 = b + 192
	return 0
a:
	S = int32(m.ExcTag)
	W = int64(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	if t != 2 {
		c = e
		goto h
	}
	u = 25638312
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b + 16
	k = b + 16
	l = b + 12
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(k))) = l
		d = v
		n = 0
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	w = Fn6326(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551720)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551736)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551768)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551784)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551800)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551816)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn11805(m, 25551832)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	goto x
z:
	o = int32(W)
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	q = b + 12
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == q {
		goto B
	}
	g = 0
C:
	if g != 0 {
		goto D
	}
	Fn12165(m, f, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	g = r
	goto C
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+188))
	i = g
	e = U
	j = p
	goto c
}
func Fn6422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, E, F, G, H, I, o, h, p, q, i, J, r, j int32
	var s, k, t, K, L, N, u, O, P, e, Q, v, w, R, f, S int32
	var l, T, U, x, V, W, y, X, Y, g, Z, z, aa, ab, A, ac int32
	var B, C, ad, ae, af, ag, ah, n, ai, aj, ak, al, am, D, an, ao int32
	_ = aj
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -20
	F = Fn9565(m, E, 9288455, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = o - 72
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 0 {
		goto i
	}
j:
	i = 0
	Fn11878(m, i, 8895068, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = i
k:
	j = *(*int32)(unsafe.Add(a, uint32(o-44)))
	if j != 0 {
		goto l
	}
	e = r
m:
	if e == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q == 1 {
		f = e
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		f = v
		goto d
	}
c:
	w = 0
	Fn8929(m, w, 2, 8469179, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
h:
	Fn9543(m, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		r = q
		goto k
	}
	goto j
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = Fn12465(m, S, c+-28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	g = l
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = Fn12550(m, f, g, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ab == 16 {
		goto e
	}
	A = 0
	Fn8929(m, A, 2, 8500255, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	if l != 0 {
		goto q
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	m.T0[an].(func(*base.Module, int32))(m, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 0 {
		goto r
	}
s:
	t = 0
	Fn11878(m, t, 8895068, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
t:
	if uint32(j) <= 3 {
		goto u
	}
	u = k
v:
	O = Fn6406(m, h, u, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto m
r:
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if k != 0 {
		goto t
	}
	goto s
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))))
	N = *(*int32)(unsafe.Add(a, uint32(k+L)))
	u = N
	goto v
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
		g = Y
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x != 0 {
		goto w
	}
x:
	y = 0
	Fn8929(m, y, 2, 8875101, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
w:
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	m.T0[V].(func(*base.Module, int32))(m, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto x
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto y
	}
	C = Fn12547(m, f, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if C != 0 {
		n = C
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = Fn12471(m, f, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = ag
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = Fn12492(m, f, n, g, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto p
y:
	n = 0
	goto g
q:
	al = *(*int32)(unsafe.Add(a, _consts[38]))
	m.T0[al].(func(*base.Module, int32))(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, E, F, G, H, I, p, s, t, u, J, d, v, K, L int32
	var l, N, O, h, i, P, w, Q, R, x, S, T, U, q, V, W int32
	var X, Y, r, Z, aa, ab, e, ac, y, z, A, B, ad, ae, af, ag int32
	var j, f, ah, n, ai, aj, ak, C, al, am, an, ao, ap, k, g, aq int32
	var o, ar, as, at, D, au, av, aw, ax int32
	_, _, _ = X, aa, an
	c = m.G0
	b = (c - 448) & -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 56
	F = Fn9565(m, E, 8702504, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if s == 10 {
		goto c
	}
	d = p
	v = s
d:
	if v&255 != 6 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = Fn9490(m, h&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	w = i + 16
	if h != 0 {
		goto h
	}
i:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	q = U
l:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V != 384 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(r-65) <= 4294967246 {
		goto n
	}
	e = Fn9490(m, r&120+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	y = b - -64
	z = 16
	A = q + z
	base.MemoryCopy(m, y, A, int32(384))
	B = e + z
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = Fn27420(m, y, B, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = m.G0
	j = ag - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b - -64
	f = 0
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+f))) = uint8(n)
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ai+f+1))) = uint8(n)
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+f+2))) = uint8(n)
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+f+3))) = uint8(n)
	C = f + 4
	if 384 != C {
		f = C
		goto o
	}
	if ae != 0 {
		goto p
	}
	ap = m.G0
	k = ap - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	g = 0
q:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+g))) = uint8(o)
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ar+g+1))) = uint8(o)
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(as+g+2))) = uint8(o)
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(at+g+3))) = uint8(o)
	D = g + 4
	if 384 != D {
		g = D
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11644(m, au)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
		ax = 0
		*(*uint8)(unsafe.Add(a, uint32(B+aw))) = uint8(ax)
		m.G0 = c
		return
	}
a:
	return
b:
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn6481(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = c
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	u = t + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	d = u
	v = J
	goto d
e:
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, K, 1, 8790041, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = c
	return
f:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(O) < 2 {
		q = l
		goto l
	}
	goto g
h:
	base.MemoryCopy(m, w, l+16, h)
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S - 1
	goto k
m:
	W = *(*int32)(unsafe.Add(a, _consts[41]))
	X = Fn9987(m, W, 8737578, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = c
	return
n:
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	aa = Fn9987(m, Z, 8736410, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = c
	return
p:
	Fn9443(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[41]))
	an = Fn9987(m, am, 8591181, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.G0 = c
	return
}
func Fn6526(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9565(m, s, 8509700, b)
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
	c = Fn9490(m, d&-8+24)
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
	K = *(*int32)(unsafe.Add(a, _consts[42]))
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
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn6481(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, y, 3, 8750201, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, B, 4, 8747667, 0)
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
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	E = Fn9987(m, D, 8424513, 0)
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
	Fn9443(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9443(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	R = Fn9987(m, Q, 8424513, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6528(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9565(m, s, 8509700, b)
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
	c = Fn9490(m, d&-8+24)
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
	K = *(*int32)(unsafe.Add(a, _consts[43]))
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
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn6481(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, y, 3, 8750400, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, B, 4, 8748061, 0)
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
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	E = Fn9987(m, D, 8424513, 0)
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
	Fn9443(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9443(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	R = Fn9987(m, Q, 8424513, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6606(m *base.Module, l0 int32, l1 int32) {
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
	bO = Fn9565(m, bN, 8580701, c)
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
	Fn27541(m, g, 64)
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
	Fn27450(m, d+128, w)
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
	Fn27442(m, d+96, w)
	a = m.M
	ab = d - -64
	Fn27443(m, d, ab, 64)
	a = m.M
	Fn27451(m, b+96, ab, w, d+32)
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
	Fn27550(m, ab, aB)
	a = m.M
	Fn27550(m, d, aB)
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
	da = Fn11261(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = da
	Fn9598(m, l1, c+48, 1120)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	Fn9598(m, l1, c+16, 32)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn6481(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto c
e:
	bT = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, bT, 1, 8748687, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto c
i:
	aC = aw + -32
	ca = Fn27510(m, b+32, aC)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	aD = w + 1184
	cc = Fn27509(m, b, aC, aD)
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
	Fn2148(m, b+1184)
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
	Fn27436(m, i, h+15, R, by)
	a = m.M
	cE = 128
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b+1412)))
	bz = cF - by
M:
	Fn27436(m, i, h+15, bz, 1)
	a = m.M
	Fn27435(m, i)
	a = m.M
N:
	bA = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b+1416)))
	Fn27437(m, i, c+16, bA, cG)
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
	Fn27435(m, ac)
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
	Fn27436(m, ac, b - -64 + C, af, D)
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
	Fn27435(m, ac)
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
	Fn27435(m, ag)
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
	Fn27436(m, ag, b+F, aj, G)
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
	Fn27435(m, ag)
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
	Fn27435(m, ak)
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
	Fn27436(m, ak, b+32+I, an, J)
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
	Fn27435(m, ak)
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
	Fn27435(m, ao)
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
	Fn27436(m, ao, aD+L, ar, N)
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
	Fn27435(m, ao)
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
	Fn27435(m, as)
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
	Fn27436(m, as, 24424864+P, av, Q)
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
	Fn27435(m, as)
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
	Fn27435(m, i)
	a = m.M
	goto N
J:
	Fn27435(m, i)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[41]))
	c8 = Fn9987(m, c7, 8591181, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6806(m *base.Module, l0 int32) int32 {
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
	b = Fn9490(m, (aj-int32(uint32(ak^-1)>>30)&1)<<4+4216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(116))
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	q = b + 4168
	Fn11602(m, q, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = v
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
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn11608(m, q, l0)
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
	Fn6711(m, b, aC)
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
	Fn9443(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto E
H:
	Fn28045(m, h)
	a = m.M
	goto f
F:
	aI = Fn9268(m, ac, t)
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
func Fn7220(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, D, E, 0, F, C)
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
	ai = Fn11264(m, ah)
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
	Fn8929(m, Z, 2, 8920387, Z)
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
	Fn9529(m, B, B)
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
	aB = Fn11310(m, P, aA, b+8)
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
	at = Fn11310(m, ar, as, b+8)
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
	aD = Fn11293(m, P, g, b+8)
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
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11872(m, 8, 8668689, 0)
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
	Fn11872(m, 8192, 8917611, 0)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	goto g
	goto g
}
func Fn8505(m *base.Module, l0 int32, l1 int32) {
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
	aQ = Fn9565(m, aP, 8702515, d)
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
	Fn11882(m, 8491047, 0)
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
	H = Fn9493(m, n, 1, 2)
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
	e = Fn28022(m, c)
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
	q = Fn27639(m, b, -1, aG, C, aZ)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn28045(m, r)
	a = m.M
	if q < 0 {
		goto F
	}
	aH = 3
	ae = 1107230720
	af = 0
	a9 = Fn27608(m, b, q, af, af)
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
	bf = Fn27597(m, b, q)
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
	Fn9443(m, c)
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
	Fn11878(m, al, 8917025, al)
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
	f = Fn28044(m, e+2)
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
	a5 = Fn27672(m, 0, b+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = a5
	goto B
C:
	Fn28045(m, r)
	a = m.M
	goto f
D:
	aG = r
	goto E
F:
	Fn27700(m, C)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ak = q
	goto N
G:
	Fn27619(m, b+8, 25, 0)
	a = m.M
	p = -1
	goto d
H:
	Fn27619(m, b+8, 34, 0)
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
	ah = Fn27602(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ah
	if ah != 0 {
		s = ah
		goto m
	}
	Fn27619(m, b+8, 14, 0)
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
	Fn27604(m, k)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	p = aL
	goto d
O:
	aM = 2
	goto R
P:
	Fn27617(m, b+8)
	a = m.M
	goto Q
}
func Fn8995(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[48]))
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
	J = Fn8993(m, c, i+-36)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	if L != 0 {
		goto e
	}
	d = f
c:
	O = 25635888
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = P - 1
	Q = 25635888
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	if A <= 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	p = R + S*(A-1)
o:
	if p != 0 {
		goto p
	}
	B = 0
q:
	*(*int32)(unsafe.Add(a, _consts[48])) = B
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
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	if C&1048576 != 0 {
		goto r
	}
	if C&2 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn9443(m, D)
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
	Fn9443(m, E)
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
	j = 8879143
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8929(m, 8704738, 8, 8565750, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto d
t:
	j = 8884564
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
	t = 8879143
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn8929(m, 8704738, 8, 9242658, i+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	goto d
v:
	t = 8884564
	goto w
e:
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l == 0 {
		d = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn8991(m, q, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
s:
	Fn8986(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = Fn9046(m, l0, l1, l2)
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
	X = Fn9046(m, f, l1, l2)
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
	O = Fn9045(m, f, l1, l2)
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
func Fn9690(m *base.Module, l0 int32) {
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
	Fn9443(m, i)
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
	Fn9690(m, D)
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
	Fn11804(m, H)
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
	Fn9690(m, K)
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
	Fn9443(m, g)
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
	Fn9443(m, h)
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
	Fn11621(m, O)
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
	Fn9443(m, e)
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
	Fn9443(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9690(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9690(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9690(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9690(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = 40
	goto c
}
func Fn9728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, f, B, C, D, E, F, k, G, n, H, I, J, K, b, o int32
	var p, L, g, q, N, O, P, Q, r, e, s, R, h, S, T, i int32
	var t, u, c, d, v, l, w, j, x, y, z, U, V, W int32
	_ = V
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto d
	}
e:
	n = l2*24 + 32
	if l3&1 != 0 {
		goto f
	}
	J = Fn9490(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o & 64
	if (int32(uint32(o)>>7)^l3)&1 == 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = g&-8 + 24
	if l3&1 != 0 {
		goto j
	}
	P = Fn9490(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 22
	e = P
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	s = e + 16
	if g != 0 {
		goto l
	}
m:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(R)
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	S = Fn11712(m, h, l3&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 == i {
		goto c
	}
	t = l2 & 3
	if 4 <= uint32(l2) {
		goto n
	}
	w = i
o:
	j = w*24 + b + 48
	x = t
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j-16))) = y
	z = x - 1
	if z != 0 {
		j = j + 24
		x = z
		goto p
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	V = Fn11308(m, U, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = f + 16
	return b
d:
	if l3&1 != 0 {
		goto q
	}
	E = Fn9467(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = E
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	Fn11260(m, k, 8, 7306, l3&1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
q:
	C = Fn9441(m, 44)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = C
		goto r
	}
a:
	return 0
f:
	H = Fn9441(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = H
	goto g
h:
	if p == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
		h = l1
		goto b
	}
	h = l1
	goto b
i:
	h = l1
	goto b
j:
	N = Fn9441(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 150
	e = N
	goto k
l:
	base.MemoryCopy(m, s, l1+16, g)
	goto m
n:
	u = i
	c = b
s:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	v = c + 96
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d
	l = u + 4
	if l2&-4 != l {
		u = l
		c = v
		goto s
	}
	if t == 0 {
		goto c
	}
	w = l
	goto o
}
func Fn10315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, h, i, o, p, q, b, j, y, z, A, d, B, C, D, E int32
	var r, F, s, G, H, I, J, K, e, L, N, O, P, Q, t, R int32
	var S, c, f, T, u, U, V, W, X, k, Y, g, Z, aa, ab, v int32
	var ac, ad, l, ae, af, n, w, ag, ah, ai, aj int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 7 {
		goto g
	}
	if i == 10 {
		goto h
	}
	b = h
	j = i
i:
	if j != 8 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, d, 0, C, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	r = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	Fn11600(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aj + 56
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 1
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(T) < 2 {
		goto k
	}
	u = Fn11286(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		k = u
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	k = X
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn11308(m, k, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ab != 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + af
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if w&65280 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto b
g:
	c = h
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = o + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if q == 7 {
		c = p
		goto c
	}
	b = p
	j = q
	goto i
o:
	if uint32(j) <= 2 {
		goto p
	}
	Fn10294(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
j:
	if j != 6 {
		goto o
	}
	Fn10303(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z&6 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 0
	goto b
a:
	return 0
p:
	if i != 10 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if G == 0 {
		goto e
	}
	H = Fn10102(m, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J&6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 0
	goto b
e:
	e = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if N != 2 {
		c = b
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		c = b
		goto c
	}
	Fn11322(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
k:
	k = f
	goto f
l:
	Fn10094(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
m:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	goto n
}
func Fn10348(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9443(m, b)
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
	Fn11804(m, ar)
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
	g = Fn11650(m, f)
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
	Fn11804(m, Z)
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
	Fn10105(m, t, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 25638056
s:
	Fn10322(m, d, v, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto d
	}
	c = 25638056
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
	Fn10105(m, p, l0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
		f = 25638056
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
func Fn10502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, f, o, E, F, G, H, b, I, J, h, K, p, L, q, N int32
	var O, P, Q, g, i, R, r, s, S, t, T, U, V, j, u, v int32
	var W, c, w, x, X, Y, d, Z, aa, y, ab, k, ac, z, ad, A int32
	var ae, af, ag, l, e, ah, ai, aj, B, ak, al, C, am, n int32
	var an, ao, ap int64
	D = m.G0
	f = D - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = l0 + 4
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10124(m, o, F, f+12, G+H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(i) <= 12 {
		goto h
	}
	r = i - 1
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(s) <= uint32(r) {
		goto i
	}
	t = r
j:
	T = *(*int32)(unsafe.Add(a, uint32(g)+28))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+t*20)+11)))
	if U&6 == 0 {
		goto c
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + V
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u == 12 {
		goto l
	}
	c = j
	w = u
m:
	if w&255 == 10 {
		goto n
	}
	d = Fn9465(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	y = d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	n = l1 + 28
e:
	m.G0 = f + 16
	return n
a:
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = P
	goto e
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ag
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ah == 10 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = e
b:
	n = l1 + 28
	goto e
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if int32(uint32(R)>>(uint(i<<1)%32))&192 != 0 {
		goto k
	}
	goto c
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if S&64 == 0 {
		goto c
	}
	t = s
	goto j
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	c = v
	w = W
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Y
	goto o
p:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if al == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	goto b
q:
	Fn9486(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, c, au, K, av, k, L, N, O, aw, P, d, h, Q, ax, e int32
	var t, l, ay, u, v, i, R, w, S, x, T, y, U, V, W, z int32
	var az, X, A, Y, Z, n, aA, g, aB, aC, aD, aE, aF, aa, aG, b int32
	var ab, aH, aI, B, C, aJ, ac, D, ad, o, p, aK, ae, aL, aM, af int32
	var E, ag, F, q, aN, j, aO, aP, aQ, ah, aR, ai, aS, aj, ak, r int32
	var aT, aU, al, G, aV, H, aW, f, am, an, ao, aX, I, ap, aY, s int32
	var aZ, aq, a0, a1, J, a2, ar, a3, as, a4, a5, a6 int32
	var a7 int64
	_ = aH
	at = m.G0
	c = at - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + av
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 7 {
		goto n
	}
	P = k
o:
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	h = K
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q != 4 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aO&4 != 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+(aS|j)<<2)))
	if aj != -1 {
		goto s
	}
t:
	G = 0
u:
	if G != 0 {
		f = G
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aV
g:
	Fn10088(m, H)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	f = 25638056
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am&65280 == 0 {
		s = f
		goto h
	}
	if am&255 == 10 {
		goto v
	}
	I = f
w:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aY + 1
	s = I
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = l0 + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(aq))) = a7
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if a2 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11804(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return a6 + 28
j:
	f = 25638056
	goto d
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab == 0 {
		goto y
	}
	B = ab
z:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(C+(aJ|B)<<2)))
	if ac == -1 {
		goto A
	}
	D = ac + C
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad == b {
		F = D
		goto k
	}
	o = D
	p = ad
B:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aK != B {
		goto e
	}
	if p == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae != aL {
		goto e
	}
	aM = Fn28009(m, p+16, b+16, ae)
	a = m.M
	if aM == 0 {
		F = o
		goto k
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if af == -1 {
		goto C
	}
	E = af + C
	ag = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ag != b {
		o = E
		p = ag
		goto B
	}
	F = E
k:
	q = F
l:
	if q != 0 {
		f = q
		goto d
	}
	Fn10090(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto j
m:
	Fn10591(m, aa, K, l1, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto x
n:
	if L != 10 {
		aa = k
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = N + 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if aw != 7 {
		aa = O
		goto m
	}
	P = O
	goto o
D:
	aC = Fn10097(m, d, h, c, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	switch aC - 4 {
	case 0:
		goto E
	default:
		goto j
	case 2:
		goto F
	}
G:
	goto D
H:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	h = aB + 8
	goto p
I:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < t {
		b = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t <= 47 {
		goto J
	}
K:
	u = e + 16
	v = c + 12
	i = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(R == 45)
	S = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		g = i
		goto a
	}
	T = l - w
	if 10 < T {
		g = i
		goto a
	}
	if base.B2i32(T == 10)&base.B2i32(51 <= x) != 0 {
		g = i
		goto a
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if R == 45 {
		goto L
	}
	U = 1
M:
	if l != U {
		goto N
	}
	n = y
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aA == 45 {
		goto P
	}
	if n < 0 {
		g = i
		goto a
	}
Q:
	g = 1
a:
	if g != 0 {
		goto f
	}
	b = e
	goto c
q:
	switch Q - 6 {
	case 0:
		goto I
	default:
		goto G
	case 4:
		goto H
	}
J:
	if t != 45 {
		b = e
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((ay-58)&255) < 246 {
		b = e
		goto c
	}
	goto K
L:
	U = 2
	goto M
N:
	V = w ^ -1 + l
	W = y
	z = S + 1
R:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = (az - 48) & 255
	if 9 < uint32(X) {
		g = i
		goto a
	}
	A = W*10 + X
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	Y = 1
	Z = V - Y
	if Z != 0 {
		V = Z
		W = A
		z = z + Y
		goto R
	}
	n = A
	goto O
P:
	if n-1 < 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - n
	goto Q
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	goto f
F:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aE
	goto c
b:
	return 0
y:
	aH = Fn11774(m, b)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aI
	goto z
A:
	q = 0
	goto l
C:
	q = 0
	goto l
r:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aP) <= uint32(j) {
		H = j
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = aQ + j<<4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if aR == 0 {
		H = j
		goto g
	}
	f = ah
	goto d
s:
	ak = aj
S:
	r = ak + ai
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aT != j {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aU == 0 {
		G = r
		goto u
	}
T:
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if al != -1 {
		ak = al
		goto S
	}
	goto t
v:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = an + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(an)+17)))
	if aX == 0 {
		s = ao
		goto h
	}
	I = ao
	goto w
}
func Fn10644(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn11655(m, g)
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
	Fn9443(m, d)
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
	Fn11804(m, o)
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
	Fn10105(m, r, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		g = 25638056
		goto k
	}
a:
	return 0
g:
	Fn10322(m, f, g, l1, l0)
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
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn9486(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, P, b, y, c, Q, R, S, e, T, o, f, U, d, z int32
	var A, V, p, W, X, Y, Z, aa, q, ab, r, ac, B, ad, ae, af int32
	var ag, g, C, ah, D, ai, s, i, t, E, aj, F, u, G, j, k int32
	var ak, H, al, am, I, v, J, w, l, K, an, ao, x, ap, aq, ar int32
	var h, as, at, n, au, av, aw, ax, ay, L, az, aA int32
	var aB int64
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + P
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = R + S
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == T {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+36))
	x = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, K, 2, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ay != 15 {
		L = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = m.G0
	m.G0 = aA + 32
	return az + 28
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= o {
		goto l
	}
	if 0 < o {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(C) {
		goto m
	}
	s = g
n:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t+(E|aj)<<2)))
	if F == -1 {
		goto o
	}
	u = F + t
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if G == i {
		w = u
		goto f
	}
	j = u
	k = G
p:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ak != E {
		goto d
	}
	if k == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H != al {
		goto d
	}
	am = Fn28009(m, k+16, i+16, H)
	a = m.M
	if am == 0 {
		w = j
		goto f
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I == -1 {
		goto q
	}
	v = I + t
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J != i {
		j = v
		k = J
		goto p
	}
	w = v
f:
	l = w
g:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto a
l:
	f = o + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&7296 == 0 {
		goto a
	}
	if z&128 == 0 {
		goto r
	}
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 8 {
		goto t
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&128 != 0 {
		goto u
	}
	Fn10071(m, d, 8405036)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
r:
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	if A == 0 {
		goto w
	}
	p = A
x:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == W {
		goto y
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if X&8 == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = Fn11551(m, Z, p)
	a = m.M
	q = aa
h:
	if q != 0 {
		goto a
	}
	goto s
w:
	V = Fn10033(m)
	a = m.M
	p = V
	goto x
y:
	q = 1
	goto h
z:
	q = 0
	goto h
t:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if B&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	goto a
u:
	Fn10069(m, d)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto v
	}
b:
	return 0
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ah&64 == 0 {
		goto A
	}
B:
	D = Fn11286(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	s = D
	goto n
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = C - 1
	goto B
o:
	l = 0
	goto g
q:
	l = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	goto a
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	h = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, K, 2, e, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if b == h {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	if ax == 0 {
		L = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
C:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if at != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	Fn9486(m, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10766(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11872(m, 8, 8871748, 0)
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
	Fn11804(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	Fn10763(m, l0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = Fn10491(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	return ad
d:
	Fn11872(m, 8, 8871748, 0)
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
	f = Fn9465(m)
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
	Fn11804(m, A)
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
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
g:
	g = Fn9465(m)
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
	e = Fn9465(m)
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
func Fn10789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, P, Q, R, b, S, T, U, V, u, W, X, o, v, w, Y int32
	var Z, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak, x, al, p int32
	var am, an, y, ao, d, ap, aq, z, A, i, ar, B, as, q, r, C int32
	var D, E, j, F, k, G, at, au, av, aw, H, I, ax, ay, g, f int32
	var l, az, J, aA, aB, K, L, N, s, aC, t, aD, aE, e, O, aF int32
	var n, aG int32
	h = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn10051(m, 0, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = U + V
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == W {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if w != 0 {
		goto j
	}
	aa = Fn11584(m, b, v, o+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
k:
	if c == 0 {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ag&12 != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ai&2 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = aj + ak
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = b
f:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 2 {
		d = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto m
	}
	y = p
n:
	if y != 0 {
		d = c
		goto c
	}
	Fn10117(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = c
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&16 == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = 1
	if uint32(H) < uint32(aw&15-H) {
		g = b
		f = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ax != 8 {
		g = I
		f = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)+16))
	g = ay
	f = h
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+44))
	J = l + az + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aA != 1 {
		goto p
	}
	N = J
q:
	s = N << 4
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aC-t) < uint32(s) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = t + s
	e = t
	O = f
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aF
	n = l1 + 28
d:
	aG = m.G0
	m.G0 = aG + 32
	return n
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = T
	goto d
i:
	X = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d = X
	goto c
j:
	Y = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	if ac == 0 {
		goto t
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = af
	goto d
t:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10091(m, b, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto u
m:
	am = *(*int32)(unsafe.Add(a, _consts[47]))
	an = *(*int32)(unsafe.Add(a, uint32(am+p)))
	y = an
	goto n
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aq != 8 {
		goto v
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b == i {
		goto w
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ar&1 != 0 {
		goto x
	}
	E = i
y:
	j = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(j == b)
	if j == b {
		k = F
		goto e
	}
	if j != 0 {
		E = j
		goto y
	}
	k = F
e:
	G = k
z:
	if G != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = at
		f = z
		goto b
	}
v:
	Fn10092(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = av
	goto d
w:
	g = A
	f = z
	goto b
x:
	B = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if B == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = as
	r = B - 1
B:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = base.B2i32(C == b)
	if C == b {
		k = D
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto B
	}
	k = D
	goto e
A:
	G = 0
	goto z
p:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(K) < uint32(l) {
		goto C
	}
	L = l
D:
	N = aB + J - L
	goto q
C:
	L = K
	goto D
r:
	aD = Fn10060(m, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
	O = f | 262144
	goto s
}
func Fn10965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, ab, b, ac, q, ad, ae, F, af, ag, j, k, ah, ai, r int32
	var aj, G, s, t, u, H, I, J, v, K, w, x, L, ak, N, y int32
	var O, l, n, al, P, am, an, Q, z, R, A, g, B, ao, ap, aq int32
	var ar, as, at, au, av, h, S, o, T, p, C, D, aw, i, f, ax int32
	var ay, E, az, d, aA, e, aB, U, aC, aD, aE, V, aF, W, aG, X int32
	var Y, aH, Z, aI int32
	var aJ int64
	aa = 25638224
	c = l1
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = c + 16
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	F = ae - 1
	af = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(af*24) <= uint32(F) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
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
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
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
	an = Fn28009(m, n+16, b+16, P)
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
	av = *(*int32)(unsafe.Add(a, _consts[59]))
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
	f = Fn9465(m)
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
	B = Fn11292(m, aa, b, 25638056)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		aq = *(*int32)(unsafe.Add(a, uint32(q)))
		ar = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn11215(m, X)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto b
t:
	Fn11804(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn11210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, F, G, r, H, I, J, j, K, L, s, t, N, O, P, k int32
	var Q, R, u, S, T, U, l, V, W, f, X, Y, v, b, c, Z int32
	var w, aa, ab, ac, n, x, ad, ae, o, af, ag, p, y, ah, ai, e int32
	var z, A, aj, g, ak, B, al, am, an, q, ao, ap, C, h, D, i int32
	var E, aq int32
	var ar, as, at int64
	d = 25639280
	F = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = F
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
	af = Fn10123(m, c, o, d)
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
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	if B == al {
		goto s
	}
	q = B
t:
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(q))) = at
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ap + 16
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
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	aq = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aq - E) >> 4
	return i
g:
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	if r == H {
		goto u
	}
	j = r
v:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(j))) = ar
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = L + 16
	goto h
u:
	Fn11225(m, d)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[62]))
		j = J
		goto v
	}
a:
	return 0
i:
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	if t == N {
		goto w
	}
	k = t
x:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = Q + 16
	goto j
w:
	Fn11225(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	k = P
	goto x
k:
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	S = *(*int32)(unsafe.Add(a, _consts[63]))
	if u == S {
		goto y
	}
	l = u
z:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l))) = as
	W = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = W + 16
	goto l
y:
	Fn11225(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	l = U
	goto z
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+196)))
	if aa&1 == 0 {
		h = b
		goto d
	}
	ab = Fn11230(m, d, w)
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
	Fn11225(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[62]))
	q = an
	goto t
}
func Fn11315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, f, i, P, Q, p, j, q, r, s, k, c, t, R, u, S int32
	var v, T, U, V, W, w, x, g, X, Y, l, n, Z, h, b, y int32
	var z, aa, A, d, o, B, C, ab, ac, D, E, F, e, ad, G, H int32
	var I, ae, J, K, L, N, af, ag, ah, ai int32
	var aj int64
	O = m.G0
	f = O - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(i+(P|Q)<<2)))
	j = l1 - i
	if p != j {
		goto f
	}
	k = 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(T+(U|V)<<2))) = v
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = x - w
	X = base.I32_div_u_s(j, int32(24))
	if g != X {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if g == 0 {
		b = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = g
	n = Y + x*24 - 40
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z != 0 {
		b = l
		goto c
	}
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h != 0 {
		l = h
		n = n - 24
		goto l
	}
	b = h
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(y) < uint32(b) {
		goto m
	}
	z = b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aa == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[64]))
	if A == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[65]))
	o = 12
	B = A * o
	C = B - o
	ab = base.I32_div_u_s(C, o)
	if ab&1 == 0 {
		goto o
	}
	F = d
p:
	if uint32(C) < 12 {
		goto a
	}
	e = F
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == ad {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if l0 == ae {
		goto t
	}
u:
	N = e + 24
	if N != d+B {
		e = N
		goto q
	}
a:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if af != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
d:
	m.G0 = f + 16
	return
f:
	q = p
w:
	r = q + i
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != j {
		q = s
		goto w
	}
	k = r
	goto g
h:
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
		goto x
	}
	Fn9443(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto i
x:
	Fn28045(m, c)
	a = m.M
	goto b
e:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	goto k
m:
	z = y
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 == ac {
		goto y
	}
z:
	F = d + 12
	goto p
y:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(D) < uint32(b) {
		goto A
	}
	E = b
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	goto z
A:
	E = D
	goto B
r:
	G = e + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(H) < uint32(b) {
		goto C
	}
	I = b
D:
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	goto s
C:
	I = H
	goto D
t:
	J = e + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(K) < uint32(b) {
		goto E
	}
	L = b
F:
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	goto u
E:
	L = K
	goto F
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ah].(func(*base.Module, int32))(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn11388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn11360(m, l1, c+8, l3, c)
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
	v = Fn11360(m, l3, c+24, l1, c+16)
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
func Fn11605(m *base.Module, l0 int32) {
	a := m.M
	var s, P, b, Q, c, R, S, i, T, t, j, k, l, U, u, d int32
	var V, v, w, x, n, o, y, p, z, A, q, W, r, B, C, D int32
	var X, Y, Z, E, aa, F, G, ab, ac, ad, ae, g, af, f, ag, h int32
	var H, ah, I, ai, J, K, e, aj, ak, L, N, al, am, O, an, ao int32
	var ap, aq int32
	s = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(Q)+192))
	if c == s {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(R) {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	if S != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&6 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[67]))
	if T != 0 {
		goto h
	}
	if i&4 != 0 {
		goto i
	}
	F = 8907126
j:
	if i&1 != 0 {
		goto k
	}
	G = F
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11872(m, 2, 8917540, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
m:
	Fn11874(m, 16, 8647528, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae + 1
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if g == 0 {
		goto n
	}
	if l0 == g {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, _consts[67]))
	if h != 0 {
		goto o
	}
	K = s
p:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn10039(m, c, l0, aj, e, e, e, e, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	if L != 0 {
		goto q
	}
r:
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	if N != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = g
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = am - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if O == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao&-1008 != 0 {
		goto a
	}
	Fn11215(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
h:
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	if t != 0 {
		goto u
	}
v:
	d = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == V {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&4 == 0 {
		goto w
	}
	r = v
x:
	if d != 0 {
		goto y
	}
	B = 8817037
z:
	if r&4 != 0 {
		goto A
	}
	C = 8907126
B:
	if r&1 != 0 {
		goto C
	}
	D = C
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if d != 0 {
		goto E
	}
	E = 9357320
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11878(m, 0, 8559494, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
u:
	j = t
G:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto H
	}
I:
	u = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if u != 0 {
		j = u
		goto G
	}
	goto v
H:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U != 1 {
		d = l
		goto f
	}
	if l != 0 {
		d = l
		goto f
	}
	goto I
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != 0 {
		goto J
	}
	x = c
K:
	n = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if n != 0 {
		goto L
	}
M:
	if d == 0 {
		goto N
	}
	p = d
O:
	z = base.B2i32(n == p)
	if z == 0 {
		goto P
	}
Q:
	q = z
g:
	if q != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = W
	goto x
J:
	x = w
	goto K
L:
	o = n
R:
	if d == o {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if y != 0 {
		o = y
		goto R
	}
	goto M
S:
	q = 1
	goto g
N:
	q = 0
	goto g
P:
	A = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if A != 0 {
		p = A
		goto O
	}
	goto Q
y:
	B = 9294284
	goto z
A:
	C = 8789122
	goto B
C:
	D = 8970458
	goto D
E:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = Z + 16
	goto F
b:
	return
i:
	F = 8789122
	goto j
k:
	G = 8970458
	goto l
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 0
	Fn10039(m, c, l0, af, f, f, f, f, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto e
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ah == 1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	if ai == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = I
d:
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = J
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[68])) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = 25638744
	goto r
s:
	Fn9979(m, N, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto e
t:
	Fn11600(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11651(m *base.Module, l0 int32) {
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
	s = Fn11261(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn11307(m, s, 0, l0)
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
	Fn11645(m, 7)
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
	Y = Fn11261(m)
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
	v = *(*int32)(unsafe.Add(a, _consts[69]))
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
	D = Fn11543(m, c)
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
	Fn11215(m, d)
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
	k = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn11307(m, k, 0, l0)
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
	b = Fn11596(m, l0, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto n
	}
	Fn11805(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	return
m:
	Fn11600(m, d)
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
	if N != 23223184 {
		g = f
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	g = int32(uint32(O&32) >> 5)
g:
	P = Fn11351(m, b, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11805(m, l0)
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
	Fn11322(m, b)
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
	Fn9486(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11864(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[67])) = q
	G = 25638312
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b + 368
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
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = d
	Fn10019(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25638312
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b + 192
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
	*(*int32)(unsafe.Add(a, _consts[27])) = b + 16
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
	*(*int32)(unsafe.Add(a, _consts[27])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i
	Fn11324(m, 25638472)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[70]))
	if Y != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f
	Fn9442(m, 25639532)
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
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(I)
	e = *(*int32)(unsafe.Add(a, _consts[72]))
	if e != 0 {
		goto u
	}
v:
	Fn11759(m, 25642756)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11759(m, 25642792)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11744(m, 25642772, 8524, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11743(m, 25642772)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(R)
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
	Fn9443(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	goto v
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = k
	Fn11408(m)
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
	Fn9841(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[76])) = Z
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
	Fn12165(m, n, C)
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
func Fn12348(m *base.Module, l0 int32) {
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
	au = Fn12398(m, l0)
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
	x = Fn12398(m, l0)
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
	N = Fn12316(m, l0)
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
	Fn12401(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12316(m, l0)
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
	Fn12396(m, l0, 33, 0)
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
	K = Fn12398(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	Fn12396(m, l0, 75, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
e:
	Fn12401(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	Fn12409(m, l0, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	Fn12401(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = Fn12350(m, l0)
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
	Fn12396(m, l0, 34, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	m.T0[an].(func(*base.Module, int32))(m, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
p:
	Fn12401(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = Fn12350(m, l0)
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
	Fn12396(m, l0, 34, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[38]))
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
func Fn12491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12481(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[77]))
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
	A = Fn12689(m, l2)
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
	C = *(*int32)(unsafe.Add(a, _consts[77]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	q = Fn12689(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if q == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[78]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[79]))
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
	s = Fn12621(m, i, l0, b)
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
	L = Fn12616(m, b, l3)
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
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	if P == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	if Q == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[79]))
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
	y = Fn12225(m, p, l2, -1)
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
	Fn12477(m, c)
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
func Fn12966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12931(m, l0, 13, V, W, 0)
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
	Fn12931(m, l0, 19, D, E, E)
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
	Fn12931(m, l0, 19, af, B, B)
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
	Fn12931(m, l0, 17, ac, ad, 0)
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
	Fn12931(m, l0, 15, Z, x, x)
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
	O = Fn12966(m, l0, u, l2)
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
	H = Fn12966(m, l0, t, l2)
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
	Fn12948(m, l0, 0)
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
func Fn13699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	l = Fn15810(m, l7, 2, 8989007, 1125)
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
	e = Fn15810(m, 1, 2, 8989007, 1127)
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
	f = Fn15810(m, 1, 4, 8989007, 1129)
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if J == j {
		c = g
		k = b + 23323712
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if K == j {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if L == j {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if N == j {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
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
	Fn15908(m, l, 8989007, 1163)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15908(m, h, 8989007, 1164)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15908(m, i, 8989007, 1165)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8989007, 1122, 8521917)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 20, 271, t, t)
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
	Fn15908(m, Q, 8989007, 1144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15908(m, S, 8989007, 1145)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn15908(m, U, 8989007, 1146)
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
	k = b + 23323744
	goto c
j:
	c = g + 3
	k = b + 23323736
	goto c
i:
	c = g + 2
	k = b + 23323728
	goto c
h:
	c = g + 1
	k = b + 23323720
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
func Fn13701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, l, E, F, G, d, n, o, H, p, e, I, J, K, L int32
	var q, r, s, f, N, O, P, t, g, u, b, Q, R, S, T, U int32
	var V, h, v, w, W, x, i, X, Y, Z, aa, y, z, A, j, ab int32
	var ac, ad, B, k, c int32
	if l1 <= 0 {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	if l2 != 0 {
		goto f
	}
d:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8989007, 1701, 8994614)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 20, 414, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if G != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d+n<<2)))
	if o != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
b:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = u
	b = Fn15905(m, l1+1, 8989007, 1710)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		c = u
		goto c
	}
	if l1 != 0 {
		goto h
	}
i:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(R)
	S = Fn14712(m, b, 58, 1, 9146, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15908(m, b, 8989007, 1720)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if V != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	w = *(*int32)(unsafe.Add(a, uint32(h+v<<2)))
	if w != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
e:
	c = S
c:
	return c
a:
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if 0 < H {
		goto k
	}
l:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = q
	r = n + 1
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(s) <= uint32(r) {
		goto m
	}
	t = d
	g = r
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = 0
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = p + e
	I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J+(K-o)<<(uint(e)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(I+p<<(uint(e)%32)))) = uint16(L)
	goto l
m:
	f = Fn15813(m, d, s+32, 4, 8989007, 1647)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		c = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = O + 32
	P = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	t = f
	g = P + 1
	goto n
h:
	base.MemoryCopy(m, b, l0, l1)
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if 0 < W {
		goto o
	}
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = y
	z = v + 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(A) <= uint32(z) {
		goto q
	}
	B = h
	k = z
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B+k<<2))) = 0
	goto e
o:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = x + i
	X = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y+(Z-w)<<(uint(i)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(X+x<<(uint(i)%32)))) = uint16(aa)
	goto p
q:
	j = Fn15813(m, h, A+32, 4, 8989007, 1647)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j == 0 {
		c = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ac + 32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	B = j
	k = ad + 1
	goto r
}
func Fn14053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, z, c, d, n, A, B, e, C, o, D, E, F, G, H, f int32
	var I, p, J, K, L, N, q, O, P, Q, g, r, R, S, s, T int32
	var t, U, V, u, W, X, Y, Z, h, aa, ab, ac, ad, ae, af, i int32
	var ag, j, v, ah, ai, w, x, aj, ak, al, am, an, ao, k, ap, b int32
	var aq, ar, y int32
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if l2 == l {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o == 0 {
		goto d
	}
	D = Fn17076(m, o, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
f:
	r = 0
	if g <= r {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(t)+116))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+40)))
	if V&8 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 772 {
		goto c
	}
	if u == 65536 {
		goto c
	}
	W = Fn15938(m, l1, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1357, 8721001)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = h
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, aq, 8988631, 1386)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = b
h:
	m.G0 = c + 16
	return y
i:
	P = Fn17068(m, n, c+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if F != 0 {
		goto j
	}
	p = 0
	J = Fn15952(m, l1, p, p, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		y = 1
		goto h
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1340, 8721001)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	Fn13998(m, l0, 80, 786691, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = 0
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if n != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1325, 8721001)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = e
		goto b
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1335, 8721001)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = f
	goto b
g:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1347, 8721001)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 80, 786691, s, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = r
	goto b
c:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = Fn15952(m, l1, ab, g, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+116))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+40)))
	if ai&8 != 0 {
		b = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < 772 {
		b = j
		goto b
	}
	if w == 65536 {
		b = j
		goto b
	}
	x = 0
	aj = Fn13852(m, l0, l1, 65536, d, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		b = x
		goto b
	}
	al = Fn15939(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		b = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1379, 8721001)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = k
	goto b
k:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1363, 8721001)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = i
	goto b
}
func Fn14054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, H, I, p, J, g, q, h, n, K, L, r, s, b, t int32
	var N, u, O, P, c, Q, R, S, v, T, U, V, W, X, Y, w int32
	var Z, aa, ab, ac, d, x, ad, ae, af, ag, y, ah, ai, o, e, i int32
	var aj, ak, al, j, am, an, z, ao, ap, aq, A, ar, B, as, at, f int32
	var au, C, k, av, aw, ax, l, D, ay, az, aA, aB, aC, aD, aE, E int32
	var aF int32
	_ = aa
	F = Fn15938(m, l1, 3)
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
	t = Fn13738(m, l0, b, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t == 1 {
		goto j
	}
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1087, 8676366)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 80, t, A, A)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return 0
	}
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1395, 8676298)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 786691, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
g:
	return 0
b:
	aB = Fn15939(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1404, 8676298)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
h:
	Fn16992(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
j:
	B = 0
	as = Fn14055(m, l0, l1, g, B)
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
	ay = Fn14055(m, l0, l1, l, D)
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
	c = Fn16990(m, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	U = Fn16993(m, c, u, g, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	aa = Fn16978(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15013(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	x = Fn13738(m, l0, d, 0)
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
	am = Fn14055(m, l0, l1, j, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto u
	}
	Fn16992(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
o:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1040, 8676366)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	Fn13998(m, l0, 80, 524299, v, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
p:
	Fn16992(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1046, 8676366)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 80, 524299, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
q:
	Fn16992(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1069, 8676366)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, x, y, y)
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
func Fn14095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8977032, 160, 8768707)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 13, 222, q, q)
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
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8977032, 193, 8768707)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 13, 221, af, af)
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
func Fn14143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn14182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	e = Fn14142(m, b, b+4, b+12, b+8, l6)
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
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1219, 8686551)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 13, 155, j, j)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1196, 8686551)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 224, g, g)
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
	t = Fn14142(m, b, b+4, b+12, b+8, l6)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1226, 8686551)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 13, 102, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
m:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1236, 8686551)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 13, 168, n, n)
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
func Fn14753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14384(m, l4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = Fn14386(m, l4)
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
	bI = Fn14412(m, i, v)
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
	b7 = Fn14752(m, l0, i, l3)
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
	bC = Fn14754(m, l0, l1, l3, l4)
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
func Fn14932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn14875(m, l0, l1)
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
	k = Fn14379(m, W)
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
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8982627, 511, 8543108)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 16, 106, v, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = 0
	goto e
d:
	Fn14384(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = Fn14386(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = Fn14386(m, b)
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
	aJ = Fn14459(m, f, e, aI, b)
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
	aV = Fn14458(m, h, f, e, aU, b)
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
	Fn14383(m, w)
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
	aw = Fn14411(m, l3, av)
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
	at = Fn14411(m, l2, as)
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
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8982627, 561, 8543108)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 16, 524291, D, D)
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
func Fn15045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, b, V, W, v, X, Y, Z, w, aa, ab, ac, ad, ae, j, af int32
	var ag, x, y, k, c, f, ah, ai, aj, d, ak, l, al, am, an, ao int32
	var ap, z, aq, ar, as, n, o, p, A, B, C, q, D, r, g, E int32
	var at, F, s, h, au, av, aw, i, ax, ay, az, aA, aB, G, H, aC int32
	var I, t, aD, J, K, L, N, O, aE, aF, P, aG, Q, aH, R, aI int32
	var aJ, u, aK, aL, aM, S, aN, e, aO, T int32
	_ = ad
	U = m.G0
	b = U - 144
	m.G0 = b
	if l0|l1 == 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = Fn16143(m, b+80, 50, ac, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	j = Fn15101(m, l4, b+80, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8988309, 291, 8884322)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 54, 106, S, S)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -1
c:
	Fn15079(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = e
l:
	m.G0 = b + 144
	return T
h:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8988309, 278, 8884322)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 54, 524550, v, v)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		T = -1
		goto l
	}
a:
	return 0
i:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	goto e
j:
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+83)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	goto e
k:
	if l3 == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = ag
n:
	if 0 < x {
		goto o
	}
p:
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8988309, 322, 8884322)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 54, 104, u, u)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = u
	goto c
m:
	x = -1
	goto n
o:
	if l0 != 0 {
		goto q
	}
	y = l1 + 8
r:
	if l0 != 0 {
		goto s
	}
	k = l1 + 4
t:
	c = 0
u:
	f = 0
	if l3 == f {
		d = f
		goto d
	}
	if c < 0 {
		d = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah <= c {
		d = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+c<<2)))
	d = aj
d:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn17028(m, d, j, b+16, b+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto v
	}
w:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8988309, 301, 8884322)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 54, 103, z, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = -1
	goto c
q:
	y = l0 + 4
	goto r
s:
	k = l0
	goto t
x:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = as
	p = b + 16
	A = l
y:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B == C {
		goto z
	}
	r = B - C
f:
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g != 0 {
		goto A
	}
B:
	O = 0
	if base.B2i32(c == O) != base.B2i32(l2 != O) {
		goto C
	}
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8988309, 315, 8884322)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 54, 105, P, P)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = -1
	goto c
v:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == an {
		goto x
	}
	goto w
b:
	Q = c + 1
	if l3 == 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = aH
E:
	if Q < R {
		c = Q
		goto u
	}
	goto p
z:
	q = 1
	D = A - q
	if D != 0 {
		o = o + q
		p = p + q
		A = D
		goto y
	}
	r = n
	goto f
A:
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at
G:
	if F != 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 0
	if s == h {
		i = h
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if au <= h {
		i = h
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+0)))
	i = aw
g:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax != 4 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aA = Fn16890(m, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = d + 4
	aC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = 256
	t = aC & I
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if t != aD&I {
		goto H
	}
	K = Fn14155(m, G, H)
	a = m.M
	if t != 0 {
		goto I
	}
	L = K
J:
	N = L
K:
	if N != 0 {
		goto b
	}
	goto B
F:
	F = -1
	goto G
H:
	if t != 0 {
		goto L
	}
	J = 1
M:
	N = J
	goto K
L:
	J = -1
	goto M
I:
	L = 0 - K
	goto J
C:
	e = c + 1
	goto c
D:
	R = -1
	goto E
}
func Fn15122(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn14690(m, l1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8985379, 33, 8474755)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 6, 165, B, B)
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
	J = Fn28015(m, s, 8852666)
	a = m.M
	if J == 0 {
		goto l
	}
	an = Fn28015(m, s, 8549133)
	a = m.M
	if an != 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = Fn15150(m, ao, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8985379, 57, 8474755)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 6, 209, q, q)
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
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8985379, 61, 8474755)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	Fn15028(m, 6, 169, 8560408, d)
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
	K = Fn16861(m, c, d+12)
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
	j = 8522943
q:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = Fn16291(m, f)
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
	l = Fn16321(m, f, j, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		goto t
	}
	U = Fn15151(m, f, l, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		p = t
		goto g
	}
	Fn16323(m, l)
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
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8985379, 51, 8474755)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 6, 209, x, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
p:
	j = 8537984
	goto q
v:
	n = Fn16321(m, f, j, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	o = Fn16324(m, n, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn16323(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o == 0 {
		goto x
	}
	ah = Fn15151(m, f, o, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		p = 1
		goto g
	}
	Fn16323(m, o)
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
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8984522, 517, 8458988)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 210, u, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	goto e
w:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8984522, 543, 8844323)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 6, 210, v, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	goto e
x:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8984522, 549, 8844323)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 524303, w, w)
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
func Fn15429(m *base.Module, l0 int32, l1 int32) {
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
	Fn15411(m, y, b)
	a = m.M
	z = b + aJ
	A = b - -64
	Fn15411(m, z, A)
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
	Fn15411(m, c, b+320)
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
	Fn15411(m, B, b+128)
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
	Fn15409(m, b+448, aK, aL)
	a = m.M
	aM = b + 320
	U = b + 576
	Fn15409(m, aL, aM, U)
	a = m.M
	Fn15409(m, aM, U, aK)
	a = m.M
	Fn15911(m, U, 64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	N = b + 576
	O = b + 320
	Fn15411(m, N, O)
	a = m.M
	V = b + 512
	dI = Fn15419(m, V, N)
	a = m.M
	Fn15411(m, N, V)
	a = m.M
	Fn15409(m, V, N, O)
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
	Fn15409(m, b+256, x, O)
	a = m.M
	Fn15409(m, x, b+384, O)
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
	Fn15413(m, v+16)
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
	Fn28053(m, v, dZ, 0, K)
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
	Fn15413(m, w)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(w)))
	m.G0 = w - aO
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ck = base.I32_wrap_i64(0-ea&1)&128 | cj
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ck)
	Fn15911(m, b+448, 64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15911(m, b+384, 64)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15911(m, b+320, 64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15911(m, b+256, 64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15911(m, b, 256)
	a = m.M
	cp = m.ExcPending
	if cp == 0 {
		m.G0 = b + 640
		return
	}
a:
	return
}
func Fn16081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, H, I, j, d, J, K, L, x, N, b, O, P, Q, R, y int32
	var q, S, T, U, V, z, r, W, X, Y, A, Z, k, aa, ab, ac int32
	var ad, ae, af, B, ag, ah, e, ai, aj, ak, C, al, f, c, s, l int32
	var am, an, ao, g, ap, aq, ar, as, at, D, i, n, au, E, av, t int32
	var h, u, o, aw, ax, ay, p, az, aA, aB, F, G, v, aC int32
	_, _ = ai, az
	w = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < w {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = Fn15829(m, j, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	b = Fn15905(m, 20, 8986368, 2148)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
	G = w
l:
	v = G
f:
	aC = m.G0
	m.G0 = aC + 32
	return v
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 15, 786691, x, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q == 1) == 0 {
		goto m
	}
	y = 0
	q = Fn16291(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	z = 0
	r = Fn16325(m, j, V, z, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r == 0 {
		goto o
	}
	k = Fn15905(m, r, 8984522, 600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if k != 0 {
		goto p
	}
q:
	e = 0
b:
	if e != 0 {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	f = al
u:
	if f <= 0 {
		i = y
		goto c
	}
	c = y
v:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = 0
	if s == l {
		g = l
		goto d
	}
	if c < 0 {
		g = l
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if am <= c {
		g = l
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+c<<2)))
	g = ao
d:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq == 1) == 0 {
		i = c
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ar&2 != 0 {
		goto w
	}
g:
	D = c + 1
	if f != D {
		c = D
		goto v
	}
	n = f
x:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = Fn16524(m, au, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n != f {
		t = n
		goto h
	}
	if 0 < E {
		F = E
		goto y
	}
	t = n
h:
	h = t
z:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 0
	if u == o {
		p = o
		goto e
	}
	if h < 0 {
		p = o
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw <= h {
		p = o
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+h<<2)))
	p = ay
e:
	az = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, p, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < h {
		h = h - 1
		goto z
	}
	Fn15908(m, b, 8986368, 2199)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 0
y:
	G = F
	goto l
m:
	Fn15908(m, b, 8986368, 2158)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	goto f
n:
	T = Fn15919(m, 9357320, 8984522, 592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto b
o:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8984522, 596, 8581407)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 6, 786691, A, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	goto b
p:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = Fn16325(m, j, ab, k, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		e = k
		goto b
	}
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8984522, 604, 8581407)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 6, 786691, B, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15908(m, k, 8984522, 605)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
r:
	ai = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15908(m, e, 8986368, 2165)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
c:
	if i != f {
		t = i
		goto h
	}
	n = i
	goto x
t:
	f = -1
	goto u
w:
	as = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		i = c
		goto c
	}
	goto g
	goto g
}
func Fn16307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, aF, q, aG, aH, aI, aJ, aK, ad, ae, aL, aM, r, s, aN, A int32
	var af, ag, B, t, aO, c, aP, aQ, aR, h, aS, ah, aT, N, O, aU int32
	var aV, ai, aW, aj, u, P, C, aX, aY, aZ, i, Q, a0, ak, al, a1 int32
	var am, an, v, k, a2, ao, a3, ap, w, e, D, E, R, F, a4, a5 int32
	var a6, f, a7, aq, G, H, ar, as, I, S, T, g, b, x, J, at int32
	var a8, au, av, a9, ba, aw, bb, bc, bd, be, bf, bg, K, ax, ay, U int32
	var V, W, d, X, bh, Y, Z, L, y, z, az, aA, bi, aB, j, l int32
	var bj, bk, bl, bm, bn, aC, bo, n, o, bp, aD int32
	var aa, bq, aE, ab, ac, br, bs int64
	_ = bh
	p = 0
	if l3 != 0 {
		goto t
	}
	q = p
u:
	if l0 == 0 {
		goto v
	}
	if l1 <= 0 {
		goto w
	}
	if l4 == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = Fn15828(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto y
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad == 0 {
		goto A
	}
	ae = ad + l1&3<<4
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(aM == 1) == 0 {
		goto B
	}
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	aa = base.I64_extend_i32_u(l1)
	s = 0
	if r == s {
		c = s
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aN == 0 {
		c = s
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if uint64(bq) < uint64(aa) {
		c = s
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if A == 0 {
		t = A
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af < 2 {
		t = A
		goto g
	}
	aE = base.I64_extend_i32_u(af)
	ag = A
	ab = aE
	ac = aE<<2 - 4
C:
	B = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_wrap_i64(int64(uint64(aa)>>(uint(ac)%64)))&15<<2)))
	if B == 0 {
		t = B
		goto g
	}
	if 2 < uint64(ab) {
		ag = B
		ab = ab - 1
		ac = ac - 4
		goto C
	}
	t = B
g:
	if t == 0 {
		c = s
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(aa)&15<<2)))
	c = aO
c:
	if c == 0 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	h = 0
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn15829(m, aS, 14)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ah == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(ah)))
	if N == 0 {
		goto n
	}
	if h == 0 {
		goto G
	}
	O = Fn16324(m, h, N)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn16323(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if O != 0 {
		v = O
		k = O
		goto h
	}
o:
	an = 0
	n = an
	o = an
b:
	Fn16323(m, o)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aD = n
H:
	return aD
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = aF
	goto u
v:
	return 0
w:
	return 0
x:
	return 0
a:
	return 0
y:
	aJ = Fn15883(m, 64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		aD = p
		goto H
	}
	goto z
A:
	return 0
B:
	return 0
D:
	return 0
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = Fn16321(m, aP, l2, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = aQ
	goto F
I:
	n = 0
	o = k
	goto b
d:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn
	aC = 1
	if l3 == 0 {
		n = aC
		o = l
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bo
	n = aC
	o = l
	goto b
h:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao == 0 {
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = a3
L:
	if ap <= 0 {
		goto M
	}
	w = 0
	e = -1
	D = p
	E = p
N:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	if R == F {
		f = F
		goto i
	}
	if w < 0 {
		f = F
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a4 <= w {
		f = F
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+w<<2)))
	f = a6
i:
	if f == 0 {
		L = e
		y = D
		z = E
		goto j
	}
	if q != 0 {
		goto O
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H <= G {
		goto Q
	}
	ar = G
	as = G
	I = G
R:
	S = aq + 8 + I*24
	T = ar
	g = as
S:
	b = v + T*24
	x = T
T:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if J == 2 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a8 <= I {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if av < au {
		U = x
		V = g
		goto q
	}
	if au != av {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if a9 == ba {
		goto V
	}
	aw = 1
W:
	if aw == J {
		goto X
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if bb&1 != 0 {
		ay = g
		goto r
	}
	d = -1
e:
	if e < d {
		goto Y
	}
	X = e
Z:
	bh = base.B2i32(d <= e)
	if d <= e {
		goto aa
	}
	Y = f
ab:
	if d <= e {
		goto ac
	}
	Z = 1
ad:
	if d <= e {
		goto ae
	}
	if a2&1 == 0 {
		j = f
		l = k
		goto d
	}
	L = X
	y = Y
	z = Z
j:
	az = w + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA == 0 {
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bi
ag:
	if az < aB {
		w = az
		e = L
		D = y
		E = z
		goto N
	}
	if z == 0 {
		goto I
	}
	j = y
	l = k
	goto d
n:
	if h != 0 {
		v = h
		k = h
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aW
ai:
	if aj <= 0 {
		goto o
	}
	u = 0
aj:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = 0
	if P == C {
		i = C
		goto k
	}
	if u < 0 {
		i = C
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if aX <= u {
		i = C
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+u<<2)))
	i = aZ
k:
	if i != 0 {
		goto ak
	}
al:
	ak = u + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al == 0 {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a1
an:
	if ak < am {
		u = ak
		goto aj
	}
	goto o
G:
	v = N
	k = p
	goto h
ah:
	aj = -1
	goto ai
ak:
	Q = 0
	if q == Q {
		j = i
		l = Q
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == q {
		j = i
		l = Q
		goto d
	}
	goto al
am:
	am = -1
	goto an
K:
	ap = -1
	goto L
M:
	n = 0
	o = k
	goto b
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 != q {
		L = e
		y = D
		z = E
		goto j
	}
	goto P
Q:
	d = 0
	goto e
ao:
	d = W
	goto e
l:
	goto ao
q:
	if U < H {
		ar = U
		as = V
		I = I + 1
		goto R
	}
	W = V
	goto l
ap:
	U = x + 1
	V = ay
	goto q
U:
	at = x + 1
	if at < H {
		b = b + 24
		x = at
		goto T
	}
	W = g
	goto l
r:
	goto ap
p:
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	switch bc {
	case 0:
		goto aq
	default:
	case 2:
		goto ar
	}
s:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if bg&1 != 0 {
		K = g
		goto m
	}
	d = -1
	goto e
V:
	br = *(*int64)(unsafe.Add(a, uint32(b+24)))
	bs = *(*int64)(unsafe.Add(a, uint32(S)+16))
	aw = base.B2i32(br != bs)
	goto W
X:
	ay = g + 1
	goto r
m:
	ax = x + 1
	if ax < H {
		T = ax
		g = K
		goto S
	}
	W = K
	goto l
f:
	K = g + 1
	goto m
aq:
	switch J {
	case 0:
		goto as
	case 1:
		goto at
	default:
		goto f
	}
ar:
	if J == 1 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if bd&1 != 0 {
		K = g
		goto m
	}
	d = -1
	goto e
as:
	bf = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bf != 2 {
		goto s
	}
	goto f
at:
	be = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if be != 2 {
		goto f
	}
	goto s
Y:
	X = d
	goto Z
aa:
	Y = D
	goto ab
ac:
	Z = E
	goto ad
ae:
	L = X
	y = Y
	z = Z
	goto j
af:
	aB = -1
	goto ag
J:
	n = 0
	o = l
	goto b
}
func Fn17317(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn15996(m, c, l0+32, F)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto g
	}
e:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8976204, 168, 8530311)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 104, v, v)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8965669, u, 8613311)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn15028(m, 57, 252, 8909657, s)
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
	J = Fn28015(m, 8686215, b+1)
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
	aa = Fn15981(m, h, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8976204, 174, 8530311)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 104, w, w)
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
	ag = Fn15981(m, g, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = G
		goto b
	}
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8976204, 179, 8530311)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 104, x, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = x
	goto b
}
func Fn17966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, t, u, v, w, x, y, z, A, B, C, D, E, i, c, b int32
	var F, G, g, H, d, j, e, k, l, I, n, J, o, K, p, q int32
	var r, s, f, L, N, O, P, Q, R, S, T, U int32
	h = 0
	if l2 == h {
		c = h
		goto a
	}
	t = Fn28015(m, 8557369, l2)
	a = m.M
	if t == 0 {
		c = 23648304
		goto a
	}
	u = Fn28015(m, 8557323, l2)
	a = m.M
	if u == 0 {
		c = 23648360
		goto a
	}
	v = Fn28015(m, 8772594, l2)
	a = m.M
	if v == 0 {
		c = 23648416
		goto a
	}
	w = Fn28015(m, 8772548, l2)
	a = m.M
	if w == 0 {
		c = 23648472
		goto a
	}
	x = Fn28015(m, 8557588, l2)
	a = m.M
	if x == 0 {
		c = 23648528
		goto a
	}
	y = Fn28015(m, 8557542, l2)
	a = m.M
	if y == 0 {
		c = 23648584
		goto a
	}
	z = Fn28015(m, 8772860, l2)
	a = m.M
	if z == 0 {
		c = 23648640
		goto a
	}
	A = Fn28015(m, 8772814, l2)
	a = m.M
	if A == 0 {
		c = 23648696
		goto a
	}
	B = Fn28015(m, 8557476, l2)
	a = m.M
	if B == 0 {
		c = 23648752
		goto a
	}
	C = Fn28015(m, 8557430, l2)
	a = m.M
	if C == 0 {
		c = 23648808
		goto a
	}
	D = Fn28015(m, 8772716, l2)
	a = m.M
	if D == 0 {
		c = 23648864
		goto a
	}
	E = Fn28015(m, 8772670, l2)
	a = m.M
	if E != 0 {
		goto f
	}
	i = 23648920
g:
	c = i
a:
	if c == 0 {
		goto d
	}
	b = Fn15906(m, 168, 8974506, 102)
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
	g = Fn15919(m, l1, 8974506, 107)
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
	Fn15908(m, f, 8974506, 25)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15079(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15079(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn15565(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	Fn15911(m, b, 64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn15908(m, b, 8974506, 130)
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
	k = 9173235
j:
	l = Fn15101(m, l0, k, d)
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
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = base.B2i32(e == p)*44 + 23649040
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
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s*36 + 23649136
	return b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = G
	goto e
i:
	k = 9173049
	goto j
k:
	if j != 1 {
		goto q
	}
r:
	o = Fn15563(m, l0, 9130039, d)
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
	n = Fn15101(m, l0, 9194930, d)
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
func Fn19111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, p, q, r, f, s, g, h, t, u, v, i, w, x, j int32
	var d, k, b, y, l, e, z int32
	var A, B, C, D, E, F, G, H, n, I, J, K, L, N, O, P int64
	c = l2
	o = Fn19112(m, l0, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
e:
	return 0
b:
	x = m.G0
	j = 128
	d = x - j
	m.G0 = d
	k = 0
	base.MemoryFill(m, l0 - -64, k, int32(168))
	A = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	B = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = B
	C = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = C
	D = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	b = l0 + 232
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = y
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n ^ 7640891576956012808
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I ^ -4942790177534073029
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J ^ 4354685564936845355
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K ^ -6534734903238641935
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L ^ 5840696475078001361
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = N ^ -7276294671716946913
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = O ^ 2270897969802886507
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = P ^ 6620516959819538809
	base.MemoryFill(m, d, k, j)
	l = int32(uint32(base.I32_wrap_i64(n))>>8) & 255
	if l != 0 {
		goto f
	}
g:
	e = 128
	base.MemoryCopy(m, l0+96, d, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = e
	Fn15911(m, d, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = d + 128
		return 1
	}
a:
	return 0
d:
	if l1 != 0 {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+233)))
	if t != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8982669, 119, 8474817)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 114, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
h:
	if uint32(c-65) <= 4294967231 {
		goto i
	}
	g = l0 + 296
	if c != 0 {
		goto j
	}
k:
	if 63 < uint32(c) {
		goto c
	}
	h = 64 - c
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, c+g, int32(0), h)
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+232)+1)) = uint8(c)
	goto b
i:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8982669, 96, 8405566)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 105, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
j:
	base.MemoryCopy(m, g, l1, c)
	goto k
f:
	base.MemoryCopy(m, d, l0+296, l)
	goto g
}
func Fn19194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19223(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	Fn15027(m, 8966553, r, 8611577)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	t = 0
	goto c
i:
	R = Fn28015(m, 8652136, o+1)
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
	B = Fn28015(m, 8608071, o+1)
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
	G = Fn28015(m, 8825515, o+4)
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
	F = Fn28015(m, 8549724, o+4)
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
	Q = Fn28015(m, 8716078, o+8)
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
	P = Fn28015(m, 8501345, o+8)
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
func Fn20346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, aS, j, P, aT, q, Q, R, S, f, B, T, C, U, V, l int32
	var W, r, X, D, Y, Z, E, s, aa, ab, ac, ad, ae, af, aU, ag int32
	var g, ah, n, t, b, k, u, v, d, w, ai, aj, ak, h, F, al int32
	var G, am, an, o, ao, x, ap, H, aq, ar, I, y, as, at, au, av int32
	var aw, ax, aV, ay, i, az, e, z, aW, aX, aA, c, aB, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, J, a8, aC, a9, ba, bb, aD, aE, aF int32
	var aG, bc, K, bd, be, aH, aI, bf, L, N, p, bg, aJ, O, bh, bi int32
	var bj int32
	var aK, aL, bk, bl, bm, bn, bo, bp, bq, aM, br, aN, bs, bt, aO, bu int64
	var bv, aP, bw, aQ, aR int64
	A = 0
	aS = m.G0
	j = aS - 16
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(l2)+22)) = uint8(A)
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if A <= q {
		goto h
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	R = Q & 255
	if 0 <= Q {
		goto i
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= S {
		goto j
	}
	f = j + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	T = base.I32_extend8_s(B)
	if 0 <= T {
		goto k
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 0 <= C {
		goto l
	}
	U = C & 255
	V = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	l = (V&127 | B<<14) & 2080895
	if 0 <= V {
		goto m
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	r = (W&127 | U<<14) & 2080895
	if 0 <= W {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	D = X | l<<14
	Y = base.I32_extend8_s(X)
	if 0 <= Y {
		goto o
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	E = Z&255 | r<<14
	s = r | l<<7
	if 0 <= Z {
		goto p
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	ab = aa&255 | D<<14
	if 0 <= aa {
		goto q
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	ae = ad&255 | E<<14
	af = ab & 2080895
	if 0 <= ad {
		goto r
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ag = 15
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ae<<8&532709120|(aU|af<<(uint(ag)%32))) | base.I64_extend_i32_u(int32(uint32(Y)>>3)&ag|s<<4)<<32
	g = 9
b:
	aK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if 4294967296 <= uint64(aK) {
		goto s
	}
	ah = base.I32_wrap_i64(aK)
t:
	n = ah
	t = g
d:
	b = aT
	k = n
	u = t
	v = A
u:
	if uint32(n) <= uint32(u) {
		N = k
		p = v
		goto g
	}
	if uint32(l0) < uint32(k) {
		N = k
		p = v
		goto g
	}
	d = l1 + u
	w = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= w {
		goto v
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	aj = ai & 255
	if 0 <= ai {
		goto w
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= ak {
		goto x
	}
	h = j + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	al = base.I32_extend8_s(F)
	if 0 <= al {
		goto y
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 0 <= G {
		goto z
	}
	am = G & 255
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	o = (an&127 | F<<14) & 2080895
	if 0 <= an {
		goto A
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	x = (ao&127 | am<<14) & 2080895
	if 0 <= ao {
		goto B
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ap | o<<14
	aq = base.I32_extend8_s(ap)
	if 0 <= aq {
		goto C
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	I = ar&255 | x<<14
	y = x | o<<7
	if 0 <= ar {
		goto D
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	at = as&255 | H<<14
	if 0 <= as {
		goto E
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aw = av&255 | I<<14
	ax = at & 2080895
	if 0 <= av {
		goto F
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ay = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aw<<8&532709120|(aV|ax<<(uint(ay)%32))) | base.I64_extend_i32_u(int32(uint32(aq)>>3)&ay|y<<4)<<32
	i = 9
c:
	aL = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if 4294967296 <= uint64(aL) {
		goto G
	}
	az = base.I32_wrap_i64(aL)
H:
	e = az
	z = i
e:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aX
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aA
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aA
	c = l1 + k
	switch e {
	case 0, 11:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6, 7:
		goto O
	case 8, 9:
		goto P
	case 10:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(e-12) >> (uint(K) % 32))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e&K<<(uint(K)%32))+uint32(_consts[97]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bd)
a:
	if 128 <= uint32(e) {
		goto R
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))))
	aH = be
S:
	aI = k + aH
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	L = v + 1
	if uint32(L&65535) < uint32(bf) {
		b = b + 40
		k = aI
		u = z + u
		v = L
		goto u
	}
	N = aI
	p = L
g:
	if p&65535 == 0 {
		goto f
	}
	if uint32(N) <= uint32(l0) {
		goto f
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if uint32(p&65535) < uint32(bg) {
		goto T
	}
	aJ = 0
U:
	O = b + aJ
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	if bh&144 != 0 {
		goto V
	}
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(O+16))) = uint16(bj)
f:
	*(*uint16)(unsafe.Add(a, uint32(l2)+20)) = uint16(p)
	m.G0 = j + 16
	return
h:
	n = q
	t = 1
	goto d
i:
	n = q&127<<7 | R
	t = 2
	goto d
j:
	n = R<<7&16256 | q&127<<14 | S
	t = 3
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(B)
	g = 1
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(C)&255 | base.I64_extend_i32_u(T)&127<<7
	g = 2
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | U<<7&16256)
	g = 3
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(r | l<<7)
	g = 4
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(D|r<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	g = 5
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(E|D<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	g = 6
	goto b
q:
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ab&-266354561|E<<(uint(ac)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
	g = ac
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ae&-266354561|af<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
	g = 8
	goto b
s:
	ah = -1
	goto t
v:
	e = w
	z = 1
	goto e
w:
	e = w&127<<7 | aj
	z = 2
	goto e
x:
	e = aj<<7&16256 | w&127<<14 | ak
	z = 3
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(F)
	i = 1
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(G)&255 | base.I64_extend_i32_u(al)&127<<7
	i = 2
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(o | am<<7&16256)
	i = 3
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(x | o<<7)
	i = 4
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(H|x<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	i = 5
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(I|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	i = 6
	goto c
E:
	au = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(at&-266354561|I<<(uint(au)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	i = au
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aw&-266354561|ax<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	i = 8
	goto c
G:
	az = -1
	goto H
P:
	bc = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(e - 8)
	goto a
O:
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aM = 16
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aN = 24
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	aO = bs<<(uint(aM)%64) | bt<<(uint(aN)%64)
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aP = 8
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aQ = bp | (bq<<(uint(aM)%64) | br<<(uint(aN)%64) | (aO|(bu|bv<<(uint(aP)%64)))<<32) | bw<<(uint(aP)%64)
	if e != 6 {
		goto W
	}
	aG = 4
X:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	goto a
N:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bb = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(b))) = bl | (bn<<16 | bo<<24 | bm<<8) | base.I64_extend_i32_u(a9|ba<<8)<<32
	goto a
M:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a8)
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(int32(uint32((J^base.I32_rotr(J, int32(16)))&-16711936)>>(uint(aC)%32)) ^ base.I32_rotr(J, aC))
	goto a
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	a7 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(a4 | (a5<<8 | a6<<16))
	goto a
K:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	a3 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(a1 | a2<<8)
	goto a
J:
	bk = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	a0 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	goto a
I:
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aZ)
	goto a
Q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aY = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	goto a
W:
	aD = 8
	if aQ&4503599627370495 != 0 {
		goto Y
	}
	aE = aD
Z:
	aR = 2146435072
	if aO&aR != aR {
		goto aa
	}
	aF = aE
ab:
	aG = aF
	goto X
Y:
	aE = 1
	goto Z
aa:
	aF = aD
	goto ab
R:
	aH = int32(uint32(e-12) >> 1)
	goto S
T:
	aJ = -40
	goto U
V:
	Fn19989(m, O)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		goto f
	}
	return
}
func Fn20435(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	if E != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[100]))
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
	W = Fn20126(m, b, 224)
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
	C = Fn20126(m, b, 224)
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
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	j = m.T0[F].(func(*base.Module, int32) int32)(m, 224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(H) <= 223 {
		goto o
	}
p:
	n = *(*int64)(unsafe.Add(a, _consts[103]))
	if n <= 0 {
		goto d
	}
	o = base.I64_extend_i32_s(j)
	p = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if n-o <= p {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
d:
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[106]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	h = L + O
	*(*int32)(unsafe.Add(a, _consts[104])) = h
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(P) < uint32(h) {
		goto r
	}
s:
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	i = R + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(i) <= uint32(S) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = i
	c = d
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[102])) = 224
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[110]))
	if q == 0 {
		goto d
	}
	if p < q-o {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[107])) = h
	goto s
}
func Fn20979(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = Fn27853(m, b, 25712092)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[111]))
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
	bs = Fn19988(m, br, 8839476, -1, l, -1)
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
	Fn20965(m, b)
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
	am = *(*int32)(unsafe.Add(a, _consts[112]))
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
func Fn21118(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, z, p, A, B, c, d, C, D, q, E, e, r, s, t int32
	var b, F, u, G, i, H, j, k, f, v, w, I, x, l, J, g int32
	var y, n int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch h - 39 {
	case 0:
		goto i
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		j = l0
		goto c
	case 4, 6:
		goto j
	case 39:
		goto d
	case 49:
		goto e
	default:
	}
	switch h - 110 {
	case 0:
		goto d
	default:
		j = l0
	case 10:
		goto e
	}
c:
	k = j
k:
	f = k + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 245 < uint32((v-58)&255) {
		k = f
		goto k
	}
	w = f - 1
	if v&255 != 46 {
		g = w
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((I-58)&255) < 246 {
		g = w
		goto f
	}
	x = f
l:
	l = x + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 245 < uint32((J-58)&255) {
		x = l
		goto l
	}
	g = l
f:
	if l0 != g {
		goto m
	}
	y = 0
n:
	n = y
g:
	return n
j:
	j = l0 + 1
	goto c
a:
	return 0
i:
	b = l0 + 1
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F != 39 {
		goto p
	}
	u = b + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if G != 39 {
		n = u
		goto g
	}
	i = u
q:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if H != 0 {
		b = i + 1
		goto o
	}
	goto a
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if E != 39 {
		goto a
	}
	e = 0
r:
	r = l0 + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if uint32((s-48)&255) < 10 {
		goto h
	}
	switch s&255 - 39 {
	case 0:
		goto s
	default:
		goto a
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto h
	}
d:
	o = l0 + 4
	if h&223 != 78 {
		goto t
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if z&223 != 85 {
		goto u
	}
	p = 108
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if A&223 != 76 {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if B&223 == 76 {
		n = o
		goto g
	}
	c = l0 + 3
	d = p
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[113]))))
	if d == D {
		goto w
	}
	q = 0
x:
	return q
t:
	c = l0
	d = 110
	goto b
u:
	c = l0 + 1
	d = 117
	goto b
v:
	c = l0 + 2
	d = p
	goto b
w:
	q = o
	goto x
s:
	if (e+2)&1 != 0 {
		goto y
	}
	t = r + 3
z:
	return t
h:
	e = e + 1
	goto r
y:
	t = 0
	goto z
p:
	i = b
	goto q
m:
	y = g
	goto n
}
func Fn21199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, H, I, g, q, h, r, J, c, s, t, K, L, N, i int32
	var u, v, O, w, P, j, d, Q, R, x, y, e, S, k, T, U int32
	var V, W, X, z, Y, Z, f, aa, ab, ac, ad, ae, af, b, l, ag int32
	var A, ah, n, ai, aj, ak, al, am, o, an, ao, ap int32
	var p, B, aq, ar, C, as, D, at, E int64
	_, _, _ = W, ae, ao
	F = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if F != 0 {
		goto g
	}
h:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H <= 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = base.B2i32(3 < I)
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if q <= 0 {
		goto c
	}
	h = 0
	r = q
	p = 68719476736
	B = 0
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	c = J + h
	s = c + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto c
	}
	if g != 0 {
		goto l
	}
	i = r
m:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	C = B + 1
	if C < base.I64_extend_i32_s(i) {
		h = h + 32
		r = i
		p = p + 2147483648
		B = C
		goto k
	}
c:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = v
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O == v {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	goto h
i:
	g = 0
	goto j
l:
	aq = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Fn21122(m, l0, p+(aq+ar<<37), K, t)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		i = N
		goto m
	}
a:
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if w <= 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	j = P
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = Fn20092(m, d, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+100))
	y = 0
	e = Fn19988(m, x+40, j, base.I64_extend_i32_s(w), y, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+84)))
	*(*uint8)(unsafe.Add(a, uint32(x)+58)) = uint8(T)
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = e
	Fn19992(m, k, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = Fn19983(m, V, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	as = int64(*(*int32)(unsafe.Add(a, uint32(l1)+88)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = Fn20092(m, z, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	D = base.I64_extend_i32_u(g) | as<<1
	f = *(*int32)(unsafe.Add(a, uint32(z)+100))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+97)))
	if aa&144 != 0 {
		goto r
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+96)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = D
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = Fn19972(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < at {
		goto t
	}
u:
	A = Fn19982(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(ai)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aj = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	if A == n {
		goto v
	}
e:
	al = Fn19983(m, l, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = al
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = Fn20092(m, an, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
p:
	j = 9357320
	goto q
r:
	Fn19987(m, f+80, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
s:
	o = 0
	goto f
t:
	Fn19981(m, l, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ak == 0 {
		o = 0
		goto f
	}
	goto e
	goto e
}
func Fn21292(m *base.Module, l0 int32) {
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
	V = Fn21298(m, c, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = Fn21298(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ab = Fn21298(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = Fn21298(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = Fn21298(m, c, ag)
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
	t = Fn19982(m, b)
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
	ay = Fn19983(m, i, t)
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
	J = *(*int32)(unsafe.Add(a, _consts[99]))
	if J != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, _consts[114]))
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
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	if y != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, _consts[114]))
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
	z = *(*int32)(unsafe.Add(a, _consts[106]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25704416
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = D - A
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = F - 1
	goto v
m:
	K = *(*int32)(unsafe.Add(a, _consts[106]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25704416
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = P - L
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = R - 1
	goto n
f:
	aj = *(*int32)(unsafe.Add(a, _consts[99]))
	if aj != 0 {
		goto w
	}
x:
	ar = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[ar].(func(*base.Module, int32))(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
w:
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25704416
	ao = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ao - al
	ap = 25704452
	aq = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aq - 1
	goto x
h:
	Fn19981(m, i, b)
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
func Fn21878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	w = Fn21344(m, G, u, p, c+28)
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
	af = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn21524(m, l0, 8960405, c)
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
	y = Fn21879(m, l0, l1)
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
	Y = *(*int32)(unsafe.Add(a, _consts[116]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < ae {
		goto l
	}
	goto b
	goto b
}
func Fn22546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		ag = *(*int32)(unsafe.Add(a, uint32(af&3<<2)+uint32(_consts[117])))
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
func Fn22794(m *base.Module, l0 int32) {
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
func Fn22801(m *base.Module, l0 int32) {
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
				v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))))
				w = 0
				x = 8190
				for {
					y = x + b
					*(*uint16)(unsafe.Add(a, uint32(y-2))) = uint16(v)
					z = w + b
					au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))))
					*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[120]))) = uint16(au)
					*(*uint16)(unsafe.Add(a, uint32(y-4))) = uint16(v)
					av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))))
					*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[121]))) = uint16(av)
					A = 6
					*(*uint16)(unsafe.Add(a, uint32(y-A))) = uint16(v)
					aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))))
					*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[122]))) = uint16(aw)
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
func Fn23883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, A, bv, al, am, bw, K, L, bx, N, an, b, ao, ap, aq, n int32
	var ar, B, o, as, O, at, au, by, P, Q, bz, R, av, c, aw, ax int32
	var ay, p, az, q, j, I, bA, r, G, aA, aB, aC, aD, bB, S, T int32
	var bC, U, aE, d, aF, aG, aH, s, aI, aJ, bD, aK, aL, bE, aM, bF int32
	var V, W, bG, X, aN, e, aO, aP, aQ, t, aR, aS, bH, aT, aU, k int32
	var u, aV, Y, aW, aX, bI, Z, aa, bJ, ab, aY, f, aZ, a0, a1, v int32
	var a2, w, l, J, bK, C, H, a3, a4, a5, a6, bL, ac, ad, bM, ae int32
	var a7, g, a8, a9, ba, x, bb, D, E, bN, bc, bd, bO, af, ag, bP int32
	var ah, be, h, bf, bg, bh, y, bi, bj, bQ, bk, bl, bR, bm, bS, ai int32
	var aj, bT, ak, bn, i, bo, bp, bq, z, br, bs, bU, bt, bu int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if al < 0 {
		goto i
	}
	am = al >> 5
j:
	if F != am {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65799
	return
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	at = O >> 5
	if O < 0 {
		goto n
	}
	au = at
o:
	if B != au {
		goto p
	}
	r = B
	G = o
	aA = O
	aB = as
	aC = at
q:
	if aA < 0 {
		goto r
	}
	aD = aC
s:
	if aD != r {
		goto t
	}
	aK = 2
	aL = r
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = aK + aL
	return
i:
	am = bv
	goto j
k:
	bw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if K < 0 {
		goto v
	}
	L = K >> 5
w:
	if uint32(L) <= uint32(F) {
		n = 65535
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if K&2 != 0 {
		goto x
	}
	N = bx
y:
	an = N + F<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if b&63488 != 55296 {
		n = b
		goto a
	}
	if b&1024 == 0 {
		goto z
	}
	if F <= 0 {
		n = b
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(an-2))))
	if aq&64512 != 55296 {
		n = b
		goto a
	}
	n = b + aq<<10 - 56613888
a:
	ar = n
A:
	if ar != -1 {
		goto m
	}
	goto l
v:
	L = bw
	goto w
x:
	N = A + 6
	goto y
z:
	ao = F + 1
	if ao == L {
		n = b
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(N+ao<<1))))
	if ap&64512 != 56320 {
		n = b
		goto a
	}
	ar = b<<10 + ap - 56613888
	goto A
B:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if I < 0 {
		goto C
	}
	aM = I >> 5
D:
	if aM == q {
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if V < 0 {
		goto F
	}
	W = V >> 5
G:
	if uint32(W) <= uint32(q) {
		t = 65535
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if V&2 != 0 {
		goto H
	}
	X = bG
I:
	aN = X + q<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if e&63488 != 55296 {
		t = e
		goto b
	}
	if e&1024 == 0 {
		goto J
	}
	if q <= 0 {
		t = e
		goto b
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aN-2))))
	if aQ&64512 != 55296 {
		t = e
		goto b
	}
	t = e + aQ<<10 - 56613888
b:
	aR = t
K:
	if uint32(aR) < 65536 {
		goto L
	}
	aS = 2
M:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aT = bH
	aU = aS
N:
	k = aT + aU
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	aW = Y >> 5
	if Y < 0 {
		goto P
	}
	aX = aW
Q:
	if aX != k {
		goto R
	}
	C = k
	H = u
	a3 = Y
	a4 = aV
	a5 = aW
S:
	if a3 < 0 {
		goto T
	}
	a6 = a5
U:
	if a6 != C {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65799
	return
n:
	au = as
	goto o
p:
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if P < 0 {
		goto X
	}
	Q = P >> 5
Y:
	if uint32(Q) <= uint32(B) {
		p = 65535
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if P&2 != 0 {
		goto Z
	}
	R = bz
aa:
	av = R + B<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if c&63488 != 55296 {
		p = c
		goto c
	}
	if c&1024 == 0 {
		goto ab
	}
	if B <= 0 {
		p = c
		goto c
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(av-2))))
	if ay&64512 != 55296 {
		p = c
		goto c
	}
	p = c + ay<<10 - 56613888
c:
	az = p
ac:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	I = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if az == 39 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = q
	G = j
	aA = I
	aB = bA
	aC = I >> 5
	goto q
X:
	Q = by
	goto Y
Z:
	R = o + 6
	goto aa
ab:
	aw = B + 1
	if aw == Q {
		p = c
		goto c
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R+aw<<1))))
	if ax&64512 != 56320 {
		p = c
		goto c
	}
	az = c<<10 + ax - 56613888
	goto ac
r:
	aD = aB
	goto s
t:
	bB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(G)+4)))
	if S < 0 {
		goto ad
	}
	T = S >> 5
ae:
	if uint32(T) <= uint32(r) {
		s = 65535
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if S&2 != 0 {
		goto af
	}
	U = bC
ag:
	aE = U + r<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if d&63488 != 55296 {
		s = d
		goto d
	}
	if d&1024 == 0 {
		goto ah
	}
	if r <= 0 {
		s = d
		goto d
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aE-2))))
	if aH&64512 != 55296 {
		s = d
		goto d
	}
	s = d + aH<<10 - 56613888
d:
	aI = s
ai:
	if uint32(aI) < 65536 {
		goto aj
	}
	aJ = 2
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aK = aJ
	aL = bD
	goto u
ad:
	T = bB
	goto ae
af:
	U = G + 6
	goto ag
ah:
	aF = r + 1
	if aF == T {
		s = d
		goto d
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(U+aF<<1))))
	if aG&64512 != 56320 {
		s = d
		goto d
	}
	aI = d<<10 + aG - 56613888
	goto ai
aj:
	aJ = 1
	goto ak
C:
	aM = bE
	goto D
E:
	aT = q
	aU = 2
	goto N
F:
	W = bF
	goto G
H:
	X = j + 6
	goto I
J:
	aO = q + 1
	if aO == W {
		t = e
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(X+aO<<1))))
	if aP&64512 != 56320 {
		t = e
		goto b
	}
	aR = e<<10 + aP - 56613888
	goto K
L:
	aS = 1
	goto M
al:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if J < 0 {
		goto am
	}
	bm = J >> 5
an:
	if bm != w {
		goto ao
	}
	bt = 2
	bu = w
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bu + bt
	return
P:
	aX = aV
	goto Q
R:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if Z < 0 {
		goto aq
	}
	aa = Z >> 5
ar:
	if uint32(aa) <= uint32(k) {
		v = 65535
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if Z&2 != 0 {
		goto as
	}
	ab = bJ
at:
	aY = ab + k<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if f&63488 != 55296 {
		v = f
		goto e
	}
	if f&1024 == 0 {
		goto au
	}
	if k <= 0 {
		v = f
		goto e
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aY-2))))
	if a1&64512 != 55296 {
		v = f
		goto e
	}
	v = f + a1<<10 - 56613888
e:
	a2 = v
av:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if a2 == 39 {
		goto al
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = w
	H = l
	a3 = J
	a4 = bK
	a5 = J >> 5
	goto S
aq:
	aa = bI
	goto ar
as:
	ab = u + 6
	goto at
au:
	aZ = k + 1
	if aZ == aa {
		v = f
		goto e
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+aZ<<1))))
	if a0&64512 != 56320 {
		v = f
		goto e
	}
	a2 = f<<10 + a0 - 56613888
	goto av
aw:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if bc < 0 {
		goto ax
	}
	bd = bc >> 5
ay:
	if D != bd {
		goto az
	}
	bk = 2
	bl = D
aA:
	k = bl + bk
	goto O
T:
	a6 = a4
	goto U
V:
	bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if ac < 0 {
		goto aB
	}
	ad = ac >> 5
aC:
	if uint32(ad) <= uint32(C) {
		x = 65535
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if ac&2 != 0 {
		goto aD
	}
	ae = bM
aE:
	a7 = ae + C<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if g&63488 != 55296 {
		x = g
		goto f
	}
	if g&1024 == 0 {
		goto aF
	}
	if C <= 0 {
		x = g
		goto f
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a7-2))))
	if ba&64512 != 55296 {
		x = g
		goto f
	}
	x = g + ba<<10 - 56613888
f:
	bb = x
aG:
	if bb != -1 {
		goto aw
	}
	goto W
aB:
	ad = bL
	goto aC
aD:
	ae = H + 6
	goto aE
aF:
	a8 = C + 1
	if a8 == ad {
		x = g
		goto f
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ae+a8<<1))))
	if a9&64512 != 56320 {
		x = g
		goto f
	}
	bb = g<<10 + a9 - 56613888
	goto aG
ax:
	bd = bN
	goto ay
az:
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if af < 0 {
		goto aH
	}
	ag = af >> 5
aI:
	if uint32(ag) <= uint32(D) {
		y = 65535
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if af&2 != 0 {
		goto aJ
	}
	ah = bP
aK:
	be = ah + D<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if h&63488 != 55296 {
		y = h
		goto g
	}
	if h&1024 == 0 {
		goto aL
	}
	if D <= 0 {
		y = h
		goto g
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(be-2))))
	if bh&64512 != 55296 {
		y = h
		goto g
	}
	y = h + bh<<10 - 56613888
g:
	bi = y
aM:
	if uint32(bi) < 65536 {
		goto aN
	}
	bj = 2
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bk = bj
	bl = bQ
	goto aA
aH:
	ag = bO
	goto aI
aJ:
	ah = E + 6
	goto aK
aL:
	bf = D + 1
	if bf == ag {
		y = h
		goto g
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ah+bf<<1))))
	if bg&64512 != 56320 {
		y = h
		goto g
	}
	bi = h<<10 + bg - 56613888
	goto aM
aN:
	bj = 1
	goto aO
am:
	bm = bR
	goto an
ao:
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if ai < 0 {
		goto aP
	}
	aj = ai >> 5
aQ:
	if uint32(aj) <= uint32(w) {
		z = 65535
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ai&2 != 0 {
		goto aR
	}
	ak = bT
aS:
	bn = ak + w<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if i&63488 != 55296 {
		z = i
		goto h
	}
	if i&1024 == 0 {
		goto aT
	}
	if w <= 0 {
		z = i
		goto h
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bn-2))))
	if bq&64512 != 55296 {
		z = i
		goto h
	}
	z = i + bq<<10 - 56613888
h:
	br = z
aU:
	if uint32(br) < 65536 {
		goto aV
	}
	bs = 2
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bt = bs
	bu = bU
	goto ap
aP:
	aj = bS
	goto aQ
aR:
	ak = l + 6
	goto aS
aT:
	bo = w + 1
	if bo == aj {
		z = i
		goto h
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ak+bo<<1))))
	if bp&64512 != 56320 {
		z = i
		goto h
	}
	br = i<<10 + bp - 56613888
	goto aU
aV:
	bs = 1
	goto aW
}
func Fn24111(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn26872(m, p, 23921568, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = Fn26859(m, x, 23921568, 0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = Fn26859(m, e, l0, 0, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	V = Fn26861(m, l, 23921540, b+76, l1)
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
	Fn26696(m, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
o:
	aO = Fn26859(m, l, 23921545, e, l1)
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
	aR = Fn26859(m, l, 23921551, e, l1)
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
	aW = Fn26968(m, ag+B<<1, aj)
	a = m.M
	if aW == n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = p
b:
	be = Fn26714(m, b+8)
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
	Fn26706(m, b+8, 1, b+72, aK)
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
	c = Fn25472(m, 84)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	Fn24108(m, c)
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
	a5 = Fn26708(m, c+4, b+8, 0)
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
	Fn26834(m, l)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto E
F:
	Fn26834(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto G
H:
	Fn26834(m, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn25081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, o, i, p, J, K, w, L, N, O, q, P, r, d, Q, s int32
	var R, x, S, y, e, c, j, f, T, z, U, V, t, W, X, u int32
	var A, b, k, l, v, B, Y, Z, n, aa, ab, g, ac, h, ad, C int32
	var ae, D, E, af, ag int32
	var F, G, H int64
	_ = af
	I = m.G0
	o = I - 288
	m.G0 = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+3128))
	if p == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25072(m, p, N, i, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = p
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P <= 0 {
		goto i
	}
j:
	m.G0 = o + 288
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn25067(m, J, K, i, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+3128)) = w
		q = w
		goto h
	}
a:
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	d = l0 + 1056
	if r == d {
		goto d
	}
	if r == 0 {
		goto d
	}
	Fn25474(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	s = Fn25064(m, o, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	F = Fn25070(m, s, x, x, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if F != 9223372036854775807 {
		goto k
	}
	C = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < ae {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	D = d
	E = C
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = D
b:
	af = Fn25066(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
k:
	y = 0
	e = y
	c = d
	j = y
	f = 256
	G = F
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < T {
		goto n
	}
	z = Fn24264(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < V {
		b = c
		k = f
		goto e
	}
	if uint32(f) <= uint32(j) {
		goto o
	}
	u = c
	A = f
p:
	*(*int64)(unsafe.Add(a, uint32(e+u))) = G
	b = u
	k = A
e:
	l = e + 8
	v = j + 1
	B = 0
	H = Fn25070(m, s, B, B, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H != 9223372036854775807 {
		e = l
		c = b
		j = v
		f = k
		G = H
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Z {
		goto q
	}
	if uint32(v) < uint32(k) {
		goto r
	}
	n = Fn25472(m, e+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if n == 0 {
		goto s
	}
	if l != 0 {
		goto t
	}
u:
	if b == d {
		g = n
		goto f
	}
	Fn25474(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = n
f:
	*(*int64)(unsafe.Add(a, uint32(l+g))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac <= 0 {
		D = g
		E = v
		goto l
	}
	h = g
c:
	if h == d {
		goto b
	}
	Fn25474(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	h = c
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	b = c
	k = f
	goto e
o:
	t = Fn25472(m, e+(i<<3+8)-z<<3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if t == 0 {
		goto v
	}
	if e != 0 {
		goto w
	}
x:
	if c != d {
		goto y
	}
z:
	u = t
	A = j + (i + 1) - z
	goto p
w:
	base.MemoryCopy(m, t, c, e)
	goto x
y:
	Fn25474(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto z
q:
	h = b
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	h = b
	goto c
r:
	g = b
	goto f
t:
	base.MemoryCopy(m, n, b, l)
	goto u
}
func Fn26209(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn26232(m, l0, l2)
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
	Fn26235(m, S, r, i-r, l0+16, T, l0+24, l1, l2)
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
func Fn26708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, g, C, D, h, i, j, E, F, G, H, k, l, n, I, J int32
	var c, K, o, p, q, L, r, N, O, P, Q, R, S, T, U, V int32
	var s, b, W, t, d, X, u, e, v, w, f, x, Y, Z, y, z int32
	var A, aa, ab, ac int32
	if l0 == l1 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	g = B & 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if C&1 != 0 {
		goto h
	}
	if g == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = H - 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l - n
	if l != n {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, I-4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
c:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(c) <= 31 {
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	switch o & 31 {
	case 0:
		goto d
	default:
	case 2:
		goto j
	case 4:
		goto k
	case 8:
		goto l
	}
e:
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	return l0
h:
	if g == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = D - 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i - j
	if i != j {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, E-4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
f:
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
b:
	return 0
i:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(K)
	return l0
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(o)
	if s < 0 {
		goto m
	}
	b = s >> 5
n:
	if b <= 29 {
		goto o
	}
	if 2147483637 < uint32(b) {
		goto e
	}
	t = (b<<1 + 20) & -16
	d = Fn25472(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	e = 4
	v = d + e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(t-e) >> (uint(u) % 32))
	w = v
	f = e
p:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	if f&2 != 0 {
		goto q
	}
	x = w
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if Z&2 != 0 {
		goto s
	}
	y = Y
t:
	if b <= 0 {
		goto g
	}
	z = b << 1
	if z == 0 {
		goto g
	}
	base.MemoryCopy(m, x, y, z)
g:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	ab = A | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ab)
	return l0
l:
	if l2 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	if 0 <= base.I32_extend16_s(c) {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	return l0
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = L - 4
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if 0 <= Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	return l0
j:
	p = base.I32_extend16_s(c) >> 5 << 1
	if p == 0 {
		goto a
	}
	q = 6
	base.MemoryCopy(m, l0+q, l1+q, p)
	return l0
m:
	b = V
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = W
	f = 2
	goto p
q:
	x = l0 + 6
	goto r
s:
	y = l1 + 6
	goto t
u:
	aa = A&31 | b<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aa)
	return l0
}
func Fn26934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, O, k, s, t, u, P, v, l, g, Q, b, d, w, x, y int32
	var R, S, n, o, z, p, q, A, T, B, C, D, r, E, F, G int32
	var H, h, I, i, j, U, J, V, f, W, K, X, L, N, e int32
	c = l3
	if c < 0 {
		goto f
	}
	if uint32(c) < 32 {
		goto g
	}
	if l2 <= l1 {
		goto d
	}
	if 65535 < uint32(c) {
		goto d
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+l1<<(uint(t)%32)))) = uint16(c)
	u = l1 + t
	if l7 == 0 {
		e = u
		goto a
	}
	Fn25487(m, l7, l5, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	return u
a:
	return e
b:
	if l1^2147483647 < b {
		e = -1
		goto a
	}
	if l2 <= l1 {
		goto c
	}
	if 0 <= d {
		goto h
	}
	n = l1 + b
	if l2 < n {
		e = n
		goto a
	}
	if b <= 0 {
		goto i
	}
	o = b & 3
	if o == 0 {
		goto j
	}
	z = l1 + o
	p = l0 + l1<<1
	q = l4
	A = o
k:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(T)
	B = 2
	C = q + B
	D = A - 1
	if D != 0 {
		p = p + B
		q = C
		A = D
		goto k
	}
	r = z
	E = b & -4
	F = z
	G = C
l:
	if uint32(b) < 4 {
		e = F
		goto a
	}
	H = r
	h = 0
	I = E + 4
m:
	i = l0 + r<<1 + h
	j = G + h
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(U)
	J = 2
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j+J))))
	*(*uint16)(unsafe.Add(a, uint32(i+J))) = uint16(V)
	f = 4
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j+f))))
	*(*uint16)(unsafe.Add(a, uint32(i+f))) = uint16(W)
	K = 6
	X = int32(*(*uint16)(unsafe.Add(a, uint32(j+K))))
	*(*uint16)(unsafe.Add(a, uint32(i+K))) = uint16(X)
	L = H + f
	N = I - f
	if f < N {
		H = L
		h = h + 8
		I = N
		goto m
	}
	e = L
	goto a
f:
	if l7 != 0 {
		goto n
	}
o:
	if l6&16384 != 0 {
		goto p
	}
	k = c ^ -1
	if l2 <= l1 {
		goto q
	}
	if uint32(c) < 4294901760 {
		goto r
	}
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+l1<<(uint(s)%32)))) = uint16(k)
	return l1 + s
n:
	Fn25486(m, l7, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto o
	}
e:
	return 0
p:
	return l1
q:
	b = l5
	d = k
	goto b
r:
	b = l5
	d = k
	goto b
g:
	l = -1
	g = c
s:
	if l7 == 0 {
		b = g
		d = l
		goto b
	}
	Fn25487(m, l7, l5, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	b = g
	d = l
	goto b
d:
	if uint32(c) < 65536 {
		goto t
	}
	v = 2
u:
	l = c
	g = v
	goto s
t:
	v = 1
	goto u
c:
	e = l1 + b
	goto a
h:
	if uint32(d) <= 65535 {
		goto v
	}
	if 1114111 < uint32(d) {
		goto c
	}
	x = l1 + 1
	if l2 <= x {
		goto c
	}
	y = 1
	R = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0+x<<(uint(y)%32)))) = uint16(R)
	S = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l0+l1<<(uint(y)%32)))) = uint16(S)
	return l1 + 2
v:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+l1<<(uint(w)%32)))) = uint16(d)
	return l1 + w
i:
	return l1
j:
	r = l1
	E = b
	F = n
	G = l4
	goto l
}
func Fn26981(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27445(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2148(m, b+560)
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
	Fn27437(m, c, b+48+q, E, r)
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
	Fn27435(m, z)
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
	Fn27436(m, z, b+l, C, n)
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
	Fn27435(m, z)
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
	Fn27436(m, c, b+789, Z, 1)
	a = m.M
	aa = 128
H:
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(aa)
	ab = 1
	Fn27436(m, c, o+15, 167, ab)
	a = m.M
	Fn27435(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+788))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b+784))) = 0
	goto m
F:
	Fn27435(m, c)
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
	Fn27435(m, c)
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
	Fn27437(m, e, b+48+w, J, x)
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
	Fn27436(m, e, b+789, au, 1)
	a = m.M
	av = 128
X:
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(av)
	aw = 1
	Fn27436(m, e, u+15, 167, aw)
	a = m.M
	Fn27435(m, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+788))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b+784))) = 0
	goto K
V:
	Fn27435(m, e)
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
	Fn27435(m, e)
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
func Fn27889(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var b, h, a, i, c, j, k, e, l, g, n, o float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if 1072693248 <= uint32(d) {
		goto a
	}
	if uint32(d) <= 1071644671 {
		goto b
	}
	h = float64(1)
	a = base.F64_mul(base.F64_sub(h, base.F64_abs(l0)), float64(0.5))
	i = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), h))
	c = base.F64_sqrt(a)
	if 1072640819 <= uint32(d) {
		goto c
	}
	k = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	l = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	g = base.F64_add(base.F64_sub(base.F64_sub(k, base.F64_add(e, e)), base.F64_sub(base.F64_mul(base.F64_add(c, c), i), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(l, l)))), k)
d:
	if f < 0 {
		goto e
	}
	n = g
f:
	o = n
g:
	return o
a:
	if base.I32_wrap_i64(f)|(d-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if uint32(d+-1048576) < 1044381696 {
		o = l0
		goto g
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l0)
c:
	j = base.F64_add(base.F64_mul(c, i), c)
	g = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(j, j), float64(-6.123233995736766e-17)))
	goto d
e:
	n = base.F64_neg(g)
	goto f
}
func Fn28009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var a, b, c, f, g, h, d, i, e int32
	a = 0
	if l2 == a {
		e = a
		goto a
	}
	b = l0
	c = l1
	f = l2
b:
	g = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	if g == h {
		goto c
	}
	e = g - h
a:
	return e
c:
	d = 1
	i = f - d
	if i != 0 {
		b = b + d
		c = c + d
		f = i
		goto b
	}
	e = a
	goto a
}
func Fn28052(m *base.Module, l0 int64, l1 int64) float64 {
	e := m.M
	var D, a, f, E, F, r, b, u, g, v, G int32
	var h, i, o, w, j, x, y, c, z, s, t, H, I, A, k, p int64
	var q, B, d, C, l, n int64
	_ = F
	D = m.G0
	a = D - 32
	m.G0 = a
	h = l1 & 281474976710655
	i = int64(uint64(l1)>>48) & 32767
	f = base.I32_wrap_i64(i)
	if uint32(f-15361) <= 2045 {
		goto g
	}
	if l0|h == 0 {
		goto b
	}
	if i != 32767 {
		goto b
	}
	l = h<<4 | int64(uint64(l0)>>60) | 2251799813685248
	n = 2047
a:
	m.G0 = a + 32
	return base.F64_reinterpret_i64(l1&int64(-9223372036854775807-1) | n<<52 | l)
g:
	o = h<<4 | int64(uint64(l0)>>60)
	w = l0 & 1152921504606846975
	if 576460752303423489 <= uint64(w) {
		goto h
	}
	if w != 576460752303423488 {
		j = o
		goto c
	}
	j = o&1 + o
c:
	E = base.B2i32(4503599627370495 < uint64(j))
	if 4503599627370495 < uint64(j) {
		goto i
	}
	x = j
j:
	l = x
	n = base.I64_extend_i32_u(E) + base.I64_extend_i32_u(f-15360)
	goto a
h:
	j = o + 1
	goto c
i:
	x = 0
	goto j
b:
	if 17406 < uint32(f) {
		goto k
	}
	F = base.B2i32(i == 0)
	if i == 0 {
		goto l
	}
	r = 15361
m:
	b = r - f
	if 112 < b {
		goto n
	}
	if i == 0 {
		goto o
	}
	c = h | 281474976710656
p:
	if f != r {
		goto q
	}
	v = 0
r:
	if b&64 != 0 {
		goto s
	}
	if b == 0 {
		k = l0
		p = c
		goto d
	}
	A = base.I64_extend_i32_u(b)
	k = c<<(uint(base.I64_extend_i32_u(64-b))%64) | int64(uint64(l0)>>(uint(A)%64))
	p = int64(uint64(c) >> (uint(A) % 64))
d:
	*(*int64)(unsafe.Add(e, uint32(a))) = k
	*(*int64)(unsafe.Add(e, uint32(a)+8)) = p
	q = p<<4 | int64(uint64(k)>>60)
	B = base.I64_extend_i32_u(v) | k&1152921504606846975
	if 576460752303423489 <= uint64(B) {
		goto t
	}
	if B != 576460752303423488 {
		d = q
		goto e
	}
	d = q&1 + q
e:
	G = base.B2i32(4503599627370495 < uint64(d))
	if 4503599627370495 < uint64(d) {
		goto u
	}
	C = d
v:
	l = C
	n = base.I64_extend_i32_u(G)
	goto a
k:
	l = 0
	n = 2047
	goto a
l:
	r = 15360
	goto m
n:
	y = 0
	l = y
	n = y
	goto a
o:
	c = h
	goto p
q:
	u = a + 16
	g = 128 - b
	if g&64 != 0 {
		goto w
	}
	if g == 0 {
		s = l0
		t = c
		goto f
	}
	z = base.I64_extend_i32_u(g)
	s = l0 << (uint(z) % 64)
	t = c<<(uint(z)%64) | int64(uint64(l0)>>(uint(base.I64_extend_i32_u(64-g))%64))
f:
	*(*int64)(unsafe.Add(e, uint32(u))) = s
	*(*int64)(unsafe.Add(e, uint32(u)+8)) = t
	H = *(*int64)(unsafe.Add(e, uint32(a)+16))
	I = *(*int64)(unsafe.Add(e, uint32(a)+24))
	v = base.B2i32(H|I != 0)
	goto r
w:
	s = 0
	t = l0 << (uint(base.I64_extend_i32_u(g+-64)) % 64)
	goto f
s:
	k = int64(uint64(c) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
	p = 0
	goto d
t:
	d = q + 1
	goto e
u:
	C = d ^ 4503599627370496
	goto v
}
