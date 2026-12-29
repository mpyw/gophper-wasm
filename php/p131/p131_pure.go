//go:build !arm64 && !amd64

package p131

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p130"
	"unsafe"
)

func Fn946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, d, x, y, z, A, c, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, e, T, f, U int32
	var g, V, W, X, Y, h, Z, i, aa, ab, j, k, ac, l, ad, ae int32
	var n, af, o, ag, p, ah, q, ai, aj, r, ak, s, al, am, an, ao int32
	var ap, aq, ar, as, at int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	v = Fn9565(m, u, 8713330, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 4 <= uint32(d) {
		goto c
	}
	y = Fn11261(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = d << 5
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, A, b+28, b+36, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = Fn11854(m, 0, 8734224, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9581(m, l1, 8794020, 4, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9577(m, l1, 8735310, 5, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9577(m, l1, 8415321, 3, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9577(m, l1, 8621845, 4, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Q == 2 {
		goto d
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = 7
	T = base.I32_rem_s(S, e)
	f = base.I32_rem_u_s((T+8)&255, e)
	Fn9577(m, l1, 8424759, 3, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = f << 2
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	Fn9582(m, l1, 8823249, 13, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	i = X
f:
	Fn9582(m, l1, 8823255, 7, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab == 2 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<2)))
	Fn9582(m, l1, 8735172, 11, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<2)))
	Fn9582(m, l1, 8823845, 9, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	Fn9538(m, 2, 9122707, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	Fn9578(m, l1, 8424759, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 9357320
	Fn9582(m, l1, 8823249, 13, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = h
	goto f
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R <= 0 {
		goto h
	}
	goto e
g:
	j = 9357320
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < k {
		goto i
	}
	o = j
j:
	Fn9582(m, l1, 8735172, 11, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < p {
		goto k
	}
	s = j
l:
	Fn9582(m, l1, 8823845, 9, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = 2
	ad = base.I32_rem_u_s(k-1, int32(19))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<(uint(l)%32))+uint32(_consts[5])))
	if ae == 13 {
		goto m
	}
	n = 9903488
n:
	af = *(*int32)(unsafe.Add(a, uint32(ac<<(uint(l)%32)+n)))
	o = af
	goto j
m:
	n = 9903424
	goto n
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = 2
	ai = base.I32_rem_u_s(p-1, int32(19))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<(uint(q)%32))+uint32(_consts[5])))
	if aj == 13 {
		goto o
	}
	r = 9903488
p:
	ak = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(q)%32)+r)))
	s = ak
	goto l
o:
	r = 9903424
	goto p
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, ai, t, aj, h, ak, g, u, al, v int32
	var am, w, l, c, an, ao, x, y, n, z, A, ap, aq, B, o, C int32
	var D, E, ar, as, at, F, au, G, p, H, q, i, I, J, r, k int32
	var K, s, L, j, av, N, O, P, e, f, d, Q, R, S, aw, T int32
	var U, ax, ay, V int32
	var W, az, aA, X, aB, aC, Y, Z, aa, aD, aE, aF, aG, aH, aI, aJ int64
	var ab int64
	_, _ = ak, av
	ac = m.G0
	b = ac - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 55
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	af = Fn9565(m, ae, 8720063, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if ah == 0 {
		goto g
	}
	t = b + 40
	aj = m.G0
	h = aj - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	W = 1000000000
	ak = Fn27780(m, 0, W, h+8)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aA = base.I64_div_u_s(az, W)
	if t != 0 {
		goto h
	}
i:
	m.G0 = h + 16
	g = b - -64
	X = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if 18310926899920143615 <= uint64(X-67908586878892801) {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = 61
	v = 0
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = 1900
	if v != 0 {
		goto m
	}
	l = w
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	c = l
o:
	if uint32(c-1717986917) <= 2576980379 {
		goto p
	}
	if l2 == 0 {
		goto c
	}
	if 4294967227 < uint32(c-2038) {
		goto c
	}
	Fn9538(m, 1, 9238300, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = ai
	goto o
h:
	*(*int64)(unsafe.Add(a, uint32(t))) = aA
	goto i
j:
	u = 0
	Fn27852(m, g+32, g+36, u, g+40)
	a = m.M
	aB = int64(*(*int32)(unsafe.Add(a, uint32(g)+36)))
	al = Fn27849(m, X+aB, g)
	a = m.M
	if u <= al {
		v = g
		goto l
	}
	goto k
m:
	l = am + w
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1717986916
	Fn9538(m, 1, 8959405, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
c:
	x = base.I32_rem_u_s(c, int32(19))
	y = x + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(n != 2)&base.B2i32(uint32(c) <= 1582) != 0 {
		goto d
	}
	if base.B2i32(uint32(c-1583) < 170)&base.B2i32(uint32(n-3) < 4294967294) != 0 {
		goto d
	}
	if n != 3 {
		goto q
	}
d:
	z = base.I32_rem_u_s(c+int32(uint32(c)>>2)+5, int32(7))
	A = base.I32_rem_u_s((y*11+4)&255, int32(30))
	if A != 0 {
		goto r
	}
	r = z
	k = 0
e:
	K = 7
	s = base.I32_rem_s(base.I32_extend8_s(4-(k+r)), K)
	if s < 0 {
		goto s
	}
	L = s
t:
	j = k + L
	if l2 != 0 {
		goto u
	}
	V = j + 1
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto b
f:
	if i == 29 {
		r = q
		k = 28
		goto e
	}
	if i == 28 {
		goto w
	}
	I = i
x:
	if 10 < uint32(x) {
		goto y
	}
	J = i
z:
	r = q
	k = J
	goto e
q:
	ap = base.I32_div_u_s(c, int32(100))
	aq = base.I32_div_u_s(c, int32(400))
	B = 7
	o = base.I32_rem_s(int32(uint32(c)>>2)+c-ap+aq, B)
	if o < 0 {
		goto A
	}
	C = o
B:
	D = c - 1600
	E = 100
	ar = base.I32_div_s(D, E)
	as = base.I32_div_s(D, int32(-400))
	at = base.I32_div_s(c-1400, E)
	F = 3
	au = base.I32_div_s(at<<(uint(F)%32), int32(-25))
	G = 30
	p = base.I32_rem_s(ar+as+y*-11+au+F, G)
	if p < 0 {
		goto C
	}
	H = p
D:
	q = C
	i = H
	goto f
r:
	q = z
	i = (30 - A) & 255
	goto f
A:
	C = o + B
	goto B
C:
	H = p + G
	goto D
w:
	I = 27
	goto x
y:
	J = I
	goto z
s:
	L = s + K
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c - 1900
	av = base.B2i32(j < 10)
	if j < 10 {
		goto E
	}
	N = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if j < 10 {
		goto G
	}
	O = -9
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + O
	P = -64
	e = b - P
	f = m.G0
	d = f + P
	m.G0 = d
	aC = Fn27854(m, e)
	a = m.M
	Q = f + -16
	R = f + -12
	S = f + -8
	Fn27852(m, Q, R, f+-52, S)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+52))
	U = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if U != ax {
		goto I
	}
	Y = 0
J:
	if 0 <= U {
		goto K
	}
	Z = 0
L:
	aa = aC - (Z + base.I64_extend_i32_s(T))
	Fn27852(m, Q, R, f+-52, S)
	a = m.M
	aD = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	ay = Fn27849(m, aa+aD, f+-48)
	a = m.M
	if 0 <= ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 61
	ab = -1
N:
	m.G0 = d - -64
	V = base.I32_wrap_i64(ab)
	goto v
E:
	N = 2
	goto F
G:
	O = 22
	goto H
I:
	Y = base.I64_extend_i32_s(aw - T)
	goto J
K:
	Z = Y
	goto L
M:
	aE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = aJ
	ab = aa
	goto N
}
func Fn1001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, D, E, b, F, G, H, I, J, K, L, N, O, P, Q int32
	var d, f, R, S, T, U, g, V, W, X, h, i, Y, j, k, Z int32
	var l, n, aa, o, p, ab, q, ac, ad, r, s, e, ae, t, af, ag int32
	var u, v, ah, ai, aj, ak, w, x, al, am, an, ao, y, z, ap, aq int32
	var ar, as, A, B, at int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto c
	}
	b = Fn22021(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	G = Fn11261(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, 8617788, 14, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9577(m, l1, 8850819, 3, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8544619, 8, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11264(m, 29)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	d = -232
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	R = Fn28022(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9579(m, c, f, R, base.B2i32(S&T != 0))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = d + 8
	if g != 0 {
		d = g
		goto e
	}
	Fn9584(m, l1, 8442301, 12, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8617784, 18, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto f
	}
	i = 9357320
g:
	Fn9582(m, l1, 8670880, 7, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		goto h
	}
	k = 9357320
i:
	Fn9582(m, l1, 8439155, 4, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto j
	}
	n = 9357320
k:
	Fn9582(m, l1, 8669242, 11, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o != 0 {
		goto l
	}
	p = 9357320
m:
	Fn9582(m, l1, 8668993, 12, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = Fn11261(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto n
	}
o:
	Fn9584(m, l1, 8532224, 9, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 0 {
		goto p
	}
	v = 9357320
q:
	Fn9582(m, l1, 8544794, 4, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9577(m, l1, 8691389, 8, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ak) < 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w != 0 {
		goto r
	}
	x = 9357320
s:
	Fn9582(m, l1, 8688405, 6, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(am) < 3 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9577(m, l1, 8691398, 13, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y != 0 {
		goto t
	}
	z = 9357320
u:
	Fn9582(m, l1, 8669332, 14, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aq) < 4 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9577(m, l1, 8691412, 14, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A != 0 {
		goto v
	}
	B = 9357320
w:
	Fn9582(m, l1, 8669317, 14, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9528(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	i = h
	goto g
h:
	k = j
	goto i
j:
	n = l
	goto k
l:
	p = o
	goto m
n:
	s = r
	e = q + 4
x:
	Fn9597(m, c, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 0 {
		s = t
		e = e + 4
		goto x
	}
	goto o
p:
	v = u
	goto q
r:
	x = w
	goto s
t:
	z = y
	goto u
v:
	B = A
	goto w
}
func Fn1044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, I, af, i, ag, j, b, ah, ai, k, aj, J, ak, s, t, K int32
	var L, N, l, O, n, P, al, u, am, an, ao, f, c, ap, v, o int32
	var aq, Q, ar, w, x, R, S, T, p, U, q, V, as, y, z, d int32
	var at, A, g, au, av, W, aw, h, ax, ay, X, az, B, C, D, aA int32
	var e, aB, aC, Y, aD, aE, aF, E, Z, F, r, aG, aH, aI, G, aa int32
	var aJ, aK, aL, H, aM, ab, ac, ad, aN int32
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto k
	}
	j = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto l
	}
	u = b
m:
	if u == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9530(m, 3, 1, an+16, 0, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
k:
	I = 2
	Fn9529(m, I, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
a:
	return
c:
	f = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 8 {
		goto o
	}
	H = c
p:
	if H == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ab = 0
	ac = aM + 16
	ad = 3
r:
	Fn9530(m, ad, 2, ac, ab, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
l:
	if b == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if k == b {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aj&1 != 0 {
		goto s
	}
	N = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == b)
	if l == b {
		n = O
		goto d
	}
	if l != 0 {
		N = l
		goto t
	}
	n = O
d:
	P = n
u:
	if P != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	u = al
	goto m
s:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = ak
	t = J - 1
w:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == b)
	if K == b {
		n = L
		goto d
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto w
	}
	n = L
	goto d
v:
	P = 0
	goto u
n:
	Fn9530(m, 9, 1, 0, 18, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
o:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		y = v
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if o == c {
		y = v
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&1 != 0 {
		goto x
	}
	T = o
y:
	p = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(p == c)
	if p == c {
		q = U
		goto e
	}
	if p != 0 {
		T = p
		goto y
	}
	q = U
e:
	V = q
z:
	if V == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	y = as
f:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	d = y - 504
	Fn986(m, d, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if g != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if h != 0 {
		goto D
	}
E:
	B = 0
	base.MemoryFill(m, d+192, B, int32(257))
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = B
	C = *(*int32)(unsafe.Add(a, uint32(z-56)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = m.G0
	e = aA - 16
	m.G0 = e
	aB = Fn21401(m, e+8, C, B, e+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	if aB == 0 {
		goto g
	}
	Y = 2
	if D == 0 {
		E = Y
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD != -1059136595 {
		E = Y
		goto h
	}
	aE = Fn21698(m, C, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = aE
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
g:
	Z = e + 8
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if F == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if r == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG != 764702 {
		goto b
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(r)+84)))
	if uint32(aH) < uint32(F) {
		goto b
	}
	aI = F - 1
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(aI)
b:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(z-4))) = G
	if G == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
A:
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	H = aL
	goto p
x:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if Q == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+288))
	w = ar
	x = Q - 1
I:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == c)
	if R == c {
		q = S
		goto e
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto I
	}
	q = S
	goto e
H:
	V = 0
	goto z
B:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if au&64 != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	W = av - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto i
	}
	Fn9443(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	goto C
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ax&64 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	X = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto j
	}
	Fn9443(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 0
	goto E
F:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
	Fn11522(m, z-52, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
q:
	ab = 18
	ac = 0
	ad = 9
	goto r
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, s, t, u, ae, af, ag, v, w, ah, ai, aj, x, y, ak, al int32
	var am, an, ao, k, z, l, b, ap, A, B, C, aq, ar, as, at, D int32
	var n, E, au, F, G, av, aw, H, f, ax, ay, I, o, J, az, K int32
	var L, aA, N, g, aB, O, p, P, aC, Q, R, aD, S, h, T, i int32
	var aE, U, V, q, aF, W, X, r, Y, aG, Z, aa, ab, aH, ac, j int32
	var aI, d, aJ, e, ad int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if int32(1)<<(uint(c)%32)&10754 != 0 {
		goto m
	}
	s = 0
n:
	if s == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if l4 != ag {
		goto p
	}
	if l3 == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aj == l1 {
		goto g
	}
	if l0 != 0 {
		goto q
	}
r:
	y = 9909848
s:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	Fn1206(m, 8, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 0
m:
	s = base.B2i32(uint32(c) <= 13)
	goto n
o:
	if l0 != 0 {
		goto t
	}
u:
	u = 9909848
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	Fn1206(m, 3, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 0
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		u = t
		goto v
	}
	goto u
a:
	return 0
p:
	if l0 != 0 {
		goto w
	}
x:
	w = 9909848
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	Fn1206(m, 4, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		w = v
		goto y
	}
	goto x
g:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if am != an {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ao == 9 {
		goto z
	}
	k = l1
A:
	if k == l2 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if z != 0 {
		k = z
		goto A
	}
e:
	l = 0
h:
	if l != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b == 2 {
		goto f
	}
	if l0 == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ap != 2 {
		goto b
	}
	if int32(1)<<(uint(b)%32)&12896 != 0 {
		goto C
	}
	A = 0
D:
	if A != 0 {
		goto f
	}
	if uint32(b) < 15 {
		goto E
	}
f:
	if l0 != 0 {
		goto F
	}
G:
	C = 9909848
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	Fn1206(m, 3, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != 0 {
		y = x
		goto s
	}
	goto r
i:
	return ad
b:
	ad = 1
	goto i
E:
	switch c - 9 {
	case 0, 4:
		goto I
	default:
	}
J:
	if b == 14 {
		goto K
	}
	switch c - 9 {
	case 0, 4:
		goto j
	default:
		goto b
	}
z:
	l = -1
	goto h
B:
	l = -1
	goto h
C:
	A = base.B2i32(uint32(b) <= 13)
	goto D
F:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		C = B
		goto H
	}
	goto G
j:
	switch b - 1 {
	case 0:
		goto L
	default:
		goto b
	case 10:
		goto M
	case 13:
		goto N
	}
I:
	if uint32(b-3) <= 1 {
		goto O
	}
	switch c - 9 {
	case 0, 4:
		goto j
	default:
		goto J
	}
O:
	Fn1205(m, 3, 8465164, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 0
K:
	Fn1205(m, 3, 8465058, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return 0
M:
	S = 0
	h = 1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if T == S {
		e = h
		goto d
	}
	i = T
P:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch aE - 1 {
	case 0:
		goto Q
	default:
	case 2, 3:
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if U != 0 {
		i = U
		goto P
	}
	e = h
d:
	if e == 0 {
		ad = S
		goto i
	}
	goto b
N:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I == 0 {
		goto R
	}
	o = I
S:
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = base.B2i32(J == 14)
	if J == 14 {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if K != 0 {
		o = K
		goto S
	}
T:
	L = az
U:
	if L != 0 {
		goto V
	}
	if l3 != 0 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if O == 0 {
		goto X
	}
	p = O
Y:
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = base.B2i32(P == 1)
	if P == 1 {
		goto Z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if Q != 0 {
		p = Q
		goto Y
	}
Z:
	R = aC
aa:
	if R == 0 {
		goto b
	}
ab:
	Fn1205(m, 3, 8464951, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
L:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D == 0 {
		goto ac
	}
	n = D
ad:
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = base.B2i32(E == 1)
	if E == 1 {
		goto ae
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if F != 0 {
		n = F
		goto ad
	}
ae:
	G = au
af:
	if G != 0 {
		goto ag
	}
	if l3 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aw != 14 {
		goto ah
	}
ai:
	Fn1205(m, 3, 8464951, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return 0
ac:
	G = 0
	goto af
ag:
	Fn1205(m, 3, 8465004, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return 0
ah:
	H = l3
aj:
	f = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if f != 0 {
		goto ak
	}
al:
	if base.B2i32(f != 0) == 0 {
		goto b
	}
	goto ai
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ax != 14 {
		H = f
		goto aj
	}
	goto al
R:
	L = 0
	goto U
V:
	Fn1205(m, 3, 8811201, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return 0
W:
	N = l3
am:
	g = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if g != 0 {
		goto an
	}
ao:
	if g != 0 {
		goto ab
	}
	goto b
an:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aB != 1 {
		N = g
		goto am
	}
	goto ao
X:
	R = 0
	goto aa
c:
	Fn1205(m, 3, d, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = 0
	goto d
k:
	d = 8465164
	goto c
Q:
	V = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if V != 0 {
		goto ap
	}
aq:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X == 0 {
		goto ar
	}
	r = X
as:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = base.B2i32(Y == 1)
	if Y == 1 {
		goto at
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if Z != 0 {
		r = Z
		goto as
	}
at:
	aa = aG
au:
	if aa != 0 {
		d = 8465004
		goto c
	}
	if l3 == 0 {
		e = h
		goto d
	}
	ab = 8464951
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aH == 14 {
		d = ab
		goto c
	}
	ac = l3
av:
	j = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if j != 0 {
		goto aw
	}
l:
	if j != 0 {
		d = ab
		goto c
	}
	e = h
	goto d
ax:
	d = 8465004
	goto c
ap:
	q = V
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	switch aF - 1 {
	case 0:
		goto ax
	default:
	case 2, 3:
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if W != 0 {
		q = W
		goto ay
	}
	goto aq
ar:
	aa = 0
	goto au
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI != 14 {
		ac = j
		goto av
	}
	goto l
	goto l
}
func Fn1869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, B, S, g, T, h, c, U, V, i, W, C, X, l int32
	var n, D, E, F, j, G, k, H, Y, o, Z, aa, ab, p, ac, ad int32
	var ae, af, I, ag, q, ah, ai, aj, ak, J, al, r, am, an, ao, ap int32
	var K, aq, s, ar, as, at, au, L, av, t, aw, u, ax, v, ay, w int32
	var az, aA, d, N, aB, e, x, y, aC, O, z, f, P, A int32
	Q = m.G0
	b = Q - 80
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 5 {
		goto i
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto j
	}
	o = c
k:
	if o == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, aa+16, 0, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
i:
	B = 5
	Fn9529(m, B, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	return
c:
	p = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 4 {
		goto m
	}
	ae = Fn9553(m, p, b+76, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	I = 0
	Fn9530(m, 9, 2, I, I, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if i == c {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if W&1 != 0 {
		goto n
	}
	F = i
o:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto d
	}
	if j != 0 {
		F = j
		goto o
	}
	k = G
d:
	H = k
p:
	if H != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	o = Y
	goto k
n:
	C = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if C == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+288))
	l = X
	n = C - 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = base.B2i32(D == c)
	if D == c {
		k = E
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	k = E
	goto d
q:
	H = 0
	goto p
l:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	q = l0 + 80
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 4 {
		goto s
	}
	aj = Fn9553(m, q, b+72, 3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	J = 0
	Fn9530(m, 9, 3, J, J, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto e
f:
	r = l0 + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if am == 4 {
		goto t
	}
	ao = Fn9553(m, r, b+68, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto g
	}
	K = 0
	Fn9530(m, 9, 4, K, K, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto f
g:
	s = l0 + 112
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ar == 4 {
		goto u
	}
	at = Fn9553(m, s, b - -64, 5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto h
	}
	L = 0
	Fn9530(m, 9, 5, L, L, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
t:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 256 <= uint32(t) {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(u) {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(v) {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 128 <= uint32(w) {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(aA-8)))
	N = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if aB == N {
		goto z
	}
	A = u<<8 + t<<16 + v + w<<24
A:
	if A < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
u:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9538(m, 2, 9238263, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9538(m, 5, 9238263, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
z:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < e {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + 1
	z = e
E:
	f = d + z<<2
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = u
	*(*int32)(unsafe.Add(a, uint32(f+16))) = t
	*(*int32)(unsafe.Add(a, uint32(f+2064))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = w
	*(*int32)(unsafe.Add(a, uint32(f+3088))) = 0
	P = z
F:
	A = P
	goto A
C:
	x = d + 3088
	y = N
G:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC != 0 {
		goto H
	}
	O = y + 1
	if e != O {
		x = x + 4
		y = O
		goto G
	}
	if e == 256 {
		P = -1
		goto F
	}
	goto D
H:
	z = y
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, d, H, I, c, o, J, e, p, f, K, L, N, O, P int32
	var Q, q, r, R, s, g, t, u, v, w, x, S, T, y, z, U int32
	var h, A, V, W, B, X, i, C, j, Y, Z, aa, ab, ac, ad, D int32
	var k, ae, l, E, F, n, af, ag, ah, ai, aj, ak int32
	_, _, _ = P, ac, aj
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	if b == -1000 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = G + b
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14]))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[16])))
	if 0 < b {
		goto d
	}
	c = l0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15]))) = c
	if 8 <= d {
		goto f
	}
	v = c
	w = d
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S <= T {
		goto h
	}
	if x == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y
	z = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(z<<(uint(y)%32)) ^ int64(z))
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[20])))
	if l0 != V {
		goto b
	}
	if w <= 0 {
		goto k
	}
	B = l1 + 30104
	X = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	i = X
	C = v
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(C)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	if 254 <= j {
		goto m
	}
	k = j
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	l = 8
	E = int32(uint32(ae) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14]))) = F - l
	if l < F {
		i = k
		C = E
		goto l
	}
	n = k
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14]))) = -1000
	if n <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	Fn2048(m, n&255, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	aj = Fn2057(m, l1+30104, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = 0
b:
	return
d:
	c = int32(int64(H&I) | int64(l0<<(uint(b)%32)))
	goto e
f:
	o = l1 + 30104
	J = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	e = J
	p = c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	if 254 <= f {
		goto q
	}
	r = f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	s = 8
	g = int32(uint32(R) >> (uint(s) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15]))) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	u = t - s
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14]))) = u
	if 15 < t {
		e = r
		p = g
		goto p
	}
	v = g
	w = u
	goto g
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	Fn2048(m, f&255, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	P = Fn2057(m, o, N, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		q = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = q
		r = q
		goto r
	}
a:
	return
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = U + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	if h == 12 {
		goto s
	}
	A = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(A<<(uint(h)%32)) ^ int64(A))
	goto c
h:
	if x != 0 {
		goto j
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 4096
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	n = W
	goto o
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	Fn2048(m, j&255, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[22])))
	ac = Fn2057(m, B, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = D
	k = D
	goto n
}
func Fn2244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, T, b, A, B, C, D, E, F, G, H, i, l, I, J, n int32
	var e, U, V, o, K, p, L, f, q, g, r, c, s, j, t, N int32
	var u, d, v, h, w, k, x, O, y, W, X, P, Q, R, S int32
	var Y, Z, aa, ab, ac, ad, ae, af int64
	z = 0
	T = m.G0
	b = T - 320
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z
	for {
		l = *(*int32)(unsafe.Add(a, uint32(l1+i)))
		I = 8
		*(*int32)(unsafe.Add(a, uint32(b+256+i))) = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(I)%32)) ^ base.I32_rotr(l, I)
		J = i + 4
		if J != 64 {
			i = J
			continue
		}
		break
		break
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	n = 0
	for {
		e = b + n
		U = *(*int32)(unsafe.Add(a, uint32(e)))
		V = *(*int32)(unsafe.Add(a, uint32(e+36)))
		o = *(*int32)(unsafe.Add(a, uint32(e+56)))
		K = 4
		p = *(*int32)(unsafe.Add(a, uint32(e+K)))
		*(*int32)(unsafe.Add(a, uint32(e - -64))) = U + (V + (base.I32_rotl(o, int32(15)) ^ base.I32_rotl(o, int32(13)) ^ int32(uint32(o)>>10))) + (base.I32_rotl(p, int32(25)) ^ base.I32_rotl(p, int32(14)) ^ int32(uint32(p)>>3))
		L = n + K
		if L != 192 {
			n = L
			continue
		}
		break
		break
	}
	q = F
	r = G
	s = D
	t = z
	u = A
	v = H
	w = B
	x = C
	y = E
	f = q
	g = r
	c = s
	j = t
	N = u
	d = v
	h = w
	k = x
	O = y
	for {
		W = *(*int32)(unsafe.Add(a, uint32(b+j)))
		X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
		P = W + (X + (N + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7))) + ((k^h)&c ^ h)))
		Q = P + (base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (d&(g^f) ^ g&f))
		R = P + O
		S = j + 4
		if S != 256 {
			q = g
			r = d
			s = R
			t = S
			u = h
			v = Q
			w = k
			x = c
			y = f
			f = q
			g = r
			c = s
			j = t
			N = u
			d = v
			h = w
			k = x
			O = y
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h + A
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B + k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R + D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + G
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + H
	base.MemoryFill(m, b+256, int32(0), int32(64))
	m.G0 = b + 320
	return
}
func Fn2250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, j, z, n, f, A, B, k, o, C int32
	var D, E, F, G, H, I, J, K, c, L, N, O, P, Q, R, S int64
	var Z, aa, p, q, g, r, d, s, h, t, T, u, e, v, i, w int64
	var l, x, U, y, ab, ac, V, W, X int64
	Y = m.G0
	b = Y - 768
	m.G0 = b
	D = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	j = -128
	for {
		c = *(*int64)(unsafe.Add(a, uint32(l1+j+128)))
		L = 56
		N = 65280
		O = 40
		P = 16711680
		Q = 24
		R = 4278190080
		S = 8
		*(*int64)(unsafe.Add(a, uint32(j+b+768))) = c<<(uint(L)%64) | c&N<<(uint(O)%64) | (c&P<<(uint(Q)%64) | c&R<<(uint(S)%64)) | (int64(uint64(c)>>(uint(S)%64))&R | int64(uint64(c)>>(uint(Q)%64))&P | (int64(uint64(c)>>(uint(O)%64))&N | int64(uint64(c)>>(uint(L)%64))))
		z = j + 8
		if z != 0 {
			j = z
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, b, b+640, int32(128))
	n = 0
	for {
		f = n + b
		Z = *(*int64)(unsafe.Add(a, uint32(f)))
		aa = *(*int64)(unsafe.Add(a, uint32(f+72)))
		p = *(*int64)(unsafe.Add(a, uint32(f+112)))
		A = 8
		q = *(*int64)(unsafe.Add(a, uint32(f+A)))
		*(*int64)(unsafe.Add(a, uint32(f+128))) = Z + (aa + (base.I64_rotl(p, int64(45)) ^ base.I64_rotl(p, int64(3)) ^ int64(uint64(p)>>6))) + (base.I64_rotl(q, int64(63)) ^ base.I64_rotl(q, int64(56)) ^ int64(uint64(q)>>7))
		B = n + A
		if B != 512 {
			n = B
			continue
		}
		break
		break
	}
	r = J
	o = 0
	s = G
	t = I
	u = D
	v = K
	w = E
	x = F
	y = H
	g = r
	k = o
	d = s
	h = t
	T = u
	e = v
	i = w
	l = x
	U = y
	for {
		ab = *(*int64)(unsafe.Add(a, uint32(k+b)))
		ac = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
		V = ab + (ac + (T + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23))) + ((l^i)&d ^ i)))
		W = V + (base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (e&(g^h) ^ g&h))
		X = V + U
		C = k + 8
		if C != 640 {
			r = e
			o = C
			s = X
			t = g
			u = i
			v = W
			w = l
			x = d
			y = h
			g = r
			k = o
			d = s
			h = t
			T = u
			e = v
			i = w
			l = x
			U = y
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i + D
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = E + l
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d + F
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X + G
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h + H
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g + I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e + J
	*(*int64)(unsafe.Add(a, uint32(l0))) = W + K
	base.MemoryFill(m, b+640, int32(0), int32(128))
	m.G0 = b + 768
	return
}
func Fn2531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, ay, f, w, az, x, aA, aB, O, P, aC, y, z, d, aD, aE int32
	var Q, R, aF, A, b, S, B, aG, aH, T, aI, aJ, q, aK, U, V int32
	var aL, W, r, X, aM, aN, Y, C, c, aO, Z, D, E, aa, F, ab int32
	var ac, aP, ad, G, h, aQ, s, aR, aS, ae, e, aT, t, aU, aV, af int32
	var ag, i, j, u, v, ah, ai, aW, H, I, aX, aj, ak, al, am, J int32
	var K, aY, an, ao, ap, g, aZ, a0, aq, L, ar, as, a1, at, N, au int32
	var av, a2, aw, ax, k, l, n, o, a3 int32
	p = 0
	ay = m.G0
	f = ay - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967292 {
		goto q
	}
	x = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 6 {
		goto r
	}
	O = 1
	P = Fn9547(m, x, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if P == 0 {
		aw = x
		ax = O
		goto f
	}
	y = P
s:
	z = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aD == 6 {
		goto t
	}
	Q = 2
	R = Fn9547(m, z, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if R == 0 {
		aw = z
		ax = Q
		goto f
	}
	A = R
u:
	b = *(*int32)(unsafe.Add(a, uint32(A)+12))
	S = 9357320
	if w == 2 {
		C = S
		goto e
	}
	B = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG == 4 {
		goto v
	}
	T = 3
	aI = Fn9553(m, B, f+12, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto g
	}
	k = B
	l = T
	n = 0
	o = 9
c:
	Fn9530(m, o, l, 0, n, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
q:
	Fn9529(m, 2, 4)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		k = p
		l = p
		n = p
		o = 1
		goto c
	}
a:
	return
f:
	k = aw
	l = ax
	n = 4
	o = 9
	goto c
r:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aB
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aE
	goto u
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == -2147483648 {
		goto h
	}
	if 0 <= c {
		goto w
	}
	if 0-c <= d {
		goto i
	}
h:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
g:
	if w != 4 {
		C = S
		goto e
	}
	q = l0 + 96
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aK != 6 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != 0 {
		r = W
		goto j
	}
	Y = 0
y:
	C = Y + 16
	goto e
v:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	goto g
j:
	X = 16
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = Fn28022(m, r+X)
	a = m.M
	if aM == aN {
		Y = r
		goto y
	}
	k = q
	l = 4
	n = X
	o = 9
	goto c
x:
	U = 4
	V = Fn9547(m, q, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if V != 0 {
		r = V
		goto j
	}
	k = q
	l = U
	n = 16
	o = 9
	goto c
i:
	Z = 16
	D = A + Z
	E = y + Z
	aa = 0
	if d == aa {
		goto z
	}
	F = aa
A:
	ab = E + F
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if ac < 0 {
		goto k
	}
	if ac == 13 {
		goto B
	}
C:
	ad = F + 1
	if d != ad {
		F = ad
		goto A
	}
	G = d
l:
	if G < 0 {
		goto m
	}
	h = Fn9500(m, D, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if b != 0 {
		goto D
	}
E:
	e = Fn9500(m, E, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
G:
	if 0 <= c {
		goto H
	}
	ag = e + d
	if uint32(0-c) < uint32(b) {
		goto I
	}
	i = e
	j = ag + c
J:
	if b == 1 {
		goto K
	}
	u = i
	v = j
L:
	if uint32(u) <= uint32(v) {
		goto M
	}
	g = -1
d:
	Fn9443(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 <= g {
		goto N
	}
	aq = 0
	if b == aq {
		goto O
	}
	L = aq
P:
	ar = D + L
	as = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if as < 0 {
		goto n
	}
	if as == 13 {
		goto Q
	}
R:
	at = L + 1
	if b != at {
		L = at
		goto P
	}
	N = b
o:
	if N < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	if d < c {
		goto h
	}
	goto i
m:
	au = 1
	av = Fn2543(m, E, d, D, b, c, 0, au, au, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 0 <= av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	G = d
	goto l
k:
	G = -1
	goto l
B:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	if aP == 10 {
		goto k
	}
	goto C
D:
	s = h
T:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aS)
	ae = s + 1
	if uint32(ae) < uint32(h+b) {
		s = ae
		goto T
	}
	goto E
F:
	t = e
U:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aV)
	af = t + 1
	if uint32(af) < uint32(e+d) {
		t = af
		goto U
	}
	goto G
p:
	g = ap
	goto d
M:
	al = 0
	if al < c {
		goto V
	}
	am = al
W:
	J = v
	K = v + am - u
X:
	aY = Fn28009(m, J, h, b)
	a = m.M
	if aY == 0 {
		goto Y
	}
	an = 1
	ao = J - an
	if uint32(u) <= uint32(ao) {
		J = ao
		K = K - an
		goto X
	}
	ap = -1
	goto p
K:
	if uint32(j) < uint32(i) {
		goto Z
	}
	ah = 0
	if ah < c {
		goto aa
	}
	ai = ah
ab:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = j
	I = j + ai - i
ac:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aW == aX {
		goto ad
	}
	aj = 1
	ak = H - aj
	if uint32(i) <= uint32(ak) {
		H = ak
		I = I - aj
		goto ac
	}
	ap = -1
	goto p
H:
	i = e + c
	j = e + d - b
	goto J
I:
	u = e
	v = ag - b
	goto L
Z:
	g = -1
	goto d
aa:
	ai = c
	goto ab
ad:
	g = I
	goto d
V:
	am = c
	goto W
Y:
	g = K
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
O:
	N = b
	goto o
n:
	N = -1
	goto o
Q:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	if a1 == 10 {
		goto n
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto b
}
func Fn2539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, V, b, x, W, y, X, n, Y, Z, z, A, aa, B, C, D int32
	var E, ab, c, F, ac, G, ad, H, ae, f, af, I, d, ag, ah, J int32
	var ai, aj, ak, K, al, g, o, e, p, q, r, s, L, N, h, i int32
	var j, am, an, ao, ap, k, O, P, Q, t, u, R, aq, v, S, T int32
	var w, U, ar, as, at, au, av int32
	l = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	x = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != x {
		goto f
	}
	n = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto g
	}
	z = 1
	A = Fn9547(m, n, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto b
	}
	B = n
	C = z
	D = 9
	E = 4
h:
	Fn9530(m, D, C, 0, E, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto i
	}
	G = Fn26995(m, 0, c+16, base.I64_extend_i32_u(F), b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = Fn2546(m, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn9490(m, I&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Fn26088(m, f, G, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	J = d + 16
	ai = Fn26092(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = Fn25012(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if K == -1 {
		goto d
	}
	o = J
	p = K
	r = ak
	g = o
	e = p
	q = r
k:
	s = q - e
	if s <= 0 {
		w = g
		goto e
	}
	L = s & 3
	N = 0
	if uint32(e-q) <= 4294967292 {
		goto l
	}
	P = g
	Q = N
m:
	t = P
	u = c + 16 + (Q + e)
	R = L
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aq)
	v = 1
	S = t + v
	T = R - v
	if T != 0 {
		t = S
		u = u + v
		R = T
		goto n
	}
	w = S
e:
	U = Fn25012(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if U != -1 {
		o = w
		p = U
		r = e
		g = o
		e = p
		q = r
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(J+as))) = uint8(at)
	Fn23998(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
o:
	Fn26994(m, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
f:
	y = 1
	Fn9529(m, y, y)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		B = l
		C = l
		D = x
		E = 0
		goto h
	}
a:
	return
g:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Z
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto c
j:
	*(*int32)(unsafe.Add(a, _consts[27])) = H
	Fn2377(m, 0, 8436108)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
l:
	h = N
p:
	i = g + h
	j = h + (c + e)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+18))))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(ap)
	k = h + 4
	if s&2147483644 != k {
		h = k
		goto p
	}
	O = g + k
	if L == 0 {
		w = O
		goto e
	}
	P = O
	Q = k
	goto m
}
func Fn2666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, y, b, z, A, B, C, n, o, D, E, h, F, G, i, p int32
	var H, q, I, r, J, s, K, L, c, N, O, P, Q, t, j, u int32
	var R, f, S, k, T, g, U, e, V, W, X, Y, Z, l, aa, v int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, w, am, x, an, ao int32
	_, _, _, _ = N, ad, ai, an
	d = 0
	y = m.G0
	b = y - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	Fn2376(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	C = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b+n))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	if B == 8 {
		goto f
	}
	o = 0
g:
	D = Fn9566(m, A, o, 8533331, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 29 <= uint32(h) {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	p = i - 16
	Fn2376(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = i - 8
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == 0 {
		goto i
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24309316
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = i - 12
	N = Fn2395(m, b+32, K, L, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[27])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto j
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	j = base.I32_extend16_s(t)
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if t&17 != 0 {
		f = d
		goto e
	}
	if j&2 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = R
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j < 0 {
		goto l
	}
	k = j >> 5
m:
	T = m.G0
	g = T - 2512
	m.G0 = g
	if c == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < U {
		goto b
	}
	if u == 0 {
		goto d
	}
	if 28 < uint32(h) {
		goto d
	}
	if f == 0 {
		goto d
	}
	if -2 < k {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
b:
	m.G0 = g + 2512
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[27])) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 0 {
		goto o
	}
	w = 8782683
p:
	Fn2384(m, p, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = s
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	an = Fn26714(m, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
a:
	return
f:
	o = l0 + n
	goto g
h:
	Fn2381(m, 1, 8782737)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	r = 0
	Fn11878(m, r, 8598123, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	x = 3
	goto q
j:
	w = 9174698
	goto p
k:
	f = b + 38
	goto e
l:
	k = S
	goto m
n:
	e = Fn12170(m, u, 23917656, 23894368, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+156))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Fn23097(m, g+76, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = Fn26701(m, g+12, f, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn23100(m, l, h, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+164))
	m.T0[ag].(func(*base.Module, int32, int32))(m, e, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn23095(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16
	goto b
}
func Fn2867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, K, c, L, s, t, N, n, O, P, u, Q, R, o, S, T int32
	var v, U, V, w, x, y, z, A, B, W, j, d, b, f, g, C int32
	var D, X, E, p, F, Y, q, G, H, r, Z, I, e, k, h, i int32
	var aa, J, ab, ac int32
	l = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	Fn2376(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto f
	}
	n = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto g
	}
	u = 1
	Q = Fn9553(m, n, c+12, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		w = n
		x = u
		goto h
	}
i:
	if t == 1 {
		goto d
	}
	o = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto j
	}
	v = 2
	U = Fn9553(m, o, c+8, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	w = o
	x = v
h:
	y = w
	z = x
	A = 9
k:
	B = 0
	Fn9530(m, A, z, B, B, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b < d {
		e = d
		goto b
	}
	if uint32(b) < 76 {
		f = 3
		g = 0
		goto c
	}
	if uint32(b) < 4096 {
		e = d
		goto b
	}
	if uint32(b) < 4123 {
		goto l
	}
	if uint32(b) < 8192 {
		e = d
		goto b
	}
	if b == 8192 {
		goto m
	}
	if uint32(b) < 12288 {
		e = d
		goto b
	}
	if b == 12288 {
		goto n
	}
	if uint32(b) < 16384 {
		e = d
		goto b
	}
	if uint32(b) < 16398 {
		goto o
	}
	if b&2147483646 != 28672 {
		e = d
		goto b
	}
	f = 251
	g = -28672
c:
	C = 0
	if j < C {
		k = C
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32((b+g)<<3+f<<2)+uint32(_consts[29])))
	X = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[30]))))
	if X <= j {
		e = d
		goto b
	}
	E = D + 24013761
	if j != 0 {
		goto q
	}
	r = E
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z != 0 {
		goto s
	}
	I = 0
t:
	e = I
b:
	k = e
p:
	if k != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	Fn2377(m, 0, 8826015)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
f:
	Fn9529(m, 1, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = l
	z = l
	A = s
	goto k
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	goto d
l:
	f = 157
	g = -4096
	goto c
m:
	f = 213
	g = -8192
	goto c
n:
	f = 217
	g = -12288
	goto c
o:
	f = 221
	g = -16384
	goto c
q:
	p = E
	F = j + 1
v:
	Y = Fn28022(m, p)
	a = m.M
	q = 1
	G = Y + p + q
	H = F - q
	if uint32(q) < uint32(H) {
		p = G
		F = H
		goto v
	}
	r = G
	goto r
s:
	I = r
	goto t
u:
	h = Fn28022(m, k)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	J = i + 16
	if h != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+J))) = uint8(ab)
	goto e
w:
	base.MemoryCopy(m, J, k, h)
	goto x
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, b, o, p, C, D, E, f, q, F, G, r, H, I, J int32
	var g, h, K, L, s, N, t, u, O, v, P, Q, R, i, d, S int32
	var T, w, U, j, k, V, x, W, X, y, Y, Z, z, aa, l, A int32
	var ab, ac, ad, n, B int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) < uint32(l2) {
		goto b
	}
	B = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	return 0
b:
	c = e
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 127 {
		goto e
	}
	if uint32(b) <= 2047 {
		goto f
	}
	if uint32(b) <= 65535 {
		goto g
	}
	if uint32(b) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(l+A) {
		goto j
	}
	if l != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
a:
	n = c + 4
	if uint32(n) < uint32(l2) {
		c = n
		goto d
	}
	B = n
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(C) < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
		D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(D+o))) = uint8(b)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(E) < uint32(f+2)) {
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		G = int32(uint32(b)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(G)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
		H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		I = b&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(r+H))) = uint8(I)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(J) < uint32(g+3)) {
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
		K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		L = int32(uint32(b)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(L)
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + h
		N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		t = 63
		u = 128
		O = int32(uint32(b)>>6)&t | u
		*(*uint8)(unsafe.Add(a, uint32(s+N))) = uint8(O)
		v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + h
		P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Q = b&t | u
		*(*uint8)(unsafe.Add(a, uint32(v+P))) = uint8(Q)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(R) < uint32(i+4)) {
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + d
		S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		T = int32(uint32(b)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(S+i))) = uint8(T)
		w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + d
		U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = 63
		k = 128
		V = int32(uint32(b)>>12)&j | k
		*(*uint8)(unsafe.Add(a, uint32(w+U))) = uint8(V)
		x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + d
		W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		X = int32(uint32(b)>>6)&j | k
		*(*uint8)(unsafe.Add(a, uint32(x+W))) = uint8(X)
		y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + d
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Z = b&j | k
		*(*uint8)(unsafe.Add(a, uint32(y+Y))) = uint8(Z)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
i:
	return 1
j:
	return 15
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+A, z, l)
	goto l
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, aN, d, aa, w, aO, aP, e, j, x, ab, ac, ad, ae, af, ag int32
	var ah, ai, aQ, y, aR, aS, aT, aU, k, f, g, l, z, o, n, p int32
	var aj, ak, b, A, q, al, am, B, c, an, ao, C, h, D, i, E int32
	var aV, aW, F, ap, aq, ar, r, s, aX, aY, aZ, G, a0, H, as, I int32
	var a1, at, J, K, a2, au, L, av, aw, ax, N, O, ay, a3, a4, az int32
	var a5, a6, aA, a7, a8, aB, a9, ba, aC, bb, bc, bd, be, aD, aE, aF int32
	var aG, bf, bg, P, Q, R, S, bh, bi, aH, T, U, V, aI, W, X int32
	var bj, bk, aJ, aK, Y, Z, bl, bm, bn, aL, t, aM, u int32
	v = 0
	aN = m.G0
	d = aN - 32
	m.G0 = d
	if l1 != 0 {
		goto p
	}
	aa = v
q:
	if aa == 0 {
		goto r
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aO != 34 {
		e = l0
		j = l1
		goto c
	}
	if uint32(l1) < 3 {
		e = l0
		j = l1
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-1))))
	if aP != 34 {
		e = l0
		j = l1
		goto c
	}
	e = l0 + 1
	j = l1 - 2
c:
	x = e + j
	ab = Fn28008(m, e, 44, j)
	a = m.M
	if ab == 0 {
		goto s
	}
	ac = 1
	ad = ab
t:
	ae = 1
	af = ac + ae
	ag = ad + ae
	ah = Fn28008(m, ag, 44, x-ag)
	a = m.M
	if ah != 0 {
		ac = af
		ad = ah
		goto t
	}
	ai = af
u:
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	y = ai + aQ
	if l4 != 0 {
		goto v
	}
	aT = Fn9498(m, y, 4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = aT
w:
	f = e
	g = k
	l = v
	z = v
x:
	o = Fn28008(m, f, 44, x-f)
	a = m.M
	if o != 0 {
		goto y
	}
	n = x
z:
	if uint32(n) <= uint32(f) {
		b = f
		goto g
	}
	p = f
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(aj != 32)&base.B2i32(aj != 9) != 0 {
		b = p
		goto g
	}
	ak = p + 1
	if ak != n {
		p = ak
		goto A
	}
	b = n
g:
	A = n - 1
	if uint32(A) <= uint32(b) {
		B = A
		goto h
	}
	q = A
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(al != 32)&base.B2i32(al != 9) != 0 {
		B = q
		goto h
	}
	am = q - 1
	if uint32(b) < uint32(am) {
		q = am
		goto B
	}
	B = b
h:
	c = B - b + 1
	if c != 4 {
		goto i
	}
	an = 8632298
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto C
	}
	ar = an
D:
	r = ar
	s = 0
d:
	aX = Fn27873(m, s)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aZ = Fn27873(m, aY)
	a = m.M
	if aX-aZ != 0 {
		goto i
	}
	if z != 0 {
		N = g
		O = l
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G == 0 {
		N = g
		O = l
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	H = a0
	as = G
	I = g
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	if at == 0 {
		goto F
	}
	J = at
	K = 25488420
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == a1 {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if au != 0 {
		J = au
		K = K + 4
		goto G
	}
	L = 0
k:
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	av = 4
	aw = I + av
	ax = as - 1
	if ax != 0 {
		H = H + av
		as = ax
		I = aw
		goto E
	}
	N = aw
	O = G + l
j:
	aL = N
	t = O
	aM = 1
I:
	if o != 0 {
		goto J
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	u = 0
e:
	m.G0 = d + 32
	return u
p:
	aa = l0
	goto q
r:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	u = w
	goto e
s:
	ai = 1
	goto u
v:
	aR = Fn9519(m, y, 4)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		k = aR
		goto w
	}
a:
	return 0
y:
	n = o
	goto z
i:
	ay = c - 2
	if 21 < uint32(ay) {
		goto b
	}
	switch ay {
	case 0:
		aC = c
		goto K
	case 1, 2:
		aB = c
		goto L
	case 3:
		aA = c
		goto M
	case 4:
		az = c
		goto N
	default:
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[34]))))
	az = c + a4
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[34]))))
	aA = az + a6
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[34]))))
	aB = aA + a8
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[34]))))
	aC = aB + ba
K:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[34]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[34]))))
	aD = bc + (aC + be)
	if 108 < uint32(aD) {
		goto b
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(aD)+uint32(_consts[35]))))
	if aE < 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[33])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bf = Fn28022(m, aG)
	a = m.M
	if bf != c {
		goto b
	}
	bg = Fn28023(m, aG, b, c)
	a = m.M
	if bg == 0 {
		Y = aF
		goto m
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[33]))
	if P != 0 {
		goto O
	}
P:
	Y = 0
m:
	Z = Y
Q:
	if Z == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aL = g + 4
	t = l + 1
	aM = z
	goto I
C:
	C = b + 1
	h = an
	D = 3
	i = ao
S:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 0 {
		r = h
		s = i
		goto d
	}
	if D == 0 {
		r = h
		s = i
		goto d
	}
	if i != E {
		goto T
	}
U:
	F = 1
	ap = h + F
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aq != 0 {
		C = C + F
		h = ap
		D = D - F
		i = aq
		goto S
	}
	ar = ap
	goto D
T:
	aV = Fn27873(m, i)
	a = m.M
	aW = Fn27873(m, E)
	a = m.M
	if aV != aW {
		r = h
		s = i
		goto d
	}
	goto U
F:
	L = 0
	goto k
H:
	L = J
	goto k
O:
	Q = P
	R = 25488420
V:
	S = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if S == 0 {
		goto n
	}
	bh = Fn28022(m, S)
	a = m.M
	if bh != c {
		goto n
	}
	bi = Fn28023(m, S, b, c)
	a = m.M
	if bi == 0 {
		Y = Q
		goto m
	}
n:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if aH != 0 {
		Q = aH
		R = R + 4
		goto V
	}
	T = 25488416
	U = P
W:
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if aI == 0 {
		goto f
	}
	W = aI
	X = V + 4
X:
	bj = Fn28022(m, W)
	a = m.M
	if bj != c {
		goto o
	}
	bk = Fn28023(m, b, W, c)
	a = m.M
	if bk != 0 {
		goto o
	}
	Z = U
	goto Q
f:
	aK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aK != 0 {
		T = T + 4
		U = aK
		goto W
	}
	goto P
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aJ != 0 {
		W = aJ
		X = X + 4
		goto X
	}
	goto f
R:
	if l5 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn9538(m, l5, 9274972, d+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
Z:
	if l4 != 0 {
		goto aa
	}
	Fn9443(m, k)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	u = -1
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn8929(m, 8755001, 2, 9274960, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto Z
aa:
	Fn28045(m, k)
	a = m.M
	u = -1
	goto e
J:
	if uint32(t) < uint32(y) {
		f = o + 1
		g = aL
		l = t
		z = aM
		goto x
	}
	goto l
	goto l
}
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, e, q, D, r, s, af, t, h, i, E, F, G, H, I, J int32
	var u, ag, ah, K, L, v, j, N, O, w, P, f, Q, k, R, S int32
	var T, x, U, V, ai, d, W, l, aj, ak, al, am, X, Y, y, z int32
	var A, B, Z, g, c, C, n, an, b, ao, aa, ap, aq, ar, as, ab int32
	var ac, at, au, ad, o, p, av int32
	ae = m.G0
	e = ae - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = 3
	r = q << (uint(D) % 32) & 24
	s = int32(uint32(r)>>(uint(D)%32)) + l1
	if uint32(s) < 165191048 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 223338299418
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	Fn11874(m, 1, 9229755, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = base.I32_div_u_s(s*26+52, int32(19))
	t = af + 2
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h-i) < uint32(t) {
		goto e
	}
	v = i
	j = h
f:
	N = int32(uint32(q) >> 8)
	O = q & 252
	if l1 != 0 {
		goto g
	}
	g = v
	c = N
	C = O
	n = r
h:
	if l3 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	if 73 <= uint32(C) {
		goto i
	}
	b = g
j:
	if n == 8 {
		goto k
	}
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c<<2&60)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(as)
	ab = 4
	ac = 63
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(ab)%32))&ac)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&ac)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	o = b + ab
	p = j
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	m.G0 = e + 16
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = 1
	G = h - E - 16
	H = int32(uint32(G) >> (uint(F) % 32))
	if uint32(t) < uint32(H) {
		goto l
	}
	I = t
m:
	J = I + G
	u = Fn9507(m, E, F, J, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if u == 0 {
		o = i
		p = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	K = 16
	L = u + K
	v = L + (i - ah) - K
	j = L + J
	goto f
l:
	I = H
	goto m
b:
	return
g:
	w = l0
	P = l1
	f = v
	Q = N
	k = O
	R = r
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = 8
	x = Q << (uint(T) % 32)
	U = S | x
	V = R + T
	if V == 24 {
		goto o
	}
	y = f
	z = U
	A = k
	B = V
p:
	Z = P - 1
	if Z != 0 {
		w = w + 4
		P = Z
		f = y
		Q = z
		k = A
		R = B
		goto n
	}
	g = y
	c = z
	C = A
	n = B
	goto h
o:
	if 73 <= uint32(k) {
		goto q
	}
	d = f
	W = k
r:
	l = 63
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(S&l)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>6)&l)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>12)&l)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>18)&l)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(am)
	X = 4
	Y = 0
	y = d + X
	z = Y
	A = W + X
	B = Y
	goto p
q:
	ai = 2573
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ai)
	d = f + 2
	W = 0
	goto r
c:
	ad = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32(n)>>(uint(ad)%32))&ad | C&-4 | c<<8
	o = g
	p = j
	goto a
i:
	an = 2573
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(an)
	b = g + 2
	goto j
k:
	ao = 15677
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ao)
	aa = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c<<(uint(aa)%32)&48)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>2)&63)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	o = b + aa
	p = j
	goto a
}
func Fn4218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, q, R, i, b, S, r, s, T, j, t, u, U, k, v int32
	var V, W, w, x, X, y, Y, g, Z, l, aa, ab, z, ac, ad, A int32
	var n, B, ae, af, ag, ah, ai, aj, o, C, ak, p, D, E, F, al int32
	var G, H, am, I, an, e, h, ao, J, ap, K, aq, f, ar, as, L int32
	var at, c, au, av, N, aw, ax, ay, az, aA, aB, O, d int32
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P != 2 {
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ah&128 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+264)))
	if aj != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	if o == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if C <= 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ak
	D = C
j:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l0) < uint32(F) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(F+al) <= uint32(l0) {
		goto e
	}
	H = 1
k:
	if H == 0 {
		goto c
	}
	Fn4236(m, l0, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return l0
b:
	return d
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Q&2 == 0 {
		goto l
	}
	q = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	i = R
n:
	if i != 0 {
		d = i
		goto b
	}
	b = Fn4231(m, l0, 92)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto f
	}
	s = Fn11333(m, 25545976, base.I32_rotl(r, int32(29)))
	a = m.M
	if s == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	j = T
p:
	if j != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t == 0 {
		goto g
	}
	u = Fn11333(m, 25545976, base.I32_rotl(t, int32(29)))
	a = m.M
	if u == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	k = U
t:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto f
	}
	if v != l1 {
		d = b
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if V&16 != 0 {
		d = b
		goto b
	}
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if W&4 != 0 {
		goto u
	}
	af = Fn11886(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	return b
l:
	return l0
m:
	i = 0
	goto n
a:
	return 0
o:
	j = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	goto r
s:
	k = 0
	goto t
u:
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(w) < uint32(x) {
		goto v
	}
	y = x + 4096
	*(*int32)(unsafe.Add(a, _consts[40])) = y
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	g = Fn9441(m, (Y+y)<<2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[43])) = g + ac<<2 - 1
	ad = *(*int32)(unsafe.Add(a, _consts[39]))
	A = g
	n = ad
y:
	B = A + n&4095<<2
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = n + 1
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B - ae
	return b
v:
	X = *(*int32)(unsafe.Add(a, _consts[42]))
	A = X
	n = w
	goto y
w:
	aa = *(*int32)(unsafe.Add(a, _consts[40]))
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	z = (aa+ab)<<2 - 16384
	if z != 0 {
		goto z
	}
A:
	Fn28045(m, l)
	a = m.M
	goto x
z:
	base.MemoryCopy(m, g+16384, l, z)
	goto A
c:
	I = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if I == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	e = an
C:
	if e != 0 {
		goto D
	}
	c = Fn4231(m, l0, 156)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn4222(m, c, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N&128 == 0 {
		d = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw | 128
	if N&8 != 0 {
		goto E
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	d = c
	goto b
d:
	H = 0
	goto k
e:
	G = D - 1
	if G != 0 {
		p = p + 4
		D = G
		goto j
	}
	goto d
B:
	e = 0
	goto C
D:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	Fn9443(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	K = Fn11333(m, 25545976, base.I32_rotl(e+8, int32(29)))
	a = m.M
	if K == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	f = aq
G:
	if f == 0 {
		d = e
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	L = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		d = e
		goto b
	}
	Fn9443(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return e
F:
	f = 0
	goto G
E:
	ax = Fn11886(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if az == 0 {
		d = c
		goto b
	}
	aA = Fn11886(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aA
	return c
}
func Fn4467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, R, b, S, T, U, v, d, V, W, X, Y, w, x, y, Z int32
	var aa, ab, e, ac, ad, ae, k, af, ag, ah, ai, l, aj, ak, n, z int32
	var al, A, B, C, o, f, h, i, D, E, F, g, j, G, H, I int32
	var am, J, an, p, q, K, ao, L, N, ap, aq, ar, as, r, at, au int32
	var av, aw, ax, ay, c, az, aA, O, aB, aC, aD, aE, s, aF, aG, aH int32
	var P, aI, aJ, aK, aL, t, aM, aN int32
	var Q int64
	_, _ = an, ap
	u = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 32
	T = Fn9565(m, S, 8709994, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(v-8)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if V == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto j
	}
	y = w
k:
	if uint32(y-5) <= 4294967292 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa < 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = Fn27161(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Fn27173(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak == 0 {
		c = l
		goto d
	}
	if l != 0 {
		c = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+512))
	if z == -1 {
		goto p
	}
	A = z
q:
	B = A
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 12289
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	o = b + 40
	f = 1
	h = o
	i = 1
s:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= D {
		goto t
	}
	if uint32(i) < uint32(f) {
		goto e
	}
u:
	ap = Fn12033(m, o, f, C)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = Fn27161(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = Fn27173(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
d:
	if c == 0 {
		goto w
	}
	az = Fn11261(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(O-3) <= 1 {
		goto x
	}
	P = O
y:
	switch P - 2 {
	case 0, 2:
		goto z
	default:
	}
c:
	Fn28045(m, c)
	a = m.M
b:
	m.G0 = b + 48
	return
a:
	return
i:
	W = *(*int32)(unsafe.Add(a, uint32(v)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+38)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	y = x
	goto k
l:
	Fn9538(m, 1, 9077043, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	k = 0
	Fn4470(m, d, k, 7, k, k, 8979600, 1290)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn28015(m, d+32, 9211274)
	a = m.M
	if ag != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn4332(m, d, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto B
o:
	B = -1
	goto r
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)+332))
	A = al
	goto q
e:
	h = h + 8
	i = i + 1
	goto s
g:
	if E == F {
		goto u
	}
	g = Fn28044(m, 8)
	a = m.M
	if g != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	goto f
t:
	E = Fn12040(m, D)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) <= uint32(i) {
		goto g
	}
	if E != F {
		goto g
	}
	goto e
C:
	j = 0
	G = f
D:
	H = j + g
	Q = *(*int64)(unsafe.Add(a, uint32(o+j)))
	*(*int64)(unsafe.Add(a, uint32(H))) = Q
	I = base.I32_wrap_i64(Q)
	if 0 <= I {
		goto E
	}
F:
	J = G - 1
	if J != 0 {
		j = j + 8
		G = J
		goto D
	}
	an = Fn12033(m, g, f, C)
	a = m.M
	p = g + 6
	q = b + 46
	K = 1
G:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ao)
	L = 8
	N = K - 1
	if N != 0 {
		p = p + L
		q = q + L
		K = N
		goto G
	}
	Fn28045(m, g)
	a = m.M
	goto f
E:
	am = Fn12040(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	goto F
v:
	r = 0
	Fn4470(m, d, r, 7, r, r, 8979600, 1300)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn28015(m, d+32, 9211274)
	a = m.M
	if au != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	Fn4332(m, d, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto I
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9582(m, l1, 8849590, 7, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn9577(m, l1, 8891283, 3, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM == 0 {
		goto c
	}
	Fn9582(m, l1, 8938281, 7, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
x:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9589(m, l1, 0, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn9585(m, l1, 1, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF == 0 {
		goto h
	}
	Fn9589(m, l1, 2, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = aH
	goto y
}
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, g, B, j, k, h, C, D, l, E, n, F, G, H, I int32
	var o, e, p, J, d, K, c, L, q, r, N, O, P, Q, R, S int32
	var T, U, V, f, W, X, s, Y, Z, i, aa, ab, ac, ad, ae, af int32
	var ag, ah, t, u, ai, aj, ak, al, am, v, w, an, x, ao, ap, aq int32
	var ar, as, y, at, au, av, aw, ax int32
	var z, ay, az int64
	_, _, _, _, _, _, _, _, _ = F, K, N, R, ac, ag, am, ar, au
	A = m.G0
	b = A - 208
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	j = base.B2i32(B == 47)
	k = g - j
	if uint32(k) < 5 {
		goto c
	}
	h = l1 + 16 + j
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if C^1634234414|(D^114) != 0 {
		goto c
	}
	if k == 5 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if l == 92 {
		goto e
	}
	if l != 47 {
		goto c
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	n = 0
	F = Fn10008(m, E, n, 8396648, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 208
	return
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = 16
	e = l1 + o
	p = 0
	J = m.G0
	d = J - o
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	z = 1000000000
	K = Fn27780(m, p, z, d+8)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(d)+8))
	az = base.I64_div_u_s(ay, z)
	m.G0 = d + 16
	c = Fn4891(m, I, e, g, 8994876, p, b+204, base.I32_wrap_i64(az))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+106)))
	if U&8 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if l2 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[46]))
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	i = Fn11512(m, l3, 8702188, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	ab = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = Fn10008(m, ab, 0, 8632884, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn4821(m, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if r != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	R = Fn10008(m, q, 0, 8909552, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	N = Fn10008(m, q, 0, 8575795, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != ao {
		goto l
	}
m:
	Fn4821(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = Fn4823(m, aq, b+204)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	au = Fn10008(m, at, 0, 8580673, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9443(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
d:
	am = 25494704
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = v & 511
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = an & (v ^ -1)
	goto f
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = Fn9258(m, i, af, -1, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ai = Fn9247(m, i, b+56)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = al & 511
	goto f
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	W = Fn9245(m, V, l2+16, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != f {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto m
}
func Fn5263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, N, c, l, v, O, P, w, n, Q, R, S, T, U, b, V int32
	var W, X, Y, Z, aa, x, ab, d, h, ac, y, ad, z, ae, af, ag int32
	var o, A, ah, ai, aj, ak, B, C, al, am, i, an, D, E, p, e int32
	var q, g, F, r, G, H, j, k, I, J, ao, ap, s, aq, ar, f int32
	var as, at, K, au, t, av, L, aw int32
	_, _ = W, al
	u = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == u {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if P&8 == 0 {
		goto h
	}
	w = 10
i:
	n = 0
	Fn9530(m, w, l, n, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	R = Fn5312(m, l0+48, l, c+4, c+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if T == 8 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, _consts[50]))
	W = Fn9987(m, V, 8413250, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	v = 1
	Fn9529(m, v, -1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		w = v
		goto i
	}
a:
	return
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ac&2 != 0 {
		goto o
	}
	ah = Fn5451(m, b, h, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= ah {
		goto e
	}
	Fn9443(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	Y = Fn5550(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 <= Y {
		goto n
	}
	Fn5017(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(U-8)))
	if b != 0 {
		goto p
	}
	goto k
l:
	Fn9443(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
e:
	Fn9443(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if B == 0 {
		goto q
	}
	if B&2 != 0 {
		goto f
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y != 0 {
		goto t
	}
u:
	Fn11750(m, b+136, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = ag
	A = af
v:
	if d != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + o
	goto e
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+144))
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(ad-z) {
		o = z
		A = y
		goto v
	}
	goto u
w:
	base.MemoryCopy(m, o+A, h, d)
	goto x
q:
	C = 0
	al = Fn5559(m, l0, l1, b, C, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	s = Fn5554(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 3825
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(ar)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if as != 10 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if L&65280 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
	goto b
r:
	D = 9123169
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E == 0 {
		goto z
	}
	p = i + 1
	e = D
	q = 6
	g = E
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != F {
		j = e
		k = g
		goto c
	}
	if F == 0 {
		j = e
		k = g
		goto c
	}
	if q == 0 {
		j = e
		k = g
		goto c
	}
	r = 1
	G = e + r
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 0 {
		p = p + r
		e = G
		q = q - r
		g = H
		goto A
	}
	j = G
	k = 0
c:
	I = j
	J = k
B:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Fn9443(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if J-ao == 0 {
		goto f
	}
	goto s
z:
	I = D
	J = 0
	goto B
y:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if K&65280 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
	goto b
}
func Fn5392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, bh, ar, as, d, bi, bj, b, at, bk, bl, e, bm, au, av, P int32
	var Q, aw, bn, ax, bo, ay, R, az, S, bp, bq, T, f, aA, br, aB int32
	var bs, bt, bu, aC, U, aD, V, i, j, W, bv, bw, aE, aF, aG, z int32
	var A, bx, by, bz, aH, X, aI, Y, k, l, Z, bA, bB, aJ, aK, aL int32
	var B, C, bC, bD, bE, aM, bF, n, bG, bH, bI, bJ, aN, bK, g, o int32
	var aO, aa, aP, ab, p, q, ac, bL, bM, aQ, aR, aS, D, E, bN, bO int32
	var bP, aT, ad, aU, ae, r, s, af, bQ, bR, aV, aW, aX, F, G, bS int32
	var bT, bU, aY, ag, aZ, ah, t, u, ai, bV, bW, a0, a1, a2, H, I int32
	var bX, bY, bZ, a3, aj, a4, ak, v, w, al, b0, b1, a5, a6, a7, J int32
	var K, b2, b3, b4, a8, am, a9, an, x, y, ao, b5, b6, ba, bb, bc int32
	var L, N, b7, b8, b9, bd, ap, ca, cb, cc, cd, be, ce, O, h, bf int32
	var cf, bg, cg, c int32
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aq != 0 {
		goto v
	}
w:
	ap = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ca == ap {
		c = ap
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cb != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cc != 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cd == 0 {
		c = ap
		goto b
	}
k:
	be = 0
	Fn8929(m, be, 2, 9092611, be)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	O = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h == 0 {
		c = O
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bf&64 != 0 {
		c = O
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = cf - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		c = O
		goto b
	}
	if bf&128 != 0 {
		goto x
	}
	Fn9443(m, h)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	c = O
b:
	return c
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 0
	as = aq
	d = bh
y:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi&4 != 0 {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = bj
	at = d + 24
A:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch bk {
	case 0:
		goto a
	default:
		e = d
	case 10:
		goto B
	}
C:
	if b != 0 {
		goto D
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bK != 6 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	o = g + 16
	aO = 8878576
	aa = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP == aa {
		D = aO
		E = aa
		goto d
	}
	ab = g + 17
	p = aO
	q = aP
E:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		goto F
	}
	if q == ac {
		goto l
	}
	bL = Fn27873(m, q)
	a = m.M
	bM = Fn27873(m, ac)
	a = m.M
	if bL == bM {
		goto l
	}
	D = p
	E = q
d:
	bN = Fn27873(m, E)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bP = Fn27873(m, bO)
	a = m.M
	if bN-bP == 0 {
		goto G
	}
	aT = 8443400
	ad = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aU == ad {
		F = aT
		G = ad
		goto e
	}
	ae = g + 17
	r = aT
	s = aU
H:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af == 0 {
		goto I
	}
	if s == af {
		goto m
	}
	bQ = Fn27873(m, s)
	a = m.M
	bR = Fn27873(m, af)
	a = m.M
	if bQ == bR {
		goto m
	}
	F = r
	G = s
e:
	bS = Fn27873(m, G)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bU = Fn27873(m, bT)
	a = m.M
	if bS-bU == 0 {
		goto J
	}
	aY = 8740584
	ag = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aZ == ag {
		H = aY
		I = ag
		goto f
	}
	ah = g + 17
	t = aY
	u = aZ
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ai == 0 {
		goto L
	}
	if u == ai {
		goto n
	}
	bV = Fn27873(m, u)
	a = m.M
	bW = Fn27873(m, ai)
	a = m.M
	if bV == bW {
		goto n
	}
	H = t
	I = u
f:
	bX = Fn27873(m, I)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bZ = Fn27873(m, bY)
	a = m.M
	if bX-bZ == 0 {
		goto M
	}
	a3 = 8963719
	aj = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a4 == aj {
		J = a3
		K = aj
		goto g
	}
	ak = g + 17
	v = a3
	w = a4
N:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if al == 0 {
		goto O
	}
	if w == al {
		goto o
	}
	b0 = Fn27873(m, w)
	a = m.M
	b1 = Fn27873(m, al)
	a = m.M
	if b0 == b1 {
		goto o
	}
	J = v
	K = w
g:
	b2 = Fn27873(m, K)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	b4 = Fn27873(m, b3)
	a = m.M
	if b2-b4 == 0 {
		goto P
	}
	a8 = 8963688
	am = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a9 == am {
		L = a8
		N = am
		goto h
	}
	an = g + 17
	x = a8
	y = a9
Q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 0 {
		goto R
	}
	if y == ao {
		goto p
	}
	b5 = Fn27873(m, y)
	a = m.M
	b6 = Fn27873(m, ao)
	a = m.M
	if b5 == b6 {
		goto p
	}
	L = x
	N = y
h:
	b7 = Fn27873(m, N)
	a = m.M
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b9 = Fn27873(m, b8)
	a = m.M
	if b7-b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
a:
	bd = as - 1
	if bd != 0 {
		ar = b
		as = bd
		d = at
		goto y
	}
	goto w
z:
	b = ar
	at = d + 16
	goto A
B:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bl + 8
	goto C
D:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bm != 5 {
		goto q
	}
	au = b + 16
	av = 9024139
	if au == av {
		goto S
	}
	P = au
	Q = av
	aw = 5
T:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[25]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[25]))))
	if ax == ay {
		goto U
	}
	S = ax - ay
r:
	if S != 0 {
		goto q
	}
	bp = Fn5393(m, e, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if bp != -1 {
		goto a
	}
	T = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f == 0 {
		c = T
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA&64 != 0 {
		c = T
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = br - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		c = T
		goto b
	}
	if aA&128 != 0 {
		goto V
	}
	Fn9443(m, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	return -1
q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch bu - 5 {
	case 0:
		goto W
	default:
		goto a
	case 4:
		goto X
	}
S:
	S = 0
	goto r
Y:
	S = 0
	goto r
U:
	R = 1
	az = aw - R
	if az != 0 {
		P = P + R
		Q = Q + R
		aw = az
		goto T
	}
	goto Y
c:
	return 0
V:
	Fn28045(m, f)
	a = m.M
	return -1
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aM
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bF == 6 {
		goto Z
	}
	bI = Fn11655(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	aN = bI
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aN
	goto a
X:
	aH = 8443409
	X = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if aI == X {
		B = aH
		C = X
		goto i
	}
	Y = b + 17
	k = aH
	l = aI
ab:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		goto ac
	}
	if l == Z {
		goto t
	}
	bA = Fn27873(m, l)
	a = m.M
	bB = Fn27873(m, Z)
	a = m.M
	if bA == bB {
		goto t
	}
	B = k
	C = l
i:
	bC = Fn27873(m, C)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bE = Fn27873(m, bD)
	a = m.M
	if bC-bE != 0 {
		goto a
	}
	aM = 2
	goto s
W:
	aC = 8806622
	U = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if aD == U {
		z = aC
		A = U
		goto j
	}
	V = b + 17
	i = aC
	j = aD
ad:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if W == 0 {
		goto ae
	}
	if j == W {
		goto u
	}
	bv = Fn27873(m, j)
	a = m.M
	bw = Fn27873(m, W)
	a = m.M
	if bv == bw {
		goto u
	}
	z = i
	A = j
j:
	bx = Fn27873(m, A)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bz = Fn27873(m, by)
	a = m.M
	if bx-bz != 0 {
		goto a
	}
	aM = 1
	goto s
af:
	z = aF
	A = U
	goto j
ae:
	z = i
	A = j
	goto j
u:
	aE = 1
	aF = i + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aG != 0 {
		V = V + aE
		i = aF
		j = aG
		goto ad
	}
	goto af
ag:
	B = aK
	C = X
	goto i
ac:
	B = k
	C = l
	goto i
t:
	aJ = 1
	aK = k + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aL != 0 {
		Y = Y + aJ
		k = aK
		l = aL
		goto ab
	}
	goto ag
Z:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bG&64 != 0 {
		aN = n
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bH + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	goto a
ah:
	D = aR
	E = aa
	goto d
F:
	D = p
	E = q
	goto d
l:
	aQ = 1
	aR = p + aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aS != 0 {
		ab = ab + aQ
		p = aR
		q = aS
		goto E
	}
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
ai:
	F = aW
	G = ad
	goto e
I:
	F = r
	G = s
	goto e
m:
	aV = 1
	aW = r + aV
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aX != 0 {
		ae = ae + aV
		r = aW
		s = aX
		goto H
	}
	goto ai
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	goto a
aj:
	H = a1
	I = ag
	goto f
L:
	H = t
	I = u
	goto f
n:
	a0 = 1
	a1 = t + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a2 != 0 {
		ah = ah + a0
		t = a1
		u = a2
		goto K
	}
	goto aj
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
ak:
	J = a6
	K = aj
	goto g
O:
	J = v
	K = w
	goto g
o:
	a5 = 1
	a6 = v + a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a7 != 0 {
		ak = ak + a5
		v = a6
		w = a7
		goto N
	}
	goto ak
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	goto a
al:
	L = bb
	N = am
	goto h
R:
	L = x
	N = y
	goto h
p:
	ba = 1
	bb = x + ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bc != 0 {
		an = an + ba
		x = bb
		y = bc
		goto Q
	}
	goto al
x:
	Fn28045(m, h)
	a = m.M
	return -1
}
func Fn5394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, az, b, aA, H, aB, aC, I, aD, aE, aF, aG, aH, aI, aJ, J int32
	var aK, aL, K, L, N, O, P, aM, aN, aO, aP, f, c, s, k, aQ int32
	var Q, g, R, d, aR, S, T, l, U, t, u, aS, aT, V, n, W int32
	var aU, v, X, Y, Z, aa, w, aV, ab, aW, ac, o, ad, x, y, aX int32
	var aY, ae, p, af, aZ, z, ag, ah, ai, aj, A, a0, ak, a1, al, am int32
	var B, an, C, D, a2, ao, q, ap, aq, E, a3, a4, F, ar, as, G int32
	var a5, at, a6, e, a7, au, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, h, av, bl, aw, bm, ax, bn, bo, ay, bp, bq, br, bs int32
	var bt, r int32
	var i int64
	var bu float64
	j = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+102)) = uint16(j)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 124
	H = -1
	aB = Fn9565(m, aA, 8994922, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		r = H
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = Fn5392(m, aD, b+56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == -1 {
		r = H
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aL != 0 {
		goto i
	}
	K = J
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L != 0 {
		goto k
	}
	N = 0
l:
	O = aG + (aH + aI) + base.B2i32(aJ != J) + K + N + 4
	P = base.B2i32(L != 0)
m:
	aM = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+40, O, l2, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn5478(m, l1, b+124, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l5 != 0 {
		goto n
	}
	au = 0
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5446(m, b+40, a8, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5446(m, b+40, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+88))
	Fn5481(m, b+40, base.I32_trunc_sat_f64_s(bu))
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5446(m, b+40, bf, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn5390(m, l1, b+40, au, b+56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aO != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av&64 != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = bl - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto c
	}
	if av&128 != 0 {
		goto r
	}
	Fn9443(m, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	ax = 0
	if base.B2i32(l5 == ax)|base.B2i32(P == ax) != 0 {
		goto f
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+102)))
	if bn == bo {
		goto f
	}
	ay = 0
	Fn8929(m, ay, 2, 8454653, ay)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	r = -1
e:
	m.G0 = b + 128
	return r
a:
	return 0
h:
	O = 4
	P = j
	goto m
i:
	K = aK | 2
	goto j
k:
	N = 2
	goto l
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = 0
	if c <= s {
		g = s
		goto g
	}
	k = s
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	if aQ == 123 {
		g = k
		goto g
	}
	Q = k + 1
	if c != Q {
		k = Q
		goto s
	}
t:
	if c <= 0 {
		goto u
	}
	T = 0
	if c != 1 {
		goto v
	}
	aa = f
	w = T
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = 8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((aV^int32(uint32(w&65280)>>(uint(ab)%32)))<<1)+uint32(_consts[51]))))
	e = aW ^ w<<(uint(ab)%32)
b:
	a7 = e & 16383
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(a7)
	au = b + 102
	goto o
x:
	if d <= 0 {
		goto y
	}
	al = f + g
	am = 0
	if d != 1 {
		goto z
	}
	as = al
	G = am
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	at = 8
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32((a5^int32(uint32(G&65280)>>(uint(at)%32)))<<1)+uint32(_consts[51]))))
	e = a6 ^ G<<(uint(at)%32)
	goto b
d:
	if c <= 0 {
		goto B
	}
	ac = 0
	if c != 1 {
		goto C
	}
	aj = f
	A = ac
D:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = 8
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32((a0^int32(uint32(A&65280)>>(uint(ak)%32)))<<1)+uint32(_consts[51]))))
	e = a1 ^ A<<(uint(ak)%32)
	goto b
E:
	if g^-1+c == d {
		goto d
	}
	if d != 0 {
		goto x
	}
	goto d
g:
	if c == g {
		goto t
	}
	R = g + 1
	if c <= R {
		goto d
	}
	d = 0
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+(f+R)))))
	if aR == 125 {
		goto E
	}
	S = d + 1
	if g^-1+c != S {
		d = S
		goto F
	}
	goto d
u:
	e = 0
	goto b
v:
	l = f
	U = c & 2147483646
	t = T
G:
	u = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	V = 65280
	n = 8
	W = int32(*(*uint16)(unsafe.Add(a, uint32((aT^int32(uint32(t&V)>>(uint(n)%32)))<<(uint(u)%32))+uint32(_consts[51]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32((W^t<<(uint(n)%32))&V)>>(uint(n)%32)))<<(uint(u)%32))+uint32(_consts[51]))))
	v = aU ^ W<<(uint(n)%32)
	X = 2
	Y = l + X
	Z = U - X
	if Z != 0 {
		l = Y
		U = Z
		t = v
		goto G
	}
	if c&1 == 0 {
		e = v
		goto b
	}
	aa = Y
	w = v
	goto w
B:
	e = 0
	goto b
C:
	o = f
	ad = c & 2147483646
	x = ac
H:
	y = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o+y))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ae = 65280
	p = 8
	af = int32(*(*uint16)(unsafe.Add(a, uint32((aY^int32(uint32(x&ae)>>(uint(p)%32)))<<(uint(y)%32))+uint32(_consts[51]))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32((aX^int32(uint32((af^x<<(uint(p)%32))&ae)>>(uint(p)%32)))<<(uint(y)%32))+uint32(_consts[51]))))
	z = aZ ^ af<<(uint(p)%32)
	ag = 2
	ah = o + ag
	ai = ad - ag
	if ai != 0 {
		o = ah
		ad = ai
		x = z
		goto H
	}
	if c&1 == 0 {
		e = z
		goto b
	}
	aj = ah
	A = z
	goto D
y:
	e = 0
	goto b
z:
	B = al
	an = d & 2147483646
	C = am
I:
	D = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	ao = 65280
	q = 8
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((a2^int32(uint32(C&ao)>>(uint(q)%32)))<<(uint(D)%32))+uint32(_consts[51]))))
	aq = 2
	E = B + aq
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ap^C<<(uint(q)%32))&ao)>>(uint(q)%32))^a3)<<(uint(D)%32))+uint32(_consts[51]))))
	F = a4 ^ ap<<(uint(q)%32)
	ar = an - aq
	if ar != 0 {
		B = E
		an = ar
		C = F
		goto I
	}
	if d&1 == 0 {
		e = F
		goto b
	}
	as = E
	G = F
	goto A
p:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9443(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto q
r:
	Fn28045(m, h)
	a = m.M
	goto c
f:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bt
	r = 0
	goto e
}
func Fn5843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, j, d, v, w, k, x, y, z, A, B, C, D, E int32
	var l, F, n, G, H, I, o, J, K, p, L, q, N, O, g, P int32
	var Q, R, S, T, U, r, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av int32
	var s, f, aw, h, t, i, ax, u int64
	_, _, _ = y, aa, ai
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	d = j - 83312
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v)+120)))
	k = base.B2i32(w != 1)
	*(*uint16)(unsafe.Add(a, uint32(j-83304))) = uint16(k)
	if k == e {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -16
	B = Fn9565(m, A, 8719982, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = Fn5570(m, D, c+-25)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	l = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if F == l {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+152)))
	if G&2 != 0 {
		goto h
	}
	o = l
i:
	f = s
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 7 {
		goto k
	}
	t = f
l:
	g = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = Fn5326(m, c+-4, g, g, g, t, P, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = Fn5842(m, d, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r < 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = Fn5932(m, d, r, W, S)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto n
	}
	ae = Fn5963(m, l1, d, 0, c+-40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	ai = Fn9987(m, ah, 8852080, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[52]))
	y = Fn9987(m, x, 8855245, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	H = Fn5478(m, n, c+-8, c+-12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = base.B2i32(H == 0)
	goto i
q:
	if o == 0 {
		goto r
	}
	u = i
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5569(m, au, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if K == 0 {
		h = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		h = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	h = aw
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	t = h
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = Fn9987(m, Z, 8852053, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+152))
	if ap&1 == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if ar == 0 {
		f = i
		goto j
	}
d:
	goto q
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag == 7 {
		goto t
	}
	goto p
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = ax
	goto s
}
func Fn5877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, C, b, d, D, n, E, g, F, G, o, H, I, h, J, K int32
	var p, L, N, i, q, O, r, P, Q, j, k, s, t, u, v, R int32
	var S, w, T, U, x, V, e, l, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, y, am, an, ao, ap, c, aq, ar int32
	var as, z, at, A, au, B, av int32
	_ = ak
	f = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 4 {
		goto g
	}
	g = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto h
	}
	o = 2
	H = Fn9553(m, g, b+28, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = g
		k = o
		goto c
	}
i:
	h = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto j
	}
	p = 3
	L = Fn9553(m, h, b+24, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		j = h
		k = p
		goto c
	}
k:
	i = l0 + 96
	q = 4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if O == q {
		goto l
	}
	P = Fn9553(m, i, b+20, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	j = i
	k = q
c:
	s = j
	t = k
	u = 9
n:
	v = 0
	Fn9530(m, u, t, v, v, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U < 0 {
		goto e
	}
	if 0 <= w {
		goto o
	}
e:
	x = 0
	Fn8929(m, x, 2, 8778118, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = S
	goto d
g:
	n = 4
	Fn9529(m, n, n)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		s = f
		t = f
		u = 1
		goto n
	}
a:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	w = r
	goto d
o:
	e = d - 83312
	l = Fn5842(m, e, l0+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l < 0 {
		goto p
	}
	Fn5445(m, b+8, 3, 9100730, 7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5481(m, b+8, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5481(m, b+8, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5481(m, b+8, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn5914(m, e, l, af, ag, 42)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+120)))
	if ao != 1 {
		goto r
	}
	c = Fn9464(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(as)
	z = d - 17756
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if at == 0 {
		goto s
	}
	A = d - 17752
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = c
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto b
	}
	Fn9443(m, B)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = Fn9987(m, aj, 8852137, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	Fn9443(m, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto u
r:
	Fn5958(m, l0, l1, e, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto f
}
func Fn6054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, d, r, s, G, H, t, I, u, b, J, v, w, l, K int32
	var e, L, N, n, O, P, Q, R, f, o, S, x, g, T, U, y int32
	var p, V, h, W, X, i, Y, Z, aa, ab, c, q, ac, z, j, A int32
	var ad, ae, B, C, af, k, ag, ah, D int32
	_, _ = Q, aa
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if r == 0 {
		goto c
	}
	u = d - 32
	b = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = J & 262144
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto d
	}
	if v == 0 {
		goto e
	}
	p = Fn9474(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.MemoryCopy(m, p, b, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	i = p
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	aa = Fn9574(m, l1, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = i
	*(*int32)(unsafe.Add(a, uint32(c-12))) = w
	if Y != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = j
	A = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ad&64 != 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ag&64 != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	D = 262
n:
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = D
o:
	return
b:
	Fn9528(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	if s != 0 {
		goto p
	}
q:
	t = 0
	Fn11878(m, t, 8491231, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
p:
	G = *(*int32)(unsafe.Add(a, uint32(s)+16))
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	if G == H {
		goto o
	}
	goto q
d:
	if v == 0 {
		goto r
	}
	l = Fn9474(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, l, b, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	n = l
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = Fn9574(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f-16))) = n
	*(*int64)(unsafe.Add(a, uint32(f-12))) = 4294967296
	if O != 0 {
		goto v
	}
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if T&64 != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	y = 262
y:
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = y
	return
r:
	n = b
	goto u
s:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto t
v:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f-32))) = o
	goto w
x:
	y = 6
	goto y
e:
	i = b
	goto h
f:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(c-32))) = q
	goto j
k:
	B = A
	goto l
m:
	D = A
	goto n
}
func Fn6421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, I, J, K, L, N, p, g, q, r, i, O, s, t int32
	var u, P, v, j, w, Q, x, R, y, S, T, f, z, U, A, B int32
	var C, k, V, D, W, h, X, Y, l, Z, e, aa, n, ab, ac, ad int32
	var ae, E, af, ag, ah, ai, aj, F, ak, al, G, am, o, an, ao, ap int32
	var H, aq, ar int32
	_ = ad
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -20
	J = Fn9565(m, I, 9288912, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = p - 72
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		goto i
	}
j:
	i = 0
	Fn11878(m, i, 8895068, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = i
k:
	t = *(*int32)(unsafe.Add(a, uint32(p-44)))
	switch t {
	case 0:
		f = s
		goto d
	default:
	case 3:
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 0 {
		goto m
	}
n:
	w = 0
	Fn11878(m, w, 8895068, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
o:
	z = 0
	Fn8929(m, z, 2, 8851206, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		s = r
		goto k
	}
	goto j
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if k == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = V + 1
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = Fn12465(m, W, c+-28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h != 0 {
		goto q
	}
	l = Y
r:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = Fn12508(m, f, 0, l, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab == 0 {
		goto s
	}
	E = Fn12547(m, f, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if E != 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = Fn12471(m, e, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = ai
u:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak|al == 0 {
		o = d
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if G == 0 {
		o = d
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = am
f:
	Fn6410(m, g, e, l1, 0, l, o, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if h != 0 {
		goto v
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[aq].(func(*base.Module, int32))(m, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
d:
	if f != 0 {
		goto p
	}
	goto o
l:
	u = 0
	Fn8929(m, u, 2, 8542410, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
w:
	x = 1
	if uint32(t-x) <= uint32(x) {
		goto x
	}
	y = j
y:
	S = Fn6406(m, g, y, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
	goto d
m:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if j != 0 {
		goto w
	}
	goto n
x:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = R
	goto y
q:
	l = h
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = Fn12471(m, e, n, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
t:
	F = E
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[ao].(func(*base.Module, int32))(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, f, Y, Z, l, u, n, G, aa, ab, v, ac, H, w, x, y int32
	var ad, o, I, J, K, L, c, ae, g, af, N, ag, ah, d, z, ai int32
	var h, e, A, p, O, P, q, Q, B, aj, R, ak, C, al, r, s int32
	var S, b, am, D, E, F, t, an, T, i, j, k, ao, U, ap, aq int32
	var ar, V, as, at, au, W, av, aw int32
	X = m.G0
	f = X - 16
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l - 4152
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l-4148)))
	if ab != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l-4128)))
	if v == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac != 23127440 {
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	w = f + 12
	x = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if x == H {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if y == 0 {
		goto e
	}
	if w == 0 {
		K = y
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)+60))
	I = ad
	J = y
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	K = J
l:
	L = K
n:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto o
	}
	g = Fn9490(m, c&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	N = g + 16
	if c != 0 {
		goto p
	}
q:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	h = ah
	e = g
	A = 22
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = base.B2i32(p != 0) & base.B2i32(uint32(p) < uint32(O))
	if P != 0 {
		goto r
	}
	q = h + 16
s:
	if P != 0 {
		goto t
	}
	Q = 0
u:
	B = O + Q
	if A&64 != 0 {
		r = B
		s = q
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		r = B
		s = q
		goto d
	}
	Fn9443(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = B
	s = q
d:
	S = 0
	b = Fn7859(m, s, r, S, S)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if E == F {
		i = F
		goto g
	}
	t = E
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t+(D-1)))))
	if 46 != an {
		goto w
	}
	i = D + t - 1
g:
	if i != 0 {
		goto x
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	W = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
b:
	m.G0 = f + 16
	return
j:
	Fn9528(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto b
	}
a:
	return
k:
	G = 0
	Fn11878(m, G, 8895340, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = al
	s = C + 16
	goto d
c:
	d = *(*int32)(unsafe.Add(a, uint32(l-4160)))
	if d == 0 {
		C = n
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		h = n
		e = d
		A = z
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	h = n
	e = d
	A = z
	goto f
e:
	o = 0
	if w == o {
		L = o
		goto n
	}
	I = o
	J = o
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	C = ae
	goto i
p:
	base.MemoryCopy(m, N, L, c)
	goto q
r:
	q = h + p + 17
	goto s
t:
	Q = p ^ -1
	goto u
w:
	T = t - 1
	if T != 0 {
		t = T
		goto v
	}
	i = F
	goto g
x:
	j = E + (i - D ^ -1)
	k = Fn9490(m, j&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	U = k + 16
	if j != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j+U))) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aq&64 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	V = ar - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	base.MemoryCopy(m, U, i+1, j)
	goto z
}
func Fn6842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, r, C, D, E, s, F, G, H, I, g, j, J, k, K int32
	var l, L, N, O, n, t, P, Q, e, R, o, u, S, T, U, V int32
	var W, v, X, Y, Z, p, q, aa, c, d, ab, ac, ad, h, ae, af int32
	var i, ag, w, x, y, z, ah, ai, aj, f, ak, A int32
	_ = L
	B = m.G0
	b = B - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(r-24)))
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	F = Fn8040(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	H = *(*int32)(unsafe.Add(a, uint32(r-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	Fn8035(m, b+40, b+24, b+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	g = s
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != 0 {
		goto g
	}
	l = 1
h:
	L = Fn11745(m, b+40, l, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = l
	t = O
i:
	P = 58
	*(*uint8)(unsafe.Add(a, uint32(n+t+15))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if u&65280 != 0 {
		goto l
	}
m:
	Fn8035(m, b+40, b, b+20)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	if v != 0 {
		goto n
	}
	Fn9443(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8042(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	f = aj
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak&64 != 0 {
		goto p
	}
	A = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
r:
	m.G0 = b + 48
	return
e:
	Fn9528(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto r
	}
a:
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(k) < uint32(K) {
		n = k
		t = j
		goto i
	}
	l = k
	goto h
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R + 1
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	goto m
n:
	g = e
	goto f
o:
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(p+aa)+16)) = uint8(q)
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == q {
		f = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ab) <= uint32(d) {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != 1 {
		goto d
	}
	h = Fn9495(m, c, 1, d, 24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af & -513
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	f = h
	goto b
s:
	f = c
	goto b
d:
	i = Fn9490(m, d&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(w) {
		goto t
	}
	x = w
u:
	y = x + 1
	if y != 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	f = i
	goto b
t:
	x = d
	goto u
v:
	z = 16
	base.MemoryCopy(m, i+z, c+z, y)
	goto w
x:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai - 1
	goto y
p:
	A = 6
	goto q
}
func Fn6969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, G, H, g, n, o, p, I, J, K, q, L, N, c, O int32
	var r, s, t, P, i, u, Q, h, R, v, w, S, j, x, T, U int32
	var f, V, W, X, Y, k, d, e, Z, b, aa, ab, l, ac, ad, ae int32
	var af, ag, y, ah, z, ai, A, aj, B, ak, C, al, D, am, an int32
	var ao int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = g - 88
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(g-76)))
	K = *(*int32)(unsafe.Add(a, uint32(g-84)))
	q = *(*int32)(unsafe.Add(a, uint32(o+K*40)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c = m.T0[N].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if J&4 != 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	an = m.G0
	m.G0 = an + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9528(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
j:
	p = 0
	Fn11878(m, p, 8923822, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 == 0 {
		h = c
		goto g
	}
	if r&255 == 10 {
		goto n
	}
	i = c
o:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
	h = i
g:
	ao = *(*int64)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l1))) = ao
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if P == 0 {
		h = t
		goto g
	}
	i = t
	goto o
c:
	e = Fn6965(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(g-8)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 == 0 {
		goto p
	}
q:
	l = 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = Fn11788(m, e+l, ac, d+l, ad, b+l, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto d
	}
	if y&128 != 0 {
		goto r
	}
	Fn9443(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto e
	}
	if A&128 != 0 {
		goto s
	}
	Fn9443(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&64 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	D = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto f
	}
	if C&128 != 0 {
		goto t
	}
	Fn9443(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	goto b
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 10 {
		goto u
	}
	j = c
	x = v
v:
	switch x&255 - 6 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	X = Fn11655(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
y:
	if k != 0 {
		d = k
		goto c
	}
	goto m
w:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		d = f
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	d = f
	goto c
x:
	T = *(*int32)(unsafe.Add(a, _consts[58]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+208))
	k = U
	goto y
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	j = w + 8
	x = S
	goto v
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
	goto q
r:
	Fn28045(m, d)
	a = m.M
	goto d
s:
	Fn28045(m, e)
	a = m.M
	goto e
t:
	Fn28045(m, b)
	a = m.M
	goto f
}
func Fn7672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, R, b, S, p, T, c, U, q, r, V, s, d, t, W, X int32
	var u, e, Y, v, w, Z, aa, l, ab, n, ac, x, y, z, f, g int32
	var h, i, ad, ae, af, A, B, ag, ah, C, ai, aj, ak, al, am, D int32
	var an, ao, ap, aq, ar, as, j, E, F, G, H, o, at, au, av, I int32
	var J, K, L, N, O, P, Q, aw, ax, ay, az int32
	k = 0
	R = m.G0
	b = R - 8208
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 2 {
		goto f
	}
	c = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		d = s
		goto d
	}
	u = 0
h:
	e = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 6 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	l = aa
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l + 16
	ac = Fn28022(m, n)
	a = m.M
	if ab == ac {
		goto k
	}
	x = e
	y = 2
	z = 9
l:
	f = z
	g = x
	h = y
	i = 16
c:
	Fn9530(m, f, h, 0, i, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = b + 8208
	return
k:
	ae = Fn8910(m, n, b+4112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto m
	}
n:
	C = 0
	Fn8929(m, C, 2, 8395835, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		f = 1
		g = k
		h = k
		i = k
		goto c
	}
a:
	return
d:
	t = 16
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = Fn28022(m, d+t)
	a = m.M
	if W == X {
		u = d
		goto h
	}
	f = 9
	g = c
	h = 1
	i = t
	goto c
g:
	q = 1
	r = Fn9547(m, c, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto d
	}
	x = c
	y = q
	z = 9
	goto l
i:
	v = 2
	w = Fn9547(m, e, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto j
	}
	f = 9
	g = e
	h = v
	i = 16
	goto c
o:
	aj = Fn9264(m, b+4112, 0, 64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto p
	}
q:
	D = 0
	Fn8929(m, D, 2, 9080552, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	A = 16
	B = u + A
	ag = Fn8910(m, B, b+A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto o
	}
	goto n
r:
	ao = Fn8912(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto s
	}
	aq = Fn8912(m, b+4112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto t
	}
	as = m.G0
	j = as - 16
	m.G0 = j
	E = Fn27799(m, B, j+8, 25711564, 25711568, 1)
	a = m.M
	if E == -1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	G = Fn27799(m, n, j+12, 25711556, 25711560, 1)
	a = m.M
	if G == -1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	o = 0
	at = Fn28022(m, F)
	a = m.M
	au = Fn28022(m, H)
	a = m.M
	av = m.Wasi_snapshot_preview1.Path_link(m, E, o, F, at, G, H, au)
	a = m.M
	I = av & 65535
	if I == o {
		J = o
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = I
	J = -1
u:
	K = J
v:
	m.G0 = j + 16
	if K == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	al = Fn9264(m, b+16, 0, 64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto r
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	K = -1
	goto v
w:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	if N == 0 {
		goto x
	}
	P = N
y:
	if uint32(L) <= 76 {
		goto z
	}
	Q = 0
A:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[62]))))
	ax = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ay = Fn27883(m, aw+24459168, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	O = 25711880
	*(*int32)(unsafe.Add(a, _consts[61])) = O
	P = O
	goto y
z:
	Q = L
	goto A
}
func Fn7682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, j, U, d, V, k, W, X, Y, Z, u, l, aa, ab, ac int32
	var ad, v, ae, n, w, x, e, c, af, ag, y, ah, z, ai, o, p int32
	var A, B, C, f, D, g, E, aj, F, G, ak, al, H, am, an, ao int32
	var ap, aq, ar, I, as, at, q, J, K, L, au, N, r, av, aw, O int32
	var h, s, ax, P, t, i, Q, ay, az, aA, R, aB int32
	var aC, aD, aE, S, aF float64
	T = m.G0
	b = T - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto k
	}
	k = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W&254 == 4 {
		goto l
	}
	X = Fn9557(m, k, b+12, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	Fn9530(m, 9, 1, 0, 22, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
k:
	Fn9529(m, 1, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return
f:
	u = 1
	if j == u {
		r = u
		goto c
	}
	l = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto m
	}
	ac = Fn9553(m, l, b+8, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	v = 0
	Fn9530(m, 9, 2, v, v, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto f
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q != 4 {
		goto i
	}
	if t < 0 {
		goto i
	}
	aC = Fn11654(m, i)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aC
	goto b
d:
	if uint32(h-1) < 8 {
		P = h
		t = s
		goto h
	}
	Fn9538(m, 3, 9250416, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(aw) {
		goto n
	}
	O = 0
o:
	h = r
	s = O
	goto d
g:
	if j != 3 {
		r = 1
		goto c
	}
	n = l0 + 80
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if w == 8 {
		goto p
	}
	F = w
q:
	if F&255 == 4 {
		goto r
	}
	am = Fn9553(m, n, b+4, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, _consts[63]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Fn9530(m, 7, 3, aq+16, 0, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	goto g
j:
	au = *(*int32)(unsafe.Add(a, uint32(K-8)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[64]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	h = N
	s = L
	goto d
t:
	I = 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(I) < uint32(at) {
		goto u
	}
	q = 0
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if J == 0 {
		P = I
		t = q
		goto h
	}
	K = J
	L = q
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == c {
		goto w
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&1 != 0 {
		goto x
	}
	C = e
y:
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(f == c)
	if f == c {
		g = D
		goto e
	}
	if f != 0 {
		C = f
		goto y
	}
	g = D
e:
	E = g
z:
	if E != 0 {
		goto t
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	F = aj
	goto q
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(ag) {
		goto A
	}
	y = 0
B:
	K = x
	L = y
	goto j
A:
	y = af
	goto B
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if z == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+288))
	o = ai
	p = z - 1
D:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(A == c)
	if A == c {
		g = B
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto D
	}
	g = B
	goto e
C:
	E = 0
	goto z
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(al) {
		goto E
	}
	H = 0
F:
	h = G
	s = H
	goto d
E:
	H = ak
	goto F
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = ao
	goto c
u:
	q = as
	goto v
n:
	O = av
	goto o
i:
	if Q == 5 {
		goto G
	}
	aE = Fn11654(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = aA
	S = aE
H:
	aF = Fn7678(m, S, t, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aF
	goto b
G:
	aD = *(*float64)(unsafe.Add(a, uint32(i)))
	R = P
	S = aD
	goto H
}
func Fn7775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, C, b, s, t, D, j, E, F, u, v, G, g, w, x, y int32
	var z, A, H, k, l, n, o, I, h, e, c, p, q, i, B, d int32
	var J, K, L, f, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y int64
	r = 0
	C = m.G0
	b = C - 112
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-3) <= 4294967293 {
		goto g
	}
	j = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto h
	}
	u = 1
	v = Fn9547(m, j, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto c
	}
	k = 9
	l = 4
	n = j
	o = u
d:
	Fn9530(m, k, o, 0, l, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.G0 = b + 112
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1167088121787636991
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(uint32(e) >> 29)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e << 3
	c = g + 16
	if uint32(e) < 64 {
		i = w
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn7776(m, b+20, b+48)
	a = m.M
	if uint32(e) < 128 {
		i = 64
		goto f
	}
	p = 127
i:
	Fn7776(m, b+20, p+g-47)
	a = m.M
	q = p - -64
	if uint32(q) < uint32(e) {
		p = q
		goto i
	}
	i = q - 63
f:
	B = e - i
	if B != 0 {
		goto j
	}
k:
	Fn7777(m, b, b+20)
	a = m.M
	if h != 0 {
		goto l
	}
	f = Fn9469(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn11776(m, f+16, b, 20)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+56))) = uint8(O)
	goto e
m:
	h = base.B2i32(A != 0)
	goto b
n:
	h = 0
	goto b
g:
	t = 1
	Fn9529(m, t, 2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = t
		l = 0
		n = r
		o = r
		goto d
	}
a:
	return
c:
	w = 0
	if s == 1 {
		h = w
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 3 {
		h = 1
		goto b
	}
	y = 2
	if x == y {
		goto n
	}
	z = l0 - -64
	A = Fn9550(m, z, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if A != 2 {
		goto m
	}
	k = 9
	l = y
	n = z
	o = 2
	goto d
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	g = F
	goto c
j:
	base.MemoryCopy(m, b+48, c+i, B)
	goto k
l:
	d = Fn9466(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	goto e
}
func Fn8043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, B, o, C, j, D, E, p, f, F, G, q, H, I, r int32
	var s, k, J, l, K, L, N, O, P, t, Q, R, e, S, T, U int32
	var u, V, n, W, b, d, X, Y, Z, h, aa, ab, i, ac, v, w int32
	var x, y, ad, ae, af, g, ag, z int32
	_ = O
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[65]))
	if E == 0 {
		goto f
	}
g:
	f = Fn9468(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11260(m, f, 16, 1104, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q
	H = *(*int32)(unsafe.Add(a, _consts[65]))
	if H != 0 {
		k = f
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = f
	r = f
	s = 1
i:
	*(*int32)(unsafe.Add(a, _consts[67])) = s
	k = r
h:
	Fn8036(m, c+8, l0+48, k, 0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	if N == 0 {
		goto l
	}
m:
	Fn11320(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9443(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if S != 0 {
		goto o
	}
	if e != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, _consts[26]))
	g = af
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag&64 != 0 {
		goto q
	}
	z = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
b:
	m.G0 = c + 16
	return
e:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
s:
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	r = I
	s = p + 1
	goto i
f:
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	if p != 0 {
		goto s
	}
	goto g
j:
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l+K)+16)) = uint8(L)
	goto k
l:
	O = 25554692
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	t = P - 1
	*(*int32)(unsafe.Add(a, _consts[67])) = t
	if t != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	goto m
o:
	if e == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	n = 0
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+W)+16)) = uint8(n)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == n {
		g = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) <= uint32(d) {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != 1 {
		goto d
	}
	h = Fn9495(m, b, 1, d, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = h
	goto c
t:
	g = b
	goto c
d:
	i = Fn9490(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(v) {
		goto u
	}
	w = v
v:
	x = w + 1
	if x != 0 {
		goto w
	}
x:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = i
	goto c
u:
	w = d
	goto v
w:
	y = 16
	base.MemoryCopy(m, i+y, b+y, x)
	goto x
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae - 1
	goto z
q:
	z = 6
	goto r
}
func Fn8276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, Z, f, aa, ab, k, ac, o, z, g, ad, i, d, G, p, ae int32
	var H, q, af, I, J, r, ag, K, ah, b, ai, aj, ak, al, am, an int32
	var ao, L, ap, aq, ar, l, as, A, N, B, h, at, j, e, O, s int32
	var au, P, t, av, Q, R, u, aw, S, ax, c, ay, az, aA, aB, aC int32
	var T, aD, aE, aF, C, v, aG, U, w, V, W, n, aH, D, aI, E int32
	var x, aJ, X, y, F int32
	if uint32(l2) <= uint32(l1) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Z != 91 {
		goto h
	}
	W = l1 + 1
	n = Fn8274(m, l0, W, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = W
	if uint32(l2) <= uint32(n) {
		F = l2
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aI != 58 {
		goto j
	}
	E = n + 1
	if uint32(l2) <= uint32(E) {
		y = l2
		goto e
	}
	x = E
k:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 9 < uint32((aJ-48)&255) {
		goto l
	}
	X = x + 1
	if X != l2 {
		x = X
		goto k
	}
	y = l2
e:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = E
	return y
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = l2
	return l2
d:
	return F
h:
	f = l1
m:
	if uint32(l2) <= uint32(f) {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ao - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto o
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l
	N = 0
	if l == N {
		T = N
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+20))
	at = m.G0
	j = at - 16
	m.G0 = j
	e = 1
	if l == 0 {
		c = e
		goto a
	}
	if B == 0 {
		c = e
		goto a
	}
	if uint32(h) <= uint32(B) {
		c = e
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(O)
	s = Fn8247(m, j+12, B, h)
	a = m.M
	if s == O {
		c = e
		goto a
	}
	if uint32(h) <= uint32(s) {
		c = e
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au != 46 {
		c = e
		goto a
	}
	P = j + 12
	Fn8248(m, P, l)
	a = m.M
	t = Fn8247(m, P, s+1, h)
	a = m.M
	if t == 0 {
		c = e
		goto a
	}
	if uint32(h) <= uint32(t) {
		c = e
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av != 46 {
		c = e
		goto a
	}
	Q = j + 12
	R = 1
	Fn8248(m, Q, l+R)
	a = m.M
	u = Fn8247(m, Q, t+R, h)
	a = m.M
	if u == 0 {
		c = e
		goto a
	}
	if uint32(h) <= uint32(u) {
		c = e
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aw != 46 {
		c = e
		goto a
	}
	S = j + 12
	Fn8248(m, S, l+2)
	a = m.M
	ax = Fn8247(m, S, u+1, h)
	a = m.M
	if ax != h {
		c = e
		goto a
	}
	Fn8248(m, j+12, l+3)
	a = m.M
	c = 0
a:
	m.G0 = j + 16
	if c != 0 {
		goto q
	}
r:
	T = 1
p:
	if T == 0 {
		goto s
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aF != 58 {
		goto t
	}
	C = f + 1
	if uint32(l2) <= uint32(C) {
		w = l2
		goto f
	}
	v = C
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 9 < uint32((aG-48)&255) {
		goto v
	}
	U = v + 1
	if U != l2 {
		v = U
		goto u
	}
	w = l2
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = C
	F = w
	goto d
w:
	return 0
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = k
	if k != 0 {
		goto x
	}
	Fn8272(m, o, l3)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
		return 0
	}
c:
	return 0
x:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	g = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ad = m.G0
	i = ad - 16
	m.G0 = i
	d = 1
	if k == 0 {
		b = d
		goto b
	}
	if z == 0 {
		b = d
		goto b
	}
	if uint32(g) <= uint32(z) {
		b = d
		goto b
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(G)
	p = Fn8247(m, i+12, z, g)
	a = m.M
	if p == G {
		b = d
		goto b
	}
	if uint32(g) <= uint32(p) {
		b = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ae != 46 {
		b = d
		goto b
	}
	H = i + 12
	Fn8248(m, H, k)
	a = m.M
	q = Fn8247(m, H, p+1, g)
	a = m.M
	if q == 0 {
		b = d
		goto b
	}
	if uint32(g) <= uint32(q) {
		b = d
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af != 46 {
		b = d
		goto b
	}
	I = i + 12
	J = 1
	Fn8248(m, I, k+J)
	a = m.M
	r = Fn8247(m, I, q+J, g)
	a = m.M
	if r == 0 {
		b = d
		goto b
	}
	if uint32(g) <= uint32(r) {
		b = d
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag != 46 {
		b = d
		goto b
	}
	K = i + 12
	Fn8248(m, K, k+2)
	a = m.M
	ah = Fn8247(m, K, r+1, g)
	a = m.M
	if ah != g {
		b = d
		goto b
	}
	Fn8248(m, i+12, k+3)
	a = m.M
	b = 0
b:
	m.G0 = i + 16
	if b == 0 {
		F = l2
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[ak].(func(*base.Module, int32, int32))(m, l3, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 0
	return l2
o:
	L = Fn8275(m, l0, f, l2, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if L != 0 {
		f = L
		goto m
	}
	goto w
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 0
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, aD, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
t:
	return f
v:
	w = v
	goto f
i:
	return 0
j:
	return n
l:
	y = x
	goto e
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, g, L, N, h, O, P, i, j, Q, R, k, S, T int32
	var l, n, o, U, V, p, W, X, q, r, Y, Z, s, aa, ab, t int32
	var u, ac, ad, v, ae, af, w, x, y, ag, c, ah, ai, d, aj, ak int32
	var e, al, am, f, an, ao, z, ap, A, aq, ar, as, B, at, C, au int32
	var av, aw, D, ax, E, ay, az, aA, F, aB, G, aC, aD, aE, H, aF int32
	var I, aG, aH int32
	J = m.G0
	b = J - 96
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	g = 2
	if l1 != 0 {
		goto h
	}
	j = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 != 0 {
		goto j
	}
	n = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = 2
	if l3 != 0 {
		goto l
	}
	r = o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if l4 != 0 {
		goto n
	}
	u = o
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if l5 != 0 {
		goto p
	}
	x = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if ag&4 == 0 {
		e = y
		goto c
	}
	c = Fn9474(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	base.MemoryCopy(m, c, ai, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		e = c
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	e = c
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f = 0
	Fn10039(m, e, al, am, f, 6, b, f, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ao == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ap - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if as == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	C = at - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aw == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ax - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9443(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aA == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aB - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9443(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if aE == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aF - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9443(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
h:
	L = Fn28022(m, l1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8311(m, l1, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P&64 != 0 {
		goto r
	}
	i = 262
s:
	j = i
	goto i
a:
	return
r:
	i = 6
	goto s
j:
	Q = Fn28022(m, l2)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8311(m, l2, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if T&64 != 0 {
		goto t
	}
	l = 262
u:
	n = l
	goto k
t:
	l = 6
	goto u
l:
	U = Fn28022(m, l3)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn8311(m, l3, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if X&64 != 0 {
		goto v
	}
	q = 262
w:
	r = q
	goto m
v:
	q = 6
	goto w
n:
	Y = Fn28022(m, l4)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn8311(m, l4, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ab&64 != 0 {
		goto x
	}
	t = 262
y:
	u = t
	goto o
x:
	t = 6
	goto y
p:
	ac = Fn28022(m, l5)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = Fn8311(m, l5, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if af&64 != 0 {
		goto z
	}
	w = 262
A:
	x = w
	goto q
z:
	w = 6
	goto A
}
func Fn8399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, E, F, G, H, b, q, r, e, I, J, s, K, n, L int32
	var t, o, N, O, P, Q, R, S, T, U, j, V, c, W, X, Y int32
	var Z, u, p, v, w, x, aa, y, ab, k, ac, ad, f, z, ae, l int32
	var af, g, i, h, ag, ah, A, ai, B, C, aj, ak, al, am int32
	_ = Y
	d = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < d {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if b == 0 {
		goto d
	}
	if b == 0 {
		f = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		f = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r != 0 {
		goto m
	}
	e = q
n:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch I - 1 {
	case 0:
		goto o
	default:
		f = d
	case 2, 3:
		goto e
	}
b:
	g = f
f:
	if g == 0 {
		goto d
	}
	i = Fn28022(m, g)
	a = m.M
	h = Fn9504(m, i, 1, 24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	A = h + 16
	if i != 0 {
		goto q
	}
r:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(ai)
	B = h
	C = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[aj].(func(*base.Module, int32))(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	am = m.G0
	m.G0 = am + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9528(m)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto g
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	al = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto g
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z != 0 {
		goto u
	}
	l = 0
	Fn12269(m, l, l, l, 1, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g = 0
	goto f
e:
	j = Fn12199(m, 50)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j == 0 {
		goto t
	}
	c = e
h:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch W - 1 {
	case 0:
		goto w
	default:
	case 2, 3:
		goto x
	}
i:
	if c != e {
		goto y
	}
z:
	x = Fn12201(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x == 0 {
		goto A
	}
B:
	Fn12202(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = x
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == 0 {
		f = d
		goto b
	}
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(s)+212))
	if 1 < K {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if L != 0 {
		goto c
	}
	t = n
D:
	o = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if o == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if N == 0 {
		t = o
		goto D
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U == 0 {
		f = d
		goto b
	}
	goto e
m:
	e = r
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(s)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O < P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q == 3 {
		goto c
	}
	R = Fn12797(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != 3 {
		goto C
	}
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g = 0
	goto f
w:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		c = u
		goto h
	}
	goto i
x:
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = Fn12213(m, j, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
y:
	p = c
F:
	v = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if v != 0 {
		c = v
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if w != e {
		p = w
		goto F
	}
	goto z
A:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y != 0 {
		goto G
	}
	k = 0
	Fn12269(m, k, k, k, 1, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	goto B
G:
	Fn12391(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto H
u:
	Fn12391(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
p:
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	B = ah
	C = 6
	goto s
q:
	base.MemoryCopy(m, A, g, i)
	goto r
}
func Fn8539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ac, ad, ae, af, ag, n, b, ah, ai, w, aj, o, c, x, y int32
	var p, z, ak, A, e, j, q, al, am, r, B, an, k, C, f, D int32
	var s, d, E, F, G, H, h, g, ao, I, t, J, i, K, ap, aq int32
	var L, ar, N, O, l, P, Q, R, as, at, S, T, au, av, U, aw int32
	var V, W, ax int32
	var X, ay, Y, Z, az, u, aa, aA int64
	var ab float64
	v = 0
	ac = m.G0
	m.G0 = ac - 32
	ad = m.G0
	if ad < v {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(ag-32)))
	if n != 0 {
		goto h
	}
i:
	Fn11882(m, 8491047, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ax = m.G0
	m.G0 = ax + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9528(m)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	if ai == 1 {
		goto k
	}
	o = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto l
	}
	y = x
	p = v
m:
	z = p << 2
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z+ak)))
	if A != 0 {
		goto n
	}
	k = y
o:
	C = p + 1
	if uint32(C) < uint32(k) {
		y = k
		p = C
		goto m
	}
	f = k
p:
	D = 1
	if uint32(f) < 257 {
		l = D
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ab = base.F64_convert_i64_u(Y)
	if base.F64_ge(ab, base.F64_mul(base.F64_convert_i32_u(f), float64(0.01))) != 0 {
		l = D
		goto c
	}
	s = f
q:
	d = int32(uint32(s) >> 1)
	if uint32(s) < 514 {
		goto r
	}
	if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(d), float64(0.01)), ab) != 0 {
		s = d
		goto q
	}
r:
	if f == d {
		l = 1
		goto c
	}
	E = 4
	F = 0
	if d == F {
		h = F
		goto e
	}
	Z = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(E)
	G = base.I32_wrap_i64(Z)
	if uint32(d|E) < 65536 {
		h = G
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(Z)>>32)) != 0 {
		goto s
	}
	H = G
t:
	h = H
e:
	g = Fn28044(m, h)
	a = m.M
	if g == 0 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if ao&3 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryFill(m, g, int32(0), h)
d:
	if g != 0 {
		goto u
	}
	O = 0
	if o != 0 {
		goto v
	}
w:
	l = O
c:
	P = l
x:
	if P != 0 {
		goto y
	}
	V = -1
z:
	if V != 0 {
		goto A
	}
	W = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto b
h:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b != 0 {
		goto j
	}
	goto i
k:
	w = 0
	Fn11878(m, w, 8917025, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	f = 0
	goto p
n:
	e = A
	j = 0
C:
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if X == -1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = am
	B = e
E:
	if r != 0 {
		e = r
		j = B
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	k = an
	goto o
D:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j != 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(al+z))) = q
G:
	Fn28045(m, e)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay - 1
	r = q
	B = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	goto G
s:
	H = -1
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y != 0 {
		goto H
	}
I:
	Fn28045(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	P = 1
	goto x
H:
	t = 0
J:
	J = *(*int32)(unsafe.Add(a, uint32(I+t<<2)))
	if J != 0 {
		goto K
	}
L:
	N = t + 1
	if N != f {
		t = N
		goto J
	}
	goto I
K:
	i = J
M:
	K = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aq = base.I32_rem_u_s(ap, d)
	L = g + aq<<2
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	if K != 0 {
		i = K
		goto M
	}
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o))) = 14
	goto w
y:
	Q = 0
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		goto N
	}
	T = Q
O:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if au == 1 {
		goto P
	}
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	V = 0 | T
	goto z
N:
	R = Q
	u = 0
R:
	as = Fn27743(m, b, u, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = as | R
	aa = u + 1
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(aa) < uint64(aA) {
		R = S
		u = aa
		goto R
	}
	T = S
	goto O
P:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn27737(m, av)
	a = m.M
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	goto Q
A:
	W = 2
	goto B
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, B, g, e, b, f, k, C, D, E, l, F, G, H, I, n int32
	var J, K, L, o, p, N, O, P, Q, R, q, S, T, U, V, r int32
	var W, X, Y, Z, aa, ab, ac, s, ad, c, ae, af, t, ag, ah, ai int32
	var u, aj, ak, al, am, an, ao, v, ap, i, w, j, x, aq, ar, as int32
	var at, au, av, y, z, aw, ax, ay, A, az, aA, aB, d int32
	var aC int64
	h = l1
	B = m.G0
	g = B - 16
	m.G0 = g
	e = 1
	if l0 == 0 {
		d = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, uint32(k)+556))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[D].(func(*base.Module, int32))(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+128))
	F = *(*int32)(unsafe.Add(a, uint32(l)+556))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[G].(func(*base.Module, int32))(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(R) <= uint32(h) {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o+h*24)+16)))
	if V != 251 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+696))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f+692)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 1 {
		d = e
		goto b
	}
	s = l3 + 6
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	c = m.T0[ad].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+556))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.T0[ax].(func(*base.Module, int32, int32, int32, int32))(m, y, 2008, 9210829, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+128))
	az = *(*int32)(unsafe.Add(a, uint32(A)+556))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32, int32, int32, int32))(m, A, 2008, 9210829, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = e
b:
	m.G0 = g + 16
	return d
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	J = *(*int32)(unsafe.Add(a, uint32(n)+556))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, n, 2030, 9210829, 8919842)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = e
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, _consts[70]))
	O = *(*int32)(unsafe.Add(a, uint32(p)+556))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32))(m, p, 2014, 9210829, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = e
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(q)+556))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, q, 2034, 9210829, 8617929)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = e
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(r)+556))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.T0[X].(func(*base.Module, int32, int32, int32, int32))(m, r, 2035, 9210829, 8545090)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = e
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = af + h*24
	ag = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ag | 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 8
	aj = int32(uint32(ai) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	am = int32(uint32(h) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(al)
	if l3 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	an = *(*int32)(unsafe.Add(a, uint32(f)+852))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+60))
	aC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = aC
	v = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(i)+556))
	j = *(*int32)(unsafe.Add(a, uint32(f)+128))
	x = *(*int32)(unsafe.Add(a, uint32(j)+520))
	if x != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[as].(func(*base.Module, int32))(m, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[au].(func(*base.Module, int32))(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = v
	goto b
i:
	base.MemoryCopy(m, c+6, l2, l3)
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32))(m, i, x, j+513, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, h, l, v, n, w, c, x, o, y, i, z, A, e, f int32
	var B, p, C, d, D, E, F, G, H, I, J, K, q, L, N, O int32
	var P, Q, R, S, T, U, g, V, j, W, r, X, Y, Z, aa, ab int32
	var s, ac, ad, t, ae, af, ag, ah, ai, k int32
	var aj int64
	u = m.G0
	b = u - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	if l == 0 {
		goto c
	}
	v = Fn28015(m, l1, l)
	a = m.M
	if v != 0 {
		goto c
	}
	n = 0
	Fn9222(m, l0, l5, l3, 38, 8904933, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = n
d:
	m.G0 = b + 80
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[72])) = l1
	c = Fn9464(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	i = c + 8
	Fn9302(m, h, l5, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if A == 0 {
		goto b
	}
	e = Fn28022(m, l1)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if e != 0 {
		goto f
	}
g:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	d = Fn9465(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(E)
	aj = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = F
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = Fn10041(m, G, d, b - -64, 2, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto e
	}
	Fn9443(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	Fn11805(m, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if H == -1 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if S == 0 {
		goto b
	}
	T = Fn11668(m, b - -64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + s
	Fn9222(m, l0, l5, l3, 78, 8926393, b+s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = t
	Fn11805(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	Fn11505(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		k = t
		goto d
	}
a:
	return 0
f:
	base.MemoryCopy(m, p, l1, e)
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 16
	Fn9222(m, l0, l5, l3, 39, 8905148, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	g = Fn9233(m, 23128256, c, 0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = j
	if r&65280 != 0 {
		goto j
	}
k:
	Fn11805(m, b - -64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	k = g
	goto d
j:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	goto k
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, aJ, e, z, aK, L, aL, aM, c, d, aN, N, b, O, aO, aP int32
	var aQ, h, P, aR, aS, Q, aT, R, S, T, U, A, i, aU, aV, V int32
	var aW, aX, j, W, aY, X, aZ, a0, k, Y, Z, l, aa, f, a1, ab int32
	var ac, a2, B, ad, ae, a3, af, a4, a5, n, o, ag, p, q, ah, a6 int32
	var ai, a7, aj, C, D, E, ak, al, a8, a9, am, an, F, r, ao, G int32
	var H, ap, aq, ba, ar, bb, as, at, I, s, bc, bd, au, be, av, aw int32
	var t, ax, g, bf, ay, az, bg, aA, J, aB, bh, aC, bi, bj, u, v int32
	var aD, w, x, aE, bk, K, aF, aG, bl, bm, aH, aI int32
	y = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = aJ + l2*56
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z == y {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = y
	d = y
f:
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<(uint(L)%32)+c)))
	if l1 == aN {
		goto g
	}
	aI = d + 1
	if z != aI {
		c = c + 4
		d = aI
		goto f
	}
b:
	return
g:
	N = *(*int32)(unsafe.Add(a, uint32(aK+l2<<(uint(L)%32))))
	if N != 0 {
		goto h
	}
	K = z
i:
	aF = K - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aF
	if uint32(aF) <= uint32(d) {
		goto b
	}
	aG = (K-d)<<2 - 4
	if aG == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = bl + bm<<2 + c
	base.MemoryCopy(m, aH, aH+4, aG)
	goto b
h:
	b = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 <= O {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(a9+c)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = an + c
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = ao - 1
	if uint32(d) < uint32(G) {
		goto l
	}
	if G == 0 {
		goto m
	}
	as = an
n:
	at = 0
	I = at
	s = at
o:
	bc = *(*int32)(unsafe.Add(a, uint32(s+as)))
	if r == bc {
		goto p
	}
	au = I + 1
	if G != au {
		I = au
		s = s + 4
		goto o
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = be + r<<5
	aw = av + 20
	t = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ax = base.B2i32(t == 0)
	if t == 0 {
		w = ax
		x = aw
		goto c
	}
	if b == t {
		w = ax
		x = aw
		goto c
	}
	g = t
q:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bf < 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+56))
	u = bj
s:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = base.B2i32(v == 0)
	if v == 0 {
		w = aD
		x = u
		goto c
	}
	if b != v {
		g = v
		goto q
	}
	w = aD
	x = u
c:
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = am
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != 0 {
		b = aE
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = bk
	goto i
k:
	if l1 != O {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = 0
	Fn9434(m, l0, aO, aQ, h)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = base.B2i32(h <= aS)
	if Q == h {
		goto t
	}
	T = 1
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = h
v:
	i = *(*int32)(unsafe.Add(a, uint32(U+A<<2)))
	if Q == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
d:
	Y = P + i<<5
	Z = Y + 20
	l = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = base.B2i32(l == 0)
	if l == 0 {
		p = Z
		q = aa
		goto e
	}
	if b == l {
		p = Z
		q = aa
		goto e
	}
	f = l
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a1 < 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	n = a5
z:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(o == 0)
	if o == 0 {
		p = n
		q = ag
		goto e
	}
	if b != o {
		f = o
		goto x
	}
	p = n
	q = ag
e:
	if q == 0 {
		goto A
	}
B:
	ah = A + 1
	if ah != T {
		A = ah
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = a6
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = a7 + ai<<2
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b != C {
		goto D
	}
	ak = C
	al = aj
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(P+aR<<5)+16)) = 0
	goto a
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	S = *(*int32)(unsafe.Add(a, uint32(aT+R*56)+20))
	if S == 0 {
		ai = R
		goto C
	}
	T = S
	goto u
F:
	j = 0
	W = V
G:
	aY = *(*int32)(unsafe.Add(a, uint32(j+U)))
	if aY == i {
		goto H
	}
	X = W - 1
	if X != 0 {
		j = j + 4
		W = X
		goto G
	}
	k = 0
	goto d
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = *(*int32)(unsafe.Add(a, uint32(aU+aV*56)+20))
	if V != 0 {
		goto F
	}
	k = 0
	goto d
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+j)))
	k = a0
	goto d
y:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(f)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if i != a2 {
		goto I
	}
	af = ab
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	n = a4 + af<<2
	goto z
I:
	B = ac + 4
	ad = ab
K:
	ae = ad + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if i != a3 {
		B = B + 4
		ad = ae
		goto K
	}
	af = ae
	goto J
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	goto B
D:
	D = C
L:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != b {
		D = E
		goto L
	}
	ak = E
	al = D
	goto E
l:
	H = (ao+(0-d))<<2 - 4
	ap = 0
	aq = base.B2i32(H == ap)
	if aq == ap {
		goto M
	}
N:
	if aq == 0 {
		goto O
	}
P:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	as = bb
	goto n
M:
	base.MemoryCopy(m, F, F+4, H)
	goto N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = ba + c
	base.MemoryCopy(m, ar, ar+4, H)
	goto P
p:
	if uint32(I) < uint32(d) {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bd+s))) = am
	goto a
r:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(g)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if r != bg {
		goto Q
	}
	aC = ay
R:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+56))
	u = bi + aC<<2
	goto s
Q:
	aA = ay
	J = az + 4
S:
	aB = aA + 1
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh != r {
		aA = aB
		J = J + 4
		goto S
	}
	aC = aB
	goto R
}
func Fn9455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, k, l, b, A, f, n, o, B, d, C, D, h, c, p int32
	var E, i, F, q, g, G, r, s, t, e, u, H, v, I, w, J int32
	var x, K, L, N, O, P, Q, R, S, T, U, V, j, W, X, Y int32
	var Z, aa, ab int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto d
	}
	if l1&2097151 == 0 {
		goto e
	}
	Fn9440(m, 8904480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G0
	m.G0 = ab + 32
	return
b:
	if c != 0 {
		goto g
	}
h:
	Fn9440(m, 8904480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9440(m, 8904480)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9440(m, 8904480)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9440(m, 9239617)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9440(m, 8904480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9440(m, 8904480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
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
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if k != 0 {
		goto o
	}
p:
	Fn9440(m, 8904480)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = l0 + 168
	b = k
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == A {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		b = x
		goto q
	}
	goto p
r:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = f + 8
	if f != 0 {
		goto s
	}
	o = l
t:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B != b {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto u
	}
v:
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	h = d
x:
	if h != 0 {
		goto y
	}
z:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = b & 2097151
	if p == 0 {
		goto A
	}
	i = b & -2097152
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F != l0 {
		goto l
	}
	q = int32(uint32(p) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(i|q<<2)+432))
	if g < 0 {
		goto B
	}
	if uint32(g) <= 1073741823 {
		goto j
	}
	if b&4095 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I - w<<12
	Fn9456(m, l0, i, q, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
s:
	o = n
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != b {
		goto m
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = D
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	goto z
A:
	Fn9455(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
B:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = g << 2 & 124
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G - s
	t = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if b == e {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	u = b + s - 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 8
	*(*int32)(unsafe.Add(a, uint32(u))) = H ^ (u ^ (int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(e, v)))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = b
	goto b
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(c) <= uint32(V) {
		goto D
	}
	Fn9440(m, 8904480)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	if (T-1)&c == 0 {
		goto C
	}
	goto h
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto E
	}
	Fn28045(m, l1)
	a = m.M
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Y - c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z - c
	goto f
E:
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, j, l1, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, j, c, n, r, o, h, N, O, P, Q, R, s, k, S int32
	var T, t, U, V, W, u, v, X, i, w, Y, Z, aa, ab, x, f int32
	var y, z, p, q, ac, ad, A, B, ae, af, ag, b, ah, C, ai, aj int32
	var ak, D, al, E, am, g, F, G, an, ao, ap, aq, H, ar, I, as int32
	var J, at, au, K, av, L, aw, d int32
	_ = ap
	l = l1
	e = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	if l0 == e {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto c
	}
	o = r
	h = n
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if N != 2 {
		goto f
	}
	O = Fn28022(m, o)
	a = m.M
	P = Fn11257(m, 25637252, o, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	Fn11872(m, 32, 8936952, j+-32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c - -64
	return d
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = Fn28022(m, X)
	a = m.M
	w = i&-8 + 24
	if l == 1 {
		goto k
	}
	aa = Fn9490(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 22
	f = aa
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	y = f + 16
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto m
	}
n:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	ag = *(*int32)(unsafe.Add(a, _consts[78]))
	b = m.T0[ag].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	C = Fn11291(m, 25637252, b, j+-16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[79])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = af
	*(*uint8)(unsafe.Add(a, uint32(g)+76)) = uint8(l)
	F = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if F == 0 {
		goto g
	}
	G = 0
	an = Fn9609(m, G, F, G, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != -1 {
		goto g
	}
	ap = Fn11316(m, 25637252, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ar - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto d
	}
	if H&128 != 0 {
		goto p
	}
	Fn9443(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	J = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = J
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	Fn11872(m, 32, 8938550, j+-48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = J
	goto b
f:
	u = h + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		o = v
		h = u
		goto h
	}
	goto c
a:
	return 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 25641804
q:
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if k == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = Fn28015(m, S, R)
	a = m.M
	if T != 0 {
		s = k
		goto q
	}
	t = k + 8
s:
	if t == 0 {
		goto f
	}
	goto j
r:
	t = 0
	goto s
k:
	Y = Fn9441(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 150
	f = Y
	goto l
m:
	p = z
	q = y
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ad)
	A = 1
	B = p + A
	if uint32(B) < uint32(z+i) {
		p = B
		q = q + A
		goto t
	}
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn11872(m, 32, 8937026, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D&64 != 0 {
		d = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		d = e
		goto b
	}
	if D&128 != 0 {
		goto u
	}
	Fn9443(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = e
	goto b
u:
	Fn28045(m, b)
	a = m.M
	d = e
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K&64 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	L = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto e
	}
	if K&128 != 0 {
		goto v
	}
	Fn9443(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	d = g
	goto b
p:
	Fn28045(m, b)
	a = m.M
	goto d
v:
	Fn28045(m, b)
	a = m.M
	goto e
}
func Fn9820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, h, K, L, k, N, l, O, n, P, Q, R, S, o, T int32
	var U, p, V, W, e, q, X, r, Y, Z, aa, s, t, u, ab, d int32
	var v, ac, ad, ae, w, af, ag, ah, ai, x, y, z, A, aj, B, ak int32
	var f, C, al, D, am, an, ao, E, ap, F, g, i, aq, ar, j, as int32
	var at, G, H, I, au, av, aw, ax, ay, az int32
	var c int64
	_, _, _, _ = Z, ah, an, au
	J = m.G0
	b = J - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 48
	if L&16 != 0 {
		goto e
	}
	k = 216
f:
	N = *(*int32)(unsafe.Add(a, uint32(K+k)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O&64 != 0 {
		goto g
	}
	n = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if P&8 != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	F = *(*int32)(unsafe.Add(a, _consts[80]))
	if F == 0 {
		goto c
	}
	g = F
k:
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aq == 8 {
		goto l
	}
	if i != 0 {
		H = i
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j != 0 {
		goto n
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if G != 0 {
		g = G
		goto k
	}
c:
	H = 0
m:
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	au = Fn10037(m, b - -64, b+44)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn10763(m, aw, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11805(m, ay+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = b + 112
	return
e:
	k = 220
	goto f
g:
	n = 6
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn11264(m, R+S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn11272(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if u == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d = ab
	v = u * 24
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ac != 0 {
		goto s
	}
t:
	x = 24
	y = v - x
	if y != 0 {
		d = d + x
		v = y
		goto r
	}
	goto b
a:
	return
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, _consts[80]))
	e = W + 48
	q = p
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if X != 0 {
		goto v
	}
w:
	Z = Fn11309(m, V, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = q - 1
	if s != 0 {
		e = e + 16
		q = s
		goto u
	}
	goto q
v:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	goto w
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ae != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = Fn11292(m, ag, ad, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
x:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	goto y
j:
	A = Fn11264(m, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[80]))
	f = ak + 48
	C = B
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if al != 0 {
		goto A
	}
B:
	an = Fn11309(m, A, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = C - 1
	if E != 0 {
		f = f + 16
		C = E
		goto z
	}
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
	goto B
l:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	I = ar
	goto o
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as != 1 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if at != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn9993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, h, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, c, E, F, i, d, j, G, H, I, J, K, L int32
	var N, O, P, Q, e, k, R, S, T, U, V, W, X, Y, f, l int32
	var Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai int64
	g = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(h)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 59
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	q = Fn9565(m, o, 9291237, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = Fn9989(m, l0, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	Fn9650(m, y, z, B, b+40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if D != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c != 0 {
		goto c
	}
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if P == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+280))
	if Z != 0 {
		goto f
	}
	Fn11806(m, f+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = af
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = ai
b:
	m.G0 = b + 80
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+280))
	if G != 0 {
		goto i
	}
	Fn11806(m, d+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = N
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ag
j:
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	if O != 0 {
		goto b
	}
	goto d
g:
	i = 6
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9650(m, j, d, I, b+40)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11805(m, b+40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(k)+280))
	if R != 0 {
		goto k
	}
	Fn11806(m, e+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = X
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = ah
	goto b
k:
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9650(m, k, e, T, b+40)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11805(m, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[58]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Fn9650(m, l, f, ab, b+40)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11805(m, b+40)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, C, c, t, u, D, E, g, h, v, w, F, G, b, k, H int32
	var I, l, J, K, L, d, n, N, O, i, P, Q, R, S, o, x int32
	var T, U, e, p, V, W, X, Y, Z, aa, f, ab, q, ac, ad, r int32
	var y, ae, af, ag, ah, z, ai, aj, ak, s, al, A, am, B, an, ao int32
	var ap int32
	_ = Z
	j = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if D == j {
		goto i
	}
	g = u
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if v&6 != 0 {
		goto k
	}
	switch v - 1 {
	case 0:
		goto l
	default:
		b = j
	case 7:
		goto m
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if H == 6 {
		goto n
	}
	l = Fn11650(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		d = l
		n = l
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	B = am - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ap + 56
i:
	Fn10105(m, t, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = 25638056
		goto j
	}
a:
	return 0
k:
	b = l0 + h
	goto d
m:
	w = l0 + h
	F = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if F != 0 {
		b = w
		goto d
	}
	Fn10105(m, h, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = 25638056
	goto d
l:
	b = h
	goto d
f:
	N = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	i = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, n, 2, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		goto o
	}
	Fn10374(m, k, n, c, b, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	n = I
	goto f
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch Q - 10 {
	case 0:
		goto p
	default:
		e = i
	case 5:
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if V&33554431 == 0 {
		goto g
	}
	Fn10373(m, p, e, b, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ad
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if y&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	goto c
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	x = o + 8
	T = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if T == 0 {
		e = x
		goto r
	}
	Fn10354(m, o, b, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = x
	goto h
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 1
	goto c
g:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[83])))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = e
	goto h
}
func Fn10527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, d, V, e, W, g, y, f, o, l, X, p, q, j, z, r int32
	var A, s, B, t, C, D, E, u, Y, F, v, G, H, n, Z, h int32
	var aa, ab, ac, ad, ae, I, af, J, ag, ah, ai, aj, k, ak, al, am int32
	var an, ao, ap, i, aq, ar, K, as, at, au, av, aw, L, ax, N, ay int32
	var az, c, O, aA, aB, aC, aD, aE, w, aF, P, aG, Q, aH, aI, aJ int32
	var R int32
	var b, S, x, T float64
	_, _ = am, aC
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + W
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y != 6 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < o {
		k = f
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o <= 47 {
		goto j
	}
k:
	p = f + 16
	q = d + 12
	j = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(z == 45)
	A = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		h = j
		goto c
	}
	B = l - r
	if 10 < B {
		h = j
		goto c
	}
	if base.B2i32(B == 10)&base.B2i32(51 <= s) != 0 {
		h = j
		goto c
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if z == 45 {
		goto l
	}
	C = 1
m:
	if l != C {
		goto n
	}
	n = t
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z == 45 {
		goto p
	}
	if n < 0 {
		h = j
		goto c
	}
q:
	h = 1
c:
	if h == 0 {
		k = f
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = aa
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	aC = Fn11310(m, aB, O, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aF == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aG - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11804(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = aJ + 28
s:
	m.G0 = d + 16
	return R
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	O = c
	goto r
t:
	Fn10548(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aw == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ax - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
u:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	Fn11872(m, 2, 9243495, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	c = au
	goto b
v:
	c = 1
	goto b
w:
	c = 0
	goto b
x:
	b = *(*float64)(unsafe.Add(a, uint32(g)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto y
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto z
	}
	i = base.I32_trunc_sat_f64_s(b)
g:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		c = i
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		c = i
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(i)) != 0 {
		c = i
		goto b
	}
	Fn11652(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = i
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	am = Fn11293(m, al, k, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
A:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	if ad != 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	k = aj
	goto d
C:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	c = ab
	goto b
i:
	switch y - 1 {
	case 0:
		goto A
	case 1:
		goto w
	case 2:
		goto v
	case 3:
		goto C
	case 4:
		goto x
	default:
		goto t
	case 8:
		goto u
	}
j:
	if o != 45 {
		k = f
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((X-58)&255) < 246 {
		k = f
		goto d
	}
	goto k
l:
	C = 2
	goto m
n:
	D = r ^ -1 + l
	E = t
	u = A + 1
D:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = (Y - 48) & 255
	if 9 < uint32(F) {
		h = j
		goto c
	}
	v = E*10 + F
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	G = 1
	H = D - G
	if H != 0 {
		D = H
		E = v
		u = u + G
		goto D
	}
	n = v
	goto o
p:
	if n-1 < 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - n
	goto q
a:
	return 0
B:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ae == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	J = af - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = ai
	goto s
y:
	Fn11653(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	i = 0
	goto g
z:
	Fn11653(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	S = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), S)), b)
	if base.F64_lt(x, float64(0)) != 0 {
		goto E
	}
	T = x
F:
	i = base.I32_trunc_sat_f64_u(T)
	goto g
E:
	T = base.F64_add(base.F64_ceil(x), S)
	goto F
}
func Fn10530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, S, T, f, c, x, g, o, l, U, p, q, j, y, r int32
	var z, s, A, t, B, C, D, u, V, E, v, F, G, n, W, h int32
	var X, Y, Z, aa, ab, ac, H, ad, I, ae, af, ag, ah, ai, aj, i int32
	var ak, al, J, am, an, ao, ap, aq, k, ar, as, at, au, av, aw, K int32
	var ax, L, ay, az, d, N, aA, aB, aC, aD, aE, O int32
	var b, P, w, Q float64
	_, _ = at, aC
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + T
	c = l0 + S
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 6 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < o {
		k = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o <= 47 {
		goto j
	}
k:
	p = g + 16
	q = e + 12
	j = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(y == 45)
	z = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		h = j
		goto d
	}
	A = l - r
	if 10 < A {
		h = j
		goto d
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= s) != 0 {
		h = j
		goto d
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if y == 45 {
		goto l
	}
	B = 1
m:
	if l != B {
		goto n
	}
	n = t
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 45 {
		goto p
	}
	if n < 0 {
		h = j
		goto d
	}
q:
	h = 1
d:
	if h == 0 {
		k = g
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = X
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	aC = Fn11310(m, aB, N, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aE + 28
s:
	m.G0 = e + 16
	return O
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	N = d
	goto r
t:
	Fn10548(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aw == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	at = Fn11293(m, as, k, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
u:
	Fn10101(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[26]))
	k = aq
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	Fn11872(m, 2, 9243495, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	d = ao
	goto b
w:
	d = 1
	goto b
x:
	d = 0
	goto b
y:
	b = *(*float64)(unsafe.Add(a, uint32(c)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto z
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = i
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = i
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(i)) != 0 {
		d = i
		goto b
	}
	Fn11652(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = i
	goto b
B:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[53]))
	if ab != 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	k = ah
	goto c
D:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = Z + 8
	goto h
E:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Y
	goto b
i:
	switch x {
	case 0:
		goto u
	case 1:
		goto B
	case 2:
		goto x
	case 3:
		goto w
	case 4:
		goto E
	case 5:
		goto y
	default:
		goto t
	case 9:
		goto v
	case 10:
		goto D
	}
j:
	if o != 45 {
		k = g
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((U-58)&255) < 246 {
		k = g
		goto c
	}
	goto k
l:
	B = 2
	goto m
n:
	C = r ^ -1 + l
	D = t
	u = z + 1
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	E = (V - 48) & 255
	if 9 < uint32(E) {
		h = j
		goto d
	}
	v = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = v
		u = u + F
		goto F
	}
	n = v
	goto o
p:
	if n-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - n
	goto q
a:
	return 0
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ac == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ad - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = ag
	goto s
z:
	Fn11653(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = 0
	goto f
A:
	Fn11653(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), P)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto G
	}
	Q = w
H:
	i = base.I32_trunc_sat_f64_u(Q)
	goto f
G:
	Q = base.F64_add(base.F64_ceil(w), P)
	goto H
}
func Fn10623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, k, G, H, f, t, u, I, J, g, K, L, b, v int32
	var w, N, x, i, O, P, y, Q, d, l, R, S, n, T, U, V int32
	var e, W, X, j, Y, Z, aa, ab, ac, o, z, p, ad, ae, af, ag int32
	var A, ah, ai, aj, B, ak, q, al, C, am, h, an, r, s, ao, D int32
	var ap, aq, ar int32
	var as int64
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if G == 12 {
		goto h
	}
	f = k
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if I == 0 {
		goto j
	}
	g = u
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if v != 8 {
		goto l
	}
	x = f
m:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O == 6 {
		goto n
	}
	y = Fn11655(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = y
	l = y
o:
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	n = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 1, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ac != 15 {
		o = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if ak == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	if C != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if an != 12 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if D&65280 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
f:
	Fn11804(m, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ar + 28
h:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	f = H
	goto i
j:
	Fn10105(m, t, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		g = 25638056
		goto k
	}
b:
	return 0
g:
	Fn10322(m, f, g, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	z = K & 3
	if z == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ad&33554431 == 0 {
		goto a
	}
	Fn10104(m, b, o, p, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
l:
	if v != 10 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if N != 8 {
		goto g
	}
	x = w + 8
	goto m
n:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	l = P
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	e = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 1, c, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if b == e {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[53]))
	if ab == 0 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if X != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y != 1 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	Fn9486(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, f, n, o, J, p, q, r, s, t, K, L, g, u int32
	var N, O, P, Q, R, h, S, T, c, v, U, V, W, b, X, Y int32
	var Z, w, aa, ab, x, y, z, ac, i, A, ad, e, ae, B, af, ag int32
	var d, C, ah, ai, j, k, aj, D, ak, al, l, am, E, an, F, ao int32
	var ap, aq, ar int32
	var as, at int64
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + I
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n != 8 {
		goto h
	}
	p = f
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t == 0 {
		goto j
	}
	g = s
	u = t
k:
	if u&255 != 6 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	v = N
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	b = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, 3, 0, l0+U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ab != b {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if D&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if am == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	F = an - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = m.G0
	m.G0 = ar + 32
	return aq + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = Fn11650(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if h != 0 {
		c = h
		v = h
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O)+8)))
	if P == 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto a
h:
	if n != 10 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto e
	}
	p = o + 8
	goto i
j:
	Fn10105(m, r, l0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
		g = 25638056
		u = L
		goto k
	}
b:
	return 0
p:
	Fn10101(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto q
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x&65280 == 0 {
		e = b
		goto f
	}
	if x&255 == 10 {
		goto r
	}
	i = b
s:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
	e = i
f:
	as = *(*int64)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(B))) = as
	goto a
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = y + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ac == 0 {
		e = z
		goto f
	}
	i = z
	goto s
o:
	at = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn9486(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, f, s, R, S, t, u, T, U, V, W, v, w, x, X, Y int32
	var y, Z, aa, z, ab, l, c, A, h, ac, B, ad, n, o, C, D int32
	var E, i, F, j, G, ae, b, H, af, ag, e, ah, ai, p, aj, ak int32
	var al, I, q, am, J, an, ao, K, L, ap, aq, ar, N, as, k, g int32
	var at, O, au, av, aw, r, ax, P, ay, az, aA, aB, d int32
	_, _ = R, an
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	if s == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(W+v&-2)))
	if w == 0 {
		goto i
	}
	l = s
	c = w
	A = v
j:
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if c != h {
		goto k
	}
	b = l
l:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = H
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ah == 0 {
		r = e
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai != 10 {
		k = e
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aj == 0 {
		goto n
	}
	Fn10108(m, e, f, 2, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aB + 28
c:
	m.G0 = f + 16
	return d
h:
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	t = S - 1
	*(*int32)(unsafe.Add(a, _consts[85])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if T != 1 {
		d = u
		goto c
	}
	U = Fn10127(m, l0, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[85])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
a:
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = Fn10055(m, X, Y, 384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+z&-2))) = y
	ab = *(*int32)(unsafe.Add(a, _consts[53]))
	l = ab
	c = y
	A = z
	goto j
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av&-1008 != 0 {
		goto b
	}
	Fn11215(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	N = p + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if as == 0 {
		r = N
		goto e
	}
	k = N
	goto f
g:
	if I&1 != 0 {
		goto s
	}
	an = 25493620
	ao = *(*int32)(unsafe.Add(a, _consts[85]))
	K = ao - 1
	*(*int32)(unsafe.Add(a, _consts[85])) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto t
	}
u:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ap != 1 {
		d = L
		goto c
	}
	aq = Fn10127(m, l0, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = al
	goto g
k:
	if c == 0 {
		I = A
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac&1 != 0 {
		goto w
	}
	E = h
x:
	i = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(i == c)
	if i == c {
		j = F
		goto d
	}
	if i != 0 {
		E = i
		goto x
	}
	j = F
d:
	G = j
y:
	if G == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	b = ae
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = ad
	o = B - 1
A:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = base.B2i32(C == c)
	if C == c {
		j = D
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto A
	}
	j = D
	goto d
z:
	G = 0
	goto y
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if am == 149 {
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = q
	J = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	d = J
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[85])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
r:
	Fn11804(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	Fn11600(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, U, V, W, k, X, w, Y, Z, l, aa, x, ab, y, ac, ad int32
	var ae, z, af, c, A, ag, ah, ai, aj, b, ak, al, am, an, n, ao int32
	var B, ap, C, aq, ar, as, at, o, au, av, D, aw, ax, p, ay, E int32
	var az, F, aA, aB, aC, aD, G, H, e, aE, I, aF, q, r, J, K int32
	var L, f, N, g, O, aG, s, h, i, aH, P, aI, aJ, Q, R, S int32
	var t, aK, u, aL, aM, d, T, aN, aO, aP, j, aQ int32
	v = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if X != 6 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if A != 0 {
		goto l
	}
	ai = Fn11584(m, c, z, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = ai
m:
	if b == 0 {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at != 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o&1 != 0 {
		goto o
	}
	D = o
p:
	if D != 0 {
		goto d
	}
	Fn10117(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ay == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	F = az - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aC&16 != 0 {
		s = c
		h = v
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aD != 8 {
		goto g
	}
	G = 776
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c == e {
		goto q
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aE&1 != 0 {
		goto r
	}
	L = e
s:
	f = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(f == c)
	if f == c {
		g = N
		goto b
	}
	if f != 0 {
		L = f
		goto s
	}
	g = N
b:
	O = g
t:
	if O == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = aG
	h = G
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = i + aH + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aI != 1 {
		goto u
	}
	S = P
v:
	t = S << 4
	aK = *(*int32)(unsafe.Add(a, _consts[88]))
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(aK-u) < uint32(t) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = u + t
	d = u
	T = h
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN
	j = l1 + 28
c:
	aQ = m.G0
	m.G0 = aQ + 32
	return j
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = 0
	Fn11878(m, w, 8758102, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aa == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = ae
	goto c
a:
	return 0
l:
	ag = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
	goto m
n:
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	if ak == 0 {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ao == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = as
	goto c
y:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn10091(m, c, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
o:
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	av = *(*int32)(unsafe.Add(a, uint32(au+o)))
	D = av
	goto p
g:
	Fn10092(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = aP
	goto c
q:
	s = H
	h = G
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if I == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+288))
	q = aF
	r = I - 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = base.B2i32(J == c)
	if J == c {
		g = K
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto B
	}
	g = K
	goto b
A:
	O = 0
	goto t
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Q) < uint32(i) {
		goto C
	}
	R = i
D:
	S = aJ + P - R
	goto v
C:
	R = Q
	goto D
w:
	aL = Fn10060(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	T = h | 262144
	goto x
}
func Fn10888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, x, y, z, f, n, o, p, A, B, C, D, E, F, q, G int32
	var H, h, c, I, J, b, g, e, K, r, L, i, s, j, k, N int32
	var O, d, t, P, u, v, Q, R, S, w, T, U, V, W, X, Y int32
	var Z int32
	var aa int64
	_, _, _, _ = y, O, Q, U
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto e
	}
	Y = Fn10491(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	y = Fn9574(m, l, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)+44))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(o) <= uint32(p) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+60))
	q = (F+(o-p)+n)<<4 + 48
	G = Fn9490(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = q
	c = G
g:
	if h != 0 {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 776
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e&255 != 8 {
		i = e
		goto c
	}
	if e&6291456 != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	i = e | 2097152
c:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i | 17170432
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[80])) = k
	if j&393216 == s {
		goto l
	}
	if j&131072 != 0 {
		goto m
	}
	if j&262144 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = l0
b:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	return X + 28 | 1
a:
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)+60))
	B = Fn9490(m, (A+n)<<4+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+60))
	h = E<<4 + 48
	c = B
	goto g
h:
	base.MemoryCopy(m, c, l0, h)
	goto i
j:
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	if K == 7408 {
		i = e
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[89])) = l0
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	return N + 28 | 1
m:
	return 1
n:
	O = 25638368
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[92])) = t
	aa = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, _consts[89])) = aa
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = P - d
	if u == 16384 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	if 31 < uint32(w) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[94]))
	if u != T {
		goto d
	}
	U = 25639492
	V = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, _consts[93])) = w + 1
	*(*int32)(unsafe.Add(a, _consts[95])) = d
	goto b
o:
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(v) <= 31 {
		goto p
	}
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	Q = 25639500
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, _consts[96])) = v + 1
	*(*int32)(unsafe.Add(a, _consts[97])) = d
	goto b
d:
	Fn9443(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, A, B, C, e, k, D, E, F, c, l, G, H int32
	var g, I, n, J, o, K, L, d, N, O, p, P, h, Q, q, R int32
	var r, S, T, f, i, U, s, V, W, j, X, t, Y, u, Z, aa int32
	var ab, v, ac, ad, w int32
	var ae, af int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if x&2 != 0 {
		goto d
	}
	Fn11805(m, b+56)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	if E&16 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&255 == 10 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	y = Fn10932(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
e:
	if k&255 == 12 {
		goto i
	}
	c = e
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G == 1 {
		goto k
	}
	if l&255 != 10 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Q == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c = F
	goto j
l:
	d = Fn9465(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = d
	goto n
k:
	if l&255 == 10 {
		goto m
	}
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if n&65280 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if s&65280 != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Y - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	goto p
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	goto h
}
func Fn10979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ac, b, ad, e, w, o, c, ae, af, x, ag, y, z, ah, h int32
	var i, j, A, p, B, q, C, D, ai, f, r, E, aj, ak, F, al int32
	var am, G, H, I, J, K, L, N, an, O, ao, P, Q, k, R, s int32
	var S, g, l, T, U, t, V, ap, u, n, W, aq, ar, X, Y, Z int32
	var aa, v, as, ab int32
	var at int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(b) < uint32(d) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = l0 + as
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(ab))) = 23161624
c:
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	w = d - b
	if uint32(w) <= uint32(d) {
		goto d
	}
	o = 0
e:
	c = Fn11264(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + af
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	Fn11270(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 4
	z = l0 + b<<(uint(y)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = ah + h<<(uint(y)%32)
	if uint32(d) <= uint32(e) {
		goto f
	}
	if uint32(e) <= uint32(b) {
		goto g
	}
	j = 0
	A = e - b
h:
	p = j + i
	B = j + z
	q = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if q != 0 {
		goto i
	}
	G = 1
j:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = G
	H = j + 16
	I = A - 1
	if I != 0 {
		j = H
		A = I
		goto h
	}
	J = H + i
	K = e + h - b
	L = e
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(N)+60))
	O = 4
	ao = *(*int32)(unsafe.Add(a, uint32(N)+44))
	P = b - e
	if uint32(P) <= uint32(b) {
		goto l
	}
	Q = 0
m:
	k = L
	R = J
	s = K
	S = l0 + an<<(uint(O)%32) + ao<<(uint(O)%32) + Q<<4 + 48
n:
	if uint32(k) < uint32(d) {
		goto o
	}
	v = s
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	goto c
d:
	o = w
	goto e
a:
	return 0
f:
	k = b
	R = i
	s = h
	S = z + 48
	goto n
g:
	J = i
	K = h
	L = b
	goto k
i:
	C = B + 48
	if q&255 != 10 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+16))
	f = D + 8
	r = ai
r:
	if r&65280 != 0 {
		goto s
	}
	F = r
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	*(*int32)(unsafe.Add(a, uint32(p+4))) = al
	G = F
	goto j
q:
	f = C
	r = q
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = ak
	goto t
l:
	Q = P
	goto m
o:
	g = S
	l = R
	T = d - k
u:
	U = 8
	t = *(*int32)(unsafe.Add(a, uint32(g+U)))
	if t != 0 {
		goto v
	}
	Y = 1
w:
	*(*int32)(unsafe.Add(a, uint32(l+U))) = Y
	Z = 16
	aa = T - 1
	if aa != 0 {
		g = g + Z
		l = l + Z
		T = aa
		goto u
	}
	v = d + s - k
	goto p
v:
	if t&255 == 10 {
		goto x
	}
	u = t
	n = g
y:
	if u&65280 != 0 {
		goto z
	}
	X = u
A:
	at = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = at
	Y = X
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)+16))
	u = ap
	n = V + 8
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = ar
	goto A
}
func Fn11368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, t, n, u, I, v, o, w, g, h, J, x, K, L, y int32
	var p, z, q, d, i, c, j, N, A, e, B, C, D, O, P, Q int32
	var R, S, T, U, V, W, f, X, Y, Z, aa, ab, ac, r, k, ad int32
	var ae, af, ag, ah, ai, aj, s, l, ak, al, am, E, F, G, an int32
	var ao, ap int64
	_ = Y
	H = m.G0
	b = H - 112
	m.G0 = b
	t = l0 + 132
	n = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(n+(u|I)<<2)))
	if v == -1 {
		goto i
	}
	o = v + n
	w = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if w == l2 {
		q = o
		goto f
	}
	g = o
	h = w
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != u {
		goto c
	}
	if h == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x != K {
		goto c
	}
	L = Fn28009(m, h+16, l2+16, x)
	a = m.M
	if L == 0 {
		q = g
		goto f
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto k
	}
	p = y + n
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if z != l2 {
		g = p
		h = z
		goto j
	}
	q = p
f:
	d = q
g:
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == j {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A&32 != 0 {
		goto m
	}
	if l0 != j {
		goto n
	}
	e = A
	B = 0
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 7
	if uint32(e&D) < uint32(C&D) {
		goto p
	}
	if B|int32(uint32(e&4)>>2) == 0 {
		goto q
	}
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if O&4 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if P&33554431 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q&33554431 == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	S = Fn11360(m, j, b+40, R, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S + 1 {
	case 0:
		goto s
	case 1:
		goto h
	default:
	}
b:
	m.G0 = b + 112
	return base.B2i32(d == 0)
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if s&2 != 0 {
		goto t
	}
	if s&1 != 0 {
		goto u
	}
	if s&268435456 != 0 {
		goto v
	}
	l = 8514011
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = am
	if ak&1 != 0 {
		goto w
	}
	E = 8605473
x:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if e&4 != 0 {
		goto y
	}
	F = 8907126
z:
	if e&1 != 0 {
		goto A
	}
	G = F
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	Fn11874(m, 64, 8562869, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&2 != 0 {
		goto C
	}
	if r&1 != 0 {
		goto D
	}
	if r&268435456 != 0 {
		goto E
	}
	k = 8514493
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = l2
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	Fn11874(m, 64, 8498476, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn11874(m, 64, 9032014, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = 0
	goto g
k:
	d = 0
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = N
	B = base.B2i32(l0 != i)
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C & -268435457
	goto r
s:
	V = Fn11378(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = Fn9479(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	Y = Fn11308(m, V, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	Fn11377(m, c, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
C:
	k = 8477682
	goto e
D:
	k = 8876335
	goto e
E:
	k = 8693426
	goto e
t:
	l = 8477100
	goto d
u:
	l = 8876096
	goto d
v:
	l = 8691348
	goto d
w:
	E = 9357320
	goto x
y:
	F = 8789122
	goto z
A:
	G = 8970458
	goto B
}
func Fn11546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, P, Q, R, t, u, S, T, U, V, e, v, W, X, Y, w int32
	var Z, x, aa, y, z, f, ab, ac, A, k, g, ad, b, c, ae, af int32
	var ag, B, ah, ai, aj, l, ak, C, D, al, am, an, n, ao, E, F int32
	var ap, aq, ar, o, as, at, G, au, av, aw, p, ax, ay, q, az, r int32
	var aA, H, I, d, aB, J, aC, aD, aE, s, aF, aG, K, h, L, aH int32
	var N, O, aI, aJ, i, aK int32
	var aL, aM int64
	_ = V
	j = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < j {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(R)+56))
	if t != 2075 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(U) {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 32
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	i = 0
b:
	aK = m.G0
	m.G0 = aK + 32
	return i
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	S = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		i = S
		goto b
	}
a:
	return 0
i:
	V = 25638692
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if W&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	aa = *(*int32)(unsafe.Add(a, _consts[100]))
	y = *(*int32)(unsafe.Add(a, uint32(x+(aa|e)<<2)))
	if y == -1 {
		k = v
		goto c
	}
	z = y
l:
	f = z + x
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ab != e {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ac != 0 {
		goto e
	}
	g = f
f:
	if g != 0 {
		goto m
	}
	b = j
n:
	c = 25639280
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= af {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto p
	}
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto r
	}
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if at != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto v
	}
w:
	r = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if H <= r {
		h = r
		goto d
	}
	I = l0 + 32
	d = I
x:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if aB != 0 {
		goto y
	}
z:
	K = d + 16
	if uint32(K) < uint32(I+H<<4) {
		d = K
		goto x
	}
	h = r
d:
	L = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	aH = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aH - L) >> 4
	i = h
	goto b
c:
	g = k
	goto f
k:
	X = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(e) < uint32(X) {
		goto A
	}
B:
	g = 0
	goto f
A:
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	w = Y + e<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if Z != 0 {
		k = w
		goto c
	}
	goto B
C:
	k = v
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != -1 {
		z = A
		goto l
	}
	goto C
m:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	b = ad
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	ah = *(*int32)(unsafe.Add(a, _consts[104]))
	if B == ah {
		goto D
	}
	l = B
E:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	ak = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ak + 16
	h = j
	goto d
D:
	Fn11225(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[102]))
	l = aj
	goto E
p:
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	al = *(*int32)(unsafe.Add(a, _consts[104]))
	if D == al {
		goto F
	}
	n = D
G:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	ao = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ao + 16
	goto q
F:
	Fn11225(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[102]))
	n = an
	goto G
r:
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	ap = *(*int32)(unsafe.Add(a, _consts[104]))
	if F == ap {
		goto H
	}
	o = F
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	as = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = as + 16
	goto s
H:
	Fn11225(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[102]))
	o = ar
	goto I
t:
	G = *(*int32)(unsafe.Add(a, _consts[102]))
	au = *(*int32)(unsafe.Add(a, _consts[104]))
	if G == au {
		goto J
	}
	p = G
K:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(p))) = aL
	ay = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ay + 16
	goto u
J:
	Fn11225(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[102]))
	p = aw
	goto K
v:
	az = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if az != 0 {
		h = q
		goto d
	}
	goto w
y:
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	aC = *(*int32)(unsafe.Add(a, _consts[104]))
	if J == aC {
		goto L
	}
	s = J
M:
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(s))) = aM
	aG = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aG + 16
	goto z
L:
	Fn11225(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[102]))
	s = aE
	goto M
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	i = N
	goto b
}
func Fn12327(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, f, L, u, A, ab, ac, b, h, ad, d, n, ae, B, C, D int32
	var q, af, ag, ah, ai, v, w, g, i, N, aj, O, ak, al, am, E int32
	var an, P, ao, x, ap, aq, ar, c, o, r, j, as, at, au, Q, R int32
	var F, av, S, aw, ax, ay, az, s, T, e, p, aA, G, H, I, t int32
	var aB, aC, aD, aE, y, z, J, k, U, aF, V, aG, aH, aI, W, aJ int32
	var aK, X, K, aL, Y, Z, aM, aN, l int32
	_, _ = ae, aA
	aa = m.G0
	f = aa - 128
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if L&524288 != 0 {
		goto k
	}
	u = 50000
l:
	A = int32(uint32(L)>>17) & 1
	ab = Fn12402(m, l0, f+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = ab
	h = 0
m:
	ad = Fn12325(m, b, A)
	a = m.M
	if ad == 0 {
		goto n
	}
	if b <= 127 {
		goto o
	}
	d = f + 16 + h
	n = 0
	if d == n {
		v = n
		goto c
	}
	if b < 0 {
		v = n
		goto c
	}
	if 128 <= uint32(b) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	v = 1
c:
	w = v
d:
	g = w + h
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aj == 10 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = al + 1
s:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N + am
	E = Fn12402(m, l0, f+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g < 100 {
		b = E
		h = g
		goto m
	}
	P = g << 1
	ao = *(*int32)(unsafe.Add(a, _consts[105]))
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if x == 0 {
		goto t
	}
	if g != 0 {
		goto u
	}
v:
	ar = Fn12325(m, E, A)
	a = m.M
	if ar == 0 {
		goto w
	}
	c = E
	o = g
	r = x
	j = P
x:
	if o+10 <= j {
		goto y
	}
	if uint32(u) <= uint32(j) {
		goto z
	}
	Q = 1
	R = int32(uint32(j+Q) >> (uint(Q) % 32))
	if u-R < j {
		goto A
	}
	F = R + j
B:
	av = *(*int32)(unsafe.Add(a, _consts[106]))
	S = m.T0[av].(func(*base.Module, int32, int32) int32)(m, r, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S != 0 {
		s = S
		T = F
		goto g
	}
	Fn12391(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[ay].(func(*base.Module, int32))(m, r)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = 0
b:
	m.G0 = f + 128
	return l
k:
	u = 10000000
	goto l
a:
	return 0
n:
	Y = 0
	if h == Y {
		l = Y
		goto b
	}
	Z = Fn12688(m, f+16, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Z != 0 {
		l = Z
		goto b
	}
	Fn12391(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = 0
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(f+16+h))) = uint8(b)
	g = h + 1
	goto q
p:
	ae = base.B2i32(uint32(b) < 2048)
	if uint32(b) < 2048 {
		goto C
	}
	if uint32(b) < 65536 {
		goto D
	}
	if 1114111 < uint32(b) {
		v = n
		goto c
	}
	B = 1
	C = 240
	D = 18
	q = 12
h:
	af = C | int32(uint32(b)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	ag = int32(uint32(b)>>(uint(q)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ag)
	if uint32(b) < 2048 {
		goto E
	}
	ah = int32(uint32(b)>>(uint(q-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ah)
	if B == 0 {
		goto F
	}
	ai = int32(uint32(b)>>(uint(q-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ai)
	w = d + 4 - d
	goto d
C:
	B = n
	C = 192
	D = 6
	q = 0
	goto h
D:
	B = n
	C = 224
	D = 12
	q = 6
	goto h
E:
	w = d + 2 - d
	goto d
F:
	w = d + 3 - d
	goto d
r:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ak + O
	goto s
t:
	Fn12391(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = 0
	goto b
u:
	base.MemoryCopy(m, x, f+16, g)
	goto v
i:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(X+K))) = uint8(aL)
	l = K
	goto b
w:
	X = g
	K = x
	goto i
G:
	X = J
	K = s
	goto i
g:
	if c <= 127 {
		goto H
	}
	e = o + s
	p = 0
	if e == p {
		y = p
		goto e
	}
	if c < 0 {
		y = p
		goto e
	}
	if 128 <= uint32(c) {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	y = 1
e:
	z = y
f:
	J = z + o
J:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aF == 10 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aH + 1
L:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U + aI
	W = Fn12402(m, l0, f+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn12325(m, W, A)
	a = m.M
	if aK != 0 {
		c = W
		o = J
		r = s
		j = T
		goto x
	}
	goto G
y:
	s = r
	T = j
	goto g
z:
	Fn12396(m, l0, 110, 8687383)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[at].(func(*base.Module, int32))(m, r)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	goto b
A:
	F = u
	goto B
H:
	*(*uint8)(unsafe.Add(a, uint32(o+s))) = uint8(c)
	J = o + 1
	goto J
I:
	aA = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto M
	}
	if uint32(c) < 65536 {
		goto N
	}
	if 1114111 < uint32(c) {
		y = p
		goto e
	}
	G = 1
	H = 240
	I = 18
	t = 12
j:
	aB = H | int32(uint32(c)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aB)
	aC = int32(uint32(c)>>(uint(t)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aC)
	if uint32(c) < 2048 {
		goto O
	}
	aD = int32(uint32(c)>>(uint(t-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aD)
	if G == 0 {
		goto P
	}
	aE = int32(uint32(c)>>(uint(t-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aE)
	z = e + 4 - e
	goto f
M:
	G = p
	H = 192
	I = 6
	t = 0
	goto j
N:
	G = p
	H = 224
	I = 12
	t = 6
	goto j
O:
	z = e + 2 - e
	goto f
P:
	z = e + 3 - e
	goto f
K:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aG + V
	goto L
}
func Fn12997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, P, b, Q, r, R, s, t, u, k, j, v, w, S, T, U int32
	var x, V, y, z, W, A, B, C, X, f, g, D, h, d, e, i int32
	var E, F, G, Y, Z, aa, ab, H, ac, I, l, n, ad, o, p, ae int32
	var q, af, ag, J, K, L, ah, N, O, ai, aj, ak, al, am, an, ao int32
	var ap int32
	_ = Z
	c = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	if l0 == c {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch Q - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
d:
	m.G0 = b + 48
	return
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if E != 0 {
		goto j
	}
	l = d
	n = e
k:
	if n != 0 {
		o = l
		p = n
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = l
	p = ad
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	ae = m.G0
	q = ae - 16
	m.G0 = q
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if af == 2 {
		goto f
	}
	if l1 != 1 {
		goto l
	}
	J = 12
m:
	K = *(*int32)(unsafe.Add(a, uint32(J+l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K|L != 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, _consts[107]))
	N = ah
	O = 25697592
o:
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	aj = Fn12272(m, L, N, ai, l0, h, 17, l2, l1, p, o, l6, l7, l8, 0, i, l5, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if 0 <= aj {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, am, an, ao, 17, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
f:
	m.G0 = q + 16
	goto d
b:
	D = 0
	h = D
	d = f
	e = g
	i = D
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	Fn13013(m, l0, l3, l2, l1, l6, l7, l8, l5, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto d
i:
	if l4 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y == 0 {
		f = l4
		g = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if z == 0 {
		f = l4
		g = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = 0
	B = l4
	C = W
r:
	h = A
	d = B
	e = C
	i = c
	goto a
p:
	r = 0
	if l3 != 0 {
		h = l3
		d = r
		e = c
		i = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if R < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		h = t
		d = r
		e = c
		i = c
		goto a
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u == 0 {
		goto s
	}
	k = 0
	j = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if j == k {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if w != 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+32))
	U = *(*int32)(unsafe.Add(a, uint32(j)+28))
	h = k
	d = U
	e = v
	i = T
	goto a
s:
	f = 0
	g = c
	goto b
t:
	A = k
	B = 0
	C = c
	goto r
u:
	S = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = S
	g = v
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(x)+72))
	f = l4
	g = V
	goto b
c:
	return
j:
	if d != 0 {
		goto v
	}
	F = 0
w:
	if F != 0 {
		o = d
		p = e
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	Z = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, Y, b+40, b+44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto x
	}
	H = ab
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d != 0 {
		goto z
	}
	I = ac
A:
	l = I
	n = H
	goto k
v:
	F = e
	goto w
x:
	H = e
	goto y
z:
	I = d
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ag + 1
	J = 8
	goto m
n:
	N = K
	O = l0 + 4
	goto o
}
func Fn13002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, n, C, D, E, F, G, e, h, H, i, j, o int32
	var I, c, J, K, L, N, p, O, P, Q, R, S, f, q, r, T int32
	var U, V, W, X, Y, s, Z, aa, ab, t, ac, ad, k, l, ae, af int32
	var ag, ah, ai, u, aj, v, ak, w, al, am, an, d, x, ao, g, ap int32
	var y, aq, ar int32
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn13006(m, b+12, l0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn12703(m, B, 9294120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch D - 4 {
	case 0, 1:
		goto j
	default:
	case 10:
		goto k
	case 11:
		goto l
	}
c:
	e = 9294579
d:
	h = Fn12703(m, n, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if i&256 != 0 {
		j = 8814776
		goto f
	}
	if i&64 != 0 {
		j = 8810539
		goto f
	}
	if i&128 == 0 {
		c = h
		goto m
	}
	j = 8812399
f:
	o = Fn12703(m, h, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = o
m:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 4 {
	case 0, 1:
		goto n
	default:
	case 10:
		goto o
	case 11:
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = Fn12703(m, c, 9273728)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	P = *(*int32)(unsafe.Add(a, uint32(l4)+88))
	if P != 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+112))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto r
	}
s:
	if q == 0 {
		goto t
	}
	V = Fn12689(m, 8389274)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn12703(m, V, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = Fn12703(m, X, 8389020)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		t = s
		goto g
	}
	aa = Fn12703(m, s, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = aa
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k != 0 {
		goto v
	}
	l = 0
h:
	ae = Fn12689(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn12709(m, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = Fn12703(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = Fn12703(m, u, 9273729)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		d = v
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[al].(func(*base.Module, int32))(m, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = an
b:
	x = Fn12703(m, d, 9344683)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	g = 0
	Fn12997(m, l0, 2, l1, l2, g, x, l3, g, g, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto w
	}
i:
	m.G0 = b + 16
	return
a:
	return
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+60)))
	if G&1 != 0 {
		goto c
	}
	e = 9293719
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if F&2 != 0 {
		goto c
	}
	e = 9293719
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if E&8 != 0 {
		goto c
	}
	e = 9293719
	goto d
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+60)))
	if N&1 == 0 {
		d = c
		goto b
	}
	goto e
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if L&2 != 0 {
		goto e
	}
	d = c
	goto b
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if K&8 != 0 {
		goto e
	}
	d = c
	goto b
q:
	Q = Fn12703(m, p, 9158493)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	l = S
	goto h
r:
	T = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[T].(func(*base.Module, int32))(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
g:
	ac = Fn12703(m, t, 9247502)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = ac
	goto u
t:
	if f != 0 {
		l = f
		goto h
	}
	t = 0
	goto g
w:
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[aq].(func(*base.Module, int32))(m, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var D, b, s, E, q, F, d, G, H, e, I, J, t, K, L, u int32
	var N, O, P, Q, v, R, n, f, w, S, x, T, g, U, h, V int32
	var i, W, o, j, X, c, k, y, Y, z, Z, p, r, aa, A, ab int32
	var ac, ad, ae, B, af, l int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, C, as, at int64
	D = m.G0
	b = D - 192
	m.G0 = b
	s = Fn15501(m, l0, 9101809, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	q = Fn15176(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn15497(m, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15503(m, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	if d == e {
		l = e
		goto b
	}
	if 250 <= uint32(l5) {
		goto d
	}
	u = Fn15178(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u <= 0 {
		goto e
	}
	n = b + 32
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = 8855566
	f = b + 8
	w = 0
	if q == w {
		x = w
		goto f
	}
	S = Fn28022(m, q)
	a = m.M
	x = S
f:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8445663
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ah
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 23326142
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 23326146
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8417391
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = al
	i = b + 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8715641
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	o = b + 132
	if l6 != 0 {
		goto g
	}
	c = o
h:
	if l1 != 0 {
		goto i
	}
	p = c
j:
	r = b + 8
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(r))) = C
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = at
	A = Fn15499(m, d, l8, l9, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15498(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l10 == 0 {
		goto c
	}
	if 0 < A {
		goto c
	}
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8987953, 98, 8420444)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 20, 786691, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	l = base.B2i32(0 < A)
b:
	m.G0 = b + 192
	return l
a:
	return 0
d:
	if l10 != 0 {
		goto k
	}
l:
	Fn15498(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = e
	goto b
k:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8987953, 59, 8420444)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 20, 367, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
e:
	Fn15498(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l10 == 0 {
		l = e
		goto b
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8987953, 68, 8420444)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 20, 786691, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = e
	goto b
g:
	j = b + 8
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8999763
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ap
	c = b + 152
	goto h
i:
	k = b + 8
	y = 0
	if l1 == y {
		z = y
		goto m
	}
	Y = Fn28022(m, l1)
	a = m.M
	z = Y
m:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = 8549627
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	p = c + 20
	goto j
}
func Fn13791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, I, b, p, u, J, v, K, h, L, N, O, c, f, P, Q int32
	var R, g, S, T, w, U, x, V, W, X, y, Y, Z, aa, z, A int32
	var ab, ac, B, k, ad, C, ae, af, D, ag, q, ah, E, r, ai, F int32
	var s, l, n, t, aj, ak, al, am, o, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, d, e, ay, G int32
	var i, az, H, aA, aB int64
	j = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	u = Fn15180(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= u {
		goto g
	}
	G = j
h:
	m.G0 = b + 96
	return G
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	v = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2588))
	if K == v {
		goto i
	}
	c = p
	f = v
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2454))
	*(*int32)(unsafe.Add(a, uint32(b)+74)) = Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2458)))
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(aa)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	A = 8
	ab = z<<(uint(A)%32) | int32(uint32(z)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(ab)
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ac)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	k = 8
	ad = B<<(uint(k)%32) | int32(uint32(B)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+81)) = uint16(ad)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	ae = C<<(uint(k)%32) | int32(uint32(C)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+83)) = uint16(ae)
	if l3 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if af != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if D == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	q = ag
n:
	if q == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = ah & 983047
p:
	if E != 2 {
		goto c
	}
	r = 1
	if c == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ai
r:
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(s-672) < 4 {
		l = r
		goto d
	}
	if s == 4 {
		l = r
		goto d
	}
	if s == 64 {
		l = r
		goto d
	}
	l = 0
d:
	if l == 0 {
		goto c
	}
	n = b + 32
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(n))) = 8773945
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(t))) = H
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aB
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = Fn15718(m, ak, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	d = 0
	e = f
b:
	Fn15083(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = d
	goto h
i:
	h = Fn15082(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	N = Fn15098(m, h, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = j
		e = h
		goto b
	}
	c = h
	f = h
	goto j
s:
	d = j
	e = 0
	goto b
t:
	az = *(*int64)(unsafe.Add(a, uint32(l0+2452)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	goto l
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2592))
	if Q == 0 {
		goto t
	}
	R = m.G0
	g = R - 48
	m.G0 = g
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	if c == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if V != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8976636, 723, 8703767)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 6, 132, y, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = g + 48
	d = j
	e = f
	goto b
u:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8976636, 718, 8703767)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 786690, w, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
c:
	o = 0
	an = Fn15547(m, c, b+72, 13)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an <= 0 {
		d = o
		e = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = Fn15547(m, c, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		d = o
		e = f
		goto b
	}
	at = Fn15549(m, c, l2, b+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		d = o
		e = f
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 0 {
		goto v
	}
f:
	d = 1
	e = f
	goto b
m:
	q = 0
	goto n
o:
	E = 0
	goto p
q:
	F = 0
	goto r
v:
	aw = Fn13835(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = o
		e = f
		goto b
	}
	goto f
	goto f
}
func Fn14034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, ak, k, al, am, Q, I, R, an, ao, J, l, S, T, U, K int32
	var ap, h, aq, V, b, ar, W, as, at, L, n, au, av, N, o, aw int32
	var X, Y, ax, ay, az, Z, aa, ab, aA, c, aB, aC, aD, aE, aF, aG int32
	var aH, O, p, ac, q, ad, r, ae, P, af, i, aI, aJ, aK, aL, aM int32
	var aN, aO, s, j int32
	var d, t, u, v, w, x, y, z, ag, e, ah, f, A, B, C, D int64
	var E, F, G, ai, g, aj int64
	H = 0
	ak = m.G0
	k = ak - 16
	m.G0 = k
	if l2 == 257 {
		goto f
	}
	al = Fn15939(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto f
	}
	j = H
b:
	m.G0 = k + 16
	return j
f:
	Q = k + 12
	I = 0
	if Q == I {
		J = I
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R == 0 {
		J = I
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an - ao
	J = 1
g:
	if J == 0 {
		j = H
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l < 0 {
		j = H
		goto b
	}
	if l2 == 257 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	S = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	T = l - 12
	*(*int32)(unsafe.Add(a, uint32(S)+304)) = T
	*(*int32)(unsafe.Add(a, uint32(S)+292)) = T
	if l2 == 3 {
		goto h
	}
m:
	U = base.B2i32(l2 == 257)
	K = 0
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aq != 0 {
		s = K
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	b = Fn15906(m, 40, 8978793, 76)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if b == 0 {
		s = K
		goto d
	}
	if V == 0 {
		L = K
		goto i
	}
	W = Fn15905(m, V, 8978793, 80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if W != 0 {
		L = W
		goto i
	}
	Fn15908(m, b, 8978793, 81)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	s = 0
d:
	m.G0 = h + 16
	if s != 0 {
		goto h
	}
	j = 0
	goto b
a:
	return 0
h:
	j = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	n = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if n != 0 {
		goto n
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	o = *(*int32)(unsafe.Add(a, uint32(N)+292))
	if l2 == 257 {
		goto p
	}
	if o+12 != n {
		goto j
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(N)+296)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(Y)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N)+288)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	Z = 1
	aa = Y<<(uint(Z)%32) - U
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aa)
	ab = 8
	aA = int32(uint32(aa) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aA)
	c = Fn13413(m, h+ab, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+276))
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if p != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	i = c
c:
	if i != 0 {
		s = Z
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15908(m, aI, 8978793, 109)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15908(m, aK, 8978793, 110)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15908(m, b, 8978793, 111)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn13414(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	base.MemoryCopy(m, L, av, n)
	goto o
j:
	Fn14027(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw == 256 {
		goto t
	}
	X = 1
u:
	if X+o == n {
		goto q
	}
	goto j
t:
	X = 3
	goto u
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15908(m, aC, 8978793, 109)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15908(m, aE, 8978793, 110)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15908(m, b, 8978793, 111)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	i = c
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if P == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	i = c
	goto c
x:
	q = p
	ad = ac
y:
	if ad == 0 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto v
	}
	f = *(*int64)(unsafe.Add(a, uint32(r)))
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	ai = f<<(uint(A)%64) | f&B<<(uint(C)%64) | (f&D<<(uint(E)%64) | f&F<<(uint(G)%64)) | (int64(uint64(f)>>(uint(G)%64))&F | int64(uint64(f)>>(uint(E)%64))&D | (int64(uint64(f)>>(uint(C)%64))&B | int64(uint64(f)>>(uint(A)%64))))
	g = *(*int64)(unsafe.Add(a, uint32(c)))
	aj = g<<(uint(A)%64) | g&B<<(uint(C)%64) | (g&D<<(uint(E)%64) | g&F<<(uint(G)%64)) | (int64(uint64(g)>>(uint(G)%64))&F | int64(uint64(g)>>(uint(E)%64))&D | (int64(uint64(g)>>(uint(C)%64))&B | int64(uint64(g)>>(uint(A)%64))))
	ae = base.B2i32(uint64(aj) < uint64(ai)) - base.B2i32(uint64(ai) < uint64(aj))
	if ae <= 0 {
		q = r
		ad = ae
		goto y
	}
	P = q
	af = r
	goto k
s:
	d = *(*int64)(unsafe.Add(a, uint32(p)))
	t = 56
	u = 65280
	v = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	ag = d<<(uint(t)%64) | d&u<<(uint(v)%64) | (d&w<<(uint(x)%64) | d&y<<(uint(z)%64)) | (int64(uint64(d)>>(uint(z)%64))&y | int64(uint64(d)>>(uint(x)%64))&w | (int64(uint64(d)>>(uint(v)%64))&u | int64(uint64(d)>>(uint(t)%64))))
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	ah = e<<(uint(t)%64) | e&u<<(uint(v)%64) | (e&w<<(uint(x)%64) | e&y<<(uint(z)%64)) | (int64(uint64(e)>>(uint(z)%64))&y | int64(uint64(e)>>(uint(x)%64))&w | (int64(uint64(e)>>(uint(v)%64))&u | int64(uint64(e)>>(uint(t)%64))))
	ac = base.B2i32(uint64(ah) < uint64(ag)) - base.B2i32(uint64(ag) < uint64(ah))
	if ac <= 0 {
		goto x
	}
	P = 0
	af = p
	goto k
z:
	i = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	i = c
	goto c
}
func Fn14056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, x, e, y, z, A, B, C, D, E, F, G, f, H, g, I int32
	var J, h, K, L, b, N, d, O, P, i, Q, j, R, S, k, l int32
	var T, U, V, W, X, Y, n, Z, o, aa, ab, ac, ad, p, q, ae int32
	var r, af, s, ag, t, u, ah, ai, v, aj, ak, al, am, w int32
	_ = V
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if l1 != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(g)+116))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+40)))
	if J&8 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 772 {
		goto b
	}
	if h == 65536 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if L != 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = 1
b:
	if e == 0 {
		goto e
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+2608)) = b
	Fn13422(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+116))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	i = P & 8
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q != 0 {
		goto k
	}
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k < 772 {
		goto d
	}
	if k == 65536 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if T&1 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	V = Fn13664(m, l, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Y != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9011
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = aa + 1
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+40)))
	if ad&8 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+268)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(p)+264)) = q
	Fn13388(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if r != 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+176))
	Fn13995(m, l0, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	t = s
p:
	if e != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+116))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+40)))
	if ai&8 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 772 {
		goto c
	}
	if v == 65536 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aj == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ak != 0 {
		goto g
	}
c:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, x, 32, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	if l2 != 0 {
		goto q
	}
	Fn13995(m, l0, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 2
r:
	return w
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 == 0 {
		goto s
	}
t:
	D = Fn13540(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto j
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn14500(m, B)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
		goto t
	}
a:
	return 0
u:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1445, 8842687)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
k:
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 772 {
		goto h
	}
	if j != 65536 {
		goto v
	}
h:
	Fn13579(m, l0, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9010
	goto n
d:
	Fn13579(m, l0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+104))
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = Z + 1
	goto m
o:
	Fn13995(m, l0, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = r
	goto p
q:
	w = 1
	goto r
}
func Fn14075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, c, x, e, y, z, A, B, f, C, D, E, F, G, H int32
	var I, g, J, K, h, L, N, i, O, P, j, k, Q, l, n, o int32
	var p, R, S, q, T, r, s, U, V, W, X, Y, Z, aa, ab, t int32
	var ac, u, ad, ae, af, ag, ah, ai, aj, ak, b, d, al int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	c = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch x - 1 {
	case 0:
		goto d
	default:
		b = c
	case 20:
		goto h
	case 22:
		goto i
	case 23:
		goto j
	case 36:
		goto k
	case 38:
		goto l
	case 49:
		goto m
	}
a:
	d = b
c:
	al = m.G0
	m.G0 = al + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+116))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+40)))
	if ak&8 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 2
	goto c
d:
	u = 1
	ad = Fn14056(m, l0, u, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = ad
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if base.B2i32(r&2048 == 0)&base.B2i32(s != 9) != 0 {
		b = c
		goto a
	}
	if r&8192 == 0 {
		goto d
	}
	if s == 12 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if U != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+116))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, 161)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn15027(m, 8979249, 977, 8720801)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = 0
	Fn13998(m, l0, 80, 786691, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	d = 0
	goto c
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+116))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if Q&8 != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l < 772 {
		goto f
	}
	if l != 65536 {
		b = c
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	p = *(*int32)(unsafe.Add(a, uint32(o)+716))
	if p == 0 {
		goto p
	}
	if n == p {
		goto e
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn15027(m, 8979249, 946, 8720801)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	q = 0
	Fn13998(m, l0, 80, 786691, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = 0
	goto c
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(g)+116))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+40)))
	if K&8 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 2
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+116))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+40)))
	if I&8 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 1
	d = 2
	goto c
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+116))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+40)))
	if E&8 == f {
		b = c
		goto a
	}
	Fn13389(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 2
	goto c
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 == e {
		b = c
		goto a
	}
	Fn13389(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		d = 2
		goto c
	}
b:
	return 0
q:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 772 {
		b = c
		goto a
	}
	if h == 65536 {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
	if L != 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if N != 0 {
		b = c
		goto a
	}
	i = 0
	O = Fn14056(m, l0, i, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = O
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(o)+716)) = n
	goto e
o:
	d = 3
	goto c
n:
	d = 0
	goto c
}
func Fn14112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, d, x, y, z, f, A, n, o, B, C, g, p, q, D int32
	var E, r, h, F, i, G, b, j, s, H, I, t, J, K, k, L int32
	var N, O, P, Q, R, S, T, u, U, V, W, v, X, Y, Z, aa int32
	var ab, ac, l, ad, e int32
	w = m.G0
	c = w - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	if l2 <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto c
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(l2+d-1))))
	if 0 <= x {
		goto g
	}
c:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8978111, 260, 9030629)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 13, 216, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 32
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	o = Fn16144(m, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	v = Fn16134(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l0 != 0 {
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + l2
	e = v
	goto b
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8978111, 290, 9030629)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 13, 216, l, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = l
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == 128 {
		goto e
	}
	if l2 != 1 {
		goto k
	}
l:
	if l0 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if F&1 != 0 {
		b = h
		goto m
	}
f:
	i = Fn15906(m, 24, 8978111, 352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	b = i
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn15908(m, j, 8978111, 309)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = Fn15905(m, l2, 8978111, 310)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K | 8
	k = t
q:
	if l2 != 0 {
		goto r
	}
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if L&4 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2 + s
	e = b
	goto b
k:
	g = d
	p = l2 - 1
x:
	q = g + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D == 128 {
		goto y
	}
z:
	r = p - 1
	if r != 0 {
		g = q
		p = r
		goto x
	}
	goto l
y:
	E = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= E {
		goto e
	}
	goto z
d:
	e = 0
	goto b
p:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8978111, 335, 9030629)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 13, l2, u, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l0 != 0 {
		goto A
	}
B:
	Fn14113(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 <= H {
		k = j
		goto q
	}
	goto o
r:
	base.MemoryCopy(m, k, s, l2)
	goto s
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, N, 8978111, 318)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, P, 8978111, 319)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R & -5
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto w
A:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == b {
		goto d
	}
	goto B
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14113(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto j
}
func Fn14564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, A, B, C, q, D, f, E, F, b, k, G, H, I, r int32
	var J, c, K, d, L, l, N, O, g, P, Q, R, h, S, T, s int32
	var U, V, W, X, Y, Z, t, aa, n, o, ab, ac, ad, ae, af, e int32
	var ag, ah, u, ai, aj, ak, v, al, am, p, w, an, ao, ap, aq, ar int32
	var x, y, z, as, at, au, av, aw, ax int32
	_, _, _, _, _, _, _ = ab, ad, al, ao, as, au, aw
	i = 0
	j = Fn14296(m, 23373900)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	f = Fn14319(m, j, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l3&4096 != 0 {
		goto g
	}
	aq = Fn14549(m, l4, f, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = aq
h:
	y = x
i:
	z = 0
	as = Fn14304(m, f, 11, z, z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn14320(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn14297(m, j)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return y
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8986562, 112, 9202831)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 13, 524320, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
g:
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if k != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8985472, 67, 9101633)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 13, 202, r, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = i
e:
	m.G0 = b + 16
	if e == 0 {
		goto l
	}
	aj = Fn14563(m, l2, e, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 0
	al = Fn14304(m, e, 11, v, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = e
m:
	w = Fn14320(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn14297(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if w != f {
		p = w
		goto m
	}
	x = aj
	goto h
n:
	c = Fn15906(m, 24, 8985472, 70)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn14296(m, 23350604)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	l = Fn14319(m, d, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	O = m.G0
	g = O - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9555
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 9554
	P = Fn14304(m, d, 149, 0, g+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = g + 16
	if P <= 0 {
		goto c
	}
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 9557
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 9556
	S = Fn14304(m, d, 151, 0, h+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = h + 16
	if S <= 0 {
		goto c
	}
	s = 0
	U = Fn14304(m, d, 153, s, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, b+12, l4, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		n = d
		o = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	e = t
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if G != 0 {
		goto n
	}
	goto k
d:
	ab = Fn14320(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn14297(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15908(m, o, 8985472, 125)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = i
	goto e
b:
	n = i
	o = c
	goto d
c:
	n = d
	o = c
	goto d
l:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8986562, 79, 8700951)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 13, 524295, u, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 0
	goto i
}
func Fn14621(m *base.Module, l0 int32) {
	a := m.M
	var p, S, T, r, s, t, U, V, W, X, Y, Z, aa, u, ab, v int32
	var ac, d, ad, ae, af, w, f, k, ag, ah, ai, g, x, aj, y, z int32
	var c, ak, A, al, B, C, am, an, D, ao, ap, aq, ar, as, e, at int32
	var E, h, l, au, av, aw, b, ax, ay, az, aA, aB, aC, F, aD, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, I, aL, J, aM, aN, aO, K, n int32
	var L, aP, N, i, q, o, aQ, aR, aS, j, aT, aU, aV, aW, O, P int32
	var aX, Q, aY, aZ, R, a0 int32
	_, _, _, _ = U, ad, aE, aV
	p = 0
	if l0 != 0 {
		goto i
	}
	r = p
	s = 0
j:
	if l0 != 0 {
		goto k
	}
	t = 0
l:
	U = Fn15030(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn16144(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 22 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		d = p
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	d = ac
f:
	ad = Fn15031(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	w = af
o:
	if 0 < w {
		goto p
	}
q:
	z = 0
	if l0 != 0 {
		goto r
	}
	c = z
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn16144(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if A == 1059 {
		goto t
	}
	B = 0
u:
	if A == 23 {
		goto v
	}
	C = B
w:
	switch C - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8976183, 57, 8809455)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 46, 107, D, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = z
g:
	if e == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	E = at
A:
	if 0 < E {
		goto B
	}
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Fn16144(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	switch J - 22 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if J != 1059 {
		goto F
	}
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if K == 0 {
		goto h
	}
	n = K
G:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aP
I:
	if N <= 0 {
		goto h
	}
	i = 0
J:
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	if q == o {
		j = o
		goto c
	}
	if i < 0 {
		j = o
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ <= i {
		j = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+i<<2)))
	j = aS
c:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if aT == 0 {
		goto K
	}
L:
	O = i + 1
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aX
N:
	if O < Q {
		i = O
		goto J
	}
h:
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = S
	s = T
	goto j
k:
	t = l0 + 8
	goto l
a:
	return
m:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8987065, 30, 8922858)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 46, 108, u, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = p
	goto f
n:
	w = -1
	goto o
p:
	f = 0
O:
	k = 0
	if d == k {
		g = k
		goto d
	}
	if f < 0 {
		g = k
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= f {
		g = k
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+f<<2)))
	g = ai
d:
	if g != 0 {
		goto P
	}
Q:
	x = f + 1
	if d == 0 {
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aj
S:
	if x < y {
		f = x
		goto O
	}
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = t
	goto Q
R:
	y = -1
	goto S
r:
	c = l0 + 8
	goto s
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e = as
	goto g
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = aq
	goto g
t:
	B = 2
	goto u
v:
	C = 1
	goto w
z:
	E = -1
	goto A
B:
	h = 0
T:
	l = 0
	if e == l {
		b = l
		goto e
	}
	if h < 0 {
		b = l
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= h {
		b = l
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+h<<2)))
	b = aw
e:
	if b == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch ax {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
	case 5:
		goto Y
	}
b:
	H = h + 1
	if e == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	I = aK
aa:
	if H < I {
		h = H
		goto T
	}
	goto C
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+44)) = c
	goto b
X:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = c
	goto b
W:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = c
	goto b
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if c == 0 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aC
ac:
	if c == 0 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aD
ae:
	aE = Fn17097(m, aB, F, G)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
V:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = c
	goto b
ab:
	F = 0
	goto ac
ad:
	G = 0
	goto ae
Z:
	I = -1
	goto aa
F:
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8988330, 507, 8552609)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 46, 152, R, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = aN + 12
	goto G
H:
	N = -1
	goto I
K:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aV = Fn17097(m, aU, s, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
M:
	Q = -1
	goto N
}
func Fn14773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, af, cq, b, aL, cr int32
	var n, cs, o, ct, h, cu, i, cv, g, cw, p, cx, j, cy, C, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, ag, cS, e, aM, aN, D, E, cT, cU, s, t, k, ah, aO int32
	var ai, aP, w, x, aQ, aR, aj, aS, aT, ak, aU, aV, aW, aX, aY, F int32
	var cV, aZ, al, a0, am, a1, an, a2, a3, a4, a5, a6, G, a7, cW, H int32
	var a8, a9, ao, ap, I, ba, bb, cX, J, bc, bd, cY, K, be, bf, bg int32
	var bh, y, bi, cZ, L, bj, aq, ar, N, bk, bl, c0, O, bm, bn, c1 int32
	var P, bo, bp, bq, q, br, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, as, dl, f, bs, bt, Q, R int32
	var dm, dn, u, v, l, at, bu, au, bv, z, A, bw, bx, av, by, bz int32
	var aw, bA, bB, bC, bD, bE, S, do, bF, ax, bG, ay, bH, az, bI, bJ int32
	var bK, bL, bM, T, bN, dp, U, bO, bP, aA, aB, V, bQ, bR, dq, W int32
	var bS, bT, dr, X, bU, bV, bW, bX, B, bY, ds, Y, bZ, aC, aD, Z int32
	var b0, b1, dt, aa, b2, b3, du, ab, b4, b5, b6, r, b7, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, d, b8, dZ, b9, aE int32
	var d0, ac, ca, ad, aF, aG, cb, cc, d1, d2, aH, aI, aJ, cd, d3, d4 int32
	var aK, d5, d6, ce, cf, d7, ae, d8 int32
	c = 0
	cg = m.G0
	m.G0 = cg - 32
	ch = m.G0
	if ch < c {
		goto m
	}
	ci = Fn14875(m, l0, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto n
	}
	cm = Fn14875(m, l0, l3)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto o
	}
	if l4 != 0 {
		b = l4
		aL = c
		goto f
	}
	af = Fn14380(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if af != 0 {
		b = af
		aL = af
		goto f
	}
	ae = 0
e:
	d8 = m.G0
	m.G0 = d8 + 32
	return ae
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	ck = Fn14858(m, l1, l3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ae = base.B2i32(ck != 0)
	goto e
o:
	co = Fn14858(m, l1, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ae = base.B2i32(co != 0)
	goto e
f:
	Fn14384(m, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	n = Fn14386(m, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	o = Fn14386(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	h = Fn14386(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	i = Fn14386(m, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	g = Fn14386(m, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	p = Fn14386(m, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = Fn14386(m, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	C = Fn14386(m, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if C == 0 {
		d = c
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cA != 0 {
		goto p
	}
	cH = Fn14874(m, l0, l2, n, o, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		d = c
		goto b
	}
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if cJ != 0 {
		goto r
	}
	cQ = Fn14874(m, l0, l3, h, i, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		d = c
		goto b
	}
s:
	ag = 0
	cS = m.G0
	e = cS - 16
	if h != 0 {
		goto t
	}
	aM = ag
u:
	if aM == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cT&4 == 0 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s < t {
		goto y
	}
	k = t
z:
	if k <= 0 {
		G = ag
		goto A
	}
	ah = E
	aO = ag
	ai = D
	aP = k
B:
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	aQ = w ^ x
	aR = 31
	aj = (w - x ^ x | aQ ^ w) >> (uint(aR) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	aS = -1
	aT = aj ^ aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	ak = (x ^ (w ^ (x - w) | aQ)) >> (uint(aR) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	aU = ak ^ aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	aV = 1
	aW = aU&(aj|aO&aT) | ak&aV
	aX = 4
	aY = aP - aV
	if aY != 0 {
		ah = ah + aX
		aO = aW
		ai = ai + aX
		aP = aY
		goto B
	}
	G = aW
A:
	if s <= t {
		y = G
		goto g
	}
	a7 = s - k
	if a7&1 != 0 {
		goto C
	}
	ao = G
	ap = k
D:
	if a7 == 1 {
		y = ao
		goto g
	}
	I = E + ap<<2
	ba = s - ap
	bb = ao
E:
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if cX != 0 {
		goto F
	}
	J = -1
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	bc = -1
	bd = J ^ bc
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd
	cY = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if cY != 0 {
		goto H
	}
	K = bc
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	be = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = be
	bf = 1
	bg = be&bf | K&(bd&bf|bb&J)
	bh = ba - 2
	if bh != 0 {
		I = I + 8
		ba = bh
		bb = bg
		goto E
	}
	y = bg
g:
	if t <= s {
		q = y
		goto c
	}
	bi = t - k
	if bi&1 != 0 {
		goto J
	}
	aq = y
	ar = k
K:
	if bi == 1 {
		q = aq
		goto c
	}
	N = D + ar<<2
	bk = t - ar
	bl = aq
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c0 != 0 {
		goto M
	}
	O = -1
N:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	bm = -1
	bn = O ^ bm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bn
	c1 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if c1 != 0 {
		goto O
	}
	P = bm
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	bo = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	bp = bo | P&(bn|bl&O)
	bq = bk - 2
	if bq != 0 {
		N = N + 8
		bk = bq
		bl = bp
		goto L
	}
	q = bp
c:
	br = q
Q:
	if br != 0 {
		goto R
	}
	as = 0
	dl = m.G0
	f = dl - 16
	if i != 0 {
		goto S
	}
	bs = as
T:
	if bs == 0 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dm&4 == 0 {
		goto V
	}
W:
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u < v {
		goto X
	}
	l = v
Y:
	if l <= 0 {
		T = as
		goto Z
	}
	at = R
	bu = as
	au = Q
	bv = l
aa:
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	bw = z ^ A
	bx = 31
	av = (z - A ^ A | bw ^ z) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	by = -1
	bz = av ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	aw = (A ^ (z ^ (A - z) | bw)) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	bA = aw ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	bB = 1
	bC = bA&(av|bu&bz) | aw&bB
	bD = 4
	bE = bv - bB
	if bE != 0 {
		at = at + bD
		bu = bC
		au = au + bD
		bv = bE
		goto aa
	}
	T = bC
Z:
	if u <= v {
		B = T
		goto h
	}
	bN = u - l
	if bN&1 != 0 {
		goto ab
	}
	aA = T
	aB = l
ac:
	if bN == 1 {
		B = aA
		goto h
	}
	V = R + aB<<2
	bQ = u - aB
	bR = aA
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if dq != 0 {
		goto ae
	}
	W = -1
af:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	bS = -1
	bT = W ^ bS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	dr = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if dr != 0 {
		goto ag
	}
	X = bS
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	bU = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bU
	bV = 1
	bW = bU&bV | X&(bT&bV|bR&W)
	bX = bQ - 2
	if bX != 0 {
		V = V + 8
		bQ = bX
		bR = bW
		goto ad
	}
	B = bW
h:
	if v <= u {
		r = B
		goto d
	}
	bY = v - l
	if bY&1 != 0 {
		goto ai
	}
	aC = B
	aD = l
aj:
	if bY == 1 {
		r = aC
		goto d
	}
	Z = Q + aD<<2
	b0 = v - aD
	b1 = aC
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dt != 0 {
		goto al
	}
	aa = -1
am:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	b2 = -1
	b3 = aa ^ b2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b3
	du = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if du != 0 {
		goto an
	}
	ab = b2
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	b4 = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b4
	b5 = b4 | ab&(b3|b1&aa)
	b6 = b0 - 2
	if b6 != 0 {
		Z = Z + 8
		b0 = b6
		b1 = b5
		goto ak
	}
	r = b5
d:
	b7 = r
ap:
	if b7 == 0 {
		goto aq
	}
ar:
	dw = Fn14871(m, l0, l1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	d = base.B2i32(dw != 0)
b:
	if b != 0 {
		goto as
	}
i:
	Fn14383(m, aL)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ae = d
	goto e
p:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cC = Fn14411(m, n, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		d = c
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = Fn14411(m, o, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto q
	}
	d = c
	goto b
r:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cL = Fn14411(m, h, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		d = c
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cO = Fn14411(m, i, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto s
	}
	d = c
	goto b
j:
	dN = Fn14751(m, p, h, g)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		d = c
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+128))
	dR = m.T0[dQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, p, j, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		d = c
		goto b
	}
	dT = Fn14751(m, p, p, g)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		d = c
		goto b
	}
	dV = Fn14751(m, p, p, i)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		d = c
		goto b
	}
	dX = Fn14872(m, l0, l1, g, p, b)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	d = base.B2i32(dX != 0)
	goto b
t:
	aM = n
	goto u
v:
	aN = 0
	br = base.B2i32(h == aN) - base.B2i32(n == aN)
	goto Q
at:
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = F - cV
	if aZ != 0 {
		q = aZ
		goto c
	}
	al = 0
	if F <= al {
		q = al
		goto c
	}
	a0 = F<<2 - 4
	am = a0 + D
	a1 = F + 1
	an = E + a0
au:
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a2 == a3 {
		goto av
	}
	if uint32(a3) < uint32(a2) {
		goto aw
	}
	a6 = -1
ax:
	q = a6
	goto c
w:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cU&4 == 0 {
		goto at
	}
	goto x
y:
	k = s
	goto z
av:
	a4 = 4
	a5 = a1 - 1
	if 2 <= a5 {
		am = am - a4
		a1 = a5
		an = an - a4
		goto au
	}
	q = al
	goto c
aw:
	a6 = 1
	goto ax
C:
	cW = *(*int32)(unsafe.Add(a, uint32(E+k<<2)))
	if cW != 0 {
		goto ay
	}
	H = -1
az:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	a8 = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	a9 = 1
	ao = a8&a9 | H&G
	ap = k + a9
	goto D
ay:
	H = 0
	goto az
F:
	J = 0
	goto G
H:
	K = 0
	goto I
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(D+k<<2)))
	if cZ != 0 {
		goto aA
	}
	L = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	bj = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	aq = bj | L&y
	ar = k + 1
	goto K
aA:
	L = 0
	goto aB
M:
	O = 0
	goto N
O:
	P = 0
	goto P
R:
	c2 = Fn14751(m, C, n, h)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		d = c
		goto b
	}
	c4 = Fn14751(m, j, o, i)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		d = c
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+136))
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, j, C, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		d = c
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+132))
	dc = m.T0[db].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, j, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		d = c
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	df = Fn14751(m, g, g, de)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		d = c
		goto b
	}
	dh = Fn14751(m, g, g, j)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		d = c
		goto b
	}
	dj = Fn14751(m, g, g, C)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		goto j
	}
	d = c
	goto b
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, i, h, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		d = c
		goto b
	}
	dC = Fn14751(m, j, j, h)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		d = c
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+132))
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, j, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		d = c
		goto b
	}
	dI = Fn14751(m, g, g, j)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		d = c
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dL = Fn14751(m, g, g, dK)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		d = c
		goto b
	}
	goto j
S:
	bs = o
	goto T
U:
	bt = 0
	b7 = base.B2i32(i == bt) - base.B2i32(o == bt)
	goto ap
aD:
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = S - do
	if bF != 0 {
		r = bF
		goto d
	}
	ax = 0
	if S <= ax {
		r = ax
		goto d
	}
	bG = S<<2 - 4
	ay = bG + Q
	bH = S + 1
	az = R + bG
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bI == bJ {
		goto aF
	}
	if uint32(bJ) < uint32(bI) {
		goto aG
	}
	bM = -1
aH:
	r = bM
	goto d
V:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dn&4 == 0 {
		goto aD
	}
	goto W
X:
	l = u
	goto Y
aF:
	bK = 4
	bL = bH - 1
	if 2 <= bL {
		ay = ay - bK
		bH = bL
		az = az - bK
		goto aE
	}
	r = ax
	goto d
aG:
	bM = 1
	goto aH
ab:
	dp = *(*int32)(unsafe.Add(a, uint32(R+l<<2)))
	if dp != 0 {
		goto aI
	}
	U = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	bO = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bO
	bP = 1
	aA = bO&bP | U&T
	aB = l + bP
	goto ac
aI:
	U = 0
	goto aJ
ae:
	W = 0
	goto af
ag:
	X = 0
	goto ah
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(Q+l<<2)))
	if ds != 0 {
		goto aK
	}
	Y = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	bZ = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bZ
	aC = bZ | Y&B
	aD = l + 1
	goto aj
aK:
	Y = 0
	goto aL
al:
	aa = 0
	goto am
an:
	ab = 0
	goto ao
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(dv == 0) == 0 {
		goto aC
	}
	goto ar
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b8 != 0 {
		goto aM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b9 = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d0+b9<<2)))
	if uint32(aE) <= uint32(ac) {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = aE - ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca - ad
	aF = 1
	aG = (ca - aF) & 15
	if ad&aF == 0 {
		aH = ad
		aI = aG
		goto l
	}
	cb = 1
	cc = ad - cb
	if aG != 0 {
		aH = cc
		aI = aG - cb
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	aH = cc
	aI = 15
l:
	if aE == ac+aF {
		goto k
	}
	aJ = aI
	cd = aH
aN:
	if aJ == 0 {
		goto aO
	}
	aK = aJ - 1
aP:
	if aK != 0 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	ce = 15
aR:
	cf = cd - 2
	if cf != 0 {
		aJ = ce
		cd = cf
		goto aN
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 - 1
	goto i
aO:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	aK = 15
	goto aP
aQ:
	ce = aK - 1
	goto aR
}
func Fn14798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, F, g, G, c, H, q, r, I, b, l, J, K, L, h, N int32
	var O, P, n, s, Q, R, S, o, T, U, t, u, v, V, W, w int32
	var X, x, Y, Z, y, k, z, aa, ab, ac, ad, ae, af, ag, A, ah int32
	var B, C, ai, aj, ak, al, am, an, ao, D, ap, aq, ar, as, at, au int32
	var d, e, f, av, aw, E, ax, i, ay, az, aA, p int32
	j = 0
	F = m.G0
	g = F - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	c = Fn14179(m, j, g+12, l2, 23371980)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		p = j
		goto e
	}
	if l0 != 0 {
		goto j
	}
k:
	r = Fn14823(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto f
	}
	d = 0
	e = 524304
	f = 940
b:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8990280, f, 8410989)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 16, e, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = d
c:
	if l0 != 0 {
		goto l
	}
g:
	Fn14824(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
m:
	Fn14193(m, c, 23371980)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = 0
e:
	m.G0 = g + 16
	return p
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto n
	}
	if l == 0 {
		goto h
	}
	n = l
i:
	s = 0
	Q = Fn14731(m, n, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		k = j
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		k = j
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+160))
	if v == 0 {
		goto q
	}
	x = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, T, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x != 1 {
		k = x
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + y
	k = y
d:
	z = k
r:
	if z == 0 {
		i = b
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ab == 1172 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14855(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn14857(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = 524304
	if A == 0 {
		d = b
		e = B
		f = 985
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+176))
	if D == 0 {
		i = b
		goto c
	}
	ap = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		i = b
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar | 2
v:
	if l0 != 0 {
		goto w
	}
x:
	Fn14193(m, c, 23371980)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au + 1
	p = b
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		b = q
		goto f
	}
	goto k
h:
	d = b
	e = 524304
	f = 955
	goto b
n:
	Fn14853(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = Fn14796(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if h == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 1 {
		n = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	n = h
	goto i
o:
	d = b
	e = 129
	f = 961
	goto b
p:
	d = b
	e = 125
	f = 975
	goto b
q:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8974425, 959, 8426810)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 16, 786689, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac | 4
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 1
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = Fn14845(m, b, ai, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto v
	}
	d = b
	e = B
	f = 996
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto x
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == i {
		goto m
	}
	goto g
	goto g
}
func Fn15113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, U, A, B, C, f, l, V, W, D, q, e, h, r, s, E int32
	var F, G, H, X, Y, n, Z, aa, t, u, ab, ac, ad, I, i, j int32
	var J, K, L, ae, b, k, g, N, O, af, ag, v, ah, w, x, ai int32
	var aj, ak, P, Q, R, S, al, am, an, o, ao, y, z, ap, aq, ar int32
	var T, c, d, as int32
	p = 0
	if l0 == p {
		f = 23377120
		l = 23376864
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		A = U & 2
		if A != 0 {
			B = 23376608
		} else {
			B = 23377120
		}
		if A != 0 {
			C = 23376352
		} else {
			C = 23376864
		}
		f = B
		l = C
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	W = base.I32_div_s(V, int32(4))
	D = 3
	q = W * D
	if l3 < D {
		b = l1
		k = 0
		g = p
		N = 2
	} else {
		e = l1
		h = 0
		r = p
		for {
			s = l2 + h
			E = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
			F = 2
			G = int32(*(*uint8)(unsafe.Add(a, uint32(s+F))))
			H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(l+H))))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(X)
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
			*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(Y)
			n = 4
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(f+H<<(uint(n)%32)&48+int32(uint32(E)>>(uint(n)%32))))))
			*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(Z)
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+E<<(uint(F)%32)&60+int32(uint32(G)>>6)))))
			*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aa)
			t = r + n
			u = e + n
			if l0 == 0 {
				i = u
				j = t
			} else {
				ab = base.I32_rem_s(h+(q+3), int32(48))
				if ab != 0 {
					i = u
					j = t
				} else {
					ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
					if ac&1 != 0 {
						i = u
						j = t
					} else {
						ad = 10
						*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ad)
						I = 5
						i = e + I
						j = r + I
					}
				}
			}
			J = h + 3
			if h+5 < l3 {
				e = i
				h = J
				r = j
				continue
			}
			break
			break
		}
		K = 3
		L = l3 - K
		ae = base.I32_rem_u_s(L, K)
		b = i
		k = J
		g = j
		N = L - ae + 5
	}
	switch k ^ -1 + l3 {
	case 0:
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l2+k))))
		af = 15677
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(af)
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(O+l))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ag)
		v = 4
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+O<<(uint(v)%32)&48))))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ah)
		w = g + v
		x = b + v
		if l0 == 0 {
			c = w
			d = x
		} else {
			ai = base.I32_rem_s(k+q+1, int32(48))
			if ai != 0 {
				c = w
				d = x
			} else {
				aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
				if aj&1 != 0 {
					c = w
					d = x
				} else {
					ak = 10
					*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ak)
					P = 5
					c = g + P
					d = b + P
				}
			}
		}
	case 1:
		Q = l2 + k
		R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
		S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		al = 61
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(S+l))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f+R<<2&60))))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(an)
		o = 4
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S<<(uint(o)%32)&48+int32(uint32(R)>>(uint(o)%32))))))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ao)
		y = g + o
		z = b + o
		if l0 == 0 {
			c = y
			d = z
		} else {
			ap = base.I32_rem_s(N+q, int32(48))
			if ap != 0 {
				c = y
				d = z
			} else {
				aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
				if aq&1 != 0 {
					c = y
					d = z
				} else {
					ar = 10
					*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ar)
					T = 5
					c = g + T
					d = b + T
				}
			}
		}
	default:
		c = g
		d = b
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(as)
	return c
}
func Fn15396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, dZ, n, r, b, t, q, c, d0, u, d1, v, d2, w, d3, x int32
	var d4, y, d5, z, d6, A, d7, B, d8, C, d9, D, ea, E, eb, F int32
	var ec, G, ed, H, ee, I, ef, J, eg, K, eh, L, ei, ej, N, ek int32
	var O, el, P, em, Q, en, R, eo, S, ep, T, eq, U, er, V, es int32
	var et, W, d, X, eu, Y, ev, Z, ew, aa, ex, ab, ey, ac, ez, ad int32
	var eA, ae, eB, af, eC, ag, eD, ah, eE, ai, eF, aj, eG, ak, eH, al int32
	var eI, am, eJ, an, eK, ao, eL, ap, eM, aq, eN, ar, eO, as, eP, at int32
	var eQ, au, eR, av, eS, aw, eT, ax, eU, ay, eV, az, eW, eX, aA, e int32
	var aB, eY, aC, eZ, aD, e0, aE, e1, aF, e2, aG, e3, aH, e4, aI, e5 int32
	var aJ, e6, aK, e7, aL, e8, aM, e9, aN, fa, aO, fb, aP, fc, aQ, fd int32
	var aR, fe, aS, ff, aT, fg, aU, fh, aV, fi, aW, fj, aX, fk, aY, fl int32
	var aZ, fm, a0, fn, a1, fo, a2, fp, a3, fq, fr, a4, f, a5, fs, a6 int32
	var ft, a7, fu, a8, fv, a9, fw, ba, fx, bb, fy, bc, fz, bd, fA, be int32
	var fB, bf, fC, bg, fD, bh, fE, bi, fF, bj, fG, bk, fH, bl, fI, bm int32
	var fJ, bn, fK, bo, fL, bp, fM, bq, fN, br, fO, bs, fP, bt, fQ, bu int32
	var fR, bv, fS, bw, fT, bx, fU, fV, by, g, bz, fW, bA, fX, bB, fY int32
	var bC, fZ, bD, f0, bE, f1, bF, f2, bG, f3, bH, f4, bI, f5, bJ, f6 int32
	var bK, f7, bL, f8, bM, f9, bN, ga, bO, gb, bP, gc, bQ, gd, bR, ge int32
	var bS, gf, bT, gg, bU, gh, bV, gi, bW, gj, bX, gk, bY, gl, bZ, gm int32
	var b0, gn, b1, gp, gq, b2, h, b3, gr, b4, gs, b5, gt, b6, gu, b7 int32
	var gv, b8, gw, b9, gx, ca, gy, cb, gz, cc, gA, cd, gB, ce, gC, cf int32
	var gD, cg, gE, ch, gF, ci, gG, cj, gH, ck, gI, cl, gJ, cm, gK, cn int32
	var gL, co, gM, cp, gN, cq, gO, cr, gP, cs, gQ, ct, gR, cu, gS, cv int32
	var gT, gU, cw, i, cx, gV, cy, gW, cz, gX, cA, gY, cB, gZ, cC, g0 int32
	var cD, g1, cE, g2, cF, g3, cG, g4, cH, g5, cI, g6, cJ, g7, cK, g8 int32
	var cL, g9, cM, ha, cN, hb, cO, hc, cP, hd, cQ, he, cR, hf, cS, hg int32
	var cT, hh, cU, hi, cV, hj, cW, hk, cX, hl, cY, hm, cZ, hn, ho, c0 int32
	var j, c1, hp, c2, hq, c3, hr, c4, hs, c5, ht, c6, hu, c7, hv, c8 int32
	var hw, c9, hx, da, hy, db, hz, dc, hA, dd, hB, de, hC, df, hD, dg int32
	var hE, dh, hF, di, hG, dj, hH, dk, hI, dl, hJ, dm, hK, dn, hL, do int32
	var hM, dp, hN, dq, hO, dr, hP, ds, hQ, dt, hR, hS, du, p, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, k, l, dv, h3, dw, h4, dx, h5 int32
	var dy, h6, dz, h7, dA, h8, dB, h9, dC, ia, dD, ib, dE, ic, dF, id int32
	var dG, ie, dH, ig, dI, ih, dJ, ii, dK, ij, dL, ik, dM, il, dN, im int32
	var dO, in, dP, io, dQ, ip, dR, iq, dS, ir, dT, is, dU, it, dV, iu int32
	var dW, iv, dX, iw, ix, dY int32
	var o, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	s = 0
	dZ = m.G0
	n = dZ - 128
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 4294967296
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = o
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
	b = l1 * 960
	t = 31
	q = l2 - l2&(l2>>(uint(t)%32))<<(uint(r)%32)
	c = s - int32(uint32((q^r)&255-r)>>(uint(t)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c&(r^d0) ^ r
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (u^d1)&c ^ u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (v^d2)&c ^ v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (w^d3)&c ^ w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (x^d4)&c ^ x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (y^d5)&c ^ y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (z^d6)&c ^ z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (A^d7)&c ^ A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (B^d8)&c ^ B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (C^d9)&c ^ C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (D^ea)&c ^ D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (E^eb)&c ^ E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (F^ec)&c ^ F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (G^ed)&c ^ G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (H^ee)&c ^ H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (I^ef)&c ^ I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (J^eg)&c ^ J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (K^eh)&c ^ K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (L^ei)&c ^ L
	ej = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (s^ej)&c ^ s
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (N^ek)&c ^ N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (O^el)&c ^ O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	em = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (P^em)&c ^ P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	en = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (Q^en)&c ^ Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (R^eo)&c ^ R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (S^ep)&c ^ S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (T^eq)&c ^ T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (U^er)&c ^ U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	es = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (V^es)&c ^ V
	et = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (et^W)&c ^ W
	d = 0 - int32(uint32((q^2)&255-1)>>31)
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d&(X^eu) ^ X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (Y^ev)&d ^ Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (Z^ew)&d ^ Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (aa^ex)&d ^ aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (ab^ey)&d ^ ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (ac^ez)&d ^ ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (ad^eA)&d ^ ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (ae^eB)&d ^ ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (af^eC)&d ^ af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (ag^eD)&d ^ ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (ah^eE)&d ^ ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (ai^eF)&d ^ ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (aj^eG)&d ^ aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (ak^eH)&d ^ ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (al^eI)&d ^ al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (am^eJ)&d ^ am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (an^eK)&d ^ an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (ao^eL)&d ^ ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (ap^eM)&d ^ ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (aq^eN)&d ^ aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (ar^eO)&d ^ ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (as^eP)&d ^ as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (at^eQ)&d ^ at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (au^eR)&d ^ au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (av^eS)&d ^ av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (aw^eT)&d ^ aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (ax^eU)&d ^ ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (ay^eV)&d ^ ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (az^eW)&d ^ az
	eX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (eX^aA)&d ^ aA
	e = 0 - int32(uint32((q^3)&255-1)>>31)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e&(aB^eY) ^ aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (aC^eZ)&e ^ aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (aD^e0)&e ^ aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (aE^e1)&e ^ aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (aF^e2)&e ^ aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (aG^e3)&e ^ aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (aH^e4)&e ^ aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (aI^e5)&e ^ aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (aJ^e6)&e ^ aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (aK^e7)&e ^ aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (aL^e8)&e ^ aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (aM^e9)&e ^ aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (aN^fa)&e ^ aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (aO^fb)&e ^ aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (aP^fc)&e ^ aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (aQ^fd)&e ^ aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (aR^fe)&e ^ aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (aS^ff)&e ^ aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (aT^fg)&e ^ aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (aU^fh)&e ^ aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (aV^fi)&e ^ aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (aW^fj)&e ^ aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (aX^fk)&e ^ aX
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (aY^fl)&e ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (aZ^fm)&e ^ aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (a0^fn)&e ^ a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (a1^fo)&e ^ a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (a2^fp)&e ^ a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (a3^fq)&e ^ a3
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (fr^a4)&e ^ a4
	f = 0 - int32(uint32((q^4)&255-1)>>31)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f&(a5^fs) ^ a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (a6^ft)&f ^ a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (a7^fu)&f ^ a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (a8^fv)&f ^ a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (a9^fw)&f ^ a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (ba^fx)&f ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (bb^fy)&f ^ bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (bc^fz)&f ^ bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (bd^fA)&f ^ bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (be^fB)&f ^ be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (bf^fC)&f ^ bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (bg^fD)&f ^ bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (bh^fE)&f ^ bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (bi^fF)&f ^ bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (bj^fG)&f ^ bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (bk^fH)&f ^ bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (bl^fI)&f ^ bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (bm^fJ)&f ^ bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (bn^fK)&f ^ bn
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (bo^fL)&f ^ bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (bp^fM)&f ^ bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (bq^fN)&f ^ bq
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (br^fO)&f ^ br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (bs^fP)&f ^ bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (bt^fQ)&f ^ bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (bu^fR)&f ^ bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (bv^fS)&f ^ bv
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (bw^fT)&f ^ bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (bx^fU)&f ^ bx
	fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (fV^by)&f ^ by
	g = 0 - int32(uint32((q^5)&255-1)>>31)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g&(bz^fW) ^ bz
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (bA^fX)&g ^ bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (bB^fY)&g ^ bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (bC^fZ)&g ^ bC
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (bD^f0)&g ^ bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (bE^f1)&g ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (bF^f2)&g ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (bG^f3)&g ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (bH^f4)&g ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (bI^f5)&g ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (bJ^f6)&g ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (bK^f7)&g ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (bL^f8)&g ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (bM^f9)&g ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (bN^ga)&g ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (bO^gb)&g ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (bP^gc)&g ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (bQ^gd)&g ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (bR^ge)&g ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (bS^gf)&g ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (bT^gg)&g ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (bU^gh)&g ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (bV^gi)&g ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (bW^gj)&g ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (bX^gk)&g ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (bY^gl)&g ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (bZ^gm)&g ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (b0^gn)&g ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (b1^gp)&g ^ b1
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (gq^b2)&g ^ b2
	h = 0 - int32(uint32((q^6)&255-1)>>31)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h&(b3^gr) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (b4^gs)&h ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (b5^gt)&h ^ b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (b6^gu)&h ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (b7^gv)&h ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (b8^gw)&h ^ b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (b9^gx)&h ^ b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (ca^gy)&h ^ ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (cb^gz)&h ^ cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (cc^gA)&h ^ cc
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (cd^gB)&h ^ cd
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (ce^gC)&h ^ ce
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (cf^gD)&h ^ cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (cg^gE)&h ^ cg
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (ch^gF)&h ^ ch
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (ci^gG)&h ^ ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (cj^gH)&h ^ cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (ck^gI)&h ^ ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (cl^gJ)&h ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (cm^gK)&h ^ cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (cn^gL)&h ^ cn
	co = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (co^gM)&h ^ co
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (cp^gN)&h ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (cq^gO)&h ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (cr^gP)&h ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (cs^gQ)&h ^ cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (ct^gR)&h ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (cu^gS)&h ^ cu
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (cv^gT)&h ^ cv
	gU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (gU^cw)&h ^ cw
	i = 0 - int32(uint32((q^7)&255-1)>>31)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i&(cx^gV) ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (cy^gW)&i ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (cz^gX)&i ^ cz
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (cA^gY)&i ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (cB^gZ)&i ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (cC^g0)&i ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (cD^g1)&i ^ cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (cE^g2)&i ^ cE
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (cF^g3)&i ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (cG^g4)&i ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (cH^g5)&i ^ cH
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (cI^g6)&i ^ cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (cJ^g7)&i ^ cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (cK^g8)&i ^ cK
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (cL^g9)&i ^ cL
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (cM^ha)&i ^ cM
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (cN^hb)&i ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (cO^hc)&i ^ cO
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (cP^hd)&i ^ cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	he = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (cQ^he)&i ^ cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (cR^hf)&i ^ cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (cS^hg)&i ^ cS
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (cT^hh)&i ^ cT
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (cU^hi)&i ^ cU
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (cV^hj)&i ^ cV
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (cW^hk)&i ^ cW
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (cX^hl)&i ^ cX
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (cY^hm)&i ^ cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (cZ^hn)&i ^ cZ
	ho = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (ho^c0)&i ^ c0
	j = 0 - int32(uint32((q^8)&255-1)>>31)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j&(c1^hp) ^ c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (c2^hq)&j ^ c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (c3^hr)&j ^ c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (c4^hs)&j ^ c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (c5^ht)&j ^ c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (c6^hu)&j ^ c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (c7^hv)&j ^ c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (c8^hw)&j ^ c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (c9^hx)&j ^ c9
	da = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (da^hy)&j ^ da
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (db^hz)&j ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (dc^hA)&j ^ dc
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (dd^hB)&j ^ dd
	de = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (de^hC)&j ^ de
	df = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (df^hD)&j ^ df
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (dg^hE)&j ^ dg
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (dh^hF)&j ^ dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (di^hG)&j ^ di
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (dj^hH)&j ^ dj
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (dk^hI)&j ^ dk
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (dl^hJ)&j ^ dl
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (dm^hK)&j ^ dm
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (dn^hL)&j ^ dn
	do = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (do^hM)&j ^ do
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (dp^hN)&j ^ dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (dq^hO)&j ^ dq
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (dr^hP)&j ^ dr
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (ds^hQ)&j ^ ds
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (dt^hR)&j ^ dt
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (hS^du)&j ^ du
	iy = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = iH
	p = 0
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = p - hT
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = p - hU
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = p - hV
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = p - hW
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = p - hX
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = p - hY
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(n)+112)) = p - hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(n)+116)) = p - h0
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = p - h1
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(n)+124)) = p - h2
	k = n + 8
	l = p - int32(uint32(l2&128)>>7)
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	h3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l&(dv^h3) ^ dv
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (dw^h4)&l ^ dw
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (dx^h5)&l ^ dx
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (dy^h6)&l ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (dz^h7)&l ^ dz
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (dA^h8)&l ^ dA
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (dB^h9)&l ^ dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (dC^ia)&l ^ dC
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (dD^ib)&l ^ dD
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (dE^ic)&l ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	id = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (dF^id)&l ^ dF
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (dG^ie)&l ^ dG
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (dH^ig)&l ^ dH
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (dI^ih)&l ^ dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (dJ^ii)&l ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ij = *(*int32)(unsafe.Add(a, uint32(k)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (dK^ij)&l ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ik = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (dL^ik)&l ^ dL
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	il = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (dM^il)&l ^ dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	im = *(*int32)(unsafe.Add(a, uint32(k)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (dN^im)&l ^ dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	in = *(*int32)(unsafe.Add(a, uint32(k)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (dO^in)&l ^ dO
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	io = *(*int32)(unsafe.Add(a, uint32(k)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (dP^io)&l ^ dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ip = *(*int32)(unsafe.Add(a, uint32(k)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (dQ^ip)&l ^ dQ
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iq = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (dR^iq)&l ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ir = *(*int32)(unsafe.Add(a, uint32(k)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (dS^ir)&l ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	is = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (dT^is)&l ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	it = *(*int32)(unsafe.Add(a, uint32(k)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (dU^it)&l ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	iu = *(*int32)(unsafe.Add(a, uint32(k)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (dV^iu)&l ^ dV
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	iv = *(*int32)(unsafe.Add(a, uint32(k)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (dW^iv)&l ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iw = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (dX^iw)&l ^ dX
	ix = *(*int32)(unsafe.Add(a, uint32(k)+116))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (ix^dY)&l ^ dY
	m.G0 = n + 128
	return
}
func Fn15401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, x, y, z, A, B, C, p, q, b, c, d, D, N int32
	var E, O, e, P, r, Q, F, n, s, R, f, G, S, t, T, U int32
	var g, V, W, H, X, h, I, Y, J, Z, aa, i, ab, ac, ad, j int32
	var ae, af, K, ag, k, ah, ai, aj, l, ak, L, al, am, o, an, ao int32
	var ap, aq int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = 19
	b = 25
	c = 26
	d = ((u+(v+(w+(x+(y+(z+(A+(B+(C+(p*q+16777216)>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32)+p)>>(uint(b)%32)*q + C
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	D = 16
	N = int32(uint32(d) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(N)
	E = 8
	O = int32(uint32(d) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	e = B + d>>(uint(c)%32)
	P = int32(uint32(e) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(P)
	r = 6
	Q = int32(uint32(e) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Q)
	F = 24
	n = 3
	s = 2
	R = int32(uint32(d)>>(uint(F)%32))&n | e<<(uint(s)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(R)
	f = A + e>>(uint(b)%32)
	G = 13
	S = int32(uint32(f) >> (uint(G) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	t = 5
	T = int32(uint32(f) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(T)
	U = f<<(uint(n)%32) | int32(uint32(e&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(U)
	g = z + f>>(uint(c)%32)
	V = int32(uint32(g) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(uint32(g) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(W)
	H = 21
	X = g<<(uint(t)%32) | int32(uint32(f&65011712)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(X)
	h = y + g>>(uint(b)%32)
	I = 18
	Y = int32(uint32(h) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(Y)
	J = 10
	Z = int32(uint32(h) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = int32(uint32(h) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aa)
	i = x + h>>(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	ab = h<<(uint(r)%32) | int32(uint32(g&33030144)>>(uint(q)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	ac = int32(uint32(i) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ac)
	ad = int32(uint32(i) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ad)
	j = w + i>>(uint(b)%32)
	ae = int32(uint32(j) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ae)
	af = int32(uint32(j) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(af)
	K = 1
	ag = int32(uint32(i)>>(uint(F)%32))&K | j<<(uint(K)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ag)
	k = v + j>>(uint(c)%32)
	ah = int32(uint32(k) >> (uint(G) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ah)
	ai = int32(uint32(k) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ai)
	aj = k<<(uint(n)%32) | int32(uint32(j&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aj)
	l = u + k>>(uint(b)%32)
	ak = int32(uint32(l) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ak)
	L = 4
	al = int32(uint32(l) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(al)
	am = l<<(uint(L)%32) | int32(uint32(k&31457280)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(am)
	o = p + l>>(uint(c)%32)
	an = int32(uint32(o) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(an)
	ao = int32(uint32(o) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(ao)
	ap = int32(uint32(o&33292288) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(ap)
	aq = o<<(uint(r)%32) | int32(uint32(l&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aq)
	return
}
func Fn15416(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var F, G, b, H, c, I, d, h, J, K, L, N, x, O, P, Q int64
	var R, y, S, T, U, V, z, W, X, Y, Z, A, aa, ab, ac, ad int64
	var B, ae, af, ag, ah, C, ai, aj, ak, al, D, e, f, i, j, k int64
	var g, l, n, o, p, q, r, s, t, u, v, w, E int64
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	b = 32
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	c = 40
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	d = 48
	h = F | G<<(uint(b)%64) | H<<(uint(c)%64) | I<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+7)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	x = J | K<<(uint(b)%64) | L<<(uint(c)%64) | N<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+14)))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	y = O | P<<(uint(b)%64) | Q<<(uint(c)%64) | R<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+21)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	z = S | T<<(uint(b)%64) | U<<(uint(c)%64) | V<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	A = W | X<<(uint(b)%64) | Y<<(uint(c)%64) | Z<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+35)))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+39)))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	B = aa | ab<<(uint(b)%64) | ac<<(uint(c)%64) | ad<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = B
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+42)))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	C = ae | af<<(uint(b)%64) | ag<<(uint(c)%64) | ah<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = C
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+49)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	D = ai | (aj<<(uint(b)%64) | ak<<(uint(c)%64)) | al&255<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = D
	e = 72057594037927935
	f = 1
	i = base.I64_extend_i32_u(base.B2i32(uint64(h-e) < uint64(h))) - f
	j = i + x
	k = i + base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i))) + base.I64_extend_i32_u(base.B2i32(uint64(j-e) < uint64(j))) - f
	g = 63
	l = k + y
	n = k>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(k))) + base.I64_extend_i32_u(base.B2i32(uint64(l-e) < uint64(l))) - f
	o = n + z
	p = n>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(n))) + base.I64_extend_i32_u(base.B2i32(uint64(o-e) < uint64(o))) - f
	q = p + A
	r = p>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(p))) + base.I64_extend_i32_u(base.B2i32(uint64(q-72057594037927934) < uint64(q))) - f
	s = r + B
	t = r>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(r))) + base.I64_extend_i32_u(base.B2i32(uint64(s-e) < uint64(s))) - f
	u = t + C&e
	v = t>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(t))) + base.I64_extend_i32_u(base.B2i32(uint64(u-e) < uint64(u))) - f
	w = v + D
	if v>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(v)))+base.I64_extend_i32_u(base.B2i32(uint64(w-e) < uint64(w))) != f {
		E = -1
	} else {
		E = 0
	}
	return E
}
func Fn15562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var W, b, j, X, e, Y, u, n, v, Z, w, x, y, z, A, o int32
	var B, aa, C, D, E, F, g, G, ab, H, f, h, I, ac, J, ad int32
	var k, p, ae, c, af, K, L, N, ag, ah, ai, O, P, aj, ak, al int32
	var am, q, Q, an, ao, r, ap, i, aq, R, ar, as, at, au, av, aw int32
	var ax, ay, az, S, l, aA, aB, aC, aD, T, aE, d, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, s, aO, t, aP, U int32
	var aQ, aR, V, aS, aT int64
	W = m.G0
	b = W - 96
	m.G0 = b
	j = Fn15563(m, l0, 9130039, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l10 != 0 {
		goto h
	}
i:
	if j != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = b + 96
	return U
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 0
	goto i
j:
	if l2 != 0 {
		goto l
	}
	f = b + 32
m:
	if l1 != 0 {
		goto n
	}
	k = f
o:
	p = b + 8
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(p))) = V
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ae
	aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	c = Fn15553(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+64))
	if L == 0 {
		q = K
		goto c
	}
	N = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.T0[L].(func(*base.Module, int32, int32) int32)(m, ag, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		d = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+64))
	if P == 0 {
		q = O
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.T0[P].(func(*base.Module, int32, int32) int32)(m, aj, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = N
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	q = am
c:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if Q == 0 {
		goto q
	}
	i = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l4|l5 != 0 {
		goto r
	}
	R = l6
s:
	ar = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, aq, R, l5, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+36))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, l6, l7)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = i
		goto b
	}
	ay = Fn15559(m, c, l8, b+28, l9)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		d = i
		goto b
	}
	if l8 != 0 {
		T = l8
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn15905(m, S, 8988887, 318)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l == 0 {
		d = i
		goto b
	}
	aB = Fn15559(m, c, l, 0, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		T = l
		goto d
	}
	Fn15908(m, l, 8988887, 320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = i
b:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	m.T0[aH].(func(*base.Module, int32))(m, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15565(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15908(m, c, 8988887, 47)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = d
e:
	Fn15565(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = t
	goto k
t:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8988887, 284, 8973626)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 524550, s, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	t = s
	goto e
l:
	e = Fn15566(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto f
	}
	n = e
	v = u
u:
	Z = Fn28015(m, 8445663, v)
	a = m.M
	if Z == 0 {
		goto v
	}
	w = n + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		n = w
		v = x
		goto u
	}
f:
	y = 0
w:
	if y == 0 {
		goto x
	}
	F = 8445663
y:
	g = b + 32
	G = 0
	if l2 == G {
		H = G
		goto z
	}
	ab = Fn28022(m, l2)
	a = m.M
	H = ab
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	f = b + 52
	goto m
v:
	y = n
	goto w
x:
	z = 8608060
	if e == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto g
	}
	o = e
	B = A
A:
	aa = Fn28015(m, z, B)
	a = m.M
	if aa == 0 {
		goto B
	}
	C = o + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		o = C
		B = D
		goto A
	}
g:
	E = 0
C:
	if E == 0 {
		goto t
	}
	F = z
	goto y
B:
	E = o
	goto C
n:
	h = b + 8
	I = 0
	if l1 == I {
		J = I
		goto D
	}
	ac = Fn28022(m, l1)
	a = m.M
	J = ac
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8549627
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
	k = f + 20
	goto o
p:
	t = 0
	goto e
q:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8988887, 119, 8474976)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 524294, 524556, r, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = r
	goto b
r:
	R = l4
	goto s
d:
	if l10 != 0 {
		goto E
	}
F:
	d = T
	goto b
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l10))) = aE
	goto F
}
func Fn15987(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c int64
	var r, d, s, t, e, u, f, g, v, w, x, h, y, o, z, A int32
	var i, B, C, D, j, E, p, F, G, q, H, I, J, k, K, L int32
	var N, l, O, P, Q, n, R, b int32
	c = l1
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 1 {
		goto e
	}
	if c < 0 {
		goto c
	}
	if f != 2 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch B - 4 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	p = 8
	F = Fn15977(m, l0, d+p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
b:
	m.G0 = d + 16
	return b
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8978721, 780, 9182076)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = e
		goto b
	}
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch v - 4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	o = 8
	z = Fn15977(m, l0, d+o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
j:
	if uint64(c+2147483648) <= 4294967295 {
		goto l
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978721, 797, 9182076)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 126, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = h
	goto b
l:
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	b = 1
	goto b
c:
	if f == 3 {
		goto m
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8978721, 851, 9182076)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 129, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = n
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
g:
	if uint64(c) <= 4294967295 {
		goto n
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8978721, 819, 9182076)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 126, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = j
	goto b
n:
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	b = 1
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 8 {
		goto p
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8978721, 847, 9182076)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 130, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = l
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
p:
	if uint64(c+9007199254740991) <= 18014398509481982 {
		goto q
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8978721, 844, 9182076)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 123, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = k
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i64_s(c)
	b = 1
	goto b
}
func Fn16568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, p, J, K, q, r, j, s, L, N, O, g, P, t, Q int32
	var k, l, R, S, T, b, U, e, V, f, n, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, u, af, ag, v, ah, ai, aj, ak, w, al, am, x int32
	var an, y, z, A, B, o, h, C, ao, D, ap, aq, E, F, ar, G int32
	var H, as, at, c, i int32
	var au, av int64
	I = m.G0
	d = I - 1040
	m.G0 = d
	p = 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J != p {
		i = p
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = K + 36
	r = *(*int32)(unsafe.Add(a, _consts[349]))
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if s == j {
		g = j
		goto d
	}
	L = Fn16528(m, s)
	a = m.M
	if L <= r {
		g = j
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = Fn16529(m, N, r)
	a = m.M
	g = O
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 1
	if uint32(P-t) <= uint32(t) {
		goto e
	}
	k = -1
f:
	if 1024 <= k {
		goto g
	}
	l = k
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	b = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l < b {
		i = -1
		goto c
	}
	if b < 0 {
		goto i
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(e)
	V = m.G0
	f = V - 32
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n & -2
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch W - 1 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
		c = e
	}
b:
	m.G0 = f + 32
	i = int32(uint32(c^-1) >> 31)
c:
	m.G0 = d + 1040
	return i
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = Q
	goto f
g:
	l = 1024
	goto h
a:
	return 0
i:
	i = b
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 0 {
		goto l
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z == y {
		c = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = z
	o = d + 1
m:
	h = base.I32_extend8_s(B)
	C = Fn28014(m, A, h)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao == h&255 {
		goto n
	}
	D = 0
o:
	if D != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = Fn28014(m, E, h)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ar == h&255 {
		goto q
	}
	G = 0
r:
	if G == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	c = e
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b < X {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ab < b {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto v
	}
	if b != 0 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b <= ai {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	c = e
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n | 1
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8988715, 898, 8419448)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	Fn15028(m, 40, 101, 8518080, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = -1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n | 1
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8988715, 906, 8419448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = av
	Fn15028(m, 40, 100, 8518080, f+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = -1
	goto b
v:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8988715, 914, 8419448)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 40, 105, v, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = -1
	goto b
w:
	base.MemoryCopy(m, u, d, b)
	goto x
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+b))) = uint8(ak)
	goto z
l:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8988715, 927, 8419448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 40, 105, x, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = -1
	goto b
n:
	D = C
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	c = e
	goto b
q:
	G = F
	goto r
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H == 0 {
		c = e
		goto b
	}
	B = H
	o = o + 1
	goto m
}
func Fn16643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, I, l, c, J, h, n, K, L, N, e, O, y, P, b, Q int32
	var f, R, S, z, i, o, T, U, V, d, A, W, B, X, Y, Z int32
	var aa, ab, ac, C, ad, D, ae, E, af, ag, ah, p, ai, g, aj, ak int32
	var al, t, am, an, ao, ap, aq, F, ar, q, as, at, au, u, av, aw int32
	var ax, v, ay, az, aA, w, aB, aC, G, aD, aE, H, aF, aG, aH, r int32
	var j, k, aI, aJ, aK, x int32
	_, _ = ag, aw
	s = 0
	if l2 == s {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = I
j:
	c = Fn16512(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
l:
	if c != 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8987310, 254, 8886485)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 34, 524303, H, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = s
d:
	j = 0
	k = r
b:
	Fn16622(m, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn16624(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn16527(m, c, 10496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = 0
h:
	return x
c:
	Fn14193(m, f, 23554740)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn16605(m, l1, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = y
	goto d
i:
	l = -1
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10495
	goto l
m:
	if l <= 0 {
		x = c
		goto h
	}
	h = s
n:
	n = 0
	if l2 == n {
		e = n
		goto e
	}
	if h < 0 {
		e = n
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K <= h {
		e = n
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+h<<2)))
	e = N
e:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto o
	}
	p = Fn16819(m, l1, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	g = Fn14198(m, 23553236)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	an = Fn16524(m, g, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto r
	}
	q = Fn14198(m, 23554740)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if q == 0 {
		goto s
	}
	aw = Fn16524(m, c, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = Fn14198(m, 23554644)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	if v == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
u:
	G = h + 1
	if G != l {
		h = G
		goto n
	}
	x = c
	goto h
o:
	y = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = Fn16604(m, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		r = y
		goto d
	}
	f = Fn14198(m, 23554740)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if b == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	z = S
w:
	if 0 < z {
		goto x
	}
y:
	Fn16605(m, l1, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn16524(m, c, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto u
v:
	z = -1
	goto w
x:
	i = 0
z:
	o = 0
	if b == o {
		d = o
		goto f
	}
	if i < 0 {
		d = o
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T <= i {
		d = o
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U+i<<2)))
	d = V
f:
	A = Fn16644(m, f, l1, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 < A {
		goto g
	}
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = Fn28015(m, B, 8523877)
	a = m.M
	if X == 0 {
		goto A
	}
	ab = Fn28015(m, B, 8597238)
	a = m.M
	if ab != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = Fn16646(m, l1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	if C == 0 {
		goto c
	}
g:
	D = i + 1
	if b == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	E = ae
C:
	if D < E {
		i = D
		goto z
	}
	goto y
A:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = Fn16645(m, f+4, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto g
	}
	goto c
B:
	E = -1
	goto C
p:
	r = 0
	goto d
q:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8987310, 275, 8886485)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 34, 524301, t, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = t
	k = p
	goto b
r:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8987310, 279, 8886485)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 34, 524303, F, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = g
	k = p
	goto b
s:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8987310, 284, 8886485)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 34, 524301, u, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = g
	k = u
	goto b
t:
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8987310, 289, 8886485)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 34, 524301, w, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = g
	k = w
	goto b
}
func Fn16850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, N, O, P, v, r, g, k, Q, R, S, f, e, w, T int32
	var U, d, V, W, x, X, y, z, A, Y, Z, B, aa, C, s, l int32
	var ab, ac, ad, n, ae, af, o, ag, ah, ai, aj, D, ak, E, h, t int32
	var p, al, am, an, i, ao, ap, aq, ar, q, as, at, au, av, F, G int32
	var aw, H, ax, ay, az, u, aA, aB, aC, aD, aE, aF, I, J, aG, K int32
	var L, aH, c int32
	j = m.G0
	b = j + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	N = Fn14335(m, l2, 9338626, j+-16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = P
l:
	if v <= 0 {
		c = 1
		goto b
	}
	r = l3 + 4
	g = 0
m:
	k = 0
	if l1 == k {
		f = k
		goto c
	}
	if g < 0 {
		f = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= g {
		f = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	f = S
c:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	d = 0
	V = Fn14335(m, l2, 9309621, j+-32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	z = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if 1 < y {
		goto p
	}
	A = z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	Y = Fn14335(m, l2, 9297395, j+-48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		c = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aa
s:
	if C <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = 0
	if s == l {
		n = l
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab <= l {
		n = l
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+0)))
	n = ad
g:
	if n == 0 {
		goto t
	}
u:
	o = Fn16858(m, 0, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if o == 0 {
		goto v
	}
	ah = Fn14312(m, l2, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		L = o
		goto h
	}
	Fn15908(m, o, 8986971, 53)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ak
x:
	if E < 2 {
		goto e
	}
	h = 1
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = 0
	if t == p {
		i = p
		goto f
	}
	if h < 0 {
		i = p
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al <= h {
		i = p
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+h<<2)))
	i = an
f:
	ao = Fn14312(m, l2, 9299655)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		goto z
	}
	if i != 0 {
		goto i
	}
	aq = Fn14312(m, l2, 9237190)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto i
	}
	c = d
b:
	m.G0 = b - -64
	return c
a:
	return 0
j:
	c = 0
	goto b
k:
	v = -1
	goto l
A:
	Fn15908(m, L, 8986971, 50)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = d
	goto b
h:
	goto A
d:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u != 0 {
		goto B
	}
C:
	aE = Fn14312(m, l2, 9356697)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		c = 0
		goto b
	}
	I = 1
	J = g + I
	if l1 == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = aG
E:
	if J < K {
		g = J
		goto m
	}
	c = I
	goto b
n:
	y = -1
	goto o
p:
	A = 8580701
	goto q
e:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ax == 0 {
		goto d
	}
	ay = Fn14312(m, l2, 9356698)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		c = d
		goto b
	}
	goto d
r:
	C = -1
	goto s
t:
	ae = Fn14312(m, l2, 9237190)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		c = d
		goto b
	}
	goto u
v:
	c = d
	goto b
w:
	E = -1
	goto x
z:
	c = d
	goto b
i:
	q = Fn16858(m, 0, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	at = Fn14312(m, l2, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		L = q
		goto h
	}
	Fn15908(m, q, 8986971, 53)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = h + 1
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw
G:
	if F < H {
		h = F
		goto y
	}
	goto e
F:
	H = -1
	goto G
B:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	aC = Fn14335(m, l2, 8558101, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		c = 0
		goto b
	}
	goto C
D:
	K = -1
	goto E
}
func Fn17593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, bf, b, bg, bh, O, bi, bj, j, z, bk, bl, bm, P, bn, bo int32
	var bp, bq, br, bs, bt, A, Q, R, e, k, S, T, U, bu, bv, V int32
	var W, bw, X, bx, Y, Z, by, aa, bz, B, r, bA, ab, bB, ac, ad int32
	var ae, af, s, t, ag, bC, bD, C, ah, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, ai, aj, D, c, bM, bN, bO, bP, ak, bQ, bR, bS, bT, f, l int32
	var al, am, an, bU, bV, ao, ap, bW, aq, bX, ar, as, bY, at, bZ, E int32
	var F, b0, au, b1, av, G, aw, ax, g, n, ay, az, aA, b2, b3, aB int32
	var aC, b4, aD, b5, aE, aF, b6, aG, b7, H, u, b8, aH, b9, aI, aJ int32
	var aK, aL, v, w, aM, ca, cb, I, aN, aO, o, i, aP, aQ, cc, aR int32
	var cd, aS, ce, J, aT, cf, aU, h, p, aV, aW, aX, cg, ch, aY, aZ int32
	var ci, a0, cj, a1, a2, ck, a3, cl, K, L, cm, a4, cn, a5, co, cp int32
	var cq, cr, a6, cs, ct, cu, cv, cw, cx, a7, x, a8, a9, cy, ba, cz int32
	var bb, cA, cB, bc, bd, be, N, cC, cD, cE, cF, cG, d, y int32
	var cH, cI int64
	_, _, _, _, _, _, _ = bs, bG, bK, bO, bS, cq, cu
	q = 0
	bf = m.G0
	b = bf - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if uint32(l3) < uint32(l5) {
		goto f
	}
	if l5&-1073741817 != 0 {
		y = q
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bj&2 != 0 {
		goto g
	}
	if uint32(l5) < 24 {
		d = -1
		goto b
	}
	if l1 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 369832251558649162
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+40, l4, 8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ai = l0 + 32
	if l1 == l4 {
		goto i
	}
	D = l4
j:
	c = l5 - 16
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, D+8, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ak = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+32, D+l5-ak, ak)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = b + 40
	l = b + 48
	al = 4
k:
	am = 1
	an = l - am
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bU)
	ao = 2
	ap = l - ao
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = f + am
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bW)
	ar = 3
	as = l - ar
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = f + ao
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bY)
	E = 4
	F = l - E
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	au = f + ar
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(b0)
	av = al - E
	if av != 0 {
		f = f + E
		l = F
		al = av
		goto k
	}
	G = int32(uint32(c) >> 1)
	if G == 0 {
		goto d
	}
	aw = G & 3
	ax = l1 + c
	if 8 <= uint32(c) {
		goto l
	}
	aK = l1
	aL = ax
m:
	v = aK
	w = aL - 1
	aM = aw
n:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ca)
	I = 1
	aN = aM - I
	if aN != 0 {
		v = v + I
		w = w - I
		aM = aN
		goto n
	}
d:
	aO = b + 32
	if aO != 0 {
		goto o
	}
	h = ai
	p = l0 + 40
	aV = 4
p:
	aW = 1
	aX = p - aW
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cg)
	aY = 2
	aZ = p - aY
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = h + aW
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cj)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(ci)
	a1 = 3
	a2 = p - a1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = h + aY
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(ck)
	K = 4
	L = p - K
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a4 = h + a1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(cm)
	a5 = aV - K
	if a5 != 0 {
		h = h + K
		p = L
		aV = a5
		goto p
	}
q:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l1, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a6 = b + 40
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a6, a6, 8)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn17592(m, l1, c, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto r
	}
	N = -1
s:
	Fn15911(m, b+40, 8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15911(m, b, 20)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15911(m, b+32, 8)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15911(m, ai, 16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if N != -1 {
		d = N
		goto b
	}
	Fn15911(m, l1, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = -1
b:
	if d <= 0 {
		y = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 1
c:
	m.G0 = b + 48
	return y
f:
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8980335, 140, 8607638)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 57, 106, O, O)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		y = q
		goto c
	}
a:
	return 0
g:
	j = l5 + 16
	if l1 != 0 {
		goto t
	}
u:
	d = j
	goto b
t:
	z = l1 + 8
	if l5 != 0 {
		goto v
	}
w:
	bk = Fn17592(m, l4, l5, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto x
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1+l5)+8)) = cH
	Fn15911(m, b, 20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	P = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bo = Fn16360(m, bn, l0+32, 8, P)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		d = P
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, z, z, l5+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	A = int32(uint32(j) >> 1)
	if A == 0 {
		goto e
	}
	Q = A & 3
	R = l1 + j
	if 8 <= uint32(j) {
		goto y
	}
	ae = l1
	af = R
z:
	s = ae
	t = af - 1
	ag = Q
A:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bC)
	C = 1
	ah = ag - C
	if ah != 0 {
		s = s + C
		t = t - C
		ag = ah
		goto A
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 369832251558649162
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l1, j)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto u
v:
	base.MemoryCopy(m, z, l4, l5)
	goto w
x:
	d = 0
	goto b
y:
	e = l1
	k = R
	S = A & 2147483644
B:
	T = 1
	U = k - T
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bu)
	V = 2
	W = k - V
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = e + T
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bw)
	Y = 3
	Z = k - Y
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = e + V
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(by)
	B = 4
	r = k - B
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ab = e + Y
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bA)
	ac = e + B
	ad = S - B
	if ad != 0 {
		e = ac
		k = r
		S = ad
		goto B
	}
	if Q == 0 {
		goto e
	}
	ae = ac
	af = r
	goto z
h:
	d = l5 - 16
	goto b
i:
	aj = l5 - 8
	if aj != 0 {
		goto C
	}
D:
	D = l4 - 8
	goto j
C:
	base.MemoryCopy(m, l1, l1+8, aj)
	goto D
l:
	g = l1
	n = ax
	ay = G & 2147483644
E:
	az = 1
	aA = n - az
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b2)
	aB = 2
	aC = n - aB
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = g + az
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(b4)
	aE = 3
	aF = n - aE
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = g + aB
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(b6)
	H = 4
	u = n - H
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aH = g + aE
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(b8)
	aI = g + H
	aJ = ay - H
	if aJ != 0 {
		g = aI
		n = u
		ay = aJ
		goto E
	}
	if aw == 0 {
		goto d
	}
	aK = aI
	aL = u
	goto m
o:
	o = l0 + 40
	i = aO
	aP = 8
F:
	aQ = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(o-aQ))) = uint8(cc)
	aR = 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(o-aR))) = uint8(cd)
	aS = 3
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i+aR))))
	*(*uint8)(unsafe.Add(a, uint32(o-aS))) = uint8(ce)
	J = 4
	aT = o - J
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+aS))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cf)
	aU = aP - J
	if aU != 0 {
		o = aT
		i = i + J
		aP = aU
		goto F
	}
	goto q
r:
	a7 = 0
	x = a7
	a8 = a7
G:
	a9 = b + x
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = b + 40 + x
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a9+bb))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bb))))
	bc = a8 | (cy ^ cz) | (cA ^ cB)
	bd = x + 2
	if 8 != bd {
		x = bd
		a8 = bc
		goto G
	}
	if bc != 0 {
		goto H
	}
	be = c
I:
	N = be
	goto s
H:
	be = -1
	goto I
}
func Fn17690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, L, w, D, E, b, j, c, k, l, n, o, p, q, r, N int32
	var O, P, Q, F, G, R, y, x, S, T, U, s, t, u, v, f int32
	var g, h, i, H, I, V, W, X, Y, z, Z, aa, ab, ac, ad, A int32
	var ae, af, ag, ah, ai, B, aj, J, K, ak, al, am, an, C, ao, d int32
	e = 0
	L = m.G0
	w = L - 16
	m.G0 = w
	D = 1
	if l0 == e {
		d = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		d = D
		goto b
	}
	b = l0
	j = 0
	c = E
	k = e
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch N - 97 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		s = j
		t = k
		u = l
		v = n
		f = o
		g = p
		h = q
		i = r
	case 18:
		goto m
	case 23:
		goto n
	}
c:
	H = b + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		b = H
		j = s
		c = I
		k = t
		l = u
		n = v
		o = f
		p = g
		q = h
		r = i
		goto j
	}
	if g == 0 {
		goto f
	}
	V = Fn15981(m, g, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8980653, 27, 8531171)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 104, z, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = z
b:
	m.G0 = w + 16
	return d
d:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8966710, x, 8615105)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	Fn15028(m, 57, 252, 8909657, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = 0
	goto b
o:
	if n == 0 {
		s = j
		t = k
		u = l
		v = b
		f = o
		g = p
		h = q
		i = b
		goto c
	}
	x = 81
	goto d
e:
	s = j
	t = k
	u = l
	v = n
	f = o
	g = p
	h = q
	i = r
	goto c
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if F != 111 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if G != 102 {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	y = 0 - R
g:
	if y == 0 {
		goto o
	}
	goto e
m:
	Q = Fn28015(m, 8775263, c+1)
	a = m.M
	if Q != 0 {
		goto e
	}
	if k == 0 {
		s = j
		t = b
		u = l
		v = n
		f = o
		g = p
		h = b
		i = r
		goto c
	}
	x = 70
	goto d
l:
	P = Fn28015(m, 8773077, c+1)
	a = m.M
	if P != 0 {
		goto e
	}
	if l == 0 {
		s = j
		t = k
		u = b
		v = n
		f = o
		g = b
		h = q
		i = r
		goto c
	}
	x = 59
	goto d
k:
	O = Fn28015(m, 8461358, c+1)
	a = m.M
	if O != 0 {
		goto e
	}
	if j == 0 {
		s = b
		t = k
		u = l
		v = n
		f = b
		g = p
		h = q
		i = r
		goto c
	}
	x = 48
	goto d
p:
	y = 111 - F
	goto g
q:
	y = 102 - G
	goto g
a:
	return 0
f:
	if h == 0 {
		goto h
	}
	aa = Fn15981(m, h, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8980653, 31, 8531171)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 104, A, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = A
	goto b
h:
	if i == 0 {
		goto i
	}
	af = Fn15976(m, i, l3&1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8980653, 36, 8531171)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 57, 104, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = B
	goto b
i:
	J = 1
	if f == 0 {
		d = J
		goto b
	}
	K = 1
	ak = Fn15976(m, f, int32(uint32(l3)>>(uint(K)%32))&K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		d = J
		goto b
	}
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8980653, 41, 8531171)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 104, C, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = C
	goto b
}
func Fn17980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, K, e, X, L, q, r, s, N, c, g, h, O, P, t, u int32
	var Q, Y, v, R, w, S, Z, x, y, z, T, d, i, j, U, V int32
	var A, B, W, aa, ab, f, k, C, ac, l, ad, b, n, o, D int32
	var E, F, G, H, I, J, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap int64
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if K == p {
		D = p
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l2)))
		X = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if l1 != X {
			D = p
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(e)+40))
			if 0 < L {
				q = K
				r = L
				s = l0
				for {
					N = 0
					c = N
					E = 0
					g = s
					h = N
					for {
						O = c + 12
						F = int64(*(*uint16)(unsafe.Add(a, uint32(q+h))))
						if c <= 51 {
							G = F<<(uint(base.I64_extend_i32_u(c))%64) | E
							t = g
							u = O
						} else {
							*(*int64)(unsafe.Add(a, uint32(g))) = F<<(uint(base.I64_extend_i32_u(c))%64) | E
							P = g + 8
							if O == 64 {
								G = 0
								t = P
								u = 0
							} else {
								G = int64(uint64(F) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
								t = P
								u = c - 52
							}
						}
						if uint32(h) < 510 {
							c = u
							E = G
							g = t
							h = h + 2
							continue
						}
						break
						break
					}
					Q = 1
					if Q < r {
						q = q + 512
						r = r - Q
						s = s + 384
						continue
					}
					break
					break
				}
				Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
				v = l0 + Y
				R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
				w = *(*int32)(unsafe.Add(a, uint32(l2)))
				S = *(*int32)(unsafe.Add(a, uint32(w)+40))
				if S <= 0 {
					f = R
					k = v
					C = w
				} else {
					Z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
					x = Z
					y = S
					z = v
					for {
						T = 0
						d = T
						H = 0
						i = z
						j = T
						for {
							U = d + 12
							I = int64(*(*uint16)(unsafe.Add(a, uint32(x+j))))
							if d <= 51 {
								J = I<<(uint(base.I64_extend_i32_u(d))%64) | H
								A = i
								B = U
							} else {
								*(*int64)(unsafe.Add(a, uint32(i))) = I<<(uint(base.I64_extend_i32_u(d))%64) | H
								V = i + 8
								if U == 64 {
									J = 0
									A = V
									B = 0
								} else {
									J = int64(uint64(I) >> (uint(base.I64_extend_i32_u(64-d)) % 64))
									A = V
									B = d - 52
								}
							}
							if uint32(j) < 510 {
								d = B
								H = J
								i = A
								j = j + 2
								continue
							}
							break
							break
						}
						W = 1
						if W < y {
							x = x + 512
							y = y - W
							z = z + 384
							continue
						}
						break
						break
					}
					f = R
					k = v
					C = w
				}
			} else {
				aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
				ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
				f = ab
				k = l0 + aa
				C = e
			}
			ac = *(*int32)(unsafe.Add(a, uint32(C)+24))
			l = k + ac
			ae = *(*int64)(unsafe.Add(a, uint32(f)+24))
			*(*int64)(unsafe.Add(a, uint32(l)+24)) = ae
			af = *(*int64)(unsafe.Add(a, uint32(f)+16))
			*(*int64)(unsafe.Add(a, uint32(l)+16)) = af
			ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
			*(*int64)(unsafe.Add(a, uint32(l)+8)) = ag
			ah = *(*int64)(unsafe.Add(a, uint32(f)))
			*(*int64)(unsafe.Add(a, uint32(l))) = ah
			ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
			b = k + ad
			n = *(*int32)(unsafe.Add(a, uint32(l2)+28))
			ai = *(*int64)(unsafe.Add(a, uint32(n)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
			aj = *(*int64)(unsafe.Add(a, uint32(n)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
			ak = *(*int64)(unsafe.Add(a, uint32(n)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
			al = *(*int64)(unsafe.Add(a, uint32(n)))
			*(*int64)(unsafe.Add(a, uint32(b))) = al
			o = *(*int32)(unsafe.Add(a, uint32(l2)+44))
			am = *(*int64)(unsafe.Add(a, uint32(o)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
			an = *(*int64)(unsafe.Add(a, uint32(o)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
			ao = *(*int64)(unsafe.Add(a, uint32(o)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
			ap = *(*int64)(unsafe.Add(a, uint32(o)))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
			D = 1
		}
	}
	return D
}
func Fn18703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, B, b, C, D, k, E, F, r, G, l, H, I, s, J, n int32
	var K, L, t, N, u, O, P, v, Q, w, R, S, o, T, U, x int32
	var y, e, c, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var h, i, j, ai, aj, ak, al, am, an, ao, ap, aq, ar, z, p, q int32
	var A, d, as, at, f int32
	g = 0
	B = m.G0
	b = B - 96
	m.G0 = b
	C = Fn18704(m, l0, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = g
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if w == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(w)
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = Fn15082(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto c
	}
	W = Fn15089(m, c, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = e
		goto b
	}
	Y = Fn15090(m, c, l, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		d = e
		goto b
	}
	aa = Fn15090(m, c, n, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = e
		goto b
	}
	ac = Fn15090(m, c, b+95, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		d = e
		goto b
	}
	ae = Fn15090(m, c, u, U)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = e
		goto b
	}
	ag = Fn15092(m, c, b+16, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l2) < uint32(h) {
		goto j
	}
	if h != 0 {
		goto k
	}
l:
	if uint32(l2) <= uint32(h) {
		goto d
	}
	i = h
m:
	j = 0
	ai = Fn15089(m, c, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		d = j
		goto b
	}
	ak = Fn15090(m, c, l, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = j
		goto b
	}
	am = Fn15090(m, c, n, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = j
		goto b
	}
	ao = Fn15090(m, c, l1, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		d = j
		goto b
	}
	aq = Fn15092(m, c, b+16, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		d = j
		goto b
	}
	z = l1 + i
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = p + i
	if uint32(l2) < uint32(q) {
		goto n
	}
	if p != 0 {
		goto o
	}
p:
	if uint32(q) < uint32(l2) {
		i = q
		goto m
	}
d:
	d = 1
b:
	Fn15083(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15911(m, b+16, 64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = d
c:
	m.G0 = b + 96
	return f
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8985679, 195, 8778813)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 129, r, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = g
	goto c
f:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8985679, 199, 8778813)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 57, 128, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = g
	goto c
g:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8985679, 203, 8778813)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 135, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = g
	goto c
h:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8985679, 207, 8778813)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 133, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = g
	goto c
i:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8985679, 211, 8778813)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 134, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = o
	goto c
j:
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, b+16, l2)
	goto d
k:
	base.MemoryCopy(m, l1, b+16, h)
	goto l
n:
	A = l2 - i
	if A == 0 {
		goto d
	}
	base.MemoryCopy(m, z, b+16, A)
	goto d
o:
	base.MemoryCopy(m, z, b+16, p)
	goto p
}
func Fn19919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, c, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, d, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_, _, _, _, _, _ = t, v, K, N, af, ah
	if l1 == 0 {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn19922(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(z) <= uint32(c) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(A) <= uint32(c) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(C) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn19925(m, l0, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(U) <= uint32(l1) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(V) <= uint32(l1) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(X) {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
d:
	return
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[350]))
	if p != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[351]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto e
	}
	Fn19923(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
p:
	q = *(*int32)(unsafe.Add(a, _consts[352]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[353]))
	*(*int32)(unsafe.Add(a, _consts[353])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, _consts[354])) = w - 1
	goto q
g:
	G = *(*int32)(unsafe.Add(a, _consts[350]))
	if G != 0 {
		goto r
	}
s:
	P = *(*int32)(unsafe.Add(a, _consts[351]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E == 0 {
		goto g
	}
	Fn19923(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
r:
	H = *(*int32)(unsafe.Add(a, _consts[352]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[353]))
	*(*int32)(unsafe.Add(a, _consts[353])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, _consts[354])) = O - 1
	goto s
m:
	Fn19924(m, l0, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
i:
	ab = *(*int32)(unsafe.Add(a, _consts[350]))
	if ab != 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[351]))
	m.T0[aj].(func(*base.Module, int32))(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Z == 0 {
		goto i
	}
	Fn19923(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
t:
	ac = *(*int32)(unsafe.Add(a, _consts[352]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 25704416
	ag = *(*int32)(unsafe.Add(a, _consts[353]))
	*(*int32)(unsafe.Add(a, _consts[353])) = ag - ad
	ah = 25704452
	ai = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, _consts[354])) = ai - 1
	goto u
}
func Fn20441(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, h, r, s, e, i, j, t, u, v, w, x, y, k, l int32
	var n, z, A, B, C, d, g, f, D, o, p, q int32
	a = 0
b:
	c = l0 + a
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch h - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto e
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto f
	default:
	}
	switch h - 194 {
	case 0:
		goto g
	default:
	case 31:
		goto h
	case 32:
		goto i
	case 33:
		goto j
	case 45:
		goto k
	}
a:
	return a
l:
	d = a + 2
m:
	g = l0 + d
	f = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if f != 226 {
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	if D != 128 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g+2))))
	if o&254 == 168 {
		goto o
	}
c:
	d = d + 1
	goto m
g:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if C != 160 {
		goto a
	}
	a = a + 2
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if A != 154 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if B != 128 {
		goto a
	}
	a = a + 3
	goto b
i:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	switch y - 128 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
j:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if w != 128 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if x != 128 {
		goto a
	}
	a = a + 3
	goto b
k:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if u != 187 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if v != 191 {
		goto a
	}
	a = a + 3
	goto b
f:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	switch r - 42 {
	case 0:
		goto r
	default:
		goto a
	case 5:
		goto l
	}
e:
	a = a + 1
	goto b
r:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if s == 0 {
		goto a
	}
	e = a + 4
s:
	i = l0 + e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if j != 47 {
		goto t
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i-2))))
	if t == 42 {
		a = e
		goto b
	}
u:
	e = e + 1
	goto s
t:
	if j == 0 {
		goto a
	}
	goto u
q:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if z != 159 {
		goto a
	}
	a = a + 3
	goto b
p:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if 0 <= base.I32_extend8_s(k) {
		goto a
	}
	l = k & 255
	if 139 <= uint32(l) {
		goto v
	}
w:
	a = a + 3
	goto b
v:
	n = l - 168
	if 7 < uint32(n) {
		goto a
	}
	if int32(1)<<(uint(n)%32)&131 == 0 {
		goto a
	}
	goto w
d:
	a = p + base.B2i32(q != 0)
	goto b
o:
	p = d + 2
	q = o
	goto d
n:
	if 13 < uint32(f) {
		goto c
	}
	if int32(1)<<(uint(f)%32)&9217 == 0 {
		goto c
	}
	p = d
	q = f
	goto d
}
func Fn20547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, u, e, b, H, v, n, I, f, g, h, w, x, J, y, z int32
	var A, K, B, o, L, c, p, C, q, r, s, D, N, O, E, i int32
	var t, F, P, Q, j, d, R, S, T, U, V, W, X, G, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, k int32
	_, _ = ac, ae
	l = -1
	if l1 == 0 {
		k = l
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		k = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn19943(m, l0, base.I64_extend_i32_u(e)+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b == 0 {
		k = l
		goto a
	}
	if e != 0 {
		goto i
	}
j:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e+b))) = uint8(v)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[355]))))
	if I < v {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = B - 1
	if B <= 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = o
	p = L + o<<4
n:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto d
	}
	q = C
	r = b
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == D {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[356]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[356]))))
	if N != O {
		goto d
	}
q:
	E = 1
	q = q + E
	r = r + E
	goto o
a:
	return k
b:
	return 0
i:
	base.MemoryCopy(m, b, u, e)
	goto j
k:
	if n == 91 {
		goto r
	}
	f = n
s:
	g = 1
	h = b
t:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	if f == w {
		goto u
	}
	y = g
	z = w
v:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	A = 1
	g = y + A
	h = h + A
	goto t
r:
	f = 93
	goto s
w:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	goto l
u:
	x = g + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	if f != J {
		goto w
	}
	y = x
	z = f
	goto v
e:
	Y = *(*int32)(unsafe.Add(a, _consts[350]))
	if Y != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, _consts[351]))
	m.T0[ag].(func(*base.Module, int32))(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	k = G
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(R) <= uint32(b) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(S) <= uint32(b) {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(U) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return d
m:
	d = o
	goto f
A:
	if l0 == 0 {
		G = j
		goto e
	}
	d = j
	goto f
c:
	goto A
d:
	if c != 0 {
		goto h
	}
	i = 0
B:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[357]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	if t == F {
		goto C
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[356]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[356]))))
	if P != Q {
		goto h
	}
D:
	i = i + 1
	goto B
p:
	if s != 0 {
		goto q
	}
	j = c
	goto c
h:
	if 0 < c {
		c = c - 1
		p = p - 16
		goto n
	}
	j = -1
	goto c
C:
	if t != 0 {
		goto D
	}
	j = 0
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if W == 0 {
		G = d
		goto e
	}
	Fn19923(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	return d
z:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return d
x:
	Z = *(*int32)(unsafe.Add(a, _consts[352]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = 25704416
	ad = *(*int32)(unsafe.Add(a, _consts[353]))
	*(*int32)(unsafe.Add(a, _consts[353])) = ad - aa
	ae = 25704452
	af = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, _consts[354])) = af - 1
	goto y
}
func Fn20616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, f, w, x, l, b, F, n, c, o, d, p, y, z, A, B int32
	var t, G, H, I, J, h, q, K, L, N, O, P, Q, k, r, R int32
	var S, T, U, V, C, i, W, X, u, Y, Z, aa, v, ab, ac, ad int32
	var ae, j, s, g, e, D int32
	_, _, _, _ = H, L, P, ac
	E = m.G0
	f = E - 32
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < w {
		goto f
	}
g:
	m.G0 = f + 32
	return
f:
	x = l4 & 1
	l = x ^ 83
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if F&128 != 0 {
		goto h
	}
	n = l4 & 253
i:
	c = 0
	o = l1 + 20
	d = w
j:
	p = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if n&4 == 0 {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if y == 0 {
		goto d
	}
	if n&8 != 0 {
		goto k
	}
	A = c + l2
	B = y + (l3 - 1)
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G <= t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = J + t*20
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(q)
	g = c
	e = d
a:
	D = g + 1
	if D < e {
		c = D
		o = o + 16
		d = e
		goto j
	}
	goto g
h:
	n = l4
	goto i
d:
	if n&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(K)
	if p != 0 {
		goto m
	}
n:
	P = Fn20713(m, l0, p, c+l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	g = c
	e = d
	goto a
k:
	z = 1
	g = c - z
	e = d - z
	goto a
l:
	H = Fn20127(m, b, l, B, A, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		g = c
		e = d
		goto a
	}
c:
	return
e:
	k = c + l2
	r = Fn20667(m, l0, p, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if r == k {
		g = c
		e = d
		goto a
	}
	if x == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T == 0 {
		goto o
	}
	i = 25704920
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if W != 82 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u+Y != r {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if u+Z != k {
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	g = c
	e = d
	goto a
m:
	L = Fn20528(m, f+4, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if O == 0 {
		goto e
	}
	goto n
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab <= v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = ae + v*20
	s = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(s)
	g = c
	e = d
	goto a
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	C = 20
	i = U + V*C - C
	goto p
q:
	ac = Fn20127(m, b, l, r, k, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	g = c
	e = d
	goto a
}
func Fn21180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, ag, ah, d, ai, H, aj, r, s, e, t, u, j, k, l, I int32
	var v, J, K, w, L, x, f, g, y, N, z, A, c, O, P, B int32
	var C, h, i, Q, R, S, T, U, ak, al, am, an, ao, ap, aq, ar int32
	var as, at int32
	var V, W, X, n, D, b, E, o, F, Y, G, Z, aa, ab, ac, au int64
	var av, aw, ax, ay, az, aA, aB, aC, p, ad, q, ae int64
	_, _ = ao, aq
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af != 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ag = Fn19928(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto g
	}
h:
	if !(V <= 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		return
	}
d:
	return
i:
	H = base.I32_wrap_i64(W)
	if H != 0 {
		goto j
	}
k:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X < 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = aj
	D = X
	E = 1
	t = d
	r = s
	n = D
	b = E
	e = t
l:
	if 0 < n {
		goto m
	}
	q = n
n:
	ae = b << 1
	if ae < q {
		s = e
		D = q
		E = ae
		t = r
		r = s
		n = D
		b = E
		e = t
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == T {
		goto b
	}
	U = base.I32_wrap_i64(q) * 24
	if U == 0 {
		goto b
	}
	base.MemoryCopy(m, T, e, U)
b:
	ak = *(*int32)(unsafe.Add(a, _consts[350]))
	if ak != 0 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, _consts[351]))
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto d
	}
a:
	return
g:
	W = V * 24
	d = Fn19930(m, W)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	goto h
j:
	base.MemoryFill(m, d, int32(0), H)
	goto k
m:
	o = n
	F = 0
	u = 0
q:
	Y = o - F
	if b < Y {
		goto r
	}
	G = Y
s:
	Z = o - (F + base.I64_extend32_s(G))
	if b < Z {
		goto t
	}
	aa = Z
u:
	j = base.I32_wrap_i64(aa)
	k = base.I32_wrap_i64(G)
	l = 0
	I = base.B2i32(l < k)
	if base.B2i32(I == l)&base.B2i32(j <= l) == l {
		goto v
	}
	p = o
w:
	S = u + base.I32_wrap_i64(b)<<1
	ad = base.I64_extend_i32_s(S)
	if ad < p {
		o = p
		F = ad
		u = S
		goto q
	}
	q = p
	goto n
r:
	G = b
	goto s
t:
	aa = b
	goto u
v:
	v = 0
	J = 24
	K = u * J
	w = r + K
	L = w + k*J
	x = base.B2i32(v < j)
	f = v
	g = v
	y = I
e:
	N = 24
	z = g * N
	A = f * N
	c = z + (K + e + A)
	if x&1 == 0 {
		goto f
	}
	if y&1 == 0 {
		goto c
	}
	O = w + A
	ab = *(*int64)(unsafe.Add(a, uint32(O)))
	P = L + z
	ac = *(*int64)(unsafe.Add(a, uint32(P)))
	if ab < ac {
		goto f
	}
	if ab != ac {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(O)+8))
	av = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if av < au {
		goto c
	}
f:
	B = w + A
	aw = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	h = f + 1
	i = g
x:
	Q = base.B2i32(i < j)
	R = base.B2i32(h < k)
	if h < k {
		x = Q
		f = h
		g = i
		y = R
		goto e
	}
	if i < j {
		x = Q
		f = h
		g = i
		y = R
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	p = aC
	goto w
c:
	C = L + z
	az = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	h = f
	i = g + 1
	goto x
o:
	al = *(*int32)(unsafe.Add(a, _consts[352]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[353]))
	*(*int32)(unsafe.Add(a, _consts[353])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, _consts[354])) = ar - 1
	goto p
}
func Fn21268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, E, b, F, G, H, I, p, n, J, r, s, K, t, u, L int32
	var N, O, P, Q, R, S, T, U, V, W, v, i, g, X, Y, Z int32
	var aa, w, o, x, ab, h, c, d, j, ac, ad, y, ae, af, ag, z int32
	var ah, ai, A, aj, ak, al, am, an, B, ao, ap, aq, ar, q, e, as int32
	var at, au, C, av, aw, k, l, D int32
	var ax, ay, az, aA int64
	_, _, _, _, _, _, _ = R, T, ac, ah, ak, aq, at
	f = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	n = Fn21060(m, b+44, 9268411, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 0
	u = Fn19971(m, K, n, -1, 128, t, b+40, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[350]))
	if N != 0 {
		goto f
	}
g:
	V = *(*int32)(unsafe.Add(a, _consts[351]))
	m.T0[V].(func(*base.Module, int32))(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	if u != v {
		goto h
	}
	i = 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g == 0 {
		goto j
	}
	X = Fn19972(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 100 {
		h = i
		c = g
		d = f
		goto b
	}
	ay = Fn19973(m, g, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if w == 0 {
		h = i
		c = g
		d = f
		goto b
	}
	o = w
k:
	az = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ay != az {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	h = i
	c = g
	d = ab
b:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if h != 0 {
		goto m
	}
	if d == 0 {
		goto n
	}
	A = Fn21078(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if A != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	B = 7
	ao = Fn19928(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto p
	}
	q = an<<4 + 88
	e = Fn19930(m, base.I64_extend_i32_u(q))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	if q != 0 {
		goto r
	}
s:
	C = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = C + aw<<3
	k = 0
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	D = k
t:
	m.G0 = b + 48
	return D
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(ax, int64(32))
	G = Fn19948(m, 8562206, b+32)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		D = 1
		goto t
	}
a:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r != 1 {
		goto u
	}
	s = 0
v:
	h = s
	c = f
	d = f
	goto b
u:
	s = r
	goto v
f:
	O = *(*int32)(unsafe.Add(a, _consts[352]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[353]))
	*(*int32)(unsafe.Add(a, _consts[353])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[354]))
	*(*int32)(unsafe.Add(a, _consts[354])) = U - 1
	goto g
h:
	i = u
	goto i
j:
	h = i
	c = 0
	d = f
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if x != 0 {
		o = x
		goto k
	}
	h = i
	c = g
	d = f
	goto b
m:
	ac = Fn19978(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = h
	l = j
	goto c
n:
	y = Fn19978(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		goto w
	}
	z = y
x:
	ah = Fn19978(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = z
	l = j
	goto c
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(aA, int64(32))
	af = Fn19948(m, 8562474, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	z = 1
	goto x
o:
	ak = Fn19978(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = A
	l = j
	goto c
p:
	aq = Fn19978(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = B
	l = j
	goto c
q:
	at = Fn19978(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = B
	l = j
	goto c
r:
	base.MemoryFill(m, e, int32(0), q)
	goto s
}
func Fn21768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, p, q, C, D, r, s, E, t, F, G, H, I, J, u int32
	var c, v, w, K, x, L, N, O, P, Q, R, y, S, T, U, V int32
	var z, W int32
	var X, Y, f, Z, aa, d, ab, ac, g, ad, ae, h, af, ag, i, ah int64
	var ai, j, aj, ak, al, am, k, an, ao, e, ap, aq, l, ar, as, n int64
	var at, A, o, au int64
	B = m.G0
	b = B - 48
	m.G0 = b
	switch l1 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		c = 1376
		goto b
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	default:
	}
	if l0 == 0 {
		goto a
	}
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if R&8 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, _consts[358]))
	if U <= 0 {
		goto a
	}
t:
	if uint32(l1) <= 10 {
		goto u
	}
	z = 9139771
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn21522(m, l0, 8483380, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
a:
	m.G0 = b + 48
	return
b:
	v = l0 + c
	w = l0 + 1072
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(w)))
	l = ap - aq
	if 9223372036853 < l {
		goto w
	}
	if l < -9223372036853 {
		goto x
	}
	ar = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	as = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	n = ar + l*1000000 - as
e:
	at = *(*int64)(unsafe.Add(a, uint32(l0)+1328))
	A = n - at
	if A <= 1 {
		goto y
	}
	o = A
z:
	au = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = o + au
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if K&8 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, _consts[358]))
	if O <= 0 {
		goto a
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	P = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Fn21522(m, l0, 8499160, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	goto a
m:
	c = 1384
	goto b
r:
	u = l0 + 1072
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(u)))
	k = al - am
	if 9223372036853 < k {
		goto C
	}
	if k < -9223372036853 {
		goto D
	}
	an = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ao = int64(*(*int32)(unsafe.Add(a, uint32(u)+8)))
	e = an + k*1000000 - ao
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = e
	goto c
q:
	c = 1416
	goto b
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if s&32 != 0 {
		goto E
	}
	J = s | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(J)
	c = 1408
	goto b
o:
	c = 1400
	goto b
n:
	c = 1392
	goto b
l:
	r = l0 + 1072
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(r)))
	i = af - ag
	if 9223372036853 < i {
		goto F
	}
	if i < -9223372036853 {
		goto G
	}
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ai = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	j = ah + i*1000000 - ai
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+1336))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0)+1368)) = j - aj + ak
	goto c
k:
	q = l0 + 1072
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(q)))
	g = ab - ac
	if 9223372036853 < g {
		goto H
	}
	if g < -9223372036853 {
		goto I
	}
	ad = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ae = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	h = ad + g*1000000 - ae
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+1328)) = h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	D = C & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(D)
	goto c
j:
	p = l0 + 1072
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(p)))
	f = X - Y
	if 9223372036853 < f {
		goto J
	}
	if f < -9223372036853 {
		goto K
	}
	Z = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	aa = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	d = Z + f*1000000 - aa
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+1320)) = d
	goto c
J:
	d = 9223372036854775807
	goto i
K:
	d = int64(-9223372036854775807 - 1)
	goto i
H:
	h = 9223372036854775807
	goto h
I:
	h = int64(-9223372036854775807 - 1)
	goto h
F:
	j = 9223372036854775807
	goto g
G:
	j = int64(-9223372036854775807 - 1)
	goto g
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, _consts[358]))
	if H <= 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9061557
	Fn21522(m, l0, 8917801, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	goto a
L:
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if F <= 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[358]))
	if 0 < G {
		goto M
	}
	goto a
d:
	return
C:
	e = 9223372036854775807
	goto f
D:
	e = int64(-9223372036854775807 - 1)
	goto f
w:
	n = 9223372036854775807
	goto e
x:
	n = int64(-9223372036854775807 - 1)
	goto e
y:
	o = 1
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if L <= 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[358]))
	if 0 < N {
		goto B
	}
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if S <= 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[358]))
	if 0 < T {
		goto t
	}
	goto a
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[359])))
	z = V
	goto v
}
func Fn21771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, h, s, i, j, k, t, u, v, J, l, w, x, y, z, A int32
	var B, C, K int32
	var L, N, o, O, P, b, c, Q, R, S, d, e, T, U, V, D int64
	var E, F, f, n, g, W, X, Y, Z, G, p, aa, ab, q, ac, H int64
	var I int64
	r = l0 + 1072
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(r)))
	o = L - N
	if 9223372036853 < o {
		goto e
	}
	if o < -9223372036853 {
		goto f
	}
	O = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	P = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	b = O + o*1000000 - P
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+1360)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	if 0 < b {
		goto g
	}
	D = 1000000
	E = c * D
	*(*int64)(unsafe.Add(a, uint32(l0)+1208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	f = F
	n = E
	g = F * D
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+1104)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1520))
	if h == 0 {
		goto h
	}
	i = l0 + 1472
	j = base.I32_rem_u_s(h, int32(6))
	if j != 0 {
		goto i
	}
	k = 5
j:
	t = i + k<<3
	W = *(*int64)(unsafe.Add(a, uint32(t)))
	if 1000000 <= b-W {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if J&2 == 0 {
		goto l
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+1304))
	if X == 0 {
		goto m
	}
n:
	l = k
	w = h
o:
	x = l << 3
	Y = *(*int64)(unsafe.Add(a, uint32(i+x)))
	y = l + 1
	if uint32(y) < 6 {
		goto p
	}
	z = l - 5
q:
	if 6 <= uint32(w) {
		goto r
	}
	A = 0
s:
	B = A << 3
	Z = *(*int64)(unsafe.Add(a, uint32(i+B)))
	G = Y - Z
	if G <= 1 {
		goto t
	}
	p = G
u:
	C = l0 + 1424
	aa = *(*int64)(unsafe.Add(a, uint32(C+x)))
	ab = *(*int64)(unsafe.Add(a, uint32(B+C)))
	q = aa - ab
	if 9223372036855 <= q {
		goto v
	}
	ac = base.I64_div_s(q*1000000, p)
	H = ac
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1304)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	if I < 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if K&2 != 0 {
		goto b
	}
	if 1000000 <= b-I {
		goto b
	}
	return 0
e:
	b = 9223372036854775807
	goto c
f:
	b = int64(-9223372036854775807 - 1)
	goto c
g:
	if c <= 9223372036853 {
		goto x
	}
	if uint64(b) < 1000000 {
		d = 9223372036854775807
		goto d
	}
	R = base.I64_div_u_s(b, int64(1000000))
	S = base.I64_div_u_s(c, R)
	d = S
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+1208)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	if e <= 9223372036853 {
		goto y
	}
	if uint64(b) < 1000000 {
		f = e
		n = d
		g = 9223372036854775807
		goto a
	}
	U = base.I64_div_u_s(b, int64(1000000))
	V = base.I64_div_u_s(e, U)
	f = e
	n = d
	g = V
	goto a
x:
	Q = base.I64_div_s(c*1000000, b)
	d = Q
	goto d
y:
	T = base.I64_div_s(e*1000000, b)
	f = e
	n = d
	g = T
	goto a
h:
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+1472)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1424)) = c + f
	*(*int64)(unsafe.Add(a, uint32(l0)+1304)) = g + n
	return s
i:
	k = j - 1
	goto j
k:
	u = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = u
	v = j << 3
	*(*int64)(unsafe.Add(a, uint32(l0+v)+1424)) = c + f
	*(*int64)(unsafe.Add(a, uint32(v+i))) = b
	l = j
	w = u
	goto o
l:
	return 0
m:
	*(*int64)(unsafe.Add(a, uint32(t))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+k<<3+1424))) = c + f
	goto n
p:
	z = y
	goto q
r:
	A = z
	goto s
t:
	p = 1
	goto u
v:
	H = base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_convert_i64_u(q), float64(1e+06)), base.F64_convert_i64_u(p)))
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = b
	return 1
}
func Fn21810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, L, c, N, t, O, P, f, Q, R, j, S, T, u, U, V int32
	var g, v, k, W, X, w, Y, x, y, z, d, h, Z, l, aa, ab int32
	var A, ac, B, i, C, n, ad, ae, D, af, E, F, G, o, H, I int32
	var p, ag, ah, ai, aj, ak, J, q, al, am, an, ao, r, ap, aq, ar int32
	var as, e, s, at, au, av, aw, b, ax int32
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn22008(m, N, 8673860)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	if l2&1 == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+116)))
	if P != 65 {
		goto d
	}
	if l4 == 0 {
		o = l3
		goto e
	}
	f = l2 & -129
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q == 1 {
		goto i
	}
j:
	g = Fn28008(m, l3, 13, l4)
	a = m.M
	if g == 0 {
		H = l3
		I = l4
		goto f
	}
	v = g - l3
	if l3 != g {
		goto k
	}
l:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	y = g + x
	z = l4 + (v ^ -1)
	if z == 0 {
		o = y
		goto e
	}
	d = y
	h = z
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 10 {
		goto n
	}
o:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	i = Fn28008(m, d, 13, h)
	a = m.M
	if i == B {
		H = d
		I = h
		goto f
	}
	C = i - d
	if d != i {
		goto p
	}
q:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	F = i + E
	G = h + (C ^ -1)
	if G != 0 {
		d = F
		h = G
		goto m
	}
	o = F
e:
	if l2&128 != 0 {
		goto r
	}
	b = 0
a:
	ax = m.G0
	m.G0 = ax + 32
	return b
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	b = 2
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, l2, l3, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b = av
	goto a
c:
	b = e
	goto a
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak == 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, l2, o, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	e = ar
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, l2, H, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	b = ai
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if R != 10 {
		goto w
	}
x:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	goto j
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	u = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, f, 23806468, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if u != 0 {
		e = u
		goto c
	}
	goto x
y:
	b = 23
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	w = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, f, l3, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if w != 0 {
		e = w
		goto c
	}
	goto l
z:
	b = 23
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	A = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, f, 23806468, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if A != 0 {
		e = A
		goto c
	}
	goto o
A:
	b = 23
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	D = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, n, f, d, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if D != 0 {
		e = D
		goto c
	}
	goto q
B:
	b = 23
	goto a
v:
	b = 23
	goto a
t:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == J {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, l2, 23806468, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = an
	goto a
C:
	b = 23
	goto a
u:
	b = 23
	goto a
s:
	b = 23
	goto a
}
func Fn21879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, v, w, x, k, H, c, l, g, n, y, I, J, K, h int32
	var z, o, A, f, p, L, N, O, P, Q, i, R, B, S, T, U int32
	var V, W, X, Y, Z, aa, ab, C, q, ac, ad, ae, af, ag, e, ah int32
	var D, ai, aj, ak, al, am, an, ao, d, ap, r, aq, ar, E, s, as int32
	var at, au, F, t, u, av, aw, ax, ay, j int32
	G = m.G0
	b = G - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = ax
d:
	m.G0 = b + 48
	return j
e:
	w = l1 + 16
	x = v
	k = 0
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if H&1 == 0 {
		goto i
	}
	t = k
j:
	if t != 0 {
		j = t
		goto d
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = w
	n = x
	c = l
	g = n
k:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		l = g
		n = y
		c = l
		g = n
		goto k
	}
	I = Fn21348(m, g+4, b+40, b+44)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if I != 0 {
		goto l
	}
	if h&128 == 0 {
		d = k
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != 0 {
		goto m
	}
	e = 23
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ah&8 == 0 {
		d = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if D != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, _consts[360]))
	if ak <= 0 {
		d = e
		goto b
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	Fn21524(m, l0, 8960332, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = e
b:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if r == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = base.B2i32(uint32(ar) <= uint32(aq))
r:
	if E != 0 {
		goto s
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F != 0 {
		x = F
		k = d
		goto h
	}
	t = d
	goto j
a:
	return 0
l:
	z = 4096
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(z) <= uint32(o) {
		goto u
	}
	A = o
v:
	if h&1 != 0 {
		goto w
	}
	f = o
x:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto y
	}
	i = 23
z:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if R&8 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if B != 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, _consts[360]))
	if U <= 0 {
		goto c
	}
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21524(m, l0, 8960287, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn21349(m, Z+4, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ab - f
	C = 0
	if i == C {
		d = C
		goto b
	}
	j = i
	goto d
u:
	A = z
	goto v
w:
	f = A
	goto x
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, h, L, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = P
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if S <= 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[360]))
	if 0 < T {
		goto B
	}
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, h, ac, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = af
	goto n
o:
	ai = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ai <= 0 {
		d = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[360]))
	if 0 < aj {
		goto p
	}
	d = e
	goto b
q:
	E = 1
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto t
C:
	Fn21339(m, s+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[361]))
	m.T0[at].(func(*base.Module, int32))(m, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto D
g:
	j = 23
	goto d
}
func Fn22311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, g, p, d, q, aj, h, ak, r, al, am, s, an, ao, t, ap int32
	var aq, u, v, w, x, y, i, ar, as, z, A, at, l, n, B, C int32
	var e, D, au, j, av, E, aw, ax, F, G, ay, az, H, aA, aB, I int32
	var J, K, L, k, aC, aD, N, o, O, P, Q, b, R, aE, c, aF int32
	var S, aG, aH, T, U, aI, aJ, V, aK, aL, W, aM, aN, X, aO, aP int32
	var Y, aQ, aR, Z, aS, aT, aa, ab, ac, ad, f, aU, ae, aV, af, ag int32
	var aW, aX, ah int32
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ai {
	case 0:
		goto b
	default:
	case 4:
		goto c
	}
a:
	return
c:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch at - 8 {
	case 0:
		goto d
	default:
		goto a
	case 8:
		goto e
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	p = g & 3
	if 4 <= uint32(g) {
		goto f
	}
	x = l1
g:
	y = p
	i = x
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = ar ^ -1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(as)
	z = 1
	A = y - z
	if A != 0 {
		y = A
		i = i + z
		goto h
	}
	goto a
f:
	d = l1
	q = g & -4
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = -1
	ak = aj ^ h
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	r = d + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	am = al ^ h
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(am)
	s = d + 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = an ^ h
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ao)
	t = d + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aq = ap ^ h
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aq)
	u = 4
	v = d + u
	w = q - u
	if w != 0 {
		d = v
		q = w
		goto i
	}
	if p == 0 {
		goto a
	}
	x = v
	goto g
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto a
	}
	O = 1
	P = int32(uint32(o-O)>>2) + O
	Q = P & 3
	if 13 <= uint32(o) {
		goto j
	}
	ac = l1
k:
	ad = Q
	f = ac
l:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ae = -1
	aV = aU ^ ae
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aV)
	af = 1
	ag = f + af
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aX = aW ^ ae
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aX)
	ah = ad - af
	if ah != 0 {
		ad = ah
		f = f + 4
		goto l
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto a
	}
	n = 1
	B = int32(uint32(l-n)>>(uint(n)%32)) + n
	C = B & 3
	if 7 <= uint32(l) {
		goto m
	}
	K = l1
n:
	L = C
	k = K
o:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aD = aC ^ -1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aD)
	N = L - 1
	if N != 0 {
		L = N
		k = k + 2
		goto o
	}
	goto a
m:
	e = l1
	D = B & -4
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = -1
	av = au ^ j
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(av)
	E = e + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ax = aw ^ j
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ax)
	F = 4
	G = e + F
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	az = ay ^ j
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(az)
	H = e + 6
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aB = aA ^ j
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aB)
	I = e + 8
	J = D - F
	if J != 0 {
		e = I
		D = J
		goto p
	}
	if C == 0 {
		goto a
	}
	K = I
	goto n
j:
	b = l1
	R = P & 2147483644
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = -1
	aF = aE ^ c
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
	S = b + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aH = aG ^ c
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aH)
	T = 4
	U = b + T
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aJ = aI ^ c
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aJ)
	V = b + 5
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aL = aK ^ c
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aL)
	W = b + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aN = aM ^ c
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aN)
	X = b + 9
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aP = aO ^ c
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aP)
	Y = b + 12
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aR = aQ ^ c
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aR)
	Z = b + 13
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aT = aS ^ c
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aT)
	aa = b + 16
	ab = R - T
	if ab != 0 {
		b = aa
		R = ab
		goto q
	}
	if Q == 0 {
		goto a
	}
	ac = aa
	goto k
}
func Fn23609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, h, i, F, w, G int64
	var H, c, e, I, J, K, x, L, N, O, P, Q, R, j, k, l int32
	var y, S, T, U, V, n, z, o, b, A, p, W, f, X, q, Y int32
	var Z, aa, ab, r, s, d, B, ac, C, t, u, ad, D, E, ae, g int32
	var af, ag, ah int32
	v = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto h
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	if e < 21 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto b
	}
	x = Fn25472(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N != 0 {
		goto i
	}
j:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = x
b:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R <= 0 {
		goto k
	}
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	return l1
h:
	Fn23956(m, l1, 9213763, l2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto d
	}
a:
	return 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < j {
		goto m
	}
	b = j
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if b < 35 {
		r = 34
		goto e
	}
	f = Fn25472(m, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		r = b
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z != 0 {
		goto o
	}
p:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	r = b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = r
	s = 16
	if uint32(b-1000000000) < 3294967297 {
		g = s
		goto c
	}
	if 1000000000-b < p {
		g = s
		goto c
	}
	if p < -999999998-b {
		g = s
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W&1 != 0 {
		goto q
	}
	B = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	if b <= 49 {
		goto s
	}
	C = b
t:
	if b != 0 {
		goto u
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if ae == 0 {
		goto v
	}
	g = 5
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
v:
	goto l
m:
	k = -1
	l = 0
	y = j
	h = v
	i = v
w:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 1 {
		goto x
	}
	if 15 < uint64(h) {
		n = 0
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	n = base.I32_wrap_i64(int64(uint64(F)>>(uint(i)%64))) & 15
g:
	*(*uint8)(unsafe.Add(a, uint32(S+y+k))) = uint8(n)
	z = 1
	w = h + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w < base.I64_extend_i32_s(o) {
		k = k - z
		l = l + z
		y = o
		h = w
		i = i + 4
		goto w
	}
	b = o
	goto n
x:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+l))))
	n = V
	goto g
o:
	Fn25474(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
q:
	B = -128
	goto r
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))))
	C = ac
	goto t
u:
	t = d + C + 8
	u = A
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ad)
	D = 1
	E = u + D
	if uint32(E) < uint32(b+A) {
		t = t - D
		u = E
		goto y
	}
	goto f
	goto f
}
func Fn24010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, d, y, z, b, c, n, A, o, B, C, D, p, E, F, e int32
	var G, H, I, q, r, s, t, u, J, K, L, N, v, O, P, w int32
	var Q, R, S, T, f, U, V, W, X, g, Y, Z, aa, ab, h, ac int32
	var ad, ae, af, i, ag, ah, ai, aj, j, ak, al, am, an, k, ao, ap int32
	var aq, ar, l, as, at, au, av, aw, ax int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = B, E, J, L, S, W, aa, ae, ai, am, aq, au, aw
	x = m.G0
	d = x + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918136
	Fn23747(m, l0+12, l1, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn23748(m, l0+76, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+596)) = uint16(b)
	c = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+532)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+212)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(base.B2i32(l3&8192 == n))
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < A {
		goto e
	}
	o = l2 + 2360
f:
	B = Fn26707(m, l0+656, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto g
	}
	p = l2 + 2168
h:
	E = Fn26707(m, l0+720, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = Fn25595(m, d, l2+1928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch H {
	case 0:
		s = 9357320
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	o = l2 + 1860
	goto f
g:
	p = l2 + 1860
	goto h
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = l0 + 793
	*(*uint16)(unsafe.Add(a, uint32(l0)+792)) = uint16(u)
	J = Fn25464(m, l0+784, t, -1, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn25590(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = l1 + 16
	O = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(w)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if Q == w {
		goto k
	}
d:
	m.G0 = d - -64
	return l0
b:
	t = s
	goto c
i:
	s = e + 19
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if q != 0 {
		goto l
	}
	r = 9357320
m:
	t = r
	goto c
l:
	r = q
	goto m
k:
	Fn23749(m, d, l1, 0, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26722(m, l0+144, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = Fn26714(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn23749(m, f, l1, 1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26722(m, l0+208, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = Fn26714(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn23749(m, g, l1, 2, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26722(m, l0+272, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = Fn26714(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn23749(m, h, l1, 3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26722(m, l0+336, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = Fn26714(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn23749(m, i, l1, 4, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26722(m, l0+400, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = Fn26714(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn23749(m, j, l1, 5, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26722(m, l0+464, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = Fn26714(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn23749(m, k, l1, 6, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn26722(m, l0+528, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = Fn26714(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn23749(m, l, l1, 7, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26722(m, l0+592, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn26714(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, Y, b, Z, aa, B, C, D, E, e, k, o, d, f, ab, F int32
	var p, ac, ad, G, ae, af, ag, ah, ai, H, I, q, r, aj, ak, l int32
	var g, h, J, K, s, n, c, L, i, al, N, O, am, an, ao, t int32
	var ap, aq, ar, as, at, au, av, aw, ax, P, Q, u, v, ay, az, w int32
	var x, R, S, y, z int32
	var aA, aB, T, U, V, aC, aD int64
	var W, j, X float64
	_, _, _, _ = ah, aj, aw, ay
	A = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	Fn23255(m, l6, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 63 < l5 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < 0 {
		goto i
	}
	C = B >> 5
j:
	if C == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4294967296
	D = 23990908
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aA
	E = l5 + 1
	e = l4
	k = l0 + 80
	o = 0
	d = A
	f = -1
k:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab == 0 {
		l = e
		g = d
		h = f
		goto c
	}
	F = int32(1) << (uint(o) % 32)
	if e&F != 0 {
		l = e
		g = d
		h = f
		goto c
	}
	p = Fn23241(m, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	G = int32(int64(e) | int64(F))
	ae = Fn24285(m, ad, l1, b+104, 0, l3, G, E, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		q = d
		r = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag <= d {
		q = d
		r = f
		goto d
	}
	ah = Fn23245(m, l6, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	q = H
	r = I
d:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aB
	aj = Fn23248(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = G
	g = q
	h = r
c:
	J = o + 1
	if J != 6 {
		e = l
		k = k + 4
		o = J
		d = g
		f = h
		goto k
	}
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(l3)&9223372036854775807)) == 0 {
		goto l
	}
	V = 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s <= 0 {
		y = g
		z = h
		goto e
	}
	n = s<<2 - 4
	c = g
	L = s + 1
	i = h
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if N < 0 {
		goto o
	}
	O = N >> 5
p:
	if O <= c {
		y = c
		z = i
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if am == 0 {
		goto q
	}
f:
	t = Fn23241(m, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+n)))
	as = int32(*(*int8)(unsafe.Add(a, uint32(l0)+120)))
	at = Fn24285(m, ar, l1, b+104, as, l3, l, E, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		u = c
		v = i
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av <= c {
		u = c
		v = i
		goto g
	}
	aw = Fn23245(m, l6, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	u = P
	v = Q
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aD
	ay = Fn23248(m, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = u
	x = v
r:
	R = 1
	S = L - R
	if uint32(R) < uint32(S) {
		n = n - 4
		c = w
		L = S
		i = x
		goto n
	}
	y = w
	z = x
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 128
	return
a:
	return
i:
	C = aa
	goto j
l:
	W = float64(-1.8014398509481984e+16)
	if base.F64_lt(l3, W) != 0 {
		j = W
		goto h
	}
	if base.F64_gt(l3, float64(1.8014398509481984e+16)) == 0 {
		j = l3
		goto h
	}
	j = float64(1.8014398509481984e+16)
h:
	K = base.F64_lt(j, float64(0))
	if K != 0 {
		goto s
	}
	X = j
t:
	T = base.I64_trunc_sat_f64_s(base.F64_floor(X))
	if K != 0 {
		goto u
	}
	U = T
v:
	V = U
	goto m
s:
	X = base.F64_neg(j)
	goto t
u:
	U = 0 - T
	goto v
o:
	O = al
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(an+n)))
	aC = *(*int64)(unsafe.Add(a, uint32(ao)))
	if V <= aC {
		w = c
		x = i
		goto r
	}
	goto f
	goto f
}
func Fn24463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, Q, g, R, w, h, e, S, c, q, r, x, y, z, T, i int64
	var s, U, t, V, A, B, W, u, X, C, Y, Z, D, aa, ab, E int32
	var F, ac, ad, ae, G, k, l, b, H, af, I, J, d, K, ag, L int32
	var ah, N, O, P, n, o, p, v, ai, aj, f int32
	_, _, _ = ad, ag, ah
	j = 0
	s = 0
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s < U {
		f = s
		goto a
	}
	if l2 == 1280 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if l1 < 0 {
		c = j
		goto d
	}
	if C <= l1 {
		c = j
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	S = *(*int64)(unsafe.Add(a, uint32(Y+l1<<3)))
	c = S
d:
	if 1278 < uint32(l2-1) {
		G = s
		goto e
	}
	Z = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto k
	}
	q = 32
l:
	if c&q != 0 {
		G = Z
		goto e
	}
	D = l0 + 472
	if l3 == 1 {
		goto m
	}
	r = c
n:
	if l1 < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aa <= l1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(ab+l1<<3))) = q | r
f:
	E = int32(uint32(base.I32_wrap_i64(r))>>8) & 1048575
	x = base.I64_extend_i32_s(l3)
	F = Fn24462(m, l0, l1, E, x|base.I64_extend_i32_u(l2)<<48, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if l3 == 1 {
		goto o
	}
	y = 0
p:
	ad = Fn24462(m, l0, F, E, y|x|360287970189639680, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	return F
a:
	return f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if l1 < 0 {
		g = j
		goto g
	}
	if t <= l1 {
		g = j
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	Q = *(*int64)(unsafe.Add(a, uint32(V+l1<<3)))
	g = Q
g:
	A = base.I32_wrap_i64(g)
	if l3 <= A&3 {
		goto q
	}
	if l3 == 1 {
		goto r
	}
	if g&32 == 0 {
		f = l1
		goto a
	}
s:
	B = int32(uint32(A)>>8) & 1048575
	if B < t {
		goto t
	}
	w = 0
u:
	h = w
b:
	u = int32(uint32(base.I32_wrap_i64(h))>>8) & 1048575
	if t <= u {
		h = 0
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	e = *(*int64)(unsafe.Add(a, uint32(X+u<<3)))
	if e&8 != 0 {
		h = e
		goto b
	}
	if uint64(e) < 360287970189639680 {
		h = e
		goto b
	}
	if l3 < base.I32_wrap_i64(e)&3 {
		h = e
		goto b
	}
	f = u
	goto a
q:
	return l1
r:
	if g&64 != 0 {
		goto s
	}
	f = l1
	goto a
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	R = *(*int64)(unsafe.Add(a, uint32(W+B<<3)))
	w = R
	goto u
e:
	k = l1
	z = c
	l = G
v:
	b = int32(uint32(base.I32_wrap_i64(z))>>8) & 1048575
	if b == 0 {
		v = k
		goto h
	}
	H = 0
	if b < C {
		goto w
	}
	i = 0
x:
	I = base.I32_wrap_i64(i) & 3
	if l3 < I {
		n = l
		o = H
		p = b
		goto i
	}
	if uint32(I) < uint32(l3) {
		v = k
		goto h
	}
	if i&8 != 0 {
		n = l
		o = H
		p = b
		goto i
	}
	J = 0
	d = base.I32_wrap_i64(int64(uint64(i) >> 48))
	if uint32(l2) < uint32(d) {
		goto y
	}
	K = J
z:
	ag = base.B2i32(l2 == d)
	if l2 == d {
		goto A
	}
	L = K
B:
	ah = base.B2i32(uint32(d) < uint32(l2))
	if uint32(d) < uint32(l2) {
		goto C
	}
	N = L
D:
	if l2 == d {
		goto E
	}
	O = l
F:
	if uint32(d) < uint32(l2) {
		goto G
	}
	P = k
H:
	n = O
	o = N
	p = P
i:
	if o == 0 {
		k = p
		z = i
		l = n
		goto v
	}
	if o != 3 {
		f = n
		goto a
	}
	v = p
h:
	ai = Fn24462(m, l0, v, b, base.I64_extend_i32_s(l3)|base.I64_extend_i32_u(l2)<<48, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	f = ai
	goto a
k:
	q = 64
	goto l
m:
	r = c & -33
	goto n
c:
	return 0
o:
	y = c & 32
	goto p
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	T = *(*int64)(unsafe.Add(a, uint32(af+b<<3)))
	i = T
	goto x
y:
	K = 3
	goto z
A:
	L = 1
	goto B
C:
	N = J
	goto D
E:
	O = b
	goto F
G:
	P = b
	goto H
}
func Fn24693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, X, e, Y, o, Z, E, aa, ab, F, ac, ad, ae, b, af, ag int32
	var ah, G, H, ai, aj, y, ak, al, am, an, p, j, ao, ap, I, aq int32
	var ar, J, q, K, d, f, g, k, h, as, at, z, L, au, N, av int32
	var r, O, s, A, aw, i, t, u, ax, B, P, ay, Q, az, aA, aB int32
	var aC, aD, aE, aF, v, l, w, n, R, aG, C, S, T, U, aH, aI int32
	var aJ, aK int32
	var x, V, W, D float64
	_, _ = aB, aE
	c = 0
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < Y {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 == o {
		p = l1
		j = c
		goto g
	}
	if o == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z-E)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(F-E)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ab == ad {
		p = l1
		j = c
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b = m.T0[ae].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	x = Fn22885(m, l1, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ah <= 0 {
		goto m
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	Fn22882(m, b, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = b
	j = b
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	I = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if J < 0 {
		goto n
	}
	q = J >> 5
o:
	if q <= 0 {
		goto h
	}
	K = l0 + 98
	d = 0
	f = c
	g = c
	k = c
	h = c
p:
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < as {
		C = f
		S = g
		T = h
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if z < 0 {
		goto r
	}
	L = z >> 5
s:
	if uint32(d) < uint32(L) {
		goto t
	}
	r = 65535
u:
	O = 65535
	s = r & O
	A = h & O
	if s == A {
		i = f
		t = g
		goto i
	}
	if f <= 0 {
		i = f
		t = g
		goto i
	}
	Fn24694(m, l0, l2, A, f, I, g, A, l3, p, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 0
	t = g + 1
i:
	if s == 39 {
		goto v
	}
	if k != 0 {
		goto d
	}
	if 127 < uint32(s) {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[363]))))
	if aD == 0 {
		goto d
	}
	v = d
	l = i + 1
	w = 0
	n = r
e:
	R = v + 1
	if R < q {
		d = R
		f = l
		g = t
		k = w
		h = n
		goto p
	}
	C = l
	S = t
	T = n
q:
	if C <= 0 {
		goto h
	}
	U = T & 65535
	Fn24694(m, l0, l2, U, C, I, S, U, l3, p, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	if j == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32))(m, j)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return l2
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
k:
	Fn24676(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
m:
	V = float64(1.838821689216e+17)
	if base.F64_gt(x, V) != 0 {
		goto x
	}
	W = float64(-1.84303902528e+17)
	if base.F64_lt(x, W) != 0 {
		goto y
	}
	ai = Fn25785(m, x)
	a = m.M
	if ai != 0 {
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	D = x
	y = aj
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = D
	ak = y&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ak)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	al = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(al)
	goto b
x:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if G&16 != 0 {
		D = V
		y = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if H&16 != 0 {
		D = W
		y = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
n:
	q = ar
	goto o
r:
	L = at
	goto s
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if z&2 != 0 {
		goto z
	}
	N = au
A:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+N))))
	r = av
	goto u
z:
	N = K
	goto A
v:
	u = d + 1
	if q <= u {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if B < 0 {
		goto B
	}
	P = B >> 5
C:
	if uint32(P) <= uint32(u) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B&2 != 0 {
		goto D
	}
	Q = ay
E:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+Q))))
	if az != 39 {
		goto f
	}
	aA = 39
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aA)
	aB = Fn26695(m, l2, e+12, 0, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = u
	l = i
	w = k
	n = h
	goto e
f:
	v = d
	l = i
	w = base.B2i32(k == 0)
	n = h
	goto e
B:
	P = ax
	goto C
D:
	Q = K
	goto E
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(r)
	aE = Fn26695(m, l2, e+14, 0, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	v = d
	l = i
	w = k
	n = h
	goto e
}
func Fn25702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, W, X, Y, Z, aa, j, ab, z, ac, A, B, n, C int32
	var D, ad, o, E, F, ae, G, af, H, ag, k, I, b, ah, J, ai int32
	var p, aj, ak, al, am, an, q, ao, ap, g, r, s, K, L, N, O int32
	var P, t, u, v, Q, R, S, h, l, T, w, x, U, V, aq, i int32
	var d, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = -1
	if l1&-1024 == 55296 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(l1) <= 65535 {
		goto g
	}
	if uint32(l1) <= 1114111 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = ag - 1
c:
	I = 1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(W+k<<(uint(I)%32)))))
	if b == I {
		d = e
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if uint32(b) < uint32(ah) {
		goto i
	}
	if 64511 < uint32(b) {
		d = e
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if uint32(b) < uint32(ak) {
		d = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	q = al + (am+(b-an))&-2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(ao) <= uint32(b) {
		g = q
		goto d
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	g = q + ap&31<<1 + 2
d:
	if 1114111 < uint32(l2) {
		d = e
		goto a
	}
	if uint32(l2) <= 13311 {
		goto j
	}
	R = l2 << 6 & 65472
	S = (int32(uint32(l2)>>9) + 13312) & 32766
	h = g
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(l) < uint32(S) {
		goto k
	}
	w = -1
	if S != l&32766 {
		i = w
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(x) < uint32(R) {
		goto l
	}
	if R != x&65472 {
		i = w
		goto b
	}
	U = h
	V = x << 16 & 4128768
m:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	i = V | aq
b:
	d = i >> 1
a:
	y = d
f:
	return y
g:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+int32(uint32(l1)>>5)&134217726))))
	k = Y + l1&63
	goto c
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z <= l1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if ab != 0 {
		goto o
	}
	z = 2040
p:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(j+l1>>14<<1+z))))
	A = int32(*(*int16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>8)&62+ac<<1))))
	B = A & 65535
	n = int32(uint32(l1) >> 4)
	C = n & 31
	if 0 <= A {
		goto q
	}
	o = 1
	E = 2
	F = j + B&32767<<(uint(o)%32) + n&24<<(uint(o)%32) + int32(uint32(C)>>(uint(E)%32))&6
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	G = n & 7 << (uint(o) % 32)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(F+G)+2)))
	H = ae<<(uint(G+E)%32)&196608 | af
r:
	k = H + l1&15
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = aa - 2
	goto c
o:
	z = 128
	goto p
q:
	D = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(j+C<<(uint(D)%32)+B<<(uint(D)%32)))))
	H = ad
	goto r
i:
	if b == 2 {
		goto s
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if J == b {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = ai + b&65534
	if uint32(b) <= uint32(J) {
		g = p
		goto d
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	g = p + aj&31<<1 + 2
	goto d
s:
	if 20 < uint32(l2-4449) {
		d = e
		goto a
	}
	y = (l1*21+l2)*28 - 2639516
	goto f
t:
	if 26 < uint32(l2-4520) {
		d = e
		goto a
	}
	y = l1 + l2 - 4519
	goto f
j:
	r = l2 << 1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(s) < uint32(r) {
		goto u
	}
	u = s
	v = g
v:
	if r != u&32766 {
		i = -1
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if u&1 == 0 {
		i = Q
		goto b
	}
	U = v
	V = Q << 16
	goto m
u:
	K = s
	L = g
w:
	N = 1
	O = L + K&N<<(uint(N)%32)
	P = O + 4
	t = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if uint32(t) < uint32(r) {
		K = t
		L = P
		goto w
	}
	u = t
	v = P
	goto v
k:
	T = 1
	h = h + l&T<<(uint(T)%32) + 4
	goto e
l:
	if base.I32_extend16_s(l) < 0 {
		i = w
		goto b
	}
	h = h + 6
	goto e
}
func Fn25905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, C, ak, al, am, an, ao, r, ap, D, j, E, aq, s int32
	var k, t, F, G, H, e, ar, I, l, as, u, v, J, K, w, L int32
	var x, N, O, P, Q, R, f, S, at, au, av, T, aw, y, z, ax int32
	var A, c, U, g, B, V, ay, az, aA, h, W, aB, X, Y, aC, n int32
	var Z, d, aD, aE, aF, aG, aH, aa, ab, aI, aJ, o, ac, aK, aL, aM int32
	var aN, aO, ad, aP, aQ, aR, i, aS, ae, aT, p, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, af, ag, a2, q, ah, a3, a4, a5, a6 int32
	var a7, a8, a9 int64
	_ = aN
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	C = Fn26443(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	if l3 != 0 {
		h = l3
		goto e
	}
	r = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < r {
		goto j
	}
	j = D >> 5
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if E&1 != 0 {
		f = 255
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(E)
	if s < 0 {
		goto l
	}
	k = s >> 5
m:
	if r < k {
		goto n
	}
	t = k
o:
	F = k - t
	if j < F {
		goto p
	}
	G = F
q:
	H = 0
	if H <= j {
		goto r
	}
	e = H
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 24041406
	l = Fn26959(m, 24041406)
	a = m.M
	as = base.B2i32(e < l)
	u = base.B2i32(l < e) - as
	if e < l {
		goto t
	}
	v = l
u:
	if v <= 0 {
		f = u
		goto c
	}
	if s&2 != 0 {
		goto v
	}
	J = ar
w:
	K = t<<1 + J
	if K == I {
		f = u
		goto c
	}
	w = K
	L = v + 1
	x = I
x:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if N == O {
		goto y
	}
	f = int32(uint32(N-O)>>15) | 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24041406
	if base.I32_extend8_s(f) == 0 {
		goto z
	}
	T = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < T {
		goto A
	}
	z = y >> 5
B:
	if uint32(z) <= uint32(T) {
		g = 65535
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto C
	}
	A = ax
D:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(A+0))))
	if c&63488 != 55296 {
		g = c
		goto d
	}
	if c&1024 == 0 {
		goto E
	}
	g = c
d:
	B = g
F:
	V = Fn25472(m, 152)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if V == 0 {
		goto f
	}
	az = Fn26596(m, V, B, B)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = az
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	W = Fn25472(m, 120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if W != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 0 < aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	o = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if o == 0 {
		goto g
	}
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+40)) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(ac)
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(o))) = a8
g:
	aK = Fn26607(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn24939(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
i:
	if l3 != 0 {
		goto I
	}
J:
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	goto b
I:
	al = Fn26607(m, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn24939(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	aN = Fn26720(m, d+24, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)+116))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	Fn27071(m, aP, d, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = Fn25472(m, 8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = Fn25472(m, 64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ae != 0 {
		goto L
	}
h:
	Fn25474(m, i)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26607(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn24939(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < a2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 7
	q = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if q == 0 {
		goto b
	}
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+40)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(ah)
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(q))) = a9
	goto b
G:
	d = Fn25892(m, W, 1, b+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aE <= 0 {
		goto K
	}
	aF = Fn25893(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn24939(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto H
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < aC {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 7
	n = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if n == 0 {
		goto b
	}
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+40)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(Z)
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(n))) = a7
	goto b
j:
	j = ap
	goto k
l:
	k = aq
	goto m
n:
	t = r
	goto o
p:
	G = j
	goto q
r:
	e = G
	goto s
t:
	v = e
	goto u
v:
	J = l1 + 6
	goto w
y:
	P = 2
	Q = 1
	R = L - Q
	if Q < R {
		w = w + P
		L = R
		x = x + P
		goto x
	}
	f = u
	goto c
z:
	S = Fn25472(m, 152)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	au = Fn26596(m, S, 0, 1114111)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = au
	goto e
A:
	z = aw
	goto B
C:
	A = l1 + 6
	goto D
E:
	if 1 == z {
		g = c
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if U&64512 != 56320 {
		g = c
		goto d
	}
	B = c<<10 + U - 56613888
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	Fn26445(m, a3, p, i, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
L:
	p = Fn26707(m, ae, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if i != 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32))(m, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn27246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, G, d, p, q, H, I, r, J, s, K int32
	var L, t, N, u, f, O, v, g, e, P, Q, R, S, T, U, V int32
	var W, X, w, x, h, i, Y, Z, y, aa, j, k, l, n, ab, ac int32
	var ad, ae, af, c, ag, ah, ai, z, aj, ak, A, al, am, an, o int32
	_, _, _, _, _ = R, W, Y, Z, am
	B = m.G0
	b = B - 1424
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	if C != 0 {
		goto j
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+141)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+476)))
	if E != 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+477)))
	if F != 0 {
		goto c
	}
	G = m.G0
	d = G - 256
	m.G0 = d
	p = 128
	base.MemoryFill(m, d+p, int32(0), p)
	q = d + 129
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = H | 16
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	r = Fn12093(m, 0, d+128, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r
	s = -1
	if r != 0 {
		f = s
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if int32(uint32(K)>>4)&1 != 0 {
		goto k
	}
	u = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(u)
	f = 0
d:
	m.G0 = d + 256
	if 0 <= f {
		goto c
	}
	o = -1
e:
	m.G0 = b + 1424
	return o
j:
	o = l2
	goto e
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	v = 0
	g = Fn12025(m, O, l1, l2, v)
	a = m.M
	if v <= g {
		l = g
		n = 0
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	switch e - 6 {
	case 0, 21:
		l = g
		n = e
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto g
	case 9:
		goto m
	default:
	}
	if e != 64 {
		goto g
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+141)) = uint8(P)
m:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(Q)
	R = Fn27381(m, b+400, 1024, 9217363, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	w = b + 400
	x = 9356698
	h = 1024
	i = Fn27316(m, w, h)
	a = m.M
	if i == h {
		goto o
	}
	Z = Fn28021(m, w+i, x, h-i)
	a = m.M
p:
	y = b + 400
	aa = Fn28022(m, y)
	a = m.M
	j = aa + 1
	k = Fn28044(m, j)
	a = m.M
	if k == 0 {
		goto h
	}
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, k, y, j)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = k
	l = l2
	n = e
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+476)))
	if ab != 0 {
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+477)))
	if ac != 0 {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+141)))
	af = m.G0
	c = af - 272
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad != 0 {
		goto b
	}
	if ae == 0 {
		goto b
	}
	ah = Fn12094(m, c+140)
	a = m.M
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+141))))
	if int32(uint32(ai)>>4)&1 == 0 {
		goto b
	}
	base.MemoryFill(m, c+12, int32(0), int32(128))
	z = c + 13
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ak = aj | 16
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ak)
	A = Fn12095(m, c+12, -1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if A < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+268))) = A
b:
	am = Fn12093(m, 2, b+12, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = ag
	m.G0 = c + 272
i:
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	o = l
	goto e
a:
	return 0
k:
	L = Fn12094(m, d)
	a = m.M
	if L != 0 {
		f = s
		goto d
	}
	t = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	u = base.B2i32(int32(uint32(N)>>4)&t != 0)
	goto l
g:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(T)
	U = Fn27384(m, e, b+144, 256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	W = Fn27381(m, b+400, 1024, 8572090, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	Y = Fn28022(m, x)
	a = m.M
	goto p
	goto b
}
func Fn27408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, i, j, c, f, d, s, g, e, k, h, t, u, l int32
	var v, w, n, x, o, p, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	q = m.G0
	b = q - 176
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 4
	P = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = b
	f = j
	d = i
	for {
		if d&3 != 0 {
			n = f
		} else {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2))+uint32(_consts[364]))))
			g = 24
			e = base.I32_rotl(f, g)
			k = 8
			h = 255
			t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(k)%32))&h)+uint32(_consts[365]))))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(e&h)+uint32(_consts[365]))))
			l = 16
			v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(l)%32))&h)+uint32(_consts[365]))))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(g)%32)))+uint32(_consts[365]))))
			n = s ^ (t<<(uint(k)%32) | u | v<<(uint(l)%32) | w<<(uint(g)%32))
		}
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		o = n ^ x
		*(*int32)(unsafe.Add(a, uint32(c+16))) = o
		p = d + 1
		if p != 44 {
			c = c + 4
			f = o
			d = p
			continue
		}
		break
		break
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	Q = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = W
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0 - -64))) = A
	X = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0+68))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0+76))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0+84))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0+100))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0+116))) = ad
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0+160))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = O
	m.G0 = b + 176
	return
}
func Fn27558(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var c, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aT, t, ae int64
	var cp, b, af, ag, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var u, ah, ai, v, aj, ak, a6, w, a7, a8, a9, ba, x, bb, bc, bd int32
	var be, d, y, e, al, f, bf, z, am, bg, g, an, A, B, C, ao int32
	var D, ap, bh, aq, bi, ar, E, F, as, bj, bk, at, G, H, au, bl int32
	var av, I, J, aw, bm, bn, p, bo, ax, bp, cq, bq, cr, cs, ay, ct int32
	var cu, cv, br, cw, bs, cx, l, bt, cy, bu, cz, bv, cA, bw, cB, bx int32
	var cC, by, cD, cE, bz, bA, bB, az, aA, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, K, aB, aC, L, aD, aE, bP, N, bQ, bR int32
	var bS, bT, O, bU, bV, bW, bX, h, P, i, aF, j, bY, Q, aG, bZ int32
	var k, aH, R, S, T, aI, U, aJ, b0, aK, b1, aL, V, W, aM, b2 int32
	var b3, aN, X, Y, aO, b4, aP, Z, aa, aQ, b5, b6, b7, q, b8, b9 int32
	var cF, ca, cG, cH, aR, cI, cJ, cK, aS, ab, cL, cM, cN, cO, r, n int32
	var cP, ac, cQ, cR, cS, cb, cT, s, o, cU, ad, cV, cW, cX, cc int32
	c = l4
	cp = m.G0
	b = cp - 112
	m.G0 = b
	if l2 != 0 {
		goto b
	}
c:
	m.G0 = b + 112
	return 0
b:
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(c)
	ci = int64(uint64(c) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(ci)
	cj = int64(uint64(c) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(cj)
	ck = int64(uint64(c) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(ck)
	cl = int64(uint64(c) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(cl)
	cm = int64(uint64(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(cm)
	cn = int64(uint64(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(cn)
	co = int64(uint64(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(co)
	if 64 <= uint64(l2) {
		goto d
	}
	az = l0
	aA = l1
	ae = l2
e:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+100)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+104)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+108)))
	bL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	K = 2036477234
	aB = bO
	aC = bL
	L = 1634760805
	aD = bD
	aE = bH
	bP = bI
	N = 1797285236
	bQ = bE
	bR = bF
	bS = bG
	bT = bJ
	O = 857760878
	bU = bN
	bV = bK
	bW = bM
	bX = bC
f:
	h = 7
	P = base.I32_rotl(aB+L, h) ^ bS
	i = 9
	aF = base.I32_rotl(P+L, i) ^ bT
	j = 13
	bY = base.I32_rotl(aF+P, j) ^ aB
	Q = bR ^ base.I32_rotl(aC+N, h)
	aG = base.I32_rotl(Q+N, i) ^ bP
	bZ = base.I32_rotl(aG+Q, j) ^ aC
	k = 18
	aH = base.I32_rotl(bZ+aG, k) ^ N
	R = base.I32_rotl(K+aE, h) ^ bW
	S = bY ^ base.I32_rotl(aH+R, h)
	T = base.I32_rotl(aD+O, h) ^ bV
	aI = base.I32_rotl(T+O, i) ^ bU
	U = base.I32_rotl(S+aH, i) ^ aI
	aJ = base.I32_rotl(U+S, j) ^ R
	b0 = base.I32_rotl(aJ+U, k) ^ aH
	aK = base.I32_rotl(K+R, i) ^ bQ
	b1 = base.I32_rotl(R+aK, j) ^ aE
	aL = base.I32_rotl(b1+aK, k) ^ K
	V = base.I32_rotl(aL+T, h) ^ bZ
	W = base.I32_rotl(V+aL, i) ^ aF
	aM = base.I32_rotl(W+V, j) ^ T
	b2 = base.I32_rotl(aM+W, k) ^ aL
	b3 = base.I32_rotl(T+aI, j) ^ aD
	aN = base.I32_rotl(aI+b3, k) ^ O
	X = base.I32_rotl(aN+P, h) ^ b1
	Y = aG ^ base.I32_rotl(X+aN, i)
	aO = base.I32_rotl(Y+X, j) ^ P
	b4 = base.I32_rotl(aO+Y, k) ^ aN
	aP = base.I32_rotl(aF+bY, k) ^ L
	Z = base.I32_rotl(aP+Q, h) ^ b3
	aa = base.I32_rotl(Z+aP, i) ^ aK
	aQ = base.I32_rotl(aa+Z, j) ^ Q
	b5 = base.I32_rotl(aQ+aa, k) ^ aP
	b6 = bX + 2
	if uint32(b6) < 20 {
		K = b2
		aB = S
		aC = V
		L = b5
		aD = Z
		aE = X
		bP = Y
		N = b0
		bQ = aa
		bR = aQ
		bS = aO
		bT = W
		O = b4
		bU = U
		bV = aM
		bW = aJ
		bX = b6
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b0 + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b+88))) = aJ + bM
	*(*int32)(unsafe.Add(a, uint32(b+84))) = U + bN
	*(*int32)(unsafe.Add(a, uint32(b+80))) = S + bO
	*(*int32)(unsafe.Add(a, uint32(b+76))) = V + bL
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b2 + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b+68))) = aM + bK
	*(*int32)(unsafe.Add(a, uint32(b+64))) = W + bJ
	*(*int32)(unsafe.Add(a, uint32(b+60))) = Y + bI
	*(*int32)(unsafe.Add(a, uint32(b+56))) = X + bH
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b4 + 857760878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO + bG
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aQ + bF
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aa + bE
	*(*int32)(unsafe.Add(a, uint32(b+36))) = Z + bD
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b5 + 1634760805
	if ae != 1 {
		goto g
	}
	ab = bC
h:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ab))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aA+ab))))
	cN = cL ^ cM
	*(*uint8)(unsafe.Add(a, uint32(az+ab))) = uint8(cN)
a:
	cO = m.G0
	r = cO - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 32
	n = 0
i:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(cP+n))) = uint8(ac)
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cQ+n+1))) = uint8(ac)
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cR+n+2))) = uint8(ac)
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cS+n+3))) = uint8(ac)
	cb = n + 4
	if 64 != cb {
		n = cb
		goto i
	}
	cT = m.G0
	s = cT - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	o = 0
j:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(cU+o))) = uint8(ad)
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cV+o+1))) = uint8(ad)
	cW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cW+o+2))) = uint8(ad)
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cX+o+3))) = uint8(ad)
	cc = o + 4
	if 32 != cc {
		o = cc
		goto j
	}
	goto c
d:
	af = l0
	ag = l1
	aT = l2
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	u = 2036477234
	ah = a5
	ai = a2
	v = 1634760805
	aj = aU
	ak = aY
	a6 = aZ
	w = 1797285236
	a7 = aV
	a8 = aW
	a9 = aX
	ba = a0
	x = 857760878
	bb = a4
	bc = a1
	bd = a3
	be = 0
l:
	d = 7
	y = base.I32_rotl(ah+v, d) ^ a9
	e = 9
	al = base.I32_rotl(y+v, e) ^ ba
	f = 13
	bf = base.I32_rotl(al+y, f) ^ ah
	z = a8 ^ base.I32_rotl(ai+w, d)
	am = base.I32_rotl(z+w, e) ^ a6
	bg = base.I32_rotl(am+z, f) ^ ai
	g = 18
	an = base.I32_rotl(bg+am, g) ^ w
	A = base.I32_rotl(u+ak, d) ^ bd
	B = bf ^ base.I32_rotl(an+A, d)
	C = base.I32_rotl(aj+x, d) ^ bc
	ao = base.I32_rotl(C+x, e) ^ bb
	D = base.I32_rotl(B+an, e) ^ ao
	ap = base.I32_rotl(D+B, f) ^ A
	bh = base.I32_rotl(ap+D, g) ^ an
	aq = base.I32_rotl(u+A, e) ^ a7
	bi = base.I32_rotl(A+aq, f) ^ ak
	ar = base.I32_rotl(bi+aq, g) ^ u
	E = base.I32_rotl(ar+C, d) ^ bg
	F = base.I32_rotl(E+ar, e) ^ al
	as = base.I32_rotl(F+E, f) ^ C
	bj = base.I32_rotl(as+F, g) ^ ar
	bk = base.I32_rotl(C+ao, f) ^ aj
	at = base.I32_rotl(ao+bk, g) ^ x
	G = base.I32_rotl(at+y, d) ^ bi
	H = am ^ base.I32_rotl(G+at, e)
	au = base.I32_rotl(H+G, f) ^ y
	bl = base.I32_rotl(au+H, g) ^ at
	av = base.I32_rotl(al+bf, g) ^ v
	I = base.I32_rotl(av+z, d) ^ bk
	J = base.I32_rotl(I+av, e) ^ aq
	aw = base.I32_rotl(J+I, f) ^ z
	bm = base.I32_rotl(aw+J, g) ^ av
	bn = be + 2
	if uint32(bn) < 20 {
		u = bj
		ah = B
		ai = E
		v = bm
		aj = I
		ak = G
		a6 = H
		w = bh
		a7 = J
		a8 = aw
		a9 = au
		ba = F
		x = bl
		bb = D
		bc = as
		bd = ap
		be = bn
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bh + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b+88))) = ap + a3
	*(*int32)(unsafe.Add(a, uint32(b+84))) = D + a4
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B + a5
	*(*int32)(unsafe.Add(a, uint32(b+76))) = E + a2
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bj + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b+68))) = as + a1
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F + a0
	*(*int32)(unsafe.Add(a, uint32(b+60))) = H + aZ
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G + aY
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bl + 857760878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au + aX
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aw + aW
	*(*int32)(unsafe.Add(a, uint32(b+40))) = J + aV
	*(*int32)(unsafe.Add(a, uint32(b+36))) = I + aU
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bm + 1634760805
	p = -64
m:
	bo = af + p
	ax = -64
	bp = b + 32 + p
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bp-ax))))
	bq = ag + p
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bq-ax))))
	cs = cq ^ cr
	*(*uint8)(unsafe.Add(a, uint32(bo-ax))) = uint8(cs)
	ay = 65
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ay))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bq+ay))))
	cv = ct ^ cu
	*(*uint8)(unsafe.Add(a, uint32(bo+ay))) = uint8(cv)
	br = p + 2
	if br != 0 {
		p = br
		goto m
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	bs = cw + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bs)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	l = 8
	bt = cx + int32(uint32(bs)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bt)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	bu = cy + int32(uint32(bt)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bu)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	bv = cz + int32(uint32(bu)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(bv)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	bw = cA + int32(uint32(bv)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(bw)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	bx = cB + int32(uint32(bw)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(bx)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	by = cC + int32(uint32(bx)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(by)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	cE = cD + int32(uint32(by)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(cE)
	bz = -64
	bA = ag - bz
	bB = af - bz
	t = aT + -64
	if 63 < uint64(t) {
		af = bB
		ag = bA
		aT = t
		goto k
	}
	if t == 0 {
		goto a
	}
	az = bB
	aA = bA
	ae = t
	goto e
g:
	b7 = base.I32_wrap_i64(ae)
	q = 0
n:
	b8 = az + q
	b9 = b + 32 + q
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = aA + q
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cH = cF ^ cG
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(cH)
	aR = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b9+aR))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca+aR))))
	cK = cI ^ cJ
	*(*uint8)(unsafe.Add(a, uint32(b8+aR))) = uint8(cK)
	aS = q + 2
	if b7&62 != aS {
		q = aS
		goto n
	}
	if b7&1 == 0 {
		goto a
	}
	ab = aS
	goto h
}
func Fn27881(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var s, j, e, k, b, l, n, c, f, h, o, t, p, q, r, i int32
	var g, u, v, w, a int32
	if l0 == 14 {
		goto e
	}
	e = l0 >> 16
	k = 65535
	b = l0 & k
	if b != k {
		goto c
	}
	if 5 < e {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(l1+e<<2)))
	if l != 0 {
		goto f
	}
	n = 9130494
g:
	return n
e:
	s = *(*int32)(unsafe.Add(d, uint32(l1)))
	if s != 0 {
		goto h
	}
	j = 9090212
i:
	return j
h:
	j = 9165880
	goto i
c:
	c = 9357320
	switch e - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		a = c
	case 3:
		goto l
	case 4:
		goto m
	}
a:
	return a
f:
	n = l + 8
	goto g
d:
	u = int32(*(*uint8)(unsafe.Add(d, uint32(g))))
	if u == 0 {
		a = g
		goto a
	}
	v = *(*int32)(unsafe.Add(d, uint32(l1+e<<2)))
	w = Fn27883(m, g, v)
	d = m.M
	a = w
	goto a
b:
	if b != 0 {
		goto n
	}
	i = f
o:
	if e == 1 {
		a = i
		goto a
	}
	g = i
	goto d
m:
	if 3 < uint32(b) {
		a = c
		goto a
	}
	f = 24601536
	goto b
l:
	if b == 0 {
		g = c
		goto d
	}
	a = c
	goto a
k:
	if 49 < uint32(b) {
		a = c
		goto a
	}
	f = 24601216
	goto b
j:
	if 1 < uint32(b) {
		a = c
		goto a
	}
	f = 24601204
	goto b
n:
	h = f
	o = b
p:
	t = Fn28022(m, h)
	d = m.M
	p = 1
	q = t + h + p
	r = o - p
	if r != 0 {
		h = q
		o = r
		goto p
	}
	i = q
	goto o
}
