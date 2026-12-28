//go:build !arm64 && !amd64

package p132

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p131"
	"unsafe"
)

func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, x, b, y, k, z, A, B, C, l, D, n, E, o, F, G int32
	var H, I, J, K, L, N, p, d, O, g, P, Q, R, q, S, r int32
	var T, U, e, V, h, W, X, Y, s, Z, t, aa, ab, ac, f, ad int32
	var i, ae, af, ag, u, ah, v, ai, aj, w, ak, c int32
	_, _, _, _ = B, Q, X, af
	j = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	Fn345(m, l2, l3, b+76, b+72, b+68, b - -64, b+60)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < z {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	Fn329(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ac != 0 {
		goto c
	}
	f = Fn10019(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	i = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn10001(m, ae, i, 8683294, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u&64 != 0 {
		c = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	v = ah - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		c = i
		goto b
	}
	if u&128 != 0 {
		goto h
	}
	Fn9438(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 80
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn10001(m, A, 0, 9232290, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o != 0 {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn329(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 0
	goto b
i:
	Fn320(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	Fn320(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
m:
	Fn324(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
f:
	d = Fn10019(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	g = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn10001(m, P, g, 8683521, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		c = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		c = g
		goto b
	}
	if q&128 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = g
	goto b
o:
	Fn27978(m, d)
	a = m.M
	c = g
	goto b
g:
	e = Fn10019(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	h = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn10001(m, W, h, 8683427, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&64 != 0 {
		c = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		c = h
		goto b
	}
	if s&128 != 0 {
		goto p
	}
	Fn9438(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = h
	goto b
p:
	Fn27978(m, e)
	a = m.M
	c = h
	goto b
c:
	Fn338(m, p, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	c = 1
	goto b
h:
	Fn27978(m, f)
	a = m.M
	c = i
	goto b
q:
	Fn338(m, w, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, I, J, K, h, L, s, N, l, O, c, P, e int32
	var Q, R, S, T, U, V, W, n, X, Y, o, Z, aa, ab, t, p int32
	var f, ac, u, v, i, j, w, ad, ae, q, af, ag, x, ah, ai, aj int32
	var y, ak, z, al, A, B, am, d, C, an, k, ao, ap, D, aq, r int32
	var ar, as, E, at, g, au, av int32
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	I = Fn9560(m, H, 8989337, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = Fn539(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	l = Fn15111(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = Fn9485(m, l&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = Fn15015(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	R = Fn15021(m, e, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = Fn15023(m, e, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	n = c + 16
	X = Fn15024(m, e, n, b+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if Z == 1 {
		goto g
	}
	p = o << 1
	f = Fn9485(m, p&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != 0 {
		goto h
	}
i:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(p+u))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	Fn15016(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn541(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
a:
	return
f:
	s = 0
	Fn8924(m, s, 2, 8695923, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	z = Fn14949(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
k:
	r = 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		g = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		g = r
		goto c
	}
	Fn9438(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = r
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(n+o))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto l
	}
	t = 262
m:
	g = t
	goto c
l:
	t = 6
	goto m
h:
	i = u
	j = n
	w = v
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ae)
	q = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af&15)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(i+q))) = uint8(ag)
	x = w - q
	if x != 0 {
		i = i + 2
		j = j + q
		w = x
		goto n
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if A == 0 {
		goto o
	}
	d = A
p:
	C = z
q:
	an = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = base.I32_rem_s(an+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ao == k {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = C
	D = Fn14949(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D != 0 {
		C = D
		goto q
	}
	goto k
o:
	B = Fn9514(m, 1, 72)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	d = B
	goto p
r:
	ap = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ap
	goto s
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, c, q, d, r, e, s, f, t, g int32
	var h, u, v, w, x, y, z, i int32
	if 26 < uint32(l1) {
		goto b
	}
	if l2 == 0 {
		return 4
	}
b:
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 1346589253 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b&1 == 0 {
		goto e
	}
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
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
	case 20:
		goto z
	case 21:
		goto A
	case 22:
		goto B
	case 23:
		goto C
	case 24:
		goto D
	case 25:
		goto E
	case 26:
		goto F
	default:
		i = -34
	}
G:
	return i
c:
	return -51
d:
	return -31
e:
	return -32
a:
	i = 0
	goto G
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto a
z:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 112
	goto a
w:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto a
x:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto a
v:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	goto a
u:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != -1 {
		goto a
	}
	return -55
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>13) & 1
	goto a
q:
	if b&128 != 0 {
		goto H
	}
	g = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>7) & 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>10) & 1
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != -1 {
		goto a
	}
	return -55
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>11) & 1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>22) & 1
	goto a
D:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s<<3 + 88
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = (l0 + 20) & (b << 25 >> 31)
	goto a
k:
	if b&16 != 0 {
		goto J
	}
	e = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto a
l:
	if b&16 != 0 {
		goto L
	}
	d = int32(uint32(b)>>8) & 2
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto a
F:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto a
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != -1 {
		goto a
	}
	return -55
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto a
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto a
h:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto a
L:
	d = 1
	goto M
J:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = r
	goto K
H:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g = t
	goto I
}
func Fn706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, u, b, h, v, w, x, c, y, n, z, i, o, j, A, B int32
	var C, D, E, p, q, F, G, H, I, J, e, K, r, L, N, O int32
	var P, Q, R, S, T, f, U, V, k, W, X, d, Y, Z, g, aa int32
	var ab, ac, s, ad, ae, af, t, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_ = aq
	l = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(l)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 87
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	w = Fn9560(m, v, 8989360, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	c = h - 72
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+27)))
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h-68)))
	p = 0
	q = Fn19908(m, E, i+16, p, p, b+88)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
a:
	return
g:
	n = 0
	Fn11869(m, n, 8915167, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	e = h - 68
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Fn19912(m, K, i+16, o, b+80, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = Fn19905(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S - 100 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	if ah == 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = Fn19911(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	Fn692(m, c, q, 8580213, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn19864(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = Fn19928(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	Fn692(m, c, r, 8570040, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ag == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto c
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if U == 0 {
		goto p
	}
	k = 0
	if f == k {
		d = k
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if W == 0 {
		d = k
		goto f
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	d = X
f:
	Y = Fn11256(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if d <= 0 {
		goto c
	}
	g = 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn707(m, c, aa, g, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = Fn19926(m, ac, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn27955(m, s)
	a = m.M
	Fn9579(m, l1, s, ae, b - -64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = g + 1
	if d != t {
		g = t
		goto q
	}
	goto c
p:
	Fn707(m, c, f, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = Fn20103(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = Fn19928(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	Fn692(m, c, aj, 8570008, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, F, aG, aH, G, H, I int32
	var aI, o, p, J, K, L, g, N, aJ, aK, O, P, Q, aL, q, r int32
	var R, S, T, h, aM, U, s, V, aN, W, X, Y, Z, b, t, c int32
	var aa, u, ab, v, w, i, j, x, ac, ad, y, aO, ae, af, k, ag int32
	var d, e, f, ah, ai, z, A, aj, ak, al, am, B, C, aP, an, l int32
	var n, D, ao, aQ, aR, ap, aq, ar, as, E, aS, aT, at, au, av int32
	if l3 == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aw == ax {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) <= uint32(l2) {
		goto i
	}
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 1 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB != 1 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF != 0 {
		goto a
	}
	F = 1
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	if l0 == aG {
		g = F
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l2) < uint32(G) {
		goto k
	}
	H = G
l:
	I = aH + H
	if I == 0 {
		g = F
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = aI
	p = I - 1
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = base.B2i32(J == 0)
	if J != 0 {
		g = K
		goto c
	}
	L = 1
	if p != 0 {
		o = o + L
		p = p - L
		goto m
	}
	g = K
c:
	if g == 0 {
		goto a
	}
	N = 1
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 == aJ {
		h = N
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l2) < uint32(O) {
		goto n
	}
	P = O
o:
	Q = aK + P
	if Q == 0 {
		h = N
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = aL
	r = Q - 1
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = base.B2i32(R == 0)
	if R != 0 {
		h = S
		goto d
	}
	T = 1
	if r != 0 {
		q = q + T
		r = r - T
		goto p
	}
	h = S
d:
	if h == 0 {
		goto a
	}
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != V {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(l2) {
		goto r
	}
	b = l2
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(t) < uint32(l2) {
		goto t
	}
	c = l2
u:
	if uint32(b) < uint32(c) {
		goto v
	}
	aa = c
w:
	u = aa + s
	if uint32(u) < 4 {
		d = u
		e = X
		f = Y
		goto f
	}
	ab = u
	v = X
	w = Y
x:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == j {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 16
	af = -16711936
	k = 8
	if l3&base.B2i32(aO != 0)^base.B2i32(uint32(int32(uint32((j^base.I32_rotr(j, ae))&af)>>(uint(k)%32))^base.I32_rotr(j, k)) < uint32(int32(uint32((i^base.I32_rotr(i, ae))&af)>>(uint(k)%32))^base.I32_rotr(i, k))) != 0 {
		goto z
	}
	ag = -1
A:
	return ag
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aM != 0 {
		goto B
	}
	U = 1
C:
	return U
i:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(az) <= uint32(l2) {
		goto a
	}
	goto j
k:
	H = l2
	goto l
n:
	P = l2
	goto o
B:
	U = -1
	goto C
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3&base.B2i32(aN != 0)^base.B2i32(uint32(V) < uint32(s)) != 0 {
		goto D
	}
	W = -1
E:
	return W
D:
	W = 1
	goto E
f:
	if d == 0 {
		goto F
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ah != ai {
		B = ah
		C = ai
		goto g
	}
	z = d + e
	A = d + f
	if d == 1 {
		l = A
		n = z
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aj != ak {
		B = aj
		C = ak
		goto g
	}
	if d == 2 {
		l = A
		n = z
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if al == am {
		l = A
		n = z
		goto b
	}
	B = al
	C = am
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3&base.B2i32(aP != 0)^base.B2i32(base.I32_extend8_s(C) < base.I32_extend8_s(B)) != 0 {
		goto G
	}
	an = -1
H:
	return an
r:
	b = Z
	goto s
t:
	c = t
	goto u
v:
	aa = b
	goto w
y:
	x = 4
	ac = v + x
	ad = w + x
	y = ab - x
	if 3 < uint32(y) {
		ab = y
		v = ac
		w = ad
		goto x
	}
	d = y
	e = ac
	f = ad
	goto f
z:
	ag = 1
	goto A
b:
	if b == c {
		goto h
	}
	if uint32(t) < uint32(b) {
		goto I
	}
	as = b - c
	E = n
J:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aS != 0 {
		goto K
	}
	au = 1
	av = as + au
	if av != 0 {
		as = av
		E = E + au
		goto J
	}
h:
	return 0
F:
	l = f
	n = e
	goto b
G:
	an = 1
	goto H
I:
	D = l
	ao = c - b
L:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aQ != 0 {
		goto M
	}
	aq = 1
	ar = ao + aq
	if ar != 0 {
		D = D + aq
		ao = ar
		goto L
	}
	goto h
M:
	if l3 == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR != 0 {
		goto O
	}
	ap = 1
P:
	return ap
N:
	return 1
O:
	ap = -1
	goto P
K:
	if l3 == 0 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aT != 0 {
		goto R
	}
	at = -1
S:
	return at
Q:
	return -1
R:
	at = 1
	goto S
}
func Fn990(m *base.Module, l0 int32) {
	a := m.M
	var s, b, c, t, u, v, w, x, y, z, A, B, C, D, d, E int32
	var F, G, g, H, h, i, j, e, f, k, I, l, J, K, n, L int32
	var N, O, o, P, p, Q, q, R, r, S, T, U int32
	_ = z
	s = m.G0
	b = s - 1232
	m.G0 = b
	c = Fn21954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn7596(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8447002
	Fn7598(m, 2, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8661318
	Fn7598(m, 2, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	z = Fn9111(m, b+208, 1024, 8961680, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8849661
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 208
	Fn7598(m, 2, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8532082
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 208
	Fn7598(m, 2, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8439367
	Fn7598(m, 2, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if q != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r != 0 {
		goto m
	}
b:
	Fn7599(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 1232
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8544460
	Fn7598(m, 1, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -232
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if E&G != 0 {
		goto o
	}
	g = 8640217
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	Fn7598(m, 2, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = d + 8
	if h != 0 {
		d = h
		goto n
	}
	goto d
o:
	g = 8552754
	goto p
e:
	e = i + 4
	f = 0
	k = j
q:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	if I != 0 {
		goto r
	}
	l = 9355702
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	J = Fn9111(m, b+208+f, 1024-f, 8559507, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		e = e + 4
		f = J + f
		k = n
		goto q
	}
	goto f
r:
	l = 9298037
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8670889
	Fn7598(m, 2, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8670838
	Fn7598(m, 2, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8670851
	Fn7598(m, 2, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = 8670921
	Fn7598(m, 2, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, F, ad, ae, G, H, af, ag, ah, ai, e, p, I, aj int32
	var J, n, ak, K, L, q, r, c, f, s, al, t, u, v, N, am int32
	var O, g, an, P, d, Q, ao, w, R, x, y, S, ap, T, o, aq int32
	var z, A, B, U, ar, V, h, W, C, as, X, D, i, j, at, Y int32
	var au, av, Z, aw, E, k, l, ax, aa, ay int32
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	if l2 != 0 {
		goto i
	}
	F = 8580241
j:
	ad = Fn9560(m, ac, F, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if H == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(p) <= 14 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = aj
n:
	if q == 0 {
		goto a
	}
	r = q
o:
	if l2 != 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = Fn12480(m, r, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if Z == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if E == 0 {
		goto a
	}
	k = Fn27955(m, E)
	a = m.M
	l = Fn9485(m, k&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aa = l + 16
	if k != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aa))) = uint8(ay)
a:
	m.G0 = b + 32
	return
i:
	F = 9287382
	goto j
b:
	return
k:
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	Fn11869(m, 0, 9034556, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
s:
	if e == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 0 {
		goto h
	}
	n = J
t:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ak == 1 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if K != 0 {
		n = K
		goto t
	}
h:
	L = 0
v:
	q = L
	goto n
l:
	I = int32(1) << (uint(p) % 32)
	if I&23616 != 0 {
		goto a
	}
	if I&8704 != 0 {
		goto s
	}
	if p == 1 {
		r = e
		goto o
	}
	goto m
u:
	L = n
	goto v
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = r
w:
	s = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if s == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if al == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == c {
		goto x
	}
	if t == 0 {
		goto y
	}
	if c == 0 {
		goto z
	}
	u = t
	v = c
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N != am {
		goto B
	}
	O = 1
	if N != 0 {
		u = u + O
		v = v + O
		goto A
	}
	g = 1
c:
	if g == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+36))
	X = an + 12
C:
	D = *(*int32)(unsafe.Add(a, uint32(X)))
	if D == 0 {
		goto a
	}
	i = Fn27955(m, D)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Y = j + 16
	if i != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(au)
	goto a
F:
	X = d + 8
	goto C
e:
	P = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if P != 0 {
		goto G
	}
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if as == 1 {
		f = C
		goto w
	}
	goto a
x:
	g = 1
	goto c
y:
	g = 0
	goto c
z:
	g = 0
	goto c
B:
	g = 0
	goto c
G:
	d = P
I:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = 8527451
	if w == R {
		goto J
	}
	if w == 0 {
		goto K
	}
	x = w
	y = R
L:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S != ap {
		goto M
	}
	T = 1
	if S != 0 {
		x = x + T
		y = y + T
		goto L
	}
	o = 1
g:
	if o == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if z == c {
		goto N
	}
	if z == 0 {
		goto O
	}
	if c == 0 {
		goto P
	}
	A = z
	B = c
Q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U != ar {
		goto R
	}
	V = 1
	if U != 0 {
		A = A + V
		B = B + V
		goto Q
	}
	h = 1
d:
	if h != 0 {
		goto F
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W != 0 {
		d = W
		goto I
	}
	goto H
J:
	o = 1
	goto g
K:
	o = 0
	goto g
M:
	o = 0
	goto g
N:
	h = 1
	goto d
O:
	h = 0
	goto d
P:
	h = 0
	goto d
R:
	h = 0
	goto d
D:
	base.MemoryCopy(m, Y, D, i)
	goto E
q:
	base.MemoryCopy(m, aa, E, k)
	goto r
}
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, g, h, r, c, W, s, f, l, t, u, X, Y, v, Z int32
	var w, d, aa, x, ab, ac, y, ad, z, i, A, n, ae, B, af, ag int32
	var ah, j, C, k, ai, D, o, E, F, G, H, p, I, J, aj, K int32
	var L, N, O, e, P, ak, Q, al, R, am, S, an, T, ao, ap, aq int32
	var q, U, ar, as int32
	_, _ = ap, ar
	V = m.G0
	b = V - 16
	m.G0 = b
	if l3 != 0 {
		goto e
	}
	g = 9355702
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(r) < 2 {
		i = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r - 1
	c = Fn11278(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		i = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = 24
	t = s * l
	u = t - l
	X = base.I32_div_u_s(u, l)
	if X&1 == 0 {
		goto g
	}
	w = f
h:
	if uint32(u) < 24 {
		i = c
		goto b
	}
	d = w
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if aa != 0 {
		goto j
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if ac != 0 {
		goto l
	}
m:
	z = d + 48
	if z != f+t {
		d = z
		goto i
	}
	i = c
b:
	A = Fn11250(m, i, g, l4)
	a = m.M
	if A == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(C) < 2 {
		q = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C - 1
	k = Fn11278(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if D == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E = 4
	F = D << (uint(E) % 32)
	G = F - 16
	H = (int32(uint32(G)>>(uint(E)%32)) + 1) & 3
	if H != 0 {
		goto o
	}
	O = o
p:
	if uint32(G) < 48 {
		goto d
	}
	e = O
q:
	P = e + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ak != 0 {
		goto r
	}
s:
	Q = e + 24
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if al != 0 {
		goto t
	}
u:
	R = e + 40
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if am != 0 {
		goto v
	}
w:
	S = e + 56
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if an != 0 {
		goto x
	}
y:
	T = e - -64
	if T != o+F {
		e = T
		goto q
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	ap = Fn11292(m, ao, g, l4, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = k
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l2 != 0 {
		goto z
	}
	U = 12
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	ar = Fn11301(m, q, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = b + 16
	return
e:
	g = l3
	goto f
a:
	return
g:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 0 {
		goto B
	}
C:
	w = f + 24
	goto h
B:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	goto C
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	goto m
n:
	n = Fn9462(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	Fn11252(m, n, 8, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11291(m, ag, g, l4, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = n
	goto c
o:
	p = o
	I = H << 4
D:
	J = p + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aj != 0 {
		goto E
	}
F:
	K = 16
	L = p + K
	N = I - K
	if N != 0 {
		p = L
		I = N
		goto D
	}
	O = L
	goto p
E:
	*(*int32)(unsafe.Add(a, uint32(J))) = 12
	goto F
r:
	*(*int32)(unsafe.Add(a, uint32(P))) = 12
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 12
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(R))) = 12
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(S))) = 12
	goto y
z:
	U = 13
	goto A
}
func Fn1687(m *base.Module, l0 int32) {
	a := m.M
	var j, k, W, l, X, n, Y, o, Z, p, aa, q, ab, r, ac, s int32
	var ad, t, ae, u, af, v, ag, w, ah, x, ai, y, aj, z, ak, A int32
	var d, B, C, al, D, am, an, e, E, F, ao, f, b, ap, c, G int32
	var H, I, aq, ar, J, g, K, as, L, at, N, au, O, av, P, Q int32
	var h, R, S, aw, T, ax, ay, i, U, V, az int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if o != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if q != 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if s != 0 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if u != 0 {
		goto w
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if v != 0 {
		goto y
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if w != 0 {
		goto A
	}
B:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if x != 0 {
		goto C
	}
D:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y != 0 {
		goto E
	}
F:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z != 0 {
		goto G
	}
H:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < A {
		goto I
	}
J:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if F != 0 {
		goto K
	}
L:
	f = j
M:
	b = l0 + 180 + f*12
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < ap {
		goto N
	}
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto P
	}
Q:
	P = f + 1
	if P != 14 {
		f = P
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if 0 < Q {
		goto R
	}
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if V != 0 {
		goto T
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(384))
	return
e:
	Fn9438(m, k)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto f
	}
a:
	return
g:
	Fn9438(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
i:
	Fn9438(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
k:
	Fn9438(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	Fn9438(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	Fn9438(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	Fn9438(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
s:
	Fn9438(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto t
u:
	Fn9438(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
w:
	Fn9438(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto x
y:
	Fn9438(m, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto z
A:
	Fn9438(m, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto B
C:
	Fn9438(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto D
E:
	Fn9438(m, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto F
G:
	Fn9438(m, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto H
I:
	d = 0
	B = A
	C = j
U:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	D = *(*int32)(unsafe.Add(a, uint32(al+d)))
	if D != 0 {
		goto V
	}
	e = B
W:
	E = C + 1
	if E < e {
		d = d + 12
		B = e
		C = E
		goto U
	}
	goto J
V:
	Fn9438(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	e = an
	goto W
K:
	Fn9438(m, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto L
N:
	c = 16
	G = 0
X:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H+c-4)))
	if I != 0 {
		goto Y
	}
	J = H
Z:
	g = J + c
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g-14))))
	if 12 < uint32(K) {
		goto c
	}
	if int32(1)<<(uint(K)%32)&7992 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if uint32(as) < 2 {
		goto d
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == 0 {
		goto d
	}
	Fn9438(m, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	N = G + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if N < au {
		c = c + 24
		G = N
		goto X
	}
	goto O
Y:
	Fn9438(m, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = ar
	goto Z
P:
	Fn9438(m, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto Q
R:
	h = 8
	R = Q
	S = 0
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	T = *(*int32)(unsafe.Add(a, uint32(aw+h)))
	if T != 0 {
		goto ab
	}
	i = R
ac:
	U = S + 1
	if U < i {
		h = h + 12
		R = i
		S = U
		goto aa
	}
	goto S
ab:
	Fn9438(m, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	i = ay
	goto ac
T:
	Fn9438(m, V)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, r, s, e, t, f, g, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, h, T, U, i, V, j, d, W, k, l, X, n, Y, b, Z int32
	var o, aa, ab int32
	var ac, ad, ae, af, ag int64
	_, _, _, _, _, _, _, _, _, _, _ = u, w, y, A, C, E, G, I, K, N, P
	p = m.G0
	c = p - 336
	m.G0 = c
	base.MemoryFill(m, c+4, int32(0), int32(332))
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8635467, 5, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 9935136
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	e = Fn9617(m, c+4, 0, 536870912)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 1146
	f = 25535232
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = f
	base.MemoryCopy(m, f, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[9])) = 1147
	*(*int32)(unsafe.Add(a, _consts[10])) = 8
	g = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = g
	u = Fn9949(m, 9108523, 13, g, 1, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn9949(m, 9085598, 16, 2, 1, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9949(m, 9109573, 13, 1040, 1, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9949(m, 9107650, 18, 16, 1, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9949(m, 9097089, 22, 1024, 1, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9949(m, 9050531, 16, 8, 1, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9949(m, 9102944, 17, 32, 1, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9949(m, 9109549, 23, 128, 1, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9949(m, 9016253, 12, 256, 1, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9949(m, 9111539, 14, 2048, 1, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9949(m, 9072401, 18, 16777216, 1, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = Fn11250(m, R, 8797835, 11)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+336))
	i = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	j = 0
	d = Fn9722(m, h+32, U, i, base.B2i32(V != i), j, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+376))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if X&64 != 0 {
		goto b
	}
	n = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(k)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	b = Fn9436(m, 64)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 171798691840
		*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
		ac = *(*int64)(unsafe.Add(a, _consts[14]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
		ad = *(*int64)(unsafe.Add(a, _consts[15]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
		ae = *(*int64)(unsafe.Add(a, _consts[16]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
		af = *(*int64)(unsafe.Add(a, _consts[17]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
		ag = *(*int64)(unsafe.Add(a, _consts[18]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
		aa = *(*int32)(unsafe.Add(a, _consts[13]))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = ab
		m.G0 = c + 336
		return o
	}
a:
	return 0
b:
	n = 6
	goto c
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	c := m.M
	var v, h, i, a, w, b, n, o, p, q, x, y, j, g, z, k int32
	var A, B, C, D, E, l, F, G, H, I, J, e, d, K, L, r int32
	var s, t, N, u, O int32
	var P, T, Q, R, U, V, S, f int64
	if l4 == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	L = l1
j:
	R = 0
	if l4&16384 == 0 {
		f = R
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(L))))
	if r == 0 {
		f = R
		goto a
	}
	return base.I64_extend_i32_u(base.B2i32(r != 32) & base.B2i32(uint32((r-14)&255) < 251))
a:
	return f
k:
	s = l0
	t = l1
	N = l2
l:
	U = int64(*(*uint8)(unsafe.Add(c, uint32(t))))
	V = int64(*(*uint8)(unsafe.Add(c, uint32(s))))
	S = U - V
	if S != 0 {
		f = S
		goto a
	}
	u = 1
	O = N - u
	if O != 0 {
		s = s + u
		t = t + u
		N = O
		goto l
	}
	return 0
h:
	if l2 != 0 {
		goto k
	}
	return 0
i:
	if l4&3 != 0 {
		goto m
	}
	v = l2
n:
	h = l1 + v
	i = l0
	a = l1
	w = l2
o:
	P = 1
	if uint32(h) <= uint32(a) {
		f = P
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if l4&4 == 0 {
		goto c
	}
	if 25 < uint32((b-97)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if uint32(n-65) < 26 {
		goto p
	}
	o = n
q:
	if o != b {
		goto r
	}
d:
	J = 1
	e = i + J
	d = a + J
b:
	K = w - 1
	if K != 0 {
		i = e
		a = d
		w = K
		goto o
	}
	L = d
	goto j
m:
	v = l3
	goto n
r:
	f = base.I64_extend_i32_s(o - b)
	goto a
c:
	if l4&8 == 0 {
		goto e
	}
	if 25 < uint32((b-65)&255) {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if uint32(p-97) < 26 {
		goto s
	}
	q = p
t:
	if q == b {
		goto d
	}
	return base.I64_extend_i32_s(q - b)
p:
	o = n | 32
	goto q
e:
	if l4&1 == 0 {
		goto f
	}
	if base.B2i32(b != 32)&base.B2i32(5 <= uint32(b-9)) != 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if base.B2i32(5 <= uint32(x-9))&base.B2i32(x != 32) != 0 {
		f = P
		goto a
	}
	y = 1
	j = a + y
	g = i + y
	z = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if uint32(z-9) < 5 {
		goto u
	}
	if z == 32 {
		goto v
	}
	if uint32(h) <= uint32(j) {
		goto w
	}
	k = 1
x:
	A = a + k
	B = int32(*(*uint8)(unsafe.Add(c, uint32(A))))
	if base.B2i32(5 <= uint32(B-9))&base.B2i32(B != 32) != 0 {
		goto y
	}
	C = k + 1
	D = C + a
	if uint32(k) <= 2047 {
		goto z
	}
A:
	e = g
	d = D
	goto b
s:
	q = p & 95
	goto t
y:
	e = g
	d = A
	goto b
f:
	if l4&2 == 0 {
		goto g
	}
	if base.B2i32(b != 32)&base.B2i32(5 <= uint32(b-9)) != 0 {
		goto g
	}
	E = i + 1
	l = a
	F = h - a
B:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if base.B2i32(5 <= uint32(G-9))&base.B2i32(G != 32) != 0 {
		e = E
		d = l
		goto b
	}
	H = 1
	I = F - H
	if I != 0 {
		l = l + H
		F = I
		goto B
	}
	e = E
	d = h
	goto b
u:
	e = g
	d = j
	goto b
v:
	e = g
	d = j
	goto b
w:
	e = g
	d = j
	goto b
z:
	if uint32(D) < uint32(h) {
		k = C
		goto x
	}
	goto A
g:
	T = int64(*(*uint8)(unsafe.Add(c, uint32(a))))
	Q = T - base.I64_extend_i32_u(b)
	if Q == 0 {
		goto d
	}
	f = Q
	goto a
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, D, d, r, h, E, F, G, H, e, i, I, J, j, K int32
	var s, q, k, l, L, N, O, P, n, t, f, c, g, u, Q, R int32
	var v, w, S, T, U, V, W, X, Y, x, y, Z, z, A, aa, ab int32
	var ac, B, b, ad, ae, af, ag, ah, ai, aj, C, ak, al, am int32
	var an int64
	_, _, _ = V, ad, al
	o = 0
	p = 33554432
	D = m.G0
	d = D - 32
	m.G0 = d
	if l2 == o {
		goto g
	}
	h = Fn11250(m, l2, 8599444, 6)
	a = m.M
	if h == 0 {
		e = l1
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if E == 4 {
		goto h
	}
	G = Fn11633(m, h, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
e:
	i = Fn11250(m, l2, 8524245, 7)
	a = m.M
	if i == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I == 10 {
		goto j
	}
	j = i
k:
	if e == 1024 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K == 7 {
		goto m
	}
	s = 0
n:
	q = p
	k = s
f:
	l = Fn11250(m, l2, 8537363, 5)
	a = m.M
	if l == 0 {
		f = e
		c = q
		g = k
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if L == 4 {
		goto o
	}
	O = Fn11633(m, l, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
p:
	if n&83886080 != 0 {
		goto q
	}
	t = n | 33554432
r:
	f = e
	c = t
	g = k
d:
	u = 402653184
	if c&u == u {
		goto s
	}
	v = c & 268435456
	w = c & 134217728
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if S == 7 {
		goto t
	}
	if c&16777216 != 0 {
		goto u
	}
	Fn1803(m, l0, f, c, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c&67108864 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	C = Fn11253(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	al = Fn11300(m, C, d+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
g:
	if l1 == -1 {
		goto v
	}
	if l3&83886080 != 0 {
		goto w
	}
	r = l3 | 33554432
x:
	f = l1
	c = r
	g = o
	goto d
v:
	f = l3
	c = p
	g = o
	goto d
w:
	r = l3
	goto x
h:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F
	goto e
a:
	return
i:
	q = p
	k = 0
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	j = J + 8
	goto k
l:
	q = 0
	k = j
	goto f
m:
	s = j
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N
	goto p
q:
	t = n
	goto r
s:
	Fn11796(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	Fn9533(m, l4, 9106476, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
t:
	if c&33554432 != 0 {
		goto y
	}
	Fn1807(m, l0, f, c, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
y:
	Fn11796(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v != 0 {
		goto z
	}
	if w != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	V = Fn9980(m, U, 9227324, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
u:
	if v != 0 {
		goto B
	}
	Fn11796(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x == 10 {
		goto D
	}
	z = l0
	A = x
E:
	switch A&255 - 2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8, 9, 13, 15:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 14:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	default:
		B = 8710061
	}
U:
	b = B
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ad = Fn10001(m, Y, 0, 9233455, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
S:
	B = 8704188
	goto U
G:
	b = 8779819
	goto b
F:
	b = 8799752
	goto b
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b = 8493834
	goto b
R:
	b = 8894789
	goto b
Q:
	b = 8890053
	goto b
K:
	b = 8414624
	goto b
P:
	b = 8837936
	goto b
O:
	b = 8838188
	goto b
M:
	b = 8868385
	goto b
J:
	b = 8757634
	goto b
I:
	b = 8493975
	goto b
H:
	b = 8459706
	goto b
L:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b = ac + 16
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	A = Z
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
}
func Fn1906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, t, H, e, I, f, d, J, K, g, L, u, N, l int32
	var n, v, w, x, h, y, i, z, O, o, P, Q, R, p, S, T int32
	var U, V, A, W, q, X, Y, Z, aa, B, ab, ac, c, ad, j, C int32
	var ae, af, r, ag, ah, D, ai, aj, ak, al, k, E, am, an, s, ao int32
	var ap, aq, ar, as, at int32
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 3 {
		goto i
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto j
	}
	o = d
k:
	if o == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, Q+16, 0, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	t = 3
	Fn9524(m, t, t)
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
		goto b
	}
a:
	return
e:
	p = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto m
	}
	U = Fn9548(m, p, b+28, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto g
	}
	A = 0
	Fn9525(m, 9, 2, A, A, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
j:
	if d == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if g == d {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 != 0 {
		goto n
	}
	x = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == d)
	if h == d {
		i = y
		goto f
	}
	if h != 0 {
		x = h
		goto o
	}
	i = y
f:
	z = i
p:
	if z != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	o = O
	goto k
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = N
	n = u - 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = base.B2i32(v == d)
	if v == d {
		i = w
		goto f
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	i = w
	goto f
q:
	z = 0
	goto p
l:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
g:
	q = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto s
	}
	Z = Fn9548(m, q, b+24, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	B = 0
	Fn9525(m, 9, 3, B, B, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	goto g
h:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if ad != 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if k < am {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if an < k {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if s < ao {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if ap < s {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E+k<<2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+s))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto b
s:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	goto h
t:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if C == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if j < ae {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if af < j {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if r < ag {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if !(ah < r) {
		D = 2
		ai = *(*int32)(unsafe.Add(a, uint32(C+j<<(uint(D)%32))))
		aj = *(*int32)(unsafe.Add(a, uint32(ai+r<<(uint(D)%32))))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = aj
		goto b
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn8924(m, 0, 8, 8553484, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	Fn8924(m, 0, 8, 8553484, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, P, b, s, t, Q, h, R, S, u, v, T, i, j, U, w int32
	var x, V, W, y, z, A, B, C, D, E, X, Y, F, Z, G, k int32
	var l, aa, H, ab, n, ac, ad, ae, af, ag, I, o, g, c, f, p int32
	var d, ah, ai, J, aj, ak, q, K, r, L, N, O, al, am, an, ao int32
	e = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto g
	}
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto h
	}
	u = 1
	v = Fn9542(m, h, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v != 0 {
		i = v
		goto c
	}
	y = h
	z = u
	A = 4
i:
	B = y
	C = 9
	D = A
	E = z
j:
	Fn9525(m, C, E, 0, D, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G == 0 {
		goto k
	}
	k = i + 16
	l = Fn26928(m, 0, k, base.I64_extend_i32_u(G), b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = Fn2541(m, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ad {
		goto m
	}
	Fn26021(m, n, l, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn11253(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	I = 0
	o = I
	g = I
	c = e
	f = k
	p = k
n:
	d = Fn26023(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai-1 == g {
		goto o
	}
	q = g + 1
	K = f
	r = p
	L = c
p:
	if d != -1 {
		o = d
		g = q
		c = L
		f = K
		p = r
		goto n
	}
	N = q
	O = r
q:
	if N == 0 {
		goto e
	}
	if c == o {
		goto e
	}
	Fn9593(m, l1, O, o-c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	Fn26927(m, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	Fn23931(m, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
f:
	if 3221225472 < uint32(F-1073741824) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1073741823
	Fn9533(m, 2, 8955354, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = Y
	goto f
g:
	Fn9524(m, 1, 2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		B = e
		C = s
		D = e
		E = e
		goto j
	}
a:
	return
c:
	if t == 1 {
		goto d
	}
	j = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 4 {
		goto t
	}
	x = 2
	V = Fn9548(m, j, b+12, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto s
	}
	y = j
	z = x
	A = 0
	goto i
h:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	i = S
	goto c
t:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	F = w
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[27])) = H
	Fn2372(m, 0, 8436000)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	Fn26927(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
o:
	if d == -1 {
		N = g
		O = p
		goto q
	}
	J = d - c
	Fn9593(m, l1, f, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[28]))
	if ak != 0 {
		goto u
	}
	q = 0
	K = J + f
	r = d + f - c
	L = d
	goto p
}
func Fn2833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, w, W, X, x, g, c, Y, Z, aa, y, z, h, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, i, A, j, B, ak, al, C, D, am int32
	var k, an, l, E, F, n, ao, ap, aq, d, e, ar, G, as, H, f int32
	var I, at, J, K, o, p, au, av, aw, q, L, r, N, ax, ay, O int32
	var P, az, s, aA, Q, t, R, u, aB, aC, aD, aE, S, aF, aG, aH int32
	var T, v, aI, aJ, U, aK, aL, aM, aN, aO, aP, aQ int32
	_ = aM
	V = m.G0
	b = V - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)+88))
	X = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(W)>>28))+uint32(_consts[29]))))
	x = X
i:
	switch x - 1 {
	case 0:
		goto j
	case 1, 7:
		goto k
	case 2, 3, 4, 5, 8, 9, 10, 11, 12:
		goto l
	case 6:
		goto m
	case 13:
		goto n
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l1 + 4
	if c != 0 {
		goto o
	}
p:
	h = 0
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ac {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = Fn2365(m, h, ae, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[27])) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 0 {
		goto r
	}
	Fn2379(m, l1, 9163981)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
b:
	m.G0 = b + 16
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	goto b
l:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = Fn9569(m, l0, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP-8))) = aO
	Fn2380(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = b + 12
	r = l1 + 4
	N = 0
	if r != 0 {
		goto s
	}
t:
	u = 0
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < aC {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn11256(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	Fn11262(m, S)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aH <= 0 {
		goto b
	}
	T = 0
	v = u
v:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn9586(m, l0, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = T + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U < aK {
		T = U
		v = v + 4
		goto v
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l1 + 4
	I = -1
	if f == 0 {
		o = I
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < at {
		o = I
		goto e
	}
	if H == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if J&-268435456 != 1879048192 {
		goto x
	}
	K = 4
	o = J << (uint(K) % 32) >> (uint(K) % 32)
e:
	p = o
f:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < av {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = b + 12
	j = l1 + 4
	B = 0
	if j != 0 {
		goto z
	}
A:
	n = 0
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ap {
		goto B
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	G = e + 16
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(as)
	goto b
h:
	x = -1
	goto i
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Y {
		h = 0
		goto c
	}
	if g != 0 {
		goto E
	}
	z = 1
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto p
E:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+88))
	y = Fn26820(m, Z+20, aa, b+12)
	a = m.M
	if y != 0 {
		h = y
		goto c
	}
	z = 17
	goto F
q:
	Fn2379(m, l1, 8782564)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
		goto b
	}
a:
	return
z:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < ak {
		n = B
		goto g
	}
	if i != 0 {
		goto G
	}
	F = 1
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	goto A
G:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if C&-268435456 == 268435456 {
		goto I
	}
	l = 0
	E = B
J:
	if A != 0 {
		goto K
	}
L:
	if l != 0 {
		n = l
		goto g
	}
	F = 17
	goto H
I:
	D = C & 268435455
	if D != 0 {
		goto M
	}
	k = 24325656
N:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	l = k + 4
	E = an
	goto J
M:
	am = *(*int32)(unsafe.Add(a, uint32(al+20)+4))
	k = am + D<<2
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(A))) = E
	goto L
B:
	Fn2379(m, l1, 8780540)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
C:
	base.MemoryCopy(m, G, n, d)
	goto D
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	p = -1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	p = -1
	goto f
y:
	Fn2379(m, l1, 8781345)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
s:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < ax {
		u = N
		goto d
	}
	if q != 0 {
		goto O
	}
	R = 1
P:
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	goto t
O:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if O&-268435456 == -536870912 {
		goto Q
	}
	Q = 0
	t = N
R:
	if L != 0 {
		goto S
	}
T:
	if t != 0 {
		u = t
		goto d
	}
	R = 17
	goto P
Q:
	P = O & 268435455
	if P != 0 {
		goto U
	}
	s = 24325656
V:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = aA
	t = s + 4
	goto R
U:
	az = *(*int32)(unsafe.Add(a, uint32(ay+20)+4))
	s = az + P<<2
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	goto T
u:
	Fn2379(m, l1, 8781229)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
}
func Fn2933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, S, b, f, x, T, q, U, V, y, z, W, r, A, s, B int32
	var X, t, C, D, E, Y, F, d, e, u, Z, aa, G, ab, ac, v int32
	var ad, H, I, ae, af, ag, g, h, i, j, k, J, K, L, ah, w int32
	var N, ai, aj, ak, al, am, O, P, l, n, o, p, an int32
	var Q, R int64
	_, _ = ai, al
	c = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto h
	}
	q = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	y = 1
	z = Fn9542(m, q, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if z != 0 {
		r = z
		goto e
	}
	l = 9
	n = q
	o = 4
	p = y
b:
	Fn9525(m, l, p, 0, o, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
h:
	x = 1
	Fn9524(m, x, 4)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		l = x
		n = c
		o = c
		p = c
		goto b
	}
a:
	return
e:
	A = 1
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if f == A {
		goto j
	}
	B = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	t = (X - 1) & 255
	if uint32(B) <= uint32(t) {
		goto k
	}
	d = base.B2i32(t == 2)
	e = base.B2i32(t == 0)
l:
	if uint32(f) < 3 {
		goto m
	}
	u = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto n
	}
	G = 3
	ab = Fn9548(m, u, b+12, G)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		O = u
		P = G
		goto f
	}
o:
	if f != 4 {
		goto p
	}
	v = l0 + 96
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ad == 4 {
		goto q
	}
	I = 4
	ae = Fn9548(m, v, b+8, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		O = v
		P = I
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = ag
r:
	if g&4194304 != 0 {
		goto s
	}
	h = g
	i = e
	j = d
d:
	Q = 0
	*(*int64)(unsafe.Add(a, _consts[31])) = Q
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	*(*int64)(unsafe.Add(a, _consts[33])) = Q
	if s != 0 {
		k = h
		J = i
		K = j
		goto g
	}
	R = 0
	*(*int64)(unsafe.Add(a, _consts[34])) = R
	*(*int32)(unsafe.Add(a, _consts[32])) = 4
	*(*int64)(unsafe.Add(a, _consts[35])) = R
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
i:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	r = V
	goto e
f:
	l = 9
	n = O
	o = 0
	p = P
	goto b
u:
	ak = *(*int32)(unsafe.Add(a, _consts[37]))
	al = Fn9980(m, ak, 8588422, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L <= 0 {
		goto v
	}
	if J == 0 {
		goto w
	}
	N = k
x:
	ai = Fn2930(m, l1, r+16, s, N, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
s:
	if s == 0 {
		goto u
	}
	k = g
	J = e
	K = d
	goto g
j:
	h = 0
	i = A
	j = c
	goto d
k:
	C = 2
	D = l0 - -64
	E = Fn9545(m, D, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E != 2 {
		F = 0
		d = base.B2i32(E != F)
		e = F
		goto l
	}
	l = 9
	n = D
	o = B
	p = C
	goto b
m:
	h = 0
	i = e
	j = d
	goto d
n:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	goto o
p:
	h = 0
	i = e
	j = d
	goto d
q:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	g = H
	goto r
v:
	Fn9533(m, 3, 9211844, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
w:
	if K != 0 {
		goto y
	}
	w = k & -2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	N = w
	goto x
y:
	w = k | 1
	goto z
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, g, v, w, x, y, z, h, A, B int32
	var C, i, D, E, c, F, G, H, I, j, J, K, L, N, O, P int32
	var k, Q, R, S, l, T, U, d, V, W, X, n, Y, Z, aa, b int32
	var ab int32
	var e, f int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = Y | 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, Z, l1, 26)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = l1
b:
	ab = m.G0
	m.G0 = ab + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if I != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = J | 4
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, K, L, 14)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if Q&1 != 0 {
		goto l
	}
	l = k
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	b = l2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v | 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, w, l1, 23)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if y&16 == 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if A&1 != 0 {
		goto q
	}
	i = h
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	b = l1 + 1
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, t, l1, 29)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2536
	b = l1 + 1
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, r, l1, 29)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2535
	b = l1 + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2534
	b = l1 + 1
	goto b
a:
	return 0
o:
	Fn3365(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
q:
	Fn3366(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = C
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
j:
	Fn3365(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	Fn3366(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = S
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if W == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var s, y, g, t, e, i, u, k, c, n, E, h, f, j, o, v int32
	var z, A, B, l, C, p, w, D, a, b, q, x, r int32
	s = *(*int32)(unsafe.Add(d, uint32(l0)))
	y = *(*int32)(unsafe.Add(d, uint32(l1)))
	g = s + y
	if y == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	t = l2
	e = s
i:
	i = e + 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	k = base.I32_extend8_s(u)
	if 0 <= k {
		goto j
	}
	if 6 <= uint32((k+95)&255) {
		goto k
	}
	if uint32(g) <= uint32(i) {
		a = i
		b = -1
		goto a
	}
l:
	o = e + 2
	v = -1
	z = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	if 93 < uint32((z+95)&255) {
		a = o
		b = v
		goto a
	}
	A = u*94 + z
	if 23985 < uint32(A) {
		a = o
		b = v
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(d, uint32(A<<1)+uint32(_consts[38]))))
	if B == 0 {
		a = o
		b = v
		goto a
	}
	a = o
	b = B
a:
	*(*int32)(unsafe.Add(d, uint32(t))) = b
	q = t + 4
	if uint32(g) <= uint32(a) {
		x = q
		r = a
		goto d
	}
	if uint32(q) < uint32(l2+l3<<2) {
		t = q
		e = a
		goto i
	}
	x = q
	r = a
d:
	*(*int32)(unsafe.Add(d, uint32(l0))) = r
	*(*int32)(unsafe.Add(d, uint32(l1))) = g - r
	return (x - l2) >> 2
c:
	x = l2
	r = s
	goto d
j:
	a = i
	b = u
	goto a
b:
	l = e + 4
	C = int32(*(*uint8)(unsafe.Add(d, uint32(e)+3)))
	if uint32((C+1)&255) < 162 {
		a = l
		b = c
		goto a
	}
	p = j*94 + C - 15134
	if h != 0 {
		goto e
	}
	if 8852 <= uint32(p) {
		goto e
	}
	w = 22490032
f:
	D = int32(*(*uint16)(unsafe.Add(d, uint32(p<<1+w-322))))
	if D == 0 {
		a = l
		b = c
		goto a
	}
	a = l
	b = D
	goto a
g:
	if uint32(g) <= uint32(f) {
		a = f
		b = c
		goto a
	}
	goto b
m:
	if base.B2i32(h == 1)&base.B2i32(uint32(j) < 243) != 0 {
		goto g
	}
	if h != 13 {
		a = f
		b = c
		goto a
	}
	if 231 < uint32(j) {
		a = f
		b = c
		goto a
	}
	if uint32(f) < uint32(g) {
		goto b
	}
	a = f
	b = c
	goto a
k:
	if k == -61 {
		goto h
	}
	if 59 < uint32((k+62)&255) {
		goto h
	}
	if uint32(i) < uint32(g) {
		goto l
	}
h:
	c = -1
	if k != -114 {
		a = i
		b = c
		goto a
	}
	if uint32(g) <= uint32(i) {
		a = i
		b = c
		goto a
	}
	n = e + 2
	E = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	h = E - 161
	if 13 < uint32(h) {
		a = n
		b = c
		goto a
	}
	if int32(1)<<(uint(h)%32)&8195 == 0 {
		a = n
		b = c
		goto a
	}
	if uint32(g) <= uint32(n) {
		a = n
		b = c
		goto a
	}
	f = e + 3
	j = int32(*(*uint8)(unsafe.Add(d, uint32(e)+2)))
	if uint32(j) < 161 {
		a = f
		b = c
		goto a
	}
	if h != 0 {
		goto m
	}
	if uint32(j) < 167 {
		goto g
	}
	if j == 195 {
		a = f
		b = c
		goto a
	}
	if 59 < uint32((j+62)&255) {
		a = f
		b = c
		goto a
	}
	if uint32(f) < uint32(g) {
		goto b
	}
	a = f
	b = c
	goto a
e:
	if h != 1 {
		goto n
	}
	if !(7811 <= uint32(p)) {
		w = 22507424
		goto f
	}
n:
	if h != 13 {
		a = l
		b = c
		goto a
	}
	if 6750 < uint32(p) {
		a = l
		b = c
		goto a
	}
	w = 22522736
	goto f
}
func Fn4046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, b, y, z, A, k, B, C, D, d, f, E, F, G, H int32
	var I, J, K, c, g, L, N, O, P, l, Q, R, S, T, U, n int32
	var o, V, W, X, Y, Z, aa, p, h, i, q, ab, ac, ad, ae, af int32
	var r, s, ag, ah, ai, aj, ak, t, al, am, an, ao, ap, u, aq, ar int32
	var as, at, au, av, e, aw, v, ax, ay, az, aA, aB, w, aC, aD, aE int32
	var aF, aG, aH int32
	_, _ = S, az
	j = 0
	x = m.G0
	b = x - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 636
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 628
	if z == 8 {
		goto d
	}
	k = j
e:
	B = Fn9561(m, y, k, 8556645, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+636))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(H) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+856))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+140))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+632))
	W = *(*int32)(unsafe.Add(a, uint32(b)+628))
	X = *(*int32)(unsafe.Add(a, uint32(o)+856))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, o, V, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 640
	return
d:
	k = l0 + 16
	goto e
a:
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn11869(m, 0, 8914978, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	n = g
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	base.MemoryCopy(m, b+68, i, int32(560))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+524)) = 0
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ab&1 == q {
		e = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae == 0 {
		e = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+68))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+856))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn4094(m, ai, an, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	e = av
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto l
	}
	w = e
m:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	Fn11516(m, aD+524)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	base.MemoryCopy(m, aH, b+68, int32(560))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+856))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+140))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	w = aB
	goto m
}
func Fn4255(m *base.Module) {
	a := m.M
	var h, S, T, u, U, V, b, W, e, X, v, Y, Z, i, aa, d int32
	var w, f, ab, x, c, ac, j, y, z, k, l, n, o, A, B, C int32
	var D, E, F, G, H, I, p, J, K, q, g, ad, ae, L, r, N int32
	var O, af, ag, ah, ai, P, s, aj, t, ak, al, Q, R, am, an, ao int32
	var ap, aq, ar, as, at int64
	_, _, _ = W, ah, an
	h = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < h {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	if u != 0 {
		goto d
	}
e:
	V = m.G0
	b = V - 112
	m.G0 = b
	W = 25543696
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, _consts[42])) = b + 8
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	Y = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = X * (Y + 4)
	if 17 <= uint32(i) {
		goto f
	}
	d = b + 48
g:
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	f = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	c = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	j = f << 2
	if f == 1 {
		goto h
	}
	y = 1
	z = c << (uint(y) % 32)
	k = j
	l = 0
	n = x
	o = c + j
	A = h
i:
	B = d + l
	C = k + d
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	E = base.B2i32(c == D)
	if E == D {
		goto j
	}
k:
	F = d + o
	*(*int32)(unsafe.Add(a, uint32(B+4))) = F
	G = c + n
	if E == 0 {
		goto l
	}
m:
	H = k + z
	I = c + G
	p = A + 2
	if f&2147483646 != p {
		k = H
		l = l + 8
		n = I
		o = o + z
		A = p
		goto i
	}
	if f&y == 0 {
		goto b
	}
	J = I
	K = p
	q = H + d
n:
	*(*int32)(unsafe.Add(a, uint32(d+K<<2))) = q
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, q, J, c)
b:
	g = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < ad {
		goto o
	}
	t = g
p:
	if 17 <= uint32(i) {
		goto q
	}
	Q = t
r:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	*(*int32)(unsafe.Add(a, _consts[44])) = R
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	an = Fn12021(m, am)
	a = m.M
	m.G0 = b + 112
	ao = m.G0
	m.G0 = ao + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.T0[u].(func(*base.Module))(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto e
	}
a:
	return
f:
	aa = Fn27977(m, i)
	a = m.M
	d = aa
	goto g
h:
	J = x
	K = h
	q = j + d
	goto n
j:
	base.MemoryCopy(m, C, n, c)
	goto k
l:
	base.MemoryCopy(m, F, G, c)
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	L = 0
	r = L
	N = g
	O = L
s:
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+r)))
	ah = m.T0[ae].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = O + 1
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if P < aj {
		r = r + 4
		N = s
		O = P
		goto s
	}
	t = s
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn27978(m, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	Q = al
	goto r
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, o, g, p, G, H, q, r, I, J, K, an, L, ao, ap, aq int32
	var ar, as, at, au, av, c, s, t, b, u, aw, ax, v, ay, N, az int32
	var aA, aB, aC, O, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, w int32
	var aO, aP, aQ, P, aR, aS, aT, aU, aV, aW, aX, Q, aY, aZ, R, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, e, x, a9, ba, bb, bc, bd, S int32
	var be, bf, bg, bh, d, bi, T, U, V, y, W, X, Y, z, Z, A int32
	var aa, B, ab, ac, f, h, j, ad, ae, af, C, ag, ah, D, k, ai int32
	var E, l, n, F, aj, ak, al, am, bj, bk, bl, bm int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto k
	}
	o = l1 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = g + 12
	if g != 0 {
		goto l
	}
	G = p
	H = o
m:
	r = G
	I = 0
	J = H
	K = 1
n:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+856))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aq
	c = r
	s = I
	t = K
	b = J
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto r
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	return
s:
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+108))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = au
	c = p
	s = g
	t = 0
	b = o
	goto o
l:
	q = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if q != 0 {
		goto s
	}
	r = p
	I = g
	J = o
	K = 0
	goto n
k:
	G = i + 8
	H = l0 + 32
	goto m
a:
	return
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aw&1 != 0 {
		goto t
	}
	Fn9438(m, u)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto q
t:
	Fn27978(m, u)
	a = m.M
	goto u
f:
	if (d^b)&3 != 0 {
		goto v
	}
	if d&3 == 0 {
		f = d
		h = b
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	if T == 0 {
		goto c
	}
	U = 1
	V = b + U
	y = d + U
	if y&3 == 0 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto c
	}
	X = 2
	Y = b + X
	z = d + X
	if z&3 == 0 {
		goto x
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto c
	}
	A = 3
	aa = b + A
	B = d + A
	if B&A == 0 {
		goto y
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	if ab == 0 {
		goto c
	}
	ac = 4
	f = d + ac
	h = b + ac
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = -2139062144
	if (16843008-j|j)&ad != ad {
		E = f
		l = j
		n = h
		goto g
	}
	ae = f
	af = j
	C = h
z:
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	ag = 4
	ah = C + ag
	D = ae + ag
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = -2139062144
	if (16843008-k|k)&ai == ai {
		ae = D
		af = k
		C = ah
		goto z
	}
	E = D
	l = k
	n = ah
g:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
	if l&255 == 0 {
		goto c
	}
	F = E + 1
	aj = n
A:
	ak = 1
	al = aj + ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am != 0 {
		F = F + ak
		aj = al
		goto A
	}
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj == 0 {
		goto B
	}
h:
	return
i:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(S)+856))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+76))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = bg
	goto f
e:
	x = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if x == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+116))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if t != 0 {
		goto i
	}
	goto e
C:
	a7 = Fn9494(m, 9252460)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = a7
	goto b
r:
	if v != 2057 {
		goto D
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aJ&1 != 0 {
		goto E
	}
	aM = Fn9494(m, 8703390)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
F:
	if t != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if w == 0 {
		goto j
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	P = m.T0[aQ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aO&1 != 0 {
		goto G
	}
	aU = Fn9494(m, P)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	goto e
D:
	if v != 2014 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(N)+856))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+36))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aB != 0 {
		goto H
	}
	if O&1 != 0 {
		goto I
	}
	aH = Fn9494(m, 9220538)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = aH
	goto b
H:
	if O&1 == 0 {
		goto C
	}
	aD = Fn9515(m, 9252460)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
	goto b
I:
	aF = Fn9515(m, 9220538)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
E:
	aK = Fn9515(m, 8703390)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = aK
	goto b
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+856))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	R = m.T0[aZ].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aW&1 != 0 {
		goto J
	}
	a3 = Fn9494(m, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = a3
	goto b
G:
	aS = Fn9515(m, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	goto e
J:
	a1 = Fn9515(m, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = a1
	goto b
v:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = d
	l = bi
	n = b
	goto g
w:
	f = y
	h = V
	goto d
x:
	f = z
	h = Y
	goto d
y:
	f = B
	h = aa
	goto d
B:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn4324(m, bk, bl, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, h, A, j, k, B, l, C, n, o, c int32
	var D, E, F, G, p, H, I, J, q, e, K, r, L, N, O, P int32
	var Q, s, R, g, d, S, T, t, U, f, V, W, X, Y, u, Z int32
	var aa, ab, ac, ad, ae, i, af, ag, ah int32
	_ = aa
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8990680
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	x = Fn9560(m, w, 8495951, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = Fn27939(m, z, b+44, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if base.B2i32(j != 68)&base.B2i32(j != 28) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = Fn27950(m, k, 8425702)
	a = m.M
	l = B + k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 0 {
		goto f
	}
	n = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(o-8)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if D == 0 {
		goto h
	}
	if n != 0 {
		goto i
	}
	p = 262144
j:
	H = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if J != 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	s = Fn27135(m, Q, h, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 <= s {
		goto m
	}
	i = 0
	Fn4465(m, c, i, 7, i, i, 8978074, 1198)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ag = Fn27948(m, c+32, 9209722)
	a = m.M
	if ag != 0 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = l
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	p = 393216
	goto j
k:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = q
	e = *(*int32)(unsafe.Add(a, uint32(c)+92))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == q {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N&-1008 != 0 {
		goto e
	}
	Fn11207(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
p:
	Fn11591(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9493(m, 1, 32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g-8)))
	t = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	f = Fn9228(m, 22760752, d, 0, 8993328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(t)+36))
	u = *(*int32)(unsafe.Add(a, uint32(f)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aa = Fn11296(m, Y, Z, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+64)))
	ae = ad | 16
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(ae)
	goto b
q:
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
o:
	Fn4327(m, c, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, y, Y, h, Z, i, c, aa, q, j, ab, z, ac, r, s, A int32
	var B, C, k, D, l, E, ad, n, F, o, G, ae, af, t, ag, ah int32
	var ai, u, aj, ak, v, H, f, al, b, am, an, ao, I, ap, J, w int32
	var aq, ar, K, as, at, au, d, av, aw, ax, ay, x, az, aA, L, aB int32
	var aC, N, O, P int32
	var p, e, Q, R, S, T, U, V, W, g int64
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 1 {
		goto f
	}
	i = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[50]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto g
	}
	t = c
h:
	if t == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9525(m, 3, 1, ah+16, 0, i)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
f:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return
	}
a:
	return
j:
	u = 0
	if o == u {
		v = u
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+256))
	if aj == 1 {
		v = u
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+468))
	v = ak
d:
	H = *(*int32)(unsafe.Add(a, uint32(n-4)))
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if 90300 <= v {
		goto k
	}
	au = m.G0
	d = au - 32
	m.G0 = d
	av = Fn27136(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967300
	ax = *(*int32)(unsafe.Add(a, uint32(f)+608))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	x = Fn27109(m, f, ay, d+28, d+12, d+16, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	L = aA
n:
	Fn27076(m, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if L != 1 {
		goto o
	}
	N = aC
p:
	O = N
q:
	m.G0 = d + 32
	P = O
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		n = q
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if j == c {
		n = q
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ab&1 != 0 {
		goto s
	}
	C = j
t:
	k = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(k == c)
	if k == c {
		l = D
		goto c
	}
	if k != 0 {
		C = k
		goto t
	}
	l = D
c:
	E = l
u:
	if E == 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	n = ad
e:
	F = n - 8
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	if o != 0 {
		goto j
	}
	G = 0
	Fn11869(m, G, 8915453, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
v:
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	t = af
	goto h
s:
	z = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if z == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+288))
	r = ac
	s = z - 1
x:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	B = base.B2i32(A == c)
	if A == c {
		l = B
		goto c
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	l = B
	goto c
w:
	E = 0
	goto u
i:
	Fn9525(m, 9, 1, 0, 18, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
k:
	al = m.G0
	b = al - 32
	m.G0 = b
	p = -1
	am = Fn27136(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		g = p
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+608))
	I = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if I == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967300
	J = 8
	w = Fn27110(m, f, I, b+24, J, b+J, 0, b+12, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if w == 0 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)+28))
	K = ar
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn27076(m, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if K != 1 {
		g = p
		goto b
	}
	if as != 8 {
		g = p
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	g = e<<(uint(Q)%64) | e&R<<(uint(S)%64) | (e&T<<(uint(U)%64) | e&V<<(uint(W)%64)) | (int64(uint64(e)>>(uint(W)%64))&V | int64(uint64(e)>>(uint(U)%64))&T | (int64(uint64(e)>>(uint(S)%64))&R | int64(uint64(e)>>(uint(Q)%64))))
b:
	m.G0 = b + 32
	P = base.I32_wrap_i64(g)
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9180654
	Fn27161(m, f, 8565907, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = p
	goto b
z:
	K = 7
	goto A
l:
	O = -1
	goto q
m:
	L = 7
	goto n
o:
	N = -1
	goto p
}
func Fn4682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, ak, b, C, al, D, am, an, k, ao, ap, aq, ar, E, F, G int32
	var H, l, as, at, au, I, av, aw, n, ax, ay, J, az, aA, o, K int32
	var aB, aC, aD, aE, p, q, r, s, t, u, aF, aG, aH, aI, aJ, L int32
	var N, aK, c, O, P, Q, R, v, aL, d, aM, aN, e, w, f, h int32
	var i, S, T, U, g, j, V, W, X, aO, Y, aP, x, y, Z, aQ int32
	var aa, ab, aR, z, ac int32
	var A, ad, ae, af, ag, ah, aS, aT, ai, aU, aj int64
	_ = aM
	B = 0
	ak = m.G0
	b = ak - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-5) <= 4294967293 {
		goto k
	}
	D = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 9 {
		goto l
	}
m:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if F != 0 {
		goto n
	}
	G = 9
o:
	if F != 0 {
		goto p
	}
	H = 14
q:
	r = G
	s = D
	t = E
	u = H
d:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	aG = Fn9138(m, as, 2, b+12, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	aK = m.G0
	c = aK - 32
	m.G0 = c
	O = L | N
	if O != 0 {
		goto s
	}
	ac = 0
t:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto e
k:
	Fn9524(m, 3, 4)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		r = 1
		s = B
		t = B
		u = 0
		goto d
	}
a:
	return
f:
	l = l0 - -64
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 4 {
		goto u
	}
	I = 2
	av = Fn9548(m, l, b+8, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		p = l
		q = I
		goto g
	}
v:
	n = l0 + 80
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ax == 4 {
		goto w
	}
	J = 3
	az = Fn9548(m, n, b+4, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		p = n
		q = J
		goto g
	}
x:
	if C == 3 {
		goto b
	}
	o = l0 + 96
	K = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aB == K {
		goto y
	}
	aD = Fn9548(m, o, b, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto b
	}
	p = o
	q = K
g:
	r = 9
	s = p
	t = q
	u = 0
	goto d
l:
	an = *(*int32)(unsafe.Add(a, _consts[51]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if an == ao {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ap == aq {
		goto f
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
n:
	G = E
	goto o
p:
	H = 0
	goto q
u:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	goto b
r:
	Fn9532(m, 1, 8484368, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	if O != 0 {
		goto z
	}
A:
	ad = 1
	ae = A + ad
	if uint64(ae) <= uint64(ad) {
		goto B
	}
	R = 16
	v = c + R
	aL = m.G0
	d = aL - R
	m.G0 = d
	if v != 0 {
		goto C
	}
D:
	m.G0 = d + 16
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ai = aS + aT*1000000
	if A <= ai {
		e = 0
		goto c
	}
	aU = base.I64_div_s(A-ai, int64(1000))
	e = base.I32_wrap_i64(aU)
c:
	w = c + 8
	f = 1
	h = w
	i = 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= S {
		goto F
	}
	if uint32(i) < uint32(f) {
		goto h
	}
G:
	aR = Fn12024(m, w, f, e)
	a = m.M
	z = aR
i:
	ac = z
	goto t
z:
	if L != 0 {
		goto H
	}
	P = 4098
I:
	if N != 0 {
		goto J
	}
	Q = 4097
K:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(Q)
	goto A
H:
	P = 4099
	goto I
J:
	Q = P
	goto K
B:
	if base.I32_wrap_i64(ae)-1 != 0 {
		e = -1
		goto c
	}
	e = 0
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aM = Fn27713(m, 0, 1000, d+8)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ag = 1000000000
	ah = base.I64_div_u_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(v))) = ah
	aN = base.I32_div_u_s(base.I32_wrap_i64(af-ah*ag), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(aN)
	goto D
h:
	h = h + 8
	i = i + 1
	goto E
j:
	if T == U {
		goto G
	}
	g = Fn27977(m, 8)
	a = m.M
	if g != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 48
	z = -1
	goto i
F:
	T = Fn12031(m, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) <= uint32(i) {
		goto j
	}
	if T != U {
		goto j
	}
	goto h
L:
	j = 0
	V = f
M:
	W = j + g
	aj = *(*int64)(unsafe.Add(a, uint32(w+j)))
	*(*int64)(unsafe.Add(a, uint32(W))) = aj
	X = base.I32_wrap_i64(aj)
	if 0 <= X {
		goto N
	}
O:
	Y = V - 1
	if Y != 0 {
		j = j + 8
		V = Y
		goto M
	}
	aP = Fn12024(m, g, f, e)
	a = m.M
	x = g + 6
	y = c + 14
	Z = 1
P:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aQ)
	aa = 8
	ab = Z - 1
	if ab != 0 {
		x = x + aa
		y = y + aa
		Z = ab
		goto P
	}
	Fn27978(m, g)
	a = m.M
	z = aP
	goto i
N:
	aO = Fn12031(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = aO
	goto O
}
func Fn4698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, j, s, t, u, v, w, x, y, z, A, B, g, k int32
	var C, D, e, E, l, F, G, H, n, f, I, J, K, o, L, p int32
	var N, O, P, Q, R, S, T, d, U, V, W, q, X, Y, r, Z int32
	var aa, h, ab, ac, ad, ae int32
	_, _ = R, ab
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	s = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if s != j {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if t|u&8 == 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -17
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -4
	x = Fn9556(m, w, 9287646, c+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if z == 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= A {
		goto d
	}
	Fn9533(m, 5, 9211118, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
b:
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
i:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if v&8 != 0 {
		goto b
	}
	goto j
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if k == 0 {
		goto l
	}
m:
	e = Fn4699(m, g, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 0 {
		goto n
	}
	n = 0
o:
	f = Fn9264(m, e+16, 8990680, 8, 0, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	if f == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p <= 0 {
		goto f
	}
	N = Fn9248(m, f, p, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 <= N {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn8924(m, 0, 2, 8700697, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9230(m, f, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if C == 47 {
		goto b
	}
	D = Fn27963(m, g+16, 9214126)
	a = m.M
	if D != 0 {
		goto b
	}
	goto m
n:
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	G = Fn11503(m, l, 8435288, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = Fn9252(m, f, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		h = 2
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto h
	}
	Fn9438(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	h = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	ab = Fn9230(m, f, 3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto r
	}
	q = 262
s:
	h = q
	goto g
r:
	q = 6
	goto s
}
func Fn4928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, h, i, j, N, d, k, l, O, P, Q, R, S, c, e int32
	var T, U, V, W, n, o, X, Y, p, q, r, Z, aa, s, ab, ac int32
	var t, ad, ae, af, ag, ah, u, ai, aj, v, w, f, x, ak, al, y int32
	var z, am, A, an, ao, ap, aq, ar, as, B, C, g, at int32
	var D, E, au, av, F, G, H, I, aw, ax, J, K int64
	_, _ = T, V
	L = m.G0
	b = L - 208
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto f
	}
	if h == 0 {
		goto c
	}
	d = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 4 {
		goto g
	}
	l = 1
	if k == l {
		goto c
	}
	O = Fn9548(m, d, b+32, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		B = 9
		C = d
		g = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = Q
h:
	x = b + 112
	if 16 <= uint32(f) {
		goto i
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ak == 0 {
		goto j
	}
k:
	y = f << 4
	aw = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(x))) = ax
	z = 0
l:
	if z < 0 {
		goto m
	}
	A = Fn11253(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	Fn11262(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if J == -1 {
		goto n
	}
	Fn9586(m, l1, base.I32_wrap_i64(J))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if K == -1 {
		goto p
	}
	Fn9586(m, l1, base.I32_wrap_i64(K))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = b + 208
	return
d:
	Fn9525(m, B, g, 0, g, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
f:
	i = 1
	j = 0
	Fn9524(m, j, i)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		B = i
		C = j
		g = 0
		goto d
	}
a:
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	f = w
	goto h
c:
	R = Fn11253(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	c = 22787168
	e = 8806238
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = Fn9111(m, b+112, 80, 8568333, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	V = Fn9111(m, b+32, 80, 8563493, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = b + 192
	if 16 <= uint32(n) {
		goto r
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if X == 0 {
		goto s
	}
t:
	p = n << 4
	au = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(o))) = av
	q = 0
u:
	if 0 <= q {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[63])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v != 0 {
		c = c + 8
		e = v
		goto q
	}
	goto b
w:
	u = b + 112
	ai = Fn27955(m, u)
	a = m.M
	Fn9572(m, l1, u, ai, base.I32_wrap_i64(G))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	q = -1
	goto u
s:
	base.MemoryFill(m, int32(25664352), int32(255), int32(256))
	D = 1024
	*(*int64)(unsafe.Add(a, _consts[64])) = D
	*(*int64)(unsafe.Add(a, _consts[65])) = D
	E = 8388608
	*(*int64)(unsafe.Add(a, _consts[66])) = E
	*(*int64)(unsafe.Add(a, _consts[67])) = E
	Y = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(Y)
	goto t
v:
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if F == -1 {
		goto x
	}
	s = b + 32
	ab = Fn27955(m, s)
	a = m.M
	Fn9572(m, l1, s, ab, base.I32_wrap_i64(F))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
y:
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if G != -1 {
		goto w
	}
	t = b + 112
	ad = Fn27955(m, t)
	a = m.M
	Fn9578(m, l1, t, ad, 8904242, 9)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
x:
	r = b + 32
	Z = Fn27955(m, r)
	a = m.M
	Fn9578(m, l1, r, Z, 8904242, 9)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto y
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	z = -1
	goto l
j:
	base.MemoryFill(m, int32(25664352), int32(255), int32(256))
	H = 1024
	*(*int64)(unsafe.Add(a, _consts[64])) = H
	*(*int64)(unsafe.Add(a, _consts[65])) = H
	I = 8388608
	*(*int64)(unsafe.Add(a, _consts[66])) = I
	*(*int64)(unsafe.Add(a, _consts[67])) = I
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(al)
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[63])) = am
	goto b
n:
	Fn9593(m, l1, 8904242, 9)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
p:
	Fn9593(m, l1, 8904242, 9)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aH, c, aI, b, u, aJ, v, T, U, aK, aL, aM, j, w, aN int32
	var V, W, aO, aP, x, y, z, A, aQ, aR, B, aS, aT, X, Y, aU int32
	var aV, aW, aX, aY, Z, f, C, D, E, g, F, G, H, I, J, K int32
	var L, N, aa, ab, ac, ad, aZ, k, ae, h, a0, af, l, ag, d, ah int32
	var ai, a1, aj, O, ak, al, n, am, an, a2, o, ao, ap, a3, aq, ar int32
	var a4, P, as, p, Q, i, a5, at, au, av, q, a6, aw, ax, e, ay int32
	var R, a7, az, r, aA, aB, S, aC, aD, a8, s, aE, aF, a9, aG, ba int32
	_ = aX
	t = 0
	aH = m.G0
	c = aH - 16
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(u) {
		goto i
	}
	if u == 0 {
		goto j
	}
	v = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 4 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	j = 0
e:
	if u != 2 {
		goto l
	}
	w = l0 - -64
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aN == 4 {
		goto m
	}
	W = 2
	aO = Fn9548(m, w, c+8, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto n
	}
	x = 0
	y = w
	z = W
	A = 9
f:
	Fn9525(m, A, z, 0, x, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
b:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	C = 4
	E = Z
	F = b + 24
	H = 1
	f = C
	D = E
	g = F
	G = H
o:
	I = 30
	J = 1812433253
	K = f + (int32(uint32(D)>>(uint(I)%32))^D)*J - 3
	*(*int32)(unsafe.Add(a, uint32(g-12))) = K
	L = f + (int32(uint32(K)>>(uint(I)%32))^K)*J - 2
	*(*int32)(unsafe.Add(a, uint32(g-8))) = L
	N = f + (int32(uint32(L)>>(uint(I)%32))^L)*J - 1
	*(*int32)(unsafe.Add(a, uint32(g-4))) = N
	if base.B2i32(f == 624) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 624
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ != 0 {
		goto q
	}
	k = ac
	ae = ad
r:
	h = b + k
	a0 = *(*int32)(unsafe.Add(a, uint32(h+1596)))
	af = h + 12
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a0 ^ int32(uint32(l&2147483646|ae&-2147483648)>>(uint(ag)%32)) ^ (0-l&ag)&-1727483681
	if k == 904 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+1600)))
	P = *(*int32)(unsafe.Add(a, uint32(h+16)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 ^ int32(uint32(P&2147483646|l&-2147483648)>>(uint(as)%32)) ^ (0-P&as)&-1727483681
	k = k + 8
	ae = P
	goto r
c:
	aU = Fn4936(m, c+12, 4, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != -1 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[68]))
	aX = Fn9980(m, aW, 8932933, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
l:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if j == Y {
		goto b
	}
	goto c
g:
	if B != 0 {
		goto t
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if j == X {
		goto b
	}
	goto c
n:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aR
	goto g
i:
	Fn9524(m, 0, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		x = 0
		y = t
		z = t
		A = 1
		goto f
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto c
u:
	aL = Fn9548(m, v, c+12, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto v
	}
	j = 0
	goto e
k:
	U = 1
	if T != U {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = 1
	goto e
v:
	x = 1
	y = v
	z = U
	A = 9
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	B = V
	goto g
t:
	if B == 1 {
		goto w
	}
	Fn9533(m, 2, 9065012, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
w:
	Fn11863(m, 8192, 8912497, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	if j != 0 {
		goto c
	}
	goto b
p:
	aa = (int32(uint32(N)>>30) ^ N) * 1812433253
	*(*int32)(unsafe.Add(a, uint32(g))) = f + aa
	ab = 4
	C = f + ab
	E = aa + (G + 3)
	F = g + 16
	H = G + ab
	f = C
	D = E
	g = F
	G = H
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto d
q:
	p = ac
	Q = ad
x:
	i = b + p
	a5 = *(*int32)(unsafe.Add(a, uint32(i+1596)))
	at = 0
	au = 1
	av = i + 12
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a5 ^ (at-Q&au)&-1727483681 ^ int32(uint32(q&2147483646|Q&-2147483648)>>(uint(au)%32))
	if base.B2i32(p == 904) == at {
		goto y
	}
	e = i - 896
	ay = -396
	R = q
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	az = 0
	r = 1
	aA = -1727483681
	aB = e + 912
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 2147483646
	aD = -2147483648
	*(*int32)(unsafe.Add(a, uint32(e+908))) = a7 ^ (az-R&r)&aA ^ int32(uint32(S&aC|R&aD)>>(uint(r)%32))
	a8 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+916)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 ^ (az-S&r)&aA ^ int32(uint32(s&aC|S&aD)>>(uint(r)%32))
	aE = e + 8
	aF = ay + 2
	if aF != 0 {
		e = aE
		ay = aF
		R = s
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e+916))) = a9 ^ (0-s&aG)&-1727483681 ^ int32(uint32(ba&2147483646|s&-2147483648)>>(uint(aG)%32))
	goto h
s:
	d = h - 896
	ah = -396
	ai = l
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = d + 912
	O = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 2147483646
	al = -2147483648
	n = 1
	am = 0
	an = -1727483681
	*(*int32)(unsafe.Add(a, uint32(d+908))) = a1 ^ int32(uint32(O&ak|ai&al)>>(uint(n)%32)) ^ (am-O&n)&an
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = *(*int32)(unsafe.Add(a, uint32(d+916)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 ^ int32(uint32(o&ak|O&al)>>(uint(n)%32)) ^ (am-o&n)&an
	ao = d + 8
	ap = ah + 2
	if ap != 0 {
		d = ao
		ah = ap
		ai = o
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(d+916))) = a3 ^ int32(uint32(aq&2147483646|o&-2147483648)>>(uint(ar)%32)) ^ (0-aq&ar)&-1727483681
	goto h
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+1600)))
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a6 ^ (0-q&aw)&-1727483681 ^ int32(uint32(ax&2147483646|q&-2147483648)>>(uint(aw)%32))
	p = p + 8
	Q = ax
	goto x
}
func Fn4981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, x, b, e, y, z, A, B, C, D, i, j, E, f, F, G int32
	var k, H, I, g, J, l, n, K, L, o, p, q, r, s, t, N int32
	var O, c, u, d, P, Q, R, S, T, U, V, W, v, X, Y, Z int32
	var aa, ab, ac, ad, ae, w int32
	var af, ag int64
	h = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == h {
		goto d
	}
	i = 1
	if base.B2i32(e != i)&base.B2i32(uint32(e) < 3) == 0 {
		goto e
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 4 {
		goto f
	}
	k = 1
	H = Fn9548(m, f, b+12, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		o = f
		p = k
		goto g
	}
h:
	g = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 4 {
		goto i
	}
	n = 2
	K = Fn9548(m, g, b+8, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	o = g
	p = n
g:
	q = o
	r = 9
	s = p
k:
	t = 0
	Fn9525(m, r, s, t, t, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if z == 0 {
		goto l
	}
m:
	m.T0[y].(func(*base.Module, int32, int32))(m, b+16, 25545748)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(D) >> 1)
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	Fn4943(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = 1
		*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(B)
		goto m
	}
a:
	return
c:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < d {
		goto n
	}
	if u&1 == 0 {
		goto o
	}
p:
	Z = *(*int32)(unsafe.Add(a, _consts[71]))
	if Z == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, b+16, 25545748)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	w = d + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(ag)>>1)), float64(4.656612873077393e-10))))
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = O
	goto c
e:
	j = 2
	Fn9524(m, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	r = i
	s = h
	goto k
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l
	goto c
n:
	if u&1 == 0 {
		goto s
	}
t:
	R = *(*int32)(unsafe.Add(a, _consts[71]))
	if R == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[V].(func(*base.Module, int32, int32))(m, b+16, 25545748)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	v = c + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(af)>>1)), float64(4.656612873077393e-10))))
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	Fn4943(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(Q)
	goto t
u:
	S = *(*int32)(unsafe.Add(a, _consts[72]))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, 25545748, c, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = T
	goto v
o:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	Fn4943(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(Y)
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, 25545748, d, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = ab
	goto r
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, H, b, q, I, l, J, K, r, s, L, t, n, N, O, u int32
	var P, Q, v, w, R, f, o, x, y, z, S, g, h, i, j, T int32
	var U, c, A, B, V, W, X, Y, Z, aa, ab, ac, ad, ae, C, af int32
	var ag, k, D, E, d, ah, ai, aj, ak, F, al, am, an, G, ao, ap int32
	var p int32
	e = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967293 {
		goto h
	}
	l = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto i
	}
	r = 1
	s = Fn9542(m, l, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s != 0 {
		t = s
		goto e
	}
	g = l
	h = 9
	i = r
	j = 4
c:
	Fn9525(m, h, i, 0, j, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = -1
f:
	m.G0 = b + 32
	return p
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if A == 0 {
		goto j
	}
	W = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, A+base.B2i32(c != 0)+4, l2, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn5481(m, b+16, t, l1, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
l:
	Fn5441(m, b+16, 9050782, 6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn5476(m, b+16, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C != 0 {
		goto m
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	p = 0
	goto f
o:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	c = U
	goto d
h:
	Fn9524(m, 3, 4)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		g = e
		h = 1
		i = e
		j = 0
		goto c
	}
a:
	return 0
e:
	n = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto p
	}
	u = 2
	P = Fn9548(m, n, b+12, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	g = n
	h = 9
	i = u
	j = 0
	goto c
i:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	t = K
	goto e
g:
	v = l0 + 80
	w = 9
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if R != 7 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if q == 3 {
		c = e
		goto d
	}
	o = l0 + 96
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if x == 6 {
		goto o
	}
	if x == 1 {
		c = e
		goto d
	}
	y = 4
	z = Fn9542(m, o, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto d
	}
	g = o
	h = w
	i = y
	j = 5
	goto c
p:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	goto g
q:
	g = v
	h = w
	i = 3
	j = 6
	goto c
j:
	B = 0
	Fn8924(m, B, 2, 8887813, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = -1
	goto f
k:
	Fn5479(m, b+16, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = ag
	D = C
r:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if E != 6 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn5479(m, b+16, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	G = D - 1
	if G != 0 {
		k = k + (af<<1&8 ^ 24)
		D = G
		goto r
	}
	goto n
s:
	if E == 0 {
		goto b
	}
	d = Fn11646(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn5479(m, b+16, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, ac, b, f, r, ad, h, ae, af, s, t, ag, u, v, i, w int32
	var x, y, ah, ai, d, j, z, A, B, aj, ak, e, k, al, am, C int32
	var an, ao, D, E, F, G, H, ap, I, J, K, L, N, O, l, n int32
	var o, P, Q, R, S, aq, g, T, U, V, p, W, X, Y, Z, ar int32
	var as, aa, at, au, av, ab, aw, ax, ay, az, aA, aB, q int32
	c = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto m
	}
	h = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto n
	}
	s = 1
	t = Fn9542(m, h, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t != 0 {
		u = t
		goto c
	}
	l = h
	n = s
	o = 4
d:
	P = 9
	Q = l
	R = o
	S = n
o:
	Fn9525(m, P, S, 0, R, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = -1
e:
	m.G0 = b + 32
	return q
f:
	Fn5440(m, b+16, Z+V, 9067193, 5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn5479(m, b+16, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if W == 0 {
		goto p
	}
q:
	if X == 0 {
		goto r
	}
s:
	ab = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab <= aw {
		goto t
	}
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB
	q = ab
	goto e
h:
	if g != 0 {
		goto u
	}
	T = 1
v:
	U = 0
	V = T
	p = g
	W = base.B2i32(g == U)
	X = v
	Y = c
	Z = U
	goto f
m:
	r = 1
	Fn9524(m, r, 4)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		P = r
		Q = c
		R = c
		S = c
		goto o
	}
a:
	return 0
c:
	v = 1
	if f == v {
		g = c
		goto h
	}
	i = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w != 6 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	d = ai
i:
	if uint32(f) < 3 {
		g = d
		goto h
	}
	j = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 6 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	e = ak
j:
	if f != 4 {
		goto b
	}
	k = l0 + 96
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if al == 4 {
		goto y
	}
	C = 4
	an = Fn9548(m, k, b+12, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	l = k
	n = C
	o = 0
	goto d
n:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	u = af
	goto c
k:
	l = N
	n = O
	o = 5
	goto d
w:
	if w == 1 {
		d = c
		goto i
	}
	x = 2
	y = Fn9542(m, i, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto i
	}
	N = i
	O = x
	goto k
x:
	if z == 1 {
		e = c
		goto j
	}
	A = 3
	B = Fn9542(m, j, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if B == 0 {
		N = j
		O = A
		goto k
	}
	e = B
	goto j
b:
	if d != 0 {
		goto z
	}
	D = e
A:
	if D == 0 {
		goto B
	}
C:
	H = 0
	Fn8924(m, H, 2, 9221829, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = -1
	goto e
y:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	goto b
l:
	I = 0
	if d != 0 {
		goto D
	}
	J = 1
E:
	K = 0
	if K <= F {
		goto F
	}
	L = K
G:
	V = base.B2i32(e != I) + J
	p = d
	W = base.B2i32(d == I)
	X = E
	Y = e
	Z = L
	goto f
z:
	D = 0
	goto A
B:
	E = base.B2i32(e == 0)
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == -1 {
		goto l
	}
	G = 0
	if base.B2i32(d == G)|E == G {
		goto l
	}
	goto C
D:
	J = 2
	goto E
F:
	L = 2
	goto G
u:
	T = 2
	goto v
p:
	aa = 16
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn5480(m, b+aa, p+aa, at, l1, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	Fn5479(m, b+16, Y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
t:
	Fn5441(m, b+16, 9022587, 5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, D, b, E, F, G, q, r, H, I, s, J, K, f, i, t int32
	var u, L, j, k, v, l, w, N, O, P, x, n, d, Q, y, R int32
	var o, S, z, T, e, U, V, W, X, Y, Z, A, aa, B, ab, ac int32
	var g, c, ad, ae, af, p, ag, C, ah, ai int32
	var aj int64
	_ = X
	h = 0
	D = m.G0
	b = D - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	q = 16
	*(*int32)(unsafe.Add(a, uint32(b+q))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 108
	if F == 8 {
		goto e
	}
	r = h
f:
	H = Fn9561(m, E, r, 8719147, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if J == 8 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
e:
	r = l0 + q
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if t < u {
		goto k
	}
l:
	n = 0
m:
	if n == 0 {
		goto n
	}
	d = Fn9460(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int64)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	e = Fn9459(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1312899923
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = Fn10029(m, n, b+80, l1, W-1, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if Z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ad != 10 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if C&65280 != 0 {
		goto r
	}
s:
	Fn11796(m, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(K-8)))
	if f != 0 {
		goto j
	}
	goto i
k:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = L
	k = t
	v = u
t:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l != i {
		goto u
	}
v:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = P - k
	goto m
d:
	x = v - 1
	if x != 0 {
		j = j + 4
		k = k - 16
		v = x
		goto t
	}
	goto l
u:
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if w != N {
		goto d
	}
	O = Fn27942(m, i+16, l+16, w)
	a = m.M
	if O != 0 {
		goto d
	}
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if S&64 != 0 {
		goto w
	}
	z = 262
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	goto p
w:
	z = 6
	goto x
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	goto s
}
func Fn6223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, e, q, F, G, r, H, s, I, J, K, L int32
	var t, c, N, O, P, Q, j, k, f, u, R, S, T, l, v, U int32
	var g, V, W, w, X, Y, Z, aa, ab, ac, ad, x, d, ae, af, ag int32
	var ah, n, o, h, y, ai, aj, ak, p, z, al, i, am, an, A, ao int32
	var ap, aq, ar, as int32
	_, _, _, _ = P, aa, ag, ar
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto g
	}
h:
	r = 0
	Fn11869(m, r, 8491073, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(q)+16))
	G = *(*int32)(unsafe.Add(a, _consts[74]))
	if F == G {
		goto b
	}
	goto h
i:
	J = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(L)+36))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if c != 0 {
		goto j
	}
	x = t
k:
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if d == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, _consts[75]))
	ag = Fn9569(m, b, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(n-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(n-16))) = d
	*(*int32)(unsafe.Add(a, uint32(n-12))) = ae
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = h
	y = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ai&64 == 0 {
		goto l
	}
	p = o
	z = y
m:
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = z
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	A = 262
o:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+352))
	ar = Fn11285(m, ao, aq, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if I != 0 {
		goto i
	}
	goto f
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, _consts[75]))
	P = Fn9569(m, b, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(j-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(j-16))) = c
	*(*int32)(unsafe.Add(a, uint32(j-12))) = N
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = f
	u = 6
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if R&64 == 0 {
		goto p
	}
	l = k
	v = u
q:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = v
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = w
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+348))
	aa = Fn11285(m, X, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	x = ad
	goto k
p:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	v = 262
	goto q
r:
	w = u
	goto s
l:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ak
	z = 262
	goto m
n:
	A = y
	goto o
}
func Fn6244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, e, o, I, J, p, K, L, N, q, O, r int32
	var P, s, Q, t, R, h, u, i, S, j, T, U, v, V, k, w int32
	var x, W, y, X, c, d, Y, Z, aa, g, ab, ac, f, ad, z, A int32
	var B, C, ae, af, l, n, ag, D int32
	_ = T
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if e == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	Fn11740(m, b+72, 9291202, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if r != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = u + 2
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(i) < uint32(S) {
		k = i
		w = h
		x = u
		goto p
	}
	j = i
q:
	T = Fn11736(m, b+72, j, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = j
	w = v
	x = V
p:
	W = 2653
	*(*uint16)(unsafe.Add(a, uint32(w+x)+16)) = uint16(W)
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(y+k)+16)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(Y) <= uint32(d) {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != 1 {
		goto c
	}
	g = Fn9490(m, c, 1, d, 24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ac & -513
	l = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	n = l
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ag&64 != 0 {
		goto t
	}
	D = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
b:
	m.G0 = b + 80
	return
e:
	Fn9523(m)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o != 0 {
		goto v
	}
w:
	p = 0
	Fn11869(m, p, 8491073, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
v:
	I = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	if I == J {
		goto b
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Fn11740(m, b+72, 9291219, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn11740(m, b+72, 9291219, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Fn11740(m, b+72, 9291195, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11740(m, b+72, 9294998, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	j = 2
	goto q
r:
	n = c
	goto s
c:
	f = Fn9485(m, d&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(z) {
		goto x
	}
	A = z
y:
	B = A + 1
	if B != 0 {
		goto z
	}
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		l = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af - 1
	l = f
	goto d
x:
	A = d
	goto y
z:
	C = 16
	base.MemoryCopy(m, f+C, c+C, B)
	goto A
t:
	D = 6
	goto u
}
func Fn7051(m *base.Module, l0 int32) {
	a := m.M
	var i, k, j, l, n, F, G, H, I, J, K, o, p, L, q, N int32
	var O, b, r, P, s, Q, c, t, R, u, S, d, v, T, w, U int32
	var e, x, V, y, W, f, z, X, A, Y, g, B, Z, C, aa, h int32
	var D, ab, E, ac int32
	i = l0 - 88
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != 0 {
		goto i
	}
j:
	Fn11595(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	if t&128 != 0 {
		goto l
	}
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	w = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto d
	}
	if v&128 != 0 {
		goto m
	}
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if e == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto e
	}
	if x&128 != 0 {
		goto n
	}
	Fn9438(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&64 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto f
	}
	if z&128 != 0 {
		goto o
	}
	Fn9438(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if g == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B&64 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto g
	}
	if B&128 != 0 {
		goto p
	}
	Fn9438(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if h == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if D&64 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ab - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto h
	}
	if D&128 != 0 {
		goto q
	}
	Fn9438(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	return
i:
	j = l0 - 84
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= l {
		goto r
	}
	q = k
s:
	Fn9438(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto j
r:
	n = l
t:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(F+n*40)))
	Fn11459(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11796(m, I+J*40+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = o - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if 0 < o {
		n = p
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	q = L
	goto s
a:
	return
k:
	Fn27978(m, b)
	a = m.M
	goto b
l:
	Fn27978(m, c)
	a = m.M
	goto c
m:
	Fn27978(m, d)
	a = m.M
	goto d
n:
	Fn27978(m, e)
	a = m.M
	goto e
o:
	Fn27978(m, f)
	a = m.M
	goto f
p:
	Fn27978(m, g)
	a = m.M
	goto g
q:
	Fn27978(m, h)
	a = m.M
	return
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aq, d, G, H, ar, c, I, f, J, as, at, q, r, au, K int32
	var s, L, j, k, av, N, aw, ax, O, t, P, u, g, Q, R, S int32
	var v, T, ay, l, az, U, aA, aB, aC, aD, aE, n, aF, w, x, aG int32
	var V, y, z, A, W, X, Y, B, Z, C, aa, h, aH, aI, D, aJ int32
	var aK, ab, i, aL, aM, aN, aO, aP, aQ, aR, ac, aS, aT, aU, ad, ae int32
	var af, aV, E, ag, aW, aX, o, ah, aY, aZ, a0, ai, F, a1, aj, a2 int32
	var ak, al, a3, am, an, a4, a5, a6, ao, b, a7, a8, ap, e int32
	_, _, _ = as, aD, aO
	p = 0
	aq = m.G0
	d = aq - 48
	m.G0 = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 10 {
		goto k
	}
	c = l2
	I = G
l:
	switch I&255 - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak == 10 {
		goto o
	}
	am = c
	an = ak
p:
	switch an&255 - 2 {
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
		ao = 8710061
	}
F:
	b = ao
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	Fn8924(m, 0, 2, 8679255, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a8 != 0 {
		goto G
	}
	ap = 0
H:
	e = ap
b:
	m.G0 = d + 48
	return e
n:
	aS = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(d) <= uint32(aS) {
		goto I
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ag != 0 {
		goto L
	}
M:
	F = 0
N:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a1 == 0 {
		e = F
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a2 & -33
	e = F
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J == 0 {
		goto O
	}
	q = J
P:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r+(au|q)<<2)))
	if K == -1 {
		goto Q
	}
	s = K + r
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L == f {
		u = s
		goto f
	}
	j = s
	k = L
R:
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if av != q {
		goto d
	}
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N != aw {
		goto d
	}
	ax = Fn27942(m, k+16, f+16, N)
	a = m.M
	if ax == 0 {
		u = j
		goto f
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto S
	}
	t = O + r
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if P != f {
		j = t
		k = P
		goto R
	}
	u = t
f:
	g = u
g:
	if g == 0 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 12 {
		goto T
	}
	v = g
	T = Q
U:
	if T == 10 {
		goto V
	}
	l = v
W:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if az != 0 {
		goto X
	}
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = Fn11285(m, aB, aC, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	e = p
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	c = H + 8
	I = ar
	goto l
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	if n != w {
		goto Z
	}
aa:
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	if aa == 0 {
		goto e
	}
	h = aa
ab:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aH == 8 {
		goto ac
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != 0 {
		goto ad
	}
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ab != 0 {
		h = ab
		goto ab
	}
e:
	i = 0
af:
	if i == 0 {
		e = p
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = Fn11285(m, aM, aN, d+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	e = p
	goto b
O:
	as = Fn11765(m, f)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = at
	goto P
Q:
	g = 0
	goto g
S:
	g = 0
	goto g
T:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if S == 0 {
		goto h
	}
	v = R
	T = S
	goto U
V:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	l = ay + 8
	goto W
X:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
	goto Y
c:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	Fn8924(m, 0, 2, 9032346, d+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	if aR != 0 {
		goto ag
	}
	ac = 0
ah:
	e = ac
	goto b
Z:
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != aG {
		goto i
	}
	V = 16
	y = 0
	if x == y {
		C = y
		goto j
	}
	z = n + V
	A = w + V
	W = x
ai:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if X == Y {
		goto aj
	}
	C = X - Y
j:
	if C != 0 {
		goto i
	}
	goto aa
aj:
	B = 1
	Z = W - B
	if Z != 0 {
		z = z + B
		A = A + B
		W = Z
		goto ai
	}
	C = y
	goto j
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = aI
	goto af
ad:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aJ != 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aK != 0 {
		goto e
	}
	goto ae
ag:
	ac = -1
	goto ah
I:
	Fn10088(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	e = -1
	goto b
J:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ae | 32
		goto K
	}
	af = 0
	Fn11869(m, af, 8905902, af)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	e = -1
	goto b
L:
	aW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+16))
	o = aX
	ah = ag
ak:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aY != 0 {
		goto al
	}
am:
	ai = ah - 1
	if ai != 0 {
		o = o + (aW<<1&8 ^ 24)
		ah = ai
		goto ak
	}
	goto M
al:
	aZ = Fn7185(m, l0, l1, o, l3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ == -1 {
		F = -1
		goto N
	}
	goto am
D:
	ao = 8704188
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
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b = a6 + 16
	goto a
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = al + 8
	an = a3
	goto p
G:
	ap = -1
	goto H
}
func Fn7210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, a0, b, ab, a1, ac, a2, ad, a3, ae, af, ag, ah, a4, a5, a6 int32
	var z, ai, a7, a8, i, aj, ak, al, a9, am, j, k, o, an, ba, bb int32
	var bc, ao, bd, ap, be, aq, ar, p, bf, bg, as, A, l, bh, bi, bj int32
	var bk, bl, d, c, B, q, bm, C, D, g, at, E, au, F, av, G int32
	var aw, ax, ay, H, bn, az, I, aA, aB, r, bo, e, s, aC, bp, bq int32
	var br, aD, bs, aE, bt, aF, aG, t, bu, bv, aH, J, K, aI, bw, bx int32
	var L, N, by, aJ, O, aK, u, v, bz, aL, bA, bB, aM, P, aN, Q int32
	var R, w, aO, n, S, x, bC, T, U, h, aP, V, aQ, W, aR, X int32
	var aS, aT, aU, Y, bD, aV, Z, aW, aX, y, bE, f, bF, bG, bH, bI int32
	var bJ, bK, aY, bL, aZ int32
	_, _, _, _ = bj, bw, bG, bI
	aa = 0
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	ab = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != ab {
		goto q
	}
	ad = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 7 {
		goto r
	}
	ae = 1
	af = ad
	ag = 9
	ah = 6
s:
	Fn9525(m, ag, ae, 0, ah, af)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	m.G0 = b + 32
	return
r:
	a5 = Fn11253(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ai == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i = a8
	aj = ai
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch ak {
	case 0:
		goto b
	default:
		am = ak
		j = i
	case 10:
		goto u
	}
v:
	switch am&255 - 4 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	aY = 0
	Fn8924(m, aY, 2, 8918973, aY)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	aZ = aj - 1
	if aZ != 0 {
		i = i + (a7<<1&8 ^ 24)
		aj = aZ
		goto t
	}
	goto j
q:
	ac = 1
	Fn9524(m, ac, ac)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		ae = aa
		af = aa
		ag = ab
		ah = 0
		goto s
	}
a:
	return
u:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = a9
	j = al + 8
	goto v
x:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < B {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B <= 47 {
		goto y
	}
z:
	C = c + 16
	D = b + 8
	g = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = base.B2i32(at == 45)
	au = C + E
	F = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(F == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		e = g
		goto c
	}
	av = q - E
	if 10 < av {
		e = g
		goto c
	}
	if base.B2i32(av == 10)&base.B2i32(51 <= F) != 0 {
		e = g
		goto c
	}
	G = F - 48
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	if at == 45 {
		goto A
	}
	aw = 1
B:
	if q != aw {
		goto C
	}
	r = G
D:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bo == 45 {
		goto E
	}
	if r < 0 {
		e = g
		goto c
	}
F:
	e = 1
c:
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bp&4 != 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+(bt|s)<<2)))
	if aF == -1 {
		J = aC
		goto g
	}
	aG = aF
H:
	t = aG + aE
	bu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bu != s {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bv != 0 {
		goto k
	}
	K = t
l:
	w = K
I:
	if w == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bK + 1
	goto b
w:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	an = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ba&4 != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(be|o)<<2)))
	if aq == -1 {
		A = an
		goto h
	}
	ar = aq
L:
	p = ar + ap
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bf != o {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bg != 0 {
		goto m
	}
	l = p
n:
	if l == 0 {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
	goto b
h:
	l = A
	goto n
K:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(o) < uint32(bb) {
		goto N
	}
O:
	l = 0
	goto n
N:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = bc + o<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bd != 0 {
		A = ao
		goto h
	}
	goto O
P:
	A = an
	goto h
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if as != -1 {
		ar = as
		goto L
	}
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = Fn11299(m, bh, bi, b+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
e:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI == 0 {
		goto Q
	}
	L = aI
R:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(N+(by|L)<<2)))
	if aJ == -1 {
		goto S
	}
	O = aJ + N
	aK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aK == c {
		Q = O
		goto o
	}
	u = O
	v = aK
T:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bz != L {
		goto i
	}
	if v == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL != bA {
		goto i
	}
	bB = Fn27942(m, v+16, c+16, aL)
	a = m.M
	if bB == 0 {
		Q = u
		goto o
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aM == -1 {
		goto U
	}
	P = aM + N
	aN = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aN != c {
		u = P
		v = aN
		goto T
	}
	Q = P
o:
	R = Q
p:
	w = R
	goto I
y:
	if B != 45 {
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((bm-58)&255) < 246 {
		goto e
	}
	goto z
A:
	aw = 2
	goto B
C:
	ax = E ^ -1 + q
	ay = G
	H = au + 1
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	az = (bn - 48) & 255
	if 9 < uint32(az) {
		e = g
		goto c
	}
	I = ay*10 + az
	*(*int32)(unsafe.Add(a, uint32(D))) = I
	aA = 1
	aB = ax - aA
	if aB != 0 {
		ax = aB
		ay = I
		H = H + aA
		goto V
	}
	r = I
	goto D
E:
	if r-1 < 0 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0 - r
	goto F
g:
	K = J
	goto l
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(s) < uint32(bq) {
		goto W
	}
X:
	K = 0
	goto l
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = br + s<<4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if bs != 0 {
		J = aD
		goto g
	}
	goto X
Y:
	J = aC
	goto g
k:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aH != -1 {
		aG = aH
		goto H
	}
	goto Y
Q:
	bw = Fn11765(m, c)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = bx
	goto R
S:
	R = 0
	goto p
U:
	R = 0
	goto p
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(n)+16)))
	if 57 < S {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S <= 47 {
		goto Z
	}
aa:
	T = n + 16
	U = b + 28
	h = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = base.B2i32(aP == 45)
	aQ = T + V
	W = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if base.B2i32(W == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		f = h
		goto d
	}
	aR = x - V
	if 10 < aR {
		f = h
		goto d
	}
	if base.B2i32(aR == 10)&base.B2i32(51 <= W) != 0 {
		f = h
		goto d
	}
	X = W - 48
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	if aP == 45 {
		goto ab
	}
	aS = 1
ac:
	if x != aS {
		goto ad
	}
	y = X
ae:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bE == 45 {
		goto af
	}
	if y < 0 {
		f = h
		goto d
	}
ag:
	f = 1
d:
	if f == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = Fn11299(m, aO, bF, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
f:
	bI = Fn11284(m, aO, n, b+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
Z:
	if S != 45 {
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if uint32((bC-58)&255) < 246 {
		goto f
	}
	goto aa
ab:
	aS = 2
	goto ac
ad:
	aT = V ^ -1 + x
	aU = X
	Y = aQ + 1
ah:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aV = (bD - 48) & 255
	if 9 < uint32(aV) {
		f = h
		goto d
	}
	Z = aU*10 + aV
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	aW = 1
	aX = aT - aW
	if aX != 0 {
		aT = aX
		aU = Z
		Y = Y + aW
		goto ah
	}
	y = Z
	goto ae
af:
	if y-1 < 0 {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - y
	goto ag
}
func Fn7296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aq, f, J, ar, K, as, n, at, L, N, au, O, av, o, P int32
	var Q, aw, w, x, y, z, ax, R, p, g, ay, az, c, aA, S, T int32
	var aB, q, d, b, aC, U, aD, aE, aF, A, V, W, B, h, C, X int32
	var Y, D, e, E, i, Z, F, aa, ab, r, s, ac, ad, aG, ae, aH int32
	var af, ag, ah, G, aI, t, ai, j, k, H, aJ, aK, u, I, aj, ak int32
	var al, aL, aM, aN, am, an, aO, aP, aQ, aR, aS, aT, l, ao, aU, ap int32
	var aV int32
	_ = aE
	v = 0
	aq = m.G0
	f = aq - 16
	m.G0 = f
	J = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != J {
		goto j
	}
	n = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at != 6 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		o = O
		goto g
	}
	av = *(*int32)(unsafe.Add(a, 12))
	R = 0
	p = av
l:
	if p != 0 {
		goto m
	}
n:
	Fn9533(m, 1, 8421096, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
c:
	Fn9525(m, w, x, 0, z, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
j:
	K = 1
	Fn9524(m, K, K)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		w = J
		x = v
		y = v
		z = v
		goto c
	}
a:
	return
g:
	P = 16
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = Fn27955(m, o+P)
	a = m.M
	if Q == aw {
		R = o
		p = Q
		goto l
	}
	w = 9
	x = 1
	y = n
	z = P
	goto c
k:
	L = 1
	N = Fn9542(m, n, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if N != 0 {
		o = N
		goto g
	}
	w = 9
	x = L
	y = n
	z = 16
	goto c
o:
	c = Fn9496(m, g, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = 61
	T = Fn27947(m, g, S)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aB == S {
		goto p
	}
	q = 0
q:
	if q != 0 {
		goto r
	}
	d = p
s:
	b = Fn9485(m, d&-8+24)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	U = b + 16
	if d != 0 {
		goto t
	}
u:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(d+U))) = uint8(aD)
	aE = Fn11308(m, 25551900, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[78]))
	if A == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto h
	}
	W = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = V
	C = A + 4
v:
	if B == 0 {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X == 0 {
		goto x
	}
	Y = 1
	D = h + Y
	e = W
	E = B - Y
	i = X
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != Z {
		r = e
		s = i
		goto d
	}
	if Z == 0 {
		r = e
		s = i
		goto d
	}
	if E == 0 {
		r = e
		s = i
		goto d
	}
	F = 1
	aa = e + F
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ab != 0 {
		D = D + F
		e = aa
		E = E - F
		i = ab
		goto y
	}
	r = aa
	s = 0
d:
	ac = r
	ad = s
z:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = ad - aG
A:
	if ae == 0 {
		goto B
	}
C:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if af != 0 {
		h = af
		C = C + 4
		goto v
	}
h:
	ag = 0
D:
	if q == 0 {
		goto E
	}
	ak = Fn27947(m, c, 61)
	a = m.M
	if c != ak {
		goto F
	}
G:
	aM = Fn27758(m, c)
	a = m.M
	am = aM
H:
	if am != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	an = Fn11283(m, 25551900, b, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if an != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	g = R + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay != 61 {
		goto o
	}
	goto n
p:
	q = T
	goto q
r:
	d = q - g
	goto s
t:
	base.MemoryCopy(m, U, g, d)
	goto u
w:
	ae = 0
	goto A
x:
	ac = W
	ad = 0
	goto z
B:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	if aH == 61 {
		ag = h
		goto D
	}
	goto C
I:
	Fn27978(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao&64 != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = aU - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto e
	}
	if ao&128 != 0 {
		goto M
	}
	Fn9438(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	ah = Fn27947(m, c, 61)
	a = m.M
	if c != ah {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
P:
	goto J
Q:
	Fn27733(m)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if ai == 0 {
		goto f
	}
	j = t
	k = ai
	H = t
R:
	aJ = Fn27958(m, c, k, G)
	a = m.M
	if aJ != 0 {
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k+G))))
	if aK != 61 {
		goto i
	}
	Fn27756(m, k, 0)
	a = m.M
	u = j
S:
	I = H + 4
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if aj != 0 {
		j = u
		k = aj
		H = I
		goto R
	}
	if u == I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
f:
	goto P
N:
	G = ah - c
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	if aI == 0 {
		goto Q
	}
	goto O
i:
	if j != H {
		goto T
	}
U:
	u = j + 4
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	goto U
V:
	aN = Fn27754(m, c, al, 0)
	a = m.M
	am = aN
	goto H
F:
	al = ak - c
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+al))))
	if aL != 0 {
		goto V
	}
	goto G
K:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if aP&128 != 0 {
		goto W
	}
	aS = Fn9458(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	l = aS
X:
	*(*int32)(unsafe.Add(a, uint32(an))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	goto L
W:
	aQ = Fn9436(m, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	l = aQ
	goto X
M:
	Fn27978(m, b)
	a = m.M
	goto e
}
func Fn7639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, i, s, L, j, N, e, d, O, P, k, Q, t, R, p, q int32
	var u, v, w, l, x, n, y, S, r, T, U, V, g, z, h, W int32
	var A, X, Y, Z, f, c, aa, ab, ac, B, C, ad, D, ae, b, af int32
	var ag, E, ah, ai, aj, ak, al, am, an, ao, ap, F, aq, G, o, H int32
	var ar, I, as, at, au, av, aw, J, ax, ay int32
	_, _ = ah, av
	K = m.G0
	i = K - 16
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(s) {
		goto h
	}
	if s == 0 {
		goto i
	}
	e = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 8 {
		goto j
	}
	r = d
k:
	if r == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	return
h:
	Fn9524(m, 0, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = z - 16
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W != 0 {
		goto m
	}
	if g != 0 {
		goto n
	}
	f = -1
o:
	c = Fn9493(m, 1, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
q:
	b = 0
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	if b == 0 {
		goto s
	}
	if b == 0 {
		o = -1
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aj&1 != 0 {
		o = 0
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(F) <= 73 {
		goto u
	}
	G = 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	o = -1
d:
	if o != 0 {
		goto w
	}
	J = Fn9462(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z-12))) = J
	Fn11252(m, J, 8, 1104, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
i:
	g = 0
	goto c
j:
	if d == 0 {
		g = e
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if k == d {
		g = e
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Q&1 != 0 {
		goto x
	}
	w = k
y:
	l = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(l == d)
	if l == d {
		n = x
		goto e
	}
	if l != 0 {
		w = l
		goto y
	}
	n = x
e:
	y = n
z:
	if y != 0 {
		g = e
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[80]))
	r = S
	goto k
x:
	t = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if t == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+288))
	p = R
	q = t - 1
B:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	v = base.B2i32(u == d)
	if u == d {
		n = v
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto B
	}
	n = v
	goto e
A:
	y = 0
	goto z
l:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	A = 0
	Fn11869(m, A, 8905313, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y-8)))
	f = Z - 2
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	b = c
	goto r
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ac = ab & 249
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ac)
	B = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if f != -1 {
		goto C
	}
	if B&1 != 0 {
		goto D
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
E:
	Fn9438(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
D:
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto g
	}
	goto E
C:
	if B&1 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[82]))
	if C == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	if ad != f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto g
s:
	af = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(f) <= 4 {
		goto F
	}
	E = 8631767
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	ah = Fn10001(m, af, 0, 8838633, i)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
F:
	ag = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[85])))
	E = ag
	goto G
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ap = ao | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ap)
	o = 0
	goto d
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))))
	G = aq
	goto v
w:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = ar
I:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9127(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	au = *(*int32)(unsafe.Add(a, _consts[87]))
	av = Fn9980(m, au, 8434543, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
H:
	I = 3
	goto I
}
func Fn7767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, I, r, J, s, j, K, L, t, u, N, v, w, x, y int32
	var O, h, k, P, f, Q, z, A, B, i, b, c, C, l, D, E int32
	var d, e, F, n, G, o, R, S, g, H, T, U, V int32
	p = 0
	q = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != q {
		goto h
	}
	j = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto i
	}
	t = 1
	u = Fn9542(m, j, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if u != 0 {
		h = u
		goto d
	}
	v = t
	w = j
	x = 9
	y = 4
j:
	Fn9525(m, x, v, 0, y, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k == 0 {
		goto k
	}
	f = Fn9485(m, k&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	A = 16
	B = h + A
	i = f + A
	b = z
	c = p
a:
	C = b + B
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if l != 61 {
		goto l
	}
	E = b + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(B+E))))
	if d == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	if e == 0 {
		goto b
	}
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 6) == 0 {
		goto b
	}
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto b
	}
	F = d - 48
	if uint32(F) <= 9 {
		n = F
		goto e
	}
	if uint32((d-65)&255) <= 5 {
		goto m
	}
	n = d - 87
e:
	G = e - 48
	if uint32(G) <= 9 {
		o = G
		goto f
	}
	if uint32((e-65)&255) <= 5 {
		goto n
	}
	o = e - 87
f:
	R = o + n<<4
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(R)
	b = b + 3
	c = c + 1
	goto a
h:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		s = 0
		v = s
		w = p
		x = q
		y = s
		goto j
	}
c:
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	h = L
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	P = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	return
b:
	g = b + 17
o:
	H = g + h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch T {
	case 0:
		goto p
	default:
	case 9, 32:
		goto q
	case 10:
		goto g
	case 13:
		goto r
	}
	V = 61
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(V)
	b = E
	c = c + 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(S)
	return
l:
	if l == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(l)
	D = 1
	b = b + D
	c = c + D
	goto a
m:
	n = d - 55
	goto e
n:
	o = e - 55
	goto f
g:
	b = g - 15
	goto a
p:
	b = g - 16
	goto a
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if U != 10 {
		goto g
	}
	b = g - 14
	goto a
q:
	g = g + 1
	goto o
}
func Fn7838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, ae, o, C, D, af, u, ag, ah, E, F, ai, b, v, aj, G int32
	var H, ak, I, J, K, L, N, O, al, P, w, f, Q, R, i, j int32
	var g, S, am, p, T, an, U, V, ao, q, W, ap, aq, X, Y, r int32
	var x, y, s, k, Z, z, aa, ab, t, A, c, d, e, h, ar, as int32
	var at, au, l, av, ac, aw, n, ax, ad int32
	B = 0
	ae = m.G0
	o = ae - 256
	m.G0 = o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto h
	}
	u = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto i
	}
	E = 1
	F = Fn9542(m, u, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if F == 0 {
		I = u
		J = E
		goto j
	}
	b = F
k:
	if C == 1 {
		goto e
	}
	v = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto l
	}
	G = 2
	H = Fn9542(m, v, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if H != 0 {
		w = H
		goto f
	}
	I = v
	J = G
j:
	K = 9
	L = I
	N = J
	O = 4
m:
	Fn9525(m, K, N, 0, O, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
n:
	m.G0 = o + 256
	return
a:
	h = d - c
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == ar {
		goto o
	}
	if c == d {
		goto p
	}
	l = Fn9485(m, h&-8+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ac = l + 16
	if h != 0 {
		goto q
	}
r:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ac))) = uint8(aw)
	n = l
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ax&64 != 0 {
		goto s
	}
	ad = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	goto n
d:
	c = t
	d = t
	e = A
	goto a
e:
	r = b + 12
	x = b + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = x + y
	if y == 0 {
		c = x
		d = s
		e = r
		goto a
	}
	k = x
	Z = y
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 32 < uint32(z) {
		c = k
		d = s
		e = r
		goto a
	}
	if z&59 == 9 {
		goto g
	}
	switch z {
	case 0, 10, 11, 12, 32:
		goto g
	default:
		c = k
		d = s
		e = r
		goto a
	}
f:
	f = b + 12
	Q = 16
	R = w + Q
	i = b + Q
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = i + j
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if S == 1 {
		goto v
	}
	Fn7831(m, R, S, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if j == 0 {
		c = i
		d = g
		e = f
		goto a
	}
	q = i
	W = j
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+ap))))
	if aq == 0 {
		c = q
		d = g
		e = f
		goto a
	}
	X = 1
	Y = W - X
	if Y != 0 {
		q = q + X
		W = Y
		goto w
	}
	t = g
	A = f
	goto d
l:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P == 0 {
		goto e
	}
	w = P
	goto f
h:
	D = 1
	Fn9524(m, D, 2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		K = D
		L = B
		N = B
		O = 0
		goto m
	}
b:
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	b = ah
	goto k
v:
	if j == 0 {
		c = i
		d = g
		e = f
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	p = i
	T = j
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an != am {
		c = p
		d = g
		e = f
		goto a
	}
	U = 1
	V = T - U
	if V != 0 {
		p = p + U
		T = V
		goto x
	}
	t = g
	A = f
	goto d
y:
	t = s
	A = r
	goto d
g:
	aa = 1
	ab = Z - aa
	if ab != 0 {
		k = k + aa
		Z = ab
		goto u
	}
	goto y
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 != 0 {
		n = b
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	n = b
	goto c
p:
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	n = au
	goto c
q:
	base.MemoryCopy(m, ac, c, h)
	goto r
s:
	ad = 6
	goto t
}
func Fn7871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aI, i, T, aJ, w, aK, aL, U, V, aM, o, x, aN, aO, W int32
	var X, aP, p, aQ, y, aR, Y, Z, aS, aT, aU, t, aV, aa, ab, f int32
	var g, aW, ac, q, z, j, b, aX, aY, ad, A, ae, af, ag, aZ, ah int32
	var a0, B, r, a1, C, D, E, ai, aj, ak, F, al, G, am, H, a2 int32
	var c, an, d, I, e, ao, ap, aq, k, J, u, a3, l, ar, a4, a5 int32
	var as, a6, at, K, L, N, O, au, a7, P, av, Q, h, s, a8, a9 int32
	var aw, ax, ba, bb, ay, n, R, S, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, bc int32
	v = 0
	aI = m.G0
	i = aI - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T&-2 != 2 {
		goto k
	}
	w = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 6 {
		goto l
	}
	U = 1
	V = Fn9542(m, w, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if V == 0 {
		az = w
		aA = U
		goto f
	}
	o = V
m:
	x = l0 - -64
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aN == 6 {
		goto n
	}
	W = 2
	X = Fn9542(m, x, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if X == 0 {
		az = x
		aA = W
		goto f
	}
	p = X
o:
	if T == 2 {
		goto p
	}
	y = l0 + 80
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aR == 4 {
		goto q
	}
	Z = 3
	aS = Fn9548(m, y, i+12, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		aB = y
		aC = Z
		aD = 0
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = aU
r:
	if 0 <= t {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ab = aa + t
	if ab < 0 {
		goto t
	}
	f = ab
	g = aa
h:
	if uint32(f) <= uint32(g) {
		goto u
	}
t:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	m.G0 = i + 16
	return
i:
	Fn9525(m, aH, aF, 0, aG, aE)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
k:
	Fn9524(m, 2, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		aE = v
		aF = v
		aG = 0
		aH = 1
		goto i
	}
a:
	return
g:
	aE = aB
	aF = aC
	aG = aD
	aH = 9
	goto i
f:
	aB = az
	aC = aA
	aD = 4
	goto g
l:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	o = aL
	goto m
n:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	p = aO
	goto o
u:
	ac = 16
	q = p + ac
	z = o + ac
	j = z + f
	b = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch b {
	case 0:
		S = j
		goto e
	case 1:
		goto v
	default:
	}
	ad = g - f
	if uint32(ad) < uint32(b) {
		goto c
	}
	A = g + z
	if base.B2i32(8 < uint32(b))&base.B2i32(1024 <= uint32(ad)) == 0 {
		goto w
	}
	H = 0
	a2 = m.G0
	c = a2 - 1024
	m.G0 = c
	an = b - 1
	if uint32(A-j) <= uint32(an) {
		goto x
	}
	d = b + 1
	I = -1024
y:
	e = c + I
	*(*int32)(unsafe.Add(a, uint32(e+1052))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1048))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1044))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1040))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1036))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1032))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1028))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1024))) = d
	ao = I + 32
	if ao != 0 {
		I = ao
		goto y
	}
	ap = 3
	aq = b & ap
	if uint32(ap) <= uint32(an) {
		goto z
	}
	L = H
A:
	N = b - L
	O = q + L
	au = aq
B:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(c+a7<<2))) = N
	P = 1
	av = au - P
	if av != 0 {
		N = N - P
		O = O + P
		au = av
		goto B
	}
C:
	Q = A - b
	if uint32(Q) < uint32(j) {
		goto D
	}
	h = j
E:
	s = 0
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	if a8 != a9 {
		goto G
	}
	aw = s + 1
	if b != aw {
		s = aw
		goto F
	}
	n = h
b:
	m.G0 = c + 1024
	R = n
H:
	if R != 0 {
		S = R
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = 0
	g = aQ
	goto h
q:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	t = Y
	goto r
s:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = t
	g = aV
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - z
	goto d
v:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	aY = Fn27941(m, j, aX, g-f)
	a = m.M
	R = aY
	goto H
w:
	if g-b < f {
		goto c
	}
	ae = b - 2
	af = A - b
	ag = 1
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	ah = b - ag
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ah))))
	B = j
I:
	r = Fn27941(m, B, aZ, af+ag-B)
	a = m.M
	if r == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r+ah))))
	if a1 == a0 {
		goto J
	}
K:
	am = r + 1
	if uint32(am) <= uint32(af) {
		B = am
		goto I
	}
	goto c
J:
	C = 0
	if ae == C {
		G = C
		goto j
	}
	D = p + 17
	E = r + 1
	ai = ae
L:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj == ak {
		goto M
	}
	G = aj - ak
j:
	if G == 0 {
		S = r
		goto e
	}
	goto K
M:
	F = 1
	al = ai - F
	if al != 0 {
		D = D + F
		E = E + F
		ai = al
		goto L
	}
	G = C
	goto j
x:
	n = H
	goto b
z:
	k = b
	J = H
N:
	u = q + J
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(c+a3<<(uint(l)%32)))) = k
	ar = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ar))))
	*(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(l)%32)))) = k - ar
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+l))))
	*(*int32)(unsafe.Add(a, uint32(c+a5<<(uint(l)%32)))) = k - l
	as = 3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+as))))
	*(*int32)(unsafe.Add(a, uint32(c+a6<<(uint(l)%32)))) = k - as
	at = 4
	K = J + at
	if b&-4 != K {
		k = k - at
		J = K
		goto N
	}
	if aq == 0 {
		goto C
	}
	L = K
	goto A
D:
	n = 0
	goto b
O:
	n = ax
	goto b
G:
	if b == s {
		goto P
	}
	ax = 0
	if h == Q {
		n = ax
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	bb = *(*int32)(unsafe.Add(a, uint32(c+ba<<2)))
	ay = h + bb
	if uint32(ay) <= uint32(Q) {
		h = ay
		goto E
	}
	goto O
P:
	n = h
	goto b
}
func Fn7872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, r, ay, y, az, aA, aB, U, aC, V, W, aD, aE, s, t int32
	var u, aF, z, aG, aH, aI, X, aJ, Y, aK, aL, v, i, Z, n, o int32
	var e, c, aM, aN, A, aa, ab, ac, aO, ad, aP, B, p, aQ, C, D int32
	var E, ae, af, ag, F, ah, G, ai, H, aR, d, aj, f, I, g, ak int32
	var al, am, j, J, w, aS, k, an, aT, aU, ao, aV, ap, K, L, N int32
	var O, aq, aW, P, ar, Q, h, q, aX, aY, as, at, aZ, a0, au, l int32
	var R, S, x, av, aw, a1, T, a2 int32
	ax = m.G0
	b = ax - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ay == 6 {
		s = l1
		t = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	if y&65280 != 0 {
		goto j
	}
	U = y
k:
	if U&255 == 6 {
		goto l
	}
	V = b + 16
	W = Fn9554(m, V, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if W != 0 {
		s = V
		t = W
		goto d
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	av = b + 16
	aw = l2
m:
	Fn11796(m, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	T = aw
n:
	if T == b {
		goto o
	}
g:
	m.G0 = b + 32
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aF == 6 {
		v = l2
		i = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if z&65280 != 0 {
		goto p
	}
	X = z
q:
	if X&255 == 6 {
		goto r
	}
	Y = Fn9554(m, b, 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Y != 0 {
		v = b
		i = Y
		goto e
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = b
h:
	if s != b+16 {
		T = x
		goto n
	}
	av = s
	aw = x
	goto m
j:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = aB
	goto k
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = b + 16
	t = aC
	goto d
a:
	return
e:
	Z = 16
	n = i + Z
	o = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e = t + Z
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch c {
	case 0:
		S = e
		goto f
	case 1:
		goto s
	default:
	}
	if uint32(o) < uint32(c) {
		goto c
	}
	A = e + o
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(o)) == 0 {
		goto t
	}
	H = 0
	aR = m.G0
	d = aR - 1024
	m.G0 = d
	aj = c - 1
	if uint32(A-e) <= uint32(aj) {
		goto u
	}
	f = c + 1
	I = -1024
v:
	g = d + I
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	ak = I + 32
	if ak != 0 {
		I = ak
		goto v
	}
	al = 3
	am = c & al
	if uint32(al) <= uint32(aj) {
		goto w
	}
	L = H
x:
	N = c - L
	O = n + L
	aq = am
y:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(d+aW<<2))) = N
	P = 1
	ar = aq - P
	if ar != 0 {
		N = N - P
		O = O + P
		aq = ar
		goto y
	}
z:
	Q = A - c
	if uint32(Q) < uint32(e) {
		goto A
	}
	h = e
B:
	q = 0
C:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h+q))))
	if aX != aY {
		goto D
	}
	as = q + 1
	if c != as {
		q = as
		goto C
	}
	l = h
b:
	m.G0 = d + 1024
	R = l
E:
	if R != 0 {
		S = R
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = v
	goto h
p:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	X = aI
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	v = b
	i = aJ
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = S - e
	x = v
	goto h
s:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	aN = Fn27941(m, e, aM, o)
	a = m.M
	R = aN
	goto E
t:
	if o-c < 0 {
		goto c
	}
	aa = c - 2
	ab = A - c
	ac = 1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	ad = c - ac
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n+ad))))
	B = e
F:
	p = Fn27941(m, B, aO, ab+ac-B)
	a = m.M
	if p == 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+ad))))
	if aQ == aP {
		goto G
	}
H:
	ai = p + 1
	if uint32(ai) <= uint32(ab) {
		B = ai
		goto F
	}
	goto c
G:
	C = 0
	if aa == C {
		G = C
		goto i
	}
	D = i + 17
	E = p + 1
	ae = aa
I:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if af == ag {
		goto J
	}
	G = af - ag
i:
	if G == 0 {
		S = p
		goto f
	}
	goto H
J:
	F = 1
	ah = ae - F
	if ah != 0 {
		D = D + F
		E = E + F
		ae = ah
		goto I
	}
	G = C
	goto i
u:
	l = H
	goto b
w:
	j = c
	J = H
K:
	w = n + J
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	k = 2
	*(*int32)(unsafe.Add(a, uint32(d+aS<<(uint(k)%32)))) = j
	an = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w+an))))
	*(*int32)(unsafe.Add(a, uint32(d+aT<<(uint(k)%32)))) = j - an
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w+k))))
	*(*int32)(unsafe.Add(a, uint32(d+aU<<(uint(k)%32)))) = j - k
	ao = 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+ao))))
	*(*int32)(unsafe.Add(a, uint32(d+aV<<(uint(k)%32)))) = j - ao
	ap = 4
	K = J + ap
	if c&-4 != K {
		j = j - ap
		J = K
		goto K
	}
	if am == 0 {
		goto z
	}
	L = K
	goto x
A:
	l = 0
	goto b
L:
	l = at
	goto b
D:
	if c == q {
		goto M
	}
	at = 0
	if h == Q {
		l = at
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	a0 = *(*int32)(unsafe.Add(a, uint32(d+aZ<<2)))
	au = h + a0
	if uint32(au) <= uint32(Q) {
		h = au
		goto B
	}
	goto L
M:
	l = h
	goto b
o:
	Fn11796(m, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, g, ag, C, ah, h, ai, D, E, aj, ak, i, e, al, am, j int32
	var an, F, ao, s, t, G, H, I, k, J, l, K, ap, u, aq, L int32
	var N, O, ar, as, at, c, au, P, av, n, aw, ax, ay, az, Q, aA int32
	var f, aB, R, aC, o, aD, aE, aF, aG, p, aH, aI, aJ, d, S, T int32
	var v, aK, U, w, V, aL, aM, aN, aO, aP, x, aQ, W, aR, y, X int32
	var Y, b, aS, z, Z, A, aa, q, ab, ac, aT, r, ad, B, ae int32
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag != 2 {
		goto g
	}
	D = l1 + 48
	E = 9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aj != E {
		goto h
	}
	i = l1 - -64
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if al == 8 {
		goto i
	}
	u = e
j:
	if u != 0 {
		goto k
	}
	L = E
	N = 0
	O = 18
l:
	Fn9525(m, L, 2, N, O, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	return
g:
	C = 2
	Fn9524(m, C, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto b
	}
a:
	return
h:
	Fn9525(m, 9, 1, 0, 14, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
c:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	at = *(*int32)(unsafe.Add(a, _consts[89]))
	c = Fn11502(m, as, 8867840, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	P = 0
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	n = Fn9654(m, P, av, 8483852, 6, P, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ay == 10 {
		goto n
	}
	Q = n
o:
	aA = *(*int32)(unsafe.Add(a, _consts[90]))
	f = Fn11503(m, Q, 8483761, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	R = 0
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	o = Fn9654(m, R, aC, 8998211, 4, R, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if o == 0 {
		b = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	if aE != 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aF == 10 {
		goto p
	}
	p = o
q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aH == 0 {
		goto r
	}
	d = f
s:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if S == v {
		goto t
	}
	U = 1
	if uint32(v) <= uint32(U) {
		goto u
	}
	w = v
v:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if aL == 1 {
		goto w
	}
	aO = Fn9486(m, V, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	x = aO
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	y = W
	X = aR
	Y = x
y:
	if y == 0 {
		b = d
		goto e
	}
	base.MemoryCopy(m, Y, X+16, y)
	b = d
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS != 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT + 1
A:
	if l0 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto C
	}
	ae = c
D:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	goto b
i:
	if e == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if j == e {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if an&1 != 0 {
		goto E
	}
	I = j
F:
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(k == e)
	if k == e {
		l = J
		goto d
	}
	if k != 0 {
		I = k
		goto F
	}
	l = J
d:
	K = l
G:
	if K != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[88]))
	u = ap
	goto j
E:
	F = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if F == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+288))
	s = ao
	t = F - 1
I:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(G == e)
	if G == e {
		l = H
		goto d
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto I
	}
	l = H
	goto d
H:
	K = 0
	goto G
k:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	L = 3
	N = aq + 16
	O = 0
	goto l
m:
	Fn9533(m, 2, 8390869, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
n:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = az + 8
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aG + 8
	goto q
r:
	aI = Fn9145(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto s
t:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = S
	X = T
	Y = aK
	goto y
u:
	w = U
	goto v
w:
	aM = Fn9492(m, V, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = aM
	goto x
z:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		goto J
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa == 0 {
		q = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	q = A
f:
	if q == 0 {
		goto K
	}
	ac = q
L:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = z
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto A
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	q = Z
	goto f
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab == 0 {
		goto M
	}
	ac = ab
	goto L
B:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b != r {
		goto N
	}
O:
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if r != 0 {
		goto P
	}
	ad = c
Q:
	*(*int32)(unsafe.Add(a, uint32(ad))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto O
P:
	ad = r
	goto Q
C:
	ae = B
	goto D
}
func Fn8064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, c, j, E, d, F, k, G, H, r, s, t, e, f, u, I int32
	var l, v, w, J, x, K, y, z, b, L, N, h, O, n, P, A int32
	var Q, R, S, o, g, T, B, p, U, V, q, W, X, C, Y, Z int32
	var i int32
	_ = Y
	D = m.G0
	c = D - 16
	m.G0 = c
	if l5 != 0 {
		goto d
	}
	if 256 <= l1 {
		goto e
	}
	q = Fn8072(m, l2, l3, l6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if X&64 != 0 {
		goto g
	}
	C = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
b:
	Y = Fn11301(m, l0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 1
c:
	m.G0 = c + 16
	return i
d:
	j = Fn8072(m, l2, l3, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	d = Fn11597(m, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j
	k = 4
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = k
	H = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l2 - H
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = k
	if G&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if s < 5 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	e = t - -64
	f = d + 96
l:
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(e+u)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = w
	*(*int32)(unsafe.Add(a, uint32(f+u))) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if w&65280 != 0 {
		goto m
	}
n:
	x = 12
	K = *(*int32)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = K
	y = 16
	z = e + y
	if uint32(z) < uint32(t+s<<4) {
		e = z
		f = f + y
		goto l
	}
	goto b
a:
	return 0
i:
	i = 0
	goto c
j:
	r = 6
	goto k
m:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	goto n
e:
	b = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11262(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = Fn8072(m, l2, l3, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	o = 4
	g = O + h<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l4
	if T&64 != 0 {
		goto p
	}
	B = 262
q:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	p = h + 3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V + (p - U)
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R + (h - Q)
	Fn11796(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = A
	goto c
p:
	B = 6
	goto q
f:
	i = 0
	goto c
g:
	C = 6
	goto h
}
func Fn8378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, d, av, aw, ax, ay, az, aA, c, e, aB, f, O, w, P, h int32
	var aC, g, aD, Q, aE, p, aF, q, R, x, y, S, aG, T, r, U int32
	var V, s, aH, W, i, z, A, B, X, aI, Y, j, Z, aJ, aa, ab int32
	var C, D, ac, aK, ad, t, ae, af, u, v, E, F, ag, aL, ah, k int32
	var ai, aj, l, G, H, I, ak, aM, al, n, am, J, K, L, N, an int32
	var aN, ao, o, ap, aq, aO, aP, ar, as, at, aQ, aR, b int32
	au = m.G0
	d = au - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	aw = Fn9560(m, av, 8580241, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == -1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(aA-16)))
	if c == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = m.G0
	f = aB - 16
	m.G0 = f
	O = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	w = -1
	if c == O {
		b = w
		goto a
	}
	if e == 0 {
		b = w
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if P == 0 {
		b = w
		goto a
	}
	h = 0
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aC != 1 {
		b = h
		goto a
	}
	g = Fn12400(m, e, f+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if g == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto q
	}
	ab = 8527451
	if q == ab {
		goto r
	}
	if q == 0 {
		goto s
	}
	C = q
	D = ab
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ac != aK {
		goto u
	}
	ad = 1
	if ac != 0 {
		C = C + ad
		D = D + ad
		goto t
	}
	t = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	if aj == 0 {
		goto i
	}
	l = aj
w:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if G == g {
		goto x
	}
	if G == 0 {
		goto y
	}
	if g == 0 {
		goto z
	}
	H = G
	I = g
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ak != aM {
		goto B
	}
	al = 1
	if ak != 0 {
		H = H + al
		I = I + al
		goto A
	}
	n = 1
c:
	if n == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if am == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(am)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J == K {
		goto C
	}
	if J == 0 {
		goto D
	}
	if K == 0 {
		goto E
	}
	L = J
	N = K
F:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if an != aN {
		goto G
	}
	ao = 1
	if an != 0 {
		L = L + ao
		N = N + ao
		goto F
	}
	o = 1
d:
	if o != 0 {
		ar = l
		goto m
	}
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ap != 0 {
		l = ap
		goto w
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aq == 0 {
		b = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aO].(func(*base.Module, int32))(m, aq)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	b = h
a:
	m.G0 = f + 16
	if b != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	m.G0 = d + 16
	return
b:
	return
o:
	Fn9538(m, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto H
	}
	p = 0
	Fn12202(m, p, p, p, 1, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	b = -1
	goto a
H:
	Fn12324(m, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto I
q:
	R = 8527451
	if e == R {
		goto J
	}
	if e == 0 {
		goto K
	}
	x = e
	y = R
L:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S != aG {
		goto M
	}
	T = 1
	if S != 0 {
		x = x + T
		y = y + T
		goto L
	}
	r = 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if r != 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+44))
	if W == 0 {
		b = h
		goto a
	}
	i = W
O:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if z == e {
		goto P
	}
	if z == 0 {
		goto Q
	}
	if e == 0 {
		goto R
	}
	A = z
	B = e
S:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if X != aI {
		goto T
	}
	Y = 1
	if X != 0 {
		A = A + Y
		B = B + Y
		goto S
	}
	j = 1
e:
	if j == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if Z != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	b = 1
	goto a
J:
	r = 1
	goto j
K:
	r = 0
	goto j
M:
	r = 0
	goto j
N:
	V = U + 48
W:
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	if s == 0 {
		b = h
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aH != 0 {
		V = s
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	b = 1
	goto a
X:
	b = h
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aa != 0 {
		i = aa
		goto O
	}
	goto X
P:
	j = 1
	goto e
Q:
	j = 0
	goto e
R:
	j = 0
	goto e
T:
	j = 0
	goto e
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aJ != 0 {
		goto n
	}
	goto V
r:
	t = 1
	goto h
s:
	t = 0
	goto h
u:
	t = 0
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ar
	as = 1
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if at == 0 {
		b = as
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aQ].(func(*base.Module, int32))(m, at)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	b = as
	goto a
v:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if af == 0 {
		goto i
	}
	u = af
Y:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto Z
	}
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		u = ai
		goto Y
	}
	goto i
Z:
	if v == g {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	if g == 0 {
		goto ad
	}
	E = v
	F = g
ae:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ag != aL {
		goto af
	}
	ah = 1
	if ag != 0 {
		E = E + ah
		F = F + ah
		goto ae
	}
	k = 1
f:
	if k != 0 {
		ar = u
		goto m
	}
	goto aa
ab:
	k = 1
	goto f
ac:
	k = 0
	goto f
ad:
	k = 0
	goto f
af:
	k = 0
	goto f
x:
	n = 1
	goto c
y:
	n = 0
	goto c
z:
	n = 0
	goto c
B:
	n = 0
	goto c
C:
	o = 1
	goto d
D:
	o = 0
	goto d
E:
	o = 0
	goto d
G:
	o = 0
	goto d
}
func Fn8889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, t, l, F, G, H, b, I, J, K, d, g, u, h, L int32
	var N, O, i, n, P, Q, o, v, R, S, w, T, U, p, q, x int32
	var e, j, r, y, z, V, W, X, Y, A, s, Z, B, aa, C, k int32
	var ab, D, ac, c int32
	E = m.G0
	f = E - 16
	m.G0 = f
	t = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = Fn8872(m, l1, l, F, G, H, l0+692, b, I, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		c = t
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	u = 1
	h = b + u
	if d == u {
		goto g
	}
	if g == 255 {
		goto e
	}
	i = 0
	if g != 254 {
		c = i
		goto a
	}
	n = Fn27941(m, h, 0, d-1)
	a = m.M
	if n != 0 {
		goto h
	}
	k = 2034
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	Fn8924(m, 0, 2, 9228565, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	D = 0
	Fn8924(m, D, 2, 8906380, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = f + 16
	return c
b:
	return 0
f:
	k = 2004
	goto c
h:
	z = n - h
	*(*int32)(unsafe.Add(a, uint32(l1)+588)) = z
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, h, z, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = n + 1
	s = Y + (b - A)
	*(*int32)(unsafe.Add(a, uint32(l1)+596)) = s
	if s == 0 {
		c = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[94]))
	B = m.T0[Z].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+592)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+596))
	if C == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, B, A, C)
	c = i
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+540)) = 2000
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l1)+533)) = P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+537)) = uint8(Q)
	o = d - 1
	if 3 <= uint32(o) {
		goto i
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l1)+538)) = uint8(y)
	if d != 1 {
		c = 0
		goto a
	}
	k = 2029
	goto c
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if L != 254 {
		goto j
	}
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+16)))
	if !(0 <= N) {
		O = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+580)) = uint8(O)
		c = t
		goto a
	}
j:
	if g == 255 {
		goto e
	}
	k = 2029
	goto c
i:
	v = l1 + 20
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+540)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S != 35 {
		goto k
	}
	if uint32(o) < 8 {
		goto l
	}
	w = l1 + 533
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	p = b + 9
m:
	q = h - p + o
	if q == 0 {
		goto n
	}
	x = 512
	if x <= q {
		goto o
	}
	e = q
p:
	if e == 0 {
		j = e
		goto d
	}
	base.MemoryCopy(m, v, p, e)
	j = e
d:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+538)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(j+v))) = uint8(r)
	c = r
	goto a
k:
	p = b + 3
	goto m
l:
	j = 0
	goto d
n:
	j = 0
	goto d
o:
	e = x
	goto p
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, d, h, q, i, r, s, J, j, t, u, e, k, K, v int32
	var L, l, w, N, O, P, Q, R, S, f, x, n, y, T, o, U int32
	var z, g, V, A, B, C, b, D, W, E, X, F, Y, G, H, I int32
	var Z, aa, ab, ac, ad int32
	p = 8
	if uint32(l2) <= uint32(p) {
		goto d
	}
	c = l2
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) <= 3072 {
		goto f
	}
	if uint32(l2) <= 2093056 {
		goto g
	}
	R = Fn9449(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
c:
	x = 0
	if f == x {
		I = x
		goto h
	}
	n = f
i:
	if l3 != 0 {
		goto j
	}
k:
	y = l1 & 2097151
	if y == 0 {
		goto l
	}
	o = l1 & -2097152
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U != l0 {
		goto m
	}
	z = int32(uint32(y) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(o|z<<2)+432))
	if g < 0 {
		goto n
	}
	if uint32(g) <= 1073741823 {
		goto o
	}
	if l1&4095 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X - F<<12
	Fn9451(m, l0, o, z, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(G) < uint32(d) {
		goto q
	}
	H = G
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	I = n
h:
	return I
d:
	c = p
	goto e
p:
	Fn9435(m, 8903246)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9435(m, 8903246)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn9435(m, 9238065)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9435(m, 8903246)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn9435(m, 8903246)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = c - 1
	if uint32(l2) <= 64 {
		goto u
	}
	q = base.I32_clz(h)
	i = int32(uint32(h)>>(uint(29-q)%32)) - q<<2 + 104
v:
	r = i << 2
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = s + J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if uint32(j) < uint32(d) {
		goto w
	}
	t = j
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = l0 + r + 20
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e != 0 {
		goto y
	}
	N = Fn9447(m, l0, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
	goto c
u:
	i = int32(uint32(h) >> 3)
	goto v
w:
	t = d
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	n = e
	goto i
z:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = e + s - 4
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	l = K ^ (L ^ v)
	w = 8
	if k != int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(l, w) {
		goto t
	}
	goto A
a:
	return 0
g:
	P = Fn9448(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto c
j:
	base.MemoryCopy(m, n, l1, l3)
	goto k
l:
	if l1 == 0 {
		goto b
	}
	Fn9450(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = g << 2 & 124
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V - B
	C = l0 + A
	b = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if l1 == b {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	D = l1 + B - 4
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 8
	*(*int32)(unsafe.Add(a, uint32(D))) = W ^ (D ^ (int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(b, E)))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = l1
	goto b
q:
	H = d
	goto r
}
func Fn9503(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, L, N, d, O, i, t, j, P, k, Q, R, S int32
	var T, u, v, w, x, e, l, g, y, z, U, A, B, n, C, D int32
	var E, f, o, h, F, G, V, H, I, p, J, q, K, W, X int32
	r = 2147483647
	if uint32(r) <= uint32(l0) {
		goto e
	}
	c = l0
f:
	b = *(*int32)(unsafe.Add(a, _consts[98]))
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(c) < uint32(s) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if E != -1 {
		f = E
		goto a
	}
	if uint32(l0) <= 1073741824 {
		f = 200
		goto a
	}
	q = 2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
h:
	K = 0
i:
	return K
j:
	Fn9435(m, 8903246)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9435(m, 8903246)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = r
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(c) < uint32(s-L<<21) {
		K = -1
		goto i
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+176))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = N ^ (d + 12) ^ O
	t = 8
	j = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(i, t)
	if j&2097151 != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != j {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto m
	}
	Fn27978(m, d)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S - 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u = T - 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	if uint32(c) < uint32(u) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if v != -1 {
		e = v
		goto d
	}
	if uint32(c) < 1073741825 {
		e = 200
		goto d
	}
	w = 1073741824
	if w < c {
		goto o
	}
	x = c + w
p:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
q:
	goto h
m:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[Q].(func(*base.Module, int32, int32, int32))(m, k, d, 2097152)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto n
	}
c:
	return 0
d:
	l = base.I32_div_u_s(c, int32(100))
	if int64(uint64(base.I64_extend_i32_u(e)*base.I64_extend_i32_u(l))>>32) == 0 {
		goto r
	}
	D = 2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	goto q
o:
	x = 2147483647
	goto p
r:
	g = 100
	y = base.I32_div_u_s(e, g)
	z = c - l*g
	U = base.I32_div_u_s((e-y*g)*z&65535, g)
	A = y*z + U
	B = A + e*l
	if uint32(B) < uint32(A) {
		goto t
	}
	n = B
u:
	if 2147483647 <= uint32(n) {
		goto v
	}
	C = n
w:
	D = C
	goto s
t:
	n = -1
	goto u
v:
	C = 2147483647
	goto w
a:
	o = base.I32_div_u_s(c, int32(100))
	if int64(uint64(base.I64_extend_i32_u(f)*base.I64_extend_i32_u(o))>>32) != 0 {
		q = 2147483647
		goto b
	}
	h = 100
	F = base.I32_div_u_s(f, h)
	G = c - o*h
	V = base.I32_div_u_s((f-F*h)*G&65535, h)
	H = F*G + V
	I = H + o*f
	if uint32(I) < uint32(H) {
		goto x
	}
	p = I
y:
	if 2147483647 <= uint32(p) {
		goto z
	}
	J = p
A:
	q = J
	goto b
x:
	p = -1
	goto y
z:
	J = 2147483647
	goto A
}
func Fn9873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aX, i, W, X, Y, w, Z, aY, aZ, a0, g, x, aa, a1, ab int32
	var a2, a3, a4, j, ac, ad, a5, ae, a6, af, h, k, ag, a7, a8, ah int32
	var f, a9, ai, aj, ak, y, z, al, ba, am, bb, an, A, ao, B, bc int32
	var ap, aq, ar, bd, be, C, D, bf, as, E, at, l, n, bg, au, bh int32
	var bi, av, F, aw, G, o, bj, bk, ax, bl, ay, az, bm, bn, H, I int32
	var bo, aA, J, aB, p, q, bp, aC, bq, br, aD, K, aE, L, r, aF int32
	var bs, d, N, s, bt, O, aG, P, Q, bu, bv, aH, bw, R, aI, t int32
	var bx, aJ, S, aK, aL, by, e, T, u, bz, bA, aM, aN, aO, bB, aP int32
	var bC, U, aQ, aR, bD, aS, v, bE, bF, aT, V, aU, aV, bG, aW, bH int32
	var b int32
	_, _ = bd, bm
	c = 0
	aX = m.G0
	i = aX - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+260))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if W == w {
		goto r
	}
	g = W
	x = X
s:
	aa = *(*int32)(unsafe.Add(a, uint32(x)+264))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if a1 == g {
		goto t
	}
	j = g
	ac = x
u:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a5 != j {
		goto v
	}
	ae = 16
	a6 = Fn11669(m, l1+ae, j, ad+ae, j)
	a = m.M
	if a6 != 0 {
		goto w
	}
	af = 3
x:
	h = af
b:
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	if k != 0 {
		goto y
	}
	if h != 0 {
		b = c
		goto a
	}
h:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if bj&64 != 0 {
		b = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[101]))
	ax = Fn11251(m, bk, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	if ax == 0 {
		b = c
		goto a
	}
	ay = ax + 132
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto z
	}
	H = az
A:
	I = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(I+(bo|H)<<2)))
	if aA == -1 {
		goto B
	}
	J = aA + I
	aB = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aB == l2 {
		L = J
		goto i
	}
	p = J
	q = aB
C:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bp != H {
		goto d
	}
	if q == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aC != bq {
		goto d
	}
	br = Fn27942(m, q+16, l2+16, aC)
	a = m.M
	if br == 0 {
		L = p
		goto i
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aD == -1 {
		goto D
	}
	K = aD + I
	aE = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aE != l2 {
		p = K
		q = aE
		goto C
	}
	L = K
i:
	r = L
j:
	if r == 0 {
		b = c
		goto a
	}
	aF = r
E:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bs&1 != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N&2048 != 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bt&2 != 0 {
		b = c
		goto a
	}
	if N&1 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[99]))
	aG = N & 4
	if aG != 0 {
		goto k
	}
	if s == O {
		goto k
	}
	P = s
F:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q == 0 {
		b = c
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	if bu&2 != 0 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, _consts[101]))
	aH = Fn11251(m, bv, Q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	if aH == 0 {
		b = c
		goto a
	}
	R = aH
H:
	if R != O {
		P = R
		goto F
	}
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aI) <= 6 {
		goto I
	}
	if aI != 7 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 50
	T = i + 12
	u = 0
	bz = m.G0
	m.G0 = bz - 32
	bA = m.G0
	if bA < u {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(aM) < uint32(aN) {
		v = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM - aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aO != 0 {
		goto K
	}
L:
	v = 1
f:
	bE = m.G0
	m.G0 = bE + 32
	if v == 0 {
		b = c
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	V = 1
	if aT&65280 == 0 {
		b = V
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aU&15 != 8 {
		goto M
	}
	aV = 0
N:
	if aV != 0 {
		aW = V
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
	b = V
a:
	m.G0 = i + 16
	return b
r:
	Z = 16
	aY = Fn11669(m, l1+Z, w, Y+Z, w)
	a = m.M
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, _consts[13]))
		a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = a0
		x = aZ
		goto s
	}
	h = 1
	goto b
t:
	ab = 16
	a2 = Fn11669(m, l1+ab, g, aa+ab, g)
	a = m.M
	if a2 != 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[13]))
		a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = a4
		ac = a3
		goto u
	}
	h = 2
	goto b
v:
	h = 0
	goto b
w:
	af = 0
	goto x
y:
	switch h {
	case 0:
		goto O
	case 1:
		goto P
	default:
		b = c
		goto a
	}
m:
	aq = ap + 132
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto Q
	}
	C = ar
R:
	D = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(D+(bf|C)<<2)))
	if as == -1 {
		goto S
	}
	E = as + D
	at = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if at == l2 {
		G = E
		goto n
	}
	l = E
	n = at
T:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bg != C {
		goto g
	}
	if n == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if au != bh {
		goto g
	}
	bi = Fn27942(m, n+16, l2+16, au)
	a = m.M
	if bi == 0 {
		G = l
		goto n
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if av == -1 {
		goto U
	}
	F = av + D
	aw = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aw != l2 {
		l = F
		n = aw
		goto T
	}
	G = F
n:
	o = G
o:
	if o != 0 {
		aF = o
		goto E
	}
	b = c
	goto a
O:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != a9 {
		goto h
	}
	ai = 16
	aj = l1 + ai
	ak = ah + ai
	if aj == ak {
		goto V
	}
	if f == 0 {
		goto p
	}
	y = aj
	z = ak
	al = f
W:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[103]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[103]))))
	if am == an {
		goto X
	}
	B = am - an
q:
	if B != 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, _consts[99]))
	ap = bc
	goto m
P:
	ag = *(*int32)(unsafe.Add(a, _consts[104]))
	if ag == 0 {
		b = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	if a7&64 != 0 {
		b = c
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if a8&2 == 0 {
		ap = k
		goto m
	}
	b = c
	goto a
V:
	B = 0
	goto q
p:
	B = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto q
X:
	A = 1
	ao = al - A
	if ao != 0 {
		y = y + A
		z = z + A
		al = ao
		goto W
	}
	goto p
Q:
	bd = Fn11765(m, l2)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = be
	goto R
S:
	o = 0
	goto o
U:
	o = 0
	goto o
c:
	return 0
z:
	bm = Fn11765(m, l2)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = bn
	goto A
B:
	r = 0
	goto j
D:
	r = 0
	goto j
k:
	if s == O {
		goto e
	}
	if aG != 0 {
		b = c
		goto a
	}
	goto e
G:
	R = Q
	goto H
l:
	Fn11800(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	b = aW
	goto a
I:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	S = 1
	if aJ&65280 == 0 {
		b = S
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aK&15 != 8 {
		goto Y
	}
	aL = 0
Z:
	if aL != 0 {
		aW = S
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by + 1
	b = S
	goto a
Y:
	aL = aK & 128
	goto Z
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = 8
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = bC + aP
	aQ = aO
aa:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 7 <= uint32(aR) {
		goto ab
	}
ac:
	aS = aQ - 1
	if aS != 0 {
		U = U + (bB<<1&aP ^ 24)
		aQ = aS
		goto aa
	}
	goto L
ab:
	if aR != 7 {
		v = u
		goto f
	}
	bD = Fn9893(m, e, T)
	a = m.M
	if bD == 0 {
		v = u
		goto f
	}
	goto ac
M:
	aV = aU & 128
	goto N
}
func Fn10450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, b, f, y, z, A, B, i, C, D, E, d, F, G, H int32
	var I, e, J, j, k, g, K, l, L, N, n, O, o, P, Q, p int32
	var R, S, T, U, V, W, h, X, Y, Z, aa, q, ab, ac, r, ad int32
	var ae, af, ag, s, ah, ai, t, aj, ak int32
	var al, am, u, v, w float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + x
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch f - 4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == f {
		goto i
	}
	if f == 7 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	T = Fn11597(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch V - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
c:
	r = Fn11253(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = r
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+76))
	s = Fn11284(m, r, ag, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ai == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ak + 28
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E == 6 {
		goto m
	}
	H = Fn11646(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto n
	}
	j = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 5 {
		goto p
	}
	am = Fn11645(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = am
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = u
	goto b
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 4 {
		goto r
	}
	A = Fn11633(m, b, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	i = z
	goto s
a:
	return 0
p:
	al = *(*float64)(unsafe.Add(a, uint32(b)))
	u = al
	goto q
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		e = d
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	e = d
	goto d
n:
	j = 6
	goto o
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	goto b
j:
	switch k - 1 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
e:
	n = Fn11253(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = Fn11299(m, n, 0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Q == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 23159960
	goto b
u:
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(v, v) != 0 {
		goto e
	}
	Fn11636(m, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
k:
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(w, w) != 0 {
		goto c
	}
	Fn11636(m, 8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn11342(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Y&64 != 0 {
		goto v
	}
	q = h
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = q
	goto b
v:
	Z = Fn11278(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
	goto w
}
func Fn10594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, J, f, K, n, o, L, N, p, O, P, q, r, s, t int32
	var Q, R, g, u, S, h, T, U, c, v, w, V, W, X, b, Y int32
	var Z, aa, x, ab, ac, y, z, A, ad, i, B, ae, e, af, C, ag int32
	var ah, d, D, ai, aj, j, k, ak, E, al, am, l, an, F, ao, G int32
	var ap, aq, ar, as int32
	var at, au int64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 8 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t == 0 {
		goto i
	}
	g = s
	u = t
j:
	if u&255 == 6 {
		goto k
	}
	h = Fn11641(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h != 0 {
		c = h
		v = h
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if L != 0 {
		goto l
	}
	Fn10097(m, n, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 25636024
m:
	Fn9518(m, f, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto b
l:
	p = o
	goto m
a:
	return 0
i:
	Fn10097(m, r, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	g = 25636024
	u = R
	goto j
d:
	w = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	b = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, w, w, l0+V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ac != b {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ah != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if E&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	v = S
	goto d
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y&65280 == 0 {
		e = b
		goto f
	}
	if y&255 == 10 {
		goto p
	}
	i = b
q:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	e = i
f:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(C))) = at
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = z + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ad == 0 {
		e = A
		goto f
	}
	i = A
	goto q
o:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9481(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, f, o, p, I, q, r, J, g, K, L, h, N, O int32
	var P, c, s, Q, R, S, b, T, U, V, t, W, X, u, v, w int32
	var Y, i, x, Z, e, aa, y, ab, ac, d, z, ad, ae, j, k, af int32
	var A, ag, ah, l, ai, B, aj, C, ak, al, am, n, an, D, ao, E int32
	var ap, aq, ar, as int32
	var at, au int64
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + H
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 8 {
		goto j
	}
	q = f
k:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K == 6 {
		goto l
	}
	h = Fn11641(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if h != 0 {
		c = h
		s = h
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ao - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(r)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	b = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, s, 3, 0, l0+Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != b {
		goto m
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ac != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if A&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	goto a
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto a
j:
	if o != 10 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if I != 8 {
		goto g
	}
	q = p + 8
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	s = L
	goto d
b:
	return 0
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u&65280 == 0 {
		e = b
		goto h
	}
	if u&255 == 10 {
		goto o
	}
	i = b
p:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
	e = i
h:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(y))) = at
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = v + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if Y == 0 {
		e = w
		goto h
	}
	i = w
	goto p
n:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9481(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10716(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto h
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
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+36))
	x = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, K, 5, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if x == 0 {
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	switch ay {
	case 0:
		goto k
	default:
		L = x
	case 15:
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = L
a:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = m.G0
	m.G0 = aA + 32
	return az + 28
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= o {
		goto n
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
		goto o
	}
	s = g
p:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t+(E|aj)<<2)))
	if F == -1 {
		goto q
	}
	u = F + t
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if G == i {
		w = u
		goto e
	}
	j = u
	k = G
r:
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
	am = Fn27942(m, k+16, i+16, H)
	a = m.M
	if am == 0 {
		w = j
		goto e
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I == -1 {
		goto s
	}
	v = I + t
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J != i {
		j = v
		k = J
		goto r
	}
	w = v
e:
	l = w
f:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto a
n:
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
		goto t
	}
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 8 {
		goto v
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&128 != 0 {
		goto w
	}
	Fn10064(m, d, 8405026)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
t:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A == 0 {
		goto y
	}
	p = A
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == W {
		goto A
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if X&8 == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = Fn11543(m, Z, p)
	a = m.M
	q = aa
g:
	if q != 0 {
		goto a
	}
	goto u
y:
	V = Fn10026(m)
	a = m.M
	p = V
	goto z
A:
	q = 1
	goto g
B:
	q = 0
	goto g
v:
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
w:
	Fn10062(m, d)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto x
	}
b:
	return 0
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ah&64 == 0 {
		goto C
	}
D:
	D = Fn11278(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	s = D
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = C - 1
	goto D
q:
	l = 0
	goto f
s:
	l = 0
	goto f
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	h = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, K, 5, e, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if b == h {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	if ax == 0 {
		L = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
E:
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
	Fn9481(m, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
}
func Fn10772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, d, L, N, j, r, s, O, f, g, k, t, u, v, w, x int32
	var y, P, Q, R, S, T, U, z, V, W, A, X, Y, B, h, C int32
	var Z, aa, ab, b, ac, ad, ae, af, ag, ah, ai, l, aj, ak, D, al int32
	var am, n, an, E, o, i, ao, F, ap, aq, G, H, I, p, ar, q int32
	var as, at, c, J, au, e int32
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + N
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if r != 6 {
		goto g
	}
	f = j
h:
	g = l0 + L
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 8 {
		B = g
		goto d
	}
	if k == 10 {
		goto i
	}
	x = k
	y = g
j:
	if x != 0 {
		A = y
		goto e
	}
	Fn10091(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q == 0 {
		A = 25636024
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = R
b:
	m.G0 = d + 16
	return e
d:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	b = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d+12, Z, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ai != 2 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l&1 != 0 {
		goto l
	}
	D = l
m:
	if D != 0 {
		goto f
	}
	Fn10109(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&16 != 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = an + 1
	E = n
	o = 2097928
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = i + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap != 1 {
		goto p
	}
	I = F
q:
	p = I << 4
	ar = *(*int32)(unsafe.Add(a, _consts[108]))
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(ar-q) < uint32(p) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = q + p
	c = q
	J = o
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	e = l1 + 28
	goto b
e:
	Fn10761(m, A, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Y
	goto b
c:
	z = 0
	Fn11869(m, z, 8757181, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = W
	goto b
t:
	Fn10093(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	if T == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = U
	goto b
g:
	switch r {
	case 0:
		goto t
	default:
		goto c
	case 10:
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if O != 6 {
		goto c
	}
	f = s + 8
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = 8
	v = t + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if w == u {
		B = v
		goto d
	}
	x = w
	y = v
	goto j
a:
	return 0
k:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	if ad == 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ah
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn10083(m, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
l:
	aj = *(*int32)(unsafe.Add(a, _consts[110]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+l)))
	D = ak
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	E = C
	o = 0
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(G) < uint32(i) {
		goto w
	}
	H = i
x:
	I = aq + F - H
	goto q
w:
	H = G
	goto x
r:
	as = Fn10053(m, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	J = o | 262144
	goto s
}
func Fn10776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, R, S, T, U, v, w, V, W, k, X, Y, Z, aa, b, ab int32
	var l, x, y, ac, n, z, A, ad, ae, af, ag, ah, B, ai, aj, ak int32
	var al, c, am, an, ao, ap, aq, o, ar, as, C, at, au, av, D, E int32
	var f, aw, F, ax, p, q, G, H, I, g, J, h, K, ay, r, i int32
	var j, az, L, aA, aB, N, O, P, s, aC, t, aD, aE, d, Q, aF int32
	var aG, aH, e, aI int32
	u = 0
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(T+U)))
	if v == 0 {
		goto i
	}
	b = v
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ab
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 6 {
		goto k
	}
	n = l
l:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if A == 0 {
		goto m
	}
	ad = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
n:
	if c == 0 {
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 2 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto p
	}
	C = o
q:
	if C != 0 {
		goto e
	}
	Fn10109(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&16 != 0 {
		r = b
		i = u
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av != 8 {
		goto g
	}
	D = 776
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b == f {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aw&1 != 0 {
		goto s
	}
	I = f
t:
	g = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(g == b)
	if g == b {
		h = J
		goto c
	}
	if g != 0 {
		I = g
		goto t
	}
	h = J
c:
	K = h
u:
	if K == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = ay
	i = D
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	L = j + az + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != 1 {
		goto v
	}
	P = L
w:
	s = P << 4
	aC = *(*int32)(unsafe.Add(a, _consts[108]))
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(aC-t) < uint32(s) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = t + s
	d = t
	Q = i
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	e = l1 + 28
b:
	aI = m.G0
	m.G0 = aI + 32
	return e
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+16))
	k = Fn10048(m, V, W, 512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Z+aa))) = k
	b = k
	goto j
a:
	return 0
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Y
	goto b
m:
	ak = Fn11576(m, b, z, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto n
d:
	B = 0
	Fn11869(m, B, 8757181, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aj
	goto b
A:
	Fn10093(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ah
	goto b
k:
	switch x {
	case 0:
		goto A
	default:
		goto d
	case 10:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if ac != 6 {
		goto d
	}
	n = y + 8
	goto l
o:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if am == 0 {
		goto B
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
	goto b
B:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn10083(m, b, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
p:
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+o)))
	C = as
	goto q
g:
	Fn10084(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aH
	goto b
r:
	r = E
	i = D
	goto f
s:
	F = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if F == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+288))
	p = ax
	q = F - 1
E:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = base.B2i32(G == b)
	if G == b {
		h = H
		goto c
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto E
	}
	h = H
	goto c
D:
	K = 0
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(N) < uint32(j) {
		goto F
	}
	O = j
G:
	P = aB + L - O
	goto w
F:
	O = N
	goto G
x:
	aD = Fn10053(m, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	Q = i | 262144
	goto y
}
func Fn10902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, f, J, K, L, c, s, N, t, u, O, P, Q, v, R int32
	var S, T, U, w, x, V, W, i, X, g, y, Y, Z, z, aa, ab int32
	var d, h, A, ac, j, e, k, ad, ae, af, l, B, n, ag, ah, o int32
	var C, D, E, F, G, p, ai, q, aj, H, ak, I, al, am, an, ao int32
	var ap int64
	_, _, _ = L, O, S
	b = *(*int32)(unsafe.Add(a, _consts[111]))
	if b == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+68))
	g = base.I32_div_s(b-X, int32(28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if y == 127 {
		goto d
	}
	if y == 70 {
		goto d
	}
	d = g
	h = i
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if A == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+100))
	j = 0
	e = ac
	k = -1
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d) < uint32(ad) {
		n = k
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(ae) <= uint32(d) {
		goto m
	}
n:
	l = j
o:
	B = j + 1
	if A != B {
		j = B
		e = e + 16
		k = l
		goto l
	}
	n = l
f:
	Fn10112(m, l0, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if ah&6 == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	C = o - 54
	if int32(1)<<(uint(C)%32)&262147 != 0 {
		goto p
	}
	D = 0
q:
	if D != 0 {
		goto b
	}
	if uint32(o-146) < 2 {
		goto b
	}
	if o == 109 {
		goto b
	}
	E = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch F - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		p = E
		goto g
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto h
	default:
	}
	G = F - 180
	if 16 < uint32(G) {
		goto h
	}
	if int32(1)<<(uint(G)%32)&82433 != 0 {
		p = E
		goto g
	}
h:
	p = 0
g:
	if p != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aj == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = Fn10903(m, l0, l1, n, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return an
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		goto r
	}
s:
	x = -1
	V = Fn10903(m, l0, l1, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
r:
	f = r
t:
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if K&4 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = f
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		f = w
		goto t
	}
	goto s
u:
	L = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[112])) = s
	ap = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, _consts[109])) = ap
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = N - c
	if t == 16384 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	if 31 < uint32(v) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[114]))
	if t != R {
		goto i
	}
	S = 25637460
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, _consts[113])) = v + 1
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	goto c
v:
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(u) <= 31 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
w:
	O = 25637468
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, _consts[116])) = u + 1
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	goto c
a:
	return 0
i:
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y&1 == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = Z + g
	Fn10113(m, l0, g, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = z
	h = ab
	goto e
x:
	d = g
	h = i
	goto e
k:
	n = -1
	goto f
m:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if uint32(af) < uint32(d) {
		l = k
		goto o
	}
	goto n
p:
	D = base.B2i32(uint32(C) <= 18)
	goto q
}
func Fn11049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, g, h, x, y, z, A, i, B, j, C, D, E, F, k int32
	var G, H, I, J, e, K, L, l, N, n, O, P, o, d, Q, p int32
	var R, S, T, q, f, U, r, V, W, X, Y, Z, aa, c, s, ab int32
	var t, u, ac, ad, ae, v, af, ag, ah, ai, aj int32
	var ak int64
	_, _, _ = aa, ac, ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if E&8 != 0 {
		goto f
	}
	k = 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+104))
	Fn11715(m, l0+A, B, j, C, D, b+48, k, G, H, l1+20, w+g&-4, z, g&3, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if J&8 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	l = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	Fn11314(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if O&4 != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o&2097152 != 0 {
		goto j
	}
	if o&4194304 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = q - 48
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	r = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(q-44)))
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
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if Z&4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = b
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aj + 28
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = F
	goto g
a:
	return 0
h:
	Fn11569(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	Fn11591(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	Fn11591(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	aa = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[112])) = s
	ak = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, _consts[109])) = ak
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = ab - c
	if t == 16384 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	if 31 < uint32(v) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	if t != af {
		goto e
	}
	ag = 25637460
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, _consts[113])) = v + 1
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	goto c
n:
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(u) <= 31 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
o:
	ac = 25637468
	ad = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, _consts[116])) = u + 1
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	goto c
e:
	Fn9438(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11313(m *base.Module, l0 int32) {
	a := m.M
	var f, d, e, g, h, t, i, j, c, u, k, l, n, o, b, v int32
	var p, w, q, x, r, y, s int32
	f = *(*int32)(unsafe.Add(a, _consts[118]))
	if f == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[119]))
		e = 12
		g = f * e
		h = g - e
		t = base.I32_div_u_s(h, e)
		i = (t + 1) & 3
		if i != 0 {
			j = i * 12
			c = d
			for {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				if l0 == u {
					*(*int32)(unsafe.Add(a, uint32(c))) = -1
				} else {
				}
				k = 12
				l = c + k
				n = j - k
				if n != 0 {
					j = n
					c = l
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = d
		}
		if uint32(h) < 36 {
		} else {
			b = o
			for {
				v = *(*int32)(unsafe.Add(a, uint32(b)))
				if l0 == v {
					*(*int32)(unsafe.Add(a, uint32(b))) = -1
				} else {
				}
				p = b + 12
				w = *(*int32)(unsafe.Add(a, uint32(p)))
				if l0 == w {
					*(*int32)(unsafe.Add(a, uint32(p))) = -1
				} else {
				}
				q = b + 24
				x = *(*int32)(unsafe.Add(a, uint32(q)))
				if l0 == x {
					*(*int32)(unsafe.Add(a, uint32(q))) = -1
				} else {
				}
				r = b + 36
				y = *(*int32)(unsafe.Add(a, uint32(r)))
				if l0 == y {
					*(*int32)(unsafe.Add(a, uint32(r))) = -1
				} else {
				}
				s = b + 48
				if s != d+g {
					b = s
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn11931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, C, b, n, D, E, o, g, c, F, p, h, G, q, r, s int32
	var H, i, I, j, t, u, v, J, w, e, f, K, L, N, O, x int32
	var P, Q, R, S, T, U, V, W, y, X, Y, Z, z, aa, ab, k int32
	var A, B, ac, ad, ae, af, ag, ah, l, ai, aj int32
	_, _, _ = P, S, Y
	d = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	n = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	if D == d {
		g = d
		c = l1
		goto e
	}
	E = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	if E&4437 == 0 {
		g = d
		c = l1
		goto e
	}
	if l1 == 200 {
		goto j
	}
	o = l1
k:
	g = 1
	c = o
e:
	F = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	if F == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	if p == -1 {
		goto m
	}
	t = p
n:
	u = 1
	if t != u {
		e = d
		f = u
		goto b
	}
	v = 0
	if 499 < c {
		goto o
	}
	if 399 < c {
		goto p
	}
	J = base.B2i32(c < 200)
	if c < 200 {
		goto q
	}
	w = 2
r:
	e = w
	f = J
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[126])))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	x = 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K + x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O + x
	P = Fn11843(m, b+92, 0, 8564528, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto d
	}
	if l2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	S = Fn11843(m, b+88, 0, 8578869, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U != 0 {
		goto f
	}
	l = b + 92
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9438(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = b + 96
	return
j:
	o = 500
	goto k
l:
	e = d
	f = 1
	goto b
m:
	h = 1
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	if G <= h {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	if q == 0 {
		goto t
	}
	r = q + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 <= s {
		i = s
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if H != 1 {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 8
	j = 0
u:
	*(*int32)(unsafe.Add(a, _consts[123])) = j
	t = j
	goto n
v:
	j = I
	goto u
c:
	I = Fn27737(m, i)
	a = m.M
	goto v
s:
	i = h
	goto c
t:
	i = h
	goto c
o:
	e = 1
	f = v
	goto b
p:
	e = 3
	f = v
	goto b
q:
	w = 0
	goto r
a:
	return
f:
	if g == 0 {
		k = 9355702
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, _consts[120]))
	y = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + y
	X = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + y
	Y = Fn11843(m, b+84, 0, 8432397, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z != 0 {
		k = z
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	l = b + 88
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11919(m, 3, 8558870, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l2 != 0 {
		goto y
	}
i:
	if g == 0 {
		goto d
	}
	l = b + 84
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11919(m, 3, 8701472, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn12110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, P, g, Q, R, S, T, U, V, W, X, j, k, Y, l, n int32
	var Z, aa, ab, ac, ad, ae, o, h, p, q, r, af, ag, s, t, u int32
	var ah, ai, aj, v, w, x, y, f, z, A, b, c, ak, al, am, an int32
	var ao, i, B, C, ap, aq, D, E, F, ar, as, at, G, H, I, J int32
	var K, L, d, e, N, au, av, aw int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto i
	}
	if l0 == g {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = Fn27948(m, S, T)
	a = m.M
	if U != 0 {
		goto d
	}
c:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != W {
		goto a
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(X)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 0 {
		goto j
	}
	if l2 == j {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aa + 1
e:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(ab)
l:
	aw = m.G0
	m.G0 = aw + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto l
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(ae)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = h >> 8
	q = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if h&1 != 0 {
		goto m
	}
	s = p
n:
	t = 2
	if h&t != 0 {
		goto o
	}
	u = t
p:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, r, l1, l2, s+l3, u, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	w = v | ad
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	y = x | ac
	if uint32(o) < 2 {
		d = y
		e = w
		goto b
	}
	f = l0 + 24
	z = v
	A = x
	b = y
	c = w
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if ak != 0 {
		d = b
		e = c
		goto b
	}
	if z&1 != 0 {
		goto r
	}
	if A&1 == 0 {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if an&1 == 0 {
		d = b
		e = c
		goto b
	}
g:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(ao)
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = i >> 8
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if i&1 != 0 {
		goto s
	}
	D = B
t:
	E = 2
	if i&E != 0 {
		goto u
	}
	F = E
v:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, C, l1, l2, D+l3, F, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	H = 1
	I = (G | b) & H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	K = (J | c) & H
	L = f + 8
	if uint32(L) < uint32(q+o<<3) {
		f = L
		z = J
		A = G
		b = I
		c = K
		goto q
	}
	d = I
	e = K
b:
	N = 1
	au = d & N
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(au)
	av = e & N
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(av)
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q == R {
		goto c
	}
	goto d
j:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != k {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Y == 1 {
		goto e
	}
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l == 2 {
		goto w
	}
	n = l
x:
	if n != 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Z == 1 {
		goto e
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	n = l4
	goto x
m:
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+p)))
	s = ag
	goto n
o:
	u = l4
	goto p
f:
	return
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if al == 1 {
		d = b
		e = c
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am&2 != 0 {
		goto g
	}
	d = b
	e = c
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+B)))
	D = aq
	goto t
u:
	F = l4
	goto v
}
func Fn13137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, K, f, L, q, N, O, j, P, k, e, Q, r, R, S, l int32
	var T, n, U, s, V, t, W, u, v, X, Y, w, Z, aa, ab, ac int32
	var ad, i, ae, g, af, ag, c, ah, ai, x, aj, ak, d, al, am, an int32
	var ao, ap, aq, ar, as, y, z, A, B, C, D, o, E, F, at, au int32
	var av, aw, G, p, H, ax, I, ay, az, aA, J, aB, b int32
	_, _, _, _ = ac, ah, al, aq
	h = 0
	K = m.G0
	f = K - 32
	m.G0 = f
	if l0 == h {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
j:
	if j == 0 {
		i = h
		goto c
	}
	if j == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = P
l:
	if k == 0 {
		i = h
		goto c
	}
	e = -1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch Q - 1 {
	case 0:
		u = h
		goto e
	case 1:
		goto m
	default:
		i = h
	case 3, 4:
		b = e
		goto a
	}
c:
	ae = *(*int32)(unsafe.Add(a, _consts[129]))
	g = m.T0[ae].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if g == 0 {
		goto n
	}
	x = Fn12622(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = Fn12526(m, ap, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as != 0 {
		goto p
	}
	H = i
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = Fn12618(m, ax, 9155420)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if I < 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	J = Fn12618(m, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if J < 0 {
		b = -1
		goto a
	}
	b = I + H + J
a:
	m.G0 = f + 32
	return b
f:
	b = -1
	goto a
g:
	b = -1
	goto a
h:
	b = -1
	goto a
i:
	j = 0
	goto j
k:
	k = 0
	goto l
e:
	v = Fn13129(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if v < 0 {
		b = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Fn12618(m, Y, 9154849)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if w < 0 {
		b = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	i = v + u + w
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	l = S
v:
	if l == 0 {
		b = e
		goto a
	}
	if l == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = T
x:
	if n == 0 {
		b = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if U != 2 {
		b = e
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn12586(m, V, s, l0+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if t < 0 {
		b = e
		goto a
	}
	u = t
	goto e
u:
	l = 0
	goto v
w:
	n = 0
	goto x
b:
	return 0
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = Fn12618(m, ab, 9355080)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto t
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = 9347869
	c = 0
	ah = Fn12213(m, c, c, c, ag, c, 25, 2, 3, c, c, c, c, c, 8580213, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	b = -1
	goto a
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9347869
	d = 0
	al = Fn12213(m, d, d, d, ak, d, 25, 2, 3, d, d, d, d, d, 8580213, f+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[an].(func(*base.Module, int32))(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = -1
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = z
	B = -1
z:
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	if D != z {
		A = D
		B = C
		goto z
	}
	o = C
A:
	if o <= 0 {
		goto B
	}
	if o == 1 {
		goto C
	}
	E = o - 1
	F = E
D:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	av = Fn12618(m, at, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == -1 {
		p = -1
		goto d
	}
	G = F - 1
	if G != 0 {
		F = G
		goto D
	}
	p = E
d:
	H = p + i
	goto q
y:
	o = -1
	goto A
B:
	p = -1
	goto d
C:
	p = 0
	goto d
r:
	b = -1
	goto a
}
func Fn14226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, T, b, g, q, y, z, r, c, A, B, C, D, U, k, E int32
	var s, t, u, F, v, V, f, h, W, G, X, Y, w, H, i, I int32
	var Z, aa, l, j, n, J, K, L, ab, N, O, o, P, d, ac, Q int32
	var x, ad, R, S, p int32
	_ = X
	e = 0
	T = m.G0
	b = T - 336
	m.G0 = b
	if e < l3 {
		goto d
	}
	g = e
e:
	if 64 <= g {
		goto f
	}
	q = g
g:
	y = 6
	if y <= g {
		goto h
	}
	z = g
i:
	r = q - z + 3
	c = 16 - int32(uint32(r)>>2)
	A = base.I32_div_s(l2, c)
	B = A + base.B2i32(A*c < l2)
	if B <= 0 {
		p = e
		goto a
	}
	C = 1
	if c <= C {
		goto j
	}
	D = c
k:
	U = base.B2i32(63 < uint32(r))
	k = l1
	E = e
	s = 1
	t = e
	u = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	F = c * t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	v = Fn14270(m, b+32, 289, 9297740, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v < 0 {
		goto m
	}
	if U == 0 {
		goto n
	}
	i = v
o:
	if uint32(i-290) <= 4294967292 {
		goto p
	}
	l = i
q:
	if 63 < uint32(r) {
		d = l
		goto c
	}
	if l2 <= F {
		d = l
		goto c
	}
	j = l
	n = 0
r:
	if j&-2 != 288 {
		goto s
	}
	o = j
t:
	P = n + 1
	if c <= P {
		d = o
		goto c
	}
	if n+s < l2 {
		j = o
		n = P
		goto r
	}
	d = o
c:
	if d&-2 != 288 {
		goto u
	}
	Q = d
v:
	x = Fn14227(m, b+32, Q, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if x < 0 {
		goto w
	}
	R = x + E
	S = t + 1
	if S != B {
		k = k + c
		E = R
		s = c + s
		t = S
		u = c + u
		goto l
	}
	p = R
a:
	m.G0 = b + 336
	return p
d:
	g = l3
	goto e
f:
	q = 64
	goto g
h:
	z = y
	goto i
j:
	D = C
	goto k
b:
	return 0
m:
	p = -1
	goto a
n:
	f = v
	h = 0
x:
	if uint32(f-290) <= 4294967291 {
		goto y
	}
	w = f
z:
	H = h + 1
	if D != H {
		f = w
		h = H
		goto x
	}
	i = w
	goto o
y:
	if l2 <= h+u {
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k+h))))
	if h == 7 {
		goto B
	}
	G = 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = Fn14270(m, b+32+f, 4, 8988963, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
D:
	w = f + 3
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b+32+f))) = 2105376
	goto D
B:
	G = 45
	goto C
p:
	I = b + 32 + i
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aa)
	l = i + 2
	goto q
s:
	J = j + 1
	K = 32
	L = b + K
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(ab)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	if 95 <= uint32((N-K)&255) {
		goto E
	}
	O = N
F:
	*(*uint8)(unsafe.Add(a, uint32(L+j))) = uint8(O)
	o = J
	goto t
E:
	O = 46
	goto F
u:
	ac = 10
	*(*uint16)(unsafe.Add(a, uint32(b+32+d))) = uint16(ac)
	Q = d + 1
	goto v
w:
	p = x
	goto a
}
func Fn14683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aU, cz, d, j, cA, L, N, O, cB, aV, cC, P, u, aW, aX, aY int32
	var Q, aZ, a0, R, S, a1, a2, T, U, a3, V, W, a4, X, Y, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, cD, Z, bd, be, aa, bf, ab, ac, bg int32
	var ad, ae, bh, af, ag, bi, bj, ah, cE, n, cF, ai, bk, b, cG, aj int32
	var cH, cI, cJ, cK, ak, cL, h, cM, bl, bm, v, k, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bn, bo, w, c1, c2, bp int32
	var c3, c4, c5, al, am, an, c6, bq, c7, ao, x, br, bs, bt, ap, bu int32
	var bv, aq, ar, bw, bx, as, at, by, au, av, bz, aw, ax, bA, bB, bC int32
	var bD, bE, bF, bG, bH, c8, ay, bI, bJ, az, bK, aA, aB, bL, aC, aD int32
	var bM, aE, aF, bN, bO, q, y, c9, bP, da, bQ, db, bR, aG, dc, c int32
	var bS, bT, z, A, dd, de, o, p, i, aH, bU, aI, bV, r, s, bW int32
	var bX, aJ, bY, bZ, aK, b0, b1, b2, b3, b4, B, df, b5, aL, b6, aM int32
	var b7, aN, b8, b9, ca, cb, cc, C, cd, dg, D, ce, cf, aO, aP, E int32
	var cg, ch, dh, F, ci, cj, di, G, ck, cl, cm, cn, t, co, dj, H int32
	var cp, aQ, aR, I, cq, cr, dk, J, cs, ct, dl, K, cu, cv, cw, l int32
	var cx, cy, dm, dn, aS, do, dp, dq, aT, dr, e, f, g, ds, dt, du int32
	var dv, dw, dx int32
	aU = 0
	cz = m.G0
	d = cz - 240
	m.G0 = d
	j = Fn15015(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = N - 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cB&4 != 0 {
		goto h
	}
	if N == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(cD+O<<2)))
	bd = 0
	be = 16
	aa = int32(uint32(Z) >> (uint(be) % 32))
	if aa != 0 {
		goto j
	}
	bf = bd
k:
	if aa != 0 {
		goto l
	}
	ab = Z
m:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto n
	}
	bg = 0
o:
	if ac != 0 {
		goto p
	}
	ad = ab
q:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto r
	}
	bh = 0
s:
	if ae != 0 {
		goto t
	}
	af = ad
u:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto v
	}
	bi = 0
w:
	if ag != 0 {
		goto x
	}
	bj = af
y:
	ah = O<<5 | base.B2i32(Z != bd) | bf | bg | bh | bi + base.B2i32(1 < uint32(bj))
e:
	cE = base.I32_div_s(ah+7, int32(8))
	n = cE + 1
	if l5 == 0 {
		goto z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	ai = cF
A:
	if j == 0 {
		goto B
	}
	b = Fn15838(m, n, 8985738, 319)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if b == 0 {
		goto C
	}
	cH = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cH)
	cI = Fn14352(m, l2, d+16, 96, 0, 1)
	a = m.M
	if cI < 0 {
		goto D
	}
	h = Fn15034(m, ai, 9193169, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if h != 0 {
		goto E
	}
	Fn14959(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn14960(m, 8985738, 338, 8626091)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aT = 0
	Fn14961(m, 3, 120, aT, aT)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = 0
	f = aT
	g = b
b:
	Fn15016(m, j)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn15012(m, e)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn15843(m, g, n, 8985738, 390)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn15844(m, d+112, 64)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn15844(m, d+176, 64)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn15844(m, d+16, 96)
	a = m.M
	dx = m.ExcPending
	if dx == 0 {
		m.G0 = d + 240
		return f
	}
a:
	return 0
h:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aV {
		goto F
	}
	bb = L
G:
	if N != 0 {
		goto H
	}
	bc = 0
I:
	ah = bc
	goto e
F:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = cC
	u = O
	aW = L
	aX = aV
	aY = L
J:
	if u != 0 {
		goto K
	}
	Q = -1
L:
	aZ = 0
	a0 = 16
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = int32(uint32(R) >> (uint(a0) % 32))
	if S != 0 {
		goto M
	}
	a1 = aZ
N:
	a2 = 0
	if S != 0 {
		goto O
	}
	T = R
P:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto Q
	}
	a3 = a2
R:
	if U != 0 {
		goto S
	}
	V = T
T:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto U
	}
	a4 = 0
V:
	if W != 0 {
		goto W
	}
	X = V
X:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto Y
	}
	a5 = 0
Z:
	if Y != 0 {
		goto aa
	}
	a6 = X
ab:
	if u != 0 {
		goto ac
	}
	a7 = a1 | base.B2i32(R != a2) | a3 | a4 | a5 + base.B2i32(1 < uint32(a6))
ad:
	a8 = (Q^-1)&32 + aW + a7
	a9 = 1
	ba = aX - a9
	if ba != 0 {
		P = P + 4
		u = u - a9
		aW = a8
		aX = ba
		aY = Q
		goto J
	}
	bb = a8
	goto G
K:
	Q = aY
	goto L
M:
	a1 = a0
	goto N
O:
	T = S
	goto P
Q:
	a3 = 8
	goto R
S:
	V = U
	goto T
U:
	a4 = 4
	goto V
W:
	X = W
	goto X
Y:
	a5 = 2
	goto Z
aa:
	a6 = Y
	goto ab
ac:
	a7 = aZ
	goto ad
H:
	bc = bb
	goto I
i:
	ah = 0
	goto e
j:
	bf = be
	goto k
l:
	ab = aa
	goto m
n:
	bg = 8
	goto o
p:
	ad = ac
	goto q
r:
	bh = 4
	goto s
t:
	af = ae
	goto u
v:
	bi = 2
	goto w
x:
	bj = ag
	goto y
z:
	ai = 0
	goto A
B:
	bk = 0
	e = bk
	f = bk
	g = aU
	goto b
C:
	aj = 0
	e = aj
	f = aj
	g = aj
	goto b
D:
	Fn14959(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14960(m, 8985738, 332, 8626091)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 3, 117, ak, ak)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = 0
	f = ak
	g = b
	goto b
E:
	bl = aU
ae:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bm)
	if base.B2i32(uint32(n) < 2) == bm {
		goto af
	}
ag:
	c3 = Fn14349(m, b, n, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c5 | 4
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = am - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if c6&4 != 0 {
		goto ai
	}
	if am == 0 {
		goto aj
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(c8+an<<2)))
	bI = 0
	bJ = 16
	az = int32(uint32(ay) >> (uint(bJ) % 32))
	if az != 0 {
		goto ak
	}
	bK = bI
al:
	if az != 0 {
		goto am
	}
	aA = ay
an:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto ao
	}
	bL = 0
ap:
	if aB != 0 {
		goto aq
	}
	aC = aA
ar:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto as
	}
	bM = 0
at:
	if aD != 0 {
		goto au
	}
	aE = aC
av:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto aw
	}
	bN = 0
ax:
	if aF != 0 {
		goto ay
	}
	bO = aE
az:
	q = an<<5 | base.B2i32(ay != bI) | bK | bL | bM | bN + base.B2i32(1 < uint32(bO))
f:
	if q < 0 {
		goto d
	}
	y = int32(uint32(q) >> 5)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c9 <= y {
		goto d
	}
	bP = q & 31
	if bP == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + 1
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = da + y<<2
	db = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = db & int32(int64(bR<<(uint(bP)%32))^int64(bR))
d:
	aG = 0
	dc = m.G0
	c = dc - 16
	if l1 != 0 {
		goto aB
	}
	bS = aG
aC:
	if bS == 0 {
		goto aD
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dd&4 == 0 {
		goto aE
	}
aF:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < p {
		goto aG
	}
	i = p
aH:
	if i <= 0 {
		C = aG
		goto aI
	}
	aH = A
	bU = aG
	aI = z
	bV = i
aJ:
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = r ^ s
	bX = 31
	aJ = (r - s ^ s | bW ^ r) >> (uint(bX) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	bY = -1
	bZ = aJ ^ bY
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	aK = (s ^ (r ^ (s - r) | bW)) >> (uint(bX) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	b0 = aK ^ bY
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b0
	b1 = 1
	b2 = b0&(aJ|bU&bZ) | aK&b1
	b3 = 4
	b4 = bV - b1
	if b4 != 0 {
		aH = aH + b3
		bU = b2
		aI = aI + b3
		bV = b4
		goto aJ
	}
	C = b2
aI:
	if o <= p {
		t = C
		goto g
	}
	cd = o - i
	if cd&1 != 0 {
		goto aK
	}
	aO = C
	aP = i
aL:
	if cd == 1 {
		t = aO
		goto g
	}
	E = A + aP<<2
	cg = o - aP
	ch = aO
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if dh != 0 {
		goto aN
	}
	F = -1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	ci = -1
	cj = F ^ ci
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cj
	di = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if di != 0 {
		goto aP
	}
	G = ci
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	ck = G ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = 1
	cm = ck&cl | G&(cj&cl|ch&F)
	cn = cg - 2
	if cn != 0 {
		E = E + 8
		cg = cn
		ch = cm
		goto aM
	}
	t = cm
g:
	if p <= o {
		l = t
		goto c
	}
	co = p - i
	if co&1 != 0 {
		goto aR
	}
	aQ = t
	aR = i
aS:
	if co == 1 {
		l = aQ
		goto c
	}
	I = z + aR<<2
	cq = p - aR
	cr = aQ
aT:
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if dk != 0 {
		goto aU
	}
	J = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	cs = -1
	ct = J ^ cs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	dl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dl != 0 {
		goto aW
	}
	K = cs
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	cu = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	cv = cu | K&(ct|cr&J)
	cw = cq - 2
	if cw != 0 {
		I = I + 8
		cq = cw
		cr = cv
		goto aT
	}
	l = cv
c:
	cx = l
aY:
	if cx < 0 {
		goto aZ
	}
	cy = bl + 1
	if cy != 64 {
		bl = cy
		goto ae
	}
	Fn14959(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn14960(m, 8985738, 385, 8626091)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aS = 0
	Fn14961(m, 3, 786691, aS, aS)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e = h
	f = aS
	g = b
	goto b
af:
	v = 1
a0:
	k = 0
	cN = Fn16289(m, ai, d+176, 64, k)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN <= 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cP = Fn15022(m, j, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cR = Fn15023(m, j, d+15, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cT = Fn15023(m, j, d+16, 96)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cV = Fn15023(m, j, l3, l4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cX = Fn15023(m, j, d+176, 64)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	cZ = Fn15025(m, j, d+112, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		e = h
		f = k
		g = b
		goto b
	}
	bn = 64
	bo = n - v
	if uint32(bn) <= uint32(bo) {
		goto a1
	}
	w = bo
a2:
	if w != 0 {
		goto a3
	}
a4:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	c2 = c1 + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(c2)
	bp = w + v
	if uint32(bp) < uint32(n) {
		v = bp
		goto a0
	}
	goto ag
a1:
	w = bn
	goto a2
a3:
	base.MemoryCopy(m, b+v, d+112, w)
	goto a4
ah:
	e = h
	f = 0
	g = b
	goto b
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bq {
		goto a5
	}
	bG = al
a6:
	if am != 0 {
		goto a7
	}
	bH = 0
a8:
	q = bH
	goto f
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = c7
	x = an
	br = al
	bs = bq
	bt = al
a9:
	if x != 0 {
		goto ba
	}
	ap = -1
bb:
	bu = 0
	bv = 16
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ar = int32(uint32(aq) >> (uint(bv) % 32))
	if ar != 0 {
		goto bc
	}
	bw = bu
bd:
	bx = 0
	if ar != 0 {
		goto be
	}
	as = aq
bf:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto bg
	}
	by = bx
bh:
	if at != 0 {
		goto bi
	}
	au = as
bj:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto bk
	}
	bz = 0
bl:
	if av != 0 {
		goto bm
	}
	aw = au
bn:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto bo
	}
	bA = 0
bp:
	if ax != 0 {
		goto bq
	}
	bB = aw
br:
	if x != 0 {
		goto bs
	}
	bC = bw | base.B2i32(aq != bx) | by | bz | bA + base.B2i32(1 < uint32(bB))
bt:
	bD = (ap^-1)&32 + br + bC
	bE = 1
	bF = bs - bE
	if bF != 0 {
		ao = ao + 4
		x = x - bE
		br = bD
		bs = bF
		bt = ap
		goto a9
	}
	bG = bD
	goto a6
ba:
	ap = bt
	goto bb
bc:
	bw = bv
	goto bd
be:
	as = ar
	goto bf
bg:
	by = 8
	goto bh
bi:
	au = at
	goto bj
bk:
	bz = 4
	goto bl
bm:
	aw = av
	goto bn
bo:
	bA = 2
	goto bp
bq:
	bB = ax
	goto br
bs:
	bC = bu
	goto bt
a7:
	bH = bG
	goto a8
aj:
	q = 0
	goto f
ak:
	bK = bJ
	goto al
am:
	aA = az
	goto an
ao:
	bL = 8
	goto ap
aq:
	aC = aB
	goto ar
as:
	bM = 4
	goto at
au:
	aE = aD
	goto av
aw:
	bN = 2
	goto ax
ay:
	bO = aF
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto d
aB:
	bS = l0
	goto aC
aD:
	bT = 0
	cx = base.B2i32(l1 == bT) - base.B2i32(l0 == bT)
	goto aY
bu:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = B - df
	if b5 != 0 {
		l = b5
		goto c
	}
	aL = 0
	if B <= aL {
		l = aL
		goto c
	}
	b6 = B<<2 - 4
	aM = b6 + z
	b7 = B + 1
	aN = A + b6
bv:
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b8 == b9 {
		goto bw
	}
	if uint32(b9) < uint32(b8) {
		goto bx
	}
	cc = -1
by:
	l = cc
	goto c
aE:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if de&4 == 0 {
		goto bu
	}
	goto aF
aG:
	i = o
	goto aH
bw:
	ca = 4
	cb = b7 - 1
	if 2 <= cb {
		aM = aM - ca
		b7 = cb
		aN = aN - ca
		goto bv
	}
	l = aL
	goto c
bx:
	cc = 1
	goto by
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(A+i<<2)))
	if dg != 0 {
		goto bz
	}
	D = -1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	ce = D ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	cf = 1
	aO = ce&cf | D&C
	aP = i + cf
	goto aL
bz:
	D = 0
	goto bA
aN:
	F = 0
	goto aO
aP:
	G = 0
	goto aQ
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(z+i<<2)))
	if dj != 0 {
		goto bB
	}
	H = -1
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	cp = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	aQ = cp | H&t
	aR = i + 1
	goto aS
bB:
	H = 0
	goto bC
aU:
	J = 0
	goto aV
aW:
	K = 0
	goto aX
aZ:
	e = h
	f = 1
	g = b
	goto b
}
func Fn14739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, D, E, r, h, F, k, G, s, H, I, t, J, l int32
	var K, u, L, N, f, v, w, O, g, P, Q, n, o, R, S, x int32
	var T, U, e, V, W, X, Y, p, y, Z, aa, q, ab, ac, ad, ae int32
	var i, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var d, z, au, A, av, aw, ax, ay, B, az, aA, aB, aC, j int32
	c = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	if l1 == c {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto n
	}
	u = -1
	L = Fn15874(m, b, r, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		j = u
		goto c
	}
	f = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G0
	g = O - 32
	m.G0 = g
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = Q
p:
	o = base.B2i32(n == 0)
	R = Fn15881(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = c
		goto b
	}
	if o == 0 {
		goto q
	}
	e = b
r:
	V = Fn15748(m, e, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	X = Fn15748(m, e, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto d
	}
	p = 0
	if g == p {
		q = p
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		q = p
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z - aa
	q = 1
g:
	if q == 0 {
		goto d
	}
	if n == 0 {
		goto h
	}
	ab = Fn15880(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto h
	}
s:
	Fn15888(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = c
b:
	m.G0 = g + 32
	if d == 0 {
		goto i
	}
	z = b + 28
	if z == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	A = 1
u:
	if A == 0 {
		goto i
	}
	av = Fn15880(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto v
	}
i:
	Fn14433(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15888(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = -1
c:
	m.G0 = b + 32
	return j
m:
	D = Fn15877(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = c
		goto f
	}
	j = -1
	goto c
a:
	return 0
n:
	h = Fn14432(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto w
	}
x:
	Fn14433(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = -1
	goto c
w:
	k = 0
	G = m.G0
	s = G - 16
	m.G0 = s
	if h == k {
		l = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	I = H & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	t = Fn15839(m, 20, 8976472, 110)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		l = k
		goto j
	}
	l = 1
j:
	m.G0 = s + 16
	if l != 0 {
		f = h
		goto f
	}
	goto x
o:
	n = 1
	goto p
q:
	x = g + 4
	T = Fn15877(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		d = c
		goto b
	}
	e = x
	goto r
h:
	ad = Fn15882(m, b, 48, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 65535 < uint32(i) {
		d = c
		goto b
	}
	if 256 <= uint32(i) {
		goto y
	}
	if uint32(i) < 128 {
		goto k
	}
	aj = Fn15882(m, b, 129, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto k
	}
	d = c
	goto b
d:
	if o == 0 {
		goto s
	}
	d = c
	goto b
l:
	if o == 0 {
		goto z
	}
A:
	ar = Fn15872(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = base.B2i32(ar != 0)
	goto b
y:
	af = Fn15882(m, b, 130, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		d = c
		goto b
	}
	ah = Fn15882(m, b, base.I64_extend_i32_u(i), 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto l
	}
	d = c
	goto b
k:
	al = Fn15882(m, b, base.I64_extend_i32_u(i), 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto l
	}
	d = c
	goto b
z:
	an = Fn15748(m, b, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		d = c
		goto b
	}
	ap = Fn15748(m, b, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		d = c
		goto b
	}
	goto A
v:
	if l1 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + aB
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = aC
	goto c
t:
	A = 0
	goto u
B:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	Fn14433(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, I, c, q, g, r, J, K, L, N, O, s, t, P, Q int32
	var u, R, v, w, S, T, x, U, j, V, W, X, Y, Z, y, z int32
	var aa, ab, A, ac, B, ad, ae, af, k, ag, ah, ai, aj, C, l, ak int32
	var D, al, am, an, ao, ap, aq, e, f, ar, h, E, i, as, at, n int32
	var F, o, au, av, aw, G, ax, ay, az, aA, aB, d, aC, aD, aE, H int32
	var aF, aG, aH int32
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == p {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = I
h:
	if c != 0 {
		goto i
	}
	q = p
j:
	if q == 0 {
		goto k
	}
	g = 1
	switch l1 - g {
	case 0:
		goto l
	case 1:
		goto m
	case 2, 3, 4, 5, 6, 7, 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		d = g
		goto b
	case 12:
		goto q
	default:
	}
	if l1 == 101 {
		goto r
	}
n:
	aA = Fn14237(m, c, l1, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
b:
	return d
g:
	c = 0
	goto h
i:
	q = b
	goto j
k:
	return base.B2i32(l1 == 2)
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aC & -16
	aD = Fn14237(m, c, 101, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aG | aH&15
	return aD
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af != 1 {
		goto d
	}
	k = b + 32
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+2572))
	if ag == ah {
		goto s
	}
t:
	C = 0
	l = Fn14988(m, l0, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l < 0 {
		d = l
		goto b
	}
	if l != 0 {
		goto c
	}
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	am = *(*int32)(unsafe.Add(a, uint32(b)+2572))
	if al != am {
		d = D
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an == ao {
		goto c
	}
	d = D
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y < z {
		goto u
	}
	B = y - z
	if 0 < B {
		d = B
		goto b
	}
	ad = Fn14237(m, c, 10, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return ad
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	t = *(*int32)(unsafe.Add(a, uint32(b)+2572))
	if uint32(s) < uint32(t) {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v < w {
		goto w
	}
	j = v - w + (s - t)
	if j == 0 {
		goto x
	}
	if 0 < j {
		d = j
		goto b
	}
e:
	Y = Fn14237(m, c, 13, l2, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L <= 0 {
		d = g
		goto b
	}
	N = Fn14237(m, c, 2, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
l:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	J = Fn14237(m, c, r, l2, l3)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return J
	}
a:
	return 0
v:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8988253, 543, 8702891)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 32, 786691, u, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return -1
w:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8988253, 547, 8702891)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 32, 786691, x, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return -1
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto e
	}
	d = g
	goto b
u:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8988253, 560, 8702891)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 32, 786691, A, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = au & -16
	av = Fn14237(m, c, 11, l2, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	az = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ay | az&15
	return av
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = m.G0
	h = ar - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == e {
		o = e
		goto f
	}
	i = Fn15046(m, f, k, f+4, E, h+12)
	a = m.M
	if i == 0 {
		o = e
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if as&1 != 0 {
		goto z
	}
	at = 10
	*(*uint8)(unsafe.Add(a, uint32(k+i))) = uint8(at)
	n = i + 1
A:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n+k))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	o = n
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	m.G0 = h + 16
	goto c
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ai == aj {
		goto y
	}
	goto t
z:
	n = i
	goto A
}
func Fn15132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aB, b, aC, aD, l, f, aE, aF, aG, n, o, p, aH, P, aI int32
	var q, g, Q, R, S, r, T, U, s, t, V, W, u, v, X, w int32
	var x, Y, y, z, Z, aa, ab, ac, ad, ae, af, ag, aJ, A, ah, ai int32
	var B, aj, C, D, ak, E, F, al, G, H, am, an, I, aK, aL, ao int32
	var J, aM, aN, h, aO, ap, aq, aP, aQ, aR, aS, i, j, ar, K, as int32
	var aT, aU, at, L, k, au, aV, aW, aX, av, aw, N, ax, O, ay, aY int32
	var aZ, az, aA, a0, a1, d, a2, e int32
	c = 0
	aB = m.G0
	b = aB - 128
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	if l2 == c {
		e = c
		goto c
	}
	if l1 != 0 {
		goto f
	}
	l = 9355702
g:
	if l1 != 0 {
		goto h
	}
	f = 9355702
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aE == 0 {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = o - 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aH&4 != 0 {
		goto k
	}
	if o == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aJ+p<<2)))
	ah = 0
	ai = 16
	B = int32(uint32(A) >> (uint(ai) % 32))
	if B != 0 {
		goto m
	}
	aj = ah
n:
	if B != 0 {
		goto o
	}
	C = A
p:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto q
	}
	ak = 0
r:
	if D != 0 {
		goto s
	}
	E = C
t:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto u
	}
	al = 0
v:
	if F != 0 {
		goto w
	}
	G = E
x:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto y
	}
	am = 0
z:
	if H != 0 {
		goto A
	}
	an = G
B:
	I = p<<5 | base.B2i32(A != ah) | aj | ak | al | am + base.B2i32(1 < uint32(an))
d:
	if I <= 32 {
		goto C
	}
	h = Fn14308(m, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if h == 0 {
		e = c
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	if ap == 45 {
		goto D
	}
	aq = 9355702
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	aP = Fn14268(m, l0, 9308215, b+96)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 120
	aR = Fn14268(m, l0, 8580213, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		d = c
		goto b
	}
	i = h + base.B2i32(ap == 45)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == 0 {
		goto e
	}
	if uint32(j-65) < 26 {
		goto F
	}
	ar = j
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32(K-65) < 26 {
		goto H
	}
	as = K
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9355702
	aT = Fn14268(m, l0, 8989004, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT <= 0 {
		d = c
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if at == 0 {
		goto e
	}
	L = 1
	k = i + 2
	au = at
J:
	if L&15 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 120
	aV = Fn14268(m, l0, 8580184, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV <= 0 {
		d = c
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	av = 9355702
	aw = aX
L:
	N = aw & 255
	if uint32(N-65) < 26 {
		goto M
	}
	ax = N
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if uint32(O-65) < 26 {
		goto O
	}
	ay = O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aY = Fn14268(m, l0, 8989004, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		d = c
		goto b
	}
	az = k + 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA != 0 {
		L = L + 1
		k = az
		au = aA
		goto J
	}
e:
	a0 = Fn14268(m, l0, 9355080, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = base.B2i32(0 < a0)
b:
	Fn15841(m, h, 8986818, 824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b + 128
	return e
f:
	l = 9298503
	goto g
h:
	f = l1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aF = Fn14268(m, l0, 9337943, b+112)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		e = aF
		goto c
	}
a:
	return 0
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < P {
		goto Q
	}
	af = n
R:
	if o != 0 {
		goto S
	}
	ag = 0
T:
	I = ag
	goto d
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = aI
	g = p
	Q = n
	R = P
	S = n
U:
	if g != 0 {
		goto V
	}
	r = -1
W:
	T = 0
	U = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(U) % 32))
	if t != 0 {
		goto X
	}
	V = T
Y:
	W = 0
	if t != 0 {
		goto Z
	}
	u = s
aa:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto ab
	}
	X = W
ac:
	if v != 0 {
		goto ad
	}
	w = u
ae:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto af
	}
	Y = 0
ag:
	if x != 0 {
		goto ah
	}
	y = w
ai:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto aj
	}
	Z = 0
ak:
	if z != 0 {
		goto al
	}
	aa = y
am:
	if g != 0 {
		goto an
	}
	ab = V | base.B2i32(s != W) | X | Y | Z + base.B2i32(1 < uint32(aa))
ao:
	ac = (r^-1)&32 + Q + ab
	ad = 1
	ae = R - ad
	if ae != 0 {
		q = q + 4
		g = g - ad
		Q = ac
		R = ae
		S = r
		goto U
	}
	af = ac
	goto R
V:
	r = S
	goto W
X:
	V = U
	goto Y
Z:
	u = t
	goto aa
ab:
	X = 8
	goto ac
ad:
	w = v
	goto ae
af:
	Y = 4
	goto ag
ah:
	y = x
	goto ai
aj:
	Z = 2
	goto ak
al:
	aa = z
	goto am
an:
	ab = T
	goto ao
S:
	ag = af
	goto T
l:
	I = 0
	goto d
m:
	aj = ai
	goto n
o:
	C = B
	goto p
q:
	ak = 8
	goto r
s:
	E = D
	goto t
u:
	al = 4
	goto v
w:
	G = F
	goto x
y:
	am = 2
	goto z
A:
	an = H
	goto B
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ao
	if aL != 0 {
		goto ap
	}
	J = 9355702
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aM = Fn14268(m, l0, 9343406, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto c
ap:
	J = 9225772
	goto aq
D:
	aq = 9236699
	goto E
F:
	ar = j | 32
	goto G
H:
	as = K | 32
	goto I
K:
	av = 9158226
	aw = au
	goto L
M:
	ax = N | 32
	goto N
O:
	ay = O | 32
	goto P
}
func Fn15159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, bB, bC, bD, at, bE, i, bF, g, bG, j, bH, h, bI, z, bJ int32
	var b, bK, k, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, p, au int32
	var A, B, av, bW, bX, bY, C, aw, bZ, b0, d, b1, b2, b3, D, E int32
	var F, b4, ax, b5, G, q, ay, az, aA, H, aB, aC, I, J, aD, aE int32
	var K, L, aF, N, O, aG, P, Q, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var b6, R, aP, aQ, S, aR, T, U, aS, V, W, aT, X, Y, aU, aV int32
	var Z, aW, aX, aa, b7, b8, b9, ca, cb, cc, aY, cd, ce, cf, cg, ab int32
	var ch, ci, aZ, cj, ck, cl, cm, ac, a0, a1, ad, r, cn, l, a2, a3 int32
	var a4, co, cp, ae, af, a5, a6, a7, a8, a9, s, t, ba, cq, cr, cs int32
	var ct, bb, bc, ag, u, cu, n, bd, be, bf, cv, cw, ah, ai, bg, bh int32
	var bi, bj, bk, v, w, bl, cx, cy, cz, cA, aj, bm, cB, cC, cD, cE int32
	var cF, cG, bn, cH, cI, cJ, cK, ak, cL, cM, bo, cN, cO, cP, cQ, bp int32
	var bq, cR, cS, cT, cU, al, br, bs, o, e, f, cV, cW, cX, cY, cZ int32
	var c0, c1, bt, c2, bu, am, c3, x, bv, y, an, ao, bw, bx, c4, c5 int32
	var ap, aq, ar, by, c6, c7, as, c8, c9, bz, bA, da int32
	c = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bB <= c {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	at = bD & 1
z:
	if at == 0 {
		goto A
	}
	Fn14317(m, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = Fn14319(m, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = Fn14319(m, l2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = Fn14319(m, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	h = Fn14319(m, l2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = Fn14319(m, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	b = Fn14319(m, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	k = Fn14319(m, l2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	bM = Fn14344(m, g, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto c
	}
	bO = Fn14430(m, g, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto c
	}
	bQ = Fn14344(m, j, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto c
	}
	bS = Fn14430(m, j, 3)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bU == 0 {
		e = c
		f = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bV != 0 {
		e = c
		f = c
		goto b
	}
	p = -1
B:
	au = p + 1
	A = p + 2
	B = 0
	if A < B {
		C = B
		goto j
	}
	av = int32(uint32(A) >> 5)
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bW <= av {
		C = B
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+av<<2)))
	C = int32(uint32(bY)>>(uint(A)%32)) & 1
j:
	if C == 0 {
		p = au
		goto B
	}
	aw = p + 2
	bZ = Fn14421(m, z, g, aw)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto c
	}
	d = Fn14404(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	b2 = Fn14406(m, d, l0, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto C
	}
	if l1 == 0 {
		goto D
	}
	if 0 < l1 {
		aX = l1
		goto k
	}
	o = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	e = d
	f = 1
b:
	Fn14346(m, i)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14346(m, g)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn14346(m, j)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn14346(m, h)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn14346(m, z)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn14346(m, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn14346(m, k)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if l2 != 0 {
		goto E
	}
l:
	Fn14405(m, e)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	return f
y:
	at = 0
	goto z
A:
	return 0
a:
	return 0
c:
	e = 0
	f = c
	goto b
C:
	e = d
	f = c
	goto b
k:
	aa = c
F:
	b7 = Fn14681(m, k, j, l2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		e = d
		f = c
		goto b
	}
	b9 = Fn14429(m, k, 2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		e = d
		f = c
		goto b
	}
	if l4 == 0 {
		goto m
	}
	cb = Fn14397(m, i, k, l0, l2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		e = d
		f = c
		goto b
	}
	aY = 0
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cd != 1 {
		ab = aY
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cf != 1 {
		ab = aY
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = base.B2i32(cg == 0)
n:
	if ab != 0 {
		goto m
	}
	o = 1
	goto d
D:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = E - 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if b4&4 != 0 {
		goto G
	}
	if E == 0 {
		goto H
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(b6+F<<2)))
	aP = 0
	aQ = 16
	S = int32(uint32(R) >> (uint(aQ) % 32))
	if S != 0 {
		goto I
	}
	aR = aP
J:
	if S != 0 {
		goto K
	}
	T = R
L:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto M
	}
	aS = 0
N:
	if U != 0 {
		goto O
	}
	V = T
P:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto Q
	}
	aT = 0
R:
	if W != 0 {
		goto S
	}
	X = V
T:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto U
	}
	aU = 0
V:
	if Y != 0 {
		goto W
	}
	aV = X
X:
	Z = F<<5 | base.B2i32(R != aP) | aR | aS | aT | aU + base.B2i32(1 < uint32(aV))
o:
	if 2048 < Z {
		goto Y
	}
	aW = 64
Z:
	aX = aW
	goto k
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < ax {
		goto aa
	}
	aN = D
ab:
	if E != 0 {
		goto ac
	}
	aO = 0
ad:
	Z = aO
	goto o
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = b5
	q = F
	ay = D
	az = ax
	aA = D
ae:
	if q != 0 {
		goto af
	}
	H = -1
ag:
	aB = 0
	aC = 16
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	J = int32(uint32(I) >> (uint(aC) % 32))
	if J != 0 {
		goto ah
	}
	aD = aB
ai:
	aE = 0
	if J != 0 {
		goto aj
	}
	K = I
ak:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto al
	}
	aF = aE
am:
	if L != 0 {
		goto an
	}
	N = K
ao:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto ap
	}
	aG = 0
aq:
	if O != 0 {
		goto ar
	}
	P = N
as:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto at
	}
	aH = 0
au:
	if Q != 0 {
		goto av
	}
	aI = P
aw:
	if q != 0 {
		goto ax
	}
	aJ = aD | base.B2i32(I != aE) | aF | aG | aH + base.B2i32(1 < uint32(aI))
ay:
	aK = (H^-1)&32 + ay + aJ
	aL = 1
	aM = az - aL
	if aM != 0 {
		G = G + 4
		q = q - aL
		ay = aK
		az = aM
		aA = H
		goto ae
	}
	aN = aK
	goto ab
af:
	H = aA
	goto ag
ah:
	aD = aC
	goto ai
aj:
	K = J
	goto ak
al:
	aF = 8
	goto am
an:
	N = L
	goto ao
ap:
	aG = 4
	goto aq
ar:
	P = O
	goto as
at:
	aH = 2
	goto au
av:
	aI = Q
	goto aw
ax:
	aJ = aB
	goto ay
ac:
	aO = aN
	goto ad
H:
	Z = 0
	goto o
I:
	aR = aQ
	goto J
K:
	T = S
	goto L
M:
	aS = 8
	goto N
O:
	V = U
	goto P
Q:
	aT = 4
	goto R
S:
	X = W
	goto T
U:
	aU = 2
	goto V
W:
	aV = Y
	goto X
Y:
	aW = 128
	goto Z
az:
	o = 3
	goto d
m:
	ch = Fn14331(m, b, k, z, l0, l2, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		e = d
		f = c
		goto b
	}
	aZ = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cj != 1 {
		ac = aZ
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl != 1 {
		ac = aZ
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = base.B2i32(cm == 0)
p:
	if ac != 0 {
		goto g
	}
	if g != 0 {
		goto aA
	}
	a0 = 0
aB:
	if a0 == 0 {
		goto aC
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad != 0 {
		goto aD
	}
	r = 1
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != cn {
		s = r
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a2 < l {
		s = r
		goto e
	}
	if ad != 0 {
		goto aF
	}
	a3 = -1
aG:
	if l < a2 {
		goto q
	}
	if l <= 0 {
		goto aH
	}
	a4 = l<<2 - 4
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = a4 + co
	af = cp + a4
	a5 = l + 1
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(a7) < uint32(a6) {
		s = r
		goto e
	}
	if uint32(a6) < uint32(a7) {
		goto q
	}
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ae = ae - a8
		af = af - a8
		a5 = a9
		goto aI
	}
	t = 0
h:
	if t == 0 {
		goto g
	}
	if uint32(aw) < 2 {
		goto aJ
	}
	ba = au
aK:
	cq = Fn14344(m, h, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		e = d
		f = c
		goto b
	}
	cs = Fn14391(m, b, h, h, l0, l2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		e = d
		f = c
		goto b
	}
	if g != 0 {
		goto aL
	}
	bb = 0
aM:
	if bb == 0 {
		goto aN
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ag != 0 {
		goto aO
	}
	u = 1
aP:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != cu {
		v = u
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bd < n {
		v = u
		goto f
	}
	if ag != 0 {
		goto aQ
	}
	be = -1
aR:
	if n < bd {
		goto r
	}
	if n <= 0 {
		goto aS
	}
	bf = n<<2 - 4
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bf + cv
	ai = cw + bf
	bg = n + 1
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bi) < uint32(bh) {
		v = u
		goto f
	}
	if uint32(bh) < uint32(bi) {
		goto r
	}
	bj = 4
	bk = bg - 1
	if 2 <= bk {
		ah = ah - bj
		ai = ai - bj
		bg = bk
		goto aT
	}
	w = 0
i:
	if w == 0 {
		goto g
	}
	bl = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cx != 1 {
		aj = bl
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz != 1 {
		aj = bl
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = base.B2i32(cA == 0)
s:
	if aj != 0 {
		goto t
	}
	bm = ba - 1
	if bm != 0 {
		ba = bm
		goto aK
	}
aJ:
	cD = Fn14344(m, h, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		e = d
		f = c
		goto b
	}
	cF = Fn14391(m, b, h, h, l0, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		e = d
		f = c
		goto b
	}
	bn = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cH != 1 {
		ak = bn
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ != 1 {
		ak = bn
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = base.B2i32(cK == 0)
u:
	if ak != 0 {
		goto t
	}
	cL = Fn14344(m, h, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		e = d
		f = c
		goto b
	}
t:
	bo = 0
	if l4 == bo {
		o = bo
		goto d
	}
	cN = Fn14430(m, h, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		e = d
		f = c
		goto b
	}
	cP = Fn14397(m, i, h, l0, l2)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		e = d
		f = c
		goto b
	}
	bp = 1
	bq = 0
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cR != bp {
		al = bq
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != 1 {
		al = bq
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = base.B2i32(cU == 0)
v:
	if al != 0 {
		goto aU
	}
	br = bp
aV:
	o = br
	goto d
aW:
	bs = aa + 1
	if bs != aX {
		aa = bs
		goto F
	}
	goto az
g:
	cB = Fn15156(m, l3, 1, aa)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto aW
	}
	e = d
	f = c
	goto b
aA:
	a0 = b
	goto aB
aC:
	if b != 0 {
		goto aX
	}
	a1 = base.B2i32(g != 0)
aY:
	t = a1
	goto h
aX:
	a1 = -1
	goto aY
aD:
	r = -1
	goto aE
e:
	t = s
	goto h
aF:
	a3 = 1
	goto aG
q:
	s = a3
	goto e
aH:
	t = 0
	goto h
aL:
	bb = b
	goto aM
aN:
	if b != 0 {
		goto aZ
	}
	bc = base.B2i32(g != 0)
a0:
	w = bc
	goto i
aZ:
	bc = -1
	goto a0
aO:
	u = -1
	goto aP
f:
	w = v
	goto i
aQ:
	be = 1
	goto aR
r:
	v = be
	goto f
aS:
	w = 0
	goto i
aU:
	br = 2
	goto aV
E:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if bt != 0 {
		goto a1
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bu = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bu
	am = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c3+bu<<2)))
	if uint32(am) <= uint32(x) {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = am - x
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bv - y
	an = 1
	ao = (bv - an) & 15
	if y&an == 0 {
		ap = y
		aq = ao
		goto x
	}
	bw = 1
	bx = y - bw
	if ao != 0 {
		ap = bx
		aq = ao - bw
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c5
	ap = bx
	aq = 15
x:
	if am == x+an {
		goto w
	}
	ar = aq
	by = ap
a2:
	if ar == 0 {
		goto a3
	}
	as = ar - 1
a4:
	if as != 0 {
		goto a5
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c9
	bz = 15
a6:
	bA = by - 2
	if bA != 0 {
		ar = bz
		by = bA
		goto a2
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = x
	goto l
a1:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bt - 1
	goto l
a3:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c7
	as = 15
	goto a4
a5:
	bz = as - 1
	goto a6
}
func Fn15247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, ca, k, v, cb, cc, cd, ce, g, b, cf, cg, ch, aM, ci, cj int32
	var ck, c, cl, aN, cm, h, cn, p, co, j, cp, q, aO, cq, cr, l int32
	var w, x, y, cs, aP, ct, z, r, aQ, aR, aS, A, aT, aU, B, C int32
	var aV, aW, D, E, aX, F, G, aY, H, I, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, cu, J, a7, a8, K, a9, L, N, ba, O, P, bb, Q, R int32
	var bc, bd, S, cv, n, T, U, V, cw, be, cx, W, s, bf, bg, bh int32
	var X, bi, bj, Y, Z, bk, bl, aa, ab, bm, ac, ad, bn, ae, af, bo int32
	var bp, bq, br, bs, bt, bu, bv, cy, ag, bw, bx, ah, by, ai, aj, bz int32
	var ak, al, bA, am, an, bB, bC, ao, cz, ap, cA, cB, o, aq, ar, as int32
	var cC, bD, cD, at, t, bE, bF, bG, au, bH, bI, av, aw, bJ, bK, ax int32
	var ay, bL, az, aA, bM, aB, aC, bN, bO, bP, bQ, bR, bS, bT, bU, cE int32
	var aD, bV, bW, aE, bX, aF, aG, bY, aH, aI, bZ, aJ, aK, b0, b1, aL int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, b2, b3, c0, c1, c2, c3, c4, c5, b4, c6, c7 int32
	var c8, c9, da, db, dc, b5, u, d, e, f, dd, de, b6, df, dg, dh int32
	var b7, b8, b9, di, dj int32
	i = 0
	ca = m.G0
	k = ca - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	v = 101
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cb == i {
		u = v
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cc == 0 {
		u = v
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cd == 0 {
		d = i
		e = i
		f = v
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if ce == 0 {
		goto i
	}
	g = 524291
	b = Fn15839(m, 8, 8979623, 36)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if b == 0 {
		u = g
		goto c
	}
	cg = Fn14340(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	aM = Fn14340(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if cj == 0 {
		goto j
	}
	if aM == 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	c = Fn14312(m, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	aN = Fn14319(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	h = Fn14319(m, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	p = Fn14319(m, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	j = Fn14319(m, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if j == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	q = l1
	aO = i
m:
	cq = Fn15248(m, l2, c, k+12, b, l0, q, l3, l4, l5, l6)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = x - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cs&4 != 0 {
		goto n
	}
	if x == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(cu+y<<2)))
	a7 = 0
	a8 = 16
	K = int32(uint32(J) >> (uint(a8) % 32))
	if K != 0 {
		goto p
	}
	a9 = a7
q:
	if K != 0 {
		goto r
	}
	L = J
s:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto t
	}
	ba = 0
u:
	if N != 0 {
		goto v
	}
	O = L
w:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto x
	}
	bb = 0
y:
	if P != 0 {
		goto z
	}
	Q = O
A:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto B
	}
	bc = 0
C:
	if R != 0 {
		goto D
	}
	bd = Q
E:
	S = y<<5 | base.B2i32(J != a7) | a9 | ba | bb | bc + base.B2i32(1 < uint32(bd))
d:
	cv = base.I32_div_s(S+7, int32(8))
	if cv < q {
		goto F
	}
	ap = q
G:
	cA = Fn14349(m, l0, ap, aN)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		d = c
		e = b
		f = g
		goto b
	}
H:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	as = ar - 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if cC&4 != 0 {
		goto I
	}
	if ar == 0 {
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(cE+as<<2)))
	bV = 0
	bW = 16
	aE = int32(uint32(aD) >> (uint(bW) % 32))
	if aE != 0 {
		goto K
	}
	bX = bV
L:
	if aE != 0 {
		goto M
	}
	aF = aD
N:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto O
	}
	bY = 0
P:
	if aG != 0 {
		goto Q
	}
	aH = aF
R:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto S
	}
	bZ = 0
T:
	if aI != 0 {
		goto U
	}
	aJ = aH
V:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto W
	}
	b0 = 0
X:
	if aK != 0 {
		goto Y
	}
	b1 = aJ
Z:
	aL = as<<5 | base.B2i32(aD != bV) | bX | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
e:
	cF = Fn14680(m, h, aL-1, -1, 0, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cH == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cI | 4
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cJ | 4
	cK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cK | 4
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cN = Fn14391(m, j, h, cL, cM, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cR = Fn14391(m, j, j, cP, cQ, c)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cU = Fn14391(m, p, h, aN, cT, c)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cY = Fn14387(m, cW, j, p, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c1 = Fn14391(m, b2, b2, b3, c0, c)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c4 = Fn14396(m, h, h, c3, c)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c7 = Fn14391(m, b4, b4, h, c6, c)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		d = c
		e = b
		f = g
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if dc == 0 {
		goto f
	}
	b7 = c
	b8 = b3
	b9 = b
aa:
	Fn14316(m, b7)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn14337(m, b8)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.G0 = k + 16
	return b9
b:
	Fn14959(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn14960(m, 8980864, 195, 8458946)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b6 = 0
	Fn14961(m, 10, f, b6, b6)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn15243(m, e)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b7 = d
	b8 = dh
	b9 = i
	goto aa
c:
	d = i
	e = 0
	f = u
	goto b
i:
	u = 111
	goto c
a:
	return 0
j:
	d = 0
	e = b
	f = g
	goto b
k:
	d = 0
	e = b
	f = g
	goto b
l:
	d = 0
	e = b
	f = g
	goto b
g:
	d = c
	e = b
	f = 116
	goto b
n:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < aP {
		goto ab
	}
	a5 = w
ac:
	if x != 0 {
		goto ad
	}
	a6 = 0
ae:
	S = a6
	goto d
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	z = ct
	r = y
	aQ = w
	aR = aP
	aS = w
af:
	if r != 0 {
		goto ag
	}
	A = -1
ah:
	aT = 0
	aU = 16
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	C = int32(uint32(B) >> (uint(aU) % 32))
	if C != 0 {
		goto ai
	}
	aV = aT
aj:
	aW = 0
	if C != 0 {
		goto ak
	}
	D = B
al:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto am
	}
	aX = aW
an:
	if E != 0 {
		goto ao
	}
	F = D
ap:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto aq
	}
	aY = 0
ar:
	if G != 0 {
		goto as
	}
	H = F
at:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto au
	}
	aZ = 0
av:
	if I != 0 {
		goto aw
	}
	a0 = H
ax:
	if r != 0 {
		goto ay
	}
	a1 = aV | base.B2i32(B != aW) | aX | aY | aZ + base.B2i32(1 < uint32(a0))
az:
	a2 = (A^-1)&32 + aQ + a1
	a3 = 1
	a4 = aR - a3
	if a4 != 0 {
		z = z + 4
		r = r - a3
		aQ = a2
		aR = a4
		aS = A
		goto af
	}
	a5 = a2
	goto ac
ag:
	A = aS
	goto ah
ai:
	aV = aU
	goto aj
ak:
	D = C
	goto al
am:
	aX = 8
	goto an
ao:
	F = E
	goto ap
aq:
	aY = 4
	goto ar
as:
	H = G
	goto at
au:
	aZ = 2
	goto av
aw:
	a0 = I
	goto ax
ay:
	a1 = aT
	goto az
ad:
	a6 = a5
	goto ae
o:
	S = 0
	goto d
p:
	a9 = a8
	goto q
r:
	L = K
	goto s
t:
	ba = 8
	goto u
v:
	O = N
	goto w
x:
	bb = 4
	goto y
z:
	Q = P
	goto A
B:
	bc = 2
	goto C
D:
	bd = R
	goto E
F:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = U - 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cw&4 != 0 {
		goto aA
	}
	if U == 0 {
		goto aB
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(cy+V<<2)))
	bw = 0
	bx = 16
	ah = int32(uint32(ag) >> (uint(bx) % 32))
	if ah != 0 {
		goto aC
	}
	by = bw
aD:
	if ah != 0 {
		goto aE
	}
	ai = ag
aF:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto aG
	}
	bz = 0
aH:
	if aj != 0 {
		goto aI
	}
	ak = ai
aJ:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto aK
	}
	bA = 0
aL:
	if al != 0 {
		goto aM
	}
	am = ak
aN:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto aO
	}
	bB = 0
aP:
	if an != 0 {
		goto aQ
	}
	bC = am
aR:
	ao = V<<5 | base.B2i32(ag != bw) | by | bz | bA | bB + base.B2i32(1 < uint32(bC))
h:
	cz = base.I32_div_s(ao+7, int32(8))
	ap = cz
	goto G
aA:
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < be {
		goto aS
	}
	bu = T
aT:
	if U != 0 {
		goto aU
	}
	bv = 0
aV:
	ao = bv
	goto h
aS:
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	W = cx
	s = V
	bf = T
	bg = be
	bh = T
aW:
	if s != 0 {
		goto aX
	}
	X = -1
aY:
	bi = 0
	bj = 16
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = int32(uint32(Y) >> (uint(bj) % 32))
	if Z != 0 {
		goto aZ
	}
	bk = bi
a0:
	bl = 0
	if Z != 0 {
		goto a1
	}
	aa = Y
a2:
	ab = int32(uint32(aa) >> 8)
	if ab != 0 {
		goto a3
	}
	bm = bl
a4:
	if ab != 0 {
		goto a5
	}
	ac = aa
a6:
	ad = int32(uint32(ac) >> 4)
	if ad != 0 {
		goto a7
	}
	bn = 0
a8:
	if ad != 0 {
		goto a9
	}
	ae = ac
ba:
	af = int32(uint32(ae) >> 2)
	if af != 0 {
		goto bb
	}
	bo = 0
bc:
	if af != 0 {
		goto bd
	}
	bp = ae
be:
	if s != 0 {
		goto bf
	}
	bq = bk | base.B2i32(Y != bl) | bm | bn | bo + base.B2i32(1 < uint32(bp))
bg:
	br = (X^-1)&32 + bf + bq
	bs = 1
	bt = bg - bs
	if bt != 0 {
		W = W + 4
		s = s - bs
		bf = br
		bg = bt
		bh = X
		goto aW
	}
	bu = br
	goto aT
aX:
	X = bh
	goto aY
aZ:
	bk = bj
	goto a0
a1:
	aa = Z
	goto a2
a3:
	bm = 8
	goto a4
a5:
	ac = ab
	goto a6
a7:
	bn = 4
	goto a8
a9:
	ae = ad
	goto ba
bb:
	bo = 2
	goto bc
bd:
	bp = af
	goto be
bf:
	bq = bi
	goto bg
aU:
	bv = bu
	goto aV
aB:
	ao = 0
	goto h
aC:
	by = bx
	goto aD
aE:
	ai = ah
	goto aF
aG:
	bz = 8
	goto aH
aI:
	ak = aj
	goto aJ
aK:
	bA = 4
	goto aL
aM:
	am = al
	goto aN
aO:
	bB = 2
	goto aP
aQ:
	bC = an
	goto aR
I:
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < bD {
		goto bh
	}
	bT = aq
bi:
	if ar != 0 {
		goto bj
	}
	bU = 0
bk:
	aL = bU
	goto e
bh:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	at = cD
	t = as
	bE = aq
	bF = bD
	bG = aq
bl:
	if t != 0 {
		goto bm
	}
	au = -1
bn:
	bH = 0
	bI = 16
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(av) >> (uint(bI) % 32))
	if aw != 0 {
		goto bo
	}
	bJ = bH
bp:
	bK = 0
	if aw != 0 {
		goto bq
	}
	ax = av
br:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto bs
	}
	bL = bK
bt:
	if ay != 0 {
		goto bu
	}
	az = ax
bv:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto bw
	}
	bM = 0
bx:
	if aA != 0 {
		goto by
	}
	aB = az
bz:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto bA
	}
	bN = 0
bB:
	if aC != 0 {
		goto bC
	}
	bO = aB
bD:
	if t != 0 {
		goto bE
	}
	bP = bJ | base.B2i32(av != bK) | bL | bM | bN + base.B2i32(1 < uint32(bO))
bF:
	bQ = (au^-1)&32 + bE + bP
	bR = 1
	bS = bF - bR
	if bS != 0 {
		at = at + 4
		t = t - bR
		bE = bQ
		bF = bS
		bG = au
		goto bl
	}
	bT = bQ
	goto bi
bm:
	au = bG
	goto bn
bo:
	bJ = bI
	goto bp
bq:
	ax = aw
	goto br
bs:
	bL = 8
	goto bt
bu:
	az = ay
	goto bv
bw:
	bM = 4
	goto bx
by:
	aB = aA
	goto bz
bA:
	bN = 2
	goto bB
bC:
	bO = aC
	goto bD
bE:
	bP = bH
	goto bF
bj:
	bU = bT
	goto bk
J:
	aL = 0
	goto e
K:
	bX = bW
	goto L
M:
	aF = aE
	goto N
O:
	bY = 8
	goto P
Q:
	aH = aG
	goto R
S:
	bZ = 4
	goto T
U:
	aJ = aI
	goto V
W:
	b0 = 2
	goto X
Y:
	b1 = aK
	goto Z
f:
	b5 = aO + 1
	if b5 != 10 {
		q = ap
		aO = b5
		goto m
	}
	goto g
	goto g
}
func Fn15350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, d, e, A, B, f, C, D, g, E, F, h, G, H, k int64
	var I, J, i, K, L, j, N, O, b, c, l, n, o, p, q, r int64
	var s, t, u, v, w, x int64
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	d = 144115188075855870
	e = y - z + d
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = A - B + d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	g = C - D + d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	h = E - F + d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	k = G - H + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	I = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	i = I - J + d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i
	K = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	j = K - L + d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	N = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	b = 72057594037927935
	c = 56
	l = g&b + int64(uint64(f)>>(uint(c)%64))
	n = h&b + int64(uint64(g)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(l)>>(uint(c)%64)) + n&b
	o = f&b + int64(uint64(e)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l&b + int64(uint64(o)>>(uint(c)%64))
	p = j&b + int64(uint64(i)>>(uint(c)%64))
	q = O - N + d
	r = int64(uint64(j)>>(uint(c)%64)) + q&b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = int64(uint64(p)>>(uint(c)%64)) + r&b
	s = int64(uint64(q) >> (uint(c) % 64))
	t = e&b + s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o&b + int64(uint64(t)>>(uint(c)%64))
	u = int64(uint64(r) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u + t&b
	v = s + k
	w = i&b + int64(uint64(v)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = p&b + int64(uint64(w)>>(uint(c)%64))
	x = v&b + int64(uint64(h)>>(uint(c)%64)) + u
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = w&b + int64(uint64(x)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x&b + int64(uint64(n)>>(uint(c)%64))
	return
}
func Fn15736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, P, Q, t, R, f, h, u, v, S, w, i, T, j, U int32
	var x, y, V, z, k, l, A, B, b, n, W, X, Y, Z, o, C int32
	var D, E, aa, ab, ac, ad, d, ae, F, af, ag, ah, G, ai, p, H int32
	var c, q, aj, I, ak, al, am, an, ao, ap, aq, ar, J, K, as, r int32
	var at, s, e, au, av, L, aw, g, ax int32
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = base.I32_div_u_s(Q<<8, t)
	if uint32(R) < uint32(P) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) <= uint32(u) {
		goto h
	}
	x = t
	y = u
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 2
	k = V + h<<(uint(z)%32)
	l = k + v<<(uint(z)%32)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == A {
		goto c
	}
	b = B
	n = k
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = base.I32_rem_u_s(W, f)
	if h == X {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	o = n
l:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		b = C
		n = o
		goto j
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto m
	}
	ac = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = base.I32_rem_u_s(d, ae)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(F) < uint32(af) {
		goto o
	}
	G = F
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ai + G<<2
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H == 0 {
		s = p
		goto d
	}
	c = H
	q = p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj != d {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, ao, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto f
	}
e:
	J = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K != 0 {
		c = K
		q = J
		goto q
	}
	s = J
d:
	e = Fn15838(m, 12, 8982660, 130)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw + 1
	g = L
b:
	ax = m.G0
	m.G0 = ax + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		s = q
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	g = at
	goto b
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = as + 1
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = f << 1
	i = Fn15746(m, S, w, 4, 8982660, 253)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = f << 2
	if j != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = U
	y = 0
	goto i
a:
	return 0
u:
	base.MemoryFill(m, i+j, int32(0), j)
	goto v
k:
	o = b + 4
	goto l
m:
	aa = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = base.I32_rem_u_s(d, ag)
	G = ah
	goto p
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, ak, l1, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	goto f
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av + 1
	g = 0
	goto b
}
func Fn17245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, E, c, y, e, f, j, n, k, l, o, p, F, G, H, z int32
	var A, I, t, u, J, K, L, q, d, r, s, h, i, B, C, D int32
	var N, O, P, Q, R, S, T, U, V, W, v, X, Y, Z, aa, ab int32
	var w, ac, ad, ae, af, ag, ah, ai, aj, ak, x, al, am, an, g int32
	b = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l0 == b {
		g = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto c
	}
	e = l1
	f = y
	j = b
	n = b
	k = b
	l = b
	o = b
	p = b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch F - 107 {
	case 0:
		goto j
	default:
		q = j
		d = n
		r = k
		s = l
		h = o
		i = p
	case 8:
		goto k
	case 9:
		goto l
	}
d:
	B = e + 20
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		e = B
		f = C
		j = q
		n = d
		k = r
		l = s
		o = h
		p = i
		goto i
	}
	if d == 0 {
		goto g
	}
	D = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if N&D != 0 {
		g = D
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 5 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8974678, 206, 8529098)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 103, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = v
b:
	m.G0 = c + 16
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = -1
	g = 1
	goto b
e:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8964143, u, 8610758)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	goto b
o:
	if l == 0 {
		q = j
		d = e
		r = k
		s = e
		h = o
		i = p
		goto d
	}
	u = 148
	goto e
f:
	q = j
	d = n
	r = k
	s = l
	h = o
	i = p
	goto d
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if z != 97 {
		goto p
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if A != 103 {
		goto q
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	t = 0 - I
h:
	if t == 0 {
		goto o
	}
	goto f
k:
	H = Fn27948(m, 8933177, f+1)
	a = m.M
	if H != 0 {
		goto f
	}
	if k == 0 {
		q = j
		d = n
		r = e
		s = l
		h = o
		i = e
		goto d
	}
	u = 137
	goto e
j:
	G = Fn27948(m, 8685434, f+1)
	a = m.M
	if G != 0 {
		goto f
	}
	if j == 0 {
		q = e
		d = n
		r = k
		s = l
		h = e
		i = p
		goto d
	}
	u = 126
	goto e
p:
	t = 97 - z
	goto h
q:
	t = 103 - A
	goto h
a:
	return 0
g:
	if i != 0 {
		goto r
	}
s:
	if h == 0 {
		goto c
	}
	ah = Fn15912(m, h, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != an {
		g = 0
		goto b
	}
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, P, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto g
	}
	goto n
r:
	Y = Fn15912(m, i, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto s
u:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8974678, 213, 8529098)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 103, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = w
	goto b
t:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8974678, 223, 8529098)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 103, x, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = x
	goto b
}
func Fn17783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, e, f, y, an, z, b, A, c, g, l, B, C, h, D, E int32
	var i, F, G, j, H, n, I, J, o, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, p, ab, ac, q, k, r, ad int32
	var s, ae, af, ag, ah, ai, t, aj, u int32
	var v, ak, d, ao, ap, aq, al, am, w int64
	if l2 == 0 {
		goto a
	}
	x = int32(uint32(l3) >> 3)
	e = l1
	f = l2
	y = base.B2i32(l4 == 0)
c:
	if y&1 == 0 {
		goto d
	}
e:
	if x != 0 {
		goto f
	}
	aj = e
	u = f
g:
	if u != 0 {
		e = aj
		f = u
		y = 0
		goto c
	}
a:
	return
d:
	an = m.G0
	z = 208
	b = an - z
	m.G0 = b
	Fn17782(m, b, l0, 0)
	a = m.M
	Fn17782(m, l0, b, 1)
	a = m.M
	Fn17782(m, b, l0, 2)
	a = m.M
	Fn17782(m, l0, b, 3)
	a = m.M
	Fn17782(m, b, l0, 4)
	a = m.M
	Fn17782(m, l0, b, 5)
	a = m.M
	Fn17782(m, b, l0, 6)
	a = m.M
	Fn17782(m, l0, b, 7)
	a = m.M
	Fn17782(m, b, l0, 8)
	a = m.M
	Fn17782(m, l0, b, 9)
	a = m.M
	Fn17782(m, b, l0, 10)
	a = m.M
	Fn17782(m, l0, b, 11)
	a = m.M
	Fn17782(m, b, l0, 12)
	a = m.M
	Fn17782(m, l0, b, 13)
	a = m.M
	Fn17782(m, b, l0, 14)
	a = m.M
	Fn17782(m, l0, b, 15)
	a = m.M
	Fn17782(m, b, l0, 16)
	a = m.M
	Fn17782(m, l0, b, 17)
	a = m.M
	Fn17782(m, b, l0, 18)
	a = m.M
	Fn17782(m, l0, b, 19)
	a = m.M
	Fn17782(m, b, l0, 20)
	a = m.M
	Fn17782(m, l0, b, 21)
	a = m.M
	Fn17782(m, b, l0, 22)
	a = m.M
	Fn17782(m, l0, b, 23)
	a = m.M
	m.G0 = b + z
	goto e
f:
	A = 0
	c = A
	g = f
	l = 1
h:
	v = *(*int64)(unsafe.Add(a, uint32(l0+c)))
	B = base.I32_wrap_i64(int64(uint64(v) >> 32))
	C = base.I32_wrap_i64(int64(uint64(v)>>40))&65280 | B&-16777216
	h = 4
	D = -252645136
	E = (int32(uint32(C)>>(uint(h)%32)) | C) & D
	i = 2
	F = -858993460
	G = (int32(uint32(E)>>(uint(i)%32)) | E) & F
	j = 1
	H = -1431655766
	n = base.I32_wrap_i64(v)
	I = 16
	J = int32(uint32(n) >> (uint(I) % 32))
	o = 8
	K = 16711935
	L = (J<<(uint(o)%32) | J) & K
	N = 252645135
	O = (L<<(uint(h)%32) | L) & N
	P = 858993459
	Q = (O<<(uint(i)%32) | O) & P
	R = 1431655765
	S = (int32(uint32(G)>>(uint(j)%32))|G)&H | (Q<<(uint(j)%32)|Q)&R
	T = B << (uint(I) % 32)
	U = (int32(uint32(T)>>(uint(o)%32)) | T) & -16711936
	V = (int32(uint32(U)>>(uint(h)%32)) | U) & D
	W = (int32(uint32(V)>>(uint(i)%32)) | V) & F
	X = (n&255 | n<<(uint(o)%32)) & K
	Y = (X<<(uint(h)%32) | X) & N
	Z = (Y<<(uint(i)%32) | Y) & P
	aa = (int32(uint32(W)>>(uint(j)%32))|W)&H | (Z<<(uint(j)%32)|Z)&R
	p = e + c
	if uint32(g) <= 7 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	*(*int32)(unsafe.Add(a, uint32(p+4))) = S
	ah = 8
	ai = g - ah
	t = c + ah
	if uint32(l) < uint32(x) {
		goto j
	}
b:
	aj = e + t
	u = ai
	goto g
i:
	ab = g & 3
	ak = base.I64_extend_i32_u(aa) | base.I64_extend_i32_u(S)<<32
	if uint32(c-f) <= 4294967292 {
		goto k
	}
	ad = p
	am = ak
l:
	s = ad
	w = am
	ae = ab
m:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(w)
	af = 1
	ag = ae - af
	if ag != 0 {
		s = s + af
		w = int64(uint64(w) >> 8)
		ae = ag
		goto m
	}
	goto a
k:
	ac = e + c
	q = 0
	d = ak
n:
	k = q + ac
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	ao = int64(uint64(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(ao)
	ap = int64(uint64(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(ap)
	aq = int64(uint64(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(aq)
	al = int64(uint64(d) >> 32)
	r = q + 4
	if g&4 != r {
		q = r
		d = al
		goto n
	}
	if ab == 0 {
		goto a
	}
	ad = r + ac
	am = al
	goto l
j:
	if t+(A-f) != 0 {
		c = t
		g = ai
		l = l + 1
		goto h
	}
	goto b
	goto b
}
func Fn18552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, o, b, j, h, d, c, p, q, r, s, t, u, v, w, x int32
	var k, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, e, l, n, Q, R, f int32
	var g int64
	i = 0
	o = m.G0
	b = o - 128
	m.G0 = b
	if l0 == i {
		f = i
		goto c
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto d
	}
	h = l1
	d = j
	c = i
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch p - 100 {
	case 0:
		goto f
	default:
		e = c
	case 5:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 15:
		goto j
	}
b:
	l = h + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		h = l
		d = n
		c = e
		goto e
	}
d:
	Q = Fn18546(m, l0, b+72)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
c:
	m.G0 = b + 128
	return f
j:
	K = Fn27948(m, 8473149, d+1)
	a = m.M
	if K != 0 {
		e = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	e = c
	goto b
i:
	F = Fn27948(m, 8867296, d+1)
	a = m.M
	if F != 0 {
		e = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	e = c
	goto b
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if y != 101 {
		e = c
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if z != 121 {
		e = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if A != 0 {
		e = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	e = c
	goto b
g:
	u = Fn27948(m, 8639589, d+1)
	a = m.M
	if u != 0 {
		e = c
		goto b
	}
	if 5 <= c {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+104+c<<2))) = h
	k = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	e = k
	goto b
f:
	q = Fn27948(m, 8445567, d+1)
	a = m.M
	if q != 0 {
		e = c
		goto b
	}
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8966589, 314, 8610857)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn14961(m, 57, 524556, 8898576, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 0
		goto c
	}
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8966589, 323, 8610857)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn14961(m, 57, 126, 8546408, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	goto c
m:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8966589, 357, 8610857)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn14961(m, 57, 252, 8908320, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	goto c
l:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8966589, 370, 8610857)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	goto c
k:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8966589, 381, 8610857)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	goto c
}
func Fn19007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, K, k, B, e, g, d, h, l, n, L, N, C, D, O, v int32
	var E, P, F, G, Q, R, S, o, p, i, j, H, I, q, r, s int32
	var T, c, U, w, x, y, V, W, J, z, X, Y, Z, aa, A, ab int32
	var ac, ad, ae, af, t, ag, ah, f, u int32
	b = 0
	K = m.G0
	k = K - 16
	m.G0 = k
	if l0 == b {
		u = b
		goto d
	}
	if l2 == 0 {
		q = b
		r = b
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		q = b
		r = b
		goto g
	}
	e = l2
	g = b
	d = B
	h = b
	l = b
	n = b
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if L != 112 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch N - 114 {
	case 0:
		goto l
	default:
		o = g
		p = h
		i = l
		j = n
	case 3:
		goto m
	}
f:
	H = e + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		e = H
		g = o
		d = I
		h = p
		l = i
		n = j
		goto k
	}
	q = i
	r = j
g:
	if l1&3 == 0 {
		u = b
		goto d
	}
	s = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l0 == s {
		f = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	w = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = w << 2
	y = int32(uint32(x) >> 1)
	if q == 0 {
		A = w
		goto h
	}
	if l1&1 == 0 {
		A = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	V = Fn15926(m, q, c+8, x, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = s
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == J {
		goto n
	}
	if J != y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = aa
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + A<<1
	if r == 0 {
		goto c
	}
	ab = Fn15926(m, r, c+8, y, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != y {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ae
	f = 1
b:
	m.G0 = c + 16
	u = f
d:
	m.G0 = k + 16
	return u
e:
	o = g
	p = h
	i = l
	j = n
	goto f
i:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8964595, G, 8610605)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	Fn14961(m, 57, 252, 8908320, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = b
	goto d
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 98 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	F = P
p:
	if F != 0 {
		goto e
	}
	if h == 0 {
		o = g
		p = e
		i = l
		j = e
		goto f
	}
	G = 59
	goto i
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if C != 105 {
		goto q
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if D != 118 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	v = O
j:
	if v != 0 {
		goto e
	}
	if g == 0 {
		o = e
		p = h
		i = e
		j = n
		goto f
	}
	G = 48
	goto i
q:
	v = 105 - C
	goto j
r:
	v = 118 - D
	goto j
o:
	F = 98 - E
	goto p
a:
	return 0
c:
	Fn15844(m, l0, 128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ag == t {
		f = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	Fn15844(m, l0, 128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = t
	goto b
n:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = z
	X = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l0 + Y<<(uint(z)%32)
	f = z
	goto b
}
func Fn19955(m *base.Module, l0 int32) {
	a := m.M
	var j, p, h, i, d, k, l, e, q, c, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, n, f, o, I, b int32
	var g, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	var ab, ac, ad, ae, af, ag int64
	_, _, _, _ = C, E, V, X
	j = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p <= j {
		goto f
	}
	h = 36
	i = j
	d = 2
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k + h
	e = l - 4
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if q == 0 {
		goto h
	}
	if d < i {
		goto i
	}
j:
	f = d + 1
b:
	o = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < I {
		h = h + 16
		i = o
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if 2 < f {
		goto d
	}
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 460
	if b == g {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	J = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(J) <= uint32(b) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(K) <= uint32(b) {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(N) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
d:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	goto k
h:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = d
	goto b
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(r) <= uint32(c) {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(s) <= uint32(c) {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(c) < uint32(u)) {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(c))) = v
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = d
		goto b
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if w != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	if y != 0 {
		goto r
	}
s:
	G = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = d
	goto b
q:
	Fn19856(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = d
		goto b
	}
a:
	return
r:
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = F - 1
	goto s
i:
	n = k + d<<4
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ac
	goto j
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if P != 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, _consts[134]))
	if R != 0 {
		goto u
	}
v:
	Z = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
t:
	Fn19856(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
u:
	S = *(*int32)(unsafe.Add(a, _consts[136]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 25702016
	W = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = W - T
	X = 25702052
	Y = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = Y - 1
	goto v
}
func Fn20204(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, r, j, b, f, s, t, e, u, k, v, w, H, I, x, y int32
	var J, K, L, d, N, O, l, g, h, c, n, o, p, z, A, B int32
	var P, C, Q, R, D, S int32
	var T, U, V, W, X, Y, E, F, G, Z, q, aa, ab int64
	i = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if f <= i {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f != 1 {
		goto e
	}
	v = i
f:
	w = s + v*48
	X = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if X != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Y
a:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if E == 0 {
		goto g
	}
	F = 1
	G = base.I64_extend_i32_u(j)
	Z = base.I64_div_s(E-F, G)
	q = (Z + F) * G
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = q
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if H != 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if I == 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)+48))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K&512 == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = -2926318169871755815
i:
	if uint32(j) < uint32(r) {
		goto j
	}
	d = r
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if N != 4 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = 16
	h = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((l^base.I32_rotr(l, g))&h)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((n^base.I32_rotr(n, g))&h)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32((o^base.I32_rotr(o, g))&h)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32((p^base.I32_rotr(p, g))&h)>>(uint(c)%32)) ^ base.I32_rotr(p, c)
	z = d - 28
	if z != 0 {
		goto n
	}
o:
	A = 0 - d
p:
	B = A + d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(P) <= uint32(B) {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	D = m.T0[R].(func(*base.Module, int32, int32, int32, int64) int32)(m, C, b, d, aa)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ab + base.I64_extend_i32_u(d)
	if D == 0 {
		A = B
		goto p
	}
	return D
e:
	t = i
	e = s + 56
r:
	u = e - 48
	T = *(*int64)(unsafe.Add(a, uint32(u)))
	if T == 0 {
		goto s
	}
t:
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	if V == 0 {
		goto u
	}
v:
	k = t + 2
	if f&2147483646 != k {
		t = k
		e = e + 96
		goto r
	}
	if f&1 == 0 {
		goto a
	}
	v = k
	goto f
s:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(u))) = U
	goto t
u:
	W = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	goto v
g:
	q = 0
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto i
b:
	return 0
j:
	d = j
	goto k
l:
	Fn19883(m, 4, l0+52)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto m
n:
	base.MemoryFill(m, b+28, int32(0), z)
	goto o
q:
	return 0
}
func Fn20646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, d, s, H, I, J, K, t, j, L, e, N, O, c, P int32
	var g, k, Q, R, S, h, T, u, U, v, w, V, W, x, l, X int32
	var Y, Z, y, z, A, aa, ab, ac, ad, ae, af, B, ag, f, ah, ai int32
	var aj, n, ak, al, am, an, o, p, i, ao, C, D, ap, E, aq, ar int32
	var F, q int32
	var G int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 <= l2 {
		goto b
	}
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r <= 0 {
		goto b
	}
	d = b + 20
	s = r + 1
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if H&8 != 0 {
		goto f
	}
g:
	t = s - 1
	if 2 <= t {
		d = d + 16
		s = t
		goto e
	}
b:
	if l1 == 0 {
		goto h
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn20498(m, L, l1, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		f = j
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&8 == 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	g = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if P <= g {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = S + g*20
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+1)) = G
	T = 15
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(h)+9)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	u = g
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	v = U & -129
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if V != 0 {
		goto l
	}
	if l2 < 0 {
		goto m
	}
	l = l2
n:
	Fn20479(m, l0, e, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	y = l
	z = Y
	A = Z
o:
	aa = A | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aa)
	Fn19857(m, z, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+104))
	B = af + u*20
q:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ac
	return y
c:
	if b == 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n < ak {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = Fn20508(m, al, b, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = am
t:
	if o != 0 {
		i = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	return l2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	return ag
f:
	I = *(*int32)(unsafe.Add(a, uint32(d-12)))
	J = Fn20651(m, 0, I, l1, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto u
	}
	goto g
a:
	return 0
h:
	f = 0
	goto c
i:
	f = e
	goto c
j:
	k = 0
	Q = Fn20060(m, c, 15, k, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = Q
	goto k
l:
	y = l2
	z = w
	A = v
	goto o
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	l = x
	goto n
p:
	B = 25702520
	goto q
d:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	C = i + ao<<4
	D = C + 1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	E = 8
	aq = ap&65527 | int32(uint32(l2)>>28)&E
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aq)
	if l2 < 0 {
		goto v
	}
	q = l2
w:
	*(*int32)(unsafe.Add(a, uint32(C-E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = i
	return q
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	p = b + n<<4
	*(*int32)(unsafe.Add(a, uint32(p+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = f
	i = b
	goto d
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = Fn20442(m, ah, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = F
	q = F
	goto w
}
func Fn20697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, I, b, q, k, j, r, s, t, J, f, u, K, v, L, w int32
	var x, N, O, P, e, c, g, y, l, z, Q, R, S, T, U, A int32
	var B, V, n, o, W, X, C, Y, D, Z, h, aa, E, F, ab, ac int32
	var p, ad, G, ae, H, af, ag, ah, ai, aj, d, ak, al, am int32
	i = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 139 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = Fn20697(m, b, ai, b+44, b+40, b+36)
	a = m.M
	d = aj
a:
	if l2 != 0 {
		goto f
	}
g:
	m.G0 = b + 48
	return d
e:
	if q != 168 {
		d = i
		goto a
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	j = l0
	r = i
h:
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < t {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = L
	c = 0
	g = r
c:
	if c != 0 {
		goto k
	}
	y = e
l:
	if y != 0 {
		j = e
		r = g
		goto h
	}
	l = 0
	if c == l {
		d = l
		goto a
	}
	if g != 0 {
		goto m
	}
	if 0 <= k {
		B = k
		goto d
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if 0 <= A {
		B = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8889594
	h = 9059974
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 0 {
		d = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if F == 0 {
		d = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	p = ac + 12
n:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	G = p + 16
	if F != ad {
		p = G
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	d = h
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(f-36)))
	x = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	if N&4 == x {
		e = j
		c = w
		g = x
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = j
	c = w
	g = P
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = s + 52
	u = t
p:
	K = *(*int32)(unsafe.Add(a, uint32(f-28)))
	if K == J {
		goto o
	}
	v = u - 1
	if v != 0 {
		f = f + 48
		u = v
		goto p
	}
	goto j
k:
	y = 0
	goto l
m:
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if Q <= k {
		d = l
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(z+k<<4+8)))
	U = Fn20697(m, b, T, b+44, b+40, b+36)
	a = m.M
	d = U
	goto a
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = V + B*12
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if W&4 != 0 {
		goto q
	}
	C = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	D = int32(uint32(Y) >> 4)
	if D == C {
		h = C
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[139])))
	h = Z
	goto b
q:
	X = Fn27955(m, o)
	a = m.M
	h = X + o + 1
	goto b
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	goto g
}
func Fn20716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, b, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, f, g, c, d, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_, _, _, _, _, _ = w, y, O, Q, af, ah
	Fn20750(m, l1+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if e != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if g != 0 {
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(U) <= uint32(l1) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(V) <= uint32(l1) {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
a:
	return
g:
	b = e
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = i
	Fn20713(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(k) <= uint32(b) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(l) <= uint32(b) {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(o) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if f != 0 {
		b = f
		goto l
	}
	goto h
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if q != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if s != 0 {
		goto o
	}
p:
	A = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
n:
	Fn19856(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
o:
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 25702016
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = x - u
	y = 25702052
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = z - 1
	goto p
i:
	c = g
q:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(C) <= uint32(c) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(D) <= uint32(c) {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(F) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = d
	if d != 0 {
		c = d
		goto q
	}
	goto j
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if H != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, _consts[134]))
	if J != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[S].(func(*base.Module, int32))(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
s:
	Fn19856(m, l0, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
t:
	K = *(*int32)(unsafe.Add(a, _consts[136]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25702016
	P = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = P - L
	Q = 25702052
	R = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = R - 1
	goto u
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Z != 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, _consts[134]))
	if ab != 0 {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[aj].(func(*base.Module, int32))(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
v:
	Fn19856(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
w:
	ac = *(*int32)(unsafe.Add(a, _consts[136]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 25702016
	ag = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ag - ad
	ah = 25702052
	ai = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ai - 1
	goto x
}
func Fn20802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, y, z, A, o, B, C, D, e, j, E, F, G, f, H int32
	var I, J, K, p, L, N, O, P, d, g, Q, R, S, q, r, T int32
	var s, U, V, W, h, k, X, Y, Z, aa, t, ab, ac, ad, i, l int32
	var ae, af, ag, n, ah, ai, aj int32
	var u, v, w, x int64
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c&63)+uint32(_consts[140]))))
	switch y - 1 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if ah&144 != 0 {
		goto l
	}
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(aj)
	return
j:
	q = c & 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if uint32(r) <= 1 {
		goto m
	}
	if q != 0 {
		goto n
	}
	if c&16 != 0 {
		goto o
	}
	if c&1 != 0 {
		i = 0
		goto b
	}
	ac = Fn19987(m, b, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = ac
b:
	x = base.I64_extend_i32_s(i)
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ae&144 != 0 {
		goto p
	}
	ag = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(l))) = x
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+84)))
	if c&2 == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if J != 1 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = f
	g = K
c:
	v = base.I64_extend_i32_s(g) << (uint(base.I64_extend_i32_u(base.B2i32(1 < uint32(I)))) % 64)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if Q&144 != 0 {
		goto q
	}
	S = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	return
k:
	if c&2 == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if z != 1 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = A
d:
	u = base.I64_extend_i32_s(e)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if E&144 != 0 {
		goto r
	}
	G = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(j))) = u
	return
g:
	if c&16 != 0 {
		goto s
	}
	if c&1 != 0 {
		e = 0
		goto d
	}
	C = Fn19987(m, b, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto d
s:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 == 0 {
		e = o
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	e = B + o
	goto d
a:
	return
r:
	Fn19920(m, j, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
f:
	if c&16 != 0 {
		goto t
	}
	if c&1 != 0 {
		d = f
		g = 0
		goto c
	}
	N = Fn19987(m, b, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = P
	g = N
	goto c
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 == 0 {
		d = f
		g = p
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	d = f
	g = L + p
	goto c
q:
	Fn19920(m, d, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
m:
	if q == 0 {
		goto h
	}
	if r != 1 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = T
e:
	w = base.I64_extend_i32_s(h)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if X&144 != 0 {
		goto u
	}
	Z = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k))) = w
	return
h:
	if c&16 != 0 {
		goto v
	}
	if c&1 != 0 {
		h = 0
		goto e
	}
	V = Fn19987(m, b, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto e
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 == 0 {
		h = s
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	h = U + s
	goto e
u:
	Fn19920(m, k, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = aa
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 == 0 {
		i = t
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	i = ab + t
	goto b
p:
	Fn19920(m, l, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
l:
	Fn19922(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
}
func Fn20900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, I, J, K, L, N, n, O, o, p, P, q, r, Q, s int32
	var i, t, j, u, v, w, x, R, y, S, T, k, l, g, z, A int32
	var c, B, U, d, V, C, W, X, Y, Z, D, h, E, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, F, al int32
	var G, e, H int64
	f = m.G0
	a = f + -64
	m.G0 = a
	I = Fn20897(m, l0, l1, l2, f+-48)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+57)))
	if K != 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a)+56)))
	if N == 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+16))
	if 464269060800000 <= uint64(G) {
		goto e
	}
	H = base.I64_div_u_s(G+43200000, int64(86400000))
	p = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(H), float64(32044.75)), float64(36524.25)))
	P = base.I32_div_s(p+48, int32(-4))
	q = base.I32_wrap_i64(H) + p + P + 1498
	r = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(q), float64(-122.1)), float64(365.25)))
	Q = base.I32_div_u_s(r&32767*36525, int32(100))
	s = q - Q
	i = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(s), float64(30.6001)))
	if i < 14 {
		goto f
	}
	t = -13
g:
	j = t + i
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = j
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = s - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(i), float64(30.6001)))
	if 2 < j {
		goto h
	}
	u = -4715
i:
	v = j
	w = u + r
	x = f + -40
j:
	*(*int32)(unsafe.Add(b, uint32(x))) = w
	R = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+57)) = uint8(R)
	y = v
k:
	S = *(*int32)(unsafe.Add(b, uint32(a)+32))
	T = *(*int32)(unsafe.Add(b, uint32(a)+24))
	k = y
	l = S
	g = T
l:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+11)) = uint8(z)
	A = 45
	*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(b, uint32(a)+5)) = uint8(A)
	c = 10
	B = base.I32_div_s(l, c)
	U = base.I32_rem_s(B, c)
	d = 48
	V = U + d
	*(*uint8)(unsafe.Add(b, uint32(a)+9)) = uint8(V)
	C = base.I32_div_s(k, c)
	W = base.I32_rem_s(C, c)
	X = W + d
	*(*uint8)(unsafe.Add(b, uint32(a)+6)) = uint8(X)
	Y = l - B*c + d
	*(*uint8)(unsafe.Add(b, uint32(a)+10)) = uint8(Y)
	Z = k - C*c + d
	*(*uint8)(unsafe.Add(b, uint32(a)+7)) = uint8(Z)
	D = g >> 31
	h = g ^ D - D
	E = base.I32_div_u_s(h, c)
	aa = base.I32_rem_u_s(E, c)
	ab = aa | d
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(ab)
	ac = base.I32_div_u_s(h, int32(100))
	ad = base.I32_rem_u_s(ac, c)
	ae = ad | d
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(ae)
	af = base.I32_div_u_s(h, int32(1000))
	ag = base.I32_rem_u_s(af, c)
	ah = ag | d
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(ah)
	ai = h - E*c | d
	*(*uint8)(unsafe.Add(b, uint32(a)+4)) = uint8(ai)
	if g < z {
		goto m
	}
	F = 1
	Fn19995(m, l0, a|F, 10, F, -1)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = a - -64
	return
a:
	return
c:
	L = *(*int32)(unsafe.Add(b, uint32(a)+28))
	y = L
	goto k
d:
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 4294969296
	n = 1
	v = n
	w = n
	x = f + -32
	goto j
e:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	O = 2
	*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(O)
	o = 0
	k = o
	l = 0
	g = o
	goto l
f:
	t = -1
	goto g
h:
	u = -4716
	goto i
m:
	aj = 45
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(aj)
	Fn19995(m, l0, a, 11, 1, -1)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, G, b, c, H, I, J, K, L, N, s, O, t, P, Q, u int32
	var e, R, S, v, T, f, w, x, g, y, h, i, U, k, V, z int32
	var W, A, X, l, B, C, n, o, D, Y, E, F, j, p, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, q int32
	var r int64
	_, _, _, _ = ad, af, an, ap
	d = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	if l1 == d {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = Fn21065(m, b, 2, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		j = s
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = 7
	P = Fn19861(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		j = t
		goto b
	}
	u = H + I
	e = Fn19865(m, O, base.I64_extend_i32_u(u<<2))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		j = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = S << 2
	if v != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f <= 0 {
		goto d
	}
	w = f & 3
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 4 <= uint32(f) {
		goto h
	}
	B = d
i:
	C = B << 2
	n = C + e
	o = x + C
	D = w
j:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	E = 4
	F = D - 1
	if F != 0 {
		n = n + E
		o = o + E
		D = F
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	j = 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p != 0 {
		goto k
	}
l:
	aj = *(*int32)(unsafe.Add(a, _consts[134]))
	if aj != 0 {
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[ar].(func(*base.Module, int32))(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = j
e:
	m.G0 = b + 32
	return q
c:
	if l1 == 0 {
		q = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = d
	goto e
a:
	return 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, e+T<<2, e, v)
	goto g
h:
	g = 0
	y = d
o:
	h = g + e
	i = g + x
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	k = 4
	V = *(*int32)(unsafe.Add(a, uint32(i+k)))
	*(*int32)(unsafe.Add(a, uint32(h+k))) = V
	z = 8
	W = *(*int32)(unsafe.Add(a, uint32(i+z)))
	*(*int32)(unsafe.Add(a, uint32(h+z))) = W
	A = 12
	X = *(*int32)(unsafe.Add(a, uint32(i+A)))
	*(*int32)(unsafe.Add(a, uint32(h+A))) = X
	l = y + k
	if f&2147483644 != l {
		g = g + 16
		y = l
		goto o
	}
	if w == 0 {
		goto d
	}
	B = l
	goto i
k:
	Z = *(*int32)(unsafe.Add(a, _consts[134]))
	if Z != 0 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[ah].(func(*base.Module, int32))(m, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
p:
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ag - 1
	goto q
m:
	ak = *(*int32)(unsafe.Add(a, _consts[136]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25702016
	ao = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ao - al
	ap = 25702052
	aq = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aq - 1
	goto n
}
func Fn20996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, j, H, I, J, v, K, w, c, ao, ap, k, aq, ar, f, as int32
	var L, d, N, O, P, Q, x, R, S, T, U, V, l, W, b, at int32
	var X, y, Y, au, Z, av, aw, n, o, ax, ay, aa, az, p, ab, ac int32
	var ad, g, aA, ae, aB, z, aC, A, B, q, af, ag, aD, ah, C, aE int32
	var r, ai, D, e, E, F, aj, G, ak, al, s, aF, aG, h, aH, am int32
	var i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, t, an int32
	_, _ = aM, aO
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if l0 == u {
		goto p
	}
	j = l0 - 2
	H = l0 - 1
q:
	I = 1
	J = H + I
	v = j + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if K == 32 {
		j = v
		H = J
		goto q
	}
	w = K
	c = 0
r:
	if 0 <= base.I32_extend8_s(w) {
		goto s
	}
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+v+2))))
	w = ap
	c = c + 1
	goto r
p:
	return 1
u:
	if c == 0 {
		goto v
	}
	k = c + 1
	aq = Fn19861(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto w
	}
x:
	L = 0
	if k <= L {
		d = L
		goto c
	}
	return 7
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w&255)+uint32(_consts[141]))))
	if ao == 0 {
		goto u
	}
	goto t
v:
	return 1
c:
	N = c + v
	O = c + J
y:
	P = 1
	Q = O + P
	x = N + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if R == 32 {
		N = x
		O = Q
		goto y
	}
	if R == 40 {
		goto z
	}
	i = 1
d:
	if d == 0 {
		an = i
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[134]))
	if aI != 0 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[aQ].(func(*base.Module, int32))(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	return i
C:
	if k != 0 {
		goto D
	}
E:
	if c == 0 {
		d = f
		goto c
	}
	base.MemoryCopy(m, f, j+2, c)
	d = f
	goto c
a:
	return 0
w:
	f = Fn19863(m, base.I64_extend_i32_s(k))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if f != 0 {
		goto C
	}
	goto x
D:
	base.MemoryFill(m, f, int32(0), k)
	goto E
h:
	return an
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	an = 0
	goto h
F:
	t = 0
	goto b
z:
	S = x
	T = Q
G:
	U = 1
	V = T + U
	l = S + U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 32 {
		S = l
		T = V
		goto G
	}
	if W == 41 {
		goto F
	}
	b = l
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at == 32 {
		b = b + 1
		goto i
	}
	X = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch y - 39 {
	case 0:
		goto H
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		A = b
		goto j
	case 4, 6:
		goto I
	case 39:
		goto k
	case 49:
		goto l
	default:
	}
	switch y - 110 {
	case 0:
		goto k
	default:
		A = b
	case 10:
		goto l
	}
j:
	B = A
J:
	q = B + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 245 < uint32((af-58)&255) {
		B = q
		goto J
	}
	ag = q - 1
	if af&255 != 46 {
		r = ag
		goto m
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((aD-58)&255) < 246 {
		r = ag
		goto m
	}
	ah = q
K:
	C = ah + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 245 < uint32((aE-58)&255) {
		ah = C
		goto K
	}
	r = C
m:
	if b != r {
		goto L
	}
	ai = 0
M:
	D = ai
n:
	e = D
e:
	if e == 0 {
		i = X
		goto d
	}
	E = e
	F = e + (0 - V)
N:
	aj = 1
	G = F + aj
	ak = E + aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if al == 32 {
		E = ak
		F = G
		goto N
	}
	switch al - 41 {
	case 0:
	default:
		i = X
		goto d
	case 3:
		b = ak
		goto i
	}
	s = F + 2
	aF = Fn19861(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto O
	}
P:
	am = 0
	if am < s {
		i = 7
		goto d
	}
	t = am
	goto b
I:
	A = b + 1
	goto j
f:
	e = 0
	goto e
H:
	g = b + 1
Q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aA != 39 {
		goto R
	}
	ae = g + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aB != 39 {
		D = ae
		goto n
	}
	z = ae
S:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if aC != 0 {
		g = z + 1
		goto Q
	}
	goto f
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if az != 39 {
		goto f
	}
	p = 0
T:
	ab = b + p
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+2))))
	if uint32((ac-48)&255) < 10 {
		goto o
	}
	switch ac&255 - 39 {
	case 0:
		goto U
	default:
		goto f
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto o
	}
k:
	Y = b + 4
	if y&223 != 78 {
		goto V
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if au&223 != 85 {
		goto W
	}
	Z = 108
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if av&223 != 76 {
		goto X
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aw&223 == 76 {
		D = Y
		goto n
	}
	n = b + 3
	o = Z
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[142]))))
	if o == ay {
		goto Y
	}
	aa = 0
Z:
	e = aa
	goto e
V:
	n = b
	o = 110
	goto g
W:
	n = b + 1
	o = 117
	goto g
X:
	n = b + 2
	o = Z
	goto g
Y:
	aa = Y
	goto Z
U:
	if (p+2)&1 != 0 {
		goto aa
	}
	ad = ab + 3
ab:
	e = ad
	goto e
o:
	p = p + 1
	goto T
aa:
	ad = 0
	goto ab
R:
	z = g
	goto S
L:
	ai = r
	goto M
ac:
	if s != 0 {
		goto ad
	}
ae:
	if G == 0 {
		t = h
		goto b
	}
	base.MemoryCopy(m, h, l, G)
	t = h
	goto b
O:
	h = Fn19863(m, base.I64_extend_i32_s(s))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if h != 0 {
		goto ac
	}
	goto P
ad:
	base.MemoryFill(m, h, int32(0), s)
	goto ae
A:
	aJ = *(*int32)(unsafe.Add(a, _consts[136]))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 25702016
	aN = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aN - aK
	aO = 25702052
	aP = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aP - 1
	goto B
}
func Fn21196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, Y, s, t, e, i, Z, u, v, w, o, f, p, x, y, z int32
	var A, B, j, aa, C, D, g, E, F, h, G, ab, H, I, k, l int32
	var ac, J, K, L, N, d, n, O, P, Q, R, S, T, U, q, V int32
	var ad, W, r, X, a int32
	c = 0
	if l1 <= c {
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	s = Y - 97
	if int32(1)<<(uint(s)%32)&1065233 != 0 {
		goto i
	}
	t = 0
j:
	if t != 0 {
		o = c
		goto b
	}
	e = 1
	if l1 == e {
		f = e
		p = e
		goto d
	}
	i = e
k:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+i))))
	u = Z - 97
	if int32(1)<<(uint(u)%32)&17842449 != 0 {
		goto l
	}
	v = 0
m:
	if v != 0 {
		o = i
		goto b
	}
	w = i + 1
	if l1 != w {
		i = w
		goto k
	}
	f = l1
	p = e
d:
	x = f + 1
	if l1 <= x {
		a = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0+x))))
	z = y - 97
	if int32(1)<<(uint(z)%32)&1065233 != 0 {
		goto n
	}
	A = 0
o:
	if A == 0 {
		goto p
	}
q:
	B = f + 2
	if B == l1 {
		a = c
		goto a
	}
	j = B
r:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0+j))))
	C = aa - 97
	if 20 < uint32(C) {
		goto e
	}
	if int32(1)<<(uint(C)%32)&1065233 == 0 {
		goto e
	}
	D = j + 1
	if l1 != D {
		j = D
		goto r
	}
	a = c
a:
	return a
b:
	f = o
	p = 0
	goto d
h:
	o = c
	goto b
i:
	t = base.B2i32(uint32(s) <= 20)
	goto j
l:
	v = base.B2i32(uint32(u) <= 24)
	goto m
f:
	E = g + 2
	F = l0 + E
	h = l1 - E
	if h <= 0 {
		goto s
	}
	G = 0
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	H = ab - 97
	if int32(1)<<(uint(H)%32)&17842449 != 0 {
		goto t
	}
	I = G
u:
	if I == 0 {
		goto v
	}
	N = G
w:
	d = N
	n = 0
c:
	O = d + 1
	if h <= O {
		a = 1
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(F+O))))
	Q = P - 97
	if int32(1)<<(uint(Q)%32)&1065233 != 0 {
		goto x
	}
	R = 0
y:
	if R == 0 {
		goto z
	}
g:
	if d+2 == h {
		a = 1
		goto a
	}
	T = d + g + 4
	U = T - l1
	q = l0 + T
A:
	V = 0
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	W = ad - 97
	if 20 < uint32(W) {
		a = V
		goto a
	}
	if int32(1)<<(uint(W)%32)&1065233 == 0 {
		a = V
		goto a
	}
	r = 1
	X = U + r
	if X != 0 {
		U = X
		q = q + r
		goto A
	}
	a = r
	goto a
n:
	A = base.B2i32(uint32(z) <= 20)
	goto o
p:
	if p^1|base.B2i32(y != 121) != 0 {
		g = f
		goto f
	}
	goto q
B:
	g = j - 1
	goto f
e:
	goto B
s:
	d = 0
	n = 1
	goto c
t:
	I = base.B2i32(uint32(H) <= 24)
	goto u
v:
	k = 1
	if h == k {
		d = k
		n = k
		goto c
	}
	l = 3
C:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l+(l0+g)))))
	J = ac - 97
	if int32(1)<<(uint(J)%32)&17842449 != 0 {
		goto D
	}
	K = 0
E:
	if K != 0 {
		goto F
	}
	L = l + 1
	if l1-g != L {
		l = L
		goto C
	}
	d = h
	n = k
	goto c
F:
	N = l - 2
	goto w
D:
	K = base.B2i32(uint32(J) <= 24)
	goto E
x:
	R = base.B2i32(uint32(Q) <= 20)
	goto y
z:
	S = 0
	if base.B2i32(n == S)|base.B2i32(P != 121) != 0 {
		a = S
		goto a
	}
	goto g
	goto g
}
func Fn21730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, w, g, c, ab, ac, x, ad, ae, af, ag, n, y, j, o int32
	var z, ah, ai, aj, ak, al, am, A, an, ao, ap, h, aq, d, ar, k int32
	var B, C, D, E, F, G, H, p, I, J, K, L, i, as, at, au int32
	var av, aw, N, ax, O, ay, P, Q, az, R, aA, S, T, aB, q, U int32
	var aC, e, aD, aE, aF, V, aG, aH, aI, aJ, aK, aL, f int32
	var W, X, aM, aN, r, s, t, u, Y, l, Z, v int64
	aa = m.G0
	b = aa - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(w)+216))
	c = Fn21941(m, w, 8673079)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ac&8 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[143]))
	if af <= 0 {
		goto c
	}
i:
	Fn21459(m, l0, 8450293, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if c == n {
		goto j
	}
	y = c + 48
	j = 0
k:
	W = *(*int64)(unsafe.Add(a, uint32(l0)+944))
	if W == 0 {
		goto l
	}
	X = W
m:
	o = l0 + 1056
	Fn22133(m, o)
	a = m.M
	z = c + 16
	aM = *(*int64)(unsafe.Add(a, uint32(o)))
	aN = *(*int64)(unsafe.Add(a, uint32(z)))
	r = aM - aN
	if 9223372036854774 < r {
		goto n
	}
	if r < -9223372036854774 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aj = base.I32_div_s(ah-ai, int32(1000))
	s = base.I64_extend_i32_s(aj) + r*1000
f:
	t = X - s
	ak = Fn21693(m, l0)
	a = m.M
	u = Fn21381(m, l0, ak)
	a = m.M
	if t < u {
		goto p
	}
	Y = u
q:
	if u == 0 {
		goto r
	}
	l = Y
s:
	if l <= 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if j < 2 {
		goto u
	}
	A = 0
v:
	if A != 0 {
		goto d
	}
	an = Fn21322(m, l0, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap != 0 {
		goto w
	}
	h = -1
x:
	Z = 1000
	if uint64(Z) <= uint64(l) {
		goto y
	}
	v = l
z:
	aq = m.G0
	d = aq - 32
	m.G0 = d
	if g&h == -1 {
		goto A
	}
	if g == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	k = 1
C:
	if h != -1 {
		goto D
	}
	C = k
E:
	D = Fn21789(m, d, C, v)
	a = m.M
	if D <= 0 {
		i = D
		goto e
	}
	if g == -1 {
		goto F
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	G = base.B2i32(F&12289 != 0)
	if F&16896 != 0 {
		goto G
	}
	H = G
H:
	p = H
	I = 1
I:
	if h == -1 {
		i = p
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+I<<3)+6)))
	K = p | J&2
	if J&29184 != 0 {
		goto J
	}
	L = K
K:
	i = L
e:
	m.G0 = d + 32
	if i < 0 {
		goto L
	}
	if i != 0 {
		goto d
	}
	au = Fn21695(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = au
	U = j
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC|q == 0 {
		j = U
		goto k
	}
	e = q
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	aE = aD & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aF&8 == 0 {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if V != 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, _consts[143]))
	if aI <= 0 {
		f = e
		goto b
	}
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21459(m, l0, 8951022, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 32
	return f
a:
	return 0
h:
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ad <= 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < ae {
		goto i
	}
	goto c
j:
	f = 2
	goto b
l:
	X = 60000
	goto m
n:
	s = 9223372036854775807
	goto f
o:
	s = int64(-9223372036854775807 - 1)
	goto f
p:
	Y = t
	goto q
r:
	l = t
	goto s
t:
	Fn21447(m, l0, 8437551, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 28
	goto b
d:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto P
	}
Q:
	O = Fn21755(m, l0, c, c, l2, b+28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if O != 0 {
		e = O
		goto g
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if az != 0 {
		goto S
	}
	R = 0
T:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = R
	T = aA
U:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + aB
	q = P
	U = S
	goto M
u:
	A = am
	goto v
w:
	h = g
	goto x
y:
	v = Z
	goto z
A:
	ar = Fn22137(m, v)
	a = m.M
	i = ar
	goto e
B:
	k = 0
	goto C
D:
	B = d + k<<3
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	C = k + 1
	goto E
F:
	E = 0
	p = E
	I = E
	goto I
G:
	H = G | 4
	goto H
J:
	L = K | 4
	goto K
L:
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	Fn21447(m, l0, 8960448, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = 56
	goto b
P:
	N = Fn21720(m, l0, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if N != 0 {
		e = N
		goto g
	}
	goto Q
R:
	S = P
	T = Q
	goto U
S:
	R = j + 1
	goto T
N:
	aG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aG <= 0 {
		f = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < aH {
		goto O
	}
	f = e
	goto b
}
func Fn21832(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var l, e, n, b, o, p, q, g, f, r, s, t, u, v, w, h int32
	var x, y, z, A, B, i, C, D, E, j, c, F, k, G, H, I int32
	var J, d int32
	var K, L int64
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	b = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 1, 48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[D].(func(*base.Module, int32))(m, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 27
	if l0 == 0 {
		d = j
		goto b
	}
	c = j
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if F&8 == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	if I <= 0 {
		d = c
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e))) = l1
	Fn21456(m, l0, 8959217, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = c
b:
	m.G0 = e + 16
	return d
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 23805712
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l1
	K = *(*int64)(unsafe.Add(a, uint32(l0)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	q = p & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(q)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	L = m.T0[y].(func(*base.Module, int32, int32) int64)(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if A&64 == 0 {
		goto j
	}
k:
	i = Fn21833(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto c
	}
d:
	c = 0
	goto c
h:
	f = g
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = r
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h != 0 {
		f = h
		goto l
	}
	goto i
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if B&32 == 0 {
		goto d
	}
	goto k
f:
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G <= 0 {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[146]))
	if 0 < H {
		goto g
	}
	d = c
	goto b
}
func Fn21833(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, c, j, i, k, l, u, n, d, o, v, e int32
	var f, w, g, h, x, y, z, A, B int32
	var p, C int64
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	b = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 1, 52)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 23805908
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	c = b + 16
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16384
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	i = l0 + 208
	k = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if k != 0 {
		d = k
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	l = Fn21832(m, l0, C)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n != 0 {
		d = n
		goto c
	}
	g = 0
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	return 0
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[s].(func(*base.Module, int32))(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 27
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[y].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return l
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(o) <= uint32(v) {
		g = d
		h = i
		goto b
	}
	e = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		goto h
	}
	g = 0
	h = e + 4
	goto b
d:
	g = f
	h = e + 4
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(w) < uint32(o) {
		e = f
		goto g
	}
	goto d
	goto d
}
func Fn22053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, x, d, b, y, z, A, g, B, C, D, E, F, n, G, H int32
	var I, i, J, K, o, L, N, O, P, p, q, r, s, t, u, Q int32
	var R, S, T, j, U, V, W, X, Y, k, Z, h, aa, v, ab, ac int32
	var ad, c, ae, w, af, ag, ah, ai, aj, e, ak, f int32
	var al, am int64
	l = 0
	x = m.G0
	d = x - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y&1 == l {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 1 {
		goto g
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	f = l
b:
	m.G0 = d + 32
	return f
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto j
	}
k:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	f = 2
	goto b
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if D&1 == 0 {
		goto m
	}
	i = b
n:
	J = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l1
	if l1 == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if K&8 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if o != 0 {
		goto o
	}
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O <= 0 {
		goto c
	}
	Fn21452(m, l1, l0, 9251712, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if q&2 == p {
		goto q
	}
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+44))
	j = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if V != 1 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	X = W | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 3 {
		goto s
	}
t:
	Z = *(*int32)(unsafe.Add(a, _consts[147]))
	if l1 == 0 {
		goto d
	}
	if base.B2i32(Z != 0) == 0 {
		goto d
	}
	h = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aa&8 == h {
		c = h
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto u
	}
v:
	ac = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	Fn21450(m, l1, 9262505, d+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = h
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ae&8 == 0 {
		e = c
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if w != 0 {
		goto w
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah <= 0 {
		e = c
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn21452(m, l1, l0, 8950925, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = J
	f = e
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		goto l
	}
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	n = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if H != 1 {
		f = 0
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = I
	goto n
a:
	return 0
o:
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if L <= 0 {
		goto c
	}
	goto p
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+597)))
	if 7 < uint32(r) {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+592))
	t = 65536
	if s|t == t {
		goto i
	}
	if uint32(r) <= uint32(int32(uint32(s)>>16)) {
		goto i
	}
	u = 9072191
y:
	Fn21447(m, l1, u, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 35
	goto e
i:
	R = q | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(R)
	goto r
x:
	u = 9072132
	goto y
d:
	if l1 == 0 {
		e = j
		goto f
	}
	c = j
	goto e
s:
	k = l1 + 1056
	Fn22133(m, k)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab <= 0 {
		c = h
		goto e
	}
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if af <= 0 {
		e = c
		goto f
	}
	goto h
	goto h
}
func Fn22356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, N, f, o, O, P, b, d, p, q, r, s, t, u, g, h int32
	var i, j, v, w, x, y, z, A, B, c, k, e, C, D, l, E int32
	var F, G, Q, H, n, R, I, S, T, U, J, K, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(int64(f) + int64(o<<(uint(O+(P^o))%32)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
		goto b
	}
	p = d & 3
	if p != 0 {
		goto e
	}
	x = l2
	y = f
	z = l4
	A = d
f:
	if uint32(l5-2) < 3 {
		goto b
	}
	B = y
	c = z + 16
	k = 0
g:
	e = x + k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = C - B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = D - C
	l = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*int32)(unsafe.Add(a, uint32(c-l))) = E - D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+l))))
	*(*int32)(unsafe.Add(a, uint32(c))) = F - E
	G = k + l
	if A != G {
		B = F
		c = c + 16
		k = G
		goto g
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if Q == 0 {
		goto c
	}
	H = b + l1<<2
	n = H + 52
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	I = R - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	U = base.I32_div_u_s(S, T)
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	*(*int32)(unsafe.Add(a, uint32(H+12))) = 15010
a:
	ae = m.G0
	m.G0 = ae + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = l2
	r = f
	s = l4
	t = p
	u = d
h:
	g = s + 4
	h = 1
	i = q + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(g))) = j - r
	v = u - h
	w = t - h
	if w != 0 {
		q = i
		r = j
		s = g
		t = w
		u = v
		goto h
	}
	x = i
	y = j
	z = g
	A = v
	goto f
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	switch J - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto p
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15017
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15016
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15015
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15014
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15013
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15012
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15011
	goto a
p:
	return
}
func Fn22426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, am, t, b, d, e, u, an, v, w, c, ao, ap, aq, ar, as int32
	var x, y, z, f, g, h, A, B, C, i, D, j, at, au, E, F int32
	var G, H, I, av, k, J, K, aw, ax, L, ay, az, aA, N, l, O int32
	var P, n, o, Q, R, S, p, T, q, U, r, aB, aC, V, W, X int32
	var aD, s, Y, aE, Z, aF, aa, ab, ac, ad, aG, aH, aI, aJ, aK, ae int32
	var aL, af, ag, ah, ai, aj, aM, ak int32
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(al) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	t = am * 3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	d = b + 16
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) < uint32(l3) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l <= N {
		aa = N
		ab = l
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < O {
		goto g
	}
	Z = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	ad = aF
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, d, aG, l4, ad)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aK + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = ae + aL
	if af < t {
		goto j
	}
	ag = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t <= ah {
		goto l
	}
	aj = ah
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + ae
	aM = *(*int32)(unsafe.Add(a, uint32(l5)))
	ak = aM
n:
	if uint32(ak) < uint32(l6) {
		goto e
	}
b:
	return
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aa != ab {
		ak = ac
		goto n
	}
	ad = ac
	goto i
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = an - u
	w = l3 - e
	if uint32(v) < uint32(w) {
		goto o
	}
	c = w
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+e<<2, d, u, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ar != as {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if y <= 0 {
		goto a
	}
	z = x
	f = y
	g = 0
q:
	if 0 < f {
		goto r
	}
	k = z
	J = f
s:
	K = g + 1
	if K < k {
		z = k
		f = J
		g = K
		goto q
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw + c
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = ax + c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay - c
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aa = L
	ab = az
	goto c
o:
	c = v
	goto p
d:
	return
r:
	h = -1
	A = 0
t:
	B = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = B + 0
	D = 1
	j = B + h<<2
u:
	if C != 0 {
		goto v
	}
w:
	E = 4
	F = D - 1
	if F != 0 {
		i = i + E
		D = F
		j = j + E
		goto u
	}
	G = 1
	H = A + G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if H < I {
		h = h - G
		A = H
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = av
	J = I
	goto s
v:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, at, au, C)
	goto w
g:
	P = O
	n = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o < Q {
		goto y
	}
	s = P
z:
	Y = n + 1
	if Y < s {
		P = s
		n = Y
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = aE
	goto h
y:
	R = *(*int32)(unsafe.Add(a, uint32(d+n<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = o
A:
	T = 2
	q = R + (o-1)<<(uint(T)%32)
	U = 1
	r = R + p<<(uint(T)%32)
B:
	if S != 0 {
		goto C
	}
D:
	V = 4
	W = U - 1
	if W != 0 {
		q = q + V
		U = W
		r = r + V
		goto B
	}
	X = p + 1
	if Q != X {
		p = X
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	s = aD
	goto z
C:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, aB, aC, S)
	goto D
j:
	ag = af
	goto k
l:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = ai
	goto m
}
func Fn22428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var an, ao, t, b, d, e, u, ap, v, w, c, aq, ar, as, at, au int32
	var x, y, z, f, g, h, A, B, av, C, D, E, i, j, aw, ax int32
	var F, G, H, I, J, ay, k, K, L, az, aA, N, aB, aC, aD, O int32
	var l, P, Q, n, o, R, S, aE, p, T, U, V, W, q, r, aF int32
	var aG, X, Y, Z, aH, s, aa, aI, ab, aJ, ac, ad, ae, af, aK, aL int32
	var aM, aN, aO, ag, aP, ah, ai, aj, ak, al, aQ, am int32
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(an) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	t = ao * 3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	d = b + 16
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) < uint32(l3) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l <= O {
		ac = O
		ad = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < P {
		goto g
	}
	ab = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	af = aJ
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m.T0[aM].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, d, aK, l4, af)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aO + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = ag + aP
	if ah < t {
		goto j
	}
	ai = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t <= aj {
		goto l
	}
	al = aj
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al + ag
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	am = aQ
n:
	if uint32(am) < uint32(l6) {
		goto e
	}
b:
	return
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ac != ad {
		am = ae
		goto n
	}
	af = ae
	goto i
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = ap - u
	w = l3 - e
	if uint32(v) < uint32(w) {
		goto o
	}
	c = w
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+e<<2, d, u, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if at != au {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if y <= 0 {
		goto a
	}
	z = x
	f = y
	g = 0
q:
	if 0 < f {
		goto r
	}
	k = z
	K = f
s:
	L = g + 1
	if L < k {
		z = k
		f = K
		g = L
		goto q
	}
a:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = aA + c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB - c
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = N
	ad = aC
	goto c
o:
	c = v
	goto p
d:
	return
r:
	h = -1
	A = 0
t:
	B = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = 1
	D = av << (uint(C) % 32)
	E = C
	i = B + h<<2
	j = B + 0
u:
	if D != 0 {
		goto v
	}
w:
	F = 4
	G = E - 1
	if G != 0 {
		E = G
		i = i + F
		j = j + F
		goto u
	}
	H = 1
	I = A + H
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if I < J {
		h = h - H
		A = I
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = ay
	K = J
	goto s
v:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, aw, ax, D)
	goto w
g:
	Q = P
	n = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o < R {
		goto y
	}
	s = Q
z:
	aa = n + 1
	if aa < s {
		Q = s
		n = aa
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab = aI
	goto h
y:
	S = *(*int32)(unsafe.Add(a, uint32(d+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = o
A:
	T = 1
	U = aE << (uint(T) % 32)
	V = 2
	W = T
	q = S + p<<(uint(V)%32)
	r = S + (o-1)<<(uint(V)%32)
B:
	if U != 0 {
		goto C
	}
D:
	X = 4
	Y = W - 1
	if Y != 0 {
		W = Y
		q = q + X
		r = r + X
		goto B
	}
	Z = p + 1
	if R != Z {
		p = Z
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	s = aH
	goto z
C:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, aF, aG, U)
	goto D
j:
	ai = ah
	goto k
l:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = ak
	goto m
}
func Fn22430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var an, ao, t, b, d, e, u, ap, v, w, c, aq, ar, as, at, au int32
	var x, y, z, f, g, h, A, B, av, C, D, E, i, j, aw, ax int32
	var F, G, H, I, J, ay, k, K, L, az, aA, N, aB, aC, aD, O int32
	var l, P, Q, n, o, R, S, aE, p, T, U, V, W, q, r, aF int32
	var aG, X, Y, Z, aH, s, aa, aI, ab, aJ, ac, ad, ae, af, aK, aL int32
	var aM, aN, aO, ag, aP, ah, ai, aj, ak, al, aQ, am int32
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(an) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	t = ao * 3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	d = b + 16
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) < uint32(l3) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l <= O {
		ac = O
		ad = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < P {
		goto g
	}
	ab = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	af = aJ
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m.T0[aM].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, d, aK, l4, af)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aO + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = ag + aP
	if ah < t {
		goto j
	}
	ai = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t <= aj {
		goto l
	}
	al = aj
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al + ag
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	am = aQ
n:
	if uint32(am) < uint32(l6) {
		goto e
	}
b:
	return
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ac != ad {
		am = ae
		goto n
	}
	af = ae
	goto i
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = ap - u
	w = l3 - e
	if uint32(v) < uint32(w) {
		goto o
	}
	c = w
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+e<<2, d, u, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if at != au {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if y <= 0 {
		goto a
	}
	z = x
	f = y
	g = 0
q:
	if 0 < f {
		goto r
	}
	k = z
	K = f
s:
	L = g + 1
	if L < k {
		z = k
		f = K
		g = L
		goto q
	}
a:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = aA + c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB - c
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = N
	ad = aC
	goto c
o:
	c = v
	goto p
d:
	return
r:
	h = -1
	A = 0
t:
	B = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = 1
	D = av << (uint(C) % 32)
	E = C
	i = B + h<<2
	j = B + 0
u:
	if D != 0 {
		goto v
	}
w:
	F = 4
	G = E - 1
	if G != 0 {
		E = G
		i = i + F
		j = j + F
		goto u
	}
	H = 1
	I = A + H
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if I < J {
		h = h - H
		A = I
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = ay
	K = J
	goto s
v:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, aw, ax, D)
	goto w
g:
	Q = P
	n = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o < R {
		goto y
	}
	s = Q
z:
	aa = n + 1
	if aa < s {
		Q = s
		n = aa
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab = aI
	goto h
y:
	S = *(*int32)(unsafe.Add(a, uint32(d+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = o
A:
	T = 1
	U = aE << (uint(T) % 32)
	V = 2
	W = T
	q = S + p<<(uint(V)%32)
	r = S + (o-1)<<(uint(V)%32)
B:
	if U != 0 {
		goto C
	}
D:
	X = 4
	Y = W - 1
	if Y != 0 {
		W = Y
		q = q + X
		r = r + X
		goto B
	}
	Z = p + 1
	if R != Z {
		p = Z
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	s = aH
	goto z
C:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, aF, aG, U)
	goto D
j:
	ai = ah
	goto k
l:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = ak
	goto m
}
func Fn22618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, n, aj, v, ak, w, al, x, am, y, z, c, g, A, B, C int32
	var D, E, F, d, h, i, o, p, G, H, I, an, e, J, ao, b int32
	var K, ap, q, aq, ar, L, as, at, j, N, k, O, au, av, P, aw int32
	var ax, r, ay, l, Q, R, az, S, aA, T, aB, aC, U, V, W, X int32
	var Y, Z, s, aa, ab, ac, ad, aD, f, t, aE, ae, af, aF, aG, ag int32
	var aH, aI, ah, ai, aJ, aK, aL, aM, aN int32
	u = 2
	n = l2 << (uint(u) % 32)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n+aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(al+n)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	y = *(*int32)(unsafe.Add(a, uint32(am&3<<(uint(u)%32))+uint32(_consts[149])))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	A = *(*int32)(unsafe.Add(a, uint32(g)+52))
	B = *(*int32)(unsafe.Add(a, uint32(g)+48))
	C = *(*int32)(unsafe.Add(a, uint32(g)+44))
	D = *(*int32)(unsafe.Add(a, uint32(g)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = int32(uint32(E) >> 1)
	if F != 0 {
		d = y
		h = x
		i = z
		o = v
		p = w
		G = F
		for {
			H = 510
			I = int32(uint32(d)>>7) & H
			an = int32(*(*int16)(unsafe.Add(a, uint32(p))))
			e = 2
			J = an << (uint(e) % 32)
			ao = *(*int32)(unsafe.Add(a, uint32(C+J)))
			b = 1
			K = c + ao<<(uint(b)%32)
			ap = int32(*(*int16)(unsafe.Add(a, uint32(h+e))))
			q = ap << (uint(b) % 32)
			aq = int32(*(*int16)(unsafe.Add(a, uint32(I+(K+q)))))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(o))))
			L = ar << (uint(e) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(B+L)))
			at = *(*int32)(unsafe.Add(a, uint32(J+A)))
			j = 16
			N = c + (as+at)>>(uint(j)%32)<<(uint(b)%32)
			k = 8
			O = 254
			au = int32(*(*uint16)(unsafe.Add(a, uint32(N+q+int32(uint32(d)>>(uint(k)%32))&O))))
			av = *(*int32)(unsafe.Add(a, uint32(L+D)))
			P = c + av<<(uint(b)%32)
			aw = int32(*(*uint16)(unsafe.Add(a, uint32(P+q+I))))
			ax = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			r = ax << (uint(b) % 32)
			ay = int32(*(*uint16)(unsafe.Add(a, uint32(N+r+d&O))))
			l = 3
			Q = 2016
			R = d << (uint(b) % 32) & H
			az = int32(*(*uint16)(unsafe.Add(a, uint32(R+(r+P)))))
			S = 63488
			aA = int32(*(*int16)(unsafe.Add(a, uint32(r+K+R))))
			T = int32(uint32(aA) >> (uint(l) % 32))
			aB = ay<<(uint(l)%32)&Q | az<<(uint(k)%32)&S | T
			*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aB)
			aC = int32(uint32((au<<(uint(l)%32)&Q|aw<<(uint(k)%32)&S|int32(uint32(aq)>>(uint(l)%32)))<<(uint(j)%32)|T) >> (uint(j) % 32))
			*(*uint16)(unsafe.Add(a, uint32(i+e))) = uint16(aC)
			U = h + 4
			V = i + k
			W = base.I32_rotl(d, j)
			X = o + e
			Y = p + e
			Z = G - b
			if Z != 0 {
				d = W
				h = U
				i = V
				o = X
				p = Y
				G = Z
				continue
			}
			break
			break
		}
		s = W
		aa = U
		ab = V
		ac = X
		ad = Y
	} else {
		s = y
		aa = x
		ab = z
		ac = v
		ad = w
	}
	if E&1 != 0 {
		aD = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
		f = 1
		t = aD << (uint(f) % 32)
		aE = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
		ae = 2
		af = aE << (uint(ae) % 32)
		aF = *(*int32)(unsafe.Add(a, uint32(B+af)))
		aG = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
		ag = aG << (uint(ae) % 32)
		aH = *(*int32)(unsafe.Add(a, uint32(A+ag)))
		aI = int32(*(*uint16)(unsafe.Add(a, uint32(t+(c+(aF+aH)>>16<<(uint(f)%32))+s&254))))
		ah = 3
		ai = s << (uint(f) % 32) & 510
		aJ = *(*int32)(unsafe.Add(a, uint32(af+D)))
		aK = int32(*(*uint16)(unsafe.Add(a, uint32(ai+(c+aJ<<(uint(f)%32)+t)))))
		aL = *(*int32)(unsafe.Add(a, uint32(ag+C)))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(c+aL<<(uint(f)%32)+t+ai))))
		aN = aI<<(uint(ah)%32)&2016 | aK<<8&63488 | int32(uint32(aM)>>(uint(ah)%32))
		*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aN)
	} else {
	}
	return
}
func Fn22683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, i, T, b, U, c, V, f, s, W, X, j, k, t, Y, Z int32
	var u, g, v, l, n, o, w, aa, ab, x, ac, ad, y, ae, af, z int32
	var A, h, B, C, ag, ah, D, ai, aj, E, ak, al, F, G, H, d int32
	var e, am, an, p, ao, ap, q, I, J, K, L, N, aq, ar, as, at int32
	var r, O, P, Q, R, au, av, aw int32
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = S + l4
	T = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b = T + 128
	U = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = 10033
	s = U * V * f
	W = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 13
	k = 1024
	t = W*X<<(uint(j)%32) | k
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	u = Y * Z
	g = 5793
	v = t + u*g
	l = 2
	n = -8192
	o = 131072
	w = (s+v)<<(uint(l)%32)&n + o
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = aa * ab * f
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = ac*ad<<(uint(j)%32) | k
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l2)+36)))
	z = ae * af
	A = y + z*g
	h = 11
	B = (x + A) >> (uint(h) % 32)
	C = w + B*g
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	D = ag * ah * f
	ai = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	E = ai * aj
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = ak*al<<(uint(j)%32) | k
	G = E*g + F
	H = (D + G) >> (uint(h) % 32) * f
	d = 18
	e = 1023
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(C+H)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(C-H)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(an)
	p = 268423870
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(B*p+w)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q = ap + l4
	I = (u*1073730238+t)<<(uint(l)%32)&n + o
	J = -11586
	K = (z*J + y) >> (uint(h) % 32)
	L = I + K*g
	N = (E*J + F) >> (uint(h) % 32) * f
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(L+N)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(L-N)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(K*p+I)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = at + l4
	O = (v-s)<<(uint(l)%32)&n + o
	P = (A - x) >> (uint(h) % 32)
	Q = O + P*g
	R = (G - D) >> (uint(h) % 32) * f
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(Q+R)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(Q-R)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(P*p+O)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(aw)
	return
}
func Fn22763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, z, A, b, j, B, C, D, k, E, F, e, l, n, G, H int32
	var I, f, o, J, K, L, p, q, N, O, r, P, c, s, g, Q int32
	var R, h, t, S, T, U, u, v, V, W, w, X, x, y, Y, Z int32
	var aa int32
	var d int64
	i = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if l1 != 0 {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15464
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < F {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -4294967285
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	aa = m.G0
	m.G0 = aa + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 47
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto f
	}
b:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if E == 0 {
		goto j
	}
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15463
	goto a
j:
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15461
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15460
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15462
	goto a
h:
	e = 248
	l = i
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if G != 0 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if 16 <= uint32(f) {
		goto o
	}
p:
	p = b + 84 + f<<2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto q
	}
	c = q
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	s = b + e
	g = 0
	*(*int32)(unsafe.Add(a, uint32(s-188))) = g
	*(*int32)(unsafe.Add(a, uint32(s-204))) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if Q == g {
		goto s
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if R == 0 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if 16 <= uint32(h) {
		goto u
	}
v:
	u = b + 148 + h<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto w
	}
	x = v
x:
	base.MemoryFill(m, x, int32(0), int32(256))
t:
	y = l + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if y < Y {
		e = e + 4
		l = y
		goto l
	}
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if I != 0 {
		goto c
	}
	goto n
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 125
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	r = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	c = r
	goto r
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 125
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	w = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	x = w
	goto x
}
func Fn23729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, D, au, av, aw, ax, ay, az, aA, E int32
	var aB, aC, aD, aE, aF, aG, aH, F, aI, G, aJ, aK, aL, aM, aN, aO int32
	var H, aP, I, aQ, J, K, aR, c, o, aS, L, h, N, aT, p, i int32
	var q, O, P, Q, d, aU, R, j, aV, r, s, S, T, t, U, u int32
	var V, W, X, Y, Z, e, aW, aX, aY, aZ, v, a0, aa, k, ab, a1 int32
	var w, l, x, ac, ad, ae, f, a2, af, n, a3, y, z, ag, ah, A int32
	var ai, B, aj, ak, al, am, an, g, a4, a5, a6, a7, a8 int32
	var a9, ba, C int64
	_, _, _, _, _, _, _ = az, aG, aJ, aM, aX, a5, a7
	ao = m.G0
	b = ao - 96
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ap {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[150]))
	if aq == 2 {
		goto f
	}
	ar = Fn26496(m, 25704068)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto f
	}
	Fn24923(m, 2, 16182)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = Fn25405(m, 152)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 0
j:
	E = Fn25405(m, 152)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23910968
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn26687(m, b+24, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn26607(m, E, b+24, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = aE
	aG = Fn26647(m, b+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	if F == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, _consts[152]))
	if aI != 0 {
		goto l
	}
g:
	G = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	H = G
m:
	*(*int32)(unsafe.Add(a, _consts[153])) = H
	Fn26497(m, 25704068)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aQ {
		goto e
	}
	J = 0
	K = base.B2i32(l2 != J)
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if J < aR {
		goto o
	}
	if l3 == 1 {
		goto p
	}
	c = l1 + K<<6 + 2232
h:
	o = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if L < o {
		goto q
	}
	h = L >> 5
r:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if N&1 != 0 {
		e = 255
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = base.I32_extend16_s(N)
	if p < 0 {
		goto s
	}
	i = p >> 5
t:
	if o < i {
		goto u
	}
	q = i
v:
	O = i - q
	if h < O {
		goto w
	}
	P = O
x:
	Q = 0
	if Q <= h {
		goto y
	}
	d = Q
z:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = 23910948
	j = Fn26892(m, 23910948)
	a = m.M
	aV = base.B2i32(d < j)
	r = base.B2i32(j < d) - aV
	if d < j {
		goto A
	}
	s = j
B:
	if s <= 0 {
		e = r
		goto b
	}
	if p&2 != 0 {
		goto C
	}
	S = aU
D:
	T = q<<1 + S
	if T == R {
		e = r
		goto b
	}
	t = T
	U = s + 1
	u = R
E:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if V == W {
		goto F
	}
	e = int32(uint32(V-W)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23910948
	if base.I32_extend8_s(e) != 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, _consts[151]))
	aX = Fn26534(m, l0, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
G:
	v = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aa < v {
		goto H
	}
	k = aa >> 5
I:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ab&1 != 0 {
		g = 255
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = base.I32_extend16_s(ab)
	if w < 0 {
		goto J
	}
	l = w >> 5
K:
	if v < l {
		goto L
	}
	x = l
M:
	ac = l - x
	if k < ac {
		goto N
	}
	ad = ac
O:
	ae = 0
	if ae <= k {
		goto P
	}
	f = ae
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 23910968
	n = Fn26892(m, 23910968)
	a = m.M
	a3 = base.B2i32(f < n)
	y = base.B2i32(n < f) - a3
	if f < n {
		goto R
	}
	z = n
S:
	if z <= 0 {
		g = y
		goto d
	}
	if w&2 != 0 {
		goto T
	}
	ag = a2
U:
	ah = x<<1 + ag
	if ah == af {
		g = y
		goto d
	}
	A = ah
	ai = z + 1
	B = af
V:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if aj == ak {
		goto W
	}
	g = int32(uint32(aj-ak)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910968
	if base.I32_extend8_s(g) == 0 {
		goto X
	}
	a7 = Fn26607(m, l0, c, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307000
	goto c
f:
	I = *(*int32)(unsafe.Add(a, _consts[153]))
	if I <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	goto e
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23910948
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn26687(m, b+24, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26607(m, D, b+24, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = ax
	az = Fn26647(m, b+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
l:
	aJ = Fn26581(m, F)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[152]))
	aM = Fn26581(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = aO
	goto m
k:
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
	goto g
o:
	c = l1 + 1860
	goto h
p:
	c = l1 + K<<6 + 2040
	goto h
q:
	h = aS
	goto r
s:
	i = aT
	goto t
u:
	q = o
	goto v
w:
	P = h
	goto x
y:
	d = P
	goto z
A:
	s = d
	goto B
C:
	S = c + 6
	goto D
F:
	X = 2
	Y = 1
	Z = U - Y
	if Y < Z {
		t = t + X
		U = Z
		u = u + X
		goto E
	}
	e = r
	goto b
H:
	k = a0
	goto I
J:
	l = a1
	goto K
L:
	x = v
	goto M
N:
	ad = k
	goto O
P:
	f = ad
	goto Q
R:
	z = f
	goto S
T:
	ag = c + 6
	goto U
W:
	al = 2
	am = 1
	an = ai - am
	if am < an {
		A = A + al
		ai = an
		B = B + al
		goto V
	}
	g = y
	goto d
X:
	a4 = *(*int32)(unsafe.Add(a, _consts[152]))
	a5 = Fn26534(m, l0, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24072(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, n, g, ad, h, ae, o, af, ag, ah, ai, d, p, aj, q, ak int32
	var al, c, am, G, an, ao, r, ap, H, aq, ar, as, I, s, J, e int32
	var K, at, au, t, av, L, aw, ax, ay, N, u, az, i, j, v, w int32
	var aA, O, aB, P, k, aC, aD, aE, aF, aG, aH, f, x, aI, Q, y int32
	var aJ, aK, R, aL, aM, aN, aO, aP, aQ, aR, aS, S, b int32
	var aT, aU, T, aV, z, U, V, W, aW, A, X, Y, Z, aX, aY, aZ int64
	var a0, a1, a2, B, a3, a4, a5, a6, a7, C int64
	var aa, a8, D, ab, E, l, F float64
	_ = ae
	ac = m.G0
	n = 16
	g = ac - n
	m.G0 = g
	ad = m.G0
	h = ad - n
	m.G0 = h
	ae = Fn27704(m, h)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + n
	T = 1000
	aV = base.I64_div_s(aU, T)
	aa = base.F64_convert_i64_s(aT*T + aV)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if o == 0 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(aa, a8) == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto k
	}
	b = ah
a:
	m.G0 = g + 16
	return b
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	p = g + 12
	aj = m.G0
	q = aj - 16
	m.G0 = q
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if d < ak {
		c = d
		goto c
	}
	D = base.F64_floor(base.F64_div(aa, float64(8.64e+07)))
	if base.F64_gt(D, float64(2.147483647e+09))|base.F64_lt(D, float64(-2.147483648e+09)) != 0 {
		goto l
	}
	al = Fn23282(m, base.I32_trunc_sat_f64_s(D), q+14, p)
	a = m.M
	c = al
c:
	m.G0 = q + 16
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < am {
		b = d
		goto a
	}
	z = base.I64_extend_i32_s(c) - 1
	U = z * 365
	if 0 < c {
		goto m
	}
	r = 0 - c
	ap = base.I32_div_u_s(r, int32(400))
	H = -1
	aq = base.I32_div_u_s(r, int32(100))
	V = base.I64_extend_i32_s(1721422-int32(uint32(r)>>2)) + base.I64_extend_i32_s(ap^H) + U
	W = base.I64_extend_i32_s(aq ^ H)
n:
	if c&3 != 0 {
		s = 0
		goto d
	}
	ar = base.I32_rem_s(c, int32(100))
	if ar != 0 {
		s = 12
		goto d
	}
	as = base.I32_rem_s(c, int32(400))
	if as != 0 {
		goto o
	}
	I = 12
p:
	s = I
d:
	aW = int64(*(*int16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[154]))))
	J = 1
	e = c + J
	A = base.I64_extend_i32_s(e) - 1
	X = A * 365
	if 0 < e {
		goto q
	}
	t = 0 - e
	av = base.I32_div_u_s(t, int32(400))
	L = -1
	aw = base.I32_div_u_s(t, int32(100))
	Y = base.I64_extend_i32_s(1721422-int32(uint32(t)>>2)) + base.I64_extend_i32_s(av^L) + X
	Z = base.I64_extend_i32_s(aw ^ L)
r:
	if e&3 != 0 {
		u = 0
		goto e
	}
	ax = base.I32_rem_s(e, int32(100))
	if ax != 0 {
		u = 12
		goto e
	}
	ay = base.I32_rem_s(e, int32(400))
	if ay != 0 {
		goto s
	}
	N = 12
t:
	u = N
e:
	aX = int64(*(*int16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[154]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	v = base.I32_extend16_s(az + (i + j))
	if v <= 0 {
		b = d
		goto a
	}
	ab = base.F64_convert_i64_s((aX + (base.I64_extend_i32_s(J) + Y - Z) - 2440586) * 86400)
	if j <= 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(P+4))))
	B = a1<<32 | a2
f:
	k = 0
	E = base.F64_convert_i64_s(B)
	if base.F64_ge(E, ab) != 0 {
		b = k
		goto a
	}
	l = base.F64_convert_i64_s((aW + (base.I64_extend_i32_s(int32(1)) + V - W) - 2440586) * 86400)
	if base.F64_ge(E, l) == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = *(*int32)(unsafe.Add(a, uint32(aC+aE<<3)+4))
	if aF == 0 {
		goto g
	}
	b = 1
	goto a
k:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	c = d
	goto c
m:
	G = base.I32_wrap_i64(z)
	an = base.I32_div_u_s(G, int32(400))
	ao = base.I32_div_u_s(G, int32(100))
	V = base.I64_extend_i32_u(an) + (U + int64(uint64(z)>>2)&1073741823) + 1721423
	W = base.I64_extend_i32_u(ao)
	goto n
o:
	I = 0
	goto p
q:
	K = base.I32_wrap_i64(A)
	at = base.I32_div_u_s(K, int32(400))
	au = base.I32_div_u_s(K, int32(100))
	Y = base.I64_extend_i32_u(at) + (X + int64(uint64(A)>>2)&1073741823) + 1721423
	Z = base.I64_extend_i32_u(au)
	goto r
s:
	N = 0
	goto t
u:
	w = base.I32_extend16_s(0 - j)
	if !(i <= w) {
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		a0 = int64(*(*int32)(unsafe.Add(a, uint32(aB+w<<2))))
		B = a0
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	O = aA + base.I32_extend16_s(w-i)<<3
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(O+4))))
	B = aY<<32 | aZ
	goto f
g:
	if base.F64_gt(E, l) == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 0 {
		b = 1
		goto a
	}
v:
	if v == 1 {
		b = k
		goto a
	}
	f = 1
	x = 12
w:
	if f < j {
		goto x
	}
	y = base.I32_extend16_s(f - j)
	if y < i {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	R = aK + base.I32_extend16_s(y-i)<<3
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(R+4))))
	C = a6<<32 | a7
h:
	F = base.F64_convert_i64_s(C)
	if base.F64_ge(F, ab) != 0 {
		b = k
		goto a
	}
	if base.F64_ge(F, l) == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+f))))
	aO = *(*int32)(unsafe.Add(a, uint32(aL+aN<<3)+4))
	if aO == 0 {
		goto i
	}
	b = 1
	goto a
j:
	b = k
	goto a
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = aI + x
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(Q-4))))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	C = a3<<32 | a4
	goto h
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(aJ+y<<2))))
	C = a5
	goto h
i:
	if base.F64_gt(F, l) == 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+f-1))))
	aS = *(*int32)(unsafe.Add(a, uint32(aP+aR<<3)+4))
	if aS != 0 {
		b = 1
		goto a
	}
z:
	S = f + 1
	if v != S {
		f = S
		x = x + 8
		goto w
	}
	goto j
	goto j
}
func Fn24219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aA, c, aB, J, K, L, aC, aD, aE, aF, aG, N, j, b, aH int32
	var O, k, P, Q, aI, r, R, s, S, aJ, t, l, u, T, U, V int32
	var g, aK, W, v, aL, X, Y, Z, aa, aM, w, n, aN, ab, ac, x int32
	var aO, y, ad, z, ae, aP, A, o, B, af, ag, ah, h, aQ, ai, C int32
	var aR, aj, ak, al, am, aS, D, p, aT, an, ao, aU, E, aV, e, aW int32
	var f, aX, ap, aY, aq, aZ, ar, i, as, at, au, a0, av, aw, ax, ay int32
	var a1, az, a2, a3, a4, F, G, a5, a6, q, a7, a8, a9, H, ba, bb int32
	var bc, d int32
	I = 0
	aA = m.G0
	c = aA - 16
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if J < I {
		goto n
	}
	K = J >> 5
o:
	if K == 0 {
		d = I
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+100))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	j = base.I32_extend16_s(N)
	if j < 0 {
		goto p
	}
	b = j >> 5
q:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	O = 1
	k = aH & O
	P = N & O
	if aE != 0 {
		goto r
	}
	if P != 0 {
		goto s
	}
	if k != 0 {
		goto t
	}
	x = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j&2 != 0 {
		goto u
	}
	y = aO
v:
	ad = 0
	if ad < b {
		goto w
	}
	z = ad
x:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ae&1 != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = base.I32_extend16_s(ae)
	if A < 0 {
		goto z
	}
	o = A >> 5
A:
	if x < o {
		goto B
	}
	B = o
C:
	af = o - B
	if b < af {
		goto D
	}
	ag = af
E:
	ah = 0
	if ah <= b {
		goto F
	}
	h = ah
G:
	if y == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = b & (b >> 31) << 1
	C = y + ai
	if z < 0 {
		goto I
	}
	aj = z
J:
	if aj != h {
		goto K
	}
	ak = 1
	if h == 0 {
		D = ak
		goto h
	}
	if A&2 != 0 {
		goto L
	}
	al = aQ
M:
	am = B<<1 + al
	if am == C {
		D = ak
		goto h
	}
	aS = Fn26903(m, am, C, h)
	a = m.M
	D = base.B2i32(aS == 0)
h:
	p = D
d:
	if p == 0 {
		d = x
		goto b
	}
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if an < 0 {
		goto O
	}
	ao = an >> 5
P:
	d = ao
b:
	m.G0 = c + 16
	return d
n:
	K = aB
	goto o
a:
	return 0
p:
	b = aG
	goto q
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = Fn24438(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if E == 0 {
		goto Q
	}
	e = Fn24544(m, E, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = Fn24544(m, E, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ap = Fn24198(m, e, c+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aq = Fn24198(m, f, c+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aq == -1 {
		G = ap
		goto f
	}
	ar = aq
	i = ap
j:
	as = int32(uint32(i) >> 16)
	if as != 0 {
		goto R
	}
	a3 = Fn24198(m, e, c+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	i = a3
	goto j
r:
	if P != 0 {
		goto S
	}
	if k != 0 {
		goto e
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j&2 != 0 {
		goto T
	}
	r = aI
U:
	R = 0
	if R < b {
		goto V
	}
	s = R
W:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if S&1 != 0 {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_extend16_s(S)
	if t < 0 {
		goto Y
	}
	l = t >> 5
Z:
	if Q < l {
		goto aa
	}
	u = l
ab:
	T = l - u
	if b < T {
		goto ac
	}
	U = T
ad:
	V = 0
	if V <= b {
		goto ae
	}
	g = V
af:
	if r == 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = b & (b >> 31) << 1
	v = r + W
	if s < 0 {
		goto ah
	}
	X = s
ai:
	if X != g {
		goto aj
	}
	Y = 1
	if g == 0 {
		w = Y
		goto k
	}
	if t&2 != 0 {
		goto ak
	}
	Z = aK
al:
	aa = u<<1 + Z
	if aa == v {
		w = Y
		goto k
	}
	aM = Fn26903(m, aa, v, g)
	a = m.M
	w = base.B2i32(aM == 0)
k:
	n = w
g:
	if n == 0 {
		goto e
	}
am:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ab < 0 {
		goto an
	}
	ac = ab >> 5
ao:
	d = ac
	goto b
S:
	if k != 0 {
		goto am
	}
	goto e
T:
	r = l2 + 6
	goto U
V:
	s = b
	goto W
X:
	n = 0
	goto g
Y:
	l = aJ
	goto Z
aa:
	u = Q
	goto ab
ac:
	U = b
	goto ad
ae:
	g = U
	goto af
ag:
	n = base.B2i32(g == 0)
	goto g
ah:
	aL = Fn26892(m, v+W)
	a = m.M
	X = aL
	goto ai
aj:
	n = 0
	goto g
ak:
	Z = l1 + 6
	goto al
an:
	ac = aN
	goto ao
s:
	if k != 0 {
		goto N
	}
	d = 0
	goto b
t:
	d = 0
	goto b
u:
	y = l2 + 6
	goto v
w:
	z = b
	goto x
y:
	p = 0
	goto d
z:
	o = aP
	goto A
B:
	B = x
	goto C
D:
	ag = b
	goto E
F:
	h = ag
	goto G
H:
	p = base.B2i32(h == 0)
	goto d
I:
	aR = Fn26892(m, C+ai)
	a = m.M
	aj = aR
	goto J
K:
	p = 0
	goto d
L:
	al = l1 + 6
	goto M
O:
	ao = aT
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	d = 0
	goto b
l:
	if e == 0 {
		d = H
		goto b
	}
	ba = Fn24195(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn24872(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = H
	goto b
c:
	a7 = Fn24195(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn24872(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = q
	goto l
f:
	a5 = Fn24197(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = a5 - base.B2i32(G != -1)
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	F = 0
	if f == F {
		H = F
		goto l
	}
	q = F
	goto c
R:
	at = int32(uint32(ar) >> 16)
	if at == 0 {
		goto m
	}
	aw = at
ap:
	ax = 0
	if i == -1 {
		q = ax
		goto c
	}
	if aw != as {
		q = ax
		goto c
	}
	ay = Fn24198(m, e, c+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	az = Fn24198(m, f, c+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if az != -1 {
		ar = az
		i = ay
		goto j
	}
	G = ay
	goto f
m:
	au = Fn24198(m, f, c+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	av = int32(uint32(au) >> 16)
	if av == 0 {
		goto m
	}
	if au == -1 {
		G = i
		goto f
	}
	aw = av
	goto ap
}
func Fn24736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ag, ah, v, w, x, y, ai, aj, z, A, h, ak, al, B, C int32
	var i, am, D, an, E, ao, F, j, ap, k, G, H, aq, I, ar, as int32
	var J, at, K, au, L, av, N, l, aw, n, O, P, ax, Q, ay, az int32
	var R, aA, S, aB, aC, aD, aE, aF, T, d, o, e, U, aG, f, V int32
	var aH, W, p, aI, q, X, Y, aJ, Z, aK, aL, aa, aM, r, ab, s int32
	var t, u, ac, ad, ae, af, b, g, aN int32
	c = 0
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < c {
		goto f
	}
	v = 76
	w = l0 + v
	x = l1 + v
	y = 9355702
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	switch ai {
	case 0:
		h = y
		goto c
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G0
	m.G0 = aN + 32
	return g
j:
	if base.B2i32(am == 0) == 0 {
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+128)))
	if D&1 != 0 {
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+128)))
	if E&1 != 0 {
		b = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	F = base.I32_extend16_s(D)
	if F < 0 {
		goto m
	}
	j = F >> 5
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	k = base.I32_extend16_s(E)
	if k < 0 {
		goto o
	}
	G = k >> 5
p:
	if j != G {
		b = c
		goto a
	}
	H = l0 + 124
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if k&2 != 0 {
		goto q
	}
	I = aq
r:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+16))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if as&2 != 0 {
		goto s
	}
	J = ar
t:
	at = Fn27942(m, J, I, j<<1)
	a = m.M
	if base.B2i32(at == 0) == 0 {
		b = c
		goto a
	}
u:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+616)))
	if K&1 != 0 {
		goto v
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+616)))
	if L&1 != 0 {
		b = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	N = base.I32_extend16_s(K)
	if N < 0 {
		goto w
	}
	l = N >> 5
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+620))
	n = base.I32_extend16_s(L)
	if n < 0 {
		goto y
	}
	O = n >> 5
z:
	if l != O {
		b = c
		goto a
	}
	P = l0 + 612
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+628))
	if n&2 != 0 {
		goto A
	}
	Q = ax
B:
	ay = *(*int32)(unsafe.Add(a, uint32(P)+16))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if az&2 != 0 {
		goto C
	}
	R = ay
D:
	aA = Fn27942(m, R, Q, l<<1)
	a = m.M
	if base.B2i32(aA == 0) == 0 {
		b = c
		goto a
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, S, aB)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto F
	}
	if aE == 0 {
		b = c
		goto a
	}
	T = 0
	d = T
	o = T
G:
	e = l0 + d
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+192))))
	if U&1 != 0 {
		goto H
	}
	f = l1 + d
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f+192))))
	if V&1 != 0 {
		b = c
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+196)))
	W = base.I32_extend16_s(U)
	if W < 0 {
		goto I
	}
	p = W >> 5
J:
	aI = *(*int32)(unsafe.Add(a, uint32(f+196)))
	q = base.I32_extend16_s(V)
	if q < 0 {
		goto K
	}
	X = q >> 5
L:
	if p != X {
		b = c
		goto a
	}
	Y = e + 188
	aJ = *(*int32)(unsafe.Add(a, uint32(f+204)))
	if q&2 != 0 {
		goto M
	}
	Z = aJ
N:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if aL&2 != 0 {
		goto O
	}
	aa = aK
P:
	aM = Fn27942(m, aa, Z, p<<1)
	a = m.M
	r = base.B2i32(base.B2i32(aM == 0) != 0)
Q:
	if r&1 != 0 {
		goto R
	}
e:
	if r&1 == 0 {
		b = c
		goto a
	}
	ab = 572
	s = l0 + ab
	t = l1 + ab
	u = 0
S:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = base.B2i32(ac == ad)
	if 8 < uint32(u) {
		b = ae
		goto a
	}
	af = 4
	if ad == ac {
		s = s + af
		t = t + af
		u = u + 1
		goto S
	}
	b = ae
a:
	g = b
	goto b
d:
	am = Fn27948(m, h, i)
	a = m.M
	goto j
T:
	i = l0 + 95
	goto d
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch ak {
	case 0:
		i = y
		goto d
	case 1:
		goto T
	case 2:
		goto U
	default:
		goto i
	}
g:
	h = l1 + 95
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(x)+28))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if z != 0 {
		goto V
	}
	A = 9355702
W:
	h = A
	goto c
V:
	A = z
	goto W
U:
	al = *(*int32)(unsafe.Add(a, uint32(w)+28))
	B = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if B != 0 {
		goto X
	}
	C = 9355702
Y:
	i = C
	goto d
X:
	C = B
	goto Y
k:
	g = 0
	goto b
l:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+128)))
	if an&1 != 0 {
		goto u
	}
	g = 0
	goto b
m:
	j = ao
	goto n
o:
	G = ap
	goto p
q:
	I = l1 + 130
	goto r
s:
	J = l0 + 130
	goto t
v:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+616)))
	if au&1 != 0 {
		goto E
	}
	g = 0
	goto b
w:
	l = av
	goto x
y:
	O = aw
	goto z
A:
	Q = l1 + 618
	goto B
C:
	R = l0 + 618
	goto D
F:
	return 0
H:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1+d+192))))
	r = aG
	goto Q
I:
	p = aH
	goto J
K:
	X = aI
	goto L
M:
	Z = f + 194
	goto N
O:
	aa = e + 194
	goto P
R:
	if uint32(o) < 5 {
		d = d - -64
		o = o + 1
		goto G
	}
	goto e
	goto e
}
func Fn24831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, i, j, k, l, e, E, f, F, n, G, o int32
	var H, p, I, J, K, L, N, O, q, P, r, Q, s, R, S, T int32
	var g, U, d, V, W, t, X, h, u, v, Y, w, Z, aa, ab, ac int32
	var ad, c, ae, af, ag, ah, x, ai, y, aj, ak, al, am, an, z, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	var ax int64
	_, _, _ = aa, ak, as
	A = m.G0
	b = A - 96
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch C {
	case 0:
		k = 9355702
		goto d
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
e:
	e = Fn26784(m, 8816862, l, b+84)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	f = Fn26786(m, e, 23939992, e, b+84)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 0 < n {
		goto h
	}
	J = Fn26366(m, 16952, 16953, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = J
	L = Fn26366(m, 16952, 16953, 0, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 16990
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 16990
	g = Fn24702(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = Fn25324(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32))(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
d:
	l = k
	goto e
f:
	k = l1 + 19
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if i != 0 {
		goto l
	}
	j = 9355702
m:
	l = j
	goto e
l:
	j = i
	goto m
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if f != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == 0 {
		goto b
	}
	Fn26371(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto b
n:
	Fn26767(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto o
p:
	Fn26371(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto q
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto r
	}
s:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 0 {
		goto t
	}
u:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s == 0 {
		goto b
	}
	Fn26371(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto b
r:
	Fn26767(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto s
t:
	Fn26371(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto u
j:
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307284
	t = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if X != 0 {
		goto v
	}
	w = t
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn26687(m, b+20, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn24833(m, l0, b+20, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	c = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+20, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af <= 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.T0[aq].(func(*base.Module, int32))(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	as = Fn26647(m, b+20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto k
v:
	h = d + 2
	u = t
z:
	v = u + 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if Y != 0 {
		h = h + 2
		u = v
		goto z
	}
	w = v
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	x = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	y = x
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aj {
		goto c
	}
	ak = Fn24834(m, l0, y, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+28))
	z = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if z != 0 {
		y = z
		goto A
	}
	goto c
	goto c
}
func Fn24932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, av, b, aw, ax, H, ay, I, J, az, aA, aB, aC, K, k, g int32
	var aD, x, aE, aF, aG, L, N, h, aH, O, i, l, aI, P, Q, R int32
	var S, n, o, T, p, aJ, U, q, aK, V, y, W, aL, aM, d, c int32
	var aN, aO, X, Y, z, Z, aa, A, ab, ac, B, ad, e, f, r, ae int32
	var af, ag, C, ah, ai, D, s, aj, E, t, u, F, ak, al, am, an int32
	var ao, ap, aP, aq, ar, aQ, G, as, aR, v, aS, at, aT, au, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, j int32
	var a9, ba, bb int64
	_ = aZ
	w = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < aw {
		j = w
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	H = Fn26792(m, ax, 23941384, 0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 2 {
		goto i
	}
	if 0 < I {
		j = w
		goto c
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	k = l0 + 96
	g = Fn26786(m, H, 8472682, K, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = b + 32
	if x != 0 {
		goto j
	}
k:
	h = 0
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < aH {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 14 < uint32(O-1) {
		goto g
	}
	i = O + 1
	if i <= 0 {
		goto e
	}
	if i&1 != 0 {
		goto l
	}
	Q = h
	R = k
	S = i
m:
	if i == 1 {
		goto e
	}
	n = Q
	o = R
	T = S + 2
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(p) <= 127 {
		goto o
	}
p:
	U = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(U)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if uint32(q) <= 127 {
		goto r
	}
s:
	V = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(V)
	y = 2
	W = T - y
	if y < W {
		n = n + 4
		o = o + y
		T = W
		goto n
	}
e:
	if g != 0 {
		goto u
	}
v:
	d = l0 + 96
	c = l0 + 80
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aN == 0 {
		goto w
	}
	a1 = Fn27948(m, c, d)
	a = m.M
	if a1 == 0 {
		goto x
	}
y:
	a3 = Fn27948(m, c, 8742749)
	a = m.M
	if a3 == 0 {
		goto z
	}
A:
	a5 = Fn27948(m, c, 8877907)
	a = m.M
	if a5 == 0 {
		goto B
	}
C:
	a7 = Fn24933(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	j = a7
c:
	m.G0 = b + 80
	return j
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = Fn24937(m, l0+8, aA, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = aB
	goto c
j:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < aE {
		h = 0
		goto f
	}
	if g != 0 {
		goto D
	}
	N = 1
E:
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	goto k
D:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+88))
	L = Fn26820(m, aF+20, aG, b+24)
	a = m.M
	if L != 0 {
		h = L
		goto f
	}
	N = 17
	goto E
g:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aL)
	a9 = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(k))) = a9
	goto e
l:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(l) <= 127 {
		goto F
	}
G:
	P = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(P)
	Q = h + 2
	R = l0 + 97
	S = i - 1
	goto m
F:
	aI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(aI)>>(uint(l)%32))&1 != 0 {
		P = l
		goto H
	}
	goto G
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(aJ)>>(uint(p)%32))&1 != 0 {
		U = p
		goto q
	}
	goto p
r:
	aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[157])))
	if int32(uint32(aK)>>(uint(q)%32))&1 != 0 {
		V = q
		goto t
	}
	goto s
u:
	Fn26767(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto v
w:
	if (d^c)&3 != 0 {
		goto I
	}
	if d&3 == 0 {
		e = d
		f = c
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	if X == 0 {
		goto b
	}
	Y = l0 + 81
	z = l0 + 97
	if z&3 == 0 {
		goto J
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto b
	}
	aa = l0 + 82
	A = l0 + 98
	if A&3 == 0 {
		goto K
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	if ab == 0 {
		goto b
	}
	ac = l0 + 83
	B = l0 + 99
	if B&3 == 0 {
		goto L
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ad)
	if ad == 0 {
		goto b
	}
	e = l0 + 100
	f = l0 + 84
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = -2139062144
	if (16843008-r|r)&ae != ae {
		E = e
		t = r
		u = f
		goto h
	}
	af = e
	ag = r
	C = f
M:
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	ah = 4
	ai = C + ah
	D = af + ah
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = -2139062144
	if (16843008-s|s)&aj == aj {
		af = D
		ag = s
		C = ai
		goto M
	}
	E = D
	t = s
	u = ai
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto b
	}
	F = E + 1
	ak = u
N:
	al = 1
	am = ak + al
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an != 0 {
		F = F + al
		ak = am
		goto N
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ap = ao | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ap
	aP = Fn27948(m, c, 8742749)
	a = m.M
	if aP == 0 {
		goto O
	}
	ar = ap
P:
	aQ = Fn27948(m, c, 8877907)
	a = m.M
	if aQ == 0 {
		goto Q
	}
R:
	G = b + 32
	as = 8661969
	*(*int32)(unsafe.Add(a, uint32(G))) = as
	aR = Fn27955(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aR
	v = b + 24
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	if c == 0 {
		goto S
	}
	aS = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aS
T:
	ba = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	at = l0 + 44
	Fn25548(m, at, b+16, b+8, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23941404
	aU = Fn25528(m, b+44, at)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn22808(m, aW, b+32, l0, b+24, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23941404
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = Fn25523(m, aU)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = aY
	goto c
I:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = d
	t = aO
	u = c
	goto h
J:
	e = z
	f = Y
	goto d
K:
	e = A
	f = aa
	goto d
L:
	e = B
	f = ac
	goto d
O:
	aq = ao | 3
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aq
	ar = aq
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ar | 4
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto T
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = a2 | 2
	goto y
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = a4 | 1
	goto A
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = a6 | 4
	goto C
}
func Fn24966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, h, r, O, b, P, s, Q, t, R, i, S, u, T, v int32
	var U, V, W, X, Y, w, Z, j, aa, x, ab, ac, ad, ae, af, ag int32
	var y, ah, z, ai, e, aj, A, B, k, ak, l, n, al, o, C, c int32
	var D, E, F, d, p, G, am, H, an, q, ao, ap, I, J, aq, ar int32
	var as, at, au, av, K, g, f, aw int32
	_, _, _ = V, ac, at
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto i
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch h {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if h < 3 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if A < 0 {
		goto l
	}
	B = A >> 5
m:
	if e == B {
		goto g
	}
	k = l0 + 400
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if l < 0 {
		goto n
	}
	n = l >> 5
o:
	if uint32(n) <= uint32(e) {
		d = 65535
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l&2 != 0 {
		goto p
	}
	o = al
q:
	C = o + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto r
	}
	if e <= 0 {
		d = c
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if F&64512 != 55296 {
		d = c
		goto b
	}
	d = c + F<<10 - 56613888
b:
	p = d
s:
	if uint32(p) < 65536 {
		goto t
	}
	G = 2
u:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = G + am
	f = p
d:
	aw = m.G0
	m.G0 = aw + 32
	return f
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = g
	goto d
v:
	g = b<<10 + j - 56613888
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = K
	goto f
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if ae == af {
		K = 0
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	y = Fn26403(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if uint32(y) < 65536 {
		goto w
	}
	z = 2
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = z + ai
	f = y
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	O = *(*int32)(unsafe.Add(a, uint32(r)+44))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b < 0 {
		g = b
		goto e
	}
	if uint32(b) < 192 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[158]))))
	if s == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[159])))
	if int32(uint32(Q)>>(uint(b)%32))&1 == 0 {
		goto c
	}
	if b&2096897 != 3841 {
		goto y
	}
z:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	U = *(*int32)(unsafe.Add(a, uint32(v)+48))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn24964(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	f = -1
	goto d
a:
	return 0
c:
	if b&2147482624 != 55296 {
		g = b
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+44))
	j = m.T0[Z].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j&-1024 == 56320 {
		goto v
	}
	if j < 0 {
		g = b
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+48))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = b
	goto d
y:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	R = *(*int32)(unsafe.Add(a, uint32(t)+40))
	i = m.T0[R].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i < 768 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>5))+uint32(_consts[160]))))
	if u == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[161])))
	if int32(uint32(T)>>(uint(i)%32))&1 == 0 {
		goto c
	}
	goto z
w:
	z = 1
	goto x
g:
	switch h - 1 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = av
	K = 0
	goto h
l:
	B = aj
	goto m
n:
	n = ak
	goto o
p:
	o = l0 + 406
	goto q
r:
	D = e + 1
	if D == n {
		d = c
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o+D<<1))))
	if E&64512 != 56320 {
		d = c
		goto b
	}
	p = c<<10 + E - 56613888
	goto s
t:
	G = 1
	goto u
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	as = *(*int32)(unsafe.Add(a, uint32(J)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, J, aq-ar, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto C
A:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	an = *(*int32)(unsafe.Add(a, uint32(H)+24))
	q = m.T0[an].(func(*base.Module, int32, int32) int32)(m, H, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if q != ap {
		goto D
	}
	I = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = I
	goto f
D:
	I = 2
	goto E
}
func Fn25147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, W, b, d, X, h, r, Y, s, e, t, i, j, Z, aa, k int32
	var u, ab, v, ac, w, x, l, ad, y, z, ae, af, ag, ah, ai, aj int32
	var ak, A, al, B, C, am, f, an, D, ao, E, F, n, G, ap, aq int32
	var H, I, o, ar, J, K, as, at, au, av, aw, L, ax, ay, N, az int32
	var aA, g, O, aB, p, P, aC, Q, R, S, T, U, V, c int32
	q = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d <= l3 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if s < 0 {
		goto f
	}
	e = s >> 5
g:
	if 0 < e {
		goto h
	}
	f = d
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 0 <= an {
		V = f
		goto j
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f + D
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = f
	U = ao + D
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	V = T
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	c = 2
a:
	m.G0 = b + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	T = Q
	U = R
	goto k
l:
	E = d
	F = h
	n = q
	G = q
m:
	if l4 == 0 {
		goto d
	}
	if l3 != E {
		goto d
	}
	c = 1
	goto a
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if h < 0 {
		goto n
	}
	r = h >> 5
o:
	if 0 < r {
		goto l
	}
	Q = d
	R = d
	S = d
	goto c
n:
	r = X
	goto o
f:
	e = Y
	goto g
h:
	t = 1
	i = e + t
	j = e<<(uint(t)%32) - 2
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if k < 0 {
		goto q
	}
	u = k >> 5
r:
	if uint32(i-2) < uint32(u) {
		goto s
	}
	w = 65535
t:
	x = w & 65535
	l = Fn25123(m, Z, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if l == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	A = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, l1, b+12, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if A != 2 {
		c = A
		goto a
	}
v:
	B = 1
	C = i - B
	if uint32(B) < uint32(C) {
		i = C
		j = j - 2
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = am
	goto i
q:
	u = aa
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&2 != 0 {
		goto w
	}
	v = ab
x:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(v+j))))
	w = ac
	goto t
w:
	v = l0 + 18
	goto x
b:
	return 0
u:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= l3 {
		c = y
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l1, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != x {
		c = y
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai - 1
	goto v
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = g
	R = g
	S = aC
	goto c
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F&2 != 0 {
		goto z
	}
	H = aq
A:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
	o = Fn25123(m, ap, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if o == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	N = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, l1, b+12, l3, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if N != 2 {
		c = N
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = aA
C:
	O = G + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if p < 0 {
		goto D
	}
	P = p >> 5
E:
	if O < P {
		E = g
		F = p
		n = n + 2
		G = O
		goto m
	}
	goto y
z:
	H = l0 + 18
	goto A
B:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l3 <= K {
		c = J
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l1, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != I {
		c = J
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	g = L
	goto C
D:
	P = aB
	goto E
}
func Fn25419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, s, O, i, j, t, P, b, u, k, v, w, c, x, e, f int32
	var Q, l, y, z, R, S, A, B, n, C, T, D, o, E, F, d int32
	var G, H, g, h, U, p, I, J, V, W, K, q, L, r, X, Y int32
	if l1 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < N {
		goto b
	}
	if l1 < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= 0 {
		b = l1
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O + s<<1 - 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if 4094 < uint32(j) {
		b = l1
		goto d
	}
	t = j ^ 4095
	if uint32(l1) <= uint32(t) {
		goto f
	}
	P = 4095
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	b = l1 - t
d:
	if 4096 <= uint32(b) {
		goto g
	}
	o = b
h:
	if o <= 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= F {
		goto i
	}
	q = F
	L = E
j:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + r
	X = o - r
	*(*uint16)(unsafe.Add(a, uint32(L+q<<(uint(r)%32)))) = uint16(X)
b:
	return
f:
	Y = l1 + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
g:
	u = l0 + 24
	k = b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= w {
		goto l
	}
	B = v
	n = w
m:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + C
	T = 4095
	*(*uint16)(unsafe.Add(a, uint32(B+n<<(uint(C)%32)))) = uint16(T)
c:
	D = k - 4096
	if 8191 < k {
		k = D
		goto k
	}
	o = D
	goto h
l:
	if v == u {
		goto n
	}
	if c == 2147483647 {
		goto o
	}
	if 1073741822 < c {
		goto p
	}
	x = c << 1
q:
	e = x
r:
	if e-c <= 4 {
		goto s
	}
	f = Fn25405(m, e<<1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = y << 1
	if z != 0 {
		goto u
	}
v:
	if l != u {
		goto w
	}
	A = y
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	B = f
	n = A
	goto m
n:
	e = 2000
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto c
p:
	x = 2147483647
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto c
a:
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	goto c
u:
	base.MemoryCopy(m, f, l, z)
	goto v
w:
	Fn25407(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = S
	goto x
i:
	G = l0 + 24
	if G == E {
		goto y
	}
	if d == 2147483647 {
		goto z
	}
	if 1073741822 < d {
		goto A
	}
	H = d << 1
B:
	g = H
C:
	if g-d <= 4 {
		goto D
	}
	h = Fn25405(m, g<<1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = I << 1
	if J != 0 {
		goto F
	}
G:
	if p != G {
		goto H
	}
	K = I
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	q = K
	L = h
	goto j
y:
	g = 2000
	goto C
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
A:
	H = 2147483647
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	return
F:
	base.MemoryCopy(m, h, p, J)
	goto G
H:
	Fn25407(m, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = W
	goto I
}
func Fn26179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var d, b2, C, b3, aX, b4, aY, v, J, K, ah, j, b5, b6, aZ, a0 int32
	var a1, a2, a3, a4, ai, aj, r, s, a5, ak, al, am, a6, a7, a8, b int32
	var c, a9, an, ao, D, k, b7, ap, E, ba, b8, bb, bc, w, l, n int32
	var bd, b9, be, ca, aq, cb, bf, ar, as, cc, L, N, bg, x, t, bh int32
	var bi, F, at, bj, bk, bl, e, i, O, u, P, G, y, cd, bm, bn int32
	var bo, bp, bq, br, bs, Q, au, H, bt, o, R, ce, bu, bv, bw, cf int32
	var z, p, q, S, av, aw, ax, cg, ay, az, T, aA, aB, aC, aD, aE int32
	var ch, aF, aG, aH, U, aI, V, W, X, Y, A, I, f, bx, by, aJ int32
	var bz, aK, ci, bA, bB, bC, bD, bE, bF, bG, g, bH, h, cj, bI, ck int32
	var bJ, cl, bK, cm, Z, cn, bL, co, bM, cp, bN, cq, bO, bP, aL, bQ int32
	var bR, aM, bS, cr, aa, bT, bU, bV, aN, aO, cs, aP, bW, ct, B, ab int32
	var ac, bX, bY, aQ, aR, cu, aS, bZ, b0, b1, aT, ad, ae, af, ag, cv int32
	var cw, cx, cy, aU, aV, aW int32
	_ = cc
	d = l2
	b2 = m.G0
	C = b2 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+200)))
	if aX == 12 {
		goto n
	}
	if aX == 219 {
		goto o
	}
	aY = -1
p:
	v = aY
q:
	J = l0 + 37
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = l4 - K
	j = 0
	if l1 == j {
		O = j
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 <= 0 {
		O = j
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto r
	}
	a2 = ah
	a3 = l9
s:
	a4 = 0
	ai = j
	aj = j
	r = j
	s = j
t:
	a5 = l1 + b6 + a4<<2
	ak = *(*int32)(unsafe.Add(a, uint32(a5)))
	al = ak & 16777215
	if al == 0 {
		b = ai
		c = aj
		goto g
	}
	am = r + s
	if v < 0 {
		goto u
	}
	a6 = base.B2i32(v == 0) ^ base.B2i32(am != 1)
	if a6 != 0 {
		goto v
	}
	a7 = ai
w:
	if a6 != 0 {
		goto x
	}
	a8 = aj
y:
	b = a7
	c = a8
g:
	if r < d {
		goto z
	}
	if a2 <= s {
		goto A
	}
	a9 = K + s
	an = r
	ao = s + 1
B:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	k = a5 + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = int32(uint32(b7) >> 24)
	if uint32(D) < uint32(ap) {
		e = b
		i = c
		goto a
	}
	E = int32(uint32(ak) >> 24)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k+E<<2-1))))
	if uint32(ba) < uint32(D) {
		e = b
		i = c
		goto a
	}
	if E != ba-ap+1 {
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k+(D-ap)<<2)))
	bi = b8
D:
	F = bi & 16777215
	if F == 0 {
		e = b
		i = c
		goto a
	}
	if uint32(F) < 2031616 {
		a4 = F
		ai = b
		aj = c
		r = an
		s = ao
		goto t
	}
	at = an + ao
	if v < 0 {
		goto E
	}
	bj = base.B2i32(v == 0) ^ base.B2i32(at != 1)
	if bj != 0 {
		goto F
	}
	bk = b
G:
	if bj != 0 {
		goto H
	}
	bl = c
I:
	e = bk
	i = bl
a:
	if e == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C+12))) = i & -8388609
	O = e
d:
	u = O
h:
	if 0 < u {
		goto K
	}
	aL = 0
	if aL <= u {
		aW = aL
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+255)) = uint8(d)
	if 0 < d {
		goto L
	}
	B = aL
	ab = K
M:
	ac = 0 - u
	if uint32(ac) <= uint32(B) {
		aV = ab
		goto j
	}
	bX = (ac - B) & 3
	if bX == 0 {
		goto N
	}
	bY = bX
	aQ = B
	aR = ab
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(l0+222+aQ))) = uint8(cu)
	aS = 1
	bZ = aQ + aS
	b0 = aR + aS
	b1 = bY - aS
	if b1 != 0 {
		bY = b1
		aQ = bZ
		aR = b0
		goto O
	}
	aT = bZ
	ad = b0
P:
	if 4294967292 < uint32(u+B) {
		aV = ad
		goto j
	}
	ae = 0
Q:
	af = l0 + aT + ae
	ag = ae + ad
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(af+222))) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	*(*uint8)(unsafe.Add(a, uint32(af+223))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	*(*uint8)(unsafe.Add(a, uint32(af+224))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	*(*uint8)(unsafe.Add(a, uint32(af+225))) = uint8(cy)
	aU = ae + 4
	if ac-aT != aU {
		ae = aU
		goto Q
	}
	aV = aU + ad
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aV
R:
	aW = 1
i:
	m.G0 = C + 16
	return aW
n:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	v = b4
	goto q
o:
	aY = 1
	goto p
r:
	aZ = 1
	if aZ < d {
		O = j
		goto d
	}
	if 0 < ah {
		goto S
	}
	a0 = ah
T:
	if d != 1 {
		goto U
	}
	a1 = 0
V:
	a2 = a1
	a3 = aZ
	goto s
S:
	a0 = 1
	goto T
U:
	a1 = a0
	goto V
u:
	b = am
	c = al
	goto g
v:
	a7 = am
	goto w
x:
	a8 = al
	goto y
C:
	bc = 0
	if uint32(ak) < 33554432 {
		x = E
		t = bc
		goto b
	}
	w = D << 24
	l = E
	n = bc
	bd = E
W:
	if uint32(bd) <= 4 {
		goto X
	}
	bf = 2
	ar = base.I32_div_s(l+n, bf)
	as = *(*int32)(unsafe.Add(a, uint32(k+ar<<(uint(bf)%32))))
	cc = base.B2i32(uint32(w|16777215) < uint32(as))
	if uint32(w|16777215) < uint32(as) {
		goto Y
	}
	L = l
Z:
	if uint32(w|16777215) < uint32(as) {
		goto aa
	}
	N = ar
ab:
	bg = L - N
	if 1 < bg {
		l = L
		n = N
		bd = bg
		goto W
	}
	x = L
	t = N
b:
	if x <= t {
		e = b
		i = c
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+t<<2)))
	if int32(uint32(bh)>>24) != D {
		e = b
		i = c
		goto a
	}
	bi = bh
	goto D
A:
	if a3 != 0 {
		e = b
		i = c
		goto a
	}
	bb = r + s
	if 31 < bb {
		e = b
		i = c
		goto a
	}
	u = 0 - bb
	goto h
z:
	a9 = J + r
	an = r + 1
	ao = s
	goto B
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	if uint32(w) <= uint32(b9) {
		x = l
		t = n
		goto b
	}
	be = n + 1
	ca = *(*int32)(unsafe.Add(a, uint32(k+be<<2)))
	if uint32(w) <= uint32(ca) {
		goto ac
	}
	aq = n + 2
	if l <= aq {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k+aq<<2)))
	if uint32(cb) < uint32(w) {
		goto k
	}
	x = l
	t = aq
	goto b
ac:
	x = l
	t = be
	goto b
k:
	x = l
	t = n + 3
	goto b
Y:
	L = ar
	goto Z
aa:
	N = n
	goto ab
E:
	e = at
	i = F
	goto a
F:
	bk = at
	goto G
H:
	bl = F
	goto I
J:
	u = 0
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = K + (u - d)
	P = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(P) <= 3145727 {
		goto ad
	}
	bw = 1
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l1 + cf + P&262143<<(uint(bw)%32)
	p = int32(uint32(P)>>18) - 12
	q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l7)))
	if S == 0 {
		goto l
	}
	if p <= 0 {
		goto ae
	}
	if uint32(q) < uint32(l6) {
		goto af
	}
	V = z
	W = q
	X = p
	Y = S
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = Y
	A = V
	I = W
	f = X
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = I
	if 0 < f {
		goto ag
	}
ah:
	aW = bw
	goto i
ad:
	G = P - 2031616
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(y) {
		o = G
		R = y
		goto f
	}
	if G <= 65535 {
		goto ai
	}
	cd = int32(uint32(G)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cd)
	bm = G&1023 | -9216
	bn = 2
	bo = y + bn
	if uint32(l6) <= uint32(bo) {
		goto aj
	}
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(bm)
	bp = 4
	bq = 1
ak:
	br = bq
	bs = bp
	Q = -1
al:
	au = y + bs
	if l7 == 0 {
		o = Q
		R = au
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l7)))
	if H == 0 {
		o = Q
		R = au
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l8
	if br != 0 {
		goto am
	}
	bt = H + 4
an:
	*(*int32)(unsafe.Add(a, uint32(l7))) = bt
	o = Q
	R = au
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = R
	if 0 <= o {
		goto ao
	}
ap:
	goto R
ai:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(G)
	bp = 2
	bq = 0
	goto ak
aj:
	br = 0
	bs = bn
	Q = bm & 57343
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l8
	bt = H + 8
	goto an
ao:
	if l0 != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 15
	goto ap
aq:
	if uint32(o) <= 65535 {
		goto as
	}
	ce = o&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0)+118)) = uint16(ce)
	bu = int32(uint32(o)>>10) - 10304
	bv = 2
at:
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(bv)
	*(*uint16)(unsafe.Add(a, uint32(l0)+116)) = uint16(bu)
	goto ar
as:
	bu = o
	bv = 1
	goto at
af:
	aB = z
	aC = p
	aD = q
	aE = S
au:
	*(*int32)(unsafe.Add(a, uint32(aE))) = l8
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(ch)
	aF = aC - 1
	aG = aE + 4
	aH = 2
	U = aD + aH
	aI = aB + aH
	if uint32(aC) < uint32(aH) {
		V = aI
		W = U
		X = aF
		Y = aG
		goto e
	}
	if uint32(U) < uint32(l6) {
		aB = aI
		aC = aF
		aD = U
		aE = aG
		goto au
	}
	V = aI
	W = U
	X = aF
	Y = aG
	goto e
l:
	if p <= 0 {
		goto av
	}
	if uint32(l6) <= uint32(q) {
		goto aw
	}
	av = z
	aw = p
	ax = q
ax:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(cg)
	ay = aw - 1
	az = 2
	T = ax + az
	aA = av + az
	if uint32(aw) < uint32(az) {
		A = aA
		I = T
		f = ay
		goto c
	}
	if uint32(T) < uint32(l6) {
		av = aA
		aw = ay
		ax = T
		goto ax
	}
	A = aA
	I = T
	f = ay
	goto c
ae:
	V = z
	W = q
	X = p
	Y = S
	goto e
av:
	A = z
	I = q
	f = p
	goto c
aw:
	A = z
	I = q
	f = p
	goto c
ag:
	if l0 == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(f)
	bx = l0 + 116
	by = f & 7
	if by == 0 {
		goto ay
	}
	aJ = A
	bz = by
	aK = bx
az:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(ci)
	bA = 2
	bB = aK + bA
	bC = aJ + bA
	bD = bz - 1
	if bD != 0 {
		aJ = bC
		bz = bD
		aK = bB
		goto az
	}
	bE = bC
	bF = bB
	bG = f & -8
aA:
	if uint32(f) < 8 {
		goto m
	}
	g = bE
	bH = bG + 8
	h = bF
aB:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cj)
	bI = 2
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(g+bI))))
	*(*uint16)(unsafe.Add(a, uint32(h+bI))) = uint16(ck)
	bJ = 4
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(g+bJ))))
	*(*uint16)(unsafe.Add(a, uint32(h+bJ))) = uint16(cl)
	bK = 6
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g+bK))))
	*(*uint16)(unsafe.Add(a, uint32(h+bK))) = uint16(cm)
	Z = 8
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(g+Z))))
	*(*uint16)(unsafe.Add(a, uint32(h+Z))) = uint16(cn)
	bL = 10
	co = int32(*(*uint16)(unsafe.Add(a, uint32(g+bL))))
	*(*uint16)(unsafe.Add(a, uint32(h+bL))) = uint16(co)
	bM = 12
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(g+bM))))
	*(*uint16)(unsafe.Add(a, uint32(h+bM))) = uint16(cp)
	bN = 14
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(g+bN))))
	*(*uint16)(unsafe.Add(a, uint32(h+bN))) = uint16(cq)
	bO = 16
	bP = bH - Z
	if Z < bP {
		g = g + bO
		bH = bP
		h = h + bO
		goto aB
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 15
	goto ah
ay:
	bE = A
	bF = bx
	bG = f
	goto aA
L:
	bQ = d & 3
	bR = 0
	if 4 <= uint32(d) {
		goto aC
	}
	bT = J
	bU = bR
aD:
	bV = bQ
	aN = bT
	aO = l0 + bU + 222
aE:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cs)
	aP = 1
	bW = bV - aP
	if bW != 0 {
		bV = bW
		aN = aN + aP
		aO = aO + aP
		goto aE
	}
aF:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = d
	ab = ct
	goto M
aC:
	aM = bR
aG:
	bS = J + aM
	cr = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS+185))) = cr
	aa = aM + 4
	if d&2147483644 != aa {
		aM = aa
		goto aG
	}
	if bQ == 0 {
		goto aF
	}
	bT = J + aa
	bU = aa
	goto aD
N:
	aT = B
	ad = ab
	goto P
}
func Fn27342(m *base.Module, l0 int32) int32 {
	var h, f, c, i, a, j, k, b, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, e, z, A, B, C, D, E, g, F, G int32
	var H, I, J, K, L, M, N, O, P, Q, R, S, T, U int32
	h = 24
	f = int32(uint32(l0) >> (uint(h) % 32))
	c = 1
	i = f << (uint(c) % 32)
	a = 27
	j = i ^ l0>>31&a
	k = j ^ f
	b = 7
	l = k << (uint(c) % 32)
	n = int32(uint32(base.I32_extend8_s(k))>>(uint(b)%32))&a ^ l
	o = 16
	d = int32(uint32(l0) >> (uint(o) % 32))
	p = d << (uint(c) % 32)
	q = int32(uint32(base.I32_extend8_s(d))>>(uint(b)%32))&a ^ p
	r = q << (uint(c) % 32)
	s = r ^ int32(uint32(base.I32_extend8_s(p))>>(uint(b)%32))&a
	t = s ^ d
	u = l0 << (uint(c) % 32)
	v = u ^ int32(uint32(base.I32_extend8_s(l0))>>(uint(b)%32))&a
	w = v << (uint(c) % 32)
	x = w ^ int32(uint32(base.I32_extend8_s(u))>>(uint(b)%32))&a
	y = 8
	e = int32(uint32(l0) >> (uint(y) % 32))
	z = e << (uint(c) % 32)
	A = int32(uint32(base.I32_extend8_s(e))>>(uint(b)%32))&a ^ z
	B = A ^ e
	C = B << (uint(c) % 32)
	D = int32(uint32(base.I32_extend8_s(B))>>(uint(b)%32))&a ^ C
	E = D ^ e
	g = 255
	F = l0 ^ v
	G = F << (uint(c) % 32)
	H = int32(uint32(base.I32_extend8_s(F))>>(uint(b)%32))&a ^ G
	I = H ^ l0
	J = A << (uint(c) % 32)
	K = J ^ int32(uint32(base.I32_extend8_s(z))>>(uint(b)%32))&a
	L = K ^ e
	M = d ^ q
	N = M << (uint(c) % 32)
	O = int32(uint32(base.I32_extend8_s(M))>>(uint(b)%32))&a ^ N
	P = j << (uint(c) % 32)
	Q = P ^ int32(uint32(base.I32_extend8_s(i))>>(uint(b)%32))&a
	R = f ^ Q
	S = d ^ O
	T = l0 ^ x
	U = f ^ n
	return ((n^t)<<(uint(c)%32)^(int32(uint32(base.I32_extend8_s(l))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(w))>>(uint(b)%32))&a^x<<(uint(c)%32)))^int32(uint32(base.I32_extend8_s(t))>>(uint(b)%32))&a^E<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(E))>>(uint(b)%32))&a^l0^f^d)&g<<(uint(y)%32) | ((I^(L^O))<<(uint(c)%32)^(int32(uint32(base.I32_extend8_s(N))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(P))>>(uint(b)%32))&a^Q<<(uint(c)%32)))^int32(uint32(base.I32_extend8_s(L))>>(uint(b)%32))&a^int32(uint32(base.I32_extend8_s(I))>>(uint(b)%32))&a^f^d^e)&g | (int32(uint32(base.I32_extend8_s(J))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(G))>>(uint(b)%32))&a^R<<(uint(c)%32))^K<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(R))>>(uint(b)%32))&a^(H^S)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(S))>>(uint(b)%32))&a^l0^f^e)&g<<(uint(o)%32) | (int32(uint32(base.I32_extend8_s(C))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(r))>>(uint(b)%32))&a^(s^T)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(T))>>(uint(b)%32))&a)^(U^D)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(U))>>(uint(b)%32))&a^l0^d^e)<<(uint(h)%32)
}
func Fn27499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ei, b, H, ej, bE, cR, cS, ah, bF, cn, cT, cU, a2, a3, a4, a5 int32
	var a6, a7, a8, e, ek, el, c, cV, em, aL, h, i, j, bG, co, cW int32
	var en, ai, aj, k, l, n, cp, a9, I, eo, cX, ep, cY, ak, J, eq int32
	var cZ, er, c0, al, K, es, c1, et, c2, am, L, eu, c3, ev, c4, N int32
	var an, ew, c5, ex, c6, O, ao, ey, c7, ez, c8, P, ap, eA, c9, eB int32
	var da, Q, aq, eC, db, eD, dc, R, ar, eE, cq, eF, dd, S, as, eG int32
	var cr, eH, de, T, at, eI, cs, eJ, df, U, au, eK, ct, eL, dg, av int32
	var aM, eM, cu, eN, dh, aT, aY, eO, cv, eP, di, ba, bb, eQ, cw, eR int32
	var dj, dk, eS, dl, bH, o, p, q, bI, r, s, t, aN, bJ, aU, bK int32
	var bc, bL, bM, bd, bN, bO, be, bP, bQ, bf, bR, bS, bg, bT, bU, bh int32
	var bi, bV, cx, bj, eT, bW, eU, bX, eV, bY, eW, bZ, eX, eY, dm, eZ int32
	var e0, dn, e1, e2, do, e3, e4, dp, e5, e6, dq, e7, e8, dr, e9, fa int32
	var ds, fb, fc, dt, aw, b0, cy, du, dv, bk, bl, bm, bn, bo, bp, bq int32
	var f, fd, fe, d, dw, ff, aO, u, v, w, b1, cz, dx, fg, ax, ay int32
	var x, y, z, cA, br, V, fh, dy, fi, dz, az, W, fj, dA, fk, dB int32
	var aA, X, fl, dC, fm, dD, aB, Y, fn, dE, fo, dF, Z, aC, fp, dG int32
	var fq, dH, aa, aD, fr, dI, fs, dJ, ab, aE, ft, dK, fu, dL, ac, aF int32
	var fv, dM, fw, dN, ad, aG, fx, cB, fy, dO, ae, aH, fz, cC, fA, dP int32
	var af, aI, fB, cD, fC, dQ, ag, aJ, fD, cE, fE, dR, aK, aP, fF, cF int32
	var fG, dS, aV, aZ, fH, cG, fI, dT, bs, bt, fJ, cH, fK, dU, dV, fL int32
	var dW, b2, A, B, C, b3, D, E, F, aQ, b4, aW, b5, bu, b6, b7 int32
	var bv, b8, b9, bw, ca, cb, bx, cc, cd, by, ce, cf, bz, bA, cg, cI int32
	var bB, fM, ch, fN, ci, fO, cj, fP, ck, fQ, fR, dX, fS, fT, dY, fU int32
	var fV, dZ, fW, fX, d0, fY, fZ, d1, f0, f1, d2, f2, f3, d3, f4, f5 int32
	var cJ, G, aR, g, d4, cK, cL, d5, cM, cN, d6, cO, d7, cP, d8, cQ int32
	var f6, bC, a0, f7, cl, f8, f9, ga, d9, gb, bD, a1, gc, cm, gd, ge int32
	var gf, ea int32
	var gg, gh, gi, gj, aX, aS, eb, ec, ed, ee, ef, eg, eh, gk, gl, gm int64
	var gn int64
	ei = m.G0
	b = ei - 288
	m.G0 = b
	H = l0 + 40
	ej = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bE = int32(uint32(ej)>>3) & 63
	cR = H + bE
	if 56 <= uint32(bE) {
		cS = 64 - bE
		if cS != 0 {
			base.MemoryCopy(m, cR, int32(24455984), cS)
		} else {
		}
		ah = b + 256
		bF = 0
		for {
			cn = *(*int32)(unsafe.Add(a, uint32(H+bF)))
			cT = 8
			*(*int32)(unsafe.Add(a, uint32(b+bF))) = int32(uint32((cn^base.I32_rotr(cn, int32(16)))&-16711936)>>(uint(cT)%32)) ^ base.I32_rotr(cn, cT)
			cU = bF + 4
			if cU != 64 {
				bF = cU
				continue
			}
			break
			break
		}
		gg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(ah)+24)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(ah)+16)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = gi
		gj = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(ah))) = gj
		a2 = b + 276
		a3 = b + 280
		a4 = b + 272
		a5 = b + 284
		a6 = b + 268
		a7 = b + 260
		a8 = b + 264
		e = -192
		for {
			ek = *(*int32)(unsafe.Add(a, uint32(a5)))
			el = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
			c = b + e
			cV = c + 192
			em = *(*int32)(unsafe.Add(a, uint32(cV)))
			aL = *(*int32)(unsafe.Add(a, uint32(a4)))
			h = 26
			i = 21
			j = 7
			bG = *(*int32)(unsafe.Add(a, uint32(a2)))
			co = *(*int32)(unsafe.Add(a, uint32(a3)))
			cW = ek + (el + (em + (base.I32_rotl(aL, h) ^ base.I32_rotl(aL, i) ^ base.I32_rotl(aL, j))) + (aL&(bG^co) ^ co))
			en = *(*int32)(unsafe.Add(a, uint32(a6)))
			ai = cW + en
			*(*int32)(unsafe.Add(a, uint32(a6))) = ai
			aj = *(*int32)(unsafe.Add(a, uint32(ah)))
			k = 30
			l = 19
			n = 10
			cp = *(*int32)(unsafe.Add(a, uint32(a8)))
			a9 = *(*int32)(unsafe.Add(a, uint32(a7)))
			I = base.I32_rotl(aj, k) ^ base.I32_rotl(aj, l) ^ base.I32_rotl(aj, n) + cW + ((cp|a9)&aj | cp&a9)
			*(*int32)(unsafe.Add(a, uint32(a5))) = I
			eo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
			cX = c + 196
			ep = *(*int32)(unsafe.Add(a, uint32(cX)))
			cY = eo + (ep + (co + (bG ^ ai&(bG^aL)) + (base.I32_rotl(ai, h) ^ base.I32_rotl(ai, i) ^ base.I32_rotl(ai, j))))
			ak = cp + cY
			*(*int32)(unsafe.Add(a, uint32(a8))) = ak
			J = I&(aj|a9) | aj&a9 + cY + (base.I32_rotl(I, k) ^ base.I32_rotl(I, l) ^ base.I32_rotl(I, n))
			*(*int32)(unsafe.Add(a, uint32(a3))) = J
			eq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
			cZ = c + 200
			er = *(*int32)(unsafe.Add(a, uint32(cZ)))
			c0 = eq + (bG + er) + (aL ^ ak&(aL^ai)) + (base.I32_rotl(ak, h) ^ base.I32_rotl(ak, i) ^ base.I32_rotl(ak, j))
			al = a9 + c0
			*(*int32)(unsafe.Add(a, uint32(a7))) = al
			K = J&(I|aj) | I&aj + (base.I32_rotl(J, k) ^ base.I32_rotl(J, l) ^ base.I32_rotl(J, n)) + c0
			*(*int32)(unsafe.Add(a, uint32(a2))) = K
			es = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
			c1 = c + 204
			et = *(*int32)(unsafe.Add(a, uint32(c1)))
			c2 = es + (aL + et) + (al&(ak^ai) ^ ai) + (base.I32_rotl(al, h) ^ base.I32_rotl(al, i) ^ base.I32_rotl(al, j))
			am = aj + c2
			*(*int32)(unsafe.Add(a, uint32(ah))) = am
			L = K&(I|J) | I&J + (base.I32_rotl(K, k) ^ base.I32_rotl(K, l) ^ base.I32_rotl(K, n)) + c2
			*(*int32)(unsafe.Add(a, uint32(a4))) = L
			eu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
			c3 = c + 208
			ev = *(*int32)(unsafe.Add(a, uint32(c3)))
			c4 = eu + (ev + ai) + (am&(ak^al) ^ ak) + (base.I32_rotl(am, h) ^ base.I32_rotl(am, i) ^ base.I32_rotl(am, j))
			N = c4 + (L&(K|J) | K&J + (base.I32_rotl(L, k) ^ base.I32_rotl(L, l) ^ base.I32_rotl(L, n)))
			*(*int32)(unsafe.Add(a, uint32(a6))) = N
			an = I + c4
			*(*int32)(unsafe.Add(a, uint32(a5))) = an
			ew = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
			c5 = c + 212
			ex = *(*int32)(unsafe.Add(a, uint32(c5)))
			c6 = ew + (ex + ak) + (an&(am^al) ^ al) + (base.I32_rotl(an, h) ^ base.I32_rotl(an, i) ^ base.I32_rotl(an, j))
			O = c6 + (N&(K|L) | K&L + (base.I32_rotl(N, k) ^ base.I32_rotl(N, l) ^ base.I32_rotl(N, n)))
			*(*int32)(unsafe.Add(a, uint32(a8))) = O
			ao = c6 + J
			*(*int32)(unsafe.Add(a, uint32(a3))) = ao
			ey = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
			c7 = c + 216
			ez = *(*int32)(unsafe.Add(a, uint32(c7)))
			c8 = ey + (ez + al) + (ao&(am^an) ^ am) + (base.I32_rotl(ao, h) ^ base.I32_rotl(ao, i) ^ base.I32_rotl(ao, j))
			P = c8 + (O&(L|N) | L&N + (base.I32_rotl(O, k) ^ base.I32_rotl(O, l) ^ base.I32_rotl(O, n)))
			*(*int32)(unsafe.Add(a, uint32(a7))) = P
			ap = K + c8
			*(*int32)(unsafe.Add(a, uint32(a2))) = ap
			eA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
			c9 = c + 220
			eB = *(*int32)(unsafe.Add(a, uint32(c9)))
			da = eA + (eB + am) + (ap&(ao^an) ^ an) + (base.I32_rotl(ap, h) ^ base.I32_rotl(ap, i) ^ base.I32_rotl(ap, j))
			Q = da + (P&(O|N) | O&N + (base.I32_rotl(P, k) ^ base.I32_rotl(P, l) ^ base.I32_rotl(P, n)))
			*(*int32)(unsafe.Add(a, uint32(ah))) = Q
			aq = L + da
			*(*int32)(unsafe.Add(a, uint32(a4))) = aq
			eC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
			db = c + 224
			eD = *(*int32)(unsafe.Add(a, uint32(db)))
			dc = eC + (eD + an) + (aq&(ao^ap) ^ ao) + (base.I32_rotl(aq, h) ^ base.I32_rotl(aq, i) ^ base.I32_rotl(aq, j))
			R = dc + (Q&(O|P) | O&P + (base.I32_rotl(Q, k) ^ base.I32_rotl(Q, l) ^ base.I32_rotl(Q, n)))
			*(*int32)(unsafe.Add(a, uint32(a5))) = R
			ar = N + dc
			*(*int32)(unsafe.Add(a, uint32(a6))) = ar
			eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
			cq = c + 228
			eF = *(*int32)(unsafe.Add(a, uint32(cq)))
			dd = eE + (eF + ao) + (ar&(aq^ap) ^ ap) + (base.I32_rotl(ar, h) ^ base.I32_rotl(ar, i) ^ base.I32_rotl(ar, j))
			S = dd + (R&(Q|P) | Q&P + (base.I32_rotl(R, k) ^ base.I32_rotl(R, l) ^ base.I32_rotl(R, n)))
			*(*int32)(unsafe.Add(a, uint32(a3))) = S
			as = O + dd
			*(*int32)(unsafe.Add(a, uint32(a8))) = as
			eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
			cr = c + 232
			eH = *(*int32)(unsafe.Add(a, uint32(cr)))
			de = eG + (ap + eH) + (as&(aq^ar) ^ aq) + (base.I32_rotl(as, h) ^ base.I32_rotl(as, i) ^ base.I32_rotl(as, j))
			T = de + (S&(Q|R) | Q&R + (base.I32_rotl(S, k) ^ base.I32_rotl(S, l) ^ base.I32_rotl(S, n)))
			*(*int32)(unsafe.Add(a, uint32(a2))) = T
			at = P + de
			*(*int32)(unsafe.Add(a, uint32(a7))) = at
			eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
			cs = c + 236
			eJ = *(*int32)(unsafe.Add(a, uint32(cs)))
			df = eI + eJ + aq + (at&(as^ar) ^ ar) + (base.I32_rotl(at, h) ^ base.I32_rotl(at, i) ^ base.I32_rotl(at, j))
			U = df + (T&(R|S) | R&S + (base.I32_rotl(T, k) ^ base.I32_rotl(T, l) ^ base.I32_rotl(T, n)))
			*(*int32)(unsafe.Add(a, uint32(a4))) = U
			au = Q + df
			*(*int32)(unsafe.Add(a, uint32(ah))) = au
			eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
			ct = c + 240
			eL = *(*int32)(unsafe.Add(a, uint32(ct)))
			dg = eK + eL + ar + (au&(as^at) ^ as) + (base.I32_rotl(au, h) ^ base.I32_rotl(au, i) ^ base.I32_rotl(au, j))
			av = dg + (U&(T|S) | T&S + (base.I32_rotl(U, k) ^ base.I32_rotl(U, l) ^ base.I32_rotl(U, n)))
			*(*int32)(unsafe.Add(a, uint32(a6))) = av
			aM = R + dg
			*(*int32)(unsafe.Add(a, uint32(a5))) = aM
			eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
			cu = c + 244
			eN = *(*int32)(unsafe.Add(a, uint32(cu)))
			dh = eM + eN + as + (aM&(au^at) ^ at) + (base.I32_rotl(aM, h) ^ base.I32_rotl(aM, i) ^ base.I32_rotl(aM, j))
			aT = dh + (av&(T|U) | T&U + (base.I32_rotl(av, k) ^ base.I32_rotl(av, l) ^ base.I32_rotl(av, n)))
			*(*int32)(unsafe.Add(a, uint32(a8))) = aT
			aY = S + dh
			*(*int32)(unsafe.Add(a, uint32(a3))) = aY
			eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
			cv = c + 248
			eP = *(*int32)(unsafe.Add(a, uint32(cv)))
			di = eO + eP + at + (aY&(au^aM) ^ au) + (base.I32_rotl(aY, h) ^ base.I32_rotl(aY, i) ^ base.I32_rotl(aY, j))
			ba = di + (aT&(av|U) | av&U + (base.I32_rotl(aT, k) ^ base.I32_rotl(aT, l) ^ base.I32_rotl(aT, n)))
			*(*int32)(unsafe.Add(a, uint32(a7))) = ba
			bb = T + di
			*(*int32)(unsafe.Add(a, uint32(a2))) = bb
			eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
			cw = c + 252
			eR = *(*int32)(unsafe.Add(a, uint32(cw)))
			dj = eQ + eR + au + (bb&(aM^aY) ^ aM) + (base.I32_rotl(bb, h) ^ base.I32_rotl(bb, i) ^ base.I32_rotl(bb, j))
			dk = dj + (ba&(aT|av) | aT&av + (base.I32_rotl(ba, k) ^ base.I32_rotl(ba, l) ^ base.I32_rotl(ba, n)))
			*(*int32)(unsafe.Add(a, uint32(ah))) = dk
			*(*int32)(unsafe.Add(a, uint32(a4))) = U + dj
			if e != 0 {
				eS = *(*int32)(unsafe.Add(a, uint32(cV)))
				dl = *(*int32)(unsafe.Add(a, uint32(cq)))
				bH = *(*int32)(unsafe.Add(a, uint32(cv)))
				o = 15
				p = 13
				q = 10
				bI = *(*int32)(unsafe.Add(a, uint32(cX)))
				r = 25
				s = 14
				t = 3
				aN = eS + (dl + (base.I32_rotl(bH, o) ^ base.I32_rotl(bH, p) ^ int32(uint32(bH)>>(uint(q)%32)))) + (base.I32_rotl(bI, r) ^ base.I32_rotl(bI, s) ^ int32(uint32(bI)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+256))) = aN
				bJ = *(*int32)(unsafe.Add(a, uint32(cr)))
				aU = *(*int32)(unsafe.Add(a, uint32(cw)))
				bK = *(*int32)(unsafe.Add(a, uint32(cZ)))
				bc = bI + bJ + (base.I32_rotl(aU, o) ^ base.I32_rotl(aU, p) ^ int32(uint32(aU)>>(uint(q)%32))) + (base.I32_rotl(bK, r) ^ base.I32_rotl(bK, s) ^ int32(uint32(bK)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+260))) = bc
				bL = *(*int32)(unsafe.Add(a, uint32(cs)))
				bM = *(*int32)(unsafe.Add(a, uint32(c1)))
				bd = bK + (bL + (base.I32_rotl(aN, o) ^ base.I32_rotl(aN, p) ^ int32(uint32(aN)>>(uint(q)%32)))) + (base.I32_rotl(bM, r) ^ base.I32_rotl(bM, s) ^ int32(uint32(bM)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+264))) = bd
				bN = *(*int32)(unsafe.Add(a, uint32(ct)))
				bO = *(*int32)(unsafe.Add(a, uint32(c3)))
				be = bM + (bN + (base.I32_rotl(bc, o) ^ base.I32_rotl(bc, p) ^ int32(uint32(bc)>>(uint(q)%32)))) + (base.I32_rotl(bO, r) ^ base.I32_rotl(bO, s) ^ int32(uint32(bO)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+268))) = be
				bP = *(*int32)(unsafe.Add(a, uint32(cu)))
				bQ = *(*int32)(unsafe.Add(a, uint32(c5)))
				bf = bO + (bP + (base.I32_rotl(bd, o) ^ base.I32_rotl(bd, p) ^ int32(uint32(bd)>>(uint(q)%32)))) + (base.I32_rotl(bQ, r) ^ base.I32_rotl(bQ, s) ^ int32(uint32(bQ)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+272))) = bf
				bR = *(*int32)(unsafe.Add(a, uint32(cv)))
				bS = *(*int32)(unsafe.Add(a, uint32(c7)))
				bg = bQ + (bR + (base.I32_rotl(be, o) ^ base.I32_rotl(be, p) ^ int32(uint32(be)>>(uint(q)%32)))) + (base.I32_rotl(bS, r) ^ base.I32_rotl(bS, s) ^ int32(uint32(bS)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+276))) = bg
				bT = *(*int32)(unsafe.Add(a, uint32(c9)))
				bU = *(*int32)(unsafe.Add(a, uint32(db)))
				bh = bT + aN + (base.I32_rotl(bg, o) ^ base.I32_rotl(bg, p) ^ int32(uint32(bg)>>(uint(q)%32))) + (base.I32_rotl(bU, r) ^ base.I32_rotl(bU, s) ^ int32(uint32(bU)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+284))) = bh
				bi = bS + (aU + (base.I32_rotl(bf, o) ^ base.I32_rotl(bf, p) ^ int32(uint32(bf)>>(uint(q)%32)))) + (base.I32_rotl(bT, r) ^ base.I32_rotl(bT, s) ^ int32(uint32(bT)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+280))) = bi
				bV = dl + (base.I32_rotl(bJ, r) ^ base.I32_rotl(bJ, s) ^ int32(uint32(bJ)>>(uint(t)%32))) + bd + (base.I32_rotl(bh, o) ^ base.I32_rotl(bh, p) ^ int32(uint32(bh)>>(uint(q)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+292))) = bV
				cx = *(*int32)(unsafe.Add(a, uint32(cq)))
				bj = bc + bU + (base.I32_rotl(bi, o) ^ base.I32_rotl(bi, p) ^ int32(uint32(bi)>>(uint(q)%32))) + (base.I32_rotl(cx, r) ^ base.I32_rotl(cx, s) ^ int32(uint32(cx)>>(uint(t)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+288))) = bj
				eT = *(*int32)(unsafe.Add(a, uint32(cs)))
				bW = eT + (bf + (base.I32_rotl(bN, r) ^ base.I32_rotl(bN, s) ^ int32(uint32(bN)>>(uint(t)%32)))) + (base.I32_rotl(bV, o) ^ base.I32_rotl(bV, p) ^ int32(uint32(bV)>>(uint(q)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+300))) = bW
				eU = *(*int32)(unsafe.Add(a, uint32(cr)))
				bX = eU + (be + (base.I32_rotl(bL, r) ^ base.I32_rotl(bL, s) ^ int32(uint32(bL)>>(uint(t)%32)))) + (base.I32_rotl(bj, o) ^ base.I32_rotl(bj, p) ^ int32(uint32(bj)>>(uint(q)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+296))) = bX
				eV = *(*int32)(unsafe.Add(a, uint32(ct)))
				bY = eV + (bg + (base.I32_rotl(bP, r) ^ base.I32_rotl(bP, s) ^ int32(uint32(bP)>>(uint(t)%32)))) + (base.I32_rotl(bX, o) ^ base.I32_rotl(bX, p) ^ int32(uint32(bX)>>(uint(q)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+304))) = bY
				eW = *(*int32)(unsafe.Add(a, uint32(cu)))
				bZ = eW + (bi + (base.I32_rotl(bR, r) ^ base.I32_rotl(bR, s) ^ int32(uint32(bR)>>(uint(t)%32)))) + (base.I32_rotl(bW, o) ^ base.I32_rotl(bW, p) ^ int32(uint32(bW)>>(uint(q)%32)))
				*(*int32)(unsafe.Add(a, uint32(c+308))) = bZ
				*(*int32)(unsafe.Add(a, uint32(c+312))) = bH + (base.I32_rotl(aU, r) ^ base.I32_rotl(aU, s) ^ int32(uint32(aU)>>(uint(t)%32))) + bh + (base.I32_rotl(bY, o) ^ base.I32_rotl(bY, p) ^ int32(uint32(bY)>>(uint(q)%32)))
				eX = *(*int32)(unsafe.Add(a, uint32(cw)))
				*(*int32)(unsafe.Add(a, uint32(c+316))) = eX + (bj + (base.I32_rotl(aN, r) ^ base.I32_rotl(aN, s) ^ int32(uint32(aN)>>(uint(t)%32)))) + (base.I32_rotl(bZ, o) ^ base.I32_rotl(bZ, p) ^ int32(uint32(bZ)>>(uint(q)%32)))
				e = e - -64
				continue
			}
			break
			break
		}
		eY = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = eY + dk
		dm = l0 + 4
		eZ = *(*int32)(unsafe.Add(a, uint32(dm)))
		e0 = *(*int32)(unsafe.Add(a, uint32(b+260)))
		*(*int32)(unsafe.Add(a, uint32(dm))) = eZ + e0
		dn = l0 + 8
		e1 = *(*int32)(unsafe.Add(a, uint32(dn)))
		e2 = *(*int32)(unsafe.Add(a, uint32(b+264)))
		*(*int32)(unsafe.Add(a, uint32(dn))) = e1 + e2
		do = l0 + 12
		e3 = *(*int32)(unsafe.Add(a, uint32(do)))
		e4 = *(*int32)(unsafe.Add(a, uint32(b+268)))
		*(*int32)(unsafe.Add(a, uint32(do))) = e3 + e4
		dp = l0 + 16
		e5 = *(*int32)(unsafe.Add(a, uint32(dp)))
		e6 = *(*int32)(unsafe.Add(a, uint32(b+272)))
		*(*int32)(unsafe.Add(a, uint32(dp))) = e5 + e6
		dq = l0 + 20
		e7 = *(*int32)(unsafe.Add(a, uint32(dq)))
		e8 = *(*int32)(unsafe.Add(a, uint32(b+276)))
		*(*int32)(unsafe.Add(a, uint32(dq))) = e7 + e8
		dr = l0 + 24
		e9 = *(*int32)(unsafe.Add(a, uint32(dr)))
		fa = *(*int32)(unsafe.Add(a, uint32(b+280)))
		*(*int32)(unsafe.Add(a, uint32(dr))) = e9 + fa
		ds = l0 + 28
		fb = *(*int32)(unsafe.Add(a, uint32(ds)))
		fc = *(*int32)(unsafe.Add(a, uint32(b+284)))
		*(*int32)(unsafe.Add(a, uint32(ds))) = fb + fc
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(H)+48)) = aX
		*(*int64)(unsafe.Add(a, uint32(H)+40)) = aX
		*(*int64)(unsafe.Add(a, uint32(H)+32)) = aX
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = aX
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = aX
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = aX
		*(*int64)(unsafe.Add(a, uint32(H))) = aX
	} else {
		dt = 56 - bE
		if dt == 0 {
		} else {
			base.MemoryCopy(m, cR, int32(24455984), dt)
		}
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	eb = 56
	ec = 65280
	ed = 40
	ee = 16711680
	ef = 24
	eg = 4278190080
	eh = 8
	*(*int64)(unsafe.Add(a, uint32(l0+96))) = aS<<(uint(eb)%64) | aS&ec<<(uint(ed)%64) | (aS&ee<<(uint(ef)%64) | aS&eg<<(uint(eh)%64)) | (int64(uint64(aS)>>(uint(eh)%64))&eg | int64(uint64(aS)>>(uint(ef)%64))&ee | (int64(uint64(aS)>>(uint(ed)%64))&ec | int64(uint64(aS)>>(uint(eb)%64))))
	aw = b + 256
	b0 = 0
	for {
		cy = *(*int32)(unsafe.Add(a, uint32(H+b0)))
		du = 8
		*(*int32)(unsafe.Add(a, uint32(b+b0))) = int32(uint32((cy^base.I32_rotr(cy, int32(16)))&-16711936)>>(uint(du)%32)) ^ base.I32_rotr(cy, du)
		dv = b0 + 4
		if dv != 64 {
			b0 = dv
			continue
		}
		break
		break
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = gn
	bk = b + 276
	bl = b + 280
	bm = b + 272
	bn = b + 284
	bo = b + 268
	bp = b + 260
	bq = b + 264
	f = -192
	for {
		fd = *(*int32)(unsafe.Add(a, uint32(bn)))
		fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
		d = b + f
		dw = d + 192
		ff = *(*int32)(unsafe.Add(a, uint32(dw)))
		aO = *(*int32)(unsafe.Add(a, uint32(bm)))
		u = 26
		v = 21
		w = 7
		b1 = *(*int32)(unsafe.Add(a, uint32(bk)))
		cz = *(*int32)(unsafe.Add(a, uint32(bl)))
		dx = fd + (fe + (ff + (base.I32_rotl(aO, u) ^ base.I32_rotl(aO, v) ^ base.I32_rotl(aO, w))) + (aO&(b1^cz) ^ cz))
		fg = *(*int32)(unsafe.Add(a, uint32(bo)))
		ax = dx + fg
		*(*int32)(unsafe.Add(a, uint32(bo))) = ax
		ay = *(*int32)(unsafe.Add(a, uint32(aw)))
		x = 30
		y = 19
		z = 10
		cA = *(*int32)(unsafe.Add(a, uint32(bq)))
		br = *(*int32)(unsafe.Add(a, uint32(bp)))
		V = base.I32_rotl(ay, x) ^ base.I32_rotl(ay, y) ^ base.I32_rotl(ay, z) + dx + ((cA|br)&ay | cA&br)
		*(*int32)(unsafe.Add(a, uint32(bn))) = V
		fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
		dy = d + 196
		fi = *(*int32)(unsafe.Add(a, uint32(dy)))
		dz = fh + (fi + (cz + (b1 ^ ax&(b1^aO)) + (base.I32_rotl(ax, u) ^ base.I32_rotl(ax, v) ^ base.I32_rotl(ax, w))))
		az = cA + dz
		*(*int32)(unsafe.Add(a, uint32(bq))) = az
		W = V&(ay|br) | ay&br + dz + (base.I32_rotl(V, x) ^ base.I32_rotl(V, y) ^ base.I32_rotl(V, z))
		*(*int32)(unsafe.Add(a, uint32(bl))) = W
		fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
		dA = d + 200
		fk = *(*int32)(unsafe.Add(a, uint32(dA)))
		dB = fj + (b1 + fk) + (aO ^ az&(aO^ax)) + (base.I32_rotl(az, u) ^ base.I32_rotl(az, v) ^ base.I32_rotl(az, w))
		aA = br + dB
		*(*int32)(unsafe.Add(a, uint32(bp))) = aA
		X = W&(V|ay) | V&ay + (base.I32_rotl(W, x) ^ base.I32_rotl(W, y) ^ base.I32_rotl(W, z)) + dB
		*(*int32)(unsafe.Add(a, uint32(bk))) = X
		fl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
		dC = d + 204
		fm = *(*int32)(unsafe.Add(a, uint32(dC)))
		dD = fl + (aO + fm) + (aA&(az^ax) ^ ax) + (base.I32_rotl(aA, u) ^ base.I32_rotl(aA, v) ^ base.I32_rotl(aA, w))
		aB = ay + dD
		*(*int32)(unsafe.Add(a, uint32(aw))) = aB
		Y = X&(V|W) | V&W + (base.I32_rotl(X, x) ^ base.I32_rotl(X, y) ^ base.I32_rotl(X, z)) + dD
		*(*int32)(unsafe.Add(a, uint32(bm))) = Y
		fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
		dE = d + 208
		fo = *(*int32)(unsafe.Add(a, uint32(dE)))
		dF = fn + (fo + ax) + (aB&(az^aA) ^ az) + (base.I32_rotl(aB, u) ^ base.I32_rotl(aB, v) ^ base.I32_rotl(aB, w))
		Z = dF + (Y&(X|W) | X&W + (base.I32_rotl(Y, x) ^ base.I32_rotl(Y, y) ^ base.I32_rotl(Y, z)))
		*(*int32)(unsafe.Add(a, uint32(bo))) = Z
		aC = V + dF
		*(*int32)(unsafe.Add(a, uint32(bn))) = aC
		fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
		dG = d + 212
		fq = *(*int32)(unsafe.Add(a, uint32(dG)))
		dH = fp + (fq + az) + (aC&(aB^aA) ^ aA) + (base.I32_rotl(aC, u) ^ base.I32_rotl(aC, v) ^ base.I32_rotl(aC, w))
		aa = dH + (Z&(X|Y) | X&Y + (base.I32_rotl(Z, x) ^ base.I32_rotl(Z, y) ^ base.I32_rotl(Z, z)))
		*(*int32)(unsafe.Add(a, uint32(bq))) = aa
		aD = dH + W
		*(*int32)(unsafe.Add(a, uint32(bl))) = aD
		fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
		dI = d + 216
		fs = *(*int32)(unsafe.Add(a, uint32(dI)))
		dJ = fr + (fs + aA) + (aD&(aB^aC) ^ aB) + (base.I32_rotl(aD, u) ^ base.I32_rotl(aD, v) ^ base.I32_rotl(aD, w))
		ab = dJ + (aa&(Y|Z) | Y&Z + (base.I32_rotl(aa, x) ^ base.I32_rotl(aa, y) ^ base.I32_rotl(aa, z)))
		*(*int32)(unsafe.Add(a, uint32(bp))) = ab
		aE = X + dJ
		*(*int32)(unsafe.Add(a, uint32(bk))) = aE
		ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
		dK = d + 220
		fu = *(*int32)(unsafe.Add(a, uint32(dK)))
		dL = ft + (fu + aB) + (aE&(aD^aC) ^ aC) + (base.I32_rotl(aE, u) ^ base.I32_rotl(aE, v) ^ base.I32_rotl(aE, w))
		ac = dL + (ab&(aa|Z) | aa&Z + (base.I32_rotl(ab, x) ^ base.I32_rotl(ab, y) ^ base.I32_rotl(ab, z)))
		*(*int32)(unsafe.Add(a, uint32(aw))) = ac
		aF = Y + dL
		*(*int32)(unsafe.Add(a, uint32(bm))) = aF
		fv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
		dM = d + 224
		fw = *(*int32)(unsafe.Add(a, uint32(dM)))
		dN = fv + (fw + aC) + (aF&(aD^aE) ^ aD) + (base.I32_rotl(aF, u) ^ base.I32_rotl(aF, v) ^ base.I32_rotl(aF, w))
		ad = dN + (ac&(aa|ab) | aa&ab + (base.I32_rotl(ac, x) ^ base.I32_rotl(ac, y) ^ base.I32_rotl(ac, z)))
		*(*int32)(unsafe.Add(a, uint32(bn))) = ad
		aG = Z + dN
		*(*int32)(unsafe.Add(a, uint32(bo))) = aG
		fx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
		cB = d + 228
		fy = *(*int32)(unsafe.Add(a, uint32(cB)))
		dO = fx + (fy + aD) + (aG&(aF^aE) ^ aE) + (base.I32_rotl(aG, u) ^ base.I32_rotl(aG, v) ^ base.I32_rotl(aG, w))
		ae = dO + (ad&(ac|ab) | ac&ab + (base.I32_rotl(ad, x) ^ base.I32_rotl(ad, y) ^ base.I32_rotl(ad, z)))
		*(*int32)(unsafe.Add(a, uint32(bl))) = ae
		aH = aa + dO
		*(*int32)(unsafe.Add(a, uint32(bq))) = aH
		fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
		cC = d + 232
		fA = *(*int32)(unsafe.Add(a, uint32(cC)))
		dP = fz + (aE + fA) + (aH&(aF^aG) ^ aF) + (base.I32_rotl(aH, u) ^ base.I32_rotl(aH, v) ^ base.I32_rotl(aH, w))
		af = dP + (ae&(ac|ad) | ac&ad + (base.I32_rotl(ae, x) ^ base.I32_rotl(ae, y) ^ base.I32_rotl(ae, z)))
		*(*int32)(unsafe.Add(a, uint32(bk))) = af
		aI = ab + dP
		*(*int32)(unsafe.Add(a, uint32(bp))) = aI
		fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
		cD = d + 236
		fC = *(*int32)(unsafe.Add(a, uint32(cD)))
		dQ = fB + fC + aF + (aI&(aH^aG) ^ aG) + (base.I32_rotl(aI, u) ^ base.I32_rotl(aI, v) ^ base.I32_rotl(aI, w))
		ag = dQ + (af&(ad|ae) | ad&ae + (base.I32_rotl(af, x) ^ base.I32_rotl(af, y) ^ base.I32_rotl(af, z)))
		*(*int32)(unsafe.Add(a, uint32(bm))) = ag
		aJ = ac + dQ
		*(*int32)(unsafe.Add(a, uint32(aw))) = aJ
		fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
		cE = d + 240
		fE = *(*int32)(unsafe.Add(a, uint32(cE)))
		dR = fD + fE + aG + (aJ&(aH^aI) ^ aH) + (base.I32_rotl(aJ, u) ^ base.I32_rotl(aJ, v) ^ base.I32_rotl(aJ, w))
		aK = dR + (ag&(af|ae) | af&ae + (base.I32_rotl(ag, x) ^ base.I32_rotl(ag, y) ^ base.I32_rotl(ag, z)))
		*(*int32)(unsafe.Add(a, uint32(bo))) = aK
		aP = ad + dR
		*(*int32)(unsafe.Add(a, uint32(bn))) = aP
		fF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
		cF = d + 244
		fG = *(*int32)(unsafe.Add(a, uint32(cF)))
		dS = fF + fG + aH + (aP&(aJ^aI) ^ aI) + (base.I32_rotl(aP, u) ^ base.I32_rotl(aP, v) ^ base.I32_rotl(aP, w))
		aV = dS + (aK&(af|ag) | af&ag + (base.I32_rotl(aK, x) ^ base.I32_rotl(aK, y) ^ base.I32_rotl(aK, z)))
		*(*int32)(unsafe.Add(a, uint32(bq))) = aV
		aZ = ae + dS
		*(*int32)(unsafe.Add(a, uint32(bl))) = aZ
		fH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
		cG = d + 248
		fI = *(*int32)(unsafe.Add(a, uint32(cG)))
		dT = fH + fI + aI + (aZ&(aJ^aP) ^ aJ) + (base.I32_rotl(aZ, u) ^ base.I32_rotl(aZ, v) ^ base.I32_rotl(aZ, w))
		bs = dT + (aV&(aK|ag) | aK&ag + (base.I32_rotl(aV, x) ^ base.I32_rotl(aV, y) ^ base.I32_rotl(aV, z)))
		*(*int32)(unsafe.Add(a, uint32(bp))) = bs
		bt = af + dT
		*(*int32)(unsafe.Add(a, uint32(bk))) = bt
		fJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
		cH = d + 252
		fK = *(*int32)(unsafe.Add(a, uint32(cH)))
		dU = fJ + fK + aJ + (bt&(aP^aZ) ^ aP) + (base.I32_rotl(bt, u) ^ base.I32_rotl(bt, v) ^ base.I32_rotl(bt, w))
		dV = dU + (bs&(aV|aK) | aV&aK + (base.I32_rotl(bs, x) ^ base.I32_rotl(bs, y) ^ base.I32_rotl(bs, z)))
		*(*int32)(unsafe.Add(a, uint32(aw))) = dV
		*(*int32)(unsafe.Add(a, uint32(bm))) = ag + dU
		if f != 0 {
			fL = *(*int32)(unsafe.Add(a, uint32(dw)))
			dW = *(*int32)(unsafe.Add(a, uint32(cB)))
			b2 = *(*int32)(unsafe.Add(a, uint32(cG)))
			A = 15
			B = 13
			C = 10
			b3 = *(*int32)(unsafe.Add(a, uint32(dy)))
			D = 25
			E = 14
			F = 3
			aQ = fL + (dW + (base.I32_rotl(b2, A) ^ base.I32_rotl(b2, B) ^ int32(uint32(b2)>>(uint(C)%32)))) + (base.I32_rotl(b3, D) ^ base.I32_rotl(b3, E) ^ int32(uint32(b3)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+256))) = aQ
			b4 = *(*int32)(unsafe.Add(a, uint32(cC)))
			aW = *(*int32)(unsafe.Add(a, uint32(cH)))
			b5 = *(*int32)(unsafe.Add(a, uint32(dA)))
			bu = b3 + b4 + (base.I32_rotl(aW, A) ^ base.I32_rotl(aW, B) ^ int32(uint32(aW)>>(uint(C)%32))) + (base.I32_rotl(b5, D) ^ base.I32_rotl(b5, E) ^ int32(uint32(b5)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+260))) = bu
			b6 = *(*int32)(unsafe.Add(a, uint32(cD)))
			b7 = *(*int32)(unsafe.Add(a, uint32(dC)))
			bv = b5 + (b6 + (base.I32_rotl(aQ, A) ^ base.I32_rotl(aQ, B) ^ int32(uint32(aQ)>>(uint(C)%32)))) + (base.I32_rotl(b7, D) ^ base.I32_rotl(b7, E) ^ int32(uint32(b7)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+264))) = bv
			b8 = *(*int32)(unsafe.Add(a, uint32(cE)))
			b9 = *(*int32)(unsafe.Add(a, uint32(dE)))
			bw = b7 + (b8 + (base.I32_rotl(bu, A) ^ base.I32_rotl(bu, B) ^ int32(uint32(bu)>>(uint(C)%32)))) + (base.I32_rotl(b9, D) ^ base.I32_rotl(b9, E) ^ int32(uint32(b9)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+268))) = bw
			ca = *(*int32)(unsafe.Add(a, uint32(cF)))
			cb = *(*int32)(unsafe.Add(a, uint32(dG)))
			bx = b9 + (ca + (base.I32_rotl(bv, A) ^ base.I32_rotl(bv, B) ^ int32(uint32(bv)>>(uint(C)%32)))) + (base.I32_rotl(cb, D) ^ base.I32_rotl(cb, E) ^ int32(uint32(cb)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+272))) = bx
			cc = *(*int32)(unsafe.Add(a, uint32(cG)))
			cd = *(*int32)(unsafe.Add(a, uint32(dI)))
			by = cb + (cc + (base.I32_rotl(bw, A) ^ base.I32_rotl(bw, B) ^ int32(uint32(bw)>>(uint(C)%32)))) + (base.I32_rotl(cd, D) ^ base.I32_rotl(cd, E) ^ int32(uint32(cd)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+276))) = by
			ce = *(*int32)(unsafe.Add(a, uint32(dK)))
			cf = *(*int32)(unsafe.Add(a, uint32(dM)))
			bz = ce + aQ + (base.I32_rotl(by, A) ^ base.I32_rotl(by, B) ^ int32(uint32(by)>>(uint(C)%32))) + (base.I32_rotl(cf, D) ^ base.I32_rotl(cf, E) ^ int32(uint32(cf)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+284))) = bz
			bA = cd + (aW + (base.I32_rotl(bx, A) ^ base.I32_rotl(bx, B) ^ int32(uint32(bx)>>(uint(C)%32)))) + (base.I32_rotl(ce, D) ^ base.I32_rotl(ce, E) ^ int32(uint32(ce)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+280))) = bA
			cg = dW + (base.I32_rotl(b4, D) ^ base.I32_rotl(b4, E) ^ int32(uint32(b4)>>(uint(F)%32))) + bv + (base.I32_rotl(bz, A) ^ base.I32_rotl(bz, B) ^ int32(uint32(bz)>>(uint(C)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+292))) = cg
			cI = *(*int32)(unsafe.Add(a, uint32(cB)))
			bB = bu + cf + (base.I32_rotl(bA, A) ^ base.I32_rotl(bA, B) ^ int32(uint32(bA)>>(uint(C)%32))) + (base.I32_rotl(cI, D) ^ base.I32_rotl(cI, E) ^ int32(uint32(cI)>>(uint(F)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+288))) = bB
			fM = *(*int32)(unsafe.Add(a, uint32(cD)))
			ch = fM + (bx + (base.I32_rotl(b8, D) ^ base.I32_rotl(b8, E) ^ int32(uint32(b8)>>(uint(F)%32)))) + (base.I32_rotl(cg, A) ^ base.I32_rotl(cg, B) ^ int32(uint32(cg)>>(uint(C)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+300))) = ch
			fN = *(*int32)(unsafe.Add(a, uint32(cC)))
			ci = fN + (bw + (base.I32_rotl(b6, D) ^ base.I32_rotl(b6, E) ^ int32(uint32(b6)>>(uint(F)%32)))) + (base.I32_rotl(bB, A) ^ base.I32_rotl(bB, B) ^ int32(uint32(bB)>>(uint(C)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+296))) = ci
			fO = *(*int32)(unsafe.Add(a, uint32(cE)))
			cj = fO + (by + (base.I32_rotl(ca, D) ^ base.I32_rotl(ca, E) ^ int32(uint32(ca)>>(uint(F)%32)))) + (base.I32_rotl(ci, A) ^ base.I32_rotl(ci, B) ^ int32(uint32(ci)>>(uint(C)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+304))) = cj
			fP = *(*int32)(unsafe.Add(a, uint32(cF)))
			ck = fP + (bA + (base.I32_rotl(cc, D) ^ base.I32_rotl(cc, E) ^ int32(uint32(cc)>>(uint(F)%32)))) + (base.I32_rotl(ch, A) ^ base.I32_rotl(ch, B) ^ int32(uint32(ch)>>(uint(C)%32)))
			*(*int32)(unsafe.Add(a, uint32(d+308))) = ck
			*(*int32)(unsafe.Add(a, uint32(d+312))) = b2 + (base.I32_rotl(aW, D) ^ base.I32_rotl(aW, E) ^ int32(uint32(aW)>>(uint(F)%32))) + bz + (base.I32_rotl(cj, A) ^ base.I32_rotl(cj, B) ^ int32(uint32(cj)>>(uint(C)%32)))
			fQ = *(*int32)(unsafe.Add(a, uint32(cH)))
			*(*int32)(unsafe.Add(a, uint32(d+316))) = fQ + (bB + (base.I32_rotl(aQ, D) ^ base.I32_rotl(aQ, E) ^ int32(uint32(aQ)>>(uint(F)%32)))) + (base.I32_rotl(ck, A) ^ base.I32_rotl(ck, B) ^ int32(uint32(ck)>>(uint(C)%32)))
			f = f - -64
			continue
		}
		break
		break
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fR + dV
	dX = l0 + 4
	fS = *(*int32)(unsafe.Add(a, uint32(dX)))
	fT = *(*int32)(unsafe.Add(a, uint32(b+260)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = fS + fT
	dY = l0 + 8
	fU = *(*int32)(unsafe.Add(a, uint32(dY)))
	fV = *(*int32)(unsafe.Add(a, uint32(b+264)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = fU + fV
	dZ = l0 + 12
	fW = *(*int32)(unsafe.Add(a, uint32(dZ)))
	fX = *(*int32)(unsafe.Add(a, uint32(b+268)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fW + fX
	d0 = l0 + 16
	fY = *(*int32)(unsafe.Add(a, uint32(d0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(b+272)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = fY + fZ
	d1 = l0 + 20
	f0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = f0 + f1
	d2 = l0 + 24
	f2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b+280)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = f2 + f3
	d3 = l0 + 28
	f4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(b+284)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = f4 + f5
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 16
	aR = -16711936
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((cJ^base.I32_rotr(cJ, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cJ, g)
	d4 = 4
	cK = *(*int32)(unsafe.Add(a, uint32(l0+d4)))
	*(*int32)(unsafe.Add(a, uint32(l1+d4))) = int32(uint32((cK^base.I32_rotr(cK, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cK, g)
	cL = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int32)(unsafe.Add(a, uint32(l1+g))) = int32(uint32((cL^base.I32_rotr(cL, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cL, g)
	d5 = 12
	cM = *(*int32)(unsafe.Add(a, uint32(l0+d5)))
	*(*int32)(unsafe.Add(a, uint32(l1+d5))) = int32(uint32((cM^base.I32_rotr(cM, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cM, g)
	cN = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	*(*int32)(unsafe.Add(a, uint32(l1+G))) = int32(uint32((cN^base.I32_rotr(cN, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cN, g)
	d6 = 20
	cO = *(*int32)(unsafe.Add(a, uint32(l0+d6)))
	*(*int32)(unsafe.Add(a, uint32(l1+d6))) = int32(uint32((cO^base.I32_rotr(cO, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cO, g)
	d7 = 24
	cP = *(*int32)(unsafe.Add(a, uint32(l0+d7)))
	*(*int32)(unsafe.Add(a, uint32(l1+d7))) = int32(uint32((cP^base.I32_rotr(cP, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cP, g)
	d8 = 28
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+d8)))
	*(*int32)(unsafe.Add(a, uint32(l1+d8))) = int32(uint32((cQ^base.I32_rotr(cQ, G))&aR)>>(uint(g)%32)) ^ base.I32_rotr(cQ, g)
	f6 = m.G0
	bC = f6 - G
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = b
	a0 = 0
	for {
		f7 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		cl = 0
		*(*uint8)(unsafe.Add(a, uint32(f7+a0))) = uint8(cl)
		f8 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		*(*uint8)(unsafe.Add(a, uint32(f8+a0+1))) = uint8(cl)
		f9 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		*(*uint8)(unsafe.Add(a, uint32(f9+a0+2))) = uint8(cl)
		ga = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		*(*uint8)(unsafe.Add(a, uint32(ga+a0+3))) = uint8(cl)
		d9 = a0 + 4
		if 288 != d9 {
			a0 = d9
			continue
		}
		break
		break
	}
	gb = m.G0
	bD = gb - 16
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = l0
	a1 = 0
	for {
		gc = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		cm = 0
		*(*uint8)(unsafe.Add(a, uint32(gc+a1))) = uint8(cm)
		gd = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		*(*uint8)(unsafe.Add(a, uint32(gd+a1+1))) = uint8(cm)
		ge = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		*(*uint8)(unsafe.Add(a, uint32(ge+a1+2))) = uint8(cm)
		gf = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		*(*uint8)(unsafe.Add(a, uint32(gf+a1+3))) = uint8(cm)
		ea = a1 + 4
		if 104 != ea {
			a1 = ea
			continue
		}
		break
		break
	}
	m.G0 = b + 288
	return
}
func Fn27604(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var B, O, bk, P, bl, bm, s, Q, am, an, ao, ap, aq, ar, e, as int32
	var C, at, bn, bo, bp, d, D, au, R, bq, t, E, h, F, i, av int32
	var u, S, br, T, U, G, bs, bt, aw, bu, v, n, o, ax, ay, az int32
	var k, l, p, aA, aB, aC, aD, aE, aF, aG, q, aH, aI, b, aJ, bv int32
	var bw, bx, V, by, f, aK, H, aL, aM, aN, bz, bA, bB, bC, aO, aP int32
	var bD, aQ, c, w, bE, bF, W, bG, bH, X, Y, Z, aa, aR, aS, aT int32
	var aU, aV, ab, aW, r, bI, aX, bJ, g, I, aY, aZ, a0, ac, a1, a2 int32
	var a3, ad, bK, bL, bM, a4, a5, j, ae, af, ag, bN, bO, bP, a6, ah int32
	var J, ai, aj, a7, a8, ak, a9, A, ba, bQ, bR, bb, bS, bc, bd, be int32
	var x, bT, K, bU, bV, y, bW, bf, bX, bY, bZ, b0, b1, b2, bg, L int32
	var b3, b4, bh, b5, al, bi, b6, b7, b8, b9 int32
	var ca, N, z, cb, cc, cd, bj, ce int64
	_ = br
	B = 0
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(ca) <= uint64(l1) {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bk&2 != 0 {
		goto t
	}
	if l2 == 0 {
		b = B
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bl == 0 {
		b = B
		goto f
	}
	bm = Fn27955(m, l2)
	a = m.M
	s = bm & 65535
	Q = l0 + 8
	if s != 0 {
		goto u
	}
v:
	d = 0
a:
	if d == 0 {
		goto w
	}
	if l3&6144 != 0 {
		b = d
		goto f
	}
	D = 0
	if d == D {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if au == 0 {
		goto y
	}
	aH = au
z:
	aI = aH
A:
	if aI != 3 {
		b = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	b = d
f:
	aJ = 0
	N = Fn27594(m, l0, l2, aJ, aJ)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto B
	}
	if N == l1 {
		goto k
	}
	if N < 0 {
		goto k
	}
	if b != 0 {
		goto C
	}
D:
	V = l0 + 8
	if V != 0 {
		goto E
	}
F:
	return -1
s:
	O = l0 + 8
	if O != 0 {
		goto G
	}
H:
	return -1
G:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = 18
	goto H
t:
	P = l0 + 8
	if P != 0 {
		goto I
	}
J:
	return -1
I:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = 25
	goto J
u:
	am = 1
	an = int32(uint32(l3)>>11) & 3
	switch an - am {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		aq = am
		ar = an
	}
N:
	e = Fn27977(m, 20)
	a = m.M
	if e == 0 {
		goto O
	}
	C = Fn27977(m, s+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C == 0 {
		goto P
	}
	if s != 0 {
		goto Q
	}
R:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(s+C))) = uint8(at)
	if aq != 0 {
		goto S
	}
	bn = Fn27679(m, e, ar)
	a = m.M
	if bn != 5 {
		goto T
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn27978(m, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27978(m, bp)
	a = m.M
	Fn27978(m, e)
	a = m.M
	Fn27552(m, Q, 18, 0)
	a = m.M
	goto v
l:
	aq = 0
	ar = ap
	goto N
K:
	ap = 2
	goto l
M:
	ao = 0
	Fn27552(m, Q, 18, ao)
	a = m.M
	d = ao
	goto a
L:
	ap = 4
	goto l
O:
	as = 0
	Fn27552(m, Q, 14, as)
	a = m.M
	d = as
	goto a
P:
	Fn27978(m, e)
	a = m.M
	d = 0
	goto a
Q:
	base.MemoryCopy(m, C, l2, s)
	goto R
S:
	d = e
	goto a
T:
	d = e
	goto a
w:
	return -1
x:
	aI = 1
	goto A
y:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if R == 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
	E = 1
	h = D
V:
	F = t + bq
	i = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 0 <= base.I32_extend8_s(i) {
		goto W
	}
	u = 1
	S = 0
	br = base.B2i32(i&224 == 192)
	if i&224 == 192 {
		T = S
		U = u
		goto m
	}
	if i&240 == 224 {
		goto X
	}
	if i&248 != 240 {
		goto Y
	}
	T = S
	U = 3
m:
	G = U + t
	if uint32(R) <= uint32(G) {
		goto Z
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if -64 <= bs {
		goto aa
	}
	if i&224 == 192 {
		goto ab
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if -65 < bt {
		goto ac
	}
	if T != 0 {
		goto ad
	}
	aw = 0
	bu = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	if -64 <= bu {
		k = aw
		l = h
		p = u
		goto b
	}
	v = G
	n = aw
	o = h
c:
	ax = v + 1
	if uint32(ax) < uint32(R) {
		t = ax
		E = n
		h = o
		goto V
	}
	ay = n
	az = o
ae:
	k = ay
	l = az
	p = 0
b:
	switch D {
	case 0:
		goto af
	case 1:
		goto ag
	case 2, 3:
		goto ah
	default:
		q = 4
	case 5:
		goto ai
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aH = q
	goto z
U:
	ay = 1
	az = D
	goto ae
W:
	if 31 < uint32(i) {
		v = t
		n = E
		o = h
		goto c
	}
	if int32(1)<<(uint(i)%32)&9728 != 0 {
		goto aj
	}
	av = 0
ak:
	if av != 0 {
		v = t
		n = E
		o = h
		goto c
	}
	v = t
	n = E
	o = 1
	goto c
aj:
	av = base.B2i32(uint32(i) <= 13)
	goto ak
X:
	T = 1
	U = 2
	goto m
Y:
	k = S
	l = h
	p = u
	goto b
Z:
	k = 0
	l = h
	p = u
	goto b
aa:
	k = 0
	l = h
	p = u
	goto b
ab:
	v = G
	n = 0
	o = h
	goto c
ac:
	k = 0
	l = h
	p = u
	goto b
ad:
	v = G
	n = 0
	o = h
	goto c
ai:
	q = 5
	goto d
af:
	aD = 1
	if (k^-1|l)&aD == 0 {
		q = aD
		goto d
	}
	aE = 4
	if k&l != 0 {
		goto al
	}
	aF = 3
am:
	if p != 0 {
		goto an
	}
	aG = aF
ao:
	q = aG
	goto d
ag:
	if l != 0 {
		goto ap
	}
	aB = 1
aq:
	if k != 0 {
		goto ar
	}
	aC = 5
as:
	q = aC
	goto d
ah:
	if p != 0 {
		goto at
	}
	aA = 2
au:
	q = aA
	goto d
at:
	aA = 5
	goto au
ap:
	aB = 5
	goto aq
ar:
	aC = aB
	goto as
al:
	aF = aE
	goto am
an:
	aG = aE
	goto ao
k:
	if base.B2i32(l1 == N)&base.B2i32(0 <= N) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = by + base.I32_wrap_i64(l1)<<4
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK != 0 {
		goto av
	}
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bD != 0 {
		X = B
		Y = b
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Fn27977(m, 104)
	a = m.M
	if c != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if c != 0 {
		X = B
		Y = b
		goto i
	}
	W = l0 + 8
	if W != 0 {
		goto az
	}
g:
	if b != 0 {
		goto aA
	}
aB:
	return -1
B:
	return 0
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, bx)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 10
	goto F
h:
	if b != 0 {
		goto aC
	}
aD:
	return 0
i:
	Z = 0
	aa = l0 + 8
	aR = Fn27671(m, Y, Z, Z, aa)
	a = m.M
	if aR == Z {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aS != 0 {
		aU = aS
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT != 0 {
		aU = aT
		goto n
	}
	r = 0
o:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aX = 0
	bJ = Fn27586(m, bI, aR, l1, aX, aa)
	a = m.M
	if bJ == aX {
		goto g
	}
	if r != 0 {
		goto aE
	}
aF:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X != 0 {
		goto aG
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if bg&2 != 0 {
		goto aH
	}
	al = x
	bi = bg
aI:
	*(*int32)(unsafe.Add(a, uint32(al)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(al))) = bi | 2
	return 0
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	X = 1
	Y = bH
	goto i
av:
	H = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	aL = 0
	if b != 0 {
		goto aK
	}
	aM = aL
aL:
	if aM == 0 {
		goto aM
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aN == bz {
		goto aN
	}
	aO = aL
aO:
	aP = aO
aP:
	if aP != 0 {
		goto aJ
	}
	goto aw
aK:
	aM = H
	goto aL
aM:
	aP = base.B2i32(H == b)
	goto aP
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = Fn27942(m, bA, bB, aN)
	a = m.M
	aO = base.B2i32(bC == 0)
	goto aO
ax:
	if aQ != 0 {
		goto aQ
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 656191
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bE)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -2118778880
aR:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto ay
aQ:
	base.MemoryCopy(m, c, aQ, int32(104))
	goto aR
az:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 14
	goto g
n:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+48))
	if aV == 0 {
		goto aS
	}
	ab = 0
	aW = Fn27671(m, aV, ab, ab, aa)
	a = m.M
	if aW == ab {
		goto g
	}
	r = aW
	goto o
aS:
	r = 0
	goto o
aE:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	I = 0
	if r != 0 {
		goto aT
	}
	aY = I
aU:
	if aY == 0 {
		goto aV
	}
	cb = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if cb == 0 {
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aZ == 0 {
		goto aW
	}
	a0 = aZ
	ac = r + 1
	a1 = 5381
aX:
	a2 = a1*33 + a0&255
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a3 != 0 {
		a0 = a3
		ac = ac + 1
		a1 = a2
		goto aX
	}
	ad = a2
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = base.I32_rem_u_s(ad, bL)
	a4 = bK + bM<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto j
	}
	ae = a5
	ag = 0
	j = ae
	af = ag
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bN != ad {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = Fn27948(m, r, bO)
	a = m.M
	if bP != 0 {
		goto p
	}
	cc = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if cc == -1 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -1
e:
	goto aF
aT:
	aY = g
	goto aU
aV:
	Fn27552(m, I, 18, 0)
	a = m.M
	goto e
q:
	goto e
j:
	Fn27552(m, I, 9, 0)
	a = m.M
	goto q
aW:
	ad = 5381
	goto aY
p:
	be = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if be != 0 {
		ae = be
		ag = j
		j = ae
		af = ag
		goto aZ
	}
	goto j
a0:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if af != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
a2:
	Fn27978(m, j)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bj = cd - 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bj
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ah) < 257 {
		goto e
	}
	if base.F64_ge(base.F64_convert_i64_u(bj), base.F64_mul(base.F64_convert_i32_u(ah), float64(0.01))) != 0 {
		goto e
	}
	J = int32(uint32(ah) >> 1)
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != ai {
		goto a3
	}
a4:
	bd = 1
a5:
	if bd != 0 {
		goto e
	}
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = a6
	goto a2
a3:
	aj = Fn27979(m, J, 4)
	a = m.M
	if aj == 0 {
		goto a6
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ce = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if ce == 0 {
		goto r
	}
	if ai == 0 {
		goto r
	}
	ak = 0
a7:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+ak<<2)))
	if a9 != 0 {
		goto a8
	}
a9:
	bc = ak + 1
	if bc != ai {
		ak = bc
		goto a7
	}
r:
	Fn27978(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
	goto a4
a6:
	a7 = 0
	Fn27552(m, I, 14, a7)
	a = m.M
	bd = a7
	goto a5
a8:
	A = a9
ba:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bR = base.I32_rem_u_s(bQ, J)
	bb = aj + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(bb))) = A
	if ba != 0 {
		A = ba
		goto ba
	}
	goto a9
aG:
	if x == 0 {
		goto h
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bT&2 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if K != 0 {
		goto bb
	}
bc:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	bf = bW & -3
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf == 0 {
		goto bd
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+48))
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = b0
	if b != 0 {
		goto be
	}
bf:
	return 0
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn27978(m, bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn27978(m, bV)
	a = m.M
	Fn27978(m, K)
	a = m.M
	goto bc
bd:
	if y != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	if b != 0 {
		goto bi
	}
bj:
	return 0
bg:
	Fn27536(m, y)
	a = m.M
	Fn27978(m, y)
	a = m.M
	goto bh
bi:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, bY)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto bj
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, b2)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto bf
aH:
	L = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if L != 0 {
		goto bk
	}
bl:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	al = bh
	bi = b5
	goto aI
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn27978(m, b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn27978(m, b4)
	a = m.M
	Fn27978(m, L)
	a = m.M
	goto bl
aA:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, b7)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto aB
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, b9)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto aD
}
