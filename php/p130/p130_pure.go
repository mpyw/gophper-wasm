//go:build !arm64 && !amd64

package p130

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p129"
	"unsafe"
)

func Fn941(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9560(m, u, 8712409, b+16)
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
	y = Fn11253(m)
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
	G = Fn11845(m, 0, 8733303, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9576(m, l1, 8793099, 4, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9572(m, l1, 8734389, 5, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9572(m, l1, 8415260, 3, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9572(m, l1, 8621258, 4, O)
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
	Fn9572(m, l1, 8424651, 3, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = f << 2
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	Fn9577(m, l1, 8822328, 13, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	i = X
f:
	Fn9577(m, l1, 8822334, 7, i)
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
	Fn9577(m, l1, 8734251, 11, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<2)))
	Fn9577(m, l1, 8822924, 9, as)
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
	Fn9533(m, 2, 9121155, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	Fn9573(m, l1, 8424651, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 9355702
	Fn9577(m, l1, 8822328, 13, h)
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
	j = 9355702
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < k {
		goto i
	}
	o = j
j:
	Fn9577(m, l1, 8734251, 11, o)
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
	Fn9577(m, l1, 8822924, 9, s)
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
	n = 9901872
n:
	af = *(*int32)(unsafe.Add(a, uint32(ac<<(uint(l)%32)+n)))
	o = af
	goto j
m:
	n = 9901808
	goto n
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = 2
	ai = base.I32_rem_u_s(p-1, int32(19))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<(uint(q)%32))+uint32(_consts[5])))
	if aj == 13 {
		goto o
	}
	r = 9901872
p:
	ak = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(q)%32)+r)))
	s = ak
	goto l
o:
	r = 9901808
	goto p
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	af = Fn9560(m, ae, 8719142, b+16)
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
	ak = Fn27713(m, 0, W, h+8)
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
	Fn9533(m, 1, 9236748, 0)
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
	Fn27785(m, g+32, g+36, u, g+40)
	a = m.M
	aB = int64(*(*int32)(unsafe.Add(a, uint32(g)+36)))
	al = Fn27782(m, X+aB, g)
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
	Fn9533(m, 1, 8957879, b)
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
	aC = Fn27787(m, e)
	a = m.M
	Q = f + -16
	R = f + -12
	S = f + -8
	Fn27785(m, Q, R, f+-52, S)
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
	Fn27785(m, Q, R, f+-52, S)
	a = m.M
	aD = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	ay = Fn27782(m, aa+aD, f+-48)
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
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	y = 9908232
s:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	Fn1201(m, 8, ak)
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
	u = 9908232
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	Fn1201(m, 3, ae)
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
	w = 9908232
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	Fn1201(m, 4, ah)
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
	C = 9908232
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	Fn1201(m, 3, aq)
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
	Fn1200(m, 3, 8465006, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 0
K:
	Fn1200(m, 3, 8464900, 1)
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
	Fn1200(m, 3, 8464793, 1)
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
	Fn1200(m, 3, 8464793, 1)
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
	Fn1200(m, 3, 8464846, 1)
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
	Fn1200(m, 3, 8810280, 1)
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
	Fn1200(m, 3, d, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = 0
	goto d
k:
	d = 8465006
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
		d = 8464846
		goto c
	}
	if l3 == 0 {
		e = h
		goto d
	}
	ab = 8464793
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
	d = 8464846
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
func Fn1668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, w, S, x, y, q, z, A, b, r, l, c, s, d, n int32
	var B, C, T, U, V, W, D, e, X, Y, Z, E, aa, F, f, ab int32
	var ac, ad, G, H, ae, I, af, J, K, g, ag, ah, ai, L, t, aj int32
	var ak, h, i, N, al, am, u, an, ao, ap, o, v, aq, ar, j, as int32
	var at, au, av, O, aw, p, ax, ay, k, az, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1132
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Q {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return 0
c:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = k
	return P
a:
	h = l1
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch ax - 1 {
	case 0, 2:
		h = i
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	return i
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = Fn1660(m, l0, l1, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	if aj != 0 {
		k = t
		goto c
	}
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = ae
m:
	af = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if G == af {
		goto n
	}
	J = 24
o:
	K = *(*int32)(unsafe.Add(a, uint32(J+G)))
	if K == 0 {
		goto a
	}
	g = K
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag == 1 {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if L != 0 {
		g = L
		goto p
	}
	goto a
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
s:
	f = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if f == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ab != 1 {
		F = f
		goto s
	}
	ac = Fn1660(m, l0, l1, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto a
	}
	k = f
	goto c
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if D == 0 {
		goto a
	}
	e = D
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X == 1 {
		goto u
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E != 0 {
		e = E
		goto t
	}
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = S
x:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	q = R
y:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != 0 {
		goto z
	}
	A = 0
A:
	r = z
	c = q
	d = A
	b = r
	l = c
	s = d
d:
	if s == 0 {
		goto B
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T != 1 {
		goto C
	}
	U = Fn1660(m, l0, l1, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		q = b
		goto y
	}
	k = b
	goto c
w:
	x = w
	goto x
z:
	A = 1
	goto A
D:
	r = B
	c = n
	d = 1
	b = r
	l = c
	s = d
	goto d
B:
	if l == y {
		goto a
	}
	n = l
E:
	B = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if B != 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C != y {
		n = C
		goto E
	}
	goto a
C:
	c = b
	d = 0
	l = c
	s = d
	goto d
b:
	return 0
u:
	Y = Fn1660(m, l0, l1, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		k = e
		goto c
	}
	goto v
l:
	I = H
	goto m
n:
	J = 12
	goto o
q:
	ah = Fn1660(m, l0, l1, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		k = g
		goto c
	}
	goto r
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(N)+48))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if am == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if v != 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn2963(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = j
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	au = *(*int32)(unsafe.Add(a, uint32(N)+48))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	O = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	p = j
H:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	return p
F:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = ao
		ap = *(*int32)(unsafe.Add(a, uint32(u)))
		return ap
	}
	return 0
G:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	p = v
	goto H
}
func Fn1864(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn9525(m, 3, 1, aa+16, 0, h)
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
	Fn9524(m, B, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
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
	ae = Fn9548(m, p, b+76, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	I = 0
	Fn9525(m, 9, 2, I, I, p)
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
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn9525(m, 9, 1, 0, 18, h)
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
	aj = Fn9548(m, q, b+72, 3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	J = 0
	Fn9525(m, 9, 3, J, J, q)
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
	ao = Fn9548(m, r, b+68, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto g
	}
	K = 0
	Fn9525(m, 9, 4, K, K, r)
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
	at = Fn9548(m, s, b - -64, 5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto h
	}
	L = 0
	Fn9525(m, 9, 5, L, L, s)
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
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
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
	Fn9533(m, 2, 9236711, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9533(m, 5, 9236711, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = w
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
func Fn1911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, w, K, e, L, f, c, N, O, g, P, x, Q, j int32
	var k, y, z, A, h, B, i, C, R, l, S, T, U, n, V, W int32
	var X, Y, D, Z, o, aa, ab, ac, ad, E, ae, p, af, ag, ah, ai int32
	var F, aj, q, ak, r, al, s, am, an, t, ao, G, d, u, ap, aq int32
	var ar, as, at, H, v int32
	I = m.G0
	b = I - 48
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 4 {
		goto k
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto l
	}
	l = c
m:
	if l == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, T+16, 0, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
k:
	w = 4
	Fn9524(m, w, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
d:
	n = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 4 {
		goto o
	}
	X = Fn9548(m, n, b+44, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	D = 0
	Fn9525(m, 9, 2, D, D, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if g == c {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	A = g
q:
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == c)
	if h == c {
		i = B
		goto e
	}
	if h != 0 {
		A = h
		goto q
	}
	i = B
e:
	C = i
r:
	if C != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	l = R
	goto m
p:
	x = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if x == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+288))
	j = Q
	k = x - 1
t:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = base.B2i32(y == c)
	if y == c {
		i = z
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto t
	}
	i = z
	goto e
s:
	C = 0
	goto r
n:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	o = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto u
	}
	ac = Fn9548(m, o, b+40, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	E = 0
	Fn9525(m, 9, 3, E, E, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	goto f
g:
	p = l0 + 96
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if af == 4 {
		goto v
	}
	ah = Fn9548(m, p, b+36, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
	F = 0
	Fn9525(m, 9, 4, F, F, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 256 <= uint32(q) {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 256 <= uint32(r) {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 256 <= uint32(s) {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(an-8)))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	if ao == 0 {
		goto z
	}
	v = r<<8 + q<<16 + s
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
v:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 2, 9236711, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
z:
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 0 < G {
		goto A
	}
j:
	v = -1
	goto i
A:
	d = t + 6200
	u = 0
B:
	ap = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	if aq != q {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	if ar != r {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	if as != s {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at == 0 {
		v = u
		goto i
	}
c:
	H = u + 1
	if G != H {
		d = d + 4
		u = H
		goto B
	}
	goto j
	goto j
}
func Fn1997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, d, H, I, c, o, J, e, p, f, K, L, N, O, P int32
	var Q, q, r, R, s, g, t, u, v, w, x, S, T, y, z, U int32
	var h, A, V, W, B, X, i, C, j, Y, Z, aa, ab, ac, ad, D int32
	var k, ae, l, E, F, n, af, ag, ah, ai, aj, ak int32
	_, _, _ = P, ac, aj
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if b == -1000 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = G + b
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10]))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11])))
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[12])))
	if 0 < b {
		goto d
	}
	c = l0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11]))) = c
	if 8 <= d {
		goto f
	}
	v = c
	w = d
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[13])))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S <= T {
		goto h
	}
	if x == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[13]))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = y
	z = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(z<<(uint(y)%32)) ^ int64(z))
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[16])))
	if l0 != V {
		goto b
	}
	if w <= 0 {
		goto k
	}
	B = l1 + 30104
	X = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	i = X
	C = v
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(C)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	if 254 <= j {
		goto m
	}
	k = j
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11])))
	l = 8
	E = int32(uint32(ae) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10]))) = F - l
	if l < F {
		i = k
		C = E
		goto l
	}
	n = k
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10]))) = -1000
	if n <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	Fn2043(m, n&255, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	aj = Fn2052(m, l1+30104, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = 0
b:
	return
d:
	c = int32(int64(H&I) | int64(l0<<(uint(b)%32)))
	goto e
f:
	o = l1 + 30104
	J = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	e = J
	p = c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	if 254 <= f {
		goto q
	}
	r = f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11])))
	s = 8
	g = int32(uint32(R) >> (uint(s) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11]))) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	u = t - s
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10]))) = u
	if 15 < t {
		e = r
		p = g
		goto p
	}
	v = g
	w = u
	goto g
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	Fn2043(m, f&255, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	P = Fn2052(m, o, N, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		q = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = q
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
	W = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	n = W
	goto o
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	Fn2043(m, j&255, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	ac = Fn2052(m, B, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17]))) = D
	k = D
	goto n
}
func Fn2323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, b, o, aI, aJ, aK, J, aL, K, aM, aN, d, e, aO, aP, aQ int32
	var L, aR, N, aS, O, P, p, aT, aU, Q, y, f, g, z, R, aV int32
	var aW, aX, S, aY, T, aZ, U, V, q, a0, a1, W, A, h, i, B int32
	var X, a2, a3, a4, Y, a5, Z, a6, aa, ab, r, a7, a8, ac, C, s int32
	var j, D, ad, a9, ba, bb, ae, bc, af, bd, ag, ah, t, be, bf, ai int32
	var E, k, l, u, aj, bg, bh, bi, ak, bj, al, bk, am, an, v, bl int32
	var bm, ao, F, n, bn, bo, bp, bq, ap, br, bs, aq, ar, bt, bu, bv int32
	var bw, c, bx, as, by, bz, bA, bB, at, bC, bD, au, av, w, aw, bE int32
	var ax, ay, az, bF, bG, G, bH, bI, bJ, aA, bK, bL, aB, bM, bN, H int32
	var aC, aD, x, bO, bP, bQ, aE, bR, I, aF, bS, aG, bT, bU, bV, bW int32
	_, _, _, _, _, _ = aM, br, bt, by, bC, bM
	aH = m.G0
	b = aH - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	aJ = Fn9560(m, aI, 8744695, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto b
	}
	J = o - 12
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if aL != 0 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aO&4 != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(aS|e)<<2)))
	if O == -1 {
		y = e
		goto d
	}
	P = O
u:
	p = P + N
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != e {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aU != 0 {
		goto i
	}
	f = p
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = 1
	R = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aV&4 != 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+(aZ|z)<<2)))
	if U == -1 {
		A = R
		goto e
	}
	V = U
w:
	q = V + T
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a0 != z {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a1 != 0 {
		goto k
	}
	h = q
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = 2
	X = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a2&4 != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+(a6|B)<<2)))
	if aa == -1 {
		C = X
		goto f
	}
	ab = aa
y:
	r = ab + Z
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a7 != B {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a8 != 0 {
		goto m
	}
	s = r
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = 3
	ad = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a9&4 != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(bd|D)<<2)))
	if ag == -1 {
		E = ad
		goto g
	}
	ah = ag
A:
	t = ah + af
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if be != D {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bf != 0 {
		goto o
	}
	k = t
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = 4
	aj = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bg&u != 0 {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+(bk|u)<<2)))
	if am == -1 {
		F = aj
		goto h
	}
	an = am
C:
	v = an + al
	bl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bl != u {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bm != 0 {
		goto q
	}
	n = v
r:
	if f == 0 {
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bn != 6 {
		goto c
	}
	if k == 0 {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bo != 4 {
		goto c
	}
	if h == 0 {
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bp != 4 {
		goto c
	}
	if s == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bq == 7 {
		goto D
	}
c:
	ap = 0
	br = Fn9980(m, ap, 8996650, ap)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
s:
	K = 0
	aM = Fn9980(m, K, 8491997, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
d:
	f = y
	goto j
t:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) < uint32(aP) {
		goto E
	}
F:
	f = 0
	goto j
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = aQ + 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if aR != 0 {
		y = L
		goto d
	}
	goto F
G:
	y = e
	goto d
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q != -1 {
		P = Q
		goto u
	}
	goto G
e:
	h = A
	goto l
v:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(z) < uint32(aW) {
		goto H
	}
I:
	h = 0
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = aX + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aY != 0 {
		A = S
		goto e
	}
	goto I
J:
	A = R
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W != -1 {
		V = W
		goto w
	}
	goto J
f:
	s = C
	goto n
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(B) < uint32(a3) {
		goto K
	}
L:
	s = 0
	goto n
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = a4 + 32
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if a5 != 0 {
		C = Y
		goto f
	}
	goto L
M:
	C = X
	goto f
m:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ac != -1 {
		ab = ac
		goto y
	}
	goto M
g:
	k = E
	goto p
z:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(D) < uint32(ba) {
		goto N
	}
O:
	k = 0
	goto p
N:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = bb + 48
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if bc != 0 {
		E = ae
		goto g
	}
	goto O
P:
	E = ad
	goto g
o:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ai != -1 {
		ah = ai
		goto A
	}
	goto P
h:
	n = F
	goto r
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(u) < uint32(bh) {
		goto Q
	}
R:
	n = 0
	goto r
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = bi + 64
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if bj != 0 {
		F = ak
		goto h
	}
	goto R
S:
	F = aj
	goto h
q:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ao != -1 {
		an = ao
		goto C
	}
	goto S
D:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq&1 != 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Fn11251(m, 25536168, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if c == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bA == 0 {
		goto V
	}
	au = o - 16
	*(*int32)(unsafe.Add(a, uint32(au))) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if w != 0 {
		goto W
	}
	bF = Fn9493(m, 1, av)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = bF
X:
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(o-8))) = aq
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bH].(func(*base.Module, int32, int32))(m, G, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, au, bv, s)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aA != 0 {
		goto Y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9568(m, o, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
T:
	ar = 0
	bt = Fn9980(m, ar, 8894512, ar)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
U:
	as = 0
	by = Fn9980(m, as, 8696423, as)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
V:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	at = 0
	bC = Fn10001(m, at, at, 8894469, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
W:
	aw = Fn9493(m, 1, w+av)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = 1
	ay = w - aw&(w-ax)
	az = aw + ay
	*(*uint8)(unsafe.Add(a, uint32(az-ax))) = uint8(ay)
	G = az
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	aB = 0
	bM = Fn10001(m, aB, aB, 9242773, b+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = H - 16
	aD = H - 12
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	if x != 0 {
		goto Z
	}
aa:
	I = H - 4
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if aF == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	if aG != 0 {
		goto ab
	}
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn9438(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto b
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	if bP != 0 {
		goto ad
	}
	aE = x
ae:
	Fn9438(m, aE)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	goto aa
ad:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	aE = x - bQ
	goto ae
ab:
	base.MemoryFill(m, aF, int32(0), aG)
	goto ac
}
func Fn2341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, G, b, H, I, J, K, u, k, L, l, N, n, O, o, p int32
	var P, v, Q, w, x, q, R, S, y, T, z, U, V, W, d, r int32
	var X, c, e, Y, Z, aa, h, ab, ac, f, ad, A, B, C, D, ae int32
	var af, s, i, ag, E, j, ah, ai, F, aj, g int32
	t = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 59
	J = Fn9560(m, I, 9287355, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto i
	}
j:
	m.G0 = b + 80
	return
a:
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(P) < 64 {
		w = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	v = 2
	Fn8924(m, 0, v, 8518105, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = v
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto j
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if R == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	y = q
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	z = Fn2342(m, b+48, x+16, q, T, y, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2340(m, z, 20812000, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z != 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	r = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(d+X)+16)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == r {
		i = r
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(Y) <= uint32(e) {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != 1 {
		goto f
	}
	h = Fn9490(m, c, 1, e, 24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac & -513
	s = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	i = s
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		goto o
	}
	E = 262
p:
	g = E
	goto b
k:
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if n != 0 {
		goto u
	}
v:
	o = 9164328
h:
	p = o
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	w = p
	goto c
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L != 0 {
		p = k
		goto w
	}
	goto r
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N != 0 {
		o = l
		goto h
	}
	goto t
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		o = n
		goto h
	}
	goto v
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = S
	goto m
d:
	j = 2
	if d == 0 {
		g = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		g = j
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		g = j
		goto b
	}
	Fn9438(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = j
	goto b
n:
	i = c
	goto e
f:
	f = Fn9485(m, e&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(A) {
		goto x
	}
	B = A
y:
	C = B + 1
	if C != 0 {
		goto z
	}
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		s = f
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af - 1
	s = f
	goto g
x:
	B = e
	goto y
z:
	D = 16
	base.MemoryCopy(m, f+D, c+D, C)
	goto A
o:
	E = 6
	goto p
}
func Fn2837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, W, d, X, z, A, Y, s, Z, aa, B, C, ab, D, E, F int32
	var G, ac, t, p, ad, i, H, ae, I, J, K, q, af, e, c, ag int32
	var ah, L, ai, N, u, aj, v, ak, h, al, O, j, am, an, ao, ap int32
	var aq, f, n, ar, as, P, w, at, au, Q, av, aw, ax, ay, az, r int32
	var aA, aB, k, R, b, aC, aD, aE, aF, aG, aH, aI, aJ, S, g, aK int32
	var x, aL, aM, T, U, aN, aO, y, aP, aQ, o, aR, aS, aT, V int32
	var aU int64
	_, _ = ay, aA
	l = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	Fn2371(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto i
	}
	s = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	B = 1
	C = Fn9542(m, s, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 0 {
		t = C
		goto f
	}
	D = 9
	E = 4
	F = s
	G = B
k:
	Fn9525(m, D, G, 0, E, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	return
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, p-16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if i == 0 {
		goto l
	}
	I = t + 16
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = p - 4
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	af = m.G0
	e = af - 80
	m.G0 = e
	c = p - 12
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 0 {
		goto m
	}
	k = l
n:
	m.G0 = e + 80
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < R {
		goto o
	}
	if z == 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aR != 0 {
		goto p
	}
	Fn11797(m, o+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
g:
	if k != 0 {
		goto q
	}
	V = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto d
i:
	A = 1
	Fn9524(m, A, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = A
	E = l
	F = l
	G = l
	goto k
j:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa
	goto f
l:
	H = 0
	Fn11869(m, H, 8604678, H)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
m:
	if J < 0 {
		goto s
	}
	L = J
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = aU
	Fn26649(m, e+16, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = e + 16
	u = 0
	aj = m.G0
	v = aj - 176
	m.G0 = v
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= u {
		goto u
	}
v:
	n = 0
h:
	if n == 0 {
		r = u
		goto e
	}
	if q != 0 {
		goto w
	}
	Q = Fn25042(m, v+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn25028(m, n, N, Q, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn25044(m, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = aw
e:
	m.G0 = v + 176
	aA = Fn26647(m, e+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = r
	goto n
s:
	ah = Fn27955(m, I)
	a = m.M
	L = ah
	goto t
u:
	if i == 0 {
		goto x
	}
	h = 3
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al != 944111087 {
		f = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O == 0 {
		n = i
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == 0 {
		f = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am != 944111087 {
		f = h
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if an != 2 {
		f = h
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ao != 0 {
		f = h
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if ap != 0 {
		f = h
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if aq == 0 {
		n = i
		goto h
	}
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto v
x:
	f = 1
	goto b
w:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar <= 0 {
		goto y
	}
z:
	w = 0
A:
	if w == 0 {
		r = u
		goto e
	}
	at = Fn25028(m, n, N, w, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto e
y:
	if q != 0 {
		goto B
	}
	P = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto z
B:
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if as == 657779934 {
		w = q
		goto A
	}
	P = 3
	goto C
o:
	*(*int32)(unsafe.Add(a, _consts[22])) = R
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 31 {
		goto D
	}
	if uint32(b+128) <= 8 {
		goto E
	}
	if uint32(b-65536) <= 34 {
		goto F
	}
	if uint32(b-65792) <= 32 {
		goto G
	}
	if uint32(b-66048) <= 13 {
		goto H
	}
	if uint32(b-66304) <= 21 {
		goto I
	}
	if uint32(b-66560) <= 8 {
		goto J
	}
	if b&-2 == 66816 {
		goto K
	}
	S = 9005711
L:
	g = S
c:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn8924(m, 0, 2, 8579862, d+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 0 {
		goto M
	}
N:
	U = 0
O:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 0 {
		goto P
	}
	y = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = y
	if y != k {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
D:
	aC = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	g = aC
	goto c
E:
	aD = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	g = aD
	goto c
F:
	aE = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	g = aE
	goto c
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	g = aF
	goto c
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	g = aG
	goto c
I:
	aH = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	g = aH
	goto c
J:
	aI = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	g = aI
	goto c
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	S = aJ
	goto L
M:
	if x != 0 {
		goto T
	}
	T = 1
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto N
T:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aM == 657779934 {
		U = x
		goto O
	}
	T = 3
	goto U
P:
	aO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	y = aO
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	Fn8924(m, 0, 2, 9241029, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto S
p:
	Fn9634(m, o, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
q:
	V = 3
	goto r
}
func Fn3029(m *base.Module, l0 int32) {
	a := m.M
	var L, N, O, b, P, l, Q, R, S, n, T, U, V, o, W, X int32
	var Y, p, Z, aa, ab, q, ac, ad, ae, r, af, ag, ah, s, ai, aj int32
	var ak, t, al, am, an, u, ao, ap, aq, ar, v, c, w, x, g, y int32
	var as, at, au, av, z, d, A, B, h, C, aw, ax, ay, az, i, D int32
	var e, E, F, j, G, aA, aB, aC, aD, aE, aF, aG, H, f, I, J int32
	var k, K, aH, aI, aJ, aK, aL, aM, aN int32
	_, _, _, _, _, _, _, _, _, _ = R, U, X, aa, ad, ag, aj, am, ap, aF
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	aN = m.G0
	m.G0 = aN + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = *(*int32)(unsafe.Add(a, uint32(O)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch P - 1 {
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
	default:
	case 6:
		goto m
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn2964(m, aL, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch ar - 3 {
	case 0, 1:
		goto n
	default:
	case 4:
		goto o
	case 5, 6, 7, 8, 9, 10:
		goto p
	case 11:
		goto q
	}
c:
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto r
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = Fn2984(m, ao, u)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = Fn2984(m, af, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = Fn2984(m, ac, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Fn2984(m, Z, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto x
	}
y:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = Fn2984(m, T, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Fn2984(m, Q, l)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto y
	}
a:
	return
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = Fn2984(m, W, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = Fn2984(m, ai, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = Fn2984(m, al, t)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto c
	}
	f = H
z:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 0 {
		goto A
	}
d:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	Fn2964(m, aJ, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if I != 0 {
		f = I
		goto z
	}
	goto c
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D != 0 {
		goto B
	}
C:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = Fn2984(m, aE, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 0 {
		goto c
	}
	d = z
D:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto E
	}
F:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn2964(m, ay, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto D
	}
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		goto c
	}
	c = v
G:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto H
	}
I:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn2964(m, au, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto G
	}
	goto c
H:
	g = x
J:
	y = *(*int32)(unsafe.Add(a, uint32(g)+40))
	Fn3029(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto J
	}
	goto I
E:
	h = B
K:
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Fn3029(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if C != 0 {
		h = C
		goto K
	}
	goto F
B:
	e = D
L:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != 0 {
		goto M
	}
N:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2964(m, aC, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if E != 0 {
		e = E
		goto L
	}
	goto C
M:
	j = F
O:
	G = *(*int32)(unsafe.Add(a, uint32(j)+40))
	Fn3029(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if G != 0 {
		j = G
		goto O
	}
	goto N
A:
	k = J
P:
	K = *(*int32)(unsafe.Add(a, uint32(k)+40))
	Fn3029(m, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if K != 0 {
		k = K
		goto P
	}
	goto d
	goto d
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ab = Fn27941(m, e, 44, j)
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
	ah = Fn27941(m, ag, 44, x-ag)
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
	aT = Fn9493(m, y, 4)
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
	o = Fn27941(m, f, 44, x-f)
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
	an = 8631711
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto C
	}
	ar = an
D:
	r = ar
	s = 0
d:
	aX = Fn27806(m, s)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aZ = Fn27806(m, aY)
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
	K = 25486388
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
	aR = Fn9514(m, y, 4)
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
	bf = Fn27955(m, aG)
	a = m.M
	if bf != c {
		goto b
	}
	bg = Fn27956(m, aG, b, c)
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
	aV = Fn27806(m, i)
	a = m.M
	aW = Fn27806(m, E)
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
	R = 25486388
V:
	S = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if S == 0 {
		goto n
	}
	bh = Fn27955(m, S)
	a = m.M
	if bh != c {
		goto n
	}
	bi = Fn27956(m, S, b, c)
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
	T = 25486384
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
	bj = Fn27955(m, W)
	a = m.M
	if bj != c {
		goto o
	}
	bk = Fn27956(m, b, W, c)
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
	Fn9533(m, l5, 9273354, d+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
Z:
	if l4 != 0 {
		goto aa
	}
	Fn9438(m, k)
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
	Fn8924(m, 8754080, 2, 9273342, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto Z
aa:
	Fn27978(m, k)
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
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, w, x, y, z, A, B, q, ab, ac, C, D, E, F, r int32
	var c, d, e, b, f, k, ad, ae, s, o, p, G, H, I, J, K int32
	var L, t, af, ag, N, O, P, Q, R, S, T, U, u, ah, ai, V int32
	var W, v, X, Y, aj, g, h, Z, aa, l, n int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(i-j) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		l = j
		n = i
		goto b
	}
	E = j
	F = i
f:
	r = l0
	c = E
	d = F
	e = l1 + 1
g:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b) <= 1105 {
		goto h
	}
	if uint32(b+-8192) <= 1602 {
		f = b<<1 + 22656768
		goto a
	}
	if uint32(b-12032) <= 1237 {
		f = b<<1 + 22652304
		goto a
	}
	if uint32(b-19712) <= 21156 {
		f = b<<1 + 22639424
		goto a
	}
	if uint32(b-64000) <= 13 {
		f = b<<1 + 22593168
		goto a
	}
	if 485 < uint32(b-65024) {
		goto i
	}
	f = b<<1 + 22591152
a:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if k != 0 {
		goto j
	}
i:
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2765, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	s = e - 2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(s) <= uint32(o-p) {
		g = p
		h = o
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = o - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(s) < uint32(J) {
		goto l
	}
	K = s
m:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if t == 0 {
		l = p
		n = o
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	g = O + (p - ag) - N
	h = O + L
d:
	Z = 1
	aa = e - Z
	if aa != Z {
		r = r + 4
		c = g
		d = h
		e = aa
		goto g
	}
	l = g
	n = h
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = 1
	y = i - w - 16
	z = int32(uint32(y) >> (uint(x) % 32))
	if uint32(l1) < uint32(z) {
		goto n
	}
	A = l1
o:
	B = A + y
	q = Fn9502(m, w, x, B, 17)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if q == 0 {
		l = j
		n = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	C = 16
	D = q + C
	E = D + (j - ac) - C
	F = B + D
	goto f
n:
	A = z
	goto o
c:
	return
j:
	if uint32(k) <= 128 {
		goto p
	}
	if uint32(d-c) < uint32(e) {
		goto q
	}
	v = c
	X = d
r:
	Y = 8
	aj = k<<(uint(Y)%32) | int32(uint32(k)>>(uint(Y)%32))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aj)
	g = v + 2
	h = X
	goto d
h:
	f = b<<1 + 22670928
	goto a
k:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	g = c + 1
	h = d
	goto d
l:
	K = J
	goto m
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	g = c + 1
	h = d
	goto d
q:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = 1
	R = d - P - 16
	S = int32(uint32(R) >> (uint(Q) % 32))
	if uint32(e) < uint32(S) {
		goto s
	}
	T = e
t:
	U = T + R
	u = Fn9502(m, P, Q, U, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if u == 0 {
		l = c
		n = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	V = 16
	W = u + V
	v = W + (c - ai) - V
	X = W + U
	goto r
s:
	T = S
	goto t
}
func Fn3797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, q, i, f, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, j, g, I, J, K, L, N, O, P, b int32
	var k, l, c, n, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, o, ae, af, ag, ah, ai, aj, ak, al, am, an, d, e, ao int32
	h = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < h {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i&256 == 0 {
		goto h
	}
	g = i
i:
	if uint32(l0) <= 1105 {
		goto j
	}
	if uint32(l0+-8192) <= 1645 {
		goto k
	}
	if uint32(l0-12032) <= 1245 {
		goto l
	}
	if uint32(l0-19712) <= 21148 {
		goto m
	}
	if uint32(l0-43776) <= 11427 {
		goto n
	}
	if uint32(l0-63488) <= 523 {
		goto o
	}
	if 230 < uint32(l0-65280) {
		b = 0
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[36]))))
	b = P
b:
	k = b & 65535
	if uint32(b&255) < 161 {
		goto p
	}
	l = k - 32896
q:
	if uint32(k) < 41216 {
		goto r
	}
	c = l
s:
	if c <= 0 {
		goto t
	}
	if 32896 < uint32(c) {
		goto e
	}
	if uint32(c-128) < 8353 {
		goto e
	}
	if 127 < uint32(c) {
		goto u
	}
	n = c
v:
	if g&16 != 0 {
		goto w
	}
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, n, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto f
	}
	e = -1
d:
	ao = m.G0
	m.G0 = ao + 32
	return e
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = d
	goto d
h:
	f = -1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 27, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		d = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 36, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		d = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 41, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		d = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 67, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		d = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = H | 256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	g = j
	goto i
a:
	return 0
f:
	d = 0
	goto c
e:
	am = Fn3927(m, l0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= am {
		goto f
	}
	e = -1
	goto d
u:
	if g&16 == 0 {
		goto y
	}
z:
	o = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8), ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		d = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c&255, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		d = o
		goto c
	}
	goto f
j:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[37]))))
	b = I
	goto b
k:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[38]))))
	b = J
	goto b
l:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[39]))))
	b = K
	goto b
m:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[40]))))
	b = L
	goto b
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[41]))))
	b = N
	goto b
o:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[42]))))
	b = O
	goto b
p:
	l = l0
	goto q
r:
	c = l0
	goto s
t:
	if l0 == 0 {
		n = h
		goto v
	}
	goto e
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 15, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if !(S < 0) {
		U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U & -17
		goto x
	}
	e = -1
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, 14, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if !(ab < 0) {
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ad | 16
		goto z
	}
	e = -1
	goto d
}
func Fn4390(m *base.Module, l0 int32) {
	a := m.M
	var F, G, b, n, H, I, J, o, K, L, N, p, O, P, Q, q int32
	var r, R, S, c, s, T, t, U, d, u, V, v, W, k, w, l int32
	var x, j, g, X, Y, y, Z, aa, h, z, ab, A, ac, ad, e, ae int32
	var B, af, ag, ah, i, ai, aj, C, ak, f, al, D, am, an, ao, ap int32
	var aq int32
	var E int64
	_ = R
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto h
	}
	b = l0 - 88
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto g
	}
	R = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	if s&128 != 0 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	if u&128 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch ad&15 - 8 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f != 0 {
		goto u
	}
v:
	Fn11595(m, b+88)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = m.G0
	m.G0 = aq + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11312(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9482(m, I)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		goto j
	}
a:
	return
k:
	Fn11312(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9482(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto l
m:
	Fn11312(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9482(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto n
o:
	Fn27978(m, c)
	a = m.M
	goto c
p:
	Fn27978(m, d)
	a = m.M
	goto d
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < w {
		goto w
	}
	A = k
x:
	Fn9438(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
w:
	l = k
	x = 0
	j = w
y:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		h = j
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if X&64 != 0 {
		h = j
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		h = j
		goto e
	}
	Fn9438(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = aa
e:
	z = x + 1
	if z < h {
		l = l + 12
		x = z
		j = h
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = ab
	goto x
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto b
	}
	Fn11314(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag&-1008 != 0 {
		goto b
	}
	Fn11207(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
z:
	Fn11591(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	D = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an&-1008 != 0 {
		goto f
	}
	Fn11207(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto v
A:
	Fn11591(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4462(m *base.Module, l0 int32, l1 int32) {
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
	T = Fn9560(m, S, 8709073, b+16)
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
	ad = Fn27094(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Fn27106(m, ai)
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
	ap = Fn12024(m, o, f, C)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = Fn27094(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = Fn27106(m, aw)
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
	az = Fn11253(m)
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
	Fn27978(m, c)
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
	Fn11869(m, 0, 8893807, b)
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
	Fn9533(m, 1, 9075491, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	k = 0
	Fn4465(m, d, k, 7, k, k, 8978074, 1290)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn27948(m, d+32, 9209722)
	a = m.M
	if ag != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn4327(m, d, 0)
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
	g = Fn27977(m, 8)
	a = m.M
	if g != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	goto f
t:
	E = Fn12031(m, D)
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
	an = Fn12024(m, g, f, C)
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
	Fn27978(m, g)
	a = m.M
	goto f
E:
	am = Fn12031(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	goto F
v:
	r = 0
	Fn4465(m, d, r, 7, r, r, 8978074, 1300)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn27948(m, d+32, 9209722)
	a = m.M
	if au != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	Fn4327(m, d, 0)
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
	Fn9577(m, l1, 8848424, 7, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn9572(m, l1, 8890049, 3, aK)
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
	Fn9577(m, l1, 8936796, 7, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
x:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9584(m, l1, 0, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn9580(m, l1, 1, aD)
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
	Fn9584(m, l1, 2, s)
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
func Fn4619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, e, f, A, B, C, D, E, F, G, g int32
	var H, h, I, J, K, L, N, i, O, P, Q, j, R, k, S, T int32
	var U, V, l, n, W, X, Y, Z, aa, o, p, ab, q, ac, ad, ae int32
	var af, r, ag, s, t, ah, u, ai, aj, ak, c, d, al, am, an, ao int32
	v = m.G0
	b = v - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 96
	y = Fn9556(m, w, 9041271, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 100
	L = Fn9556(m, J, 8719011, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	U = Fn9556(m, T, 9051863, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 100
	ae = Fn9556(m, ad, 8719175, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn11872(m, 8682061, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = Fn27143(m, al, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = e + 16
	A = Fn27939(m, f, b+108, 10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C != f+D {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	g = G - 16
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 0 {
		c = A
		d = g
		goto c
	}
	h = 0
	Fn11869(m, h, 8915501, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Fn11873(m, 8914128, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i <= 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	j = Q - 16
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R != 0 {
		c = i
		d = j
		goto c
	}
	k = 0
	Fn11869(m, k, 8915501, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	Fn11873(m, 8914128, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n = l + 16
	W = Fn27939(m, n, b+108, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y != n+Z {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	p = 0
	Fn8924(m, p, 8192, 8910371, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o != 0 {
		goto l
	}
	q = 0
	Fn11869(m, q, 8479551, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	Fn11873(m, 8914128, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	c = W
	d = o - 16
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r <= 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	t = 0
	Fn8924(m, t, 8192, 8910371, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
	u = 0
	Fn11869(m, u, 8479551, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	Fn11873(m, 8914128, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	c = r
	d = s - 16
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn8924(m, 0, 2, 8431373, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	F = Fn10001(m, E, n, 8396638, n)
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
	K = Fn27713(m, p, z, d+8)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(d)+8))
	az = base.I64_div_u_s(ay, z)
	m.G0 = d + 16
	c = Fn4886(m, I, e, g, 8993324, p, b+204, base.I32_wrap_i64(az))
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
	i = Fn11504(m, l3, 8701267, Y, Z)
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
	ac = Fn10001(m, ab, 0, 8632248, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn4816(m, c)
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
	R = Fn10001(m, q, 0, 8908215, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	N = Fn10001(m, q, 0, 8575335, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9438(m, P)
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
	Fn4816(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = Fn4818(m, aq, b+204)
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
	au = Fn10001(m, at, 0, 8580213, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9438(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
d:
	am = 25492672
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = v & 511
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = an & (v ^ -1)
	goto f
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = Fn9253(m, i, af, -1, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ai = Fn9242(m, i, b+56)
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
	W = Fn9240(m, V, l2+16, f)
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
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, aj, b, A, B, ak, r, C, al, s, D, am, t, c, E, F int32
	var G, H, I, an, ao, ap, aq, ar, n, as, at, au, av, aw, ax, J int32
	var g, d, ay, K, az, u, o, L, N, O, P, Q, R, v, h, w int32
	var i, S, x, T, U, p, q, V, W, aA, aB, aC, X, aD, j, aE int32
	var Y, aF, y, Z, aG, aH, aI, aJ, aK, aL, k, f, aM, aa, aN, ab int32
	var aO, ac, aP, ad, aQ, ae, af, e, ag, ah, aR, aS, aT, aU, z int32
	var ai, aV, aW, aX, aY int64
	_, _, _, _, _ = am, aw, aE, aH, aU
	l = 0
	aj = m.G0
	b = aj - 4272
	m.G0 = b
	base.MemoryFill(m, b+4128, l, int32(144))
	A = 16
	B = l0 + A
	ak = m.G0
	r = ak - A
	m.G0 = r
	C = Fn27732(m, B, r+12, 25709156, 25709160, 1)
	a = m.M
	if C == -1 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[50]))
	s = Fn27725(m, C, al, 67117060)
	a = m.M
	if s == -1 {
		t = l
		goto e
	}
	D = Fn12040(m, s)
	a = m.M
	if D != 0 {
		t = D
		goto e
	}
	am = Fn12021(m, s)
	a = m.M
	t = 0
e:
	c = t
i:
	m.G0 = r + 16
	if c == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4096 <= uint32(n) {
		goto k
	}
	if n != 0 {
		goto l
	}
m:
	ax = 47
	*(*uint8)(unsafe.Add(a, uint32(b+32+n))) = uint8(ax)
	J = Fn27698(m, c)
	a = m.M
	if J != 0 {
		goto n
	}
	ah = l
o:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn27978(m, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn27978(m, aT)
	a = m.M
	Fn27978(m, c)
	a = m.M
	aU = Fn12021(m, aR)
	a = m.M
	z = ah
f:
	m.G0 = b + 4272
	return z
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	c = 0
	goto i
j:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	if F == 0 {
		goto p
	}
	H = F
q:
	if uint32(E) <= 76 {
		goto r
	}
	I = 0
s:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[52]))))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ap = Fn27816(m, an+24457136, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn8924(m, 0, 8, 9241541, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	z = -1
	goto f
p:
	G = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = G
	H = G
	goto q
r:
	I = E
	goto s
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn8924(m, 0, 8, 8750331, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn27978(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn27978(m, av)
	a = m.M
	Fn27978(m, c)
	a = m.M
	aw = Fn12021(m, at)
	a = m.M
	z = -1
	goto f
l:
	base.MemoryCopy(m, b+32, B, n)
	goto m
n:
	g = J
	d = l
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ay != 46 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if K == 0 {
		e = d
		goto a
	}
	if K != 46 {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if az == 0 {
		e = d
		goto a
	}
g:
	u = g + 9
	o = Fn27955(m, u)
	a = m.M
	L = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4095 < uint32(L+N) {
		e = d
		goto a
	}
	O = b + N + 33
	if o != 0 {
		goto u
	}
v:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(o+O))) = uint8(P)
	if l2 == P {
		goto w
	}
	aI = Fn12064(m, b+32, b+4128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		e = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if aK&61440 != 16384 {
		e = d
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = L + aL
	f = Fn9485(m, k&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aa = f + 16
	if k != 0 {
		goto x
	}
y:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aa))) = uint8(aN)
	ab = Fn6385(m, f, l1, l2-1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ac&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = aP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto z
	}
	Fn9438(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
c:
	ae = 0
	if ae < ab {
		goto A
	}
	af = ae
B:
	e = af + d
a:
	ag = Fn27698(m, c)
	a = m.M
	if ag != 0 {
		g = ag
		d = e
		goto t
	}
	ah = e
	goto o
u:
	base.MemoryCopy(m, O, u, o)
	goto v
w:
	Q = 9004782
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R == 0 {
		goto C
	}
	v = g + 10
	h = Q
	w = 4
	i = R
D:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != S {
		p = h
		q = i
		goto d
	}
	if S == 0 {
		p = h
		q = i
		goto d
	}
	if w == 0 {
		p = h
		q = i
		goto d
	}
	x = 1
	T = h + x
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != 0 {
		v = v + x
		h = T
		w = w - x
		i = U
		goto D
	}
	p = T
	q = 0
d:
	V = p
	W = q
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W-aA != 0 {
		e = d
		goto a
	}
	aB = Fn12064(m, b+32, b+4128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		e = d
		goto a
	}
	X = b + 24
	aD = m.G0
	j = aD - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ai = 1000000000
	aE = Fn27713(m, 0, ai, j+8)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aW = base.I64_div_u_s(aV, ai)
	if X != 0 {
		goto F
	}
G:
	m.G0 = j + 16
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if aX-aY <= base.I64_extend_i32_s(l1) {
		e = d
		goto a
	}
	Y = 1
	aF = m.G0
	y = aF - 16
	m.G0 = y
	Z = Fn27732(m, b+32, y+12, 25709156, 25709160, Y)
	a = m.M
	if Z == -1 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[50]))
	aH = Fn27728(m, Z, aG)
	a = m.M
I:
	m.G0 = y + 16
	e = d + Y
	goto a
C:
	V = Q
	W = 0
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(X))) = aW
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	goto I
x:
	base.MemoryCopy(m, aa, b+32, k)
	goto y
z:
	Fn27978(m, f)
	a = m.M
	goto c
A:
	af = ab
	goto B
}
func Fn6416(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn9560(m, I, 9287294, b)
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
	Fn11869(m, i, 8893834, i)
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
	Fn11869(m, w, 8893834, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
o:
	z = 0
	Fn8924(m, z, 2, 8850040, z)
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
	Fn9538(m, 1)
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
	h = Fn12398(m, W, c+-28)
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
	e = Fn12441(m, f, 0, l, Z)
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
	E = Fn12480(m, f, n)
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
	ai = Fn12404(m, e, ag, ah)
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
	Fn6405(m, g, e, l1, 0, l, o, 1)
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
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn8924(m, u, 2, 8542214, u)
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
	S = Fn6401(m, g, y, 0)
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
	ad = Fn12404(m, e, n, ac)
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
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[ao].(func(*base.Module, int32))(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, p, L, i, N, ai, q, r, aj, O, s, ak, al, t, c int32
	var am, j, an, u, ao, P, v, k, w, x, Q, ap, R, d, y, z int32
	var A, S, aq, T, e, U, ar, B, V, C, f, as, l, at, D, au int32
	var W, E, n, F, G, X, av, Y, g, H, I, J, Z, aw, aa, h int32
	var ab, ax, ac, ad, ay, az, ae, aA, af, aB, aC, aD, K, ag, aE, aF int32
	var aG, aH, aI, o int32
	ah = m.G0
	b = ah - 48
	m.G0 = b
	if l3 != 0 {
		goto n
	}
o:
	p = l0 - 72
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 0 {
		goto p
	}
q:
	N = 0
	Fn11869(m, N, 8893834, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 25636040
h:
	m.G0 = b + 48
	return o
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto o
r:
	q = l0 - 44
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r {
	case 0:
		goto s
	case 1, 2:
		goto j
	case 3:
		V = i
		goto t
	default:
		O = i
	}
u:
	s = Fn6401(m, p, O, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 1 {
		goto v
	}
	B = s
w:
	if B == 0 {
		goto b
	}
	V = B
t:
	C = l1 + 16
	f = V
x:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as != 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+36))
	at = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	D = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if D == 0 {
		goto y
	}
	if l == 0 {
		goto c
	}
z:
	if at != 0 {
		goto A
	}
	W = 8
B:
	E = *(*int32)(unsafe.Add(a, uint32(l+W)))
	if D != 0 {
		goto C
	}
	n = 0
D:
	if E == n {
		goto E
	}
	if E == 0 {
		goto F
	}
	if n == 0 {
		goto G
	}
	F = E
	G = n
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if X != av {
		goto I
	}
	Y = 1
	if X != 0 {
		F = F + Y
		G = G + Y
		goto H
	}
	g = 1
d:
	if g == 0 {
		goto c
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H == C {
		goto J
	}
	if H == 0 {
		goto K
	}
	if C == 0 {
		goto L
	}
	I = H
	J = C
M:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if Z != aw {
		goto N
	}
	aa = 1
	if Z != 0 {
		I = I + aa
		J = J + aa
		goto M
	}
	h = 1
e:
	if h == 0 {
		goto c
	}
	o = 0
	goto h
p:
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	if i != 0 {
		goto r
	}
	goto q
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax&64 != 0 {
		goto O
	}
	ac = 262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = 0
	ay = Fn6456(m, l0, b+8, ad, ad, b+44)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ae = 25636040
	if ay == ae {
		o = ae
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	Fn6406(m, p, aA, b+24, af, af, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = l0 - 24
	ag = l0 - 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aE != 0 {
		goto Q
	}
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0-20))) = aI
	o = K
	goto h
j:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = aj
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto j
v:
	if s == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	t = al + 16
	c = s
R:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	u = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if u == 0 {
		goto S
	}
	if j == 0 {
		goto i
	}
T:
	if an != 0 {
		goto U
	}
	P = 8
V:
	v = *(*int32)(unsafe.Add(a, uint32(j+P)))
	if u != 0 {
		goto W
	}
	k = 0
X:
	if v == k {
		goto Y
	}
	if v == 0 {
		goto Z
	}
	if k == 0 {
		goto aa
	}
	w = v
	x = k
ab:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Q != ap {
		goto ac
	}
	R = 1
	if Q != 0 {
		w = w + R
		x = x + R
		goto ab
	}
	d = 1
f:
	if d == 0 {
		goto i
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == t {
		goto ad
	}
	if y == 0 {
		goto ae
	}
	if t == 0 {
		goto af
	}
	z = y
	A = t
ag:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != aq {
		goto ah
	}
	T = 1
	if S != 0 {
		z = z + T
		A = A + T
		goto ag
	}
	e = 1
g:
	if e != 0 {
		goto ai
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if U != 0 {
		c = U
		goto R
	}
	goto b
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = ar
	goto w
S:
	if j == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ao != 0 {
		goto T
	}
	goto m
U:
	P = 12
	goto V
W:
	k = u + 16
	goto X
Y:
	d = 1
	goto f
Z:
	d = 0
	goto f
aa:
	d = 0
	goto f
ac:
	d = 0
	goto f
ad:
	e = 1
	goto g
ae:
	e = 0
	goto g
af:
	e = 0
	goto g
ah:
	e = 0
	goto g
c:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ab != 0 {
		f = ab
		goto x
	}
	goto b
y:
	if l == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if au != 0 {
		goto z
	}
	goto k
A:
	W = 12
	goto B
C:
	n = D + 16
	goto D
E:
	g = 1
	goto d
F:
	g = 0
	goto d
G:
	g = 0
	goto d
I:
	g = 0
	goto d
J:
	h = 1
	goto e
K:
	h = 0
	goto e
L:
	h = 0
	goto e
N:
	h = 0
	goto e
O:
	ac = 6
	goto P
Q:
	Fn11796(m, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6964(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
j:
	p = 0
	Fn11869(m, p, 8922423, p)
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
	e = Fn6960(m, n)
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
	af = Fn11779(m, e+l, ac, d+l, ad, b+l, ae)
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
	Fn9438(m, d)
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
	Fn9438(m, e)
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
	Fn9438(m, b)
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
	X = Fn11646(m, j)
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
	T = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn27978(m, d)
	a = m.M
	goto d
s:
	Fn27978(m, e)
	a = m.M
	goto e
t:
	Fn27978(m, b)
	a = m.M
	goto f
}
func Fn7515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, U, y, V, z, W, X, s, Y, Z, aa, ab, A, B, C, D int32
	var t, ac, ad, ae, E, F, af, u, G, ag, e, f, g, h, ah, H int32
	var ai, i, j, aj, b, ak, k, I, al, J, K, L, l, c, N, O int32
	var am, P, an, n, v, Q, ao, ap, aq, w, ar, o, R, S, p, q int32
	var as, T, at, r, d, au, av, aw, ax, ay, az, aA int32
	var aB, aC int64
	_ = ax
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 3 {
		goto g
	}
	z = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 9 {
		goto h
	}
i:
	A = 1
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if B != 0 {
		goto j
	}
	C = 9
k:
	if B != 0 {
		goto l
	}
	D = 14
m:
	e = C
	f = z
	g = A
	h = D
b:
	Fn9525(m, e, g, 0, h, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
n:
	H = 16
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b = Fn9488(m, aj, H, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == 0 {
		r = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k != 1 {
		goto o
	}
	p = i
	q = I
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if as == 0 {
		r = p
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(q)))
	T = b + p<<4
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(T))) = aC
	r = p + 1
c:
	d = Fn7509(m, u+H, ai, b, r, -1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d != 0 {
		goto q
	}
d:
	return
g:
	y = 3
	Fn9524(m, y, y)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = 1
		f = x
		g = x
		h = 0
		goto b
	}
a:
	return
e:
	t = l0 - -64
	ac = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 6 {
		goto r
	}
	E = 2
	F = Fn9542(m, t, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if F != 0 {
		u = F
		goto f
	}
	e = 9
	f = t
	g = E
	h = 4
	goto b
h:
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if X == Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == aa {
		goto e
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
j:
	C = A
	goto k
l:
	D = 0
	goto m
f:
	G = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ag == 7 {
		goto n
	}
	e = 9
	f = G
	g = 3
	h = 6
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ae
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = 1
	K = al << (uint(J) % 32) & 8
	L = K ^ 24
	l = i
	c = I
	N = k & -2
s:
	O = c + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am != 0 {
		goto t
	}
	n = l
u:
	v = c + (0 - K)
	Q = v + 32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ao != 0 {
		goto v
	}
	o = n
w:
	R = c + L + L
	S = N - 2
	if S != 0 {
		l = o
		c = R
		N = S
		goto s
	}
	if k&J == 0 {
		r = o
		goto c
	}
	p = o
	q = R
	goto p
t:
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	P = b + l<<4
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(P))) = aB
	n = l + 1
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(v+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = b + n<<4
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	o = n + 1
	goto w
q:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = Fn9240(m, ac, d+16, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	Fn9438(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7667(m *base.Module, l0 int32, l1 int32) {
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
	ac = Fn27955(m, n)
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
	Fn9525(m, f, h, 0, i, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = b + 8208
	return
k:
	ae = Fn8905(m, n, b+4112)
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
	Fn8924(m, C, 2, 8395825, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	p = 2
	Fn9524(m, p, p)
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
	X = Fn27955(m, d+t)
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
	r = Fn9542(m, c, q)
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
	w = Fn9542(m, e, v)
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
	aj = Fn9259(m, b+4112, 0, 64)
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
	Fn8924(m, D, 2, 9079000, D)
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
	ag = Fn8905(m, B, b+A)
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
	ao = Fn8907(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto s
	}
	aq = Fn8907(m, b+4112)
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
	E = Fn27732(m, B, j+8, 25709164, 25709168, 1)
	a = m.M
	if E == -1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	G = Fn27732(m, n, j+12, 25709156, 25709160, 1)
	a = m.M
	if G == -1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[50]))
	o = 0
	at = Fn27955(m, F)
	a = m.M
	au = Fn27955(m, H)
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
	al = Fn9259(m, b+16, 0, 64)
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
	N = *(*int32)(unsafe.Add(a, _consts[51]))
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
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[52]))))
	ax = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ay = Fn27816(m, aw+24457136, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	O = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = O
	P = O
	goto y
z:
	Q = L
	goto A
}
func Fn7772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, r, e, c, s, d, t, u, h, v, w, i, f, x, j int32
	var y, z, n, A, k, B, o, F, l, p, q, C, D, G, H, I int32
	var g, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	E = m.G0
	b = E - 16
	m.G0 = b
	r = 56
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = int32(uint32(e)>>3) & 63
	if uint32(c) < uint32(r) {
		s = r
	} else {
		s = 120
	}
	d = s - c
	t = d << 3
	u = t + e
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h + int32(uint32(d)>>29) + base.B2i32(uint32(u) < uint32(t))
	v = 16
	w = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((e^base.I32_rotr(e, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(e, i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((h^base.I32_rotr(h, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(h, i)
	f = 64 - c
	if uint32(f) <= uint32(d) {
		x = l1 + 28
		if f != 0 {
			base.MemoryCopy(m, x+c, int32(23080944), f)
		} else {
		}
		Fn7771(m, l1, x)
		a = m.M
		if uint32(c^127) < uint32(d) {
			j = f
			for {
				Fn7771(m, l1, j+23080944)
				a = m.M
				y = j - -64
				if uint32(j+127) < uint32(d) {
					j = y
					continue
				}
				break
				break
			}
			z = y
		} else {
			z = f
		}
		n = z
		A = 0
	} else {
		n = 0
		A = c
	}
	k = l1 + 28
	B = d - n
	if B != 0 {
		base.MemoryCopy(m, A+k, n+23080944, B)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o - -64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F + base.B2i32(4294967231 < uint32(o))
	l = int32(uint32(o)>>3) & 63
	if 56 <= uint32(l) {
		p = 64 - l
		if p != 0 {
			base.MemoryCopy(m, l+k, b+8, p)
		} else {
		}
		Fn7771(m, l1, k)
		a = m.M
		q = p
		C = 0
	} else {
		q = 0
		C = l
	}
	D = 8 - q
	if D != 0 {
		base.MemoryCopy(m, C+k, b+8+q, D)
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 8
	J = int32(uint32(I) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = int32(uint32(O) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(uint32(T) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(uint32(Y) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(uint32(ad) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = b + 16
	return
}
func Fn7879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, U, b, v, V, o, W, X, w, x, Y, d, p, Z, aa, y int32
	var ab, ac, q, z, A, B, C, D, ad, ae, r, s, t, E, F, G int32
	var H, af, ag, e, j, f, u, I, J, K, ah, g, h, L, N, O int32
	var P, Q, c, ai, aj, R, i, ak, S, al, am, an, ao, k, ap, T int32
	var l int32
	n = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v&-2 != 2 {
		goto j
	}
	o = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto k
	}
	w = 1
	x = Fn9542(m, o, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto d
	}
	r = 4
	s = o
	t = w
e:
	E = r
	F = s
	G = t
	H = 9
l:
	Fn9525(m, H, G, 0, E, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	m.G0 = b + 16
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f < 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(K) {
		g = f
		h = K
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	l = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto m
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ag
	j = 0
	goto b
j:
	Fn9524(m, 2, 3)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		E = 0
		F = n
		G = n
		H = 1
		goto l
	}
a:
	return
d:
	p = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto p
	}
	y = 2
	ab = Fn9548(m, p, b+8, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto g
	}
	r = 0
	s = p
	t = y
	goto e
k:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	d = X
	goto d
g:
	if v == 2 {
		goto q
	}
	q = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 4 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	e = C
	j = 0
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto g
q:
	e = 0
	j = 1
	goto b
s:
	D = 3
	ad = Fn9548(m, q, b+12, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto o
	}
	r = A
	s = q
	t = D
	goto e
r:
	A = 1
	if z != A {
		goto s
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	e = B
	j = 1
	goto b
f:
	if j == 0 {
		goto t
	}
	c = h - g
h:
	if h == c {
		goto u
	}
	R = g + d + 16
	if 2 <= uint32(c) {
		goto v
	}
	if c == 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[60])))
	k = ao
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ap&64 != 0 {
		goto x
	}
	T = 262
y:
	l = T
	goto c
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = 0
	if uint32(I-f) <= uint32(u) {
		goto z
	}
	J = I
A:
	g = J
	h = u
	goto f
z:
	J = u + f
	goto A
t:
	if e < 0 {
		goto B
	}
	P = h - g
	if uint32(e) < uint32(P) {
		goto C
	}
	Q = P
D:
	c = Q
	goto h
B:
	L = h - g
	N = 0
	if uint32(N-e) <= uint32(L) {
		goto E
	}
	O = N
F:
	c = O
	goto h
E:
	O = L + e
	goto F
C:
	Q = e
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 != 0 {
		l = 6
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
	l = 262
	goto c
v:
	i = Fn9488(m, c, 1, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = i + 16
	if c != 0 {
		goto G
	}
H:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(al)
	k = i
	goto i
G:
	base.MemoryCopy(m, S, R, c)
	goto H
w:
	am = *(*int32)(unsafe.Add(a, _consts[59]))
	k = am
	goto i
x:
	T = 6
	goto y
}
func Fn7915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, B, T, o, U, V, C, D, W, c, p, E, F, G, H int32
	var X, q, r, s, t, Y, h, n, u, I, e, v, J, Z, K, aa int32
	var L, N, i, O, ab, ac, w, f, ad, d, b, P, ae, af, ag, j int32
	var ah, x, y, ai, aj, ak, g, k, l, Q, R, S, al int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto h
	}
	o = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	C = 1
	D = Fn9542(m, o, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if D != 0 {
		c = D
		goto d
	}
	q = 9
	r = o
	s = 4
	t = C
e:
	Fn9525(m, q, t, 0, s, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
m:
	h = base.B2i32(H != 0)
	goto b
n:
	h = 0
	goto b
h:
	B = 1
	Fn9524(m, B, 2)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		q = B
		r = z
		s = 0
		t = z
		goto e
	}
a:
	return
d:
	p = 1
	if A == p {
		h = p
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 3 {
		h = p
		goto b
	}
	F = 2
	if E == F {
		goto n
	}
	G = l0 - -64
	H = Fn9545(m, G, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if H != 2 {
		goto m
	}
	q = 9
	r = G
	s = F
	t = 2
	goto e
i:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	c = V
	goto d
o:
	if h != 0 {
		goto p
	}
	w = 4
q:
	f = Fn9499(m, i, w, n&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	return
j:
	u = c + 16
	I = u + n
	e = u
	v = 0
t:
	J = 10
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch Z - J {
	case 0:
		goto u
	default:
		N = e
		i = v
	case 3:
		K = J
		goto f
	}
v:
	O = N + 1
	if uint32(O) < uint32(I) {
		e = O
		v = i
		goto t
	}
	if i != 0 {
		goto o
	}
	goto k
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aa == K {
		goto w
	}
	L = e
x:
	N = L
	i = v + 1
	goto v
u:
	K = 13
	goto f
w:
	L = e + 1
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
p:
	w = 6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w*i + n
	d = f + 16
	b = u
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 10 {
	case 0, 3:
		goto z
	default:
		g = d
		k = b
		l = P
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(l)
	Q = 1
	R = g + Q
	S = k + Q
	if uint32(S) < uint32(I) {
		d = R
		b = S
		goto y
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto s
z:
	ae = 114
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ae)
	af = 25148
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(af)
	if h != 0 {
		goto A
	}
	j = d + 3
B:
	ah = 62
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ah)
	x = j + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch y - 10 {
	case 0:
		goto C
	default:
		g = x
		k = b
		l = y
		goto c
	case 3:
		goto D
	}
A:
	ag = 12064
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(ag)
	j = d + 5
	goto B
g:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(y)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = j + 2
	k = b + 1
	l = ak
	goto c
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj == 13 {
		goto g
	}
	g = x
	k = b
	l = 10
	goto c
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai == 10 {
		goto g
	}
	g = x
	k = b
	l = 13
	goto c
}
func Fn8005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, E, b, p, F, q, i, r, G, H, s, e, I, t, j, J int32
	var K, L, u, N, v, O, w, k, P, l, Q, R, x, y, f, S int32
	var T, c, U, z, n, A, V, W, X, Y, Z, aa, B, ab, ac, d int32
	var ad, o, ae, af, ag, C, ah, D, ai, aj, ak, al, am, an, g int32
	_, _ = X, af
	h = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	if l2 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[61]))
	if q == 0 {
		g = h
		goto b
	}
	i = Fn27955(m, l0)
	a = m.M
	r = Fn11250(m, q, l0, i)
	a = m.M
	if r != 0 {
		goto h
	}
	H = Fn27955(m, l0)
	a = m.M
	s = Fn27943(m, l0, 46, H+1)
	a = m.M
	if s == 0 {
		goto i
	}
	e = Fn9488(m, i, 1, 3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = i + 1
	if t != 0 {
		goto j
	}
k:
	if e == 0 {
		goto l
	}
	j = e + (s - l0)
m:
	J = 42
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	L = Fn27955(m, e)
	a = m.M
	u = Fn11250(m, K, e, L)
	a = m.M
	if u != 0 {
		goto n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	O = Fn27955(m, e)
	a = m.M
	w = Fn27943(m, e, 46, O+1)
	a = m.M
	if w != 0 {
		j = w
		goto m
	}
	k = v
d:
	Fn9438(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = k
e:
	Q = Fn9569(m, b+16, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		g = h
		goto b
	}
	x = 0
	y = 2
	f = Fn9150(m, 23082624, x, x, y, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9598(m, b+16, 8822692, 10, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l1 != 0 {
		goto o
	}
	Fn9596(m, b+16, 8531559, 6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	d = Fn9460(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7310575183467867759
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = Fn10034(m, ae, d, b, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	if C&128 != 0 {
		goto q
	}
	Fn9438(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aj {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	Fn11796(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 776
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	g = f
b:
	m.G0 = b + 32
	return g
g:
	p = 0
	Fn8924(m, p, 2, 8700388, p)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = h
		goto b
	}
a:
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	l = G
	goto e
i:
	l = 0
	goto e
j:
	base.MemoryCopy(m, e, l0, t)
	goto k
l:
	k = 0
	goto d
n:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	k = N
	goto d
o:
	c = Fn9485(m, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, int32(8531559), z)
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(n)
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, c, l1, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	goto p
q:
	Fn27978(m, d)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	Fn9152(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = 0
	goto b
}
func Fn8149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, W, d, l, X, f, Y, g, r, c, Z, h, aa, s, ab, n int32
	var o, t, u, v, i, w, j, x, ac, y, z, ad, ae, af, A, B int32
	var p, k, b, C, ag, ah, D, E, ai, aj, F, G, ak, al, H, I int32
	var am, an, J, K, ao, ap, L, N, aq, ar, O, P, as, at, Q, R int32
	var au, av, S, aw, ax, T, U, ay, az, e, aA, aB, aC, aD, aE, aF int32
	var V int32
	_ = aE
	q = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(l) {
		goto g
	}
	if l == 0 {
		goto h
	}
	g = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto i
	}
	y = r
j:
	if y&255 == 1 {
		A = q
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	if z == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9525(m, 4, 1, ae+16, 0, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
g:
	Fn9524(m, 0, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = b + 32
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ag == 10 {
		goto l
	}
	D = C
m:
	E = b + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if ai == 10 {
		goto n
	}
	F = E
o:
	G = b - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ak == 10 {
		goto p
	}
	H = G
q:
	I = b + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if am == 10 {
		goto r
	}
	J = I
s:
	K = b + 96
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if ao == 10 {
		goto t
	}
	L = K
u:
	N = b + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if aq == 10 {
		goto v
	}
	O = N
w:
	P = b + 128
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if as == 10 {
		goto x
	}
	Q = P
y:
	R = b + 144
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if au == 10 {
		goto z
	}
	S = R
A:
	if p != 0 {
		goto B
	}
	T = 0
C:
	U = Fn8190(m, T, D, F, H, J, L, O, Q, S, k)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, _consts[62]))
	aE = Fn9569(m, l1, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V-4))) = U
	*(*int32)(unsafe.Add(a, uint32(V-8))) = 23095124
	goto b
h:
	p = q
	k = 0
	goto f
e:
	if l == 2 {
		goto E
	}
	B = 0
F:
	p = A
	k = B
	goto f
c:
	A = g
	goto e
i:
	c = *(*int32)(unsafe.Add(a, _consts[62]))
	if c == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if h == c {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto G
	}
	v = h
H:
	i = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(i == c)
	if i == c {
		j = w
		goto d
	}
	if i != 0 {
		v = i
		goto H
	}
	j = w
d:
	x = j
I:
	if x != 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = ac
	goto j
G:
	s = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if s == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = ab
	o = s - 1
K:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == c)
	if t == c {
		j = u
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto K
	}
	j = u
	goto d
J:
	x = 0
	goto I
k:
	Fn9525(m, 9, 1, 0, 19, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
E:
	B = l0 - -64
	goto F
l:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah + 8
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aj + 8
	goto o
p:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	H = al + 8
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an + 8
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ap + 8
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ar + 8
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = at + 8
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	S = av + 8
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	T = ax
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 23159960
	if k == 0 {
		goto L
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aA != 0 {
		goto M
	}
	Fn11797(m, e+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23159960
	goto b
L:
	Fn11796(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
M:
	Fn9631(m, e, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8394(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn27955(m, g)
	a = m.M
	h = Fn9499(m, i, 1, 24)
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
	aj = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn9523(m)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto g
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	al = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto g
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z != 0 {
		goto u
	}
	l = 0
	Fn12202(m, l, l, l, 1, l)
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
	j = Fn12132(m, 50)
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
	x = Fn12134(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x == 0 {
		goto A
	}
B:
	Fn12135(m, j)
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
	R = Fn12730(m, b)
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
	Y = Fn12146(m, j, X)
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
	Fn12202(m, k, k, k, 1, k)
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
	Fn12324(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto H
u:
	Fn12324(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
p:
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	B = ah
	C = 6
	goto s
q:
	base.MemoryCopy(m, A, g, i)
	goto r
}
func Fn8766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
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
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+556))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.T0[ax].(func(*base.Module, int32, int32, int32, int32))(m, y, 2008, 9209277, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+128))
	az = *(*int32)(unsafe.Add(a, uint32(A)+556))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32, int32, int32, int32))(m, A, 2008, 9209277, z)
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
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, n, 2030, 9209277, 8918484)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = e
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	O = *(*int32)(unsafe.Add(a, uint32(p)+556))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32))(m, p, 2014, 9209277, N)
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
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, q, 2034, 9209277, 8617342)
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
	m.T0[X].(func(*base.Module, int32, int32, int32, int32))(m, r, 2035, 9209277, 8544894)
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
	au = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn8885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, g, H, I, i, p, d, q, r, j, k int32
	var J, s, K, L, b, N, O, P, Q, R, S, T, U, V, W, t int32
	var u, l, X, Y, v, Z, aa, n, w, o, x, e, f, y, ab, ac int32
	var ad, ae, af, ag, ah, ai, z, A, B, aj, h int32
	var ak, al, am, an int64
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, c+12, 4, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 1 {
		h = 1
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(g)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	i = H | I<<16
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	p = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if p != 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 4 {
		goto g
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = al + 1
d:
	if l3 == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 4 {
		goto i
	}
j:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = an + 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if J != 0 {
		goto k
	}
	if k&255 != g {
		goto l
	}
	s = g
m:
	K = s + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(K)
	h = 0
c:
	m.G0 = c + 16
	return h
a:
	return 0
g:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak + 4
	if q == 3 {
		goto d
	}
	goto h
i:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = am + 4
	if r == 3 {
		goto e
	}
	goto j
l:
	if i != 0 {
		goto n
	}
	z = k
	A = g
	B = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = z & 255
	Fn11863(m, 2, 8427490, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 1
	goto c
k:
	s = k
	goto m
n:
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	b = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+56))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, O, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 255 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+520)) = 2000
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(l4)+513)) = V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(l4)+517)) = uint8(W)
	t = 1
	u = 0
	l = U - t
	if uint32(l) < 3 {
		f = u
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+520)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Y != 35 {
		goto p
	}
	if uint32(l) < 8 {
		f = u
		goto b
	}
	v = l4 + 513
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	n = b + 9
q:
	w = 0
	o = b + 1 - n + l
	if o == w {
		f = w
		goto b
	}
	x = 512
	if x <= o {
		goto r
	}
	e = o
s:
	if e == 0 {
		f = e
		goto b
	}
	base.MemoryCopy(m, l4, n, e)
	f = e
b:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+518)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(f+l4))) = uint8(y)
	ab = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ab].(func(*base.Module, int32))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = t
	goto c
f:
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ad].(func(*base.Module, int32))(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = ah
	A = af
	B = ai
	goto o
p:
	n = b + 3
	goto q
r:
	e = x
	goto s
}
func Fn9253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, K, b, L, N, O, P, Q, R, S, T, U, V, t, u, W int32
	var v, w, X, Y, Z, aa, ab, ac, ad, x, l, ae, h, n, y, z int32
	var af, o, ag, A, B, ah, ai, C, aj, p, ak, al, am, q, d, D int32
	var E, F, G, i, an, H, j, e, k, ao, ap, r, aq, ar, as, at int32
	var au, av, f, aw, I, J, s, c int32
	_ = am
	g = 0
	K = m.G0
	b = K - 8240
	m.G0 = b
	if l2 == g {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 23126556 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 23126556 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if V != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if v == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if X != 0 {
		goto a
	}
g:
	Y = Fn9138(m, l0, 4, b+48, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto a
	}
	aa = Fn9138(m, l1, 4, b+16, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac != 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad != 1 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = l1 + 66
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ae - 97 {
	case 0:
		goto l
	default:
		B = -1
	case 2:
		goto m
	case 17:
		n = x
		y = 1
		goto h
	case 22:
		goto n
	case 23:
		goto o
	}
p:
	if B != 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ah&1 != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	C = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+48, b+16, l2, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = p + al
	if l3 == 0 {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	c = C
b:
	m.G0 = b + 8240
	return c
k:
	if l3 == 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = g
	goto b
a:
	am = base.B2i32(l2 != -1)
	if l2 != -1 {
		goto q
	}
	q = 0
r:
	d = g
i:
	D = 8192
	E = q - d
	if uint32(D) <= uint32(E) {
		goto s
	}
	F = E
t:
	if l2 != -1 {
		goto u
	}
	G = 8192
v:
	i = Fn9235(m, l0, b+48, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if i <= 0 {
		goto w
	}
	j = i + d
	e = i
	k = b + 48
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ar != 0 {
		goto z
	}
	au = Fn9239(m, l1, k, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	f = au
A:
	if f == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aw | -2147483648
	if 0 < f {
		goto B
	}
j:
	I = -1
	if l3 == 0 {
		c = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j - e
	c = I
	goto b
c:
	return 0
h:
	if y != 0 {
		goto C
	}
	z = n | 268435456
D:
	af = Fn27946(m, l, 43)
	a = m.M
	if af != 0 {
		goto E
	}
	o = z
F:
	ag = Fn27946(m, l, 110)
	a = m.M
	if ag != 0 {
		goto G
	}
	A = o
H:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	B = 0
	goto p
d:
	n = h
	y = 0
	goto h
m:
	h = 4096
	goto d
o:
	h = 20480
	goto d
l:
	h = 4097
	goto d
n:
	h = 36864
	goto d
C:
	z = 67108864
	goto D
E:
	o = n | 335544320
	goto F
G:
	A = o | 4
	goto H
q:
	q = l2
	goto r
I:
	s = 0
	if l3 == s {
		c = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	c = s
	goto b
s:
	F = D
	goto t
u:
	G = F
	goto v
w:
	if l3 != 0 {
		goto J
	}
K:
	if i != 0 {
		goto L
	}
	H = 0
M:
	c = H
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto K
L:
	H = -1
	goto M
N:
	if l2 == -1 {
		d = j
		goto i
	}
	if j != q {
		d = j
		goto i
	}
	goto I
B:
	J = e - f
	if J != 0 {
		e = J
		k = f + k
		goto x
	}
	goto N
y:
	r = 0
	Fn9216(m, l1, r, 8, r, 13, 8836280, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto j
z:
	as = Fn9231(m, l1, k, e, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	f = as
	goto A
}
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn27948(m, l1, l)
	a = m.M
	if v != 0 {
		goto c
	}
	n = 0
	Fn9217(m, l0, l5, l3, 38, 8903699, n)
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
	c = Fn9459(m)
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
	Fn9297(m, h, l5, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if A == 0 {
		goto b
	}
	e = Fn27955(m, l1)
	a = m.M
	f = Fn9485(m, e&-8+24)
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
	d = Fn9460(m)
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
	H = Fn10034(m, G, d, b - -64, 2, b+32)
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
	Fn9438(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	Fn11796(m, b+32)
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
	T = Fn11659(m, b - -64)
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
	Fn9217(m, l0, l5, l3, 78, 8924908, b+s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11796(m, b - -64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = t
	Fn11796(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	Fn11497(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9438(m, c)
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
	Fn9217(m, l0, l5, l3, 39, 8903914, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	g = Fn9228(m, 23126592, c, 0, l2)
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
	Fn11796(m, b - -64)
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
func Fn9602(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = Fn27955(m, o)
	a = m.M
	P = Fn11249(m, 25635220, o, O)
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
	Fn11863(m, 32, 8935467, j+-32)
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
	i = Fn27955(m, X)
	a = m.M
	w = i&-8 + 24
	if l == 1 {
		goto k
	}
	aa = Fn9485(m, w)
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
	af = *(*int32)(unsafe.Add(a, _consts[75]))
	ag = *(*int32)(unsafe.Add(a, _consts[76]))
	b = m.T0[ag].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	C = Fn11283(m, 25635220, b, j+-16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[77])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = af
	*(*uint8)(unsafe.Add(a, uint32(g)+76)) = uint8(l)
	F = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if F == 0 {
		goto g
	}
	G = 0
	an = Fn9603(m, G, F, G, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != -1 {
		goto g
	}
	ap = Fn11308(m, 25635220, b)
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
	Fn9438(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	J = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = J
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	Fn11863(m, 32, 8937065, j+-48)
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
	s = 25639772
q:
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if k == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = Fn27948(m, S, R)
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
	Y = Fn9436(m, w)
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[78]))))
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
	Fn11863(m, 32, 8935541, c)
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
	Fn9438(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = e
	goto b
u:
	Fn27978(m, b)
	a = m.M
	d = e
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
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
	Fn9438(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	d = g
	goto b
p:
	Fn27978(m, b)
	a = m.M
	goto d
v:
	Fn27978(m, b)
	a = m.M
	goto e
}
func Fn9891(m *base.Module, l0 int32) {
	a := m.M
	var u, i, v, w, b, e, x, y, z, A, B, j, C, k, D, E int32
	var l, g, F, n, c, f, G, H, I, J, K, o, L, N, d, h int32
	var O, P, Q, p, R, S, T, U, V, q, W, X, r, Y, s, Z int32
	var t, aa, ab int32
	_, _, _, _ = D, L, R, W
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
a:
	return
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Y == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Z - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
k:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	g = *(*int32)(unsafe.Add(a, uint32(l)+68))
	F = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = 28
	c = g + F*n - n
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if f == 58 {
		goto e
	}
	if f == 137 {
		goto e
	}
	if f != 103 {
		goto m
	}
e:
	c = c - 28
	goto l
j:
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(i)+68))
	b = v*28 + w - 16
n:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if base.B2i32(e != 137)&base.B2i32(e != 58) == 0 {
		goto o
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if x != 2 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != z {
		goto d
	}
	switch e - 14 {
	case 0, 38:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 24, 25, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto f
	case 22, 23, 26, 27:
		goto p
	default:
	}
	if 2 <= uint32(e-134) {
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(A)
	B = e - 2
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(B)
	return
o:
	b = b - 28
	goto n
d:
	k = 0
	D = Fn9860(m, k, 70, l0, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
f:
	switch e - 22 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 12, 13, 16, 17, 38, 51, 107, 108, 109, 110, 111, 138, 144:
		j = 1
		goto q
	default:
	}
	j = 0
q:
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(C)
	return
b:
	return
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+27))))
	if G != 4 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != I {
		goto g
	}
	if f == 184 {
		goto r
	}
	if f&252 == 204 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c+27))) = uint8(K)
	return
g:
	if uint32(c) < uint32(g) {
		goto a
	}
	d = c
u:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	switch h - 98 {
	case 0, 3:
		goto v
	case 1, 2:
		goto c
	default:
	}
	if h != 155 {
		goto c
	}
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	if O != 4 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != Q {
		goto c
	}
	p = 0
	R = Fn9860(m, p, 70, l0, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return
s:
	o = 0
	L = Fn9860(m, o, 70, l0, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return
r:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(J)
	goto t
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if T != 4 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != V {
		goto h
	}
	if h != 68 {
		goto a
	}
	q = 0
	W = Fn9860(m, q, 70, l0, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	return
h:
	r = d - 28
	if uint32(g) <= uint32(r) {
		d = r
		goto u
	}
	goto a
	goto a
}
func Fn9921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, O, P, b, Q, s, c, d, i, t, u, v, j, R, w, S int32
	var T, U, x, y, V, W, g, X, Y, Z, k, l, z, A, e, f int32
	var n, B, C, D, o, aa, E, ab, ac, ad, F, G, ae, af, h, ag int32
	var ah, ai, p, q, H, I, r, J, aj, ak, al, K, am, an, L int32
	var ao, ap int64
	_ = ak
	N = l1
	O = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(N)
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(s)
	if s == 1 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = T
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if l3 != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	aj = 25635876
	ak = Fn11746(m, aj, b+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	if K <= 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[83]))
	an = *(*int32)(unsafe.Add(a, _consts[84]))
	L = am + an*(K-1)
m:
	m.G0 = b + 32
	return L
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if V != 6 {
		k = y
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	g = m.T0[W].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 == 0 {
		k = g
		goto c
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(Z)
	k = g
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	l = x + d<<4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	z = d
	goto g
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)+124))
	x = U
	goto b
f:
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(d) < uint32(i) {
		goto n
	}
	t = i
	u = i << 4
o:
	v = u + 256
	j = t + 16
	if uint32(j) <= uint32(d) {
		t = j
		u = v
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = j
	R = *(*int32)(unsafe.Add(a, uint32(c)+124))
	w = Fn9486(m, R, v)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = w
		x = w
		goto b
	}
a:
	return 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(A)
	if A == 1 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = ac
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto i
d:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ae != 6 {
		p = G
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[76]))
	h = m.T0[af].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 == 0 {
		p = h
		goto e
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(ai)
	p = h
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	q = F + f<<4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	H = f
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+124))
	F = ad
	goto d
p:
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+116))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = f + 1
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(f) < uint32(n) {
		goto r
	}
	B = n
	C = n << 4
s:
	D = C + 256
	o = B + 16
	if uint32(o) <= uint32(f) {
		B = o
		C = D
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = o
	aa = *(*int32)(unsafe.Add(a, uint32(e)+124))
	E = Fn9486(m, aa, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = E
	F = E
	goto d
j:
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	r = *(*int32)(unsafe.Add(a, uint32(I)+44))
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = r + 1
	J = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	goto k
l:
	L = 0
	goto m
}
func Fn9933(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, c, d, n, C, D, E, o, ad, F, ae, af, G, ag, e, ah int32
	var ai, p, H, I, aj, ak, f, i, q, J, K, L, r, al, N, am int32
	var an, O, ao, P, ap, aq, s, Q, t, u, v, j, ar, R, k, w int32
	var g, b, as, S, x, y, at, au, T, U, av, aw, h, l, z, V int32
	var W, X, A, ax, Y, ay, az, Z, aA, aa, aB, aC, B, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(n) <= uint32(d) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+124))
	G = af
d:
	ag = *(*int32)(unsafe.Add(a, _consts[76]))
	e = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = G + d<<4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if (ai|ac)&64 != 0 {
		goto e
	}
	H = 262
f:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	I = Fn11703(m, e, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = *(*int32)(unsafe.Add(a, _consts[79]))
	i = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = i + 1
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(q) <= uint32(i) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+124))
	O = an
h:
	ao = *(*int32)(unsafe.Add(a, _consts[76]))
	P = m.T0[ao].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = O + i<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if (aq|ak)&64 != 0 {
		goto i
	}
	Q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	t = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 0
	if u == v {
		k = v
		goto b
	}
	j = u
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j+(t-1)))))
	if 92 != ar {
		goto l
	}
	k = t + j - 1
b:
	if k != 0 {
		goto m
	}
n:
	return d
c:
	C = n
	D = n << 4
o:
	E = D + 256
	o = C + 16
	if uint32(o) <= uint32(d) {
		C = o
		D = E
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = o
	ad = *(*int32)(unsafe.Add(a, uint32(c)+124))
	F = Fn9486(m, ad, E)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
		G = F
		goto d
	}
a:
	return 0
e:
	H = 6
	goto f
g:
	J = q
	K = q << 4
p:
	L = K + 256
	r = J + 16
	if uint32(r) <= uint32(i) {
		J = r
		K = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = r
	al = *(*int32)(unsafe.Add(a, uint32(f)+124))
	N = Fn9486(m, al, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = N
	O = N
	goto h
i:
	Q = 6
	goto j
l:
	R = j - 1
	if R != 0 {
		j = R
		goto k
	}
	k = v
	goto b
m:
	w = k + 1
	g = t + u - w
	b = Fn9485(m, g&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	S = b + 16
	if g != 0 {
		goto q
	}
r:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(S+g))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, _consts[79]))
	l = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = l + 1
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(z) <= uint32(l) {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+124))
	Z = az
t:
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	aa = m.T0[aA].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	B = Z + l<<4
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if (aC|aw)&64 != 0 {
		goto u
	}
	ab = 262
v:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ab
	goto n
q:
	x = w
	y = S
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(au)
	T = 1
	U = x + T
	if uint32(U) < uint32(w+g) {
		x = U
		y = y + T
		goto w
	}
	goto r
s:
	V = z
	W = z << 4
x:
	X = W + 256
	A = V + 16
	if uint32(A) <= uint32(l) {
		V = A
		W = X
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = A
	ax = *(*int32)(unsafe.Add(a, uint32(h)+124))
	Y = Fn9486(m, ax, X)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = Y
	Z = Y
	goto t
u:
	ab = 6
	goto v
}
func Fn9986(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 59
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	q = Fn9560(m, o, 9289619, b)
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
	v = Fn9982(m, l0, s, t, u)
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
	y = *(*int32)(unsafe.Add(a, _consts[86]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	Fn9644(m, y, z, B, b+40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn11797(m, f+96)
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
	Fn11797(m, d+80)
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
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	if O != 0 {
		goto b
	}
	goto d
g:
	i = 6
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9644(m, j, d, I, b+40)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11796(m, b+40)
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
	Fn11797(m, e+96)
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
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9644(m, k, e, T, b+40)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11796(m, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Fn9644(m, l, f, ab, b+40)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11796(m, b+40)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, f, o, p, Q, d, q, r, s, R, t, u, S int32
	var g, T, U, h, V, W, i, X, v, Y, w, Z, aa, ab, ac, ad int32
	var ae, af, b, x, ag, ah, y, ai, aj, ak, z, al, am, c, A, B int32
	var C, an, j, D, ao, e, ap, E, aq, ar, k, as, F, at, G, au int32
	var av, aw, l, ax, H, ay, I, az, aA, aB, n, aC, J, aD, K, aE int32
	var aF, aG, aH int32
	var aI int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + P
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 12 {
		goto m
	}
	d = f
	q = o
n:
	r = q & 255
	if r != 8 {
		goto o
	}
	t = d
p:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 6 {
		goto q
	}
	h = Fn11641(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		b = h
		x = h
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, Z)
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
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ax == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aC == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = m.G0
	m.G0 = aH + 32
	return aG + 56
l:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if as == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		e = c
		goto j
	}
	if A&255 == 10 {
		goto r
	}
	j = c
s:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	e = j
j:
	aI = *(*int64)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(E))) = aI
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	y = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, x, l0+O, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	c = y
	goto i
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10314(m, d, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == 0 {
		goto c
	}
	c = 25636024
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	d = p
	q = Q
	goto n
o:
	if r != 10 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if R != 8 {
		goto k
	}
	t = s + 8
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	x = U
	goto e
a:
	return 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if an == 0 {
		e = C
		goto j
	}
	j = C
	goto s
}
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, F, G, H, h, I, J, d, f, s, t, u, K, L, b, v int32
	var w, N, x, i, y, O, P, j, Q, R, g, S, T, U, V, k int32
	var z, W, X, c, l, Y, Z, aa, ab, ac, ad, e, ae, n, af, ag int32
	var o, A, ah, ai, aj, ak, al, p, am, B, an, C, ao, ap, aq, q int32
	var ar, D, as, E, at, au, av, aw int32
	_ = ac
	r = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I == 12 {
		goto j
	}
	d = h
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if t&6 != 0 {
		goto l
	}
	switch t - 1 {
	case 0:
		goto m
	default:
		b = r
	case 7:
		goto n
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 8 {
		goto o
	}
	x = d
p:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	g = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, y, 2, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	Fn10366(m, i, y, j, b, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if am == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	C = an - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ar == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = m.G0
	m.G0 = aw + 32
	return av + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	d = J
	goto k
l:
	b = l0 + f
	goto c
n:
	u = l0 + f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if K != 0 {
		b = u
		goto c
	}
	Fn10097(m, f, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 25636024
	goto c
m:
	b = f
	goto c
a:
	return 0
f:
	Fn10314(m, d, s, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	if v != 10 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if N != 8 {
		goto f
	}
	x = w + 8
	goto p
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch T - 10 {
	case 0:
		goto r
	default:
		c = g
	case 5:
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if Y&33554431 == 0 {
		goto g
	}
	Fn10365(m, l, c, b, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = c
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ag
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if A&65280 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = k + 8
	W = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if W == 0 {
		c = z
		goto t
	}
	Fn10346(m, k, b, l1, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = z
	goto h
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[87])))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, c, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = c
	goto h
}
func Fn10504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, r, s, Q, R, k, S, T, U, V, W, t, X int32
	var d, Y, Z, aa, u, ab, ac, b, ad, h, ae, af, ag, ah, l, ai int32
	var c, f, aj, v, w, n, ak, al, x, y, am, an, ao, ap, z, A int32
	var o, aq, B, C, i, D, ar, E, F, G, H, I, p, as, q, at int32
	var au, e, J, K, av, j, aw, g, ax int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(O+P)))
	if r == 0 {
		goto e
	}
	t = r
f:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + X
	Y = Fn9569(m, d, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	b = m.T0[ac].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w == 2 {
		goto i
	}
	z = w
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = o + aq + 3
	if z&255 == 1 {
		G = o
		H = A
		I = B
		goto k
	}
	C = B
	i = o
	D = A
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(E) < uint32(i) {
		goto m
	}
	F = i
n:
	G = i
	H = D
	I = ar + C - F
k:
	p = I << 4
	as = *(*int32)(unsafe.Add(a, _consts[88]))
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(as-q) < uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = q + p
	e = q
	J = 2097928
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
	j = e
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	g = l1 + 28
b:
	ax = m.G0
	m.G0 = ax + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	k = Fn10048(m, Q, R, 512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(V+W))) = k
	t = k
	goto f
a:
	return 0
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = U
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aa
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if ae == 60 {
		af = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = af + 56
		goto b
	}
r:
	ag = *(*int32)(unsafe.Add(a, _consts[57]))
	if ag != 0 {
		goto s
	}
	l = h<<4 + 48
	ai = *(*int32)(unsafe.Add(a, _consts[88]))
	c = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(ai-c) < uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = c + l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23143648
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	j = c
	goto c
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto b
t:
	f = Fn10053(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 23143648
	j = f
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n&1 != 0 {
		goto u
	}
	x = n
v:
	if x != 0 {
		goto w
	}
	Fn10109(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = ap
	goto j
u:
	ak = *(*int32)(unsafe.Add(a, _consts[90]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	x = al
	goto v
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	C = y + am + 3
	i = y
	D = an
	goto l
m:
	F = E
	goto n
o:
	at = Fn10053(m, p)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	J = 2360072
	goto p
}
func Fn10515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, f, c, T, x, U, V, d, y, g, o, l, W, p, q, j int32
	var z, r, A, s, B, t, C, D, E, u, X, F, v, G, H, n int32
	var Y, h, Z, aa, ab, ac, ad, ae, I, af, J, ag, ah, ai, aj, ak int32
	var al, i, am, an, K, ao, ap, aq, ar, as, k, at, au, av, aw, ax int32
	var ay, L, az, N, aA, aB, e, O, aC, aD, aE, aF, aG, P int32
	var b, Q, w, R float64
	_, _ = av, aE
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T != 0 {
		goto h
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + V
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 6 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < o {
		k = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o <= 47 {
		goto l
	}
m:
	p = g + 16
	q = f + 12
	j = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(z == 45)
	A = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		h = j
		goto d
	}
	B = l - r
	if 10 < B {
		h = j
		goto d
	}
	if base.B2i32(B == 10)&base.B2i32(51 <= s) != 0 {
		h = j
		goto d
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if z == 45 {
		goto n
	}
	C = 1
o:
	if l != C {
		goto p
	}
	n = t
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y == 45 {
		goto r
	}
	if n < 0 {
		h = j
		goto d
	}
s:
	h = 1
d:
	if h == 0 {
		k = g
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = Z
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	aE = Fn11302(m, aD, O, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aG + 28
u:
	m.G0 = f + 16
	return P
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	O = e
	goto t
v:
	Fn10540(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ay == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	N = az - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
c:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	av = Fn11285(m, au, k, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
w:
	Fn10093(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[59]))
	k = as
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	Fn11863(m, 2, 9241943, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = aq
	goto b
y:
	e = 1
	goto b
z:
	e = 0
	goto b
A:
	b = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto B
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto C
	}
	i = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto b
	}
	Fn11643(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = i
	goto b
D:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[57]))
	if ad != 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	k = aj
	goto c
F:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ab + 8
	goto j
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aa
	goto b
k:
	switch y {
	case 0:
		goto w
	case 1:
		goto D
	case 2:
		goto z
	case 3:
		goto y
	case 4:
		goto G
	case 5:
		goto A
	default:
		goto v
	case 9:
		goto x
	case 10:
		goto F
	}
l:
	if o != 45 {
		k = g
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((W-58)&255) < 246 {
		k = g
		goto c
	}
	goto m
n:
	C = 2
	goto o
p:
	D = r ^ -1 + l
	E = t
	u = A + 1
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = (X - 48) & 255
	if 9 < uint32(F) {
		h = j
		goto d
	}
	v = E*10 + F
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	G = 1
	H = D - G
	if H != 0 {
		D = H
		E = v
		u = u + G
		goto H
	}
	n = v
	goto q
r:
	if n-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - n
	goto s
a:
	return 0
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	J = af - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = ai
	goto u
B:
	Fn11644(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	goto f
C:
	Fn11644(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Q = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), Q)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto I
	}
	R = w
J:
	i = base.I32_trunc_sat_f64_u(R)
	goto f
I:
	R = base.F64_add(base.F64_ceil(w), Q)
	goto J
}
func Fn10519(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = Fn11302(m, aB, O, e)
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
	Fn11795(m, aH)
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
	Fn10540(m, g)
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
	Fn11795(m, ay)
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
	Fn11863(m, 2, 9241943, d)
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
	Fn11643(m, b)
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
	am = Fn11285(m, al, k, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
A:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[57]))
	if ad != 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn11795(m, ag)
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
	Fn11644(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	i = 0
	goto g
z:
	Fn11644(m, b)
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
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, d, ag, b, ah, ai, aj, ak, al, g, l, H, am, I, n, J int32
	var i, j, an, K, ao, ap, L, o, N, p, e, aq, q, r, ar, O int32
	var s, t, u, P, Q, R, v, S, w, x, as, T, at, au, av, aw int32
	var ax, f, ay, az, y, z, aA, U, A, B, C, V, W, X, D, Y int32
	var E, F, aB, Z, aC, aD, aE, aF, c, aa, ab, ac, aG, G, ad, aH int32
	var k, aI, ae, aJ, h, aK, aL, aM, aN int32
	var aO int64
	_ = aj
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ah&10 != 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ai&16 == 0 {
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = al
o:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l+(H|am)<<2)))
	if I == -1 {
		goto p
	}
	n = I + l
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J == b {
		p = n
		goto f
	}
	i = n
	j = J
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if an != H {
		goto e
	}
	if j == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != ao {
		goto e
	}
	ap = Fn27942(m, j+16, b+16, K)
	a = m.M
	if ap == 0 {
		p = i
		goto f
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto r
	}
	o = L + l
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if N != b {
		i = o
		j = N
		goto q
	}
	p = o
f:
	e = p
g:
	if e == 0 {
		goto s
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ax != 12 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, _consts[56]))
	y = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if b == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == aA {
		goto u
	}
v:
	F = 25636024
	switch l2 - 1 {
	case 0:
		goto w
	default:
	case 2, 4:
		c = F
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	if aB&2 != 0 {
		goto x
	}
	Z = 9355702
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	Fn11863(m, 2, 9032320, d+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if l2 != 2 {
		c = F
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	if aD != 0 {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = f
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK))) = h
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 12
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 32
	return aN + 28
c:
	Fn11177(m, l2, l1, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto h
a:
	switch l2 {
	case 0, 3:
		goto z
	default:
		h = c
		goto d
	}
A:
	aE = Fn11284(m, g, b, 25636024)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	h = aE
	goto d
l:
	g = 25636192
	goto o
m:
	aj = Fn10050(m)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto n
	}
b:
	return 0
p:
	e = 0
	goto g
r:
	e = 0
	goto g
s:
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	q = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if b == q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == ar {
		goto B
	}
C:
	x = 25636024
	switch l2 - 1 {
	case 0:
		goto A
	default:
	case 2, 4:
		c = x
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if as&2 != 0 {
		goto D
	}
	T = 9355702
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	Fn11863(m, 2, 9032320, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if l2 != 2 {
		c = x
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	if au != 0 {
		c = x
		goto a
	}
	av = Fn11285(m, g, b, 25636024)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	h = av
	goto d
B:
	O = 16
	s = 0
	if r == s {
		w = s
		goto i
	}
	t = b + O
	u = q + O
	P = r
F:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q == R {
		goto G
	}
	w = Q - R
i:
	if w == 0 {
		goto c
	}
	goto C
G:
	v = 1
	S = P - v
	if S != 0 {
		t = t + v
		u = u + v
		P = S
		goto F
	}
	w = s
	goto i
D:
	T = 9292112
	goto E
t:
	c = f
	goto a
u:
	U = 16
	A = 0
	if z == A {
		E = A
		goto j
	}
	B = b + U
	C = y + U
	V = z
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if W == X {
		goto I
	}
	E = W - X
j:
	if E == 0 {
		goto c
	}
	goto v
I:
	D = 1
	Y = V - D
	if Y != 0 {
		B = B + D
		C = C + D
		V = Y
		goto H
	}
	E = A
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = f
	goto d
x:
	Z = 9292112
	goto y
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa&65280 == 0 {
		k = c
		goto k
	}
	if aa&255 == 10 {
		goto J
	}
	G = c
K:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
	k = G
k:
	aO = *(*int64)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = l0 + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(ae))) = aO
	goto h
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ab + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aG == 0 {
		k = ac
		goto k
	}
	G = ac
	goto K
}
func Fn10615(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn11646(m, g)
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
	Fn9438(m, d)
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
	Fn11795(m, q)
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
	Fn10097(m, t, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		g = 25636024
		goto k
	}
b:
	return 0
g:
	Fn10314(m, f, g, l1, l0)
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
	Fn10096(m, b, o, p, z)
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
	ab = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn9481(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, i, s, t, I, j, u, J, K, b, v, w, L, x int32
	var g, k, N, O, y, P, d, l, Q, R, n, S, T, U, e, V int32
	var W, h, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, o, ag, B int32
	var ah, C, ai, aj, ak, D, al, p, am, E, an, f, ao, q, r, ap int32
	var F, aq, ar, as int32
	var at int64
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + H
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s == 12 {
		goto h
	}
	j = i
	u = s
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + K
	v = u & 255
	if v != 8 {
		goto j
	}
	x = j
k:
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	k = l0 + J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 6 {
		goto l
	}
	y = Fn11646(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = y
	l = y
m:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	n = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l, 5, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch ab {
	case 0:
		goto o
	default:
		z = n
	case 15:
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = z
b:
	if d == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ag == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if al == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ao != 12 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if F&65280 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
f:
	Fn11795(m, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return as + 28
h:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	j = t
	u = I
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
j:
	if v != 10 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto g
	}
	x = w + 8
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	d = 0
	l = O
	goto m
a:
	return 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l, 5, c, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b == e {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, _consts[57]))
	if aa == 0 {
		z = e
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X != 1 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = at
	Fn9481(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10880(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn10483(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	y = Fn9569(m, l, x)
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
	G = Fn9485(m, q)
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
	*(*int32)(unsafe.Add(a, _consts[92])) = k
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
	B = Fn9485(m, (A+n)<<4+48)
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
	K = *(*int32)(unsafe.Add(a, _consts[93]))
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
	O = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[94]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[94])) = t
	aa = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, _consts[89])) = aa
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = P - d
	if u == 16384 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	if 31 < uint32(w) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[96]))
	if u != T {
		goto d
	}
	U = 25637460
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, _consts[95])) = w + 1
	*(*int32)(unsafe.Add(a, _consts[97])) = d
	goto b
o:
	v = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(v) <= 31 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	Q = 25637468
	R = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, _consts[98])) = v + 1
	*(*int32)(unsafe.Add(a, _consts[99])) = d
	goto b
d:
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10971(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(ab))) = 23159960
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
	c = Fn11256(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + af
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	Fn11262(m, c)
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
func Fn11360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn27942(m, h+16, l2+16, x)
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
	S = Fn11352(m, j, b+40, R, b+32)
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
	l = 8513853
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = am
	if ak&1 != 0 {
		goto w
	}
	E = 8604886
x:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if e&4 != 0 {
		goto y
	}
	F = 8905830
z:
	if e&1 != 0 {
		goto A
	}
	G = F
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	Fn11865(m, 64, 8562672, b)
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
	k = 8514335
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
	Fn11865(m, 64, 8498318, b+48)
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
	Fn11865(m, 64, 9030462, b+80)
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
	V = Fn11370(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = Fn9474(m)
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
	Y = Fn11300(m, V, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	Fn11369(m, c, l1, l2)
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
	k = 8477524
	goto e
D:
	k = 8875169
	goto e
E:
	k = 8692568
	goto e
t:
	l = 8476942
	goto d
u:
	l = 8874930
	goto d
v:
	l = 8690490
	goto d
w:
	E = 9355702
	goto x
y:
	F = 8788201
	goto z
A:
	G = 8968932
	goto B
}
func Fn11372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, b, j, P, Q, k, c, l, aM, aN, aO, d, R, aP, S, n int32
	var o, T, aQ, U, aR, V, p, W, q, r, X, Y, Z, aa, ab, aS int32
	var ac, ad, s, t, ae, aT, af, aU, ag, u, ah, v, aV, aW, f, aX int32
	var aY, aZ, a0, a1, ai, a2, aj, ak, al, a3, a4, w, x, a5, am, y int32
	var an, h, i, a6, ao, a7, a8, ap, z, aq, A, B, a9, C, D, ar int32
	var as, E, F, g, ba, bb, bc, bd, e, at, be, au, G, H, av, bf int32
	var aw, bg, ax, I, ay, J, az, aA, aB, aC, aD, bh, bi, aE, bj, aF int32
	var aG, K, L, aH, bk, aI, bl, aJ, N, aK, O, bm, bn, bo int32
	_ = a3
	aL = m.G0
	b = aL - 160
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if j == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P == 0 {
		goto g
	}
	Q = l0 + 16
	k = j + 4
	c = P
	l = l4
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != aO {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if d != aP {
		goto a
	}
	S = R + 16
	if S == Q {
		goto s
	}
	if d == 0 {
		goto h
	}
	n = S
	o = Q
	T = d
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[78]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[78]))))
	if U == V {
		goto u
	}
	q = U - V
i:
	if q != 0 {
		goto a
	}
	base.MemoryCopy(m, b+4, l1, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X&7 != 0 {
		goto v
	}
	Y = r
w:
	Z = Y | X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if r&32 != 0 {
		goto d
	}
	aa = 36
	if Z&aa != aa {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aS == 11 {
		goto x
	}
y:
	Fn11863(m, 128, 8543834, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
d:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn11703(m, aW, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11387(m, l2, aY, f, b+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a0&64 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
a:
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak != 0 {
		k = k + aj
		c = ak
		l = l + aj
		goto r
	}
g:
	if l3 != 0 {
		goto z
	}
A:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a9 == 2 {
		goto B
	}
	C = 92
C:
	if C != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+296))
	if D == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar == 0 {
		goto j
	}
	as = l0 + 16
	E = l4
	F = D + 4
	g = ar
F:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ba != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if bc != bd {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if e != be {
		goto c
	}
	au = at + 16
	if au == as {
		goto G
	}
	if e == 0 {
		goto k
	}
	G = au
	H = as
	av = e
H:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[78]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[78]))))
	if aw == ax {
		goto I
	}
	J = aw - ax
l:
	if J != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA&7 != 0 {
		goto J
	}
	aB = az
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB | aA
c:
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if aD != 0 {
		E = E + aC
		F = F + aC
		g = aD
		goto F
	}
j:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bh&32 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = 36
	if bi&aE != aE {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bj == 11 {
		goto L
	}
M:
	Fn11863(m, 128, 8543834, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
e:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11387(m, l2, bn, l0, b+4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
N:
	m.G0 = b + 160
	return
s:
	q = 0
	goto i
h:
	q = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
u:
	p = 1
	W = T - p
	if W != 0 {
		n = n + p
		o = o + p
		T = W
		goto t
	}
	goto h
v:
	Y = r & -8
	goto w
x:
	ac = ab + 16
	ad = 8487828
	if ac == ad {
		goto O
	}
	s = ac
	t = ad
	ae = 11
P:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[78]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[78]))))
	if af == ag {
		goto Q
	}
	v = af - ag
m:
	if v == 0 {
		goto d
	}
	goto y
O:
	v = 0
	goto m
R:
	v = 0
	goto m
Q:
	u = 1
	ah = ae - u
	if ah != 0 {
		s = s + u
		t = t + u
		ae = ah
		goto P
	}
	goto R
b:
	return
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == 0 {
		goto S
	}
	w = al
T:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	am = *(*int32)(unsafe.Add(a, uint32(x+(a5|w)<<2)))
	if am == -1 {
		goto U
	}
	y = am + x
	an = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if an == l0 {
		A = y
		goto n
	}
	h = y
	i = an
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a6 != w {
		goto f
	}
	if i == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != a7 {
		goto f
	}
	a8 = Fn27942(m, i+16, l0+16, ao)
	a = m.M
	if a8 == 0 {
		A = h
		goto n
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ap == -1 {
		goto W
	}
	z = ap + x
	aq = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aq != l0 {
		h = z
		i = aq
		goto V
	}
	A = z
n:
	B = A
o:
	if B != 0 {
		goto N
	}
	goto A
S:
	a3 = Fn11765(m, l0)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = a4
	goto T
U:
	B = 0
	goto o
W:
	B = 0
	goto o
B:
	C = 156
	goto C
D:
	base.MemoryCopy(m, b+4, l1, C)
	goto E
G:
	J = 0
	goto l
k:
	J = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto l
I:
	I = 1
	ay = av - I
	if ay != 0 {
		G = G + I
		H = H + I
		av = ay
		goto H
	}
	goto k
J:
	aB = az & -8
	goto K
L:
	aF = l0 + 16
	aG = 8487828
	if aF == aG {
		goto X
	}
	K = aF
	L = aG
	aH = 11
Y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[78]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[78]))))
	if aI == aJ {
		goto Z
	}
	O = aI - aJ
p:
	if O == 0 {
		goto e
	}
	goto M
X:
	O = 0
	goto p
q:
	O = 0
	goto p
Z:
	N = 1
	aK = aH - N
	if aK != 0 {
		K = K + N
		L = L + N
		aH = aK
		goto Y
	}
	goto q
	goto q
}
func Fn11538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = 25636660
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if W&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	aa = *(*int32)(unsafe.Add(a, _consts[102]))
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
	c = 25637248
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ae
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
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	aH = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aH - L) >> 4
	i = h
	goto b
c:
	g = k
	goto f
k:
	X = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(e) < uint32(X) {
		goto A
	}
B:
	g = 0
	goto f
A:
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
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
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	ah = *(*int32)(unsafe.Add(a, _consts[106]))
	if B == ah {
		goto D
	}
	l = B
E:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	ak = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ak + 16
	h = j
	goto d
D:
	Fn11217(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[104]))
	l = aj
	goto E
p:
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	al = *(*int32)(unsafe.Add(a, _consts[106]))
	if D == al {
		goto F
	}
	n = D
G:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	ao = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ao + 16
	goto q
F:
	Fn11217(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[104]))
	n = an
	goto G
r:
	F = *(*int32)(unsafe.Add(a, _consts[104]))
	ap = *(*int32)(unsafe.Add(a, _consts[106]))
	if F == ap {
		goto H
	}
	o = F
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	as = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = as + 16
	goto s
H:
	Fn11217(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
	o = ar
	goto I
t:
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	au = *(*int32)(unsafe.Add(a, _consts[106]))
	if G == au {
		goto J
	}
	p = G
K:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(p))) = aL
	ay = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ay + 16
	goto u
J:
	Fn11217(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[104]))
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
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	aC = *(*int32)(unsafe.Add(a, _consts[106]))
	if J == aC {
		goto L
	}
	s = J
M:
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(s))) = aM
	aG = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aG + 16
	goto z
L:
	Fn11217(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[104]))
	s = aE
	goto M
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	i = N
	goto b
}
func Fn11770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, b, G, H, al, am, an, ao, ap, aq, ar, as, e, I, J int32
	var K, h, L, c, d, at, i, N, au, j, O, av, k, P, aw, l int32
	var Q, ax, n, R, ay, S, T, az, o, g, U, aA, V, W, p, aB int32
	var q, aC, r, s, t, X, Y, Z, u, aa, v, ab, ac, aD, ad, ae int32
	var w, aE, x, aF, y, z, A, af, ag, ah, B, ai, C, aj, aG, aH int32
	var aI, aJ, aK, f, ak, aL, D int32
	E = 5381
	if 8 <= uint32(l1) {
		goto l
	}
	L = l1
	c = l0
	d = E
m:
	switch L - 1 {
	case 0:
		S = c
		T = d
		goto a
	case 1:
		n = c
		R = d
		goto b
	case 2:
		l = c
		Q = d
		goto c
	case 3:
		k = c
		P = d
		goto d
	case 4:
		j = c
		O = d
		goto e
	case 5:
		i = c
		N = d
		goto f
	case 6:
		goto n
	default:
		o = d
	}
o:
	g = o | -2147483648
	U = *(*int32)(unsafe.Add(a, _consts[107]))
	aA = *(*int32)(unsafe.Add(a, _consts[108]))
	V = *(*int32)(unsafe.Add(a, uint32(U+(o|aA)<<2)))
	if V != -1 {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, _consts[109]))
	aD = *(*int32)(unsafe.Add(a, _consts[110]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(aD|g)<<2)))
	if ad != -1 {
		goto r
	}
s:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aG == 1 {
		goto t
	}
	aJ = Fn9488(m, l1, 1, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto u
	}
	f = aJ
v:
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ak = f + 16
	if l1 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ak))) = uint8(aL)
	D = f
g:
	return D
l:
	F = l1
	b = l0
	G = E
z:
	H = 7
	al = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	I = al + (am+(an+(ao+(ap+(aq+(ar+(as+G*e)*e)*e)*e)*e)*e)*e)*e
	J = 8
	K = b + J
	h = F - J
	if uint32(H) < uint32(h) {
		F = h
		b = K
		G = I
		goto z
	}
	L = h
	c = K
	d = I
	goto m
a:
	az = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	o = az + T*33
	goto o
b:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	S = n + 1
	T = ay + R*33
	goto a
c:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	R = ax + Q*33
	goto b
d:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	Q = aw + P*33
	goto c
e:
	av = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	P = av + O*33
	goto d
f:
	au = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	O = au + N*33
	goto e
n:
	at = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	N = at + d*33
	goto f
p:
	W = V
A:
	p = W + U
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aB != g {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aC != l1 {
		goto h
	}
	r = 0
	if l1 == r {
		v = r
		goto i
	}
	s = q + 16
	t = l0
	X = l1
B:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Y == Z {
		goto C
	}
	v = Y - Z
i:
	if v == 0 {
		D = q
		goto g
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ab != -1 {
		W = ab
		goto A
	}
	goto q
C:
	u = 1
	aa = X - u
	if aa != 0 {
		s = s + u
		t = t + u
		X = aa
		goto B
	}
	v = r
	goto i
r:
	ae = ad
D:
	w = ae + ac
	aE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aE != g {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aF != l1 {
		goto j
	}
	y = 0
	if l1 == y {
		C = y
		goto k
	}
	z = x + 16
	A = l0
	af = l1
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag == ah {
		goto F
	}
	C = ag - ah
k:
	if C == 0 {
		D = x
		goto g
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aj != -1 {
		ae = aj
		goto D
	}
	goto s
F:
	B = 1
	ai = af - B
	if ai != 0 {
		z = z + B
		A = A + B
		af = ai
		goto E
	}
	C = y
	goto k
t:
	aH = Fn9499(m, l1, 1, 24)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		f = aH
		goto v
	}
u:
	return 0
w:
	return 0
x:
	base.MemoryCopy(m, ak, l0, l1)
	goto y
}
func Fn12103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, l, n, d, e, z, A, o, p, q, r, B, C, D, E int32
	var s, k, t, F, G, H, I, u, v, J, K, L, h, N, O, P int32
	var w, Q, x, R, y, S, T, U, V, W, c int32
	var i, j, f int64
	g = m.G0
	b = g + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l-8)))
	d = l0 + n
	e = *(*int32)(unsafe.Add(a, uint32(l-4)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if z == A {
		goto d
	}
	if l3 < 0 {
		goto c
	}
	k = l0 - l3
	if k < d {
		goto c
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, g+-60, d, d, 1, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I != 0 {
		c = k
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+51)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = f
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32))(m, e, g+-60, d, v, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	h = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch N {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = h
	}
a:
	m.G0 = b - -64
	return c
d:
	o = 0
	if o <= l3 {
		goto g
	}
	if l3 == -2 {
		c = o
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = i
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, g+-60, d, d, 1, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == 1 {
		goto h
	}
	s = 0
i:
	c = s
	goto a
g:
	p = 0
	if n == p-l3 {
		goto j
	}
	q = p
k:
	c = q
	goto a
j:
	q = d
	goto k
b:
	return 0
h:
	s = d
	goto i
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 1 {
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = W
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 1 {
		goto n
	}
	w = 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q == 1 {
		goto p
	}
	x = 0
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R == 1 {
		goto r
	}
	y = 0
s:
	c = y
	goto a
n:
	w = O
	goto o
p:
	x = w
	goto q
r:
	y = x
	goto s
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if T != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 1 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V != 1 {
		c = h
		goto a
	}
	goto m
t:
	c = h
	goto a
u:
	c = h
	goto a
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, e, I, J, K, o, j, L, p, q, r, b, s, N, O, t int32
	var u, v, P, Q, R, S, T, w, U, V, W, x, i, y, z, X int32
	var Y, Z, f, aa, ab, ac, A, k, c, ad, d, ae, af, ag, B, l int32
	var ah, ai, g, aj, ak, al, C, n, D, h, am, E, an, ao, ap, F int32
	var aq, ar, as, G, at, au, av, aw, ax, ay, az int32
	_ = ah
	if l1 == 0 {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[112]))))
	if H == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if I < 0 {
		goto p
	}
	K = Fn27882(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == 0 {
		j = o
		goto e
	}
	Fn27883(m, e)
	a = m.M
	j = o
e:
	if int32(uint32(j)>>5)&1 != 0 {
		goto q
	}
	if l2 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113])))
	if L == 0 {
		goto r
	}
	d = e
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ae < 0 {
		goto t
	}
	ag = Fn27882(m, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		l = B
		goto f
	}
	Fn27883(m, d)
	a = m.M
	l = B
f:
	if int32(uint32(l)>>5)&1 != 0 {
		goto c
	}
	ah = Fn27888(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aj < 0 {
		goto u
	}
	al = Fn27882(m, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		n = C
		goto g
	}
	Fn27883(m, g)
	a = m.M
	n = C
g:
	if int32(uint32(n)>>5)&1 == 0 {
		goto c
	}
	if l0 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -6
	return
h:
	return
n:
	if l0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
o:
	if l0 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -1
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto y
p:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	j = J
	goto e
q:
	if l0 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -6
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	goto A
c:
	if l0 != 0 {
		goto B
	}
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = D
	h = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[114])))
	if h == D {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != l1+5012 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E != 0 {
		goto D
	}
E:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if F != 0 {
		goto F
	}
G:
	G = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if G != 0 {
		goto H
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[114])))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[ay].(func(*base.Module, int32, int32))(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	Fn27978(m, l1)
	a = m.M
	goto h
r:
	p = l1 + 4
	q = l1 + 5012
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117]))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))) = 5000
	r = -2
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[114])))
	if b == 0 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != q {
		c = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch N - 1 {
	case 0, 2:
		goto J
	case 1:
		goto K
	case 3:
		goto L
	default:
		c = 0
	}
b:
	if l0 != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = c
	return
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = ad
	goto s
k:
	if i == 0 {
		goto I
	}
	goto O
J:
	c = -1
	goto b
l:
	v = -1
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if u != P {
		c = v
		goto b
	}
	Q = Fn12121(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = v
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 0 {
		i = 0
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(T) <= 255 {
		goto P
	}
Q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < W {
		i = 0
		goto d
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118])))
	if 4999 < uint32(y) {
		goto k
	}
	z = 5000 - y
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn27911(m, p, 1, z, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == z {
		goto R
	}
S:
	if l0 != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = -6
	return
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = t
	goto l
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = O
	goto l
a:
	return
P:
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w < U {
		i = w
		goto d
	}
	goto Q
R:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aa < 0 {
		goto V
	}
	ac = Fn27882(m, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		k = A
		goto m
	}
	Fn27883(m, f)
	a = m.M
	k = A
m:
	if int32(uint32(k)>>5)&1 == 0 {
		goto k
	}
	goto S
V:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ab
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	goto U
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto N
t:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	l = af
	goto f
u:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	n = ak
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[ao].(func(*base.Module, int32, int32))(m, an, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto E
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[ar].(func(*base.Module, int32, int32))(m, aq, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto G
H:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	m.T0[au].(func(*base.Module, int32, int32))(m, at, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn12465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, c, n, B, o, C, p, R, g, D, q, r, E, s, S int32
	var h, F, t, u, G, v, T, i, H, w, x, I, y, U, z, J int32
	var A, d, e, j, k, K, V, L, N, W, O, X, f, b, l, Y int32
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto k
	}
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	if 4 < uint32(l1) {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if int32(1)<<(uint(n)%32)&394 != 0 {
		goto l
	}
	B = 0
m:
	if B != 0 {
		d = l0
		e = l1
		j = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 8 < uint32(C) {
		goto e
	}
	if int32(1)<<(uint(C)%32)&394 != 0 {
		g = o
		goto n
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if R != 1 {
		b = c
		goto a
	}
	g = p
n:
	D = l1 + 1
	if D == 5 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 8 < uint32(q) {
		goto f
	}
	if int32(1)<<(uint(q)%32)&394 == 0 {
		goto f
	}
	d = g
	e = D
	j = q
b:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if k != 65535 {
		goto o
	}
	switch j - 1 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N != 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if O == 0 {
		goto s
	}
	X = Fn12465(m, O, e+1)
	a = m.M
	f = X
d:
	if f == 65535 {
		goto t
	}
	if f != -1 {
		b = f
		goto a
	}
	l = k
c:
	Y = m.G0
	m.G0 = Y + 32
	return l
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = b
	goto c
l:
	B = base.B2i32(uint32(n) <= 8)
	goto m
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if r == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 8 < uint32(E) {
		goto h
	}
	if int32(1)<<(uint(E)%32)&394 != 0 {
		h = r
		goto u
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s == 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if S != 1 {
		b = c
		goto a
	}
	h = s
u:
	F = l1 + 2
	if F == 5 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 < uint32(t) {
		goto v
	}
	if int32(1)<<(uint(t)%32)&394 != 0 {
		d = h
		e = F
		j = t
		goto b
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if u == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 8 < uint32(G) {
		goto i
	}
	if int32(1)<<(uint(G)%32)&394 != 0 {
		i = u
		goto w
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v == 0 {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if T != 1 {
		b = c
		goto a
	}
	i = v
w:
	H = l1 + 3
	if H == 5 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 8 < uint32(w) {
		goto x
	}
	if int32(1)<<(uint(w)%32)&394 != 0 {
		d = i
		e = H
		j = w
		goto b
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if x == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 8 < uint32(I) {
		goto j
	}
	if int32(1)<<(uint(I)%32)&394 != 0 {
		z = x
		goto y
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if y == 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if U != 1 {
		b = c
		goto a
	}
	z = y
y:
	J = l1 + 4
	if J == 5 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 8 < uint32(A) {
		b = c
		goto a
	}
	if int32(1)<<(uint(A)%32)&394 == 0 {
		b = c
		goto a
	}
	d = z
	e = J
	j = A
	goto b
o:
	l = k
	goto c
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if L != 0 {
		f = L
		goto d
	}
	goto g
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K == 0 {
		goto g
	}
	V = Fn12465(m, K, e+1)
	a = m.M
	f = V
	goto d
r:
	W = Fn12465(m, N, e+1)
	a = m.M
	f = W
	goto d
s:
	l = k
	goto c
t:
	l = k
	goto c
}
func Fn12870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, W, g, y, z, h, X, A, l, B, n, o, p, C, D, E int32
	var c, F, i, G, H, Y, Z, aa, d, ab, I, ac, J, ad, K, ae int32
	var af, b, ag, ah, L, N, q, r, O, s, ai, t, aj, P, ak, Q int32
	var al, am, an, ao, ap, u, aq, R, ar, S, as, at, au, j, T, av int32
	var U, v, w, V, x, f int32
	var k int64
	e = 0
	W = m.G0
	g = W - 80
	m.G0 = g
	if l1 == e {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B == 0 {
		goto i
	}
	n = g
	o = e
	p = B
j:
	if uint32(o) <= 19 {
		goto k
	}
l:
	C = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if D != 0 {
		n = n + 4
		o = C
		p = D
		goto j
	}
	E = C
m:
	c = E
	F = 0
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G <= 0 {
		goto c
	}
	H = G - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+H<<2)))
	b = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if l1 == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ah
	N = l1
q:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if c == q {
		x = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c <= ao {
		j = r
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[120]))
	u = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, r, c<<2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	j = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if uint32(c) <= 19 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if U != 0 {
		goto u
	}
f:
	x = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	f = b
b:
	m.G0 = g + 80
	return f
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto g
	}
	h = z
v:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X == 1 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if A != 0 {
		h = A
		goto v
	}
g:
	l = 0
x:
	if l == 0 {
		f = e
		goto b
	}
	c = e
	F = l
	goto n
w:
	l = h
	goto x
i:
	E = e
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	goto l
c:
	aa = *(*int32)(unsafe.Add(a, _consts[121]))
	d = m.T0[aa].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	b = d
	goto o
a:
	return 0
y:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto z
	}
	J = 0
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad + 1
	K = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, I, J, ae, 19, K)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = K
	goto b
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = ac
	goto A
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = F
	N = ag
	goto q
r:
	O = 4
	if uint32(c) <= uint32(O) {
		goto B
	}
	s = c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	ai = *(*int32)(unsafe.Add(a, _consts[121]))
	t = m.T0[ai].(func(*base.Module, int32) int32)(m, s<<2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t != 0 {
		j = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		goto D
	}
	Q = 0
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, P, Q, am, 19, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = b
	goto b
B:
	s = O
	goto C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = ak
	goto E
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 0 {
		goto F
	}
	S = 0
G:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, R, S, at, 19, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = b
	goto b
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = ar
	goto G
t:
	T = c << 2
	if T != 0 {
		goto H
	}
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = av
	goto d
H:
	base.MemoryCopy(m, j, g, T)
	goto I
u:
	v = U
	w = j
J:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	V = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if V != 0 {
		v = V
		w = w + 4
		goto J
	}
	goto f
	goto f
}
func Fn12992(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, u, v, w, x, h, y, z, o, c, A, B, C, p, f int32
	var D, q, E, i, F, G, H, I, J, K, r, s, L, j, N, k int32
	var O, P, Q, R, S, T, U, V, W, X, Y, l, Z, aa, t, d int32
	var ab, ac, ad, ae, af, e, n, ag, ah, ai, aj, ak, al, am int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b < g {
		goto g
	}
	if b <= g {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	if j != 0 {
		goto i
	}
c:
	N = *(*int32)(unsafe.Add(a, _consts[121]))
	k = m.T0[N].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, Q, R, S, 17, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	Fn12927(m, l0, 8698559, 9253895)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return -1
g:
	u = Fn12622(m, 9297755)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn12636(m, u, 8918043)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = Fn12636(m, w, 9343065)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch z - 1 {
	case 0:
		goto k
	case 1:
		o = 1818
		goto d
	default:
	}
l:
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[B].(func(*base.Module, int32))(m, h)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return 0
d:
	c = 0
	Fn12930(m, l0, 2, o, c, c, h, 8639132, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto l
k:
	o = 3069
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, ai, aj, ak, 17, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	n = 0
	base.MemoryFill(m, e+4, n, int32(80))
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ag
	return n
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ae+af<<2))) = k
	e = k
	goto e
i:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 0 {
		e = j
		goto e
	}
	V = Fn12622(m, 9297755)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn12636(m, V, 8918690)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = Fn12636(m, X, 9343065)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aa - 1 {
	case 0:
		goto n
	case 1:
		t = 1818
		goto f
	default:
	}
o:
	if l == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[ac].(func(*base.Module, int32))(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	if b <= 0 {
		goto p
	}
	if 536870911 < uint32(b) {
		goto m
	}
	p = 1
	f = int32(uint32(b+p)>>(uint(p)%32)) + b
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = f << 2
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	i = m.T0[E].(func(*base.Module, int32, int32) int32)(m, D, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = i
	if f <= b {
		goto c
	}
	r = b << 2
	s = q - r
	if s == 0 {
		goto c
	}
	base.MemoryFill(m, r+i, int32(0), s)
	goto c
p:
	f = 10
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, H, I, J, 17, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	d = 0
	Fn12930(m, l0, 2, t, d, d, l, 8639132, d, d, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
n:
	t = 3069
	goto f
}
func Fn13239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, J, c, K, g, L, t, N, O, u, v, w, P, x, y, n int32
	var z, o, Q, p, A, B, R, C, q, S, h, T, U, V, W, X int32
	var D, E, Y, F, e, d, Z, aa, G, ab, b, ac, i, ad, ae, af int32
	var j, ag, ah, ai int32
	var r, H, aj, ak, al, s, I, k float64
	var f int64
	l = 0
	r = float64(0)
	J = m.G0
	c = J - 48
	m.G0 = c
	if l0 == l {
		goto b
	}
	if l1 != 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	switch N - 1 {
	case 0, 8:
		goto j
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+32)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	u = 1
	v = g - u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != u {
		goto k
	}
	x = l
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	y = w + v<<2
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == z {
		k = r
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q <= 0 {
		k = r
		goto e
	}
	p = 0
	A = o
	H = r
	B = l
m:
	R = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if C == 0 {
		goto n
	}
	q = Fn12456(m, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	al = Fn13170(m, q)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[W].(func(*base.Module, int32))(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = al
f:
	I = base.F64_add(H, s)
	D = B + 1
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < Y {
		p = p + 4
		A = E
		H = I
		B = D
		goto m
	}
	k = I
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)+200))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa - 1
	j = d
d:
	Fn13167(m, l0, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ah, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(w+g<<2-8)))
	x = P
	goto l
n:
	aj = *(*float64)(unsafe.Add(a, _consts[122]))
	s = aj
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto p
	}
q:
	ak = *(*float64)(unsafe.Add(a, _consts[122]))
	s = ak
	goto f
p:
	T = *(*int32)(unsafe.Add(a, uint32(h)+132))
	U = *(*int32)(unsafe.Add(a, uint32(h)+128))
	Fn12202(m, T, 0, U, 12, h+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
c:
	G = 0
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[ab].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		j = G
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+132))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12202(m, ad, 0, ae, 12, i+136)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = G
	goto d
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	j = b
	goto d
}
func Fn13989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13355(m, l0)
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
	V = Fn13597(m, l, U)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8988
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
	Fn13321(m, l0)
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
	Fn13928(m, l0, 0)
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
	Fn13928(m, l0, 1)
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
	D = Fn13473(m, l0)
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
	Fn14433(m, B)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
		goto t
	}
a:
	return 0
u:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1445, 8841521)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 786691, f, f)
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
	Fn13512(m, l0, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8987
	goto n
d:
	Fn13512(m, l0, 1)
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
	Fn13928(m, l0, 0)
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
func Fn14670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, e, h, B, d1, d2, bo, d3, c, K, L, d4, d5, v, w, f int32
	var as, bp, at, bq, C, D, br, bs, au, bt, bu, av, bv, bw, bx, by int32
	var bz, N, d6, bA, aw, bB, ax, bC, ay, bD, bE, bF, bG, bH, O, bI int32
	var d7, P, bJ, bK, az, aA, Q, bL, bM, d8, R, bN, bO, d9, S, bP int32
	var bQ, bR, bS, E, bT, ea, T, bU, aB, aC, U, bV, bW, eb, V, bX int32
	var bY, ec, W, bZ, b0, b1, i, b2, ed, ee, ef, aD, eg, d, b3, X int32
	var Y, eh, ei, x, y, g, aE, b4, aF, b5, F, G, b6, b7, aG, b8 int32
	var b9, aH, ca, cb, cc, cd, ce, Z, ej, cf, aI, cg, aJ, ch, aK, ci int32
	var cj, ck, cl, cm, aa, cn, ek, ab, co, cp, aL, aM, ac, cq, cr, el int32
	var ad, cs, ct, em, ae, cu, cv, cw, cx, H, cy, en, af, cz, aN, aO int32
	var ag, cA, cB, eo, ah, cC, cD, ep, ai, cE, cF, cG, j, aP, cH, eq int32
	var er, es, et, k, eu, ev, ew, ex, ey, ez, b, cI, cJ, cK, cL, cM int32
	var cN, cO, l, n, o, cP, aQ, cQ, cR, cS, cT, aj, cU, aR, cV, aS int32
	var cW, aT, cX, aU, cY, aV, cZ, I, aW, aX, aY, aZ, p, c0, c1, c2 int32
	var c3, c4, c5, a0, c6, ak, al, am, a1, c7, c8, c9, da, a2, db, dc int32
	var dd, de, df, a3, dg, a4, dh, di, q, r, s, dj, a5, dk, dl, dm int32
	var dn, an, do, a6, dp, a7, dq, a8, dr, a9, ds, ba, dt, J, bb, bc int32
	var bd, be, t, du, dv, dw, dx, dy, dz, bf, dA, ao, ap, aq, bg, dB int32
	var dC, dD, dE, bh, dF, dG, dH, dI, dJ, bi, dK, bj, u, eA, eB, eC int32
	var eD, eE, eF, dL, eG, ar, bk, eH, dM, bl, z, bm, bn int32
	var dN, eI, dO, eJ, dP, dQ, eK, dR, eL, A, dS, eM, dT, dU, eN, dV int64
	var dW, eO, dX, eP, dY, dZ int64
	_ = d2
	d0 = m.G0
	e = d0 - 48
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(d1 != 0) == 0 {
		goto j
	}
k:
	ed = Fn14384(m, l0, l1, 23367616, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto d
	}
	z = ed
c:
	m.G0 = e + 48
	return z
l:
	ef = 23367616
	aD = 0
	eg = m.G0
	d = eg - 16
	if l1 != 0 {
		goto m
	}
	b3 = aD
n:
	if b3 == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, _consts[123]))
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if eh&4 == 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x < y {
		goto r
	}
	g = y
s:
	if g <= 0 {
		aa = aD
		goto t
	}
	aE = Y
	b4 = aD
	aF = X
	b5 = g
u:
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = *(*int32)(unsafe.Add(a, uint32(aF)))
	b6 = F ^ G
	b7 = 31
	aG = (F - G ^ G | b6 ^ F) >> (uint(b7) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	b8 = -1
	b9 = aG ^ b8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b9
	aH = (G ^ (F ^ (G - F) | b6)) >> (uint(b7) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	ca = aH ^ b8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	cb = 1
	cc = ca&(aG|b4&b9) | aH&cb
	cd = 4
	ce = b5 - cb
	if ce != 0 {
		aE = aE + cd
		b4 = cc
		aF = aF + cd
		b5 = ce
		goto u
	}
	aa = cc
t:
	if x <= y {
		H = aa
		goto e
	}
	cn = x - g
	if cn&1 != 0 {
		goto v
	}
	aL = aa
	aM = g
w:
	if cn == 1 {
		H = aL
		goto e
	}
	ac = Y + aM<<2
	cq = x - aM
	cr = aL
x:
	el = *(*int32)(unsafe.Add(a, uint32(ac)))
	if el != 0 {
		goto y
	}
	ad = -1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	cs = -1
	ct = ad ^ cs
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ct
	em = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if em != 0 {
		goto A
	}
	ae = cs
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	cu = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu
	cv = 1
	cw = cu&cv | ae&(ct&cv|cr&ad)
	cx = cq - 2
	if cx != 0 {
		ac = ac + 8
		cq = cx
		cr = cw
		goto x
	}
	H = cw
e:
	if y <= x {
		j = H
		goto a
	}
	cy = y - g
	if cy&1 != 0 {
		goto C
	}
	aN = H
	aO = g
D:
	if cy == 1 {
		j = aN
		goto a
	}
	ag = X + aO<<2
	cA = y - aO
	cB = aN
E:
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eo != 0 {
		goto F
	}
	ah = -1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cC = -1
	cD = ah ^ cC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD
	ep = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ep != 0 {
		goto H
	}
	ai = cC
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	cE = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cE
	cF = cE | ai&(cD|cB&ah)
	cG = cA - 2
	if cG != 0 {
		ag = ag + 8
		cA = cG
		cB = cF
		goto E
	}
	j = cF
a:
	aP = j
J:
	if aP == 0 {
		goto K
	}
	if 0 < aP {
		goto L
	}
	if l0 != l1 {
		goto M
	}
	b = h
N:
	if 7 <= B {
		goto O
	}
P:
	cK = 6
	if B <= cK {
		goto Q
	}
	cL = B
R:
	cM = cL << 2
	cN = 48 - cM
	if cN == 0 {
		goto f
	}
	base.MemoryFill(m, cM+e, int32(0), cN)
f:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+40)))
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	dO = dN + eI
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	dP = dO + eJ
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(dP)
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+44)))
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	dR = dQ + eK
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	A = 32
	dS = dR + eL + int64(uint64(dP)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(dS)
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+32)))
	dU = dO + eM + int64(uint64(dS)>>(uint(A)%64)) + dT
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(dU)
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	dW = dR + eN + dV + int64(uint64(dU)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(dW)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dX = eO + (dN + dT) + int64(uint64(dW)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(dX)
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dY = eP + (dV + dQ) + int64(uint64(dX)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(dY)
	cO = 1
	dZ = int64(uint64(dY) >> (uint(A) % 64))
	if dZ != 0 {
		goto S
	}
	dh = cO
T:
	if dh&1 != 0 {
		goto U
	}
	di = e
V:
	q = e
	r = b
	s = 23367792
	dj = 6
	a5 = 0
W:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	dl = dk - a5
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dl - dm
	if uint32(dk) < uint32(a5) {
		goto X
	}
	dn = 0
Y:
	an = 4
	do = *(*int32)(unsafe.Add(a, uint32(r+an)))
	a6 = dn - base.B2i32(uint32(dl) < uint32(dm)) + do
	dp = *(*int32)(unsafe.Add(a, uint32(s+an)))
	*(*int32)(unsafe.Add(a, uint32(q+4))) = a6 - dp
	a7 = 8
	dq = *(*int32)(unsafe.Add(a, uint32(r+a7)))
	a8 = dq - base.B2i32(uint32(a6) < uint32(dp)) - base.B2i32(uint32(do) < uint32(a6))
	dr = *(*int32)(unsafe.Add(a, uint32(s+a7)))
	*(*int32)(unsafe.Add(a, uint32(q+a7))) = a8 - dr
	a9 = 12
	ds = *(*int32)(unsafe.Add(a, uint32(r+a9)))
	ba = ds - base.B2i32(uint32(a8) < uint32(dr)) - base.B2i32(uint32(dq) < uint32(a8))
	dt = *(*int32)(unsafe.Add(a, uint32(s+a9)))
	*(*int32)(unsafe.Add(a, uint32(q+a9))) = ba - dt
	J = base.B2i32(uint32(ba) < uint32(dt)) + base.B2i32(uint32(ds) < uint32(ba))
	bb = 16
	bc = q + bb
	bd = s + bb
	be = r + bb
	t = dj - an
	if uint32(an) <= uint32(t) {
		q = bc
		r = be
		s = bd
		dj = t
		a5 = J
		goto W
	}
	if t == 0 {
		bj = J
		goto g
	}
	if t&1 != 0 {
		goto Z
	}
	dx = bc
	dy = be
	dz = bd
	bf = J
	dA = t
aa:
	if t == 1 {
		bj = bf
		goto g
	}
	ao = dx
	ap = dy
	aq = dz
	bg = bf
	dB = dA
ab:
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	dD = dC - bg
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dD - dE
	bh = 4
	dF = *(*int32)(unsafe.Add(a, uint32(ap+bh)))
	dG = base.B2i32(uint32(dD) < uint32(dE)) + base.B2i32(uint32(dC) < uint32(bg))
	dH = dF - dG
	dI = *(*int32)(unsafe.Add(a, uint32(aq+bh)))
	*(*int32)(unsafe.Add(a, uint32(ao+bh))) = dH - dI
	dJ = base.B2i32(uint32(dH) < uint32(dI)) + base.B2i32(uint32(dF) < uint32(dG))
	bi = 8
	dK = dB - 2
	if dK != 0 {
		ao = ao + bi
		ap = ap + bi
		aq = aq + bi
		bg = dJ
		dB = dK
		goto ab
	}
	bj = dJ
g:
	if bj != 0 {
		goto ac
	}
	u = e
ad:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eF
	dL = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dL
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = dL
	bk = eG + 24 - 4
ae:
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if eH != 0 {
		bl = ar
		goto af
	}
	dM = 1
	if dM < ar {
		ar = ar - dM
		bk = bk - 4
		goto ae
	}
	bl = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	if bl == 0 {
		goto ag
	}
ah:
	z = cO
	goto c
j:
	d2 = 23367716
	bo = 0
	d3 = m.G0
	c = d3 - 16
	if l1 == 0 {
		goto ai
	}
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d4&4 == 0 {
		goto aj
	}
ak:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, _consts[127]))
	if v < w {
		goto al
	}
	f = w
am:
	if f <= 0 {
		O = bo
		goto an
	}
	as = L
	bp = bo
	at = K
	bq = f
ao:
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	br = C ^ D
	bs = 31
	au = (C - D ^ D | br ^ C) >> (uint(bs) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	bt = -1
	bu = au ^ bt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	av = (D ^ (C ^ (D - C) | br)) >> (uint(bs) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	bv = av ^ bt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = 1
	bx = bv&(au|bp&bu) | av&bw
	by = 4
	bz = bq - bw
	if bz != 0 {
		as = as + by
		bp = bx
		at = at + by
		bq = bz
		goto ao
	}
	O = bx
an:
	if v <= w {
		E = O
		goto h
	}
	bI = v - f
	if bI&1 != 0 {
		goto ap
	}
	az = O
	aA = f
aq:
	if bI == 1 {
		E = az
		goto h
	}
	Q = L + aA<<2
	bL = v - aA
	bM = az
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d8 != 0 {
		goto as
	}
	R = -1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	bN = -1
	bO = R ^ bN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bO
	d9 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if d9 != 0 {
		goto au
	}
	S = bN
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	bP = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	bQ = 1
	bR = bP&bQ | S&(bO&bQ|bM&R)
	bS = bL - 2
	if bS != 0 {
		Q = Q + 8
		bL = bS
		bM = bR
		goto ar
	}
	E = bR
h:
	if w <= v {
		i = E
		goto b
	}
	bT = w - f
	if bT&1 != 0 {
		goto aw
	}
	aB = E
	aC = f
ax:
	if bT == 1 {
		i = aB
		goto b
	}
	U = K + aC<<2
	bV = w - aC
	bW = aB
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(U)))
	if eb != 0 {
		goto az
	}
	V = -1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	bX = -1
	bY = V ^ bX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	ec = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if ec != 0 {
		goto aB
	}
	W = bX
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	bZ = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	b0 = bZ | W&(bY|bW&V)
	b1 = bV - 2
	if b1 != 0 {
		U = U + 8
		bV = b1
		bW = b0
		goto ay
	}
	i = b0
b:
	b2 = i
aD:
	if b2 < 0 {
		goto l
	}
	goto k
ai:
	b2 = 0 - base.B2i32(l1 == 0)
	goto aD
aE:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, _consts[127]))
	bA = N - d6
	if bA != 0 {
		i = bA
		goto b
	}
	aw = 0
	if N <= aw {
		i = aw
		goto b
	}
	bB = N<<2 - 4
	ax = bB + K
	bC = N + 1
	ay = L + bB
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bD == bE {
		goto aG
	}
	if uint32(bE) < uint32(bD) {
		goto aH
	}
	bH = -1
aI:
	i = bH
	goto b
aj:
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if d5&4 == 0 {
		goto aE
	}
	goto ak
al:
	f = v
	goto am
aG:
	bF = 4
	bG = bC - 1
	if 2 <= bG {
		ax = ax - bF
		bC = bG
		ay = ay - bF
		goto aF
	}
	i = aw
	goto b
aH:
	bH = 1
	goto aI
ap:
	d7 = *(*int32)(unsafe.Add(a, uint32(L+f<<2)))
	if d7 != 0 {
		goto aJ
	}
	P = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	bJ = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	bK = 1
	az = bJ&bK | P&O
	aA = f + bK
	goto aq
aJ:
	P = 0
	goto aK
as:
	R = 0
	goto at
au:
	S = 0
	goto av
aw:
	ea = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	if ea != 0 {
		goto aL
	}
	T = -1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bU = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	aB = bU | T&E
	aC = f + 1
	goto ax
aL:
	T = 0
	goto aM
az:
	V = 0
	goto aA
aB:
	W = 0
	goto aC
d:
	return 0
m:
	b3 = ef
	goto n
o:
	aP = base.B2i32(l1 == 0) - 0
	goto J
aN:
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = Z - ej
	if cf != 0 {
		j = cf
		goto a
	}
	aI = 0
	if Z <= aI {
		j = aI
		goto a
	}
	cg = Z<<2 - 4
	aJ = cg + X
	ch = Z + 1
	aK = Y + cg
aO:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ci == cj {
		goto aP
	}
	if uint32(cj) < uint32(ci) {
		goto aQ
	}
	cm = -1
aR:
	j = cm
	goto a
p:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ei&4 == 0 {
		goto aN
	}
	goto q
r:
	g = x
	goto s
aP:
	ck = 4
	cl = ch - 1
	if 2 <= cl {
		aJ = aJ - ck
		ch = cl
		aK = aK - ck
		goto aO
	}
	j = aI
	goto a
aQ:
	cm = 1
	goto aR
v:
	ek = *(*int32)(unsafe.Add(a, uint32(Y+g<<2)))
	if ek != 0 {
		goto aS
	}
	ab = -1
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	co = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	cp = 1
	aL = co&cp | ab&aa
	aM = g + cp
	goto w
aS:
	ab = 0
	goto aT
y:
	ad = 0
	goto z
A:
	ae = 0
	goto B
C:
	en = *(*int32)(unsafe.Add(a, uint32(X+g<<2)))
	if en != 0 {
		goto aU
	}
	af = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	cz = af ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cz
	aN = cz | af&H
	aO = g + 1
	goto D
aU:
	af = 0
	goto aV
F:
	ah = 0
	goto G
H:
	ai = 0
	goto I
K:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cH
	z = 1
	goto c
L:
	if l0 == l1 {
		z = 1
		goto c
	}
	eq = Fn14344(m, l0, l1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto d
	}
	z = base.B2i32(eq != 0)
	goto c
M:
	es = Fn14345(m, l0, 6)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto d
	}
	if es != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		eu = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(k))) = eu
		ev = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = ev
		ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = ew
		ex = *(*int32)(unsafe.Add(a, uint32(h)+12))
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = ex
		ey = *(*int32)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = ey
		ez = *(*int32)(unsafe.Add(a, uint32(h)+20))
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = ez
		b = k
		goto N
	}
	z = 0
	goto c
O:
	cI = B<<2 - 24
	if cI != 0 {
		goto aW
	}
aX:
	if 11 < uint32(B) {
		goto f
	}
	goto P
aW:
	cJ = 24
	base.MemoryCopy(m, e+cJ, h+cJ, cI)
	goto aX
Q:
	cL = cK
	goto R
S:
	l = b
	n = b
	o = base.I32_wrap_i64(dZ)*24 + 23367768
	cP = 6
	aQ = 0
aY:
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	cR = cQ - aQ
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cR - cS
	if uint32(cQ) < uint32(aQ) {
		goto aZ
	}
	cT = 0
a0:
	aj = 4
	cU = *(*int32)(unsafe.Add(a, uint32(n+aj)))
	aR = cT - base.B2i32(uint32(cR) < uint32(cS)) + cU
	cV = *(*int32)(unsafe.Add(a, uint32(o+aj)))
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aR - cV
	aS = 8
	cW = *(*int32)(unsafe.Add(a, uint32(n+aS)))
	aT = cW - base.B2i32(uint32(aR) < uint32(cV)) - base.B2i32(uint32(cU) < uint32(aR))
	cX = *(*int32)(unsafe.Add(a, uint32(o+aS)))
	*(*int32)(unsafe.Add(a, uint32(l+aS))) = aT - cX
	aU = 12
	cY = *(*int32)(unsafe.Add(a, uint32(n+aU)))
	aV = cY - base.B2i32(uint32(aT) < uint32(cX)) - base.B2i32(uint32(cW) < uint32(aT))
	cZ = *(*int32)(unsafe.Add(a, uint32(o+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+aU))) = aV - cZ
	I = base.B2i32(uint32(aV) < uint32(cZ)) + base.B2i32(uint32(cY) < uint32(aV))
	aW = 16
	aX = l + aW
	aY = o + aW
	aZ = n + aW
	p = cP - aj
	if uint32(aj) <= uint32(p) {
		l = aX
		n = aZ
		o = aY
		cP = p
		aQ = I
		goto aY
	}
	if p == 0 {
		a4 = I
		goto i
	}
	if p&1 != 0 {
		goto a1
	}
	c3 = aX
	c4 = aZ
	c5 = aY
	a0 = I
	c6 = p
a2:
	if p == 1 {
		a4 = a0
		goto i
	}
	ak = c3
	al = c4
	am = c5
	a1 = a0
	c7 = c6
a3:
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	c9 = c8 - a1
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9 - da
	a2 = 4
	db = *(*int32)(unsafe.Add(a, uint32(al+a2)))
	dc = base.B2i32(uint32(c9) < uint32(da)) + base.B2i32(uint32(c8) < uint32(a1))
	dd = db - dc
	de = *(*int32)(unsafe.Add(a, uint32(am+a2)))
	*(*int32)(unsafe.Add(a, uint32(ak+a2))) = dd - de
	df = base.B2i32(uint32(dd) < uint32(de)) + base.B2i32(uint32(db) < uint32(dc))
	a3 = 8
	dg = c7 - 2
	if dg != 0 {
		ak = ak + a3
		al = al + a3
		am = am + a3
		a1 = df
		c7 = dg
		goto a3
	}
	a4 = df
i:
	dh = base.B2i32(a4 != 0)
	goto T
aZ:
	cT = -1
	goto a0
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c1 = c0 - I
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1 - c2
	bm = 20
	c3 = l + bm
	c4 = n + bm
	c5 = o + bm
	a0 = base.B2i32(uint32(c1) < uint32(c2)) + base.B2i32(uint32(c0) < uint32(I))
	c6 = p - 1
	goto a2
U:
	di = b
	goto V
X:
	dn = -1
	goto Y
Z:
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	dv = du - J
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dv - dw
	bn = 20
	dx = q + bn
	dy = r + bn
	dz = s + bn
	bf = base.B2i32(uint32(dv) < uint32(dw)) + base.B2i32(uint32(du) < uint32(J))
	dA = t - 1
	goto aa
ac:
	u = di
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto ah
}
func Fn14685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, D, ak, al, am, an, E, ao, ap, j, F, k, aq, G, H int32
	var I, l, ar, J, K, b, n, c, e, f, L, o, N, d, O, P int32
	var p, as, Q, at, q, au, r, R, av, S, aw, ax, s, ay, T, U int32
	var t, V, az, W, X, u, g, Y, Z, aA, aa, v, w, ab, x, aB int32
	var y, ac, ad, aC, ae, af, aD, ag, ah, h, aE, i, z, aF, ai, A int32
	var aj int32
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == B {
		goto c
	}
	if l0 == l1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn14345(m, l0, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	if am == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < E {
		goto g
	}
	l = E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ar
	K = l
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = K - 1
	c = base.I32_div_s(J, int32(32))
	if c < n {
		goto j
	}
	if n != c {
		goto a
	}
k:
	t = b + c<<2
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = base.I32_rem_s(az, int32(32))
	X = int32(uint32(V) >> (uint(W) % 32))
	if X == 0 {
		goto a
	}
	u = W
	g = X
	Y = V
l:
	if u != 0 {
		goto m
	}
	Z = 0
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA ^ g
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa != 0 {
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = base.I32_rem_s(aD, int32(32))
	ah = int32(uint32(af) >> (uint(ag) % 32))
	if ah != 0 {
		u = ag
		g = ah
		Y = af
		goto l
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < h {
		goto q
	}
	aj = h
r:
	if aj == 0 {
		goto s
	}
t:
	return 1
c:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	return 1
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = C
	K = ak
	goto i
e:
	return 0
f:
	return 0
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = ao
	F = B
	k = ap
u:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	G = 4
	H = F + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H < I {
		j = j + G
		F = H
		k = k + G
		goto u
	}
	l = I
	goto h
j:
	e = n
v:
	f = b + e<<2
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L != 0 {
		goto w
	}
x:
	U = e - 1
	if c < U {
		e = U
		goto v
	}
	goto k
w:
	o = b + (e-c)<<2
	N = o - 4
	d = L
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if O != 0 {
		goto z
	}
A:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = base.I32_rem_s(ax, int32(32))
	*(*int32)(unsafe.Add(a, uint32(o))) = aw ^ int32(uint32(d)>>(uint(s)%32))
	if s != 0 {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T != 0 {
		d = T
		goto y
	}
	goto x
z:
	P = O
	p = l2 + 8
D:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = as - P
	at = base.I32_div_s(Q, int32(-32))
	q = f + at<<2
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	r = base.I32_rem_s(Q, int32(32))
	*(*int32)(unsafe.Add(a, uint32(q))) = au ^ int32(uint32(d)>>(uint(r)%32))
	if r != 0 {
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != 0 {
		P = S
		p = p + 4
		goto D
	}
	goto A
E:
	R = q - 4
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(av) ^ int64(d<<(uint(32-r)%32)))
	goto F
B:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(ay) ^ int64(d<<(uint(32-s)%32)))
	goto C
m:
	Z = int32(base.Ui32(int32(-1))>>(uint(32-u)%32)) & Y
	goto n
o:
	v = aa
	w = l2 + 8
G:
	ab = base.I32_div_s(v, int32(32))
	x = b + ab<<2
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	y = v - ab<<5
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(int64(aB) ^ int64(g<<(uint(y)%32)))
	if y == 0 {
		goto b
	}
	ac = int32(uint32(g) >> (uint(32-y) % 32))
	if ac == 0 {
		goto b
	}
	ad = x + 4
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC ^ ac
b:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if ae != 0 {
		v = ae
		w = w + 4
		goto G
	}
	goto p
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h
	z = aE + h<<2 - 4
H:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if aF != 0 {
		A = i
		goto I
	}
	ai = 1
	if ai < i {
		i = i - ai
		z = z - 4
		goto H
	}
	A = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	aj = A
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto t
}
func Fn15018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, g, h, O, q, P, Q, r, R, S, T, U, s, V, W int32
	var t, X, Y, u, Z, f, aa, i, v, ab, ac, ad, w, ae, af, ag int32
	var ah, x, ai, aj, y, d, ak, al, am, z, an, j, A, ao, ap, B int32
	var aq, c, k, l, C, ar, as, at, e, n, o, D, au, E, av, F int32
	var p, aw, ax, G, H, I, ay, az, J, aA, aB, aC, aD, aE, K, aF int32
	var b, aG int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&49648 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if O == 0 {
		goto c
	}
	if h != 256 {
		goto h
	}
	r = 0
	R = Fn15479(m, l0, r, l1, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = R
b:
	aG = m.G0
	m.G0 = aG + 32
	return b
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W & -2051
	if l1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa != l1 {
		goto j
	}
	i = l1
	v = f
k:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ab != 0 {
		j = i
		A = v
		goto e
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8975110, 169, 8716271)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 134, w, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = 0
	goto b
l:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8975110, 150, 8716271)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 189, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = 0
	goto b
h:
	if h != 128 {
		goto l
	}
	q = 0
	P = Fn15477(m, l0, q, l1, q)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto b
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+44))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)+108))
	F = av
o:
	p = m.T0[au].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	if p == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	G = p
	H = ax
q:
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if I == 0 {
		goto r
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = aB
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C == c {
		e = c
		n = k
		o = l
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ar == 0 {
		goto s
	}
t:
	Fn15012(m, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	e = c
	n = k
	o = l
	goto d
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15012(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	B = d + 36
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aq == 0 {
		e = d
		n = B
		o = f
		goto d
	}
	c = d
	k = B
	l = f
	goto f
e:
	c = j
	k = j + 36
	l = A
	goto f
j:
	af = Fn15017(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ah != 0 {
		j = l1
		A = f
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 0 {
		goto w
	}
	y = 9081039
x:
	d = Fn15080(m, 0, 1, y, 9355702, 9787, 9788, 9789)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8975110, 190, 8716271)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 6, 134, z, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = 0
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		goto y
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8975110, 161, 8716271)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 139, u, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = 0
	goto b
y:
	i = t
	v = l0 + 4
	goto k
v:
	b = 0
	goto b
w:
	ai = Fn16069(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = ai
	goto x
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as + 1
	goto t
p:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8975110, 211, 8716271)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 6, 134, K, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = 0
	goto b
m:
	G = D
	H = e
	goto q
n:
	F = 0
	goto o
r:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8975110, 217, 8716271)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 6, 134, J, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn15756(m *base.Module, l0 int32) {
	a := m.M
	var k, w, l, x, d, h, y, z, A, B, n, C, c, D, E, F int32
	var G, H, I, J, o, K, p, L, q, N, r, O, b, P, Q, i int32
	var R, S, T, U, V, W, e, X, Y, f, Z, aa, ab, s, ac, g int32
	var ad, ae, af, t, ag, u, ah, j, ai, aj, ak, v, al int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q != 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r != 0 {
		goto r
	}
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b != 0 {
		goto t
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto v
	}
w:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if f != 0 {
		goto x
	}
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if s != 0 {
		goto z
	}
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g != 0 {
		goto B
	}
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if t != 0 {
		goto D
	}
E:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if u != 0 {
		goto F
	}
G:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if j != 0 {
		goto H
	}
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if v != 0 {
		goto J
	}
K:
	return
b:
	Fn16227(m, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto c
	}
a:
	return
d:
	Fn16296(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto L
	}
M:
	Fn16460(m, h, 10118)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn16043(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15841(m, d, 8983752, 55)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10117
	goto M
h:
	Fn16227(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15739(m, D, 9740)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15734(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn16043(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15841(m, c, 8972736, 803)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto k
l:
	Fn16227(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto m
n:
	Fn16227(m, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto o
p:
	Fn15970(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto q
r:
	Fn16262(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto s
t:
	if b != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto u
N:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Q = P & 254
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto P
	}
Q:
	Fn16460(m, i, 10080)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15778(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn16043(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15841(m, b, 8978862, 583)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10079
	goto Q
v:
	if e != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto w
R:
	Fn15739(m, e, 10279)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15734(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto S
x:
	if f != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto y
T:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn16256(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15841(m, f, 8972464, 137)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto U
z:
	Fn15841(m, s, 8984770, 27)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto A
B:
	if g != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto C
V:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn16043(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15841(m, g, 8983602, 296)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto W
D:
	Fn15841(m, t, 8984792, 30)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto E
F:
	Fn15841(m, u, 8984746, 44)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	goto G
H:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn16043(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15841(m, j, 8985801, 47)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto I
J:
	Fn16460(m, v, 10065)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto K
}
func Fn16254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, Y, c, d, Z, v, f, w, aa, x, ab, y, ac, i, b, ad int32
	var z, n, A, ae, B, af, ag, ah, ai, C, o, D, aj, E, F, ak int32
	var al, am, an, j, ao, G, p, H, ap, I, k, J, aq, ar, as, at int32
	var K, q, au, L, r, N, O, s, P, av, Q, R, S, aw, ax, ay int32
	var az, t, T, aA, aB, aC, U, l, V, aD, W, X, aE, aF, aG, g int32
	var h, aH, aI, u int32
	e = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	if l1 == e {
		u = e
		goto d
	}
	d = Fn16447(m, 10305)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	if d != 0 {
		goto j
	}
k:
	if d == 0 {
		u = e
		goto d
	}
	v = l1 - 1
l:
	f = v + 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32(w) <= 127 {
		goto m
	}
	x = 0
n:
	if x != 0 {
		v = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab == 0 {
		goto e
	}
	y = Fn15838(m, 24, 8984578, 418)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	i = f
	b = y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch ad - 45 {
	case 0:
		goto p
	default:
		F = 0
	case 18:
		goto q
	}
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	al = ak&254 | F
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(al)
	am = Fn16249(m, l0, c+12, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		g = b
		h = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ao == 61 {
		goto s
	}
	k = 0
t:
	J = j + k
	aq = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ar = Fn15801(m, aq)
	a = m.M
	as = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))))
	at = Fn15801(m, as)
	a = m.M
	K = ar - at
	if K != 0 {
		r = K
		goto g
	}
	q = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if au == q {
		r = q
		goto g
	}
	L = k + 1
	if uint32(L) < 2 {
		k = L
		goto t
	}
	r = q
g:
	if r != 0 {
		goto u
	}
	N = j + 1
v:
	O = 1
	s = N + O
	P = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if uint32(P) <= 127 {
		goto w
	}
	Q = 0
x:
	if Q != 0 {
		N = s
		goto v
	}
	R = s
	S = O
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aw = Fn16250(m, l0, c+12, b, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
c:
	ay = Fn16457(m, d, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		g = b
		h = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T != 44 {
		goto z
	}
	U = t
A:
	l = U + 1
	V = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32(V) <= 127 {
		goto B
	}
	W = 0
C:
	if W != 0 {
		U = l
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	X = Fn15838(m, 24, 8984578, 418)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if X != 0 {
		i = l
		b = X
		goto o
	}
f:
	g = 0
	h = e
b:
	Fn15841(m, g, 8984578, 462)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d != 0 {
		goto D
	}
E:
	Fn16460(m, d, 10308)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = h
d:
	m.G0 = c + 16
	return u
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10306
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10307
	goto k
m:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[130]))))
	x = base.B2i32(8&aa != 0)
	goto n
e:
	aF = Fn16251(m, l0, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = 0
	h = aF
	goto b
q:
	C = i
F:
	o = C + 1
	D = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if uint32(D) <= 127 {
		goto G
	}
	E = 0
H:
	if E != 0 {
		C = o
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	F = 1
	goto r
p:
	z = i
I:
	n = z + 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if uint32(A) <= 127 {
		goto J
	}
	B = 0
K:
	if B != 0 {
		z = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ag = af & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ah = Fn16249(m, l0, c+12, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	g = b
	h = e
	goto b
J:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[130]))))
	B = base.B2i32(8&ae != 0)
	goto K
G:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[130]))))
	E = base.B2i32(8&aj != 0)
	goto H
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	goto c
s:
	G = j
L:
	p = G + 1
	H = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(H) <= 127 {
		goto M
	}
	I = 0
N:
	if I != 0 {
		G = p
		goto L
	}
	R = p
	S = 0
	goto y
M:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[130]))))
	I = base.B2i32(8&ap != 0)
	goto N
w:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[130]))))
	Q = base.B2i32(8&av != 0)
	goto x
z:
	if T == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8984578, 455, 8399217)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn14961(m, 55, 110, 8559845, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
B:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[130]))))
	W = base.B2i32(8&aD != 0)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10307
	goto E
}
func Fn16501(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if s == j {
		g = j
		goto d
	}
	L = Fn16461(m, s)
	a = m.M
	if L <= r {
		g = j
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = Fn16462(m, N, r)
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
	C = Fn27947(m, A, h)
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
	F = Fn27947(m, E, h)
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
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8987163, 898, 8419387)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	Fn14961(m, 40, 101, 8517922, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = -1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n | 1
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8987163, 906, 8419387)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = av
	Fn14961(m, 40, 100, 8517922, f+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = -1
	goto b
v:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8987163, 914, 8419387)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 40, 105, v, v)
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
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8987163, 927, 8419387)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 40, 105, x, x)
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
func Fn16576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn16445(m, l)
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
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8985758, 254, 8885257)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 34, 524303, H, H)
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
	Fn16555(m, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn16557(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn16460(m, c, 10473)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = 0
h:
	return x
c:
	Fn14126(m, f, 23552708)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn16538(m, l1, b)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10472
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
	p = Fn16752(m, l1, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	g = Fn14131(m, 23551204)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	an = Fn16457(m, g, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto r
	}
	q = Fn14131(m, 23552708)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if q == 0 {
		goto s
	}
	aw = Fn16457(m, c, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = Fn14131(m, 23552612)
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
	b = Fn16537(m, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		r = y
		goto d
	}
	f = Fn14131(m, 23552708)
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
	Fn16538(m, l1, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn16457(m, c, f)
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
	A = Fn16577(m, f, l1, d)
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
	X = Fn27948(m, B, 8523681)
	a = m.M
	if X == 0 {
		goto A
	}
	ab = Fn27948(m, B, 8596651)
	a = m.M
	if ab != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = Fn16579(m, l1, ac)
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
	Z = Fn16578(m, f+4, Y)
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
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8985758, 275, 8885257)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 34, 524301, t, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = t
	k = p
	goto b
r:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8985758, 279, 8885257)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 34, 524303, F, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = g
	k = p
	goto b
s:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8985758, 284, 8885257)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 34, 524301, u, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = g
	k = u
	goto b
t:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8985758, 289, 8885257)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 34, 524301, w, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = g
	k = w
	goto b
}
func Fn16595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, B, C, D, f, E, F, b, G, d, H, I, w, h, o, J int32
	var K, L, c, x, N, i, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, y, ae, z, af, p, ag, g, ah, ai, aj int32
	var q, ak, al, am, an, ao, r, ap, j, aq, ar, as, s, at, t, au int32
	var av, aw, u, ax, ay, az, aA, v, A, k, l, n, aB, aC, aD int32
	e = 0
	if l2 == e {
		f = e
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= e {
		f = e
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+0)))
	f = D
g:
	if f != 0 {
		goto h
	}
i:
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 0 {
		goto j
	}
	p = Fn16752(m, l1, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	g = Fn14131(m, 23551204)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	al = Fn16457(m, g, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto m
	}
	j = Fn14131(m, 23553168)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	t = Fn14131(m, 23552612)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	return j
d:
	Fn14126(m, k, 23553168)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn16555(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn16557(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
e:
	A = 0
	k = A
	l = A
	n = v
	goto d
b:
	Fn14126(m, d, 23553168)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn16538(m, l1, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	v = e
	goto e
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = Fn16537(m, l1, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		v = e
		goto e
	}
	d = Fn14131(m, 23553168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if b == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	w = I
q:
	if 0 < w {
		goto r
	}
s:
	Fn16538(m, l1, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		return d
	}
a:
	return 0
p:
	w = -1
	goto q
r:
	h = 0
t:
	o = 0
	if b == o {
		c = o
		goto f
	}
	if h < 0 {
		c = o
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= h {
		c = o
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+h<<2)))
	c = L
f:
	x = Fn16577(m, d, l1, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < x {
		goto c
	}
	if x < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = Fn27948(m, i, 8523681)
	a = m.M
	if O == 0 {
		goto u
	}
	S = Fn27948(m, i, 9079129)
	a = m.M
	if S == 0 {
		goto v
	}
	V = Fn27948(m, i, 8501536)
	a = m.M
	if V == 0 {
		goto w
	}
	Y = Fn27948(m, i, 8501577)
	a = m.M
	if Y == 0 {
		goto x
	}
	ab = Fn27948(m, i, 8501480)
	a = m.M
	if ab != 0 {
		goto c
	}
	ac = Fn16794(m, c, d+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
c:
	y = h + 1
	if b == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ae
z:
	if y < z {
		h = y
		goto t
	}
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = Fn16578(m, d+4, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	goto c
v:
	T = Fn16794(m, c, d+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto c
w:
	W = Fn16794(m, c, d+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto c
x:
	Z = Fn16794(m, c, d+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	goto b
y:
	z = -1
	goto z
k:
	v = 0
	goto e
l:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8985758, 645, 8629866)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 34, 524301, q, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = 0
	l = q
	n = p
	goto d
m:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8985758, 649, 8629866)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 34, 524303, r, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = r
	l = g
	n = p
	goto d
n:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8985758, 654, 8629866)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 34, 524301, s, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 0
	l = g
	n = s
	goto d
o:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8985758, 658, 8629866)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 34, 524301, u, u)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = j
	l = g
	n = u
	goto d
}
func Fn16937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, U, i, V, B, W, t, l, X, Y, Z, j, C, aa, e int32
	var u, n, ab, ac, ad, g, ae, af, ag, ah, D, ai, aj, E, v, F int32
	var ak, al, w, o, am, an, ao, h, ap, aq, ar, as, b, at, au, av int32
	var aw, G, k, p, ax, ay, az, c, aA, aB, H, aC, I, J, aD, K int32
	var aE, aF, aG, aH, aI, L, aJ, aK, aL, aM, aN, aO, N, x, O, q int32
	var y, z, r, aP, aQ, aR, s, P, aS, aT, aU, Q, R, aV, S, aW int32
	var aX, T, f int32
	_, _, _ = ap, au, aL
	d = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	i = U
o:
	if d == 0 {
		goto b
	}
	if l1 <= 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if V&5 == 0 {
		goto b
	}
	if i <= l1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if B == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+20)))
	if W&5 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 0
	if t == l {
		j = l
		goto d
	}
	if l1 < 0 {
		j = l
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X <= l1 {
		j = l
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+l1<<2)))
	j = Z
d:
	if j == 0 {
		goto b
	}
	C = Fn16908(m, l0, j, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if C < 0 {
		goto p
	}
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1 - 1
q:
	f = 1
c:
	return f
n:
	i = -1
	goto o
i:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV
s:
	if S <= 0 {
		f = 1
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aW < 0 {
		goto t
	}
u:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 <= aX {
		goto v
	}
	T = 3
w:
	return T
j:
	if y == 0 {
		goto x
	}
	P = y
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 28
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto z
	}
	Q = 2
A:
	return Q
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	q = x
	y = O
	goto j
e:
	Fn16528(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 3
b:
	if l1 < i {
		goto B
	}
	F = 3
	if l1 != i {
		f = F
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+22)))
	if al&8 == 0 {
		f = F
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = 0
	if w == o {
		h = o
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am <= o {
		h = o
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+0)))
	h = ao
l:
	ap = Fn14963(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn14964(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if b == 0 {
		goto C
	}
	if b == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	G = aw
E:
	if G <= 0 {
		goto e
	}
	k = 0
F:
	p = 0
	if b == p {
		c = p
		goto f
	}
	if k < 0 {
		c = p
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= k {
		c = p
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+k<<2)))
	c = az
f:
	aA = Fn16828(m, c, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto G
	}
	if c == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = J + 1
	Fn16528(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if base.B2i32(0 < J) == 0 {
		f = -1
		goto c
	}
	K = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	aG = Fn16886(m, c, aF, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 2 {
		goto H
	}
	Fn17028(m, c)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		N = l0 + 96
		x = K
		O = h
		goto k
	}
a:
	return 0
p:
	return -1
m:
	if d != 0 {
		goto i
	}
	goto q
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aL = Fn16463(m, aK, 0, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn17028(m, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto m
I:
	L = l0 + 96
	if 0 <= e {
		N = L
		x = e
		O = g
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	q = aJ
	y = g
	goto j
B:
	e = l1
J:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 0
	if u == n {
		g = n
		goto g
	}
	if e < 0 {
		g = n
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab <= e {
		g = n
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	g = ad
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	ag = Fn16886(m, g, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	switch ag - 1 {
	case 0:
		goto m
	case 1:
		goto I
	default:
	}
	D = e + 1
	if i != D {
		e = D
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	E = aj & 524288
	if E != 0 {
		goto K
	}
	v = 3
L:
	if d == 0 {
		f = v
		goto c
	}
	if E == 0 {
		f = v
		goto c
	}
	goto i
K:
	v = 1
	goto L
C:
	return -1
D:
	G = -1
	goto E
G:
	H = k + 1
	if b == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	I = aC
N:
	if H < I {
		k = H
		goto F
	}
	goto e
M:
	I = -1
	goto N
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = 0
	if z == r {
		s = r
		goto h
	}
	if q < 0 {
		s = r
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP <= q {
		s = r
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+q<<2)))
	s = aR
h:
	P = s
	goto y
z:
	Q = 3
	goto A
r:
	S = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	goto u
v:
	T = 1
	goto w
}
func Fn17227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, G, j, H, I, J, K, L, N, l, s, t, O, P, Q, R int32
	var S, T, u, U, V, W, d, n, X, c, Y, Z, aa, v, o, f int32
	var e, w, ab, b, ac, ad, ae, h, k, x, y, af, z, ag, A, ah int32
	var ai, p, q, r, B, aj, ak, C, D, E, g, i, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF int64
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto d
	}
	j = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if H&1 == j {
		g = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch I {
	case 0, 3:
		g = j
		goto b
	case 1:
		goto e
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if l != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if u != 0 {
		goto i
	}
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if W&2 != 0 {
		goto k
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if f == o {
		g = o
		goto b
	}
	e = l0 + 624
	w = l0 + 796
	ab = m.G0
	b = ab - 16
	m.G0 = b
	if 4294967280 <= uint32(f-17) {
		goto l
	}
	E = -1
m:
	m.G0 = b + 16
	if E != 0 {
		g = o
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 3
	g = 1
b:
	i = g
c:
	al = m.G0
	m.G0 = al + 32
	return i
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	L = Fn17215(m, l0+624, l0+32, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto f
a:
	return 0
g:
	s = l0 + 624
	t = l0 + 812
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if O&2 != 0 {
		goto o
	}
	R = Fn17218(m, s, t, l1, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		i = 0
		goto c
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = 0
	goto h
o:
	P = Fn17217(m, s, t, l1, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto p
	}
	i = 0
	goto c
i:
	U = Fn17216(m, l0+624, l0+828, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+792)) = 0
		goto j
	}
	i = 0
	goto c
k:
	d = l0 + 624
	n = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	X = m.G0
	c = X - 16
	m.G0 = c
	if 4294967280 <= uint32(n-17) {
		goto q
	}
	v = -1
r:
	m.G0 = c + 16
	if 0 < v {
		goto n
	}
	i = 0
	goto c
q:
	am = *(*int64)(unsafe.Add(a, uint32(d)+48))
	an = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ao = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = am ^ (an ^ ao)
	ap = *(*int64)(unsafe.Add(a, uint32(d)+56))
	aq = *(*int64)(unsafe.Add(a, uint32(d)+128))
	ar = *(*int64)(unsafe.Add(a, uint32(d)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap ^ (aq ^ ar)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, c, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(d)+104))
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as ^ at
	au = *(*int64)(unsafe.Add(a, uint32(d)+112))
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au ^ av
	if n != 0 {
		goto s
	}
t:
	v = 1
	goto r
s:
	base.MemoryCopy(m, l0+796, c, n)
	goto t
l:
	aw = *(*int64)(unsafe.Add(a, uint32(e)+48))
	ax = *(*int64)(unsafe.Add(a, uint32(e)+120))
	ay = *(*int64)(unsafe.Add(a, uint32(e)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw ^ (ax ^ ay)
	az = *(*int64)(unsafe.Add(a, uint32(e)+56))
	aA = *(*int64)(unsafe.Add(a, uint32(e)+128))
	aB = *(*int64)(unsafe.Add(a, uint32(e)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az ^ (aA ^ aB)
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, b, b, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(e)+104))
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC ^ aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+112))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE ^ aF
	h = 0
	if f == h {
		goto u
	}
	if f != 1 {
		goto v
	}
	r = h
	B = h
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w+r))))
	C = B | (aj ^ ak)
x:
	D = C
y:
	E = D
	goto m
u:
	D = 0
	goto y
v:
	k = h
	x = h
z:
	y = b + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = w + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	p = x | (af ^ ag) | (ah ^ ai)
	q = k + 2
	if f&-2 != q {
		k = q
		x = p
		goto z
	}
	if f&1 == 0 {
		C = p
		goto x
	}
	r = q
	B = p
	goto w
}
func Fn17448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, j, k, e, w, x, y, g, h, l, z, F, G, n, K, o int32
	var c, b, L, f, N, d, O, P, A, p, q, i, H, Q, r, R int32
	var S, T, U, B, s, V, t, W, X, Y, Z, C, D, aa, u, ab int32
	var ac, ad, ae, E, I, J int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 16
	k = -16711936
	e = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	h = int32(uint32((v^base.I32_rotr(v, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(v, e) ^ -1301273892
	l = int32(uint32((w^base.I32_rotr(w, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(w, e) ^ 1736282519
	z = int32(uint32((x^base.I32_rotr(x, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(x, e) ^ 1453994832
	F = int32(uint32((y^base.I32_rotr(y, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(y, e) ^ -1548633402
	G = -4
	for {
		n = g + l1
		K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
		o = h ^ K ^ l ^ z
		c = 16
		b = 255
		L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[133]))))
		f = 24
		N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[133]))))
		d = 8
		O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[133]))))
		P = int32(*(*uint8)(unsafe.Add(a, uint32(o&b)+uint32(_consts[133]))))
		A = L<<(uint(c)%32) | N<<(uint(f)%32) | O<<(uint(d)%32) | P
		p = 13
		q = 23
		i = F ^ base.I32_rotl(A, p) ^ base.I32_rotl(A, q) ^ A
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		H = 4
		Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
		r = h ^ Q ^ l ^ i
		R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[133]))))
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[133]))))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[133]))))
		U = int32(*(*uint8)(unsafe.Add(a, uint32(r&b)+uint32(_consts[133]))))
		B = R<<(uint(c)%32) | S<<(uint(f)%32) | T<<(uint(d)%32) | U
		s = base.I32_rotl(B, p) ^ base.I32_rotl(B, q) ^ z ^ B
		*(*int32)(unsafe.Add(a, uint32(n+H))) = s
		V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
		t = h ^ V ^ i ^ s
		W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[133]))))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[133]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[133]))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(t&b)+uint32(_consts[133]))))
		C = W<<(uint(c)%32) | X<<(uint(f)%32) | Y<<(uint(d)%32) | Z
		D = base.I32_rotl(C, p) ^ base.I32_rotl(C, q) ^ l ^ C
		*(*int32)(unsafe.Add(a, uint32(n+d))) = D
		aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
		u = i ^ aa ^ s ^ D
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[133]))))
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[133]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[133]))))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[133]))))
		E = ab<<(uint(c)%32) | ac<<(uint(f)%32) | ad<<(uint(d)%32) | ae
		I = base.I32_rotl(E, p) ^ base.I32_rotl(E, q) ^ h ^ E
		*(*int32)(unsafe.Add(a, uint32(n+12))) = I
		J = G + H
		if uint32(J) < 28 {
			g = g + c
			h = I
			l = D
			z = s
			F = i
			G = J
			continue
		}
		break
		break
	}
	return
}
func Fn17526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	cw = Fn17525(m, l1, c, b)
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
	Fn15844(m, b+40, 8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15844(m, b, 20)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15844(m, b+32, 8)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15844(m, ai, 16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if N != -1 {
		d = N
		goto b
	}
	Fn15844(m, l1, c)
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
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8978809, 140, 8607051)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 57, 106, O, O)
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
	bk = Fn17525(m, l4, l5, b)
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
	Fn15844(m, b, 20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	P = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bo = Fn16293(m, bn, l0+32, 8, P)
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
func Fn17623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = Fn15914(m, g, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8979127, 27, 8530975)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 104, z, z)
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
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8965184, x, 8614518)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	Fn14961(m, 57, 252, 8908320, w)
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
	Q = Fn27948(m, 8774342, c+1)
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
	P = Fn27948(m, 8772156, c+1)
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
	O = Fn27948(m, 8461200, c+1)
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
	aa = Fn15914(m, h, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8979127, 31, 8530975)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 104, A, A)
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
	af = Fn15909(m, i, l3&1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8979127, 36, 8530975)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 57, 104, B, B)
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
	ak = Fn15909(m, f, int32(uint32(l3)>>(uint(K)%32))&K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		d = J
		goto b
	}
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8979127, 41, 8530975)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 104, C, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = C
	goto b
}
func Fn17913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn18636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn18637(m, l0, l3)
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
	c = Fn15015(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto c
	}
	W = Fn15022(m, c, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = e
		goto b
	}
	Y = Fn15023(m, c, l, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		d = e
		goto b
	}
	aa = Fn15023(m, c, n, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = e
		goto b
	}
	ac = Fn15023(m, c, b+95, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		d = e
		goto b
	}
	ae = Fn15023(m, c, u, U)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = e
		goto b
	}
	ag = Fn15025(m, c, b+16, b+12)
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
	ai = Fn15022(m, c, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		d = j
		goto b
	}
	ak = Fn15023(m, c, l, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = j
		goto b
	}
	am = Fn15023(m, c, n, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = j
		goto b
	}
	ao = Fn15023(m, c, l1, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		d = j
		goto b
	}
	aq = Fn15025(m, c, b+16, b+12)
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
	Fn15016(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15844(m, b+16, 64)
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
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8984127, 195, 8777892)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 129, r, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = g
	goto c
f:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8984127, 199, 8777892)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 57, 128, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = g
	goto c
g:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8984127, 203, 8777892)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 135, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = g
	goto c
h:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8984127, 207, 8777892)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 133, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = g
	goto c
i:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8984127, 211, 8777892)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 134, o, o)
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
func Fn18689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, u, b, v, e, w, l, x, y, z, A, B, C, D, E, F int32
	var G, H, n, k, I, J, c, K, L, N, O, P, Q, R, S, h int32
	var T, U, V, o, W, X, Y, p, Z, aa, ab, q, ac, g, ad, ae int32
	var f, af, r, ag, ah, s, ai, aj, ak, al, am, an, t, ao, ap, aq int32
	var ar, i, as, d int32
	j = 0
	u = m.G0
	b = u - 288
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 1 {
		goto g
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8980145, 774, 8789535)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 125, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 288
	return d
e:
	g = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn14824(m, ad, ae, 4, b+144, 133, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == 0 {
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = Fn14824(m, ag, ah, 4, b, 133, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if s == 0 {
		i = g
		goto d
	}
	if f == s {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8980145, 681, 8630917)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14961(m, 57, 158, 8410020, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14757(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = g
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(y) < uint32(z) {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(D) < uint32(E) {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn14783(m, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = Fn14773(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	if k == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	Q = Fn14762(m, c, k, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto c
	}
	goto e
j:
	if l2|l4 == 0 {
		d = j
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	l = 1
	if l4 == 0 {
		d = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	d = l
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto n
k:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8980145, 661, 8630917)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14961(m, 57, 142, 8711399, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = j
		goto b
	}
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8980145, 665, 8630917)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14961(m, 57, 142, 8711420, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = j
	goto b
c:
	Fn14757(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	Fn14757(m, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = p
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if 66 < uint32(h) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = Fn16289(m, T, b+144, h, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	o = Fn14762(m, c, b+144, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k != b+144 {
		goto o
	}
	if 0 < o {
		goto e
	}
	goto c
o:
	Fn15844(m, b+144, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < o {
		goto e
	}
	goto c
d:
	Fn14757(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = i
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = Fn18690(m, l0, l3, c, t, ao, t, b+144, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		i = g
		goto d
	}
	if f != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	i = 1
	goto d
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f == aj {
		goto p
	}
	goto i
q:
	base.MemoryCopy(m, l1, b+144, f)
	goto r
}
func Fn20188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, f, z, j, k, l, A, B, C, n, D, E, F, d, G int32
	var H, I, J, K, g, L, N, O, h, P, o, Q, R, i, S, p int32
	var T, q, U, V, W, X, c, Y, e, r, Z, aa, ab, ac, s, ad int32
	var b, ae, af int32
	var t, u, v, w int64
	_ = N
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x <= l1 {
		goto e
	}
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if A == 2 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+52))
	c = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, l1, 32768, U, V+l1<<2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		goto h
	}
	if c&255 != 8 {
		b = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	ac = ab | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ac)
	if c != 8 {
		goto i
	}
	s = 0
j:
	b = s
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	return b
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = Fn19865(m, y, base.I64_extend_i32_u(l1<<2+4))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if f == 0 {
		goto k
	}
	j = l1 + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = (j - k) << 2
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	goto f
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 7
l:
	base.MemoryFill(m, f+k<<2, int32(0), l)
	goto m
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ad+l1<<2))) = 0
	b = 7
	goto a
g:
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	if B != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[139]))
	i = m.T0[R].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
	p = 0
	base.MemoryFill(m, i, p, int32(32768))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(T+l1<<2))) = i
	b = p
	goto a
n:
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	n = m.T0[C].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(E) <= 32767 {
		goto o
	}
p:
	t = *(*int64)(unsafe.Add(a, _consts[141]))
	if t <= 0 {
		goto d
	}
	u = base.I64_extend_i32_s(n)
	v = int64(*(*uint32)(unsafe.Add(a, _consts[142])))
	if t-u <= v {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
d:
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[142]))
	g = I + K
	*(*int32)(unsafe.Add(a, _consts[142])) = g
	L = *(*int32)(unsafe.Add(a, _consts[145]))
	if uint32(L) < uint32(g) {
		goto r
	}
s:
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[146]))
	h = O + 1
	*(*int32)(unsafe.Add(a, _consts[146])) = h
	P = *(*int32)(unsafe.Add(a, _consts[147]))
	if uint32(P) < uint32(h) {
		goto t
	}
u:
	o = 0
	base.MemoryFill(m, d, o, int32(32768))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(Q+l1<<2))) = d
	b = o
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[140])) = 32768
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[143])) = 1
	w = *(*int64)(unsafe.Add(a, _consts[148]))
	if w == 0 {
		goto d
	}
	if v < w-u {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[145])) = g
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[147])) = h
	goto u
h:
	e = 0
	if l1 == e {
		b = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	if r == 0 {
		b = e
		goto a
	}
	Z = m.T0[r].(func(*base.Module, int32) int32)(m, 600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		b = e
		goto a
	}
	b = 7
	goto a
i:
	s = c
	goto j
}
func Fn20193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, B, g, C, D, E, f, F, G, H, I, J, h int32
	var K, i, j, L, k, l, N, n, o, O, p, q, P, Q, R, r int32
	var d, s, e int32
	var S, T, U, V, W, X, t, u, v, w, x, y, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av int64
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if B != 2 {
		goto b
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	f = 1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int64)(unsafe.Add(a, uint32(b+56)))
	aa = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	ab = *(*int64)(unsafe.Add(a, uint32(b+72)))
	ac = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ad = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if y^Y|(x^Z)|(w^aa|(v^ab))|(u^ac|(t^ad)) != 0 {
		e = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if F == 0 {
		e = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = h + K
	j = J + (h + i)
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = j + (L + i)
	l = I + (j + k)
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = l + (N + k)
	o = H + (l + n)
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = o + (O + n)
	q = G + (o + p)
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != R+p+q {
		e = f
		goto a
	}
	r = 0
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+60)))
	ah = *(*int64)(unsafe.Add(a, uint32(b+56)))
	ai = *(*int64)(unsafe.Add(a, uint32(l0+68)))
	aj = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	ak = *(*int64)(unsafe.Add(a, uint32(l0+76)))
	al = *(*int64)(unsafe.Add(a, uint32(b+72)))
	am = *(*int64)(unsafe.Add(a, uint32(l0+84)))
	an = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ao = *(*int64)(unsafe.Add(a, uint32(l0+92)))
	ap = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if ae^af|(ag^ah)|(ai^aj|(ak^al))|(am^an|(ao^ap)) == 0 {
		e = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = l0 + 52
	aq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+66)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (s<<16 | s) & 130560
	e = r
a:
	m.G0 = b + 96
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
	return 0
}
func Fn20374(m *base.Module, l0 int32) int32 {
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
func Fn20389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, b, c, d, f, e, F, G, r, s, t, u, H, I, k, v int32
	var J, w, K, j, g, L, N, l, n, O, o, x, y, z, P, Q int32
	var p, A, R, B, S, h, i, T, U, W, C, D, q, X, Y, E int32
	V = m.G0
	b = V - 16
	m.G0 = b
	c = l0
	d = l1
	f = l3
	e = l4
f:
	if d == 0 {
		goto g
	}
	G = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(l2 == G)&base.B2i32(r == 92) == G {
		goto h
	}
	N = Fn20394(m, c, d, b+12)
	a = m.M
	l = c + N
	n = d - N
c:
	if e != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = base.B2i32(Y == 0)
d:
	m.G0 = b + 16
	return E
j:
	E = 1
	goto d
g:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	l = c
	n = F
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if !(192 <= uint32(r)) {
		L = 1
		l = c + L
		n = d - L
		goto c
	}
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(t) < 192 {
		j = t
		g = s
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[150]))))
	if d < 2 {
		j = u
		g = s
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if H&192 != 128 {
		j = u
		g = s
		goto a
	}
	I = 4
	if I <= d {
		goto k
	}
	k = d
l:
	v = H&63 | u<<6
	if d == 2 {
		j = v
		g = k
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if J&192 != 128 {
		goto m
	}
	w = J&63 | v<<6
	if d == 3 {
		j = w
		g = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if K&192 != 128 {
		goto n
	}
	j = K&63 | w<<6
	g = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	l = c + g
	n = d - g
	goto c
k:
	k = I
	goto l
m:
	j = v
	g = 2
	goto a
n:
	j = w
	g = 3
	goto a
o:
	if q != 0 {
		c = l
		d = n
		f = C
		e = D
		goto f
	}
	goto j
i:
	O = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(l5 == O)&base.B2i32(o == 92) == O {
		goto p
	}
	U = Fn20394(m, f, e, b+8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = f + U
	D = e - U
	q = W
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == q {
		goto o
	}
	E = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if !(192 <= uint32(o)) {
		T = 1
		C = f + T
		D = e - T
		q = o
		goto e
	}
	x = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(y) < 192 {
		h = y
		i = x
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[150]))))
	if e < 2 {
		h = z
		i = x
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if P&192 != 128 {
		h = z
		i = x
		goto b
	}
	Q = 4
	if Q <= e {
		goto q
	}
	p = e
r:
	A = P&63 | z<<6
	if e == 2 {
		h = A
		i = p
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if R&192 != 128 {
		goto s
	}
	B = R&63 | A<<6
	if e == 3 {
		h = B
		i = p
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if S&192 != 128 {
		goto t
	}
	h = S&63 | B<<6
	i = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	C = f + i
	D = e - i
	q = h
	goto e
q:
	p = Q
	goto r
s:
	h = A
	i = 2
	goto b
t:
	h = B
	i = 3
	goto b
}
func Fn20549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(K)
	if p != 0 {
		goto m
	}
n:
	P = Fn20646(m, l0, p, c+l2)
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
	H = Fn20060(m, b, l, B, A, 0)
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
	r = Fn20600(m, l0, p, k)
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
	i = 25702520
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
	L = Fn20461(m, f+4, p)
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
	ac = Fn20060(m, b, l, r, k, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	g = c
	e = d
	goto a
}
func Fn20768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, I, h, b, d, j, c, f, k, J, K, L, N, O, v, w int32
	var P, Q, R, S, T, U, V, l, i, n, x, W, X, Y, y, o int32
	var e, Z, z, A, p, aa, B, q, r, s, ab, ac, ad, C, D, E int32
	var ae, F, G, af int32
	var t, g, ag, H int64
	u = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+128))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if u < c {
		goto j
	}
k:
	t = base.I64_extend_i32_s(c)
	if t&(t-1) != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	g = 20
m:
	if b == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(R) <= uint32(b) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(S) <= uint32(b) {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b) < uint32(T) {
		goto b
	}
	ag = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(g) <= uint64(ag) {
		goto a
	}
b:
	U = Fn19877(m, d, b, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	l = U
p:
	if l != 0 {
		i = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
c:
	m.G0 = h + 16
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = l1
	if G&255 == 168 {
		goto q
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(l2)+34)) = uint16(F)
	goto c
j:
	f = b + 12
	k = u
s:
	J = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if J == l2 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f-4)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if K != L {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	if N != O {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v != 179 {
		F = k
		G = v
		goto g
	}
h:
	w = k + 1
	if c != w {
		f = f + 20
		k = w
		goto s
	}
	goto k
f:
	n = i + c*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	H = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = W + 1
	if c < x {
		goto c
	}
	if j < c {
		goto t
	}
	y = i
	o = c
u:
	e = y + o*20
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	z = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	A = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aa == 179 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B <= 0 {
		goto d
	}
	q = p + 8
	r = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ab != 168 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ac != z {
		goto i
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(s)+32)))
	if ad == A&65535 {
		E = r
		goto w
	}
i:
	C = r + 1
	if B != C {
		q = q + 16
		r = C
		goto v
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D + 1
	E = D
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	F = o
	G = ae
	goto g
a:
	i = b
	goto f
l:
	g = t * 40
	goto m
n:
	P = Fn19876(m, d, g)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		l = P
		goto p
	}
e:
	return
o:
	if uint64(g) < 129 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	Fn19917(m, l0, 8528196, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = Y
	o = j
	goto u
q:
	af = 170
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(af)
	goto r
}
func Fn21084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, f, x, n, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, y, z int32
	var h, aj, ak, c, al, o, am, A, an, ao, B, p, C, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, q, r, i, aB, b, D, s int32
	var E, F, G, d, t, H, I, J, u, K, g, L, j, N, v, O int32
	var P, w, k, Q, R, S, T, U, V, aC, W, e, aD, l int32
	var aE, X int64
	_, _, _, _ = ad, af, av, ax
	Y = m.G0
	f = Y - 32
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ak <= y {
		goto i
	}
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	X = base.I64_extend_i32_s(z) + aE<<37
	c = Fn21093(m, l0, X)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
c:
	m.G0 = f + 32
	return
f:
	Z = *(*int32)(unsafe.Add(a, _consts[137]))
	if Z != 0 {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto g
l:
	aa = *(*int32)(unsafe.Add(a, _consts[144]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = 25702016
		ae = *(*int32)(unsafe.Add(a, _consts[142]))
		*(*int32)(unsafe.Add(a, _consts[142])) = ae - ab
		af = 25702052
		ag = *(*int32)(unsafe.Add(a, _consts[146]))
		*(*int32)(unsafe.Add(a, _consts[146])) = ag - 1
		goto m
	}
b:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = i
	if r <= i {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	b = aB + i
	D = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = D & 255
	if 0 <= D {
		goto o
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = E & 255
	if 0 <= E {
		goto p
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= G {
		goto q
	}
	d = f + 24
	t = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= t {
		goto r
	}
	H = 255
	I = t & H
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	u = J & H
	if 0 <= J {
		goto s
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	g = (K&127 | I<<14) & 2080895
	if 0 <= K {
		goto t
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	j = (u<<14 | L&127) & 2080895
	if 0 <= L {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = N | g<<14
	O = base.I32_extend8_s(N)
	if 0 <= O {
		goto v
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	w = P&255 | j<<14
	k = j | g<<7
	if 0 <= P {
		goto w
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	R = Q&255 | v<<14
	if 0 <= Q {
		goto x
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	U = T&255 | w<<14
	V = R & 2080895
	if 0 <= T {
		goto y
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	W = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U<<8&532709120|(aC|V<<(uint(W)%32))) | base.I64_extend_i32_u(int32(uint32(O)>>3)&W|k<<4)<<32
	e = 9
a:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aD & 2147483647
	l = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = l + i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = h
	r = aj
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	q = c
	r = o
	goto e
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o <= 3 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	B = an<<8 | ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	p = B
B:
	if base.B2i32(p <= o)&base.B2i32(4 <= p) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	Fn21031(m, C, 9280605, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[137]))
	if ar != 0 {
		goto C
	}
D:
	az = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[az].(func(*base.Module, int32))(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto k
A:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = am
	goto B
C:
	as = *(*int32)(unsafe.Add(a, _consts[144]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = 25702016
	aw = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = aw - at
	ax = 25702052
	ay = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = ay - 1
	goto D
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = s
	l = 1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = s<<7&16256 | F
	l = 2
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = F<<7&16256 | s<<14&2080768 | G
	l = 3
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t) & 255
	e = 1
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(I<<7&16256 | u)
	e = 2
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(g | u<<7&16256)
	e = 3
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j | g<<7)
	e = 4
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(v|j<<7) | base.I64_extend_i32_u(int32(uint32(g)>>18))<<32
	e = 5
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	e = 6
	goto a
x:
	S = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R&-266354561|w<<(uint(S)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
	e = S
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U&-266354561|V<<7) | base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
	e = 8
	goto a
}
func Fn21128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, p, q, F, G, H, b, g, r, h, I, s, J, K, L, i int32
	var N, O, t, u, P, Q, c, R, v, w, j, S, x, T, U, V int32
	var k, W, X, y, z, Y, Z, aa, ab, ac, l, n, ad, A, ae, af int32
	var ag, o, ah, ai, B, C, aj, ak, al, D, am int32
	var d, e, an, ao, f int64
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	q = 8
	F = p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32))
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+58)))
	if G != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = v + c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(w) <= uint32(j) {
		goto h
	}
	if j != 0 {
		goto i
	}
	x = 64
j:
	e = base.I64_extend_i32_s(x)
k:
	if uint64(e) < uint64(base.I64_extend_i32_u(w)) {
		e = e << 1
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = Fn19861(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	k = Fn19865(m, T, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(e)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = k
	z = X
l:
	if c != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Y + c
c:
	an = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn21055(m, l0, an+ao<<37, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 4 <= uint32(n) {
		goto o
	}
	if n != 0 {
		goto p
	}
	A = 64
q:
	f = base.I64_extend_i32_u(A)
r:
	if uint64(f) < 4 {
		f = f << 1
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = Fn19861(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	o = Fn19865(m, ae, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(f)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = o
	C = ai
s:
	*(*int32)(unsafe.Add(a, uint32(B+C))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aj + 4
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	ak = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+57)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al + D
	am = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = am + D
	return
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = Z + 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto b
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+57)))
	if H == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g <= 0 {
		goto b
	}
	r = g + 9
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(r) <= uint32(h) {
		goto u
	}
	if h != 0 {
		goto v
	}
	s = 64
w:
	d = base.I64_extend_i32_s(s)
x:
	if uint64(d) < uint64(base.I64_extend_i32_u(r)) {
		d = d << 1
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = Fn19861(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	i = Fn19865(m, J, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(d)
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = O
	u = i
y:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 1
	goto b
u:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = g
	u = I
	goto y
v:
	s = h
	goto w
a:
	return
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = S
	z = v
	goto l
i:
	x = j
	goto j
m:
	base.MemoryCopy(m, y+z, R, c)
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto t
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = ad
	C = l
	goto s
p:
	A = n
	goto q
}
func Fn21387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, e, v, J, K, w, x, y, L, j int32
	var N, f, O, P, Q, R, b, S, z, T, k, U, V, W, A, B int32
	var C, g, D, X, Y, Z, l, E, aa, ab, ac, c, ad, ae, af, h int32
	var ag, d, ah, F, ai, aj, ak, al, am, i, an, G, H, ao, ap, aq int32
	var n int32
	var ar, as, I, at int64
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if p != 0 {
		e = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if q != 0 {
		e = q
		goto b
	}
	if l2 == 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		e = s
		goto b
	}
	t = 12
i:
	u = *(*int32)(unsafe.Add(a, uint32(t+l1)))
	if u != 0 {
		e = u
		goto b
	}
	return 2
b:
	v = l1 + l2<<2 + 192
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if ar == 2 {
		goto j
	}
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+454)))
	af = m.G0
	h = af - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, _consts[152]))
	d = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, 1, 12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	F = Fn21302(m, h+12, 25518536, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn21303(m, l0, l1, l2, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = 0
e:
	m.G0 = h + 16
	if i != 0 {
		n = i
		goto f
	}
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+455)))
	G = 2
	if an == G {
		goto n
	}
	H = 1
o:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+454)))
	ap = Fn21981(m, l0, l1, l2, e, H, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
f:
	return n
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if r != 0 {
		e = r
		goto b
	}
	t = 20
	goto i
j:
	if l2 == 1 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x != 0 {
		j = x
		goto g
	}
	y = 12
q:
	L = *(*int32)(unsafe.Add(a, uint32(y+l1)))
	j = L
g:
	N = m.G0
	f = N - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if as != 2 {
		c = o
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if P&65538 != 65536 {
		c = o
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+454)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	R = *(*int32)(unsafe.Add(a, _consts[152]))
	b = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 1, 120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto r
	}
	z = b + 4
	Fn21688(m, z, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(Q)
	I = *(*int64)(unsafe.Add(a, uint32(l0)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	at = base.I64_div_s(I, int64(2))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	k = Fn21302(m, f+12, 25518592, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A != 0 {
		goto t
	}
u:
	Fn21687(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[153]))
	m.T0[ab].(func(*base.Module, int32))(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = k
c:
	m.G0 = f + 16
	if c != 0 {
		n = c
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if ad != 0 {
		goto d
	}
	goto k
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		j = w
		goto g
	}
	y = 20
	goto q
a:
	return 0
r:
	c = 27
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn21303(m, l0, l1, l2, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = 0
	goto c
t:
	if k != 0 {
		goto v
	}
	B = 0
w:
	C = 0
	g = B + 36
	D = A
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X != 0 {
		goto y
	}
	l = D
z:
	E = C + 1
	if uint32(E) < uint32(l) {
		C = E
		g = g + 28
		D = l
		goto x
	}
	goto u
v:
	B = b
	goto w
y:
	Fn21294(m, g, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Z
	goto z
l:
	i = 27
	goto e
m:
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	m.T0[aj].(func(*base.Module, int32))(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = F
	goto e
n:
	H = G
	goto o
}
func Fn21812(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn21281(m, g+4, b+40, b+44)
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
	ak = *(*int32)(unsafe.Add(a, _consts[154]))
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
	Fn21457(m, l0, 8958806, b+16)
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
	U = *(*int32)(unsafe.Add(a, _consts[154]))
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
	Fn21457(m, l0, 8958761, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn21282(m, Z+4, f)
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
	T = *(*int32)(unsafe.Add(a, _consts[154]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[154]))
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
	Fn21272(m, s+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[153]))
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
func Fn22244(m *base.Module, l0 int32, l1 int32) {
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
func Fn22461(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, c, q, O, P, Q, R, r, s, S, t, T, U, V, W int32
	var X, u, i, v, w, x, Y, j, g, y, d, k, z, l, A, Z int32
	var aa, ab, ac, ad, B, n, ae, h, C, D, E, F, G, o, H, af int32
	var ag, ah, ai, aj, ak, e, I, al, am, p, an, ao, ap, aq, ar, as int32
	var J, at, au, av, K, aw, ax, ay, L, az, aA, aB, f int32
	N = m.G0
	b = N - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto e
	}
	r = q
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = r - 1
	if t != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	u = W
	i = X
i:
	v = 1
	w = i + v
	x = u - v
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = Y | S<<8
	g = j - 2
	if uint32(g) <= uint32(j) {
		goto j
	}
	y = 0
k:
	if 15 < uint32(j) {
		goto l
	}
	d = y
m:
	if d != 0 {
		goto n
	}
	F = x
	G = w
o:
	o = g - d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	switch H - 224 {
	case 0:
		goto p
	default:
	case 14:
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 68
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	L = 1
	if o <= 0 {
		f = L
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	m.T0[aA].(func(*base.Module, int32, int32))(m, l0, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = L
d:
	m.G0 = b + 16
	return f
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = R
	goto f
a:
	return 0
r:
	f = 0
	goto d
g:
	u = t
	i = s + 1
	goto i
h:
	f = 0
	goto d
j:
	y = g
	goto k
l:
	d = 14
	goto m
n:
	k = x
	z = d
	l = b + 2
	A = w
s:
	if k == 0 {
		goto t
	}
	B = k
	n = A
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
	h = 1
	C = n + h
	D = B - h
	E = z - h
	if E != 0 {
		k = D
		z = E
		l = l + h
		A = C
		goto s
	}
	F = D
	G = C
	goto o
t:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(c)))
		ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
		B = ad
		n = ac
		goto u
	}
	f = 0
	goto d
q:
	if uint32(d) < 12 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ag != 65 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ah != 100 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai != 111 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aj != 98 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ak != 101 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 76
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al | am<<(uint(p)%32)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an | ao<<(uint(p)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap | aq<<(uint(p)%32)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[ar].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+296)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 1
	goto c
p:
	Fn22463(m, l0, b+2, d, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 78
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn25405(m, e)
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
	Fn25407(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	return l1
h:
	Fn23889(m, l1, 9212211, l2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto d
	}
a:
	return 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25407(m, O)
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
	f = Fn25405(m, b+12)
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
	Fn25407(m, q)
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
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))))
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
func Fn23883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var I, J, e, K, v, l, w, ao, L, N, O, x, P, f, n, b int32
	var ap, g, Q, y, z, h, A, R, aq, ar, c, S, as, T, U, at int32
	var o, B, V, W, C, X, p, Y, D, q, i, j, Z, au, av, aa int32
	var ab, ac, d, ad, aw, ae, af, ax, r, E, s, k, ag, ah, t, ay int32
	var F, G, ai, aj, H, ak, u, al, am, an int32
	_ = ap
	I = 0
	J = l3 + l5
	e = l1 + l5
	if l4 == I {
		P = J
		goto a
	}
	K = l4 + l5
	v = l4 + J
	if base.B2i32(l0 == l5)&base.B2i32(l4 <= l1) == 0 {
		goto e
	}
	f = K
	n = l0 + l4
	b = v
b:
	ap = base.B2i32(uint32(e) < uint32(b))
	if uint32(e) < uint32(b) {
		goto f
	}
	g = e
g:
	Q = 0
	if uint32(e) < uint32(b) {
		goto h
	}
	y = b
i:
	if uint32(f) < uint32(y) {
		goto j
	}
	X = l2
	p = f
	Y = n
	D = Q
k:
	if uint32(p) < uint32(g) {
		goto l
	}
	s = p
	k = D
m:
	if k != 0 {
		goto n
	}
	am = s
	an = l5
o:
	return am - an
a:
	f = l5
	n = l0
	b = P
	goto b
e:
	if l4 <= 0 {
		P = v
		goto a
	}
	l = l0
	w = l5
p:
	if uint32(l) < uint32(l0+l1) {
		goto q
	}
	L = I
r:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(L)
	N = 1
	O = l + N
	x = w + N
	if uint32(x) < uint32(K) {
		l = O
		w = x
		goto p
	}
	f = x
	n = O
	b = v
	goto b
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = ao
	goto r
f:
	g = b
	goto g
h:
	y = e
	goto i
j:
	z = l2
	h = f
	A = n
	R = Q
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	c = R + aq + l6*ar
	if uint32(c) <= 9 {
		goto t
	}
	if 0 <= c {
		goto u
	}
	T = c + 100
	U = int32(uint32(int32(uint32(T)>>1)*26215) >> 17)
	at = U*246 + T
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(at)
	o = U - 10
c:
	B = 1
	V = z + B
	W = A + B
	C = h + B
	if uint32(C) < uint32(y) {
		z = V
		h = C
		A = W
		R = o
		goto s
	}
	X = V
	p = C
	Y = W
	D = o
	goto k
t:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	o = 0
	goto c
u:
	S = int32(uint32(int32(uint32(c)>>1)*26215) >> 17)
	as = S*246 + c
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	o = S
	goto c
l:
	q = X
	i = p
	j = Y
	Z = D
v:
	if uint32(j) < uint32(l0+l1) {
		goto w
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aa = q + 1
	ab = j
	ac = l6 * av
x:
	d = Z + ac
	if uint32(d) <= 9 {
		goto y
	}
	if 0 <= d {
		goto z
	}
	ae = d + 100
	af = int32(uint32(int32(uint32(ae)>>1)*26215) >> 17)
	ax = af*246 + ae
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ax)
	r = af - 10
d:
	E = i + 1
	if uint32(E) < uint32(g) {
		q = aa
		i = E
		j = ab
		Z = r
		goto v
	}
	s = E
	k = r
	goto m
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = q
	ab = j + 1
	ac = au
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(d)
	r = 0
	goto d
z:
	ad = int32(uint32(int32(uint32(d)>>1)*26215) >> 17)
	aw = ad*246 + d
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aw)
	r = ad
	goto d
A:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(k)
	return s + 1 - l5
n:
	if 0 < k {
		goto A
	}
	ag = 1
	if uint32(l5) < uint32(g) {
		goto B
	}
	ak = ag
	u = l5
C:
	al = ak + (k ^ -1)
	if al == 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(al)
	am = l5
	an = u + 1
	goto o
B:
	ah = ag
	t = l5
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	F = 9
	G = ah - ay + F
	ai = base.B2i32(F < G)
	if F < G {
		goto F
	}
	aj = G
G:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	H = t + 1
	if uint32(H) < uint32(g) {
		ah = ai
		t = H
		goto E
	}
	ak = ai
	u = H
	goto C
F:
	aj = 0
	goto G
D:
	return l5 - u
}
func Fn23943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916104
	Fn23680(m, l0+12, l1, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn23681(m, l0+76, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+596)) = uint16(b)
	c = 24307284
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
	B = Fn26640(m, l0+656, o)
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
	E = Fn26640(m, l0+720, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = Fn25528(m, d, l2+1928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch H {
	case 0:
		s = 9355702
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
	J = Fn25397(m, l0+784, t, -1, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn25523(m, e)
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
	r = 9355702
m:
	t = r
	goto c
l:
	r = q
	goto m
k:
	Fn23682(m, d, l1, 0, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26655(m, l0+144, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = Fn26647(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn23682(m, f, l1, 1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26655(m, l0+208, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = Fn26647(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn23682(m, g, l1, 2, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26655(m, l0+272, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = Fn26647(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn23682(m, h, l1, 3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26655(m, l0+336, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = Fn26647(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn23682(m, i, l1, 4, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26655(m, l0+400, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = Fn26647(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn23682(m, j, l1, 5, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26655(m, l0+464, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = Fn26647(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn23682(m, k, l1, 6, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn26655(m, l0+528, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = Fn26647(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn23682(m, l, l1, 7, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26655(m, l0+592, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn26647(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, o, i, aB, N, aC, aD, aE, aF, aG, aH int32
	var v, O, aI, P, w, Q, R, aJ, S, aK, aL, T, U, j, aM, aN int32
	var aO, aP, aQ, x, aR, V, y, W, X, aS, Y, aT, aU, Z, aV, aW int32
	var aX, aY, c, f, aZ, p, a0, a1, a2, a3, a4, k, q, aa, a5, a6 int32
	var ab, z, a7, a8, a9, A, ba, ac, B, ad, ae, bb, af, bc, bd, ag int32
	var be, bf, bg, bh, d, g, bi, r, bj, bk, bl, bm, bn, l, s, ah int32
	var bo, bp, ai, C, bq, br, bs, D, bt, aj, E, ak, al, bu, am, bv int32
	var bw, an, bx, by, bz, bA, e, h, bB, t, bC, bD, bE, bF, bG, n int32
	var u, ao, bH, bI, ap, F, bJ, bK, bL, G, aq, bM, H, I, J, bN int32
	var ar, K, as, at, bO, au, bP, bQ, av, L int32
	_, _, _ = a7, bq, bJ
	aw = m.G0
	b = aw - 128
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, b+104, l2, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aA {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aB < o {
		goto q
	}
r:
	v = b + 104
	O = 0
	aI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aI <= O {
		U = O
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+0)))
	T = aL
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	U = 1
s:
	if U == 0 {
		goto b
	}
	j = 1
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	m.T0[aN].(func(*base.Module, int32, int32, int32))(m, b+88, l2, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aP {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ != 3 {
		goto w
	}
	x = b + 88
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aR <= 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+0)))
	Z = aU
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Z
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	c = b + 24
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aZ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	p = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if p == 0 {
		goto A
	}
	if f < -1 {
		goto c
	}
	if 0&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f == -1 {
		goto B
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(p+f<<1))))
	if a1 != 0 {
		goto c
	}
	k = f
	q = 8
f:
	if k <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aa = q | -32
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a6 {
		z = 5
		goto h
	}
	ab = Fn24664(m, c)
	a = m.M
	if 0 <= ab {
		z = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	z = 5
h:
	a7 = Fn26647(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a9 {
		goto b
	}
	A = b + 88
	ba = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ba <= 1 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if ac != 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ag = bd
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ag
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	d = b + 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	r = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if r == 0 {
		goto H
	}
	if g < -1 {
		goto d
	}
	if 0&base.B2i32(g == -1) != 0 {
		goto d
	}
	if g == -1 {
		goto I
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(r+g<<1))))
	if bk != 0 {
		goto d
	}
	l = g
	s = 8
i:
	if l <= 1023 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	ah = s | -32
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 1
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		C = 5
		goto k
	}
	ai = Fn24664(m, d)
	a = m.M
	if 0 <= ai {
		C = ai
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	C = 5
k:
	bq = Fn26647(m, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bs {
		goto b
	}
	D = b + 88
	bt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bt <= 2 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if aj != 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	an = bw
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = an
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	e = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if t == 0 {
		goto O
	}
	if h < -1 {
		goto e
	}
	if 0&base.B2i32(h == -1) != 0 {
		goto e
	}
	if h == -1 {
		goto P
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t+h<<1))))
	if bD != 0 {
		goto e
	}
	n = h
	u = 8
l:
	if n <= 1023 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	ao = u | -32
R:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + 1
m:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bI {
		F = 5
		goto n
	}
	ap = Fn24664(m, e)
	a = m.M
	if 0 <= ap {
		F = ap
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	F = 5
n:
	bJ = Fn26647(m, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bL {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(G)+48))
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = aq + 1
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bM + aq*12
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H))) = z
	I = b + 104
	J = 0
	if j < J {
		L = J
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bN <= j {
		L = J
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		goto S
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+j<<2)))
	av = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = av
	L = 1
o:
	if L != 0 {
		j = j + 1
		goto v
	}
b:
	m.G0 = b + 128
	return
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
q:
	if o <= 0 {
		goto p
	}
	N = Fn25405(m, o*12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if N == 0 {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aD != 0 {
		goto U
	}
V:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aH {
		goto b
	}
	goto r
U:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn25407(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
t:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P+0))))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if R <= w {
		goto W
	}
	S = w
X:
	T = S | 1610612736
	goto u
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = aJ + (w - R)
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	goto b
y:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(V+0))))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if X <= y {
		goto Y
	}
	Y = y
Z:
	Z = Y | 1610612736
	goto z
Y:
	aS = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Y = aS + (y - X)
	goto Z
A:
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a0)
	goto g
B:
	if f != -1 {
		k = f
		q = 8
		goto f
	}
	a3 = Fn26892(m, p)
	a = m.M
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = a3
	q = a4
	goto f
c:
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto g
C:
	aa = q&31 | k<<5
	goto D
F:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ac+2))))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if ae <= B {
		goto aa
	}
	af = B
ab:
	ag = af | 1610612736
	goto G
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	af = bb + (B - ae)
	goto ab
H:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bj)
	goto j
I:
	if g != -1 {
		l = g
		s = 8
		goto i
	}
	bm = Fn26892(m, r)
	a = m.M
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = bm
	s = bn
	goto i
d:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto j
J:
	ah = s&31 | l<<5
	goto K
M:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aj+4))))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if al <= E {
		goto ac
	}
	am = E
ad:
	an = am | 1610612736
	goto N
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	am = bu + (E - al)
	goto ad
O:
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bC)
	goto m
P:
	if h != -1 {
		n = h
		u = 8
		goto l
	}
	bF = Fn26892(m, t)
	a = m.M
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = bF
	u = bG
	goto l
e:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto m
Q:
	ao = u&31 | n<<5
	goto R
S:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ar+j<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if at <= K {
		goto ae
	}
	au = K
af:
	av = au | 1610612736
	goto T
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(as)+28))
	au = bO + (K - at)
	goto af
}
func Fn25094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aF, b, w, aG, O, P, x, aH, h, i, aI, Q, aJ, R, j, aK int32
	var y, z, aL, S, aM, A, aN, T, U, V, W, X, B, aO, k, l int32
	var aP, Y, aQ, Z, n, aR, C, D, aS, aa, aT, E, aU, ab, ac, ad int32
	var ae, F, aV, o, af, aW, ag, aX, d, e, aY, p, c, ah, aZ, ai int32
	var a0, aj, a1, q, a2, ak, a3, al, f, am, a4, an, a5, g, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ao, ap, G, bj, r int32
	var s, bk, aq, bl, ar, t, bm, H, I, bn, as, bo, J, bp, at, au int32
	var av, bq, br, bs, aw, bt, K, bu, bv, bw, bx, by, ax, bz, ay, az int32
	var bA, bB, bC, bD, bE, bF, L, bG, bH, bI, bJ, bK, u, bL, aA, aB int32
	var bM, bN, bO, aC, bP, aD, aE, bQ, bR, v, bS, bT, N int32
	_, _, _, _, _, _, _, _ = bu, bx, bD, bG, bJ, bM, bQ, bS
	aF = m.G0
	b = aF - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch aG + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
e:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	F = base.I32_extend16_s(ae)
	if ae&17 != 0 {
		o = 0
		goto f
	}
	if F&2 != 0 {
		o = l0 + 6
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = aV
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F < 0 {
		goto o
	}
	ag = F >> 5
p:
	aX = Fn25707(m, o+af<<1, ag-af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (aX - o) >> 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto q
	}
	c = p >> 5
r:
	if c <= e {
		goto g
	}
	if uint32(c) <= uint32(d) {
		goto g
	}
	ah = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&2 != 0 {
		goto s
	}
	ai = aZ
t:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<(uint(ah)%32)+ai))))
	if a0 == 91 {
		f = ah
		goto b
	}
g:
	if c < d+5 {
		goto c
	}
	if uint32(c) <= uint32(d) {
		goto c
	}
	aj = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&2 != 0 {
		goto u
	}
	q = a1
v:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	switch a2 - 91 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		f = aj
	}
b:
	am = f
y:
	if am != 0 {
		goto z
	}
A:
	N = 0
h:
	m.G0 = b + 96
	return N
m:
	W = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	B = base.I32_extend16_s(X)
	if X&17 != 0 {
		k = W
		goto i
	}
	if B&2 != 0 {
		k = l0 + 6
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = aO
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B < 0 {
		goto B
	}
	Y = B >> 5
C:
	aQ = Fn25707(m, k+l<<1, Y-l)
	a = m.M
	Z = aQ - k
	n = Z >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < 0 {
		goto D
	}
	D = C >> 5
E:
	if D != n {
		goto F
	}
	ac = W
	ad = l
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(ac != 0)
	goto e
n:
	O = 0
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = base.I32_extend16_s(P)
	if P&17 != 0 {
		h = O
		goto j
	}
	if x&2 != 0 {
		h = l0 + 6
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = aH
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x < 0 {
		goto H
	}
	Q = x >> 5
I:
	aJ = Fn25707(m, h+i<<1, Q-i)
	a = m.M
	R = aJ - h
	j = R >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if y < 0 {
		goto J
	}
	z = y >> 5
K:
	if z != j {
		goto L
	}
	U = O
	V = i
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	if U != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	N = 0
	goto h
H:
	Q = aI
	goto I
J:
	z = aK
	goto K
L:
	if uint32(j) < uint32(z) {
		goto N
	}
	A = 65535
O:
	aN = base.B2i32(A == 40)
	if A == 40 {
		goto P
	}
	T = i
Q:
	U = aN
	V = T
	goto M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y&2 != 0 {
		goto R
	}
	S = aL
S:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(S+R))))
	A = aM
	goto O
R:
	S = l0 + 6
	goto S
P:
	T = j + 1
	goto Q
B:
	Y = aP
	goto C
D:
	D = aR
	goto E
F:
	if uint32(n) < uint32(D) {
		goto T
	}
	E = 65535
U:
	aU = base.B2i32(E == 40)
	if E == 40 {
		goto V
	}
	ab = l
W:
	ac = aU
	ad = ab
	goto G
T:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto X
	}
	aa = aS
Y:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aa+Z))))
	E = aT
	goto U
X:
	aa = l0 + 6
	goto Y
V:
	ab = n + 1
	goto W
o:
	ag = aW
	goto p
Z:
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, l0, bc, bd, b+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bi != 1 {
		goto k
	}
	ao = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	G = base.I32_extend16_s(ap)
	if ap&17 != 0 {
		r = ao
		goto l
	}
	if G&2 != 0 {
		r = l0 + 6
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = bj
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G < 0 {
		goto aa
	}
	aq = G >> 5
ab:
	bl = Fn25707(m, r+s<<1, aq-s)
	a = m.M
	ar = bl - r
	t = ar >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if H < 0 {
		goto ac
	}
	I = H >> 5
ad:
	if I != t {
		goto ae
	}
	au = ao
	av = s
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	if au != 0 {
		goto k
	}
	bq = Fn26540(m, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn24872(m, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	v = 0
d:
	bS = Fn26647(m, b+12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	N = v
	goto h
q:
	c = aY
	goto r
s:
	ai = l0 + 6
	goto t
x:
	if uint32(c) <= uint32(e) {
		f = aj
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	f = base.B2i32(al&65503 == 80) | base.B2i32(al == 78)
	goto b
c:
	am = 0
	goto y
w:
	if uint32(c) <= uint32(e) {
		goto c
	}
	ak = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<(uint(ak)%32)))))
	if a3 == 58 {
		f = ak
		goto b
	}
	goto c
u:
	q = l0 + 6
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 23988876
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	an = Fn25405(m, 152)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if an != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto A
a:
	return 0
ag:
	g = Fn26602(m, an, l0, b+80, 0, b+76)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 <= 0 {
		goto Z
	}
	a8 = Fn26540(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn24872(m, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto ah
k:
	if l4 == 0 {
		v = g
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 == 0 {
		goto ai
	}
	if aw == 0 {
		goto aj
	}
ak:
	u = 0
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if aA < u {
		goto al
	}
	aB = aA >> 5
am:
	bM = Fn26684(m, l4, u, u, b+12, u, aB)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	bP = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bP)
	if aC < 0 {
		goto an
	}
	aD = aC >> 5
ao:
	aE = 0
	bQ = Fn26644(m, l4, aD, aE, b+94, aE, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = g
	goto d
aa:
	aq = bk
	goto ab
ac:
	I = bm
	goto ad
ae:
	if uint32(t) < uint32(I) {
		goto ap
	}
	J = 65535
aq:
	bp = base.B2i32(J == 41)
	if J == 41 {
		goto ar
	}
	at = s
as:
	au = bp
	av = at
	goto af
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H&2 != 0 {
		goto at
	}
	as = bn
au:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(as+ar))))
	J = bo
	goto aq
at:
	as = l0 + 6
	goto au
ar:
	at = t + 1
	goto as
ai:
	if aw == 1 {
		goto av
	}
aw:
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if ay < ax {
		goto ax
	}
	az = ay >> 5
ay:
	bA = Fn26686(m, l4, b+12, ax, az)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bC)
	bD = Fn26628(m, bA, b+94, 0, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = g
	goto d
av:
	bt = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bt)
	K = 0
	bu = Fn26644(m, b+12, K, K, b+94, K, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bw)
	bx = Fn26628(m, b+12, b+94, 0, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto aw
ax:
	az = bz
	goto ay
aj:
	bF = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bF)
	L = 0
	bG = Fn26644(m, b+12, L, L, b+94, L, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(bI)
	bJ = Fn26628(m, b+12, b+94, 0, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ak
al:
	aB = bL
	goto am
an:
	aD = bO
	goto ao
}
func Fn25239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, k, W, x, p, X, Y, d, Z, aa, y, ab, ac, ad, g int32
	var ae, z, af, q, A, B, C, r, s, D, ag, t, E, F, G, H int32
	var ah, ai, h, u, aj, ak, c, al, l, i, am, I, an, ao, ap, j int32
	var aq, J, ar, as, at, au, e, av, aw, K, v, ax, ay, az, L, aA int32
	var aB, N, aC, O, P, aD, aE, Q, R, n, aF, aG, aH, aI, S, aJ int32
	var T, aK, o, f, aL, w, aM, aN int32
	var U int64
	_ = aM
	V = m.G0
	b = V - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k < W {
		goto h
	}
i:
	m.G0 = b + 112
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= x {
		goto j
	}
	p = k - 1
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	d = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if uint32(d) <= 55295 {
		goto l
	}
	if uint32(d) <= 65535 {
		goto m
	}
	if 1114111 < uint32(d) {
		g = 3596
		goto b
	}
	if 919551 < uint32(d) {
		g = 13540
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[156]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+ac<<1)+uint32(_consts[157]))))
	g = d&31 + ad<<2
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[157]))))
	z = ae & 7
	if 0 < z {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = 1
	if z == 0 {
		r = q
		s = A
		goto e
	}
	if uint32(d) < 65536 {
		goto o
	}
	B = -2
p:
	C = B + p
	if q <= C {
		p = C
		goto k
	}
	r = q
	s = A
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = D
	E = r
	F = base.B2i32(D < ag)
	G = s
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = U
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307284
	if F == H {
		w = t
		goto f
	}
	h = t
	u = G
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	c = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if uint32(c) < 65536 {
		goto s
	}
	l = 2
t:
	i = l + h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if uint32(c) <= 55295 {
		goto u
	}
	if uint32(c) <= 65535 {
		goto v
	}
	if 1114111 < uint32(c) {
		j = 3596
		goto c
	}
	if 919551 < uint32(c) {
		j = 13540
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[156]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ao<<1)+uint32(_consts[157]))))
	j = c&31 + ap<<2
c:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[157]))))
	J = aq & 7
	if J < 0 {
		o = u
		f = i
		goto d
	}
	if u != 0 {
		goto w
	}
	at = Fn26034(m, c, 17311, b+84, b+16, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
x:
	if l3 == 0 {
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	if av == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = aw
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
	aM = Fn26647(m, b+20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
j:
	t = k
	E = x
	F = 1
	G = 1
	goto q
a:
	return
l:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[157]))))
	g = d&31 + aa<<2
	goto b
m:
	if uint32(d) < 56320 {
		goto y
	}
	y = 0
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+y)+uint32(_consts[157]))))
	g = d&31 + ab<<2
	goto b
y:
	y = 640
	goto z
n:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = af
	s = 0
	goto e
o:
	B = -1
	goto p
A:
	w = f
	goto f
s:
	l = 1
	goto t
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f < aL {
		h = f
		u = o
		goto r
	}
	goto A
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[157]))))
	j = c&31 + am<<2
	goto c
v:
	if uint32(c) < 56320 {
		goto B
	}
	I = 0
C:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+I)+uint32(_consts[157]))))
	j = c&31 + an<<2
	goto c
B:
	I = 640
	goto C
w:
	ar = Fn26038(m, c, 17311, b+84, b+16, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = ar
	goto x
g:
	K = 0
	v = base.B2i32(J == K)
	if e < K {
		o = v
		f = i
		goto d
	}
	if uint32(e) <= 31 {
		goto D
	}
	L = b + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aA&1 != 0 {
		goto E
	}
F:
	N = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if O < N {
		goto G
	}
	P = O >> 5
H:
	Fn26683(m, b+20, N, P, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if Q < 0 {
		goto I
	}
	R = Q >> 5
J:
	n = R
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, l1, aF, i, b+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if n == l {
		o = v
		f = i
		goto d
	}
	S = n - l
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = S + aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aK + S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	o = v
	f = h + n
	goto d
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	Fn26639(m, b+20, 0, b+12, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	n = e
	goto K
E:
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(aB)
	goto F
G:
	P = aC
	goto H
I:
	R = aE
	goto J
}
func Fn25855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, aF, b, e, i, x, X, Y, y, aG, aH, aI, aJ, aK, aL, c int32
	var Z, aM, aa, z, aN, aO, aP, aQ, aR, d, ab, A, r, ac, f, ad int32
	var s, aS, aT, B, aU, aV, ae, aW, aX, af, aY, aZ, ag, C, ah, ai int32
	var D, E, aj, a0, a1, ak, al, F, t, am, g, an, u, a2, a3, G int32
	var a4, a5, ao, a6, a7, ap, a8, a9, aq, H, ar, as, I, J, at, ba int32
	var bb, au, av, bc, bd, v, be, bf, K, L, j, k, h, aw, N, bg int32
	var O, ax, ay, w, P, bh, bi, az, l, n, Q, o, p, q, R, S int32
	var bj, bk, aA, aB, T, U, V, bl, bm, aC, aD, aE, bn, bo, bp, bq int32
	var br, bs, bt, bu int32
	W = 0
	aF = m.G0
	b = aF - 160
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(W)
	x = 16
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	X = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	Y = i << 2
	if 17 <= i {
		goto g
	}
	c = X
	Z = x
h:
	if e <= Z {
		goto i
	}
	if e <= 0 {
		goto b
	}
	aa = e << 2
	z = Fn25405(m, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aO != 0 {
		goto j
	}
k:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	d = z
	ab = aa
l:
	A = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r <= A {
		goto d
	}
	ac = r & 3
	if 4 <= uint32(r) {
		goto m
	}
	ah = c
	ai = A
n:
	D = ah
	E = ai << 2
	aj = ac
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	ak = 4
	al = aj - 1
	if al != 0 {
		D = D + ak
		E = E + ak
		aj = al
		goto o
	}
d:
	F = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t <= F {
		goto e
	}
	am = t & 3
	if 4 <= uint32(t) {
		goto p
	}
	ar = d
	as = F
q:
	I = ar
	J = as << 2
	at = am
r:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	au = 4
	av = at - 1
	if av != 0 {
		I = I + au
		J = J + au
		at = av
		goto r
	}
e:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27003(m, l1, i+e, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	v = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if v < bf {
		goto b
	}
	K = c + Y
	L = d + ab
	if e <= 0 {
		o = v
		p = d
		q = c
		goto c
	}
	if i <= 0 {
		o = v
		p = d
		q = c
		goto c
	}
	j = v
	k = d
	h = c
s:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw == N {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = 16
	ay = -16711936
	w = 8
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(int32(uint32((O^base.I32_rotr(O, ax))&ay)>>(uint(w)%32))^base.I32_rotr(O, w)) < uint32(int32(uint32((P^base.I32_rotr(P, ax))&ay)>>(uint(w)%32))^base.I32_rotr(P, w)) {
		goto u
	}
	Fn27007(m, l1, N, j)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	az = h
v:
	l = k + 4
	n = az
w:
	Q = j + 1
	if uint32(L) <= uint32(l) {
		o = Q
		p = l
		q = n
		goto c
	}
	if uint32(n) < uint32(K) {
		j = Q
		k = l
		h = n
		goto s
	}
	o = Q
	p = l
	q = n
c:
	if uint32(q) < uint32(K) {
		goto x
	}
	T = o
y:
	if uint32(p) < uint32(L) {
		goto z
	}
	aE = T
A:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27003(m, l1, aE, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bp != 0 {
		goto B
	}
C:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if bs != 0 {
		goto D
	}
f:
	m.G0 = b + 160
	return
g:
	y = Fn25405(m, Y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if aH != 0 {
		goto E
	}
F:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	Z = aL
	goto h
a:
	return
E:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25407(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto F
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = aM
	ab = e << 2
	goto l
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto k
m:
	f = 0
	ad = A
G:
	s = c + f
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+f)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	B = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+f+B)))
	*(*int32)(unsafe.Add(a, uint32(s+B))) = aV
	ae = 8
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+f+ae)))
	*(*int32)(unsafe.Add(a, uint32(s+ae))) = aX
	af = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+f+af)))
	*(*int32)(unsafe.Add(a, uint32(s+af))) = aZ
	ag = f + 16
	C = ad + B
	if r&2147483644 != C {
		f = ag
		ad = C
		goto G
	}
	if ac == 0 {
		goto d
	}
	ah = c + ag
	ai = C
	goto n
p:
	g = 0
	an = F
H:
	u = d + g
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+g)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	G = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+g+G)))
	*(*int32)(unsafe.Add(a, uint32(u+G))) = a5
	ao = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+g+ao)))
	*(*int32)(unsafe.Add(a, uint32(u+ao))) = a7
	ap = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+g+ap)))
	*(*int32)(unsafe.Add(a, uint32(u+ap))) = a9
	aq = g + 16
	H = an + G
	if t&2147483644 != H {
		g = aq
		an = H
		goto H
	}
	if am == 0 {
		goto e
	}
	ar = d + aq
	as = H
	goto q
t:
	Fn27007(m, l1, N, j)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	az = h + 4
	goto v
u:
	Fn27007(m, l1, aw, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = k
	n = h + 4
	goto w
x:
	R = o
	S = q
I:
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn27007(m, l1, bj, R)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aA = R + 1
	aB = S + 4
	if uint32(aB) < uint32(K) {
		R = aA
		S = aB
		goto I
	}
	T = aA
	goto y
z:
	U = T
	V = p
J:
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn27007(m, l1, bl, U)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aC = U + 1
	aD = V + 4
	if uint32(aD) < uint32(L) {
		U = aC
		V = aD
		goto J
	}
	aE = aC
	goto A
B:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto C
D:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25407(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn26040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, z, j, A, B, C, d, e, k, c, l, b, n, o, g, p int32
	var q, r, s, D, t, E, F, h, u, v, w, G, x, H, I, f int32
	var y int32
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		d = 3596
		goto a
	}
	if 919551 < uint32(l0) {
		d = 13540
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[156]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+B<<1)+uint32(_consts[157]))))
	d = l0&31 + C<<2
a:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[157]))))
	if e&8 == 0 {
		goto g
	}
	k = int32(uint32(e)>>3) & 8190
	c = k + 24075186
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[158]))))
	b = l & 65535
	if l < 0 {
		goto h
	}
	if b&128 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b&127)+uint32(_consts[159]))))
	o = 2
	if b&256 != 0 {
		goto i
	}
	g = c + n<<1
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	q = int32(uint32(p)>>4) & 15
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + p&15<<1 + 2
	return q
k:
	return l0 ^ -1
c:
	if f == l0 {
		goto l
	}
	y = i
m:
	return y ^ f
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[157]))))
	d = l0&31 + z<<2
	goto a
f:
	if uint32(l0) < 56320 {
		goto n
	}
	j = 0
o:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+j)+uint32(_consts[157]))))
	d = l0&31 + A<<2
	goto a
n:
	j = 640
	goto o
g:
	if e&2 == 0 {
		f = l0
		goto c
	}
	f = l0 + base.I32_extend16_s(e)>>7
	goto c
b:
	if b&512 != 0 {
		goto p
	}
	if e&2 == 0 {
		goto d
	}
	if b&16 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[159]))))
	s = 0
	if b&256 == s {
		goto q
	}
	t = c + r<<2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	h = E<<16 | F
r:
	if b&1024 != 0 {
		goto s
	}
	u = h
t:
	return u + l0
h:
	if l2&7 == 0 {
		goto u
	}
	if l0 == 73 {
		goto v
	}
	if l0 != 304 {
		goto b
	}
	return 105
u:
	if l0 == 73 {
		goto w
	}
	if l0 != 304 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24073536
	return 2
w:
	return 105
v:
	return 305
i:
	g = c + n<<(uint(o)%32) + o
	goto j
p:
	return l0 ^ -1
d:
	if b&2 != 0 {
		goto x
	}
	if b&1 == 0 {
		goto k
	}
	v = 0
y:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(v)%32))^int64(int32(-1)))&b)+uint32(_consts[159]))))
	if b&256 == 0 {
		goto z
	}
	x = c + w<<2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	f = H<<16 | I
	goto c
q:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+r<<1))))
	h = D
	goto r
s:
	u = s - h
	goto t
x:
	v = 1
	goto y
z:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+w<<1))))
	f = G
	goto c
l:
	y = -1
	goto m
}
func Fn26171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, e, d, f int32
	var aa, g, ab, ac int32
	var ad, ae, af int64
	h = m.G0
	b = h - 256
	m.G0 = b
	c = Fn25405(m, 84)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.G0 = b + 256
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ad = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	k = Fn26159(m, 9199802, b+32, b, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	n = Fn26159(m, 9188913, b+32, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = Fn26159(m, 9183979, b+32, b, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	r = Fn26159(m, 9200636, b+32, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	t = Fn26159(m, 9189514, b+32, b, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	v = Fn26159(m, 9185693, b+32, b, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	x = Fn26159(m, 9177361, b+32, b, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	z = Fn26159(m, 9174785, b+32, b, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	B = Fn26159(m, 9166386, b+32, b, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	D = Fn26159(m, 9164665, b+32, b, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	F = Fn26159(m, 8495916, b+32, b, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	H = Fn26159(m, 9175104, b+32, b, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	J = Fn26159(m, 9175086, b+32, b, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	L = Fn26159(m, 9175140, b+32, b, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = L
	O = Fn26159(m, 9175122, b+32, b, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	Q = Fn26159(m, 9175158, b+32, b, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	S = Fn26159(m, 9209411, b+32, b, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	U = Fn26159(m, 9161732, b+32, b, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	W = Fn26159(m, 9161749, b+32, b, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y <= 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	d = 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(e+d)))
	if f != 0 {
		goto h
	}
c:
	g = d + 4
	if g != 80 {
		d = g
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	goto b
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z == 0 {
		goto i
	}
	goto f
h:
	Fn26157(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, s, t, u, v, h, j, H, I, aa, w, x, ab, J, y, K int32
	var o, p, k, L, z, ac, N, ad, A, O, b, d, e, i, P, l int32
	var Q, R, ae, B, C, af, S, D, T, q, r, n, U, E, ag, V int32
	var ah, F, W, c, f, g, X, Y, Z int32
	G = 0
	s = l0
	t = l1
	u = G
	v = G
m:
	h = s + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if j == 0 {
		goto n
	}
	if j < 0 {
		goto c
	}
	H = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[164]))))
	switch I {
	case 0:
		goto c
	case 1:
		goto o
	case 2:
		b = j
		d = h
		e = H
		goto a
	default:
	}
	b = I
	d = h
	e = 0
a:
	i = t + 1
	P = 0
	l = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if l == P {
		goto p
	}
	if l < 0 {
		goto d
	}
	Q = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))))
	switch R {
	case 0:
		goto d
	case 1:
		goto q
	case 2:
		c = l
		f = i
		g = Q
		goto b
	default:
	}
	c = R
	f = i
	g = 0
b:
	if (c|b)&255 != 0 {
		goto r
	}
	Z = P
s:
	return Z
n:
	b = 0
	d = h
	e = u
	goto a
e:
	b = p
	d = k
	e = o
	goto a
t:
	b = p
	d = k
	e = 1
	goto a
f:
	K = s + 2
	o = 0
	if y&255 == o {
		goto u
	}
	p = y
	k = K
v:
	if base.I32_extend8_s(p) < 0 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[164]))))
	switch L {
	case 0:
		goto g
	case 1:
		goto w
	case 2:
		goto t
	default:
		b = L
		d = k
		e = o
		goto a
	}
o:
	if u&255 != 0 {
		b = j
		d = h
		e = H
		goto a
	}
	w = 0
	x = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if x < w {
		b = j
		d = h
		e = w
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))))
	J = 1
	if uint32(J) < uint32((ab-J)&255) {
		b = j
		d = h
		e = w
		goto a
	}
	y = x
	goto f
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = aa
	goto f
u:
	b = 0
	d = K
	e = o
	goto a
x:
	b = 0
	d = O
	e = o
	goto a
h:
	O = k + 1
	if A&255 != 0 {
		p = A
		k = O
		goto v
	}
	goto x
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = ad
	goto h
w:
	z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if z < 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[164]))))
	N = 1
	if uint32(N) < uint32((ac-N)&255) {
		goto e
	}
	A = z
	goto h
p:
	c = 0
	f = i
	g = v
	goto b
i:
	c = r
	f = n
	g = q
	goto b
y:
	c = r
	f = n
	g = 1
	goto b
j:
	T = t + 2
	q = 0
	if D&255 == q {
		goto z
	}
	r = D
	n = T
A:
	if base.I32_extend8_s(r) < 0 {
		goto k
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r&255)+uint32(_consts[164]))))
	switch U {
	case 0:
		goto k
	case 1:
		goto B
	case 2:
		goto y
	default:
		c = U
		f = n
		g = q
		goto b
	}
q:
	if v&255 != 0 {
		c = l
		f = i
		g = Q
		goto b
	}
	B = 0
	C = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if C < B {
		c = l
		f = i
		g = B
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[164]))))
	S = 1
	if uint32(S) < uint32((af-S)&255) {
		c = l
		f = i
		g = B
		goto b
	}
	D = C
	goto j
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = ae
	goto j
z:
	c = 0
	f = T
	g = q
	goto b
C:
	c = 0
	f = W
	g = q
	goto b
l:
	W = n + 1
	if F&255 != 0 {
		r = F
		n = W
		goto A
	}
	goto C
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = ah
	goto l
B:
	E = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if E < 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[164]))))
	V = 1
	if uint32(V) < uint32((ag-V)&255) {
		goto i
	}
	F = E
	goto l
r:
	X = 255
	Y = b&X - c&X
	if Y == 0 {
		s = d
		t = f
		u = e
		v = g
		goto m
	}
	Z = Y
	goto s
}
func Fn26956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, s, F, t, n, G, u, o, H, v, w, f, g, x, k, p int32
	var I, q, J, y, h, j, z, A, B, r, K, C, L, D, c, i int32
	var N, l, E, d, e int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 244 < l3 {
		c = a
		goto a
	}
	if l2 == a {
		c = a
		goto a
	}
	if 240 <= l3 {
		goto f
	}
	if 224 <= l3 {
		goto g
	}
	if l3 < 194 {
		c = a
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	D = (L ^ -128) & 255
	if 63 < uint32(D) {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = a + 1
	return l3<<6 + D - 12288
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	return d
d:
	if l4 == -3 {
		goto h
	}
	E = -1
i:
	d = E
	e = l
	goto b
c:
	N = *(*int32)(unsafe.Add(b, uint32((i-a)<<2)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	return N
a:
	if l4 < 0 {
		l = c
		goto d
	}
	i = c
	goto c
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(s)>>4))+uint32(_consts[166]))))
	t = l3 & 7
	if int32(uint32(F)>>(uint(t)%32))&1 == 0 {
		c = a
		goto a
	}
	n = a + 1
	if l2 == n {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+n))))
	u = G ^ 128
	if 63 < uint32(u) {
		c = n
		goto a
	}
	o = a + 2
	if l2 == o {
		c = l2
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o+l0))))
	v = (H ^ -128) & 255
	if 63 < uint32(v) {
		c = o
		goto a
	}
	w = s<<12&258048 | t<<18
	f = u<<6 | v | w
	g = a + 3
	if l4 <= 0 {
		d = f
		e = g
		goto b
	}
	if uint32(f) < 64976 {
		d = f
		e = g
		goto b
	}
	if uint32(f) < 65008 {
		i = g
		goto c
	}
	x = 65534
	if f&x != x {
		d = f
		e = g
		goto b
	}
	if uint32(w) < 1114112 {
		i = g
		goto c
	}
	d = f
	e = g
	goto b
j:
	c = l2
	goto a
e:
	l = a
	goto d
g:
	k = l3 & 15
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	if l4 != -2 {
		goto k
	}
	A = p ^ -128
	B = A & 255
	if 63 < uint32(B) {
		goto e
	}
	if base.B2i32(k == 0)&base.B2i32(uint32(A&255) < 32) != 0 {
		goto e
	}
	r = a + 1
	if r == l2 {
		l = l2
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r+l0))))
	C = (K ^ -128) & 255
	if 63 < uint32(C) {
		l = r
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = a + 2
	return B<<6 | k<<12 | C
k:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[167]))))
	if int32(uint32(I)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		c = a
		goto a
	}
	q = a + 1
	if q == l2 {
		c = l2
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q+l0))))
	y = (J ^ -128) & 255
	if 63 < uint32(y) {
		c = q
		goto a
	}
	h = p<<6&4032 | k<<12 | y
	j = a + 2
	if l4 <= 0 {
		d = h
		e = j
		goto b
	}
	if uint32(h) < 64976 {
		d = h
		e = j
		goto b
	}
	if uint32(h) < 65008 {
		i = j
		goto c
	}
	z = 65534
	if h&z == z {
		i = j
		goto c
	}
	d = h
	e = j
	goto b
h:
	E = 65533
	goto i
}
func Fn27340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, aj, K, ak, L, al, am, an, ao, ap, aq, ar, as, at, au, r int32
	var s, f, g, h, i, N, t, O, P, Q, R, u, S, T, U, V int32
	var b, j, c, v, d, W, k, w, X, e, x, l, y, n, z, A int32
	var Y, Z, B, aa, C, D, o, E, ab, ac, F, p, q, ad, ae, G int32
	var H, I, af, ag, ah, ai int32
	J = 12
	aj = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = 8
	ak = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	an = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2+J)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	as = *(*int32)(unsafe.Add(a, uint32(l2+L)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = at
	s = au
	f = 1797285236
	g = 2036477234
	h = 857760878
	i = 1634760805
	N = al
	t = ap
	O = ak
	P = aq
	Q = ar
	R = as
	u = ao
	S = aj
	T = an
	U = am
	V = 22
	for {
		b = 7
		j = base.I32_rotl(i+u, b) ^ P
		c = 9
		v = base.I32_rotl(j+i, c) ^ O
		d = 13
		W = base.I32_rotl(v+j, d) ^ u
		k = base.I32_rotl(f+t, b) ^ Q
		w = base.I32_rotl(k+f, c) ^ N
		X = base.I32_rotl(w+k, d) ^ t
		e = 18
		x = base.I32_rotl(X+w, e) ^ f
		l = U ^ base.I32_rotl(r+g, b)
		y = W ^ base.I32_rotl(x+l, b)
		n = S ^ base.I32_rotl(s+h, b)
		z = T ^ base.I32_rotl(n+h, c)
		A = base.I32_rotl(y+x, c) ^ z
		Y = base.I32_rotl(A+y, d) ^ l
		Z = base.I32_rotl(Y+A, e) ^ x
		B = base.I32_rotl(g+l, c) ^ R
		aa = base.I32_rotl(l+B, d) ^ r
		C = base.I32_rotl(aa+B, e) ^ g
		D = base.I32_rotl(C+n, b) ^ X
		o = base.I32_rotl(D+C, c) ^ v
		E = base.I32_rotl(o+D, d) ^ n
		ab = base.I32_rotl(E+o, e) ^ C
		ac = base.I32_rotl(n+z, d) ^ s
		F = base.I32_rotl(z+ac, e) ^ h
		p = base.I32_rotl(F+j, b) ^ aa
		q = base.I32_rotl(p+F, c) ^ w
		ad = base.I32_rotl(q+p, d) ^ j
		ae = base.I32_rotl(ad+q, e) ^ F
		G = base.I32_rotl(v+W, e) ^ i
		H = base.I32_rotl(G+k, b) ^ ac
		I = base.I32_rotl(H+G, c) ^ B
		af = base.I32_rotl(I+H, d) ^ k
		ag = base.I32_rotl(af+I, e) ^ G
		ah = 2
		ai = V - ah
		if uint32(ah) < uint32(ai) {
			r = p
			s = H
			f = Z
			g = ab
			h = ae
			i = ag
			N = q
			t = D
			O = o
			P = ad
			Q = af
			R = I
			u = y
			S = E
			T = A
			U = Y
			V = ai
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = q
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ae
	return
}
func Fn27397(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var S, r, T, U, V, W, X, s, t, u, v, k, c, w, x, y int32
	var z, A, Y, b, Z, B, aa, ab, ac, C, D, E, F, G, H int32
	var I, p, l, J, q, n, d, K, e, f, g, h, i, L, j, o int64
	var N, O, P, Q, R int64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+80))))
	if S != 0 {
		r = 0
	} else {
		r = 16777216
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = base.I64_extend_i32_u(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = base.I64_extend_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = base.I64_extend_i32_u(v)
	k = 5
	J = base.I64_extend_i32_u(u * k)
	q = base.I64_extend_i32_u(t * k)
	n = base.I64_extend_i32_u(s * k)
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	c = l1
	K = l2
	w = X
	x = T
	y = U
	z = V
	A = W
	for {
		Y = *(*int32)(unsafe.Add(a, uint32(c+3)))
		b = 67108863
		e = base.I64_extend_i32_u(int32(uint32(Y)>>2)&b + A)
		Z = *(*int32)(unsafe.Add(a, uint32(c)))
		f = base.I64_extend_i32_u(Z&b + w)
		B = 6
		aa = *(*int32)(unsafe.Add(a, uint32(c+B)))
		g = base.I64_extend_i32_u(int32(uint32(aa)>>4)&b + z)
		ab = *(*int32)(unsafe.Add(a, uint32(c+9)))
		h = base.I64_extend_i32_u(int32(uint32(ab)>>(uint(B)%32)) + y)
		ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = base.I64_extend_i32_u(x + r + int32(uint32(ac)>>8))
		L = e*n + f*d + g*q + h*J + i*base.I64_extend_i32_u(v*k)
		j = 26
		o = 4294967295
		N = e*d + f*l + g*n + h*q + i*J + int64(uint64(L)>>(uint(j)%64))&o
		O = e*l + f*p + g*d + h*n + i*q + int64(uint64(N)>>(uint(j)%64))&o
		P = e*p + f*I + g*l + h*d + i*n + int64(uint64(O)>>(uint(j)%64))&o
		Q = e*I + f*base.I64_extend_i32_u(s) + g*p + h*l + i*d + int64(uint64(P)>>(uint(j)%64))&o
		C = base.I32_wrap_i64(int64(uint64(Q)>>(uint(j)%64)))*5 + base.I32_wrap_i64(L)&b
		D = int32(uint32(C)>>26) + base.I32_wrap_i64(N)&b
		E = base.I32_wrap_i64(O) & b
		F = base.I32_wrap_i64(P) & b
		G = base.I32_wrap_i64(Q) & b
		H = C & b
		R = K - 16
		if 15 < uint64(R) {
			c = c + 16
			K = R
			w = H
			x = G
			y = F
			z = E
			A = D
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = G
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = F
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = H
	return
}
func Fn27495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, ae, c, af, ag, ah, ai, aj, C, D, ak, E, al, F, am, G int32
	var an, H, ao, I, l, J, f, K, ap, L, aq, N, ar, O, as, P int32
	var at, Q, n, R, g, au, S, av, r, o, T, aw, ax, ay, az, U int32
	var aA, p, v, h, w, e, x, y, V, W, z, s, X, Y, aB, Z int32
	var aa, ab, aC, i, A, B, aD, aE, aF, aG, j, t, ac, aH, q, k int32
	var aI, u, aJ, aK, aL, ad, aM, b int32
	d = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	if l4 != 0 {
		goto h
	}
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ag != 36 {
		b = d
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
	if ah != 55 {
		b = d
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3+2))))
	if ai != 36 {
		b = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+3))))
	C = Fn27941(m, 8389322, aj, 65)
	a = m.M
	if C == 0 {
		b = d
		goto a
	}
	D = c + 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3+4))))
	E = Fn27941(m, 8389322, ak, 65)
	a = m.M
	if E == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3+5))))
	F = Fn27941(m, 8389322, al, 65)
	a = m.M
	if F == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3+6))))
	G = Fn27941(m, 8389322, am, 65)
	a = m.M
	if G == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3+7))))
	H = Fn27941(m, 8389322, an, 65)
	a = m.M
	if H == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3+8))))
	I = Fn27941(m, 8389322, ao, 65)
	a = m.M
	if I == 0 {
		goto b
	}
	l = 8389322
	*(*int32)(unsafe.Add(a, uint32(D))) = (I-l)<<24 | (E - l | (F-l)<<6 | (G-l)<<12 | (H-l)<<18)
	f = l3 + 9
j:
	if f == 0 {
		b = d
		goto a
	}
	K = c + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = Fn27941(m, 8389322, ap, 65)
	a = m.M
	if L == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	N = Fn27941(m, 8389322, aq, 65)
	a = m.M
	if N == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	O = Fn27941(m, 8389322, ar, 65)
	a = m.M
	if O == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	P = Fn27941(m, 8389322, as, 65)
	a = m.M
	if P == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	Q = Fn27941(m, 8389322, at, 65)
	a = m.M
	if Q == 0 {
		goto c
	}
	n = 8389322
	*(*int32)(unsafe.Add(a, uint32(K))) = (Q-n)<<24 | (L - n | (N-n)<<6 | (O-n)<<12 | (P-n)<<18)
	g = f + 5
k:
	if g == 0 {
		b = d
		goto a
	}
	au = Fn27955(m, g)
	a = m.M
	S = Fn27943(m, g, 36, au+1)
	a = m.M
	if S != 0 {
		goto l
	}
	av = Fn27955(m, g)
	a = m.M
	r = av
m:
	if l4 == 0 {
		b = d
		goto a
	}
	o = r + (g - l3)
	T = o + 45
	if 102 < uint32(T) {
		b = d
		goto a
	}
	if uint32(T) < uint32(r) {
		b = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = Fn27501(m, l0, l1, l2, g, r, int64(1)<<(uint(base.I64_extend_i32_u(C-8389322))%64), aw, ax, c+16, 32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto n
	}
	if ay != 0 {
		b = d
		goto a
	}
	if o != 0 {
		goto o
	}
p:
	U = l4 + o
	aA = 36
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aA)
	v = 0
	w = o ^ -1 + 102
	x = U + 1
	p = v
	h = w
	e = x
q:
	y = p + 1
	V = 2
	W = p ^ 31
	if uint32(V) <= uint32(W) {
		goto r
	}
	z = W
s:
	s = y + z
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+p))))
	Y = 0
	if z == Y {
		i = X
		A = Y
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+y))))
	Z = aB<<8 | X
	aa = p + 2
	if s == aa {
		i = Z
		A = 0
		goto e
	}
	ab = 16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab+aa))))
	i = aC<<(uint(ab)%32) | Z
	A = 1
e:
	B = 0
	if h == B {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i&63)+uint32(_consts[168]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aD)
	if h == 1 {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&63)+uint32(_consts[168]))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(aE)
	if s == y {
		j = e + 2
		goto f
	}
	if h == 2 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>12)&63)+uint32(_consts[168]))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(aF)
	if A == 0 {
		j = e + 3
		goto f
	}
	if h == 3 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>18))+uint32(_consts[168]))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(aG)
	j = e + 4
f:
	if j == 0 {
		goto d
	}
	if 31 < uint32(s) {
		t = j
		goto g
	}
	v = s
	w = h + e - j
	x = j
	p = v
	h = w
	e = x
	goto q
h:
	Fn27474(m, l4, 102)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto i
	}
n:
	return 0
a:
	m.G0 = c + 48
	return b
b:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = J
	f = J
	goto j
c:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	g = R
	goto k
l:
	r = S - g
	goto m
o:
	base.MemoryCopy(m, l4, l3, o)
	goto p
g:
	ac = 16
	aH = m.G0
	q = aH - ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c + ac
	k = 0
t:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+k))) = uint8(u)
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(aJ+k+1))) = uint8(u)
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK+k+2))) = uint8(u)
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(aL+k+3))) = uint8(u)
	ad = k + 4
	if 32 != ad {
		k = ad
		goto t
	}
	if t == 0 {
		b = B
		goto a
	}
	if uint32(l4+102) <= uint32(t) {
		b = B
		goto a
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aM)
	b = l4
	goto a
u:
	t = 0
	goto g
r:
	z = V
	goto s
d:
	goto u
}
