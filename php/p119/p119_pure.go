//go:build !arm64 && !amd64

package p119

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p118"
	"math"
	"unsafe"
)

func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Y, b, x, Z, k, y, z, aa, ab, l, n, A, B, ac, ad, C int32
	var h, D, E, ae, c, af, ag, ah, ai, o, F, aj, ak, G, al, am int32
	var an, H, p, ao, ap, aq, I, f, J, ar, q, as, at, K, L, au int32
	var av, aw, ax, ay, N, d, az, r, aA, s, O, aB, t, u, P, aC int32
	var v, e, i, w, aD, g, aE, aF, aG, aH, aI, aJ, aK, aL, Q, R int32
	var aM, aN, aO, aP, aQ, aR, j int32
	var S, aS, T, U, V, W, X, aT, aU int64
	_, _ = am, aE
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	l = 8424005
o:
	if l2 != 0 {
		goto p
	}
	n = 3
q:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if A != 0 {
		goto r
	}
	B = 9748244
s:
	ac = Fn288(m, l, n, b+28, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = n
	h = l
	D = ac
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
		goto u
	}
v:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto g
	}
	Fn329(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
c:
	if l4 != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(at)+64))
	if K != 0 {
		s = K
		goto d
	}
	L = Fn117(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		s = L
		goto d
	}
	j = 0
e:
	m.G0 = b + 48
	return j
k:
	Fn320(m, x)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto l
	}
a:
	return 0
m:
	if l2 != 0 {
		goto x
	}
	k = 9355702
y:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		goto z
	}
	z = 9748244
A:
	aa = Fn303(m, l3, k, b+28, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = l2
	h = k
	D = aa
	goto t
x:
	k = l1
	goto y
z:
	z = y
	goto A
n:
	l = l1
	goto o
p:
	n = l2
	goto q
r:
	B = A
	goto s
u:
	Fn329(m, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	if l5&1 == 0 {
		p = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai == 0 {
		p = c
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	if F != 0 {
		goto B
	}
	G = 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_extend8_s(G)
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = Fn10001(m, al, 0, 8577787, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H == 0 {
		goto c
	}
	p = H
h:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ao == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn320(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	j = I
	goto e
B:
	G = F
	goto C
b:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	w = b + 32
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if w != 0 {
		goto D
	}
E:
	m.G0 = g + 16
	aT = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn342(m, e, aU)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aT
	if l3 != 0 {
		goto f
	}
	if C != 3 {
		goto f
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if aH^28526|(aI^119) != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn320(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
F:
	j = 1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = av
	*(*uint32)(unsafe.Add(a, uint32(d)+56)) = uint32(S)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ax
	e = d
	i = r
	goto b
i:
	*(*uint32)(unsafe.Add(a, uint32(v)+56)) = uint32(T)
	e = v
	i = 0
	goto b
H:
	aS = *(*int64)(unsafe.Add(a, uint32(f-16)))
	P = Fn319(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+216)) = 1
	v = P
	T = aS
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = u
	e = t
	i = u
	goto b
d:
	O = Fn319(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+216)) = 3
	t = O
	u = s
	goto j
I:
	aA = *(*int32)(unsafe.Add(a, uint32(f-16)))
	s = aA
	goto d
J:
	av = *(*int32)(unsafe.Add(a, uint32(f-4)))
	S = *(*int64)(unsafe.Add(a, uint32(f-16)))
	aw = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ax = Fn9494(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	d = Fn319(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = N
	r = 0
	switch N - 1 {
	case 0:
		v = d
		T = S
		goto i
	case 1:
		goto G
	case 2:
		t = d
		u = r
		goto j
	default:
		e = d
		i = r
		goto b
	}
w:
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = f - 20
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	switch ar - 1 {
	case 0:
		goto H
	case 1:
		goto J
	case 2:
		goto I
	default:
	}
	q = 0
	Fn11869(m, q, 8583150, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = q
	goto e
D:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aE = Fn27713(m, 0, 1000, g+8)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	W = 1000000000
	X = base.I64_div_u_s(V, W)
	*(*int64)(unsafe.Add(a, uint32(w))) = X
	aF = base.I32_div_u_s(base.I32_wrap_i64(V-X*W), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(aF)
	goto E
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 2
	if l5&Q != 0 {
		goto K
	}
	R = Q
L:
	Fn306(m, aL, e, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn338(m, aN, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn341(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+196)) = 0
	Fn320(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto F
K:
	R = 3
	goto L
}
func Fn223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, b, y, z, A, B, C, D, j, E, F, G, H, I, J int32
	var K, e, c, k, L, l, N, n, o, O, p, q, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, f, aa, ab, ac, r, ad, ae, af, ag int32
	var ah, i, ai, aj, ak, g, al, am, s, t, an, ao, ap, u, v, aq int32
	var ar, as, at, au, av, w, aw, ax, ay, az, aA, aB, aC int32
	var h int64
	d = 0
	x = m.G0
	b = x - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 96
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	B = Fn9556(m, y, 8701650, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 100
	F = Fn9556(m, D, 8701675, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	I = Fn9556(m, H, 8701594, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto c
	}
	Fn11871(m, 8503274, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e - 32
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if l != 0 {
		goto h
	}
i:
	n = e - 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto j
	}
k:
	p = e - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto l
	}
m:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = Z - 8
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	if ae != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn146(m, af)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
f:
	Fn320(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	Fn320(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	Fn320(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	Fn324(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn222(m, c, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
n:
	Fn11863(m, 8192, 8945991, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = Fn221(m, c, T, U, V, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn146(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if ai == 0 {
		goto p
	}
	g = Fn319(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, g, am, int32(224))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if t != 0 {
		goto q
	}
	u = s
r:
	v = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if v != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(e-28))) = as
	at = *(*int32)(unsafe.Add(a, uint32(i-16)))
	au = Fn325(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	ay = Fn322(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	goto d
p:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn146(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
q:
	an = Fn9494(m, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = an
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ap
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = v
	goto t
}
func Fn269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, N, af, k, ag, l, e, ah, ai, y, n, aj, O, ak, z, A int32
	var P, Q, R, o, S, p, T, al, am, B, C, an, ao, b, D, c int32
	var f, g, h, E, ap, aq, q, ar, r, U, V, as, at, s, t, F int32
	var u, v, W, X, Y, Z, w, x, aa, ab, d, au, av, G, aw, ax int32
	var ay, az, aA, aB, H, aC, I, aD, aE, aF, aG, ac int32
	var i, j, J, K, L, ad int64
	_, _ = an, aA
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 1 {
		goto g
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto h
	}
	G = e
i:
	if G == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn9525(m, 3, 1, ax+16, 0, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	return
g:
	N = 1
	Fn9524(m, N, N)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
b:
	return
k:
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(ad) {
		goto l
	}
	H = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC & I
	aD = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE & I
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF & I
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b-H))))
	if aG != 0 {
		goto m
	}
	ac = 2
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	return
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if n == e {
		B = e
		C = y
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&1 != 0 {
		goto p
	}
	R = n
q:
	o = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(o == e)
	if o == e {
		p = S
		goto c
	}
	if o != 0 {
		R = o
		goto q
	}
	p = S
c:
	T = p
r:
	if T == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	B = al
	C = am
d:
	an = Fn9569(m, l1, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 16
	c = b - D
	f = C - D
	i = *(*int64)(unsafe.Add(a, uint32(f)))
	g = ai - D
	j = *(*int64)(unsafe.Add(a, uint32(g)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if h == E {
		goto t
	}
	if uint64(j) < uint64(i) {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint64(i) < uint64(j) {
		goto e
	}
	if uint32(t) < uint32(s) {
		Y = s
		Z = t
		goto f
	}
	if uint32(s) < uint32(t) {
		goto e
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(F)
	d = F
a:
	if d == 0 {
		goto k
	}
	Fn258(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	return
s:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	G = av
	goto i
o:
	B = 0
	C = y
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if O == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+288))
	z = ak
	A = O - 1
w:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = base.B2i32(P == e)
	if P == e {
		p = Q
		goto c
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto w
	}
	p = Q
	goto c
v:
	T = 0
	goto r
t:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ap + aq
	ar = base.B2i32(999999999 < uint32(q))
	J = base.I64_extend_i32_u(ar) + (i + j)
	if 9223372035 < uint64(J) {
		d = 10
		goto a
	}
	if 999999999 < uint32(q) {
		goto x
	}
	r = q
y:
	if 999999999 < uint32(r) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto z
	}
	U = 0
A:
	if r != 0 {
		goto B
	}
	V = U
C:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(V)
	d = 0
	goto a
x:
	r = q - 1000000000
	goto y
z:
	U = h
	goto A
B:
	V = h
	goto C
f:
	w = Y - Z
	L = base.I64_extend_i32_s(w>>31) + (i - j)
	if 9223372035 < uint64(L) {
		d = 10
		goto a
	}
	if w < 0 {
		goto D
	}
	x = w
E:
	if 999999999 < uint32(x) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto F
	}
	aa = 0
G:
	if x != 0 {
		goto H
	}
	ab = aa
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ab)
	d = 0
	goto a
u:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = at
	Z = as
	goto f
e:
	u = t - s
	K = base.I64_extend_i32_s(u>>31) + (j - i)
	if 9223372035 < uint64(K) {
		d = 10
		goto a
	}
	if u < 0 {
		goto J
	}
	v = u
K:
	if 999999999 < uint32(v) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto L
	}
	W = 0
M:
	if v != 0 {
		goto N
	}
	X = W
O:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(X)
	d = 0
	goto a
J:
	v = u + 1000000000
	goto K
L:
	W = h
	goto M
N:
	X = h
	goto O
D:
	x = w + 1000000000
	goto E
F:
	aa = E
	goto G
H:
	ab = E
	goto I
j:
	Fn9525(m, 9, 1, 0, 18, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	return
l:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = Fn9980(m, az, 9230319, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	return
m:
	ac = 3
	goto n
}
func Fn270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, L, ad, k, ae, l, e, af, ag, y, n, ah, N, ai, z, A int32
	var O, P, Q, o, R, p, S, aj, ak, B, C, al, am, b, D, c int32
	var g, h, f, an, ao, ap, q, aq, r, T, U, ar, as, s, t, E int32
	var u, v, V, W, X, Y, w, x, Z, at, d, au, av, F, aw, ax int32
	var ay, az, aA, aB, G, aC, H, aD, aE, aF, aG, aa int32
	var i, j, I, J, K, ab int64
	_, _ = al, aA
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 1 {
		goto g
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 8 {
		goto h
	}
	F = e
i:
	if F == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn9525(m, 3, 1, ax+16, 0, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	return
g:
	L = 1
	Fn9524(m, L, L)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return
	}
b:
	return
k:
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(ab) {
		goto l
	}
	G = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC & H
	aD = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE & H
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF & H
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b-G))))
	if aG != 0 {
		goto m
	}
	aa = 2
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	return
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if n == e {
		B = e
		C = y
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ah&1 != 0 {
		goto p
	}
	Q = n
q:
	o = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(o == e)
	if o == e {
		p = R
		goto c
	}
	if o != 0 {
		Q = o
		goto q
	}
	p = R
c:
	S = p
r:
	if S == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	B = aj
	C = ak
d:
	al = Fn9569(m, l1, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 16
	c = b - D
	g = C - D
	i = *(*int64)(unsafe.Add(a, uint32(g)))
	h = ag - D
	j = *(*int64)(unsafe.Add(a, uint32(h)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if f != an {
		goto t
	}
	if uint64(j) < uint64(i) {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint64(i) < uint64(j) {
		goto e
	}
	if uint32(t) < uint32(s) {
		X = s
		Y = t
		goto f
	}
	if uint32(s) < uint32(t) {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	d = E
a:
	if d == 0 {
		goto k
	}
	Fn258(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	return
s:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	F = av
	goto i
o:
	B = 0
	C = y
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if N == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+288))
	z = ai
	A = N - 1
w:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	P = base.B2i32(O == e)
	if O == e {
		p = P
		goto c
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto w
	}
	p = P
	goto c
v:
	S = 0
	goto r
t:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = ao + ap
	aq = base.B2i32(999999999 < uint32(q))
	I = base.I64_extend_i32_u(aq) + (i + j)
	if 9223372035 < uint64(I) {
		d = 10
		goto a
	}
	if 999999999 < uint32(q) {
		goto x
	}
	r = q
y:
	if 999999999 < uint32(r) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto z
	}
	T = 0
A:
	if r != 0 {
		goto B
	}
	U = T
C:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(U)
	d = 0
	goto a
x:
	r = q - 1000000000
	goto y
z:
	T = f
	goto A
B:
	U = f
	goto C
f:
	w = X - Y
	K = base.I64_extend_i32_s(w>>31) + (i - j)
	if 9223372035 < uint64(K) {
		d = 10
		goto a
	}
	if w < 0 {
		goto D
	}
	x = w
E:
	if 999999999 < uint32(x) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Z = 0
	at = (base.B2i32(x != Z) | base.B2i32(K != 0)) & (f ^ 1)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(at)
	d = Z
	goto a
u:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = as
	Y = ar
	goto f
e:
	u = t - s
	J = base.I64_extend_i32_s(u>>31) + (j - i)
	if 9223372035 < uint64(J) {
		d = 10
		goto a
	}
	if u < 0 {
		goto F
	}
	v = u
G:
	if 999999999 < uint32(v) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto H
	}
	V = 0
I:
	if v != 0 {
		goto J
	}
	W = V
K:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(W)
	d = 0
	goto a
F:
	v = u + 1000000000
	goto G
H:
	V = f
	goto I
J:
	W = f
	goto K
D:
	x = w + 1000000000
	goto E
j:
	Fn9525(m, 9, 1, 0, 18, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	return
l:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = Fn9980(m, az, 9230319, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	return
m:
	aa = 3
	goto n
}
func Fn462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ad, f, z, ae, k, af, c, A, w, b, l, ag, B, ah, x int32
	var y, C, D, E, n, F, o, G, ai, aj, H, ak, I, al, J, am int32
	var an, ao, K, p, g, L, N, O, ap, aq, q, r, ar, P, as, s int32
	var at, au, av, Q, aw, R, S, ax, d, T, ay, t, az, aA, U, aB int32
	var aC, aD, aE, aF, h, aG, V, aH, aI, aJ, aK, W, aL, i, j, aM int32
	var X, aN, Y, aO, Z, aa, aP, e, ab, aQ, u, aR, aS, ac, aT, aU int32
	var aV, aW int32
	_ = aV
	v = 0
	ad = m.G0
	f = ad - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto k
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto l
	}
	H = A
m:
	if H&255 == 6 {
		goto n
	}
	I = Fn9542(m, c, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if J == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn9525(m, 5, 1, an+16, 0, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
k:
	Fn9524(m, 2, 3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
c:
	if z == 2 {
		q = 1
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 3 {
		q = 1
		goto e
	}
	if L != 2 {
		goto p
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	r = Fn525(m, p, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if r == 0 {
		goto q
	}
	s = Fn14229(m, 23329356)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	au = Fn16527(m, s, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto h
	}
	Q = Fn14949(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if R == 0 {
		goto r
	}
	d = R
s:
	T = Q
t:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+64))
	t = base.I32_rem_s(ay+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	az = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if az == t {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d+t<<2))) = T
	U = Fn14949(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if U != 0 {
		T = U
		goto t
	}
d:
	if g != 0 {
		goto w
	}
i:
	aV = Fn14230(m, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
g:
	p = 0
	g = K
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == 0 {
		p = w
		g = v
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if l == b {
		p = w
		g = v
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ag&1 != 0 {
		goto x
	}
	E = l
y:
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == b)
	if n == b {
		o = F
		goto f
	}
	if n != 0 {
		E = n
		goto y
	}
	o = F
f:
	G = o
z:
	if G != 0 {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = aj
	goto m
x:
	B = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if B == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+288))
	x = ah
	y = B - 1
C:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	D = base.B2i32(C == b)
	if C == b {
		o = D
		goto f
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto C
	}
	o = D
	goto f
B:
	G = 0
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ai
	g = v
	goto c
n:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ak
	goto g
o:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
p:
	N = l0 + 80
	O = Fn9545(m, N, 3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O != 2 {
		q = base.B2i32(O != 0)
		goto e
	}
	Fn9525(m, 9, 3, 0, 2, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	P = 0
	Fn8924(m, P, 2, 8897481, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	aC = Fn16120(m, s, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto j
	}
	aE = Fn14237(m, s, 115, 0, f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aG != 0 {
		goto D
	}
	Fn11797(m, h+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	j = Fn9485(m, i&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	X = j + 16
	if i != 0 {
		goto E
	}
F:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
r:
	S = Fn9514(m, 1, 72)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = S
	d = S
	goto s
u:
	aA = base.I32_rem_s(base.I32_extend8_s(t+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aA
	goto v
j:
	Y = Fn14949(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	if Z == 0 {
		goto H
	}
	e = Z
I:
	ab = Y
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	u = base.I32_rem_s(aQ+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aR == u {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e+u<<2))) = ab
	ac = Fn14949(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ac != 0 {
		ab = ac
		goto J
	}
	goto d
D:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn9639(m, h, aH, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto G
E:
	base.MemoryCopy(m, X, aL, i)
	goto F
H:
	aa = Fn9514(m, 1, 72)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aa
	e = aa
	goto I
K:
	aS = base.I32_rem_s(base.I32_extend8_s(u+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aS
	goto L
w:
	Fn17021(m, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, O, P, Q, R, u, S, T, l, v, U, w, x, n, c int32
	var V, o, W, p, X, q, Y, y, Z, z, A, d, B, C, r, aa int32
	var ab, g, ac, ad, h, ae, af, D, E, ag, ah, f, ai, s, aj, F int32
	var G, i, H, ak, al, I, j, t, am, an, J, ao, K, ap, aq, k int32
	var L, ar, as, at, N int32
	_ = as
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-32))) = e + -16
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -12
	Q = Fn9560(m, O, 8701593, e+-48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 6 <= uint32(u) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 4 {
		goto c
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
b:
	m.G0 = b - -64
	return
a:
	return
g:
	Fn9533(m, 3, 9090811, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	w = 64
	x = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v), float64(1.015))) + 23
	if uint32(x) <= uint32(w) {
		goto h
	}
	n = x
i:
	c = Fn9497(m, n&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = l - 72
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l-84))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = l - 88
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	q = l - 76
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 16
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = Fn13281(m, p, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	switch y {
	case 0:
		goto j
	case 1:
		k = c
		goto d
	default:
		j = c
		t = y
	}
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if am&64 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto e
	}
	Fn9438(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	if uint32(t-3) < 4294967287 {
		goto l
	}
	K = 2 - t
m:
	ap = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn8924(m, 0, 2, 9232640, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	n = w
	goto i
d:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L - k - 16
	as = Fn13279(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at&64 != 0 {
		goto n
	}
	N = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z == 0 {
		goto p
	}
	i = c
q:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H - i - 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al&64 != 0 {
		goto r
	}
	I = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c
	B = A
	C = A - z
t:
	r = B - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != 1 {
		goto f
	}
	g = Fn9490(m, d, 1, r, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad & -513
	f = g
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = 64
	*(*int32)(unsafe.Add(a, uint32(q))) = f + C + 16
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = Fn13281(m, p, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if s != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G == 0 {
		d = f
		B = F
		C = F - G
		goto t
	}
	i = f
	goto q
f:
	h = Fn9485(m, r&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = af + 1
	if D != 0 {
		goto w
	}
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 == 0 {
		goto y
	}
z:
	f = h
	goto u
w:
	E = 16
	base.MemoryCopy(m, h+E, d+E, D)
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah - 1
	goto z
v:
	if s != 1 {
		j = f
		t = s
		goto k
	}
	k = f
	goto d
r:
	I = 6
	goto s
l:
	K = 9
	goto m
n:
	N = 6
	goto o
}
func Fn845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, T, b, p, U, d, V, W, q, r, X, e, f, Y, Z, s int32
	var t, aa, g, h, ab, ac, u, v, ad, i, w, j, x, y, z, ae int32
	var af, A, ag, B, ah, k, C, l, ai, D, aj, E, ak, al, am, F int32
	var an, G, ao, ap, aq, H, ar, I, as, at, au, av, aw, ax, J, ay int32
	var az, aA, aB, aC, aD, K, aE, aF, aG, aH, aI, aJ, aK, aL, aM, n int32
	var o, L, N, O, P, Q, R, S, aN int32
	_ = aE
	c = 0
	T = m.G0
	b = T - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-5) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto i
	}
	q = 1
	r = Fn9542(m, d, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r == 0 {
		n = d
		o = q
		goto c
	}
	e = r
j:
	f = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 6 {
		goto k
	}
	s = 2
	t = Fn9542(m, f, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t == 0 {
		n = f
		o = s
		goto c
	}
	g = t
l:
	h = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 6 {
		goto m
	}
	u = 3
	v = Fn9542(m, h, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if v == 0 {
		n = h
		o = u
		goto c
	}
	i = v
n:
	w = 25531780
	if p == 3 {
		k = w
		goto d
	}
	j = l0 + 96
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if x != 4 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = A
	B = A
p:
	if 0 <= B {
		k = b + 300
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 4, 8958312, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = b + 304
	return
f:
	Fn9525(m, S, Q, 0, R, P)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
h:
	Fn9524(m, 3, 4)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		P = c
		Q = c
		R = 0
		S = 1
		goto f
	}
a:
	return
g:
	P = L
	Q = N
	R = O
	S = 9
	goto f
c:
	L = n
	N = o
	O = 4
	goto g
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	e = W
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ac
	goto n
d:
	*(*int32)(unsafe.Add(a, _consts[14])) = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b+284))) = l
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ai + 1
	D = e + 16
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = 0
	ak = Fn905(m, b+296, D, D+aj, E, E, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto q
	}
	F = g + 16
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = 0
	ao = Fn905(m, b+292, F, F+an, G, G, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto r
	}
	H = i + 16
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = 0
	as = Fn905(m, b+288, H, H+ar, I, I, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	J = Fn898(m, av, aw, ax, b+284, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if J != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aH = Fn896(m, aG, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
b:
	Fn890(m, b+296)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn890(m, b+292)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn890(m, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn890(m, b+284)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[14])) = 0
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+300))
	B = ag
	goto p
o:
	y = 1
	if x == y {
		goto v
	}
	z = 4
	ae = Fn9548(m, j, b+300, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto u
	}
	L = j
	N = z
	O = y
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	k = w
	goto d
q:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	Fn9533(m, 3, 8922241, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	switch J - 2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	Fn9533(m, 1, 8450576, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
	K = 0
	aE = Fn10001(m, aD, K, 8632812, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
y:
	Fn9533(m, 3, 8450576, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
x:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
w:
	Fn9533(m, 2, 8450576, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1664(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, C, n, D, N, at, au, O, av, o, P, i, Q, aw, p, E int32
	var F, R, ax, ay, S, az, f, T, U, aA, V, aB, aC, aD, aE, aF int32
	var aG, w, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP, W, X, aQ, Y int32
	var aR, j, k, aS, aT, aU, aV, aW, aX, aY, aZ, x, Z, a0, aa, a1 int32
	var a2, a3, a4, a5, a6, c, a7, G, y, q, H, ab, a8, a9, ac, ba int32
	var r, ad, bb, bc, l, ae, bd, s, I, J, af, be, bf, ag, bg, g int32
	var ah, ai, z, e, bh, bi, bj, bk, bl, bm, bn, bo, bp, aj, ak, bq int32
	var al, br, bs, h, bt, K, A, t, L, am, bu, bv, an, bw, u, ao int32
	var bx, by, B, ap, aq, ar, as, b int32
	v = 0
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == v {
		o = v
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if C == D {
		goto m
	}
	if D&1 != 0 {
		goto n
	}
	N = D
o:
	if N != 0 {
		o = v
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = Fn12625(m, at, C)
	a = m.M
	if au == 0 {
		o = v
		goto g
	}
	O = 1
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != 0 {
		o = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	o = O
g:
	P = o
p:
	if P == 0 {
		goto q
	}
	i = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == i {
		f = i
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aw != 13 {
		f = i
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		f = i
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	if E == F {
		goto r
	}
	if E&1 != 0 {
		goto s
	}
	R = E
t:
	if R != 0 {
		f = i
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = Fn12625(m, ax, F)
	a = m.M
	if ay == 0 {
		f = i
		goto e
	}
	S = 1
	az = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if az != 0 {
		f = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	f = S
e:
	T = f
u:
	if T != 0 {
		goto v
	}
	X = Fn12482(m, l0, 8928102)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto l
	}
	if X == 0 {
		goto h
	}
	Y = X
w:
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	if aR != 0 {
		goto h
	}
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = Fn27948(m, k, 8642647)
	a = m.M
	if aS == 0 {
		b = j
		goto a
	}
	aT = Fn27948(m, k, 8436948)
	a = m.M
	if aT == 0 {
		b = j
		goto a
	}
	aU = Fn27948(m, k, 8489545)
	a = m.M
	if aU == 0 {
		b = j
		goto a
	}
	aV = Fn27948(m, k, 9003621)
	a = m.M
	if aV == 0 {
		b = j
		goto a
	}
	aW = Fn27948(m, k, 8623995)
	a = m.M
	if aW == 0 {
		b = j
		goto a
	}
	aX = Fn27948(m, k, 8481106)
	a = m.M
	if aX == 0 {
		b = j
		goto a
	}
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = Fn27948(m, aY, 8481106)
	a = m.M
	if aZ != 0 {
		goto x
	}
	x = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z == x {
		b = x
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	c = Z
y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a7 != 1 {
		b = x
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	y = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q == y {
		r = y
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G == H {
		goto z
	}
	if H&1 != 0 {
		goto A
	}
	ab = H
B:
	if ab != 0 {
		r = y
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a9 = Fn12625(m, a8, G)
	a = m.M
	if a9 == 0 {
		r = y
		goto i
	}
	ac = 1
	ba = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ba != 0 {
		r = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	r = ac
i:
	ad = r
C:
	if ad == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = Fn27948(m, bb, 8481106)
	a = m.M
	if bc != 0 {
		goto d
	}
	l = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ae == l {
		g = l
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bd != 13 {
		g = l
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 0 {
		g = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if I == J {
		goto D
	}
	if I&1 != 0 {
		goto E
	}
	af = I
F:
	if af != 0 {
		g = l
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = Fn12625(m, be, J)
	a = m.M
	if bf == 0 {
		g = l
		goto f
	}
	ag = 1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bg != 0 {
		g = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = J
	g = ag
f:
	ah = g
G:
	if ah != 0 {
		goto H
	}
	ak = Fn12482(m, c, 8928102)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto l
	}
	if ak == 0 {
		goto d
	}
	al = ak
I:
	br = *(*int32)(unsafe.Add(a, uint32(al)+36))
	if br != 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = bs
J:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt != 1 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	A = 0
	t = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if t == A {
		u = A
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if K == L {
		goto K
	}
	if L&1 != 0 {
		goto L
	}
	am = L
M:
	if am != 0 {
		u = A
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bv = Fn12625(m, bu, K)
	a = m.M
	if bv == 0 {
		u = A
		goto j
	}
	an = 1
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bw != 0 {
		u = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = K
	u = an
j:
	ao = u
N:
	if ao == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = Fn27948(m, bx, 8883677)
	a = m.M
	if by != 0 {
		goto k
	}
	B = l0
O:
	ap = base.B2i32(B != h)
	if B == h {
		b = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aq != 0 {
		B = aq
		goto O
	}
	b = ap
a:
	return b
m:
	P = 1
	goto p
n:
	N = 0
	goto o
q:
	return 0
r:
	T = 1
	goto u
s:
	R = 0
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U == 0 {
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	w = U
P:
	d = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if aH != V {
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if aI != aG {
		goto b
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if aJ != aF {
		goto b
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if aK != aE {
		goto b
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	if aL != aD {
		goto b
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	if aM != aC {
		goto b
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	if aN != aB {
		goto b
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	if aO != V {
		goto b
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	if aP == aA {
		Y = w
		goto w
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if W != 0 {
		w = W
		goto P
	}
	goto h
l:
	return 0
x:
	return 0
Q:
	b = x
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as != 0 {
		c = as
		goto y
	}
	goto Q
z:
	ad = 1
	goto C
A:
	ab = 0
	goto B
D:
	ah = 1
	goto G
E:
	af = 0
	goto F
H:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ai == 0 {
		goto d
	}
	z = ai
R:
	e = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if bh != aa {
		goto c
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if bi != a6 {
		goto c
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if bj != a5 {
		goto c
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if bk != a4 {
		goto c
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	if bl != a3 {
		goto c
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	if bm != a2 {
		goto c
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	if bn != a1 {
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	if bo != aa {
		goto c
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	if bp == a0 {
		al = z
		goto I
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if aj != 0 {
		z = aj
		goto R
	}
	goto d
k:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ar != 0 {
		h = ar
		goto J
	}
	goto d
K:
	ao = 1
	goto N
L:
	am = 0
	goto M
}
func Fn1921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, aD, T, aE, j, aF, k, e, aG, aH, l, aI, U, aJ, x int32
	var y, V, W, X, n, Y, o, Z, aK, z, aL, A, aM, aN, aO, aP int32
	var aa, aQ, aR, aS, B, aT, aU, aV, aW, ab, aX, C, aY, aZ, a0, a1 int32
	var ac, a2, D, a3, a4, a5, a6, ad, a7, E, a8, ae, a9, ba, af, bb int32
	var bc, f, bd, g, ag, p, be, ah, c, bf, d, q, ai, bg, h, aj int32
	var r, ak, bh, i, al, am, an, F, G, H, I, J, ao, ap, aq, ar int32
	var as, K, s, t, L, u, v int32
	var at, au, N, O, av, w, P, Q, R, S, aw, ax, ay, az, aA, aB int64
	aC = m.G0
	b = aC - 32
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aD != 6 {
		goto l
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[26]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 8 {
		goto m
	}
	z = e
n:
	if z != 0 {
		goto o
	}
	Fn9525(m, 9, 1, 0, 18, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
l:
	T = 6
	Fn9524(m, T, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto b
	}
a:
	return
h:
	B = l0 + 80
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aT == 4 {
		goto p
	}
	aV = Fn9548(m, B, b+24, 3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto i
	}
	ab = 0
	Fn9525(m, 9, 3, ab, ab, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9525(m, 3, 1, aR+16, 0, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
e:
	A = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aM == 4 {
		goto q
	}
	aO = Fn9548(m, A, b+28, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto h
	}
	aa = 0
	Fn9525(m, 9, 2, aa, aa, A)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if l == e {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aI&1 != 0 {
		goto r
	}
	X = l
s:
	n = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(n == e)
	if n == e {
		o = Y
		goto f
	}
	if n != 0 {
		X = n
		goto s
	}
	o = Y
f:
	Z = o
t:
	if Z != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	z = aK
	goto n
r:
	U = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if U == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+288))
	x = aJ
	y = U - 1
v:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = base.B2i32(V == e)
	if V == e {
		o = W
		goto f
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto v
	}
	o = W
	goto f
u:
	Z = 0
	goto t
q:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	goto h
i:
	C = l0 + 96
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aY == 4 {
		goto w
	}
	a0 = Fn9548(m, C, b+20, 4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto j
	}
	ac = 0
	Fn9525(m, 9, 4, ac, ac, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
p:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	goto i
j:
	D = l0 + 112
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a3 == 4 {
		goto x
	}
	a5 = Fn9548(m, D, b+16, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto k
	}
	ad = 0
	Fn9525(m, 9, 5, ad, ad, D)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	goto j
k:
	E = l0 + 128
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if a8 == 4 {
		goto y
	}
	a9 = Fn9548(m, E, b+12, 6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = bc
A:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(bd-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 1
	c = be >> (uint(ah) % 32)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = bf >> (uint(ah) % 32)
	q = 0
	if c|d|d < q {
		goto B
	}
	if c == 0 {
		h = q
		goto c
	}
	if d == 0 {
		h = q
		goto c
	}
	if d == 0 {
		h = q
		goto c
	}
	ai = base.I32_div_u_s(int32(2147483647), d)
	if ai < c {
		h = 1
		goto c
	}
	bg = base.I32_div_u_s(ai, d)
	h = base.B2i32(bg < c)
c:
	aj = h
C:
	if aj != 0 {
		goto g
	}
	r = 0
	if d|c|c < r {
		goto D
	}
	if d == 0 {
		i = r
		goto d
	}
	if c == 0 {
		i = r
		goto d
	}
	if c == 0 {
		i = r
		goto d
	}
	ak = base.I32_div_u_s(int32(2147483647), c)
	if ak < d {
		i = 1
		goto d
	}
	bh = base.I32_div_u_s(ak, c)
	i = base.B2i32(bh < d)
d:
	al = i
E:
	if al != 0 {
		goto g
	}
	am = c + ag
	Fn2115(m, g, am, p, f)
	a = m.M
	an = ag - c
	Fn2115(m, g, an, p, f)
	a = m.M
	if c <= 0 {
		goto g
	}
	at = base.I64_extend_i32_s(d)
	au = at * at
	N = 1
	O = base.I64_extend_i32_s(c)
	av = O * au
	F = p
	G = p
	H = c
	w = av
	I = an
	J = am
	P = 0
	Q = av << (uint(N) % 64)
F:
	if 0 < w {
		goto G
	}
	ar = F
	as = G
	aw = w
	ax = P
H:
	K = 1
	ay = Q - au<<(uint(N)%64)
	s = ar
	t = as
	L = H - K
	az = aw + ay
	u = I + K
	v = J - K
	aA = ax
	aB = ay
I:
	Fn2115(m, g, u, t, f)
	a = m.M
	Fn2115(m, g, u, s, f)
	a = m.M
	Fn2115(m, g, v, t, f)
	a = m.M
	Fn2115(m, g, v, s, f)
	a = m.M
	if 0 < L {
		F = s
		G = t
		H = L
		w = az
		I = u
		J = v
		P = aA
		Q = aB
		goto F
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	goto k
y:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	f = ae
	goto A
z:
	af = 0
	Fn9525(m, 9, 6, af, af, E)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
B:
	aj = 1
	goto C
D:
	al = 1
	goto E
G:
	ao = 1
	ap = F - ao
	aq = G + ao
	R = P + O*O<<(uint(N)%64)
	S = w - R
	if 0 < S {
		s = ap
		t = aq
		L = H
		az = S
		u = I
		v = J
		aA = R
		aB = Q
		goto I
	}
	ar = ap
	as = aq
	aw = S
	ax = R
	goto H
}
func Fn2004(m *base.Module, l0 float64, l1 float64) float64 {
	c := m.M
	var q, f, a, y, i, j, z, A, B, C, d, D, k, l, E, F float64
	var G, H, e, r, b, s, t, u, v, n, w float64
	var x, I, g, o, J, K, h, p, L int32
	q = float64(0)
	if base.F64_ne(l0, q) != 0 {
		f = base.F64_mul(l0, float64(3.141592653589793))
		if base.F64_eq(f, float64(0)) != 0 {
			n = q
		} else {
			x = base.F64_lt(f, float64(0))
			if x != 0 {
				a = base.F64_neg(f)
			} else {
				a = f
			}
			if base.F64_lt(a, float64(8)) != 0 {
				n = base.F64_mul(f, base.F64_div(base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, float64(2701.1227108923235))), float64(-4.695753530642996e+06)))), float64(3.4132341823017006e+09)))), float64(-1.3229834803321265e+12)))), float64(2.9087952638347756e+14)))), float64(-3.588817569910106e+16)))), float64(2.3164335806340024e+18)))), float64(-6.672106568924916e+19)))), float64(5.811993540016061e+20)), base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, a), float64(1606.9315734814877)))), float64(1.5017935949985855e+06)))), float64(1.013863514358674e+09)))), float64(5.2437102621676495e+11)))), float64(2.0816612213076075e+14)))), float64(6.092061398917522e+16)))), float64(1.185770712190321e+19)))), float64(1.1623987080032122e+21))))
			} else {
				I = m.G0
				g = I - 16
				m.G0 = g
				o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
				if uint32(o) <= 1072243195 {
					if uint32(o) < 1045430272 {
						d = a
					} else {
						y = Fn27829(m, a, float64(0), 0)
						c = m.M
						d = y
					}
				} else {
					if 2146435072 <= uint32(o) {
						d = base.F64_sub(a, a)
					} else {
						J = Fn27828(m, a, g)
						c = m.M
						i = *(*float64)(unsafe.Add(c, uint32(g)+8))
						j = *(*float64)(unsafe.Add(c, uint32(g)))
						switch J&3 - 1 {
						case 0:
							A = Fn27827(m, j, i)
							c = m.M
							d = A
						case 1:
							B = Fn27829(m, j, i, 1)
							c = m.M
							d = base.F64_neg(B)
						case 2:
							C = Fn27827(m, j, i)
							c = m.M
							d = base.F64_neg(C)
						default:
							z = Fn27829(m, j, i, 1)
							c = m.M
							d = z
						}
					}
				}
				m.G0 = g + 16
				K = m.G0
				h = K - 16
				m.G0 = h
				p = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
				if uint32(p) <= 1072243195 {
					if uint32(p) < 1044816030 {
						e = float64(1)
					} else {
						D = Fn27827(m, a, float64(0))
						c = m.M
						e = D
					}
				} else {
					if 2146435072 <= uint32(p) {
						e = base.F64_sub(a, a)
					} else {
						L = Fn27828(m, a, h)
						c = m.M
						k = *(*float64)(unsafe.Add(c, uint32(h)+8))
						l = *(*float64)(unsafe.Add(c, uint32(h)))
						switch L&3 - 1 {
						case 0:
							F = Fn27829(m, l, k, 1)
							c = m.M
							e = base.F64_neg(F)
						case 1:
							G = Fn27827(m, l, k)
							c = m.M
							e = base.F64_neg(G)
						case 2:
							H = Fn27829(m, l, k, 1)
							c = m.M
							e = H
						default:
							E = Fn27827(m, l, k)
							c = m.M
							e = E
						}
					}
				}
				m.G0 = h + 16
				r = float64(0.7071067811865475)
				b = base.F64_div(float64(8), a)
				s = float64(35224.66491336798)
				t = base.F64_mul(b, b)
				u = base.F64_mul(base.F64_sqrt(base.F64_div(float64(2), base.F64_mul(a, float64(3.141592653589793)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(d, e), r), base.F64_div(base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, float64(1.2571716929145342))), float64(211.15291828539623)))), float64(4985.4832060594335)))), float64(31353.963110915956)))), float64(62758.84524716128)))), s), base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(t, float64(203.07751891347593)))), float64(4930.396490181089)))), float64(31240.406381904104)))), float64(62694.34695935605)))), s))), base.F64_mul(base.F64_mul(base.F64_add(d, e), r), base.F64_mul(b, base.F64_div(base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, float64(0.03532840052740124))), float64(4.568171629551227)))), float64(83.18989576738508)))), float64(425.98730116544425)))), float64(721.0391804904475)))), float64(351.17519143035526)), base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(t, float64(103.81875854621337)))), float64(1811.1867005523513)))), float64(9152.231701516992)))), float64(15414.177339265098)))), float64(7491.737417180912)))))))
				if x != 0 {
					v = base.F64_neg(u)
				} else {
					v = u
				}
				n = v
			}
		}
		w = base.F64_div(n, base.F64_add(l0, l0))
	} else {
		w = float64(0.7853981633974483)
	}
	return w
}
func Fn2185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, o, p, d, q, e, r, s, t, D, u, E, F, G, f int32
	var v, H, I, g, J, K, w, x, j, y, h, z, k, L, i, l int32
	var N, O, n, A, B, P, Q, b, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD int64
	C = m.G0
	c = C - 16
	m.G0 = c
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	o = 118
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(p)>>3) & 127
	if uint32(d) < uint32(o) {
		goto b
	}
	q = 246
c:
	e = q - d
	r = 3
	s = e << (uint(r) % 32)
	t = s + p
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = D + int32(uint32(e)>>29) + base.B2i32(uint32(t) < uint32(s))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	E = int32(uint32(u) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	G = F<<(uint(r)%32)&56 | u<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(G)
	f = 128 - d
	if uint32(f) <= uint32(e) {
		goto d
	}
	j = 0
	y = d
e:
	h = l1 + 40
	z = e - j
	if z != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = k + 80
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = L + base.B2i32(4294967215 < uint32(k))
	i = int32(uint32(k)>>3) & 127
	if 118 <= uint32(i) {
		goto h
	}
	n = 0
	A = i
i:
	B = 10 - n
	if B != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	R = int32(uint32(Q) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = int32(uint32(V) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = int32(uint32(aa) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = int32(uint32(af) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = int32(uint32(ak) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = int32(uint32(ap) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = int32(uint32(au) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aA = int32(uint32(az) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aC)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	return
b:
	q = o
	goto c
d:
	v = l1 + 40
	if f != 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[H].(func(*base.Module, int32, int32))(m, l1, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if uint32(d^255) < uint32(e) {
		goto n
	}
	x = f
o:
	j = x
	y = 0
	goto e
l:
	base.MemoryCopy(m, v+d, int32(20764544), f)
	goto m
a:
	return
n:
	g = f
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[J].(func(*base.Module, int32, int32))(m, l1, g+20764544)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = g + 128
	if uint32(g+255) < uint32(e) {
		g = w
		goto p
	}
	x = w
	goto o
f:
	base.MemoryCopy(m, y+h, j+20764544, z)
	goto g
h:
	l = 128 - i
	if l != 0 {
		goto q
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[N].(func(*base.Module, int32, int32))(m, l1, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = l
	A = 0
	goto i
q:
	base.MemoryCopy(m, i+h, c+6, l)
	goto r
j:
	base.MemoryCopy(m, A+h, c+6+n, B)
	goto k
}
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dl, dm, am int64
	var t, v, y, z, k, l, c, an, A, ao, B, ap, C, aq, D, ar int32
	var E, as, F, at, G, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, H, aR, aS, aT int32
	var n, o, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var I, J, a8, d, e, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var K, bz, bA, L, bB, bC, N, bD, bE, O, bF, bG, P, bH, bI, bJ int32
	var Q, R, bK, S, bL, bM, bN, bO, w, u, x, p, T, j, q, b int32
	var bP, U, bQ, V, bR, W, bS, X, bT, Y, bU, Z, bV, aa, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, ab, cj, ck, cl, r, s, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, ac, ad, cA, g, h, cB, cC int32
	var cD, cE, cF, i, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, ae, c1, c2, af, c3, c4, ag int32
	var c5, c6, ah, c7, c8, ai, c9, da, db, aj, ak, dc, al, dd, de, df int32
	var dg, dh, di, dj, dk int32
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+68)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+64)))
	am = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = base.I64_rotr(dl|dm<<(uint(am)%64)+base.I64_extend_i32_u(l2)<<3, am)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	v = l2 + t
	if uint32(v) <= 31 {
		goto a
	}
	if t == 0 {
		goto b
	}
	y = 32 - t
	if y != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+73))
	k = 16
	l = -16711936
	c = 8
	an = int32(uint32((z^base.I32_rotr(z, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(z, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an
	A = *(*int32)(unsafe.Add(a, uint32(l0)+77))
	ao = int32(uint32((A^base.I32_rotr(A, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(A, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	B = *(*int32)(unsafe.Add(a, uint32(l0)+81))
	ap = int32(uint32((B^base.I32_rotr(B, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(B, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	C = *(*int32)(unsafe.Add(a, uint32(l0)+85))
	aq = int32(uint32((C^base.I32_rotr(C, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(C, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+89))
	ar = int32(uint32((D^base.I32_rotr(D, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(D, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l0)+93))
	as = int32(uint32((E^base.I32_rotr(E, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(E, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = as
	F = *(*int32)(unsafe.Add(a, uint32(l0)+97))
	at = int32(uint32((F^base.I32_rotr(F, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(F, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at
	G = *(*int32)(unsafe.Add(a, uint32(l0)+101))
	au = int32(uint32((G^base.I32_rotr(G, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(G, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = at
	aE = as
	aF = ar
	aG = aq
	aH = ap
	aI = ao
	aJ = an
	aK = av
	aL = aw
	aM = ax
	aN = ay
	aO = az
	aP = aA
	aQ = au
	H = 0
	aR = aC
	aS = aB
e:
	aT = H << 11
	n = aT + 20769120
	o = aT + 20768096
	aU = aD
	aV = aE
	aW = aF
	aX = aG
	aY = aH
	aZ = aI
	a0 = aJ
	a1 = aK
	a2 = aL
	a3 = aM
	a4 = aN
	a5 = aO
	a6 = aP
	a7 = aQ
	I = aR
	J = -16
	a8 = aS
f:
	d = 255
	e = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(o+I&d<<(uint(e)%32))))
	ba = a9 ^ a8
	bb = *(*int32)(unsafe.Add(a, uint32(o+ba&d<<(uint(e)%32))))
	bc = bb ^ a6
	bd = *(*int32)(unsafe.Add(a, uint32(n+bc&d<<(uint(e)%32))))
	f = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	be = base.I32_rotr(bd^ba, f)
	bf = bd ^ a5
	bg = *(*int32)(unsafe.Add(a, uint32(n+bf&d<<(uint(e)%32))))
	bh = base.I32_rotr(bg^bc, f)
	bi = bg ^ a4
	bj = *(*int32)(unsafe.Add(a, uint32(o+bi&d<<(uint(e)%32))))
	bk = base.I32_rotr(bj^bf, f)
	bl = bj ^ a3
	bm = *(*int32)(unsafe.Add(a, uint32(o+bl&d<<(uint(e)%32))))
	bn = base.I32_rotr(bm^bi, f)
	bo = bm ^ a2
	bp = *(*int32)(unsafe.Add(a, uint32(n+bo&d<<(uint(e)%32))))
	bq = base.I32_rotr(bp^bl, f)
	br = bp ^ a1
	bs = *(*int32)(unsafe.Add(a, uint32(n+br&d<<(uint(e)%32))))
	bt = base.I32_rotr(bs^bo, f)
	bu = bs ^ a0
	bv = *(*int32)(unsafe.Add(a, uint32(o+bu&d<<(uint(e)%32))))
	bw = base.I32_rotr(bv^br, f)
	bx = bv ^ aZ
	by = *(*int32)(unsafe.Add(a, uint32(o+bx&d<<(uint(e)%32))))
	K = base.I32_rotr(by^bu, f)
	bz = by ^ aY
	bA = *(*int32)(unsafe.Add(a, uint32(n+bz&d<<(uint(e)%32))))
	L = base.I32_rotr(bA^bx, f)
	bB = bA ^ aX
	bC = *(*int32)(unsafe.Add(a, uint32(n+bB&d<<(uint(e)%32))))
	N = base.I32_rotr(bC^bz, f)
	bD = bC ^ aW
	bE = *(*int32)(unsafe.Add(a, uint32(o+bD&d<<(uint(e)%32))))
	O = base.I32_rotr(bE^bB, f)
	bF = bE ^ aV
	bG = *(*int32)(unsafe.Add(a, uint32(o+bF&d<<(uint(e)%32))))
	P = base.I32_rotr(bG^bD, f)
	bH = bG ^ aU
	bI = *(*int32)(unsafe.Add(a, uint32(n+bH&d<<(uint(e)%32))))
	bJ = a9 ^ a7 ^ bI
	Q = base.I32_rotr(bJ, f)
	R = base.I32_rotr(bF^bI, f)
	bK = *(*int32)(unsafe.Add(a, uint32(n+bJ&d<<(uint(e)%32))))
	S = base.I32_rotr(bK^bH, f)
	bL = base.I32_rotr(I^bb^bK, f)
	bM = J + 4
	if bM != 0 {
		aU = S
		aV = R
		aW = P
		aX = O
		aY = N
		aZ = L
		a0 = K
		a1 = bw
		a2 = bt
		a3 = bq
		a4 = bn
		a5 = bk
		a6 = bh
		a7 = Q
		I = bL
		J = bM
		a8 = be
		goto f
	}
	bN = H + 1
	if bN != 8 {
		aD = S
		aE = R
		aF = P
		aG = O
		aH = N
		aI = L
		aJ = K
		aK = bw
		aL = bt
		aM = bq
		aN = bn
		aO = bk
		aP = bh
		aQ = Q
		H = bN
		aR = bL
		aS = be
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K ^ av
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L ^ aw
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N ^ ax
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O ^ ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P ^ az
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R ^ aA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S ^ aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q ^ aC
	bO = 32
	base.MemoryFill(m, l0+bO, int32(0), bO)
	w = y
g:
	u = v & 31
	if uint32(w+32) <= uint32(l2) {
		goto h
	}
	dh = w
i:
	di = l0 + 73
	if u != 0 {
		goto j
	}
k:
	dj = 32 - u
	if dj != 0 {
		goto l
	}
m:
	dk = u
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(dk)
	return
a:
	if l2 == 0 {
		dk = v
		goto n
	}
	base.MemoryCopy(m, l0+t+73, l1, l2)
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(v)
	return
b:
	w = 0
	goto g
c:
	base.MemoryCopy(m, l0+73+t, l1, y)
	goto d
h:
	x = w
o:
	p = l1 + x
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	j = 16
	q = -16711936
	b = 8
	bP = int32(uint32((T^base.I32_rotr(T, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(T, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bP
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bQ = int32(uint32((U^base.I32_rotr(U, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(U, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	V = *(*int32)(unsafe.Add(a, uint32(p+b)))
	bR = int32(uint32((V^base.I32_rotr(V, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(V, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bR
	W = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bS = int32(uint32((W^base.I32_rotr(W, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(W, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS
	X = *(*int32)(unsafe.Add(a, uint32(p+j)))
	bT = int32(uint32((X^base.I32_rotr(X, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(X, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bT
	Y = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bU = int32(uint32((Y^base.I32_rotr(Y, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(Y, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bU
	Z = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bV = int32(uint32((Z^base.I32_rotr(Z, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(Z, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bV
	aa = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bW = int32(uint32((aa^base.I32_rotr(aa, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(aa, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = bV
	b6 = bU
	b7 = bT
	b8 = bS
	b9 = bR
	ca = bQ
	cb = bP
	cc = bX
	cd = bY
	ce = bZ
	cf = b0
	cg = b1
	ch = b2
	ci = bW
	ab = 0
	cj = b4
	ck = b3
p:
	cl = ab << 11
	r = cl + 20769120
	s = cl + 20768096
	cm = b5
	cn = b6
	co = b7
	cp = b8
	cq = b9
	cr = ca
	cs = cb
	ct = cc
	cu = cd
	cv = ce
	cw = cf
	cx = cg
	cy = ch
	cz = ci
	ac = cj
	ad = -16
	cA = ck
q:
	g = 255
	h = 2
	cB = *(*int32)(unsafe.Add(a, uint32(s+ac&g<<(uint(h)%32))))
	cC = cB ^ cA
	cD = *(*int32)(unsafe.Add(a, uint32(s+cC&g<<(uint(h)%32))))
	cE = cD ^ cy
	cF = *(*int32)(unsafe.Add(a, uint32(r+cE&g<<(uint(h)%32))))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[27])))
	cG = base.I32_rotr(cF^cC, i)
	cH = cF ^ cx
	cI = *(*int32)(unsafe.Add(a, uint32(r+cH&g<<(uint(h)%32))))
	cJ = base.I32_rotr(cI^cE, i)
	cK = cI ^ cw
	cL = *(*int32)(unsafe.Add(a, uint32(s+cK&g<<(uint(h)%32))))
	cM = base.I32_rotr(cL^cH, i)
	cN = cL ^ cv
	cO = *(*int32)(unsafe.Add(a, uint32(s+cN&g<<(uint(h)%32))))
	cP = base.I32_rotr(cO^cK, i)
	cQ = cO ^ cu
	cR = *(*int32)(unsafe.Add(a, uint32(r+cQ&g<<(uint(h)%32))))
	cS = base.I32_rotr(cR^cN, i)
	cT = cR ^ ct
	cU = *(*int32)(unsafe.Add(a, uint32(r+cT&g<<(uint(h)%32))))
	cV = base.I32_rotr(cU^cQ, i)
	cW = cU ^ cs
	cX = *(*int32)(unsafe.Add(a, uint32(s+cW&g<<(uint(h)%32))))
	cY = base.I32_rotr(cX^cT, i)
	cZ = cX ^ cr
	c0 = *(*int32)(unsafe.Add(a, uint32(s+cZ&g<<(uint(h)%32))))
	ae = base.I32_rotr(c0^cW, i)
	c1 = c0 ^ cq
	c2 = *(*int32)(unsafe.Add(a, uint32(r+c1&g<<(uint(h)%32))))
	af = base.I32_rotr(c2^cZ, i)
	c3 = c2 ^ cp
	c4 = *(*int32)(unsafe.Add(a, uint32(r+c3&g<<(uint(h)%32))))
	ag = base.I32_rotr(c4^c1, i)
	c5 = c4 ^ co
	c6 = *(*int32)(unsafe.Add(a, uint32(s+c5&g<<(uint(h)%32))))
	ah = base.I32_rotr(c6^c3, i)
	c7 = c6 ^ cn
	c8 = *(*int32)(unsafe.Add(a, uint32(s+c7&g<<(uint(h)%32))))
	ai = base.I32_rotr(c8^c5, i)
	c9 = c8 ^ cm
	da = *(*int32)(unsafe.Add(a, uint32(r+c9&g<<(uint(h)%32))))
	db = cB ^ cz ^ da
	aj = base.I32_rotr(db, i)
	ak = base.I32_rotr(c7^da, i)
	dc = *(*int32)(unsafe.Add(a, uint32(r+db&g<<(uint(h)%32))))
	al = base.I32_rotr(dc^c9, i)
	dd = base.I32_rotr(ac^cD^dc, i)
	de = ad + 4
	if de != 0 {
		cm = al
		cn = ak
		co = ai
		cp = ah
		cq = ag
		cr = af
		cs = ae
		ct = cY
		cu = cV
		cv = cS
		cw = cP
		cx = cM
		cy = cJ
		cz = aj
		ac = dd
		ad = de
		cA = cG
		goto q
	}
	df = ab + 1
	if df != 8 {
		b5 = al
		b6 = ak
		b7 = ai
		b8 = ah
		b9 = ag
		ca = af
		cb = ae
		cc = cY
		cd = cV
		ce = cS
		cf = cP
		cg = cM
		ch = cJ
		ci = aj
		ab = df
		cj = dd
		ck = cG
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae ^ bX
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af ^ bY
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag ^ bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah ^ b0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai ^ b1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak ^ b2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al ^ b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj ^ b4
	base.MemoryFill(m, l0+32, int32(0), int32(32))
	dg = x + 32
	if uint32(x - -64) <= uint32(l2) {
		x = dg
		goto o
	}
	dh = dg
	goto i
j:
	base.MemoryCopy(m, di, l1+dh, u)
	goto k
l:
	base.MemoryFill(m, di+u, int32(0), dj)
	goto m
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, ap, b, c, aq, ar, as, at, au, u, N, O, p, av, P, aw int32
	var v, Q, ax, ay, az, aA, w, R, aB, aC, aD, aE, aF, S, T, f int32
	var U, aG, j, x, V, aH, aI, q, W, X, Y, Z, C, aa, aJ, aK int32
	var aL, aM, aN, aO, i, aP, d, aQ, e, D, aR, y, aS, aT, aU, aV int32
	var aW, l, z, ab, aX, aY, ac, ad, r, aZ, s, E, a0, a1, h, a2 int32
	var F, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, ae, bf, bg int32
	var bh, af, ag, g, ah, bi, k, A, ai, bj, bk, t, aj, ak, al, am int32
	var G, an, bl, bm, bn, bo, n int32
	var B, bp, bq, H, I, J, K, o, ao float64
	_ = bg
	L = 0
	B = float64(0)
	ap = m.G0
	b = ap - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	c = l0 + 4
	Fn2363(m, b+12, b+8, l1, l2, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[28])) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < as {
		goto q
	}
	if l3 == 0 {
		goto c
	}
	au = m.G0
	u = au - 16
	m.G0 = u
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < 0 {
		v = N
		goto d
	}
	if uint32(l2) < uint32(O) {
		v = N
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn26911(m, p, p, u+12, l1, av, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(P != 15)&base.B2i32(p < P) != 0 {
		v = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	v = 1
d:
	m.G0 = u + 16
	if v != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 0 {
		goto r
	}
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[28])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 0 {
		goto c
	}
	Fn2379(m, l0, 8480684)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = 2
b:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = n
	m.G0 = b + 16
	return
a:
	return
q:
	Fn2379(m, l0, 9173229)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 2
	goto b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 != 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = m.G0
	d = aP - 96
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ <= 0 {
		goto u
	}
	J = B
v:
	m.G0 = d + 96
	if l3 != 0 {
		goto w
	}
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == 0 {
		K = J
		goto h
	}
	Fn9438(m, an)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	K = J
h:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[28])) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bn {
		goto y
	}
	o = base.F64_div(K, float64(1000))
	if base.F64_gt(o, float64(2.147483647e+09))|base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(o)
	n = 4
	goto b
r:
	Fn9438(m, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto s
t:
	R = Fn24946(m, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn24944(m, aC, R, aD, aE, l3, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l3 != 0 {
		goto A
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[28])) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 0 {
		goto E
	}
	Fn2379(m, l0, 8925453)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = 2
	goto b
A:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = 0
	aG = m.G0
	j = aG - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	if f < U {
		C = f
		goto i
	}
	if T < f {
		C = f
		goto i
	}
	x = 0
	if f == x {
		q = x
		goto e
	}
	if T <= f {
		q = f
		goto e
	}
	V = S + f<<1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if aH&64512 != 55296 {
		q = f
		goto e
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	q = f - base.B2i32(aI&64512 == 56320)
e:
	Fn26913(m, x, x, j+12, S, q, j+8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < X {
		goto F
	}
	Y = W
G:
	if X != 15 {
		goto H
	}
	Z = W
I:
	C = Z
i:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto B
F:
	Y = q
	goto G
H:
	Z = Y
	goto I
C:
	Fn9438(m, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto D
E:
	bp = Fn24922(m, R, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = bp
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	e = d + 32
	D = base.B2i32(i == -1)
	aR = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	y = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if y == 0 {
		goto J
	}
	if i < -1 {
		goto f
	}
	if base.B2i32(D == 0)&base.B2i32(i == -1) != 0 {
		goto f
	}
	if D == 0 {
		goto j
	}
	if i == -1 {
		goto j
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(y+i<<1))))
	if aT != 0 {
		goto f
	}
	l = i
	z = 8
k:
	if l <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	ab = z | -32
L:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l + base.B2i32(D != 0)
l:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 23988876
	if l3 != 0 {
		goto M
	}
	ac = 0
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	ad = 16
	r = d + ad
	aZ = m.G0
	s = aZ - ad
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, uint32(w)+76))
	if E == 0 {
		I = B
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	h = m.T0[a1].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if h == 0 {
		I = B
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	base.MemoryFill(m, h+4, int32(0), int32(120))
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	a5 = a4 & 240
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, w, e, h, r)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if F == a9 {
		H = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	bq = Fn22818(m, h, s+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bb <= 0 {
		H = bq
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	H = float64(0)
n:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	I = H
m:
	m.G0 = s + 16
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ae == -1 {
		goto O
	}
	if l3 != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
o:
	bg = Fn26647(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	J = I
	goto v
J:
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aS)
	goto l
j:
	if i != -1 {
		l = i
		z = 8
		goto k
	}
	aV = Fn26892(m, y)
	a = m.M
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	l = aV
	z = aW
	goto k
f:
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto l
K:
	ab = z&31 | l<<5
	goto L
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = aY
	goto N
O:
	if l3 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bf
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	goto Q
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = 0
	bi = m.G0
	k = bi - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	if g < ah {
		G = g
		goto p
	}
	if ag < g {
		G = g
		goto p
	}
	A = 0
	if g == A {
		t = A
		goto g
	}
	if ag <= g {
		t = g
		goto g
	}
	ai = af + g<<1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ai-2))))
	if bj&64512 != 55296 {
		t = g
		goto g
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	t = g - base.B2i32(bk&64512 == 56320)
g:
	Fn26913(m, A, A, k+12, af, t, k+8)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < ak {
		goto R
	}
	al = aj
S:
	if ak != 15 {
		goto T
	}
	am = aj
U:
	G = am
p:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	goto x
R:
	al = t
	goto S
T:
	am = al
	goto U
y:
	Fn2379(m, l0, 8925477)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = 2
	goto b
z:
	if base.F64_lt(o, float64(0)) != 0 {
		goto V
	}
	ao = base.F64_floor(o)
W:
	*(*float64)(unsafe.Add(a, uint32(l5))) = ao
	n = 5
	goto b
V:
	ao = base.F64_ceil(o)
	goto W
}
func Fn2523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, aY, k, C, aZ, D, a0, a1, af, ag, a2, E, F, c, a3, a4 int32
	var ah, ai, a5, p, b, aj, G, a6, a7, ak, a8, a9, x, ba, al, am int32
	var bb, an, y, ao, bc, bd, ap, H, e, aq, q, h, ar, I, as, at int32
	var be, au, J, i, bf, bg, bh, av, K, L, aw, ax, bi, ay, bj, N int32
	var r, bk, O, P, Q, az, aA, aB, R, aC, S, aD, T, bl, d, aE int32
	var f, U, g, aF, aG, aH, l, V, z, bm, n, aI, bn, bo, aJ, bp int32
	var aK, W, X, Y, Z, aL, bq, aa, aM, ab, j, s, br, bs, aN, aO int32
	var bt, bu, aP, o, A, aQ, aR, ac, aS, aT, bv, aU, ad, ae, aV, bw int32
	var aW, aX, t, u, v, w, bx int32
	B = 0
	aY = m.G0
	k = aY - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-5) <= 4294967292 {
		goto s
	}
	D = l0 + 48
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 == 6 {
		goto t
	}
	af = 1
	ag = Fn9542(m, D, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ag == 0 {
		aW = D
		aX = af
		goto i
	}
	E = ag
u:
	F = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a3 == 6 {
		goto v
	}
	ah = 2
	ai = Fn9542(m, F, ah)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai == 0 {
		aW = F
		aX = ah
		goto i
	}
	p = ai
w:
	b = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aj = 9355702
	if C == 2 {
		H = aj
		goto f
	}
	G = l0 + 80
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a6 == 4 {
		goto x
	}
	ak = 3
	a8 = Fn9548(m, G, k+12, ak)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto j
	}
	t = G
	u = 0
	v = ak
	w = 9
e:
	Fn9525(m, w, v, 0, u, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	return
s:
	Fn9524(m, 2, 4)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		t = B
		u = 0
		v = B
		w = 1
		goto e
	}
a:
	return
i:
	t = aW
	u = 4
	v = aX
	w = 9
	goto e
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = a1
	goto u
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	p = a4
	goto w
f:
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e == -2147483648 {
		goto k
	}
	aq = 16
	q = E + aq
	h = p + aq
	if 0 <= e {
		goto y
	}
	if 0-e <= c {
		goto g
	}
k:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
j:
	if C != 4 {
		H = aj
		goto f
	}
	x = l0 + 96
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ba != 6 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an != 0 {
		y = an
		goto l
	}
	ap = 0
A:
	H = ap + 16
	goto f
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a7
	goto j
l:
	ao = 16
	bc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bd = Fn27955(m, y+ao)
	a = m.M
	if bc == bd {
		ap = y
		goto A
	}
	t = x
	u = ao
	v = 4
	w = 9
	goto e
z:
	al = 4
	am = Fn9542(m, x, al)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if am != 0 {
		y = am
		goto l
	}
	t = x
	u = 16
	v = al
	w = 9
	goto e
g:
	ae = 0
	aV = Fn2538(m, q, c, h, b, e, ae, ae, ae, H)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if 0 <= aV {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	aR = 0
	if b == aR {
		goto C
	}
	ac = aR
D:
	aS = h + ac
	aT = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	if aT < 0 {
		goto m
	}
	if aT == 13 {
		goto E
	}
F:
	aU = ac + 1
	if b != aU {
		ac = aU
		goto D
	}
	ad = b
n:
	if ad < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ - q
	goto b
h:
	if A == 0 {
		goto c
	}
	aQ = A
	goto o
G:
	av = c - e
	if uint32(av) < uint32(b) {
		goto c
	}
	K = q + c
	if base.B2i32(1023 < uint32(av))&base.B2i32(9 <= uint32(b)) == 0 {
		goto H
	}
	T = 0
	bl = m.G0
	d = bl - 1024
	m.G0 = d
	aE = b - 1
	if uint32(K-i) <= uint32(aE) {
		goto I
	}
	f = b + 1
	U = -1024
J:
	g = d + U
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	aF = U + 32
	if aF != 0 {
		U = aF
		goto J
	}
	aG = 3
	aH = b & aG
	if uint32(aG) <= uint32(aE) {
		goto K
	}
	X = T
L:
	Y = b - X
	Z = h + X
	aL = aH
M:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*int32)(unsafe.Add(a, uint32(d+bq<<2))) = Y
	aa = 1
	aM = aL - aa
	if aM != 0 {
		Y = Y - aa
		Z = Z + aa
		aL = aM
		goto M
	}
N:
	ab = K - b
	if uint32(ab) < uint32(i) {
		goto O
	}
	j = i
P:
	s = 0
Q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j+s))))
	if br != bs {
		goto R
	}
	aN = s + 1
	if b != aN {
		s = aN
		goto Q
	}
	o = j
d:
	m.G0 = d + 1024
	A = o
	goto h
S:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bh = Fn27941(m, i, bg, c-e)
	a = m.M
	A = bh
	goto h
y:
	if c < e {
		goto k
	}
	ar = 0
	if c == ar {
		goto T
	}
	I = ar
U:
	as = q + I
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if at < 0 {
		goto p
	}
	if at == 13 {
		goto V
	}
W:
	au = I + 1
	if c != au {
		I = au
		goto U
	}
	J = c
q:
	if J < 0 {
		goto g
	}
	i = e + q
	switch b {
	case 0:
		A = i
		goto h
	case 1:
		goto S
	default:
		goto G
	}
T:
	J = c
	goto q
p:
	J = -1
	goto q
V:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	if be == 10 {
		goto p
	}
	goto W
H:
	L = K - b
	if uint32(L) < uint32(i) {
		goto c
	}
	aw = b - 2
	ax = 1
	bi = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	ay = b - ax
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+ay))))
	N = i
X:
	r = Fn27941(m, N, bi, L+ax-N)
	a = m.M
	if r == 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r+ay))))
	if bk == bj {
		goto Y
	}
Z:
	aD = r + 1
	if uint32(aD) <= uint32(L) {
		N = aD
		goto X
	}
	goto c
Y:
	O = 0
	if aw == O {
		S = O
		goto r
	}
	P = p + 17
	Q = r + 1
	az = aw
aa:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aA == aB {
		goto ab
	}
	S = aA - aB
r:
	if S == 0 {
		aQ = r
		goto o
	}
	goto Z
ab:
	R = 1
	aC = az - R
	if aC != 0 {
		P = P + R
		Q = Q + R
		az = aC
		goto aa
	}
	S = O
	goto r
I:
	o = T
	goto d
K:
	l = b
	V = T
ac:
	z = h + V
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = 2
	*(*int32)(unsafe.Add(a, uint32(d+bm<<(uint(n)%32)))) = l
	aI = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z+aI))))
	*(*int32)(unsafe.Add(a, uint32(d+bn<<(uint(n)%32)))) = l - aI
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z+n))))
	*(*int32)(unsafe.Add(a, uint32(d+bo<<(uint(n)%32)))) = l - n
	aJ = 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z+aJ))))
	*(*int32)(unsafe.Add(a, uint32(d+bp<<(uint(n)%32)))) = l - aJ
	aK = 4
	W = V + aK
	if b&-4 != W {
		l = l - aK
		V = W
		goto ac
	}
	if aH == 0 {
		goto N
	}
	X = W
	goto L
O:
	o = 0
	goto d
ad:
	o = aO
	goto d
R:
	if b == s {
		goto ae
	}
	aO = 0
	if j == ab {
		o = aO
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j+b))))
	bu = *(*int32)(unsafe.Add(a, uint32(d+bt<<2)))
	aP = j + bu
	if uint32(aP) <= uint32(ab) {
		j = aP
		goto P
	}
	goto ad
ae:
	o = j
	goto d
C:
	ad = b
	goto n
m:
	ad = -1
	goto n
E:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aS+1))))
	if bv == 10 {
		goto m
	}
	goto F
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	goto b
}
func Fn2932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, O, b, n, t, P, o, Q, R, u, S, T, p, U, V, v int32
	var W, X, w, x, y, z, A, B, Y, Z, aa, ab, ac, C, D, f int32
	var ad, ae, E, af, j, g, ag, ah, F, ai, aj, q, k, ak, al, G int32
	var am, an, r, s, ao, c, d, ap, aq, ar, h, as, at, i, au, H int32
	var I, J, K, av, aw, ax, e, ay, L int32
	var N int64
	_, _ = ab, am
	l = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto i
	}
	if n == 1 {
		goto b
	}
	o = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto j
	}
	u = 2
	S = Fn9548(m, o, b+4, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		w = o
		x = u
		goto k
	}
l:
	if n != 3 {
		goto b
	}
	p = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 4 {
		goto m
	}
	v = 3
	W = Fn9548(m, p, b, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	w = p
	x = v
k:
	y = 9
	z = w
	A = x
n:
	B = 0
	Fn9525(m, y, A, B, B, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = Fn2910(m, b+8, l0+48, aa, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&4194816 != 4194304 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto p
	}
	k = j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(k) <= 11 {
		goto r
	}
	G = 8589576
s:
	am = Fn9980(m, ak, G, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
i:
	t = 1
	Fn9524(m, t, 3)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		y = t
		z = l
		A = l
		goto n
	}
a:
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	e = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&64 != 0 {
		goto u
	}
	L = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto d
o:
	N = 0
	*(*int64)(unsafe.Add(a, _consts[30])) = N
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[31])) = D
	*(*int64)(unsafe.Add(a, _consts[32])) = N
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	if C&512 != 0 {
		goto e
	}
	if D == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		q = j
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		q = j
		goto g
	}
	Fn9438(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = aj
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = q
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[34])))
	G = al
	goto s
t:
	s = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+ao)+16)) = uint8(s)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == s {
		e = s
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ap) <= uint32(d) {
		goto w
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 1 {
		goto h
	}
	h = Fn9490(m, c, 1, d, 24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = at & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = h
	goto c
w:
	e = c
	goto c
h:
	i = Fn9485(m, d&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(H) {
		goto x
	}
	I = H
y:
	J = I + 1
	if J != 0 {
		goto z
	}
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = i
	goto c
x:
	I = d
	goto y
z:
	K = 16
	base.MemoryCopy(m, i+K, c+K, J)
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw - 1
	goto C
u:
	L = 6
	goto v
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, cl, cm, a4, cn, a5, f, g, a6, eo, ep, co, cp, cq, af, ag int32
	var eq, er, es, cr, a7, cs, a8, h, i, a9, et, eu, ct, cu, cv, ah int32
	var ai, ev, ew, ex, cw, ba, cx, bb, j, k, bc, ey, ez, cy, cz, cA int32
	var aj, ak, eA, eB, eC, cB, bd, cC, be, l, n, bf, eD, eE, cD, cE int32
	var cF, al, am, eF, eG, eH, cG, bg, cH, bh, o, p, bi, eI, eJ, cI int32
	var cJ, cK, an, ao, eK, eL, eM, cL, bj, cM, bk, q, r, bl, eN, eO int32
	var cN, cO, cP, ap, aq, eP, eQ, eR, cQ, bm, cR, bn, s, t, bo, eS int32
	var eT, cS, cT, cU, ar, as, eU, eV, eW, cV, bp, cW, bq, u, v, br int32
	var eX, eY, cX, cY, cZ, at, au, eZ, e0, e1, c0, bs, c1, bt, w, x int32
	var bu, e2, e3, c2, c3, c4, av, aw, e4, e5, e6, c5, bv, c6, bw, y int32
	var z, bx, e7, e8, c7, c8, c9, ax, ay, e9, fa, fb, da, by, db, bz int32
	var A, B, bA, fc, fd, dc, dd, de, az, aA, fe, ff, fg, df, bB, dg int32
	var bC, C, D, bD, fh, fi, dh, di, dj, aB, aC, fj, fk, fl, dk, bE int32
	var dl, bF, E, F, bG, fm, fn, dm, dn, do, aD, aE, fo, fp, fq, dp int32
	var bH, dq, bI, G, H, bJ, fr, fs, dr, ds, dt, aF, aG, ft, fu, fv int32
	var du, bK, dv, bL, I, J, bM, fw, fx, dw, dx, dy, aH, aI, fy, fz int32
	var fA, dz, bN, dA, bO, K, L, bP, fB, fC, dB, dC, dD, aJ, aK, fD int32
	var fE, fF, dE, bQ, dF, bR, N, O, bS, fG, fH, dG, dH, dI, aL, aM int32
	var fI, fJ, fK, dJ, bT, dK, bU, P, Q, bV, fL, fM, dL, dM, dN, aN int32
	var aO, fN, fO, fP, dO, bW, dP, bX, R, S, bY, fQ, fR, dQ, dR, dS int32
	var aP, aQ, fS, fT, fU, dT, bZ, dU, b0, T, U, b1, fV, fW, dV, dW int32
	var dX, aR, aS, fX, fY, fZ, dY, b2, dZ, b3, V, W, b4, f0, f1, d0 int32
	var d1, d2, aT, aU, f2, f3, f4, d3, b5, d4, b6, X, Y, b7, f5, f6 int32
	var d5, d6, d7, aV, aW, f7, f8, f9, d8, b8, d9, b9, Z, aa, ca, ga int32
	var gb, ea, eb, ec, aX, aY, gc, gd, ge, ed, cb, ee, cc, ab, ac, cd int32
	var gf, gg, ef, eg, eh, aZ, a0, gh, gi, gj, a1, ce, cf, ei, cg, ch int32
	var ci, ej, cj, ad, ae, ck, gk, gl, ek, el, em, a2, a3, gm, gn, gp int32
	var en, gq, c, d, gr, e, gs int32
	var gt int64
	b = l1 + 16
	if b != 0 {
		goto ac
	}
ad:
	c = 0
a:
	d = c
b:
	if d != 0 {
		goto ae
	}
	e = -1
af:
	if e == -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 2
	*(*int32)(unsafe.Add(a, _consts[36])) = 21953568
	*(*int32)(unsafe.Add(a, _consts[37])) = e
	if 23 < uint32(e) {
		goto B
	}
	if int32(base.Ui32(int32(16527361))>>(uint(e)%32))&1 == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[38])))
	gt = *(*int64)(unsafe.Add(a, uint32(gs)+4))
	*(*int64)(unsafe.Add(a, _consts[36])) = gt
B:
	return 0
ac:
	cl = 22737260
	cm = *(*int32)(unsafe.Add(a, _consts[39]))
	a4 = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if cn == a4 {
		af = b
		ag = a4
		goto c
	}
	a5 = cm + 1
	f = b
	g = cn
ah:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a6 == 0 {
		goto ai
	}
	if g == a6 {
		goto C
	}
	eo = Fn27806(m, g)
	a = m.M
	ep = Fn27806(m, a6)
	a = m.M
	if eo == ep {
		goto C
	}
	af = f
	ag = g
c:
	eq = Fn27806(m, ag)
	a = m.M
	er = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	es = Fn27806(m, er)
	a = m.M
	if eq-es == 0 {
		c = cl
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[40]))
	a7 = 0
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == a7 {
		ah = b
		ai = a7
		goto d
	}
	a8 = cr + 1
	h = b
	i = cs
aj:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a9 == 0 {
		goto ak
	}
	if i == a9 {
		goto D
	}
	et = Fn27806(m, i)
	a = m.M
	eu = Fn27806(m, a9)
	a = m.M
	if et == eu {
		goto D
	}
	ah = h
	ai = i
d:
	ev = Fn27806(m, ai)
	a = m.M
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ex = Fn27806(m, ew)
	a = m.M
	if ev-ex == 0 {
		d = 22737148
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, _consts[41]))
	ba = 0
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx == ba {
		aj = b
		ak = ba
		goto e
	}
	bb = cw + 1
	j = b
	k = cx
al:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bc == 0 {
		goto am
	}
	if k == bc {
		goto E
	}
	ey = Fn27806(m, k)
	a = m.M
	ez = Fn27806(m, bc)
	a = m.M
	if ey == ez {
		goto E
	}
	aj = j
	ak = k
e:
	eA = Fn27806(m, ak)
	a = m.M
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	eC = Fn27806(m, eB)
	a = m.M
	if eA-eC == 0 {
		d = 22737176
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[42]))
	bd = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if cC == bd {
		al = b
		am = bd
		goto f
	}
	be = cB + 1
	l = b
	n = cC
an:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bf == 0 {
		goto ao
	}
	if n == bf {
		goto F
	}
	eD = Fn27806(m, n)
	a = m.M
	eE = Fn27806(m, bf)
	a = m.M
	if eD == eE {
		goto F
	}
	al = l
	am = n
f:
	eF = Fn27806(m, am)
	a = m.M
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	eH = Fn27806(m, eG)
	a = m.M
	if eF-eH == 0 {
		d = 22737288
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, _consts[43]))
	bg = 0
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if cH == bg {
		an = b
		ao = bg
		goto g
	}
	bh = cG + 1
	o = b
	p = cH
ap:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bi == 0 {
		goto aq
	}
	if p == bi {
		goto G
	}
	eI = Fn27806(m, p)
	a = m.M
	eJ = Fn27806(m, bi)
	a = m.M
	if eI == eJ {
		goto G
	}
	an = o
	ao = p
g:
	eK = Fn27806(m, ao)
	a = m.M
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	eM = Fn27806(m, eL)
	a = m.M
	if eK-eM == 0 {
		d = 22737316
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[44]))
	bj = 0
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if cM == bj {
		ap = b
		aq = bj
		goto h
	}
	bk = cL + 1
	q = b
	r = cM
ar:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bl == 0 {
		goto as
	}
	if r == bl {
		goto H
	}
	eN = Fn27806(m, r)
	a = m.M
	eO = Fn27806(m, bl)
	a = m.M
	if eN == eO {
		goto H
	}
	ap = q
	aq = r
h:
	eP = Fn27806(m, aq)
	a = m.M
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	eR = Fn27806(m, eQ)
	a = m.M
	if eP-eR == 0 {
		d = 22737120
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[45]))
	bm = 0
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if cR == bm {
		ar = b
		as = bm
		goto i
	}
	bn = cQ + 1
	s = b
	t = cR
at:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bo == 0 {
		goto au
	}
	if t == bo {
		goto I
	}
	eS = Fn27806(m, t)
	a = m.M
	eT = Fn27806(m, bo)
	a = m.M
	if eS == eT {
		goto I
	}
	ar = s
	as = t
i:
	eU = Fn27806(m, as)
	a = m.M
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	eW = Fn27806(m, eV)
	a = m.M
	if eU-eW == 0 {
		d = 22737092
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, _consts[46]))
	bp = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if cW == bp {
		at = b
		au = bp
		goto j
	}
	bq = cV + 1
	u = b
	v = cW
av:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if br == 0 {
		goto aw
	}
	if v == br {
		goto J
	}
	eX = Fn27806(m, v)
	a = m.M
	eY = Fn27806(m, br)
	a = m.M
	if eX == eY {
		goto J
	}
	at = u
	au = v
j:
	eZ = Fn27806(m, au)
	a = m.M
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	e1 = Fn27806(m, e0)
	a = m.M
	if eZ-e1 == 0 {
		d = 22737232
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[47]))
	bs = 0
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if c1 == bs {
		av = b
		aw = bs
		goto k
	}
	bt = c0 + 1
	w = b
	x = c1
ax:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bu == 0 {
		goto ay
	}
	if x == bu {
		goto K
	}
	e2 = Fn27806(m, x)
	a = m.M
	e3 = Fn27806(m, bu)
	a = m.M
	if e2 == e3 {
		goto K
	}
	av = w
	aw = x
k:
	e4 = Fn27806(m, aw)
	a = m.M
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	e6 = Fn27806(m, e5)
	a = m.M
	if e4-e6 == 0 {
		d = 22737400
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[48]))
	bv = 0
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if c6 == bv {
		ax = b
		ay = bv
		goto l
	}
	bw = c5 + 1
	y = b
	z = c6
az:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bx == 0 {
		goto aA
	}
	if z == bx {
		goto L
	}
	e7 = Fn27806(m, z)
	a = m.M
	e8 = Fn27806(m, bx)
	a = m.M
	if e7 == e8 {
		goto L
	}
	ax = y
	ay = z
l:
	e9 = Fn27806(m, ay)
	a = m.M
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	fb = Fn27806(m, fa)
	a = m.M
	if e9-fb == 0 {
		d = 22737344
		goto b
	}
	da = *(*int32)(unsafe.Add(a, _consts[49]))
	by = 0
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if db == by {
		az = b
		aA = by
		goto m
	}
	bz = da + 1
	A = b
	B = db
aB:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bA == 0 {
		goto aC
	}
	if B == bA {
		goto M
	}
	fc = Fn27806(m, B)
	a = m.M
	fd = Fn27806(m, bA)
	a = m.M
	if fc == fd {
		goto M
	}
	az = A
	aA = B
m:
	fe = Fn27806(m, aA)
	a = m.M
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	fg = Fn27806(m, ff)
	a = m.M
	if fe-fg == 0 {
		d = 22737372
		goto b
	}
	df = *(*int32)(unsafe.Add(a, _consts[50]))
	bB = 0
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if dg == bB {
		aB = b
		aC = bB
		goto n
	}
	bC = df + 1
	C = b
	D = dg
aD:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bD == 0 {
		goto aE
	}
	if D == bD {
		goto N
	}
	fh = Fn27806(m, D)
	a = m.M
	fi = Fn27806(m, bD)
	a = m.M
	if fh == fi {
		goto N
	}
	aB = C
	aC = D
n:
	fj = Fn27806(m, aC)
	a = m.M
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fl = Fn27806(m, fk)
	a = m.M
	if fj-fl == 0 {
		d = 22737204
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[51]))
	bE = 0
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if dl == bE {
		aD = b
		aE = bE
		goto o
	}
	bF = dk + 1
	E = b
	F = dl
aF:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bG == 0 {
		goto aG
	}
	if F == bG {
		goto O
	}
	fm = Fn27806(m, F)
	a = m.M
	fn = Fn27806(m, bG)
	a = m.M
	if fm == fn {
		goto O
	}
	aD = E
	aE = F
o:
	fo = Fn27806(m, aE)
	a = m.M
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	fq = Fn27806(m, fp)
	a = m.M
	if fo-fq == 0 {
		c = cl
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[52]))
	bH = 0
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if dq == bH {
		aF = b
		aG = bH
		goto p
	}
	bI = dp + 1
	G = b
	H = dq
aH:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bJ == 0 {
		goto aI
	}
	if H == bJ {
		goto P
	}
	fr = Fn27806(m, H)
	a = m.M
	fs = Fn27806(m, bJ)
	a = m.M
	if fr == fs {
		goto P
	}
	aF = G
	aG = H
p:
	ft = Fn27806(m, aG)
	a = m.M
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	fv = Fn27806(m, fu)
	a = m.M
	if ft-fv == 0 {
		c = 22737148
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[53]))
	bK = 0
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv == bK {
		aH = b
		aI = bK
		goto q
	}
	bL = du + 1
	I = b
	J = dv
aJ:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bM == 0 {
		goto aK
	}
	if J == bM {
		goto Q
	}
	fw = Fn27806(m, J)
	a = m.M
	fx = Fn27806(m, bM)
	a = m.M
	if fw == fx {
		goto Q
	}
	aH = I
	aI = J
q:
	fy = Fn27806(m, aI)
	a = m.M
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	fA = Fn27806(m, fz)
	a = m.M
	if fy-fA == 0 {
		c = 22737176
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[54]))
	bN = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if dA == bN {
		aJ = b
		aK = bN
		goto r
	}
	bO = dz + 1
	K = b
	L = dA
aL:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bP == 0 {
		goto aM
	}
	if L == bP {
		goto R
	}
	fB = Fn27806(m, L)
	a = m.M
	fC = Fn27806(m, bP)
	a = m.M
	if fB == fC {
		goto R
	}
	aJ = K
	aK = L
r:
	fD = Fn27806(m, aK)
	a = m.M
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	fF = Fn27806(m, fE)
	a = m.M
	if fD-fF == 0 {
		c = 22737288
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[55]))
	bQ = 0
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if dF == bQ {
		aL = b
		aM = bQ
		goto s
	}
	bR = dE + 1
	N = b
	O = dF
aN:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bS == 0 {
		goto aO
	}
	if O == bS {
		goto S
	}
	fG = Fn27806(m, O)
	a = m.M
	fH = Fn27806(m, bS)
	a = m.M
	if fG == fH {
		goto S
	}
	aL = N
	aM = O
s:
	fI = Fn27806(m, aM)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fK = Fn27806(m, fJ)
	a = m.M
	if fI-fK == 0 {
		c = 22737316
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[56]))
	bT = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if dK == bT {
		aN = b
		aO = bT
		goto t
	}
	bU = dJ + 1
	P = b
	Q = dK
aP:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bV == 0 {
		goto aQ
	}
	if Q == bV {
		goto T
	}
	fL = Fn27806(m, Q)
	a = m.M
	fM = Fn27806(m, bV)
	a = m.M
	if fL == fM {
		goto T
	}
	aN = P
	aO = Q
t:
	fN = Fn27806(m, aO)
	a = m.M
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	fP = Fn27806(m, fO)
	a = m.M
	if fN-fP == 0 {
		c = 22737120
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, _consts[57]))
	bW = 0
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if dP == bW {
		aP = b
		aQ = bW
		goto u
	}
	bX = dO + 1
	R = b
	S = dP
aR:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bY == 0 {
		goto aS
	}
	if S == bY {
		goto U
	}
	fQ = Fn27806(m, S)
	a = m.M
	fR = Fn27806(m, bY)
	a = m.M
	if fQ == fR {
		goto U
	}
	aP = R
	aQ = S
u:
	fS = Fn27806(m, aQ)
	a = m.M
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	fU = Fn27806(m, fT)
	a = m.M
	if fS-fU == 0 {
		c = 22737092
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, _consts[58]))
	bZ = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if dU == bZ {
		aR = b
		aS = bZ
		goto v
	}
	b0 = dT + 1
	T = b
	U = dU
aT:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b1 == 0 {
		goto aU
	}
	if U == b1 {
		goto V
	}
	fV = Fn27806(m, U)
	a = m.M
	fW = Fn27806(m, b1)
	a = m.M
	if fV == fW {
		goto V
	}
	aR = T
	aS = U
v:
	fX = Fn27806(m, aS)
	a = m.M
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fZ = Fn27806(m, fY)
	a = m.M
	if fX-fZ == 0 {
		c = 22737232
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, _consts[59]))
	b2 = 0
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if dZ == b2 {
		aT = b
		aU = b2
		goto w
	}
	b3 = dY + 1
	V = b
	W = dZ
aV:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b4 == 0 {
		goto aW
	}
	if W == b4 {
		goto W
	}
	f0 = Fn27806(m, W)
	a = m.M
	f1 = Fn27806(m, b4)
	a = m.M
	if f0 == f1 {
		goto W
	}
	aT = V
	aU = W
w:
	f2 = Fn27806(m, aU)
	a = m.M
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	f4 = Fn27806(m, f3)
	a = m.M
	if f2-f4 == 0 {
		c = 22737400
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[60]))
	b5 = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if d4 == b5 {
		aV = b
		aW = b5
		goto x
	}
	b6 = d3 + 1
	X = b
	Y = d4
aX:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b7 == 0 {
		goto aY
	}
	if Y == b7 {
		goto X
	}
	f5 = Fn27806(m, Y)
	a = m.M
	f6 = Fn27806(m, b7)
	a = m.M
	if f5 == f6 {
		goto X
	}
	aV = X
	aW = Y
x:
	f7 = Fn27806(m, aW)
	a = m.M
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	f9 = Fn27806(m, f8)
	a = m.M
	if f7-f9 == 0 {
		c = 22737344
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[61]))
	b8 = 0
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if d9 == b8 {
		aX = b
		aY = b8
		goto y
	}
	b9 = d8 + 1
	Z = b
	aa = d9
aZ:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ca == 0 {
		goto a0
	}
	if aa == ca {
		goto Y
	}
	ga = Fn27806(m, aa)
	a = m.M
	gb = Fn27806(m, ca)
	a = m.M
	if ga == gb {
		goto Y
	}
	aX = Z
	aY = aa
y:
	gc = Fn27806(m, aY)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ge = Fn27806(m, gd)
	a = m.M
	if gc-ge == 0 {
		c = 22737372
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[62]))
	cb = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ee == cb {
		aZ = b
		a0 = cb
		goto z
	}
	cc = ed + 1
	ab = b
	ac = ee
a1:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cd == 0 {
		goto a2
	}
	if ac == cd {
		goto Z
	}
	gf = Fn27806(m, ac)
	a = m.M
	gg = Fn27806(m, cd)
	a = m.M
	if gf == gg {
		goto Z
	}
	aZ = ab
	a0 = ac
z:
	gh = Fn27806(m, a0)
	a = m.M
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	gj = Fn27806(m, gi)
	a = m.M
	if gh-gj == 0 {
		c = 22737204
		goto a
	}
	a1 = 1
	ce = 22737260
a3:
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if cf == 0 {
		goto aa
	}
	ei = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ei == 0 {
		goto aa
	}
	cg = ei
	ch = cf + 4
a4:
	ci = 0
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if ej == ci {
		a2 = b
		a3 = ci
		goto A
	}
	cj = cg + 1
	ad = b
	ae = ej
a5:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ck == 0 {
		goto a6
	}
	if ae == ck {
		goto ab
	}
	gk = Fn27806(m, ae)
	a = m.M
	gl = Fn27806(m, ck)
	a = m.M
	if gk == gl {
		goto ab
	}
	a2 = ad
	a3 = ae
A:
	gm = Fn27806(m, a3)
	a = m.M
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	gp = Fn27806(m, gn)
	a = m.M
	if gm-gp == 0 {
		c = ce
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(ch)))
	if en != 0 {
		cg = en
		ch = ch + 4
		goto a4
	}
aa:
	gq = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[63])))
	if a1 != 12 {
		a1 = a1 + 1
		ce = gq
		goto a3
	}
	goto ad
a7:
	af = cp
	ag = a4
	goto c
ai:
	af = f
	ag = g
	goto c
C:
	co = 1
	cp = f + co
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cq != 0 {
		a5 = a5 + co
		f = cp
		g = cq
		goto ah
	}
	goto a7
a8:
	ah = cu
	ai = a7
	goto d
ak:
	ah = h
	ai = i
	goto d
D:
	ct = 1
	cu = h + ct
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cv != 0 {
		a8 = a8 + ct
		h = cu
		i = cv
		goto aj
	}
	goto a8
a9:
	aj = cz
	ak = ba
	goto e
am:
	aj = j
	ak = k
	goto e
E:
	cy = 1
	cz = j + cy
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cA != 0 {
		bb = bb + cy
		j = cz
		k = cA
		goto al
	}
	goto a9
ba:
	al = cE
	am = bd
	goto f
ao:
	al = l
	am = n
	goto f
F:
	cD = 1
	cE = l + cD
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cF != 0 {
		be = be + cD
		l = cE
		n = cF
		goto an
	}
	goto ba
bb:
	an = cJ
	ao = bg
	goto g
aq:
	an = o
	ao = p
	goto g
G:
	cI = 1
	cJ = o + cI
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cK != 0 {
		bh = bh + cI
		o = cJ
		p = cK
		goto ap
	}
	goto bb
bc:
	ap = cO
	aq = bj
	goto h
as:
	ap = q
	aq = r
	goto h
H:
	cN = 1
	cO = q + cN
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cP != 0 {
		bk = bk + cN
		q = cO
		r = cP
		goto ar
	}
	goto bc
bd:
	ar = cT
	as = bm
	goto i
au:
	ar = s
	as = t
	goto i
I:
	cS = 1
	cT = s + cS
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cU != 0 {
		bn = bn + cS
		s = cT
		t = cU
		goto at
	}
	goto bd
be:
	at = cY
	au = bp
	goto j
aw:
	at = u
	au = v
	goto j
J:
	cX = 1
	cY = u + cX
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if cZ != 0 {
		bq = bq + cX
		u = cY
		v = cZ
		goto av
	}
	goto be
bf:
	av = c3
	aw = bs
	goto k
ay:
	av = w
	aw = x
	goto k
K:
	c2 = 1
	c3 = w + c2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if c4 != 0 {
		bt = bt + c2
		w = c3
		x = c4
		goto ax
	}
	goto bf
bg:
	ax = c8
	ay = bv
	goto l
aA:
	ax = y
	ay = z
	goto l
L:
	c7 = 1
	c8 = y + c7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if c9 != 0 {
		bw = bw + c7
		y = c8
		z = c9
		goto az
	}
	goto bg
bh:
	az = dd
	aA = by
	goto m
aC:
	az = A
	aA = B
	goto m
M:
	dc = 1
	dd = A + dc
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if de != 0 {
		bz = bz + dc
		A = dd
		B = de
		goto aB
	}
	goto bh
bi:
	aB = di
	aC = bB
	goto n
aE:
	aB = C
	aC = D
	goto n
N:
	dh = 1
	di = C + dh
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dj != 0 {
		bC = bC + dh
		C = di
		D = dj
		goto aD
	}
	goto bi
bj:
	aD = dn
	aE = bE
	goto o
aG:
	aD = E
	aE = F
	goto o
O:
	dm = 1
	dn = E + dm
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if do != 0 {
		bF = bF + dm
		E = dn
		F = do
		goto aF
	}
	goto bj
bk:
	aF = ds
	aG = bH
	goto p
aI:
	aF = G
	aG = H
	goto p
P:
	dr = 1
	ds = G + dr
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if dt != 0 {
		bI = bI + dr
		G = ds
		H = dt
		goto aH
	}
	goto bk
bl:
	aH = dx
	aI = bK
	goto q
aK:
	aH = I
	aI = J
	goto q
Q:
	dw = 1
	dx = I + dw
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dy != 0 {
		bL = bL + dw
		I = dx
		J = dy
		goto aJ
	}
	goto bl
bm:
	aJ = dC
	aK = bN
	goto r
aM:
	aJ = K
	aK = L
	goto r
R:
	dB = 1
	dC = K + dB
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if dD != 0 {
		bO = bO + dB
		K = dC
		L = dD
		goto aL
	}
	goto bm
bn:
	aL = dH
	aM = bQ
	goto s
aO:
	aL = N
	aM = O
	goto s
S:
	dG = 1
	dH = N + dG
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if dI != 0 {
		bR = bR + dG
		N = dH
		O = dI
		goto aN
	}
	goto bn
bo:
	aN = dM
	aO = bT
	goto t
aQ:
	aN = P
	aO = Q
	goto t
T:
	dL = 1
	dM = P + dL
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dN != 0 {
		bU = bU + dL
		P = dM
		Q = dN
		goto aP
	}
	goto bo
bp:
	aP = dR
	aQ = bW
	goto u
aS:
	aP = R
	aQ = S
	goto u
U:
	dQ = 1
	dR = R + dQ
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if dS != 0 {
		bX = bX + dQ
		R = dR
		S = dS
		goto aR
	}
	goto bp
bq:
	aR = dW
	aS = bZ
	goto v
aU:
	aR = T
	aS = U
	goto v
V:
	dV = 1
	dW = T + dV
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if dX != 0 {
		b0 = b0 + dV
		T = dW
		U = dX
		goto aT
	}
	goto bq
br:
	aT = d1
	aU = b2
	goto w
aW:
	aT = V
	aU = W
	goto w
W:
	d0 = 1
	d1 = V + d0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if d2 != 0 {
		b3 = b3 + d0
		V = d1
		W = d2
		goto aV
	}
	goto br
bs:
	aV = d6
	aW = b5
	goto x
aY:
	aV = X
	aW = Y
	goto x
X:
	d5 = 1
	d6 = X + d5
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if d7 != 0 {
		b6 = b6 + d5
		X = d6
		Y = d7
		goto aX
	}
	goto bs
bt:
	aX = eb
	aY = b8
	goto y
a0:
	aX = Z
	aY = aa
	goto y
Y:
	ea = 1
	eb = Z + ea
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ec != 0 {
		b9 = b9 + ea
		Z = eb
		aa = ec
		goto aZ
	}
	goto bt
bu:
	aZ = eg
	a0 = cb
	goto z
a2:
	aZ = ab
	a0 = ac
	goto z
Z:
	ef = 1
	eg = ab + ef
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if eh != 0 {
		cc = cc + ef
		ab = eg
		ac = eh
		goto a1
	}
	goto bu
bv:
	a2 = el
	a3 = ci
	goto A
a6:
	a2 = ad
	a3 = ae
	goto A
ab:
	ek = 1
	el = ad + ek
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if em != 0 {
		cj = cj + ek
		ad = el
		ae = em
		goto a5
	}
	goto bv
ae:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	e = gr
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	return -1
}
func Fn4341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, B, c, k, C, l, D, E, b, h, F, G, n, H, I, o int32
	var p, q, r, J, K, L, N, s, d, O, t, P, Q, R, i, S int32
	var T, U, V, u, W, v, X, Y, Z, aa, e, f, ab, w, ac, ad int32
	var ae, af, g, ag, ah, ai, aj, x, ak, y, al, am, an, ao, ap, aq int32
	var z, ar, A, as, at, au, av, aw, ax int32
	_ = an
	j = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	k = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != k {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(E-8)))
	h = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 4 {
		goto g
	}
	n = 1
	H = Fn9548(m, h, c+12, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
	o = 9
	p = h
	q = n
h:
	r = 0
	Fn9525(m, o, q, r, r, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	K = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch u - 3 {
	case 0:
		goto l
	default:
	case 5:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 16:
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, b, u, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	switch at + 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto a
	}
f:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		o = k
		p = j
		q = j
		goto h
	}
b:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto c
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == s {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto d
	}
	Fn11207(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto j
w:
	Fn11591(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto d
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aq&32 != 0 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto a
s:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto a
p:
	ad = Fn11253(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 == 0 {
		goto z
	}
A:
	Fn9591(m, l1, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aj == 0 {
		goto a
	}
	x = b + 72
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ak != 0 {
		goto B
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = Fn11300(m, am, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = Fn9485(m, e&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = f + 16
	if e != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(ac)
	goto a
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto a
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto a
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto F
	}
	v = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto a
F:
	v = 3
	goto G
D:
	base.MemoryCopy(m, w, aa, e)
	goto E
z:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	goto A
B:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
	goto C
x:
	z = 3
	goto y
t:
	Fn4326(m, b, 0, 9204058, 8542337)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
v:
	Fn4326(m, b, 0, 9204058, 8785354)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
u:
	av = Fn27948(m, b+32, 9209722)
	a = m.M
	if av != 0 {
		goto H
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
H:
	Fn4327(m, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, J, l, b, d, e, K, p, L, N, q, O, P, r, Q, f int32
	var g, R, s, S, T, t, U, V, u, W, h, i, X, v, Y, Z int32
	var w, aa, ab, ac, ad, x, ae, y, af, z, ag, A, ah, B, C, ai int32
	var D, aj, E, ak, F, al, am, an, n, j, k, ao, G, ap, H, aq int32
	var I, c int32
	o = 0
	J = m.G0
	l = J - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19:
		c = o
		goto c
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 14:
		goto i
	case 20:
		goto j
	case 21:
		goto k
	default:
	}
	switch l1 - 1000 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = o
	case 14:
		goto n
	}
c:
	m.G0 = l + 16
	return c
a:
	c = 1
	goto c
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aq&16 != 0 {
		goto o
	}
	I = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = I
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+716))
	n = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if n != 0 {
		goto q
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H
	c = H
	goto c
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&32 != 0 {
		goto r
	}
	F = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	goto a
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&8 != 0 {
		goto t
	}
	E = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	goto a
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai&4 != 0 {
		goto v
	}
	D = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	goto a
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	B = 1
	if ah&B != 0 {
		goto x
	}
	C = 536870912
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	c = B
	goto c
d:
	z = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ag&z != 0 {
		goto z
	}
	A = z
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A
	goto a
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+96))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, w, l+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto B
	}
	Fn4423(m, l0, 0, 8978037, 536)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = -1
	goto c
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+100))
	u = m.T0[V].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	h = Fn27955(m, u)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	v = i + 16
	if h != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(v+h))) = uint8(Y)
	goto a
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+92))
	r = m.T0[P].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = Fn27955(m, r)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	if f != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(S)
	goto a
f:
	d = Fn27955(m, 9210321)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(L)
	goto a
b:
	return 0
G:
	base.MemoryCopy(m, p, int32(9210321), d)
	goto H
E:
	base.MemoryCopy(m, s, r, f)
	goto F
C:
	base.MemoryCopy(m, v, u, h)
	goto D
B:
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ae&64 != 0 {
		goto I
	}
	y = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	goto a
I:
	y = 6
	goto J
z:
	A = 3
	goto A
x:
	C = 1073741824
	goto y
v:
	D = 3
	goto w
t:
	E = 3
	goto u
r:
	F = 3
	goto s
q:
	j = Fn27955(m, n)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	G = k + 16
	if j != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j+G))) = uint8(ap)
	goto a
K:
	base.MemoryCopy(m, G, n, j)
	goto L
o:
	I = 3
	goto p
}
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, b, e, j, y, z, A, B, C, D, E, F, k, G, H int32
	var I, J, l, K, L, N, c, O, P, n, Q, R, S, T, U, o int32
	var V, W, p, q, X, Y, g, Z, aa, ab, ac, ad, d, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, at, au, av int32
	var aw, r, ax, s, t, ay, az, aA, aB, aC, u, aD, aE, v, aF, w int32
	var aG, h int32
	_, _ = K, ao
	i = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = -1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == i {
		h = j
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= l1 {
		h = j
		goto e
	}
	A = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+l1<<2)))
	Fn9572(m, l2, 8890136, 9, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = Fn27116(m, F, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9572(m, l2, 8890120, 15, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	K = Fn11843(m, b+28, l, 8951865, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn27097(m, J, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ad+l1<<2)))
	if d <= 699 {
		goto i
	}
	if d <= 1081 {
		goto j
	}
	if d == 1082 {
		goto k
	}
	if d != 1114 {
		goto d
	}
	Fn9577(m, l2, 8808405, 11, 8627450)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	u = 2
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+l1<<(uint(u)%32))))
	v = aE - 16
	if uint32(v) <= 10 {
		goto l
	}
	w = u
m:
	Fn9572(m, l2, 8808118, 8, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = 1
e:
	m.G0 = b + 32
	return h
a:
	return 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	V = Fn27123(m, c, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 1 {
		goto o
	}
p:
	Fn27076(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
g:
	if c == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = P
r:
	if n == 2 {
		goto n
	}
	Fn27076(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
q:
	n = 7
	goto r
s:
	g = Fn9494(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn27076(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	Fn9577(m, l2, 8837524, 5, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
o:
	p = 0
	q = Fn27121(m, c, p, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q != 0 {
		goto s
	}
	goto p
t:
	Fn9577(m, l2, 8808405, 11, 8620940)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ao = Fn11843(m, b+24, 0, 8430522, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn27097(m, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	r = aw
v:
	if r != 2 {
		goto f
	}
	if f == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	s = ax
x:
	if s != 1 {
		goto f
	}
	t = 0
	ay = Fn27121(m, f, t, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn9577(m, l2, 8808405, 11, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	Fn27076(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	if d == 1043 {
		goto t
	}
	goto d
k:
	Fn9577(m, l2, 8808405, 11, 8793099)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
z:
	Fn9577(m, l2, 8808405, 11, 8436020)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
A:
	Fn9577(m, l2, 8808405, 11, 9160410)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
B:
	Fn9577(m, l2, 8808405, 11, 9177175)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
C:
	Fn9577(m, l2, 8808405, 11, 9177126)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
D:
	Fn9577(m, l2, 8808405, 11, 9188557)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
E:
	Fn9577(m, l2, 8808405, 11, 9160374)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
F:
	Fn9577(m, l2, 8808405, 11, 9003597)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
G:
	Fn9577(m, l2, 8808405, 11, 8704188)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
i:
	switch d - 16 {
	case 0:
		goto G
	case 1:
		goto F
	default:
		goto d
	case 4:
		goto E
	case 5:
		goto D
	case 7:
		goto C
	case 9:
		goto z
	}
j:
	switch d - 700 {
	case 0:
		goto B
	case 1:
		goto A
	default:
		goto y
	}
u:
	r = 7
	goto v
w:
	s = 0
	goto x
l:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[66]))))
	w = aF
	goto m
}
func Fn6527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int32
	var ae, e, af, o, u, ag, y, z, ah, c, ai, aj, ak, j, f, al int32
	var p, am, an, ao, A, ap, aq, ar, as, at, au, av, aw, k, g, ax int32
	var q, ay, az, aA, B, C, aB, d, r, aC, aD, D, aE, aF, E, aG int32
	var aH, aI, F, aJ, aK, aL, G, aM, aN, H, aO, aP, aQ, aR, aS, I int32
	var aT, l, h, aU, s, aV, aW, aX, J, K, aY, v, w, L, aZ, a0 int32
	var a1, a2, a3, N, a4 int32
	var x, t, n, O, P int64
	_, _ = ad, a2
	Q = m.G0
	b = Q - 80
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	S = Fn9560(m, R, 8509542, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 12 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 32 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 4294967271 <= uint32(i) {
		goto g
	}
	if uint32(i) <= 15 {
		goto h
	}
	e = Fn9485(m, i&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 16 <= uint64(t) {
		goto i
	}
	w = -1
j:
	L = b + 56
	if L != 0 {
		goto k
	}
l:
	if w != 0 {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if uint64(base.I64_extend_i32_u(i)) < uint64(P) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = base.I32_wrap_i64(P)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(N+o))) = uint8(a4)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn6476(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	X = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn9536(m, X, 3, 8749338, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn9536(m, aa, 4, 8746902, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, _consts[67]))
	ad = Fn9980(m, ac, 8424405, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	n = t - 16
	ah = m.G0
	c = ah - 352
	m.G0 = c
	Fn27450(m, c+32, y, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn27387(m, c+96, c+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = m.G0
	j = ak - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c + 32
	f = 0
o:
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(al+f))) = uint8(p)
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+f+1))) = uint8(p)
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(an+f+2))) = uint8(p)
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+f+3))) = uint8(p)
	A = f + 4
	if 64 != A {
		f = A
		goto o
	}
	Fn27388(m, c+96, ag, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn27388(m, c+96, 24417072, (0-x)&15)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn27388(m, c+96, u, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn27388(m, c+96, 24417072, (0-n)&15)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	Fn27388(m, c+96, c+24, 8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	Fn27388(m, c+96, c+24, 8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn27389(m, c+96, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = m.G0
	k = aw - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + 96
	g = 0
p:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+g))) = uint8(q)
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ay+g+1))) = uint8(q)
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(az+g+2))) = uint8(q)
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aA+g+3))) = uint8(q)
	B = g + 4
	if 256 != B {
		g = B
		goto p
	}
	C = 0
	aB = m.G0
	d = aB - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + base.I32_wrap_i64(t) - 16
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	r = C
q:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = aD + r
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aF + r
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aH = aC | (aE ^ aG)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aL = aI | (aJ ^ aK)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aL)
	G = r + 2
	if G != 16 {
		r = G
		goto q
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	H = 1
	aO = aN - H
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aR = int32(uint32(aP)>>2) ^ int32(uint32(aQ)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	I = aS - H
	aT = m.G0
	l = aT - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	h = 0
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+h))) = uint8(s)
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aV+h+1))) = uint8(s)
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aW+h+2))) = uint8(s)
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aX+h+3))) = uint8(s)
	J = h + 4
	if 16 != J {
		h = J
		goto r
	}
	if o == 0 {
		v = I
		goto c
	}
	if I != 0 {
		goto s
	}
	Fn27452(m, o, u, n, y, 1, z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
c:
	m.G0 = c + 352
	w = v
	goto j
s:
	K = base.I32_wrap_i64(n)
	if K != 0 {
		goto t
	}
u:
	v = -1
	goto c
t:
	base.MemoryFill(m, o, int32(0), K)
	goto u
k:
	if w != 0 {
		goto v
	}
	O = t - 16
w:
	*(*int64)(unsafe.Add(a, uint32(L))) = O
	goto l
v:
	O = 0
	goto w
m:
	Fn9438(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9438(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[67]))
	a2 = Fn9980(m, a1, 8424405, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, c, v, w, x, y, z, n, A, d, B, C, D, E, i int32
	var F, G, H, I, J, j, o, K, f, k, p, L, N, O, q, e int32
	var P, Q, R, S, T, r, U, V, W, X, g, Y, Z, aa, ab, ac int32
	var ad, s, ae, t, h, af, ag, l, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax int32
	var ay int64
	_ = aw
	u = m.G0
	b = u - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	w = Fn9560(m, v, 8580241, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c-28))))
	if z != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	B = Fn8012(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 2
	i = Fn8017(m, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = Fn8018(m, i, b+36, d+G, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if J != 4 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = j - 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 59 {
		goto b
	}
	f = c - 56
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if k&16777216 != 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch q - 67 {
	case 0, 12:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto b
	default:
	}
	switch q - 97 {
	case 0, 17:
		goto e
	default:
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8013(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = at - au
	av = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = Fn10001(m, av, 0, 8540937, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
g:
	n = 0
	Fn11869(m, n, 8904310, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ag != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2
	l = Fn8017(m, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = Fn8018(m, l, b+36, d+ai, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if al != 7 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9568(m, c, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8013(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
h:
	p = c - 32
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L&-16842752 | k&16842751
	Fn11796(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = O
	goto f
e:
	e = Fn8017(m, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = Fn8018(m, e, b+36, d+Q, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 1 < uint32((T-7)&255) {
		goto b
	}
	r = c - 32
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = U&-16842752 | k&65535
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V == 7 {
		goto i
	}
	Fn6650(m, l0+16, f, e, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae != 59 {
		goto b
	}
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	h = t
	goto f
i:
	Fn11796(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c-52))) = ay
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Y) < 2 {
		goto d
	}
	Z = Fn11278(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ab&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac - 1
	goto d
}
func Fn7378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ae, b, r, x, af, l, ag, y, z, ah, A, ai, n, B, C int32
	var aj, D, E, o, s, ak, al, F, am, an, G, H, I, J, f, g int32
	var h, i, ao, j, ap, aq, ar, as, K, L, at, au, d, av, t, N int32
	var O, P, Q, aw, ax, ay, az, R, aA, aB, c, p, S, aC, T, U int32
	var e, V, q, aD, W, aE, X, aF, Y, aG, Z, aa, u, v, ab, aH int32
	var ac, aI, ad, w, aJ, aK, aL, aM int32
	k = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-4) <= 4294967292 {
		goto g
	}
	l = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 6 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != 0 {
		n = A
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, 12))
	D = ai
	E = 0
i:
	o = 0
	if r == 1 {
		j = o
		goto c
	}
	s = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto j
	}
	F = 2
	am = Fn9548(m, s, b+12, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto f
	}
	f = 9
	g = s
	h = o
	i = F
d:
	Fn9525(m, f, i, 0, h, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if D == 0 {
		goto k
	}
	if j != 0 {
		goto l
	}
	K = 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 3 <= uint32(L) {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[70])))
	d = Fn9273(m, E+16, b+8, K, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d < 0 {
		goto o
	}
	R = Fn11256(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	Fn11262(m, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b
g:
	x = 1
	Fn9524(m, x, 3)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		f = x
		g = k
		h = k
		i = k
		goto d
	}
a:
	return
e:
	B = 16
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aj = Fn27955(m, n+B)
	a = m.M
	if C == aj {
		D = C
		E = n
		goto i
	}
	f = 9
	g = l
	h = B
	i = 1
	goto d
h:
	y = 1
	z = Fn9542(m, l, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		n = z
		goto e
	}
	f = 9
	g = l
	h = 16
	i = y
	goto d
f:
	G = 3
	if r != G {
		j = o
		goto c
	}
	H = l0 + 80
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == I {
		goto q
	}
	if J == 1 {
		j = o
		goto c
	}
	f = I
	g = H
	h = 15
	i = G
	goto d
j:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	goto f
q:
	j = H
	goto c
k:
	Fn9538(m, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	ar = Fn11503(m, j, 8435288, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = ar
	goto m
n:
	Fn9533(m, 2, 8505705, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
o:
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	N = *(*int32)(unsafe.Add(a, _consts[73]))
	if N == 0 {
		goto r
	}
	P = N
s:
	if uint32(t) <= 76 {
		goto t
	}
	Q = 0
u:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[74]))))
	ax = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ay = Fn27816(m, aw+24457136, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn8924(m, 0, 2, 8577766, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	O = 25709480
	*(*int32)(unsafe.Add(a, _consts[73])) = O
	P = O
	goto s
t:
	Q = t
	goto u
p:
	S = 4
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aC + p<<(uint(S)%32)
	U = 0
	if d != 1 {
		goto v
	}
	v = T
	ab = U
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aH+ab<<2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aI&64 != 0 {
		goto x
	}
	ad = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ad
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	w = p + d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK + (w - aJ)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
v:
	e = T
	V = U
	q = S
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aD+q-4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	aE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aE&64 != 0 {
		goto B
	}
	X = 262
C:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = X
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(aF+q)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = Y
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aG&64 != 0 {
		goto D
	}
	Z = 262
E:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = Z
	aa = e + 32
	u = V + 2
	if d&2147483646 != u {
		e = aa
		V = u
		q = q + 8
		goto A
	}
	if d&1 == 0 {
		goto z
	}
	v = aa
	ab = u
	goto w
B:
	X = 6
	goto C
D:
	Z = 6
	goto E
x:
	ad = 6
	goto y
}
func Fn7404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ac, b, j, x, ad, p, ae, y, z, af, A, q, B, ag, ah int32
	var C, D, E, F, G, H, ai, c, I, r, J, k, s, K, aj, ak int32
	var al, am, t, L, N, O, an, ao, ap, P, Q, aq, l, n, u, R int32
	var ar, as, at, au, S, T, av, e, d, aw, ax, ay, U, az, aA, v int32
	var V, W, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, aK, X, aL, Y int32
	var aM, aN, aO, Z, aa, ab, f, g, h, i, aP int32
	_, _, _ = az, aD, aM
	o = 0
	ac = m.G0
	b = ac - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-6) <= 4294967290 {
		goto k
	}
	p = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A != 0 {
		q = A
		goto e
	}
	C = 0
m:
	D = 1
	if j == D {
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 3 {
		c = D
		goto f
	}
	F = 2
	if E != F {
		goto o
	}
	c = 0
f:
	if uint32(j) < 3 {
		goto p
	}
	I = l0 + 80
	r = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == r {
		goto q
	}
	if J != 1 {
		goto r
	}
	k = 0
s:
	if j == 3 {
		l = k
		n = c
		goto c
	}
	s = l0 + 96
	K = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aj == K {
		goto t
	}
	al = Fn9548(m, s, b+12, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		Z = s
		aa = K
		ab = r
		goto g
	}
u:
	if j != 5 {
		l = k
		n = c
		goto c
	}
	t = l0 + 112
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if L != 4 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = P
w:
	if 0 <= Q {
		u = k
		R = c
		goto h
	}
	Fn9533(m, 5, 9211118, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	Fn9525(m, i, g, 0, h, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
g:
	f = Z
	g = aa
	h = 0
	i = ab
	goto b
k:
	x = 1
	Fn9524(m, x, 5)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		Z = o
		aa = o
		ab = x
		goto g
	}
a:
	return
e:
	B = 16
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ah = Fn27955(m, q+B)
	a = m.M
	if ag == ah {
		C = q
		goto m
	}
	f = p
	g = 1
	h = B
	i = 9
	goto b
l:
	y = 1
	z = Fn9542(m, p, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z != 0 {
		q = z
		goto e
	}
	f = p
	g = y
	h = 16
	i = 9
	goto b
h:
	Fn9208(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if u != 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	if S != 0 {
		e = S
		goto i
	}
	T = Fn9266(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = T
	e = T
i:
	d = Fn9264(m, C+16, 8990680, R|8, 0, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 25491440 {
		goto z
	}
A:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto j
	}
	V = 0
	if v <= V {
		goto B
	}
	W = V
C:
	aB = Fn9248(m, d, v, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto j
	}
	aD = Fn9230(m, d, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn9209(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Fn8924(m, 0, 2, 8700697, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	u = l
	R = n
	goto h
n:
	l = o
	n = 0
	goto c
o:
	G = l0 - -64
	H = Fn9545(m, G, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 2 {
		c = base.B2i32(H != 0)
		goto f
	}
	f = G
	g = F
	h = 2
	i = 9
	goto b
p:
	l = 0
	n = c
	goto c
q:
	k = I
	goto s
r:
	f = I
	g = 3
	h = 15
	i = r
	goto b
t:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	goto u
v:
	N = 1
	if L == N {
		l = k
		n = c
		goto c
	}
	O = 5
	an = Fn9548(m, t, b+8, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = t
		g = O
		h = N
		i = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = ap
	goto w
x:
	as = *(*int32)(unsafe.Add(a, _consts[71]))
	at = Fn11503(m, u, 8435288, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	goto i
y:
	Fn9209(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
z:
	U = 0
	az = Fn9238(m, d, 2, U, U)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto A
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = Fn9252(m, d, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if w != 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	Y = 6
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	aM = Fn9230(m, d, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn9209(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
B:
	W = 2
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aK&64 != 0 {
		goto F
	}
	X = 262
G:
	Y = X
	goto E
F:
	X = 6
	goto G
}
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, S, b, T, U, r, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, s, ah, ai, aj, ak, al, am, an, ao, ap, aq, f, t, l int32
	var g, u, v, w, x, d, y, ar, z, A, B, C, h, D, as, E int32
	var F, G, H, i, I, at, n, J, K, j, o, L, au, av, aw, p int32
	var ax, ay, az, k, q, N, O, P, aA, aB, Q, R, aC, c int32
	_, _ = T, af
	e = 0
	S = m.G0
	b = S - 528
	m.G0 = b
	T = Fn9240(m, l0, 9350186, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(r)
	V = Fn9244(m, l0, b+16, 511, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto f
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if 9 < uint32((X-48)&255) {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if 9 < uint32((Y-48)&255) {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if 9 < uint32((Z-48)&255) {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if aa == 32 {
		goto i
	}
c:
	ab = Fn9244(m, l0, b+16, 511, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto h
	}
f:
	af = Fn9240(m, l0, 9350193, 6)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(s)
	ah = Fn9244(m, l0, b+16, 511, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		c = e
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if 9 < uint32((aj-48)&255) {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if 9 < uint32((ak-48)&255) {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if 9 < uint32((al-48)&255) {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if am == 32 {
		goto k
	}
d:
	an = Fn9244(m, l0, b+16, 511, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto j
	}
	c = e
a:
	m.G0 = b + 528
	return c & 65535
b:
	return 0
e:
	c = 0
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	c = R
	goto a
l:
	k = b + 16 | 5
	q = e
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if N != 124 {
		goto n
	}
	O = q + 1
	if O == 3 {
		goto o
	}
	P = O
p:
	k = k + 1
	q = P
	goto m
i:
	ad = Fn27940(m, b+16, 0, 10)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 229 {
		goto l
	}
	goto f
k:
	ap = Fn27940(m, b+16, 0, 10)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 227 {
		c = e
		goto a
	}
	f = b + 16
q:
	t = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if l == 0 {
		goto r
	}
	if uint32((l-58)&255) < 246 {
		f = t
		goto q
	}
r:
	if l == 0 {
		c = e
		goto a
	}
	g = t
	u = 0
s:
	v = 1
	w = u + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if uint32((x-48)&255) < 10 {
		g = g + v
		u = w
		goto s
	}
	d = 0
	if x != 44 {
		c = d
		goto a
	}
	y = g + 3
	ar = 46
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ar)
	z = y
	A = w
t:
	B = 1
	C = A + B
	h = z + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((D-48)&255) < 10 {
		z = h
		A = C
		goto t
	}
	if D != 44 {
		c = d
		goto a
	}
	as = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	E = h
	F = C
u:
	G = 1
	H = F + G
	i = E + G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((I-48)&255) < 10 {
		E = i
		F = H
		goto u
	}
	if I != 44 {
		c = d
		goto a
	}
	at = 46
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(at)
	n = i
	J = H
v:
	K = 1
	j = J + K
	o = n + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((L-48)&255) < 10 {
		n = o
		J = j
		goto v
	}
	if L != 44 {
		c = d
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(au)
	if 16 < uint32(j) {
		c = d
		goto a
	}
	if j != 0 {
		goto w
	}
x:
	av = Fn27939(m, n+2, b+12, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		c = d
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax != 44 {
		c = d
		goto a
	}
	ay = Fn27939(m, p+1, b+12, 10)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Q = l1
	R = ay + av<<8
	goto g
w:
	base.MemoryCopy(m, l1, f+4, j)
	goto x
o:
	aA = Fn27939(m, k, b+12, 10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Q = 0
	R = aA
	goto g
n:
	if N != 0 {
		P = q
		goto p
	}
	goto e
	goto e
}
func Fn7716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, aR, b, aS, Q, aT, v, aU, aV, R, S, aW, T, w, aX, aY int32
	var U, aZ, a0, x, a1, a2, V, a3, a4, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, a5, af, a6, a7, a8, a9, e, ba, c, y, ag, bb, bc, ah int32
	var o, ai, aj, z, ak, al, am, an, A, p, ao, ap, aq, B, q, ar int32
	var as, C, at, au, r, bd, av, f, aw, g, be, bf, bg, bh, s, ax int32
	var ay, az, D, aA, bi, E, t, h, bj, bk, i, bl, aB int32
	var bm, aC, k, d, aD, aE, l, aF float64
	var n, F, j, aG, aH, aI, aJ, G, aK, aL, aM, H, I, J, aN, aO int64
	var K, L, u, N, aP, O, aQ int64
	P = 0
	aR = m.G0
	b = aR - 32
	m.G0 = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aS != 3 {
		goto k
	}
	v = l0 + 48
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU == 6 {
		goto l
	}
	R = 1
	S = Fn9542(m, v, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if S != 0 {
		T = S
		goto e
	}
	Y = v
	Z = R
	aa = 4
m:
	ab = aa
	ac = Y
	ad = Z
	ae = 9
n:
	Fn9525(m, ae, ad, 0, ab, ac)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(af-37) <= 4294967260 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(a7-37) <= 4294967260 {
		goto p
	}
	Fn7708(m, T, af, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = m.G0
	c = ba - 1104
	m.G0 = c
	y = b + 16
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ag != 4 {
		goto q
	}
	if 4294967260 < uint32(e-37) {
		goto r
	}
g:
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	i = bc
d:
	m.G0 = c + 1104
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bl&64 != 0 {
		goto s
	}
	aB = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	goto b
k:
	Q = 3
	Fn9524(m, Q, Q)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		ab = 0
		ac = P
		ad = P
		ae = 1
		goto n
	}
a:
	return
e:
	w = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aX == 4 {
		goto u
	}
	U = 2
	aZ = Fn9548(m, w, b+12, U)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		W = w
		X = U
		goto v
	}
w:
	x = l0 + 80
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a1 == 4 {
		goto x
	}
	V = 3
	a3 = Fn9548(m, x, b+8, V)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto f
	}
	W = x
	X = V
v:
	Y = W
	Z = X
	aa = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	T = aV
	goto e
u:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	goto w
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	goto f
o:
	Fn9533(m, 2, 9236790, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
p:
	Fn9533(m, 3, 9236790, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
r:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bh)
	s = bg
	ax = 16
	ay = c + 48
y:
	az = 1
	D = ay - az
	aA = base.I32_div_u_s(s, e)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s-aA*e)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bi)
	E = ax + az
	if uint32(e) <= uint32(s) {
		s = aA
		ax = E
		ay = D
		goto y
	}
	t = E - 16
	h = Fn9485(m, t&-8+24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	if t != 0 {
		goto z
	}
A:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(bk)
	i = h
	goto d
B:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1092)) = uint8(ah)
	k = base.F64_convert_i32_u(e)
	o = c + 1091
	ai = ah
	d = aC
C:
	n = base.I64_reinterpret_f64(k)
	F = n << 1
	if F == 0 {
		goto h
	}
	if base.F64_ne(k, k) != 0 {
		goto h
	}
	j = base.I64_reinterpret_f64(d)
	aj = 2047
	z = base.I32_wrap_i64(int64(uint64(j)>>52)) & aj
	if z != aj {
		goto D
	}
h:
	aD = base.F64_mul(d, k)
	l = base.F64_div(aD, aD)
c:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(l))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bd)
	av = 1
	f = ai + av
	aw = o - av
	if uint32(o) <= uint32(c+16) {
		goto E
	}
	aF = base.F64_div(d, k)
	if base.F64_ge(base.F64_abs(aF), float64(1)) != 0 {
		o = aw
		ai = f
		d = aF
		goto C
	}
E:
	g = Fn9485(m, f&-8+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	if f != 0 {
		goto F
	}
G:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+16))) = uint8(bf)
	i = g
	goto d
q:
	if uint32(e-37) < 4294967261 {
		goto g
	}
	if ag != 5 {
		goto g
	}
	bm = *(*float64)(unsafe.Add(a, uint32(y)))
	aC = base.F64_floor(bm)
	if base.F64_ne(base.F64_abs(aC), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn11873(m, 8957031, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = 0
	goto d
D:
	aG = j << 1
	if uint64(aG) <= uint64(F) {
		goto H
	}
	ak = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if z == 0 {
		goto I
	}
	p = z
	G = j&4503599627370495 | 4503599627370496
J:
	if ak == 0 {
		goto K
	}
	q = ak
	H = n&4503599627370495 | 4503599627370496
L:
	if q < p {
		goto M
	}
	K = G
	C = p
N:
	L = K - H
	if L < 0 {
		u = K
		goto i
	}
	if L != 0 {
		u = L
		goto i
	}
	l = base.F64_mul(d, float64(0))
	goto c
H:
	if F == aG {
		goto O
	}
	aE = d
P:
	l = aE
	goto c
O:
	aE = base.F64_mul(d, float64(0))
	goto P
I:
	al = 0
	aH = j << 12
	if 0 <= aH {
		goto Q
	}
	A = al
R:
	p = A
	G = j << (uint(base.I64_extend_i32_u(1-A)) % 64)
	goto J
Q:
	aI = aH
	am = al
S:
	an = am - 1
	aJ = aI << 1
	if 0 <= aJ {
		aI = aJ
		am = an
		goto S
	}
	A = an
	goto R
K:
	ao = 0
	aK = n << 12
	if 0 <= aK {
		goto T
	}
	B = ao
U:
	q = B
	H = n << (uint(base.I64_extend_i32_u(1-B)) % 64)
	goto L
T:
	aL = aK
	ap = ao
V:
	aq = ap - 1
	aM = aL << 1
	if 0 <= aM {
		aL = aM
		ap = aq
		goto V
	}
	B = aq
	goto U
M:
	I = G
	ar = p
W:
	J = I - H
	if J < 0 {
		aN = I
		goto j
	}
	if J != 0 {
		aN = J
		goto j
	}
	l = base.F64_mul(d, float64(0))
	goto c
X:
	K = aO
	C = q
	goto N
j:
	aO = aN << 1
	as = ar - 1
	if q < as {
		I = aO
		ar = as
		goto W
	}
	goto X
i:
	if uint64(u) <= 4503599627370495 {
		goto Y
	}
	O = u
	r = C
Z:
	if 0 < r {
		goto aa
	}
	aQ = int64(uint64(O) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
ab:
	l = base.F64_reinterpret_i64(aQ | j&int64(-9223372036854775807-1))
	goto c
Y:
	N = u
	at = C
ac:
	au = at - 1
	aP = N << 1
	if uint64(N) < 2251799813685248 {
		N = aP
		at = au
		goto ac
	}
	O = aP
	r = au
	goto Z
aa:
	aQ = O - 4503599627370496 | base.I64_extend_i32_u(r)<<52
	goto ab
F:
	base.MemoryCopy(m, g+16, aw+1, f)
	goto G
z:
	base.MemoryCopy(m, h+16, D, t)
	goto A
s:
	aB = 6
	goto t
}
func Fn7768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, B, X, C, Y, p, Z, aa, D, E, ab, F, G, H, I, ac int32
	var q, h, ad, J, ae, K, c, af, n, r, b, i, e, L, s, N int32
	var f, ag, ah, ai, t, d, aj, u, ak, al, O, g, v, am, an, ao int32
	var P, ap, aq, w, Q, R, S, x, y, T, U, z, ar, j, as, at int32
	var k, au, av, l, aw, V, ax, ay, A, az, W int32
	o = 0
	B = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != B {
		goto i
	}
	p = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	D = 1
	E = Fn9542(m, p, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if E != 0 {
		q = E
		goto e
	}
	F = 9
	G = D
	H = p
	I = 4
k:
	Fn9525(m, F, G, 0, I, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h == 0 {
		goto l
	}
	J = 3
	ae = base.I32_div_u_s(h*J, int32(66))
	K = ae + h + 1
	c = Fn9488(m, J, K, 24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K * 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if h != 0 {
		goto m
	}
	z = n
n:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ar)
	j = z - n
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 1 {
		goto f
	}
	k = Fn9490(m, c, 1, j, 24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = av & -513
	A = k
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&64 != 0 {
		goto p
	}
	W = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	return
i:
	C = 1
	Fn9524(m, C, C)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		F = B
		G = o
		H = o
		I = 0
		goto k
	}
a:
	return
j:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aa
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	return
m:
	r = h
	b = n
	i = q + 16
	e = o
r:
	L = 1
	s = i + L
	N = r - L
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f != 13 {
		goto d
	}
	if N == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 10 {
		goto d
	}
	ah = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ai)
	t = 2
	x = r - t
	y = b + t
	T = 0
	U = i + t
s:
	if x != 0 {
		r = x
		b = y
		i = U
		e = T
		goto r
	}
	z = y
	goto n
d:
	d = base.I32_extend8_s(f)
	if d == 127 {
		goto b
	}
	if base.B2i32(f == 127)|base.B2i32(uint32(f) < 32) != 0 {
		goto b
	}
	if d < 0 {
		goto b
	}
	if d == 61 {
		goto b
	}
	if d != 32 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aj != 13 {
		goto g
	}
b:
	u = e + 3
	if base.B2i32(0 <= d)&base.B2i32(76 <= uint32(u)) != 0 {
		goto c
	}
	if base.B2i32(d < -32)&base.B2i32(uint32(e-70) <= 4294967219) != 0 {
		goto c
	}
	if base.B2i32(d&240 == 224)&base.B2i32(uint32(e-67) <= 4294967219) != 0 {
		goto c
	}
	if 4294967219 < uint32(e+-64) {
		g = b
		v = u
		goto h
	}
	if uint32((d+16)&255) <= 4 {
		goto c
	}
	g = b
	v = u
h:
	am = 61
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ao)
	R = v
	S = g + 3
t:
	x = N
	y = S
	T = R
	U = s
	goto s
g:
	P = e + 1
	if 76 <= uint32(P) {
		goto u
	}
	w = b
	Q = P
v:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(d)
	R = Q
	S = w + 1
	goto t
c:
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ak)
	al = 3389
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(al)
	O = 3
	g = b + O
	v = O
	goto h
u:
	ap = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ap)
	aq = 3389
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aq)
	w = b + 3
	Q = 1
	goto v
f:
	l = Fn9485(m, j&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	V = j + 1
	if V != 0 {
		goto w
	}
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 == 0 {
		goto y
	}
z:
	A = l
	goto o
w:
	base.MemoryCopy(m, l+16, n, V)
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay - 1
	goto z
p:
	W = 6
	goto q
}
func Fn7904(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, Q, i, F, v, c, w, x, G, R, S, H, b, T, p, g int32
	var q, I, j, U, V, r, y, W, J, X, K, z, L, d, k, l int32
	var Y, Z, aa, s, A, e, N, n, ab, ac, t, B, ad, C, O, u int32
	var ae, af, f, ag, ah, o, ai, aj, h, ak, P, al, am, D int32
	E = 0
	if l0 == E {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto k
	}
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 != 0 {
		D = l0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
	return l0
j:
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	return Q
a:
	return D
b:
	H = i - c
	b = Fn9488(m, 2, H, c&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i<<1 - c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	p = b + 16
	if c != 0 {
		goto m
	}
n:
	g = c + p
	q = w + 16
	if uint32(v) <= uint32(q) {
		u = g
		goto e
	}
	I = 1
	if H&I != 0 {
		goto o
	}
	z = g
	L = q
p:
	if c == i-I {
		u = z
		goto e
	}
	d = z
	k = L
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch l - 34 {
	case 0, 5:
		goto f
	case 1, 2, 3, 4:
		s = d
		A = l
		goto d
	default:
	}
	if l == 92 {
		goto f
	}
	if l != 0 {
		s = d
		A = l
		goto d
	}
	Y = 12380
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Y)
	e = d + 2
r:
	N = k + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	switch n - 34 {
	case 0, 5:
		goto s
	case 1, 2, 3, 4:
		t = e
		B = n
		goto g
	default:
	}
	if n == 0 {
		goto t
	}
	if n != 92 {
		t = e
		B = n
		goto g
	}
s:
	ab = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = e + 1
	B = ac
g:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(B)
	C = t + 1
u:
	O = k + 2
	if O != v {
		d = C
		k = O
		goto q
	}
	u = C
e:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = u - p
	if 17 <= uint32(af-f) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = b
	goto a
k:
	F = l0 + 16
	v = F + i
	c = E
w:
	w = l0 + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	switch x - 34 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto x
	default:
	}
	if x == 0 {
		goto b
	}
	if x == 92 {
		goto b
	}
x:
	G = c + 1
	if uint32(l0+G+16) < uint32(v) {
		c = G
		goto w
	}
	goto l
c:
	return 0
m:
	base.MemoryCopy(m, p, F, c)
	goto n
o:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch j - 34 {
	case 0, 5:
		goto y
	case 1, 2, 3, 4:
		r = g
		y = j
		goto h
	default:
	}
	if j == 0 {
		goto z
	}
	if j != 92 {
		r = g
		y = j
		goto h
	}
y:
	U = 92
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = c + b + 17
	y = V
h:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(y)
	K = r + 1
A:
	z = K
	L = w + 17
	goto p
z:
	W = 92
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	J = c + b
	X = 48
	*(*uint8)(unsafe.Add(a, uint32(J+17))) = uint8(X)
	K = J + 18
	goto A
d:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(A)
	e = s + 1
	goto r
f:
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = d + 1
	A = aa
	goto d
t:
	ad = 12380
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ad)
	C = e + 2
	goto u
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 1 {
		goto i
	}
	o = Fn9490(m, b, 1, f, 24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aj & -513
	return o
i:
	h = Fn9485(m, f&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	P = f + 1
	if P != 0 {
		goto B
	}
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		D = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am - 1
	return h
B:
	base.MemoryCopy(m, h+16, p, P)
	goto C
}
func Fn8655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, w, Y, Z, c, aa, n, o, g, ab, ac, ad, x, ae, y int32
	var z, af, A, B, p, q, ag, r, h, ah, ai, aj, C, ak, D, E int32
	var al, F, G, s, t, am, u, an, ao, H, ap, i, I, J, K, aq int32
	var v, ar, as, L, at, j, N, O, P, au, k, av, aw, l, ax, Q int32
	var R, S, ay, az, d, aA, aB, T, aC, aD, aE, U, V, aF, aG, aH int32
	var aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, W, aR, aS, aT, f int32
	var aU, aV, aW, aX, aY int64
	_, _, _, _, _ = Y, ac, ai, an, ar
	X = m.G0
	b = X - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l1&1 != 0 {
		goto j
	}
	if l1&2 != 0 {
		v = 10
		goto d
	}
	if l1&4 != 0 {
		u = 9
		goto e
	}
k:
	l = Fn8656(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l != 0 {
		goto l
	}
	Q = 9355702
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		goto n
	}
	S = 9355702
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	ay = Fn11843(m, b+20, 0, 8563990, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l != 0 {
		goto r
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	e = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, U, ay)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9438(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l1&6 == 0 {
		f = e
		goto b
	}
	if e == 0 {
		f = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 1064 {
		f = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+556))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32))(m, W, 2054, 9209277, 8916764)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 32
	return f
c:
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(k+av)+16)) = uint8(aw)
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	P = j + O
	au = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(P)+24)) = uint16(au)
	aY = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aY
	k = j
	goto c
d:
	ar = Fn11736(m, b+24, v, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = L
	N = v
	O = at
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	K = i + I
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(K)+24)) = uint8(aq)
	aX = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = aX
	k = i
	goto c
e:
	an = Fn11736(m, b+24, u, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = H
	I = ap
	J = u
	goto g
h:
	t = s + 9
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(t) < uint32(am) {
		i = G
		I = s
		J = t
		goto g
	}
	u = t
	goto e
u:
	h = r + 2
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ah) <= uint32(h) {
		goto v
	}
	D = c
	E = r
w:
	al = 8236
	*(*uint16)(unsafe.Add(a, uint32(E+D)+16)) = uint16(al)
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	G = F
	s = h
	goto h
j:
	w = 24
	Y = Fn11736(m, b+w, w, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24
	n = c + aa
	aU = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = aW
	if l1&2 != 0 {
		goto x
	}
	if l1&4 == 0 {
		k = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto u
	}
	G = c
	s = 0
	goto h
a:
	return 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto y
	}
	B = c
	p = 0
z:
	q = p + 10
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(ag) {
		j = B
		N = q
		O = p
		goto f
	}
	v = q
	goto d
y:
	g = o + 2
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ab) <= uint32(g) {
		goto A
	}
	y = c
	z = o
B:
	af = 8236
	*(*uint16)(unsafe.Add(a, uint32(y+z)+16)) = uint16(af)
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	B = A
	p = g
	goto z
A:
	ac = Fn11736(m, b+24, g, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = ae
	goto B
v:
	ai = Fn11736(m, b+24, h, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = C
	E = ak
	goto w
l:
	Q = l
	goto m
n:
	S = R + 16
	goto o
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto i
	}
	Fn9438(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto q
r:
	aD = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[aD].(func(*base.Module, int32))(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aF = *(*int32)(unsafe.Add(a, uint32(V)+556))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32, int32, int32, int32))(m, V, 2008, 9209277, 8397355)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = 1
	goto b
}
func Fn8748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, T, b, c, f, u, j, v, U, V, W, w, X, Y, Z, x int32
	var aa, ab, ac, ad, ae, af, k, ag, ah, y, ai, aj, ak, al, g, l int32
	var z, A, B, e, C, am, h, an, ao, ap, n, o, D, E, F, p int32
	var G, aq, H, I, i, q, J, ar, as, K, at, au, av, aw, L, ax int32
	var ay, az, N, aA, aB, aC, aD, aE, aF, aG, O, aH, aI, aJ, P, aK int32
	var aL, aM, aN, r, Q, s, R, aO, aP, aQ, aR, aS, S, aT, aU, aV int32
	var d int32
	var aW int64
	_, _ = ae, ar
	t = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	d = 1
b:
	m.G0 = b + 48
	return d
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	j = 1
	if f == u {
		d = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(v)+24))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+84))
	X = *(*int32)(unsafe.Add(a, uint32(w)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa != 0 {
		goto h
	}
	if x != 0 {
		goto c
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ai = *(*int32)(unsafe.Add(a, _consts[86]))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+556))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32))(m, y, 2014, 9209277, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = j
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto g
	}
	goto f
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l == 0 {
		goto j
	}
	z = g & 3
	A = 0
	if 4 <= uint32(g) {
		goto k
	}
	D = A
	E = t
l:
	F = D
	p = E*24 + l + 8
	G = z
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = F + base.B2i32(aq == 0)
	I = G - 1
	if I != 0 {
		F = H
		p = p + 24
		G = I
		goto m
	}
	i = H
n:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	q = 1
	if i == q {
		goto o
	}
	J = 8580241
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	ar = Fn11843(m, b+28, 0, 8467603, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(K)+556))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32, int32))(m, K, 2031, 9209277, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L == 0 {
		d = q
		goto b
	}
	Fn9438(m, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = q
	goto b
h:
	if x == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ab == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+104))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+556))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.T0[aU].(func(*base.Module, int32, int32, int32, int32))(m, S, 2031, 9209277, 8467471)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = j
	goto b
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+148))
	N = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+44, b+40, b+39)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if N == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(O)+556))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32))(m, O, 2000, 9209277, 9224145)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = N
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if aK == 1 {
		goto u
	}
v:
	if P == 1 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = aS + 1
	d = 0
	goto b
k:
	B = A
	e = l + 80
	C = t
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e-48))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	n = base.B2i32(am == h) + (base.B2i32(an == h) + (base.B2i32(ao == h) + (B + base.B2i32(ap == h))))
	o = C + 4
	if g&-4 != o {
		B = n
		e = e + 96
		C = o
		goto x
	}
	if z == 0 {
		i = n
		goto n
	}
	D = n
	E = o
	goto l
o:
	J = 9355702
	goto p
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+852))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = aF
	goto t
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[aM].(func(*base.Module, int32))(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto v
w:
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+556))
	s = *(*int32)(unsafe.Add(a, uint32(f)+128))
	R = *(*int32)(unsafe.Add(a, uint32(s)+520))
	if R != 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[aQ].(func(*base.Module, int32))(m, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 1
	goto b
y:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[aO].(func(*base.Module, int32, int32, int32, int32))(m, r, R, s+513, s)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, aF, b, V, aG, W, aH, aI, aJ, aK, o, x, y, X, aL, Y int32
	var Z, z, c, d, aM, aa, aN, A, aO, e, aP, aQ, B, C, f, p int32
	var q, ab, ac, ad, g, r, ae, af, ag, aR, ah, aS, D, E, ai, aT int32
	var aj, ak, aU, s, aV, F, aW, G, aX, h, aY, aZ, a0, a1, al, i int32
	var a2, a3, H, I, J, am, a4, an, ao, K, j, k, a5, ap, a6, aq int32
	var L int32
	var t, N, O, ar, as, at, a7, au, a8, P, Q, R, l, u, S, av int64
	var aw, a9, ax, ay, az, aA, T, aB, ba, aC, v, U, n, aD, aE int64
	_, _, _, _, _ = aH, aP, aY, a0, a2
	w = 0
	t = 0
	aF = m.G0
	b = aF - 1104
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	V = Fn12022(m, l0, 3, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V | W
	aH = Fn12022(m, l0, W, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn12004(m, l0, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		i = w
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if l6 != 0 {
		goto l
	}
m:
	if o != 26 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	if l4 == 0 {
		Q = t
		R = t
		l = t
		u = t
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	A = b + 56
	aO = m.G0
	e = aO - 16
	m.G0 = e
	if A != 0 {
		goto p
	}
q:
	m.G0 = e + 16
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	au = O + a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	P = N + a8
	if P < 1000000 {
		Q = O
		R = N
		l = au
		u = P
		goto e
	}
	Q = O
	R = N
	l = au + 1
	u = P - 1000000
e:
	S = Q
	av = R
r:
	aw = 1000
	a9 = base.I64_div_s(av, aw)
	if base.B2i32(l4 != 0)&base.B2i32(uint64(S) < 2147483) != 0 {
		goto s
	}
	B = -1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 12291
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	C = b + 80
	f = 1
	p = C
	q = 1
t:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 <= ab {
		goto u
	}
	if uint32(q) < uint32(f) {
		goto g
	}
v:
	aU = Fn12024(m, C, f, B)
	a = m.M
	s = aU
h:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b)+86)))
	if 0 < s {
		goto w
	}
	F = s
x:
	if 0 <= F {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, _consts[72]))
	if aW != 27 {
		goto z
	}
	if l4 == 0 {
		goto f
	}
	G = b + 40
	aX = m.G0
	h = aX - 16
	m.G0 = h
	if G != 0 {
		goto A
	}
B:
	m.G0 = h + 16
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if T == l {
		goto C
	}
	if l <= T {
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = ba
D:
	v = u - aC
	if v < 0 {
		goto E
	}
	U = v
F:
	n = l - T + v>>63
	a0 = base.B2i32(n < 0)
	if n < 0 {
		goto G
	}
	aD = U
H:
	if n < 0 {
		goto I
	}
	aE = n
J:
	S = aE
	av = aD
	goto r
a:
	return 0
c:
	m.G0 = b + 1104
	return L
d:
	L = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aq
	goto d
b:
	if l3 == 0 {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l6 != 0 {
		goto M
	}
N:
	if H == 0 {
		L = i
		goto c
	}
	if l5 == 0 {
		goto d
	}
	I = b + 80
	J = Fn27759(m, H)
	a = m.M
	am = Fn27955(m, J)
	a = m.M
	if 1024 <= uint32(am) {
		goto O
	}
	an = am + 1
	if an != 0 {
		goto P
	}
Q:
	ao = 0
R:
	if ao != 0 {
		goto S
	}
	K = I
T:
	j = Fn27955(m, K)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ap = k + 16
	if j != 0 {
		goto U
	}
V:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+j))) = uint8(a6)
	aq = k
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = o
	goto m
n:
	if l5 == 0 {
		goto d
	}
	x = b + 80
	y = Fn27759(m, o)
	a = m.M
	X = Fn27955(m, y)
	a = m.M
	if 1024 <= uint32(X) {
		goto W
	}
	Y = X + 1
	if Y != 0 {
		goto X
	}
Y:
	Z = 0
Z:
	if Z != 0 {
		goto aa
	}
	z = x
ab:
	c = Fn27955(m, z)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aa = d + 16
	if c != 0 {
		goto ac
	}
ad:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+c))) = uint8(aN)
	aq = d
	goto j
W:
	base.MemoryCopy(m, x, y, int32(1023))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1103))) = uint8(aL)
	Z = 68
	goto Z
X:
	base.MemoryCopy(m, x, y, Y)
	goto Y
aa:
	z = 8589576
	goto ab
ac:
	base.MemoryCopy(m, aa, z, c)
	goto ad
o:
	L = 0
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	aP = Fn27713(m, 0, 1000, e+8)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	as = 1000000000
	at = base.I64_div_u_s(ar, as)
	*(*int64)(unsafe.Add(a, uint32(A))) = at
	aQ = base.I32_div_u_s(base.I32_wrap_i64(ar-at*as), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(aQ)
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 73
	i = 0
	goto b
y:
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	a1 = Fn12013(m, l0, b+76, b+72)
	a = m.M
	if a1 != 0 {
		goto af
	}
	al = 0
ag:
	i = al
	goto b
s:
	B = base.I32_wrap_i64(S*aw + a9)
	goto f
g:
	p = p + 8
	q = q + 1
	goto t
k:
	if ac == ad {
		goto v
	}
	g = Fn27977(m, 8)
	a = m.M
	if g != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	s = -1
	goto h
u:
	ac = Fn12031(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(f) <= uint32(q) {
		goto k
	}
	if ac != ad {
		goto k
	}
	goto g
ah:
	r = 0
	ae = f
ai:
	af = r + g
	ax = *(*int64)(unsafe.Add(a, uint32(C+r)))
	*(*int64)(unsafe.Add(a, uint32(af))) = ax
	ag = base.I32_wrap_i64(ax)
	if 0 <= ag {
		goto aj
	}
ak:
	ah = ae - 1
	if ah != 0 {
		r = r + 8
		ae = ah
		goto ai
	}
	aS = Fn12024(m, g, f, B)
	a = m.M
	D = g + 6
	E = b + 86
	ai = 1
al:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(aT)
	aj = 8
	ak = ai - 1
	if ak != 0 {
		D = D + aj
		E = E + aj
		ai = ak
		goto al
	}
	Fn27978(m, g)
	a = m.M
	s = aS
	goto h
aj:
	aR = Fn12031(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = aR
	goto ak
w:
	F = aV
	goto x
z:
	i = -1
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	aY = Fn27713(m, 0, 1000, h+8)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	az = 1000000000
	aA = base.I64_div_u_s(ay, az)
	*(*int64)(unsafe.Add(a, uint32(G))) = aA
	aZ = base.I32_div_u_s(base.I32_wrap_i64(ay-aA*az), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(aZ)
	goto B
C:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if aB < u {
		aC = aB
		goto D
	}
	goto i
E:
	U = v + 1000000
	goto F
G:
	aD = U - 1000000
	goto H
I:
	aE = n + 1
	goto J
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 73
	i = 0
	goto b
af:
	al = -1
	goto ag
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	a2 = Fn12022(m, l0, 4, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l6))) = H
	goto N
O:
	base.MemoryCopy(m, I, J, int32(1023))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1103))) = uint8(a4)
	ao = 68
	goto R
P:
	base.MemoryCopy(m, I, J, an)
	goto Q
S:
	K = 8589576
	goto T
U:
	base.MemoryCopy(m, ap, K, j)
	goto V
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, g, f, ab, ac, c, ad, r, s, ae, af, ag, b, ah, t int32
	var u, v, w, x, ai, y, aj, h, z, A, B, C, D, E, i, F int32
	var ak, j, al, G, d, am, an, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, ao, n, S, o, T, e, U, V, ap, W, aq, ar, as int32
	var X, at, Y, au int32
	var Z, aa int64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p + q
	if 2147483646 < uint32(p) {
		goto a
	}
	if 2147483646 < uint32(q) {
		goto a
	}
	f = g + 2
	if 1073741823 <= uint32(f) {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = base.I64_extend_i32_u(f) << 2
	if int64(uint64(Z)>>32) != 0 {
		goto j
	}
	ac = Fn27980(m, ab, base.I32_wrap_i64(Z))
	a = m.M
	c = ac
k:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto b
	}
	s = r << 2
	if s == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), s)
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ae&64 != 0 {
		goto l
	}
m:
	i = 0
n:
	F = i + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0+i))))
	if ak != 0 {
		i = F
		goto n
	}
	j = F >> 1
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = j + al
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	d = Fn27977(m, j)
	a = m.M
	if d != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = an
	P = am
p:
	Q = 2
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c+O<<(uint(Q)%32)+P<<(uint(Q)%32)))) = R
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ao&32 == R {
		n = d
		goto c
	}
	if uint32(G+f<<2) < 65537 {
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	return -1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) < uint32(g) {
		goto q
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn27978(m, at)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Y
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn27978(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Y
	return -1
j:
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	c = 0
	goto k
c:
	if n != 0 {
		goto r
	}
	S = -1
s:
	return S
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aa = base.I64_extend_i32_u(f) << 2
	if int64(uint64(aa)>>32) != 0 {
		goto t
	}
	ag = Fn27980(m, af, base.I32_wrap_i64(aa))
	a = m.M
	b = ag
u:
	if b == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ah != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto d
	}
	u = t << 2
	if u == 0 {
		goto d
	}
	base.MemoryFill(m, b, int32(0), u)
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b
	if l3 == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = ai + 144
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if aj&32 == 0 {
		goto g
	}
	if uint32(y) < 65536 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	return -1
t:
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	b = 0
	goto u
h:
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b+C<<(uint(E)%32)+D<<(uint(E)%32)+4))) = 0
	goto m
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+v<<(uint(w)%32)+x<<(uint(w)%32)))) = 0
	C = v
	D = x
	goto h
g:
	h = Fn27977(m, 144)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = 2
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+z<<(uint(A)%32)+B<<(uint(A)%32)))) = h
	if h != 0 {
		base.MemoryCopy(m, h, l3, int32(144))
		C = z
		D = B
		goto h
	}
	n = 0
	goto c
w:
	Fn27978(m, d)
	a = m.M
	return -1
o:
	k = l0
	l = 0
x:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(H)
	if H == 0 {
		goto y
	}
	I = l + 1
	if I != j {
		k = k + 2
		l = I
		goto x
	}
	goto w
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = 2
	*(*int32)(unsafe.Add(a, uint32(c+L<<(uint(N)%32)+J<<(uint(N)%32)))) = d
	O = L
	P = K
	goto p
r:
	S = 0
	goto s
q:
	T = g - o
	e = o << 2
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if U == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+U)))
	if V == 0 {
		goto i
	}
	Fn27978(m, V)
	a = m.M
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ap&64 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+W)))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar+e)))
	Fn27978(m, as)
	a = m.M
e:
	X = T - 1
	if X != 0 {
		T = X
		e = e + 4
		goto z
	}
	goto f
	goto f
}
func Fn9259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, d, Q, l, b, p, q, R, g, ay, az, aA, aB, S, aC, n int32
	var aD, r, aE, aF, T, U, V, s, W, X, aG, aH, aI, aJ, f, Y int32
	var Z, aa, B, h, C, i, D, aK, aL, E, ab, ac, ad, t, u, aM int32
	var aN, aO, ae, af, ag, F, j, G, k, H, aP, aQ, I, ah, ai, aj int32
	var v, w, aR, aS, aT, ak, al, am, aU, an, x, aV, ao, e, aW, aX int32
	var o, J, ap, aY, aq, K, ar, y, z, aZ, as, a0, a1, at, L, au int32
	var N, A, a2, av, a3, a4, a5, a6, a7, O, a8, P, a9, aw, c int32
	ax = m.G0
	d = ax - 96
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	if l1 != 0 {
		goto l
	}
m:
	if l2&2 == 0 {
		goto n
	}
	if l2&64 != 0 {
		goto o
	}
	aw = 25491428
p:
	c = aw
a:
	m.G0 = d + 96
	return c
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto m
n:
	if Q != 0 {
		goto q
	}
	l = 25634944
r:
	b = 0
s:
	p = l0 + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(uint32(q-48) < 10)|base.B2i32(uint32(q|32-97) < 26) == 0 {
		goto t
	}
u:
	b = b + 1
	goto s
q:
	l = Q
	goto r
v:
	g = 0
	if q != 58 {
		e = g
		goto c
	}
	if uint32(b) < 2 {
		e = g
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if ay == 47 {
		goto w
	}
x:
	if b != 4 {
		e = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if aA^1635017060|(aB^58) == 0 {
		goto h
	}
	e = g
c:
	if l2&64 != 0 {
		c = 0
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[87]))
	if aW == 0 {
		goto y
	}
	if e != 0 {
		c = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[88]))
	o = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(J+(ap|aY)<<2)))
	if aq == -1 {
		goto z
	}
	K = aq + J
	ar = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ar == o {
		N = K
		goto i
	}
	y = K
	z = ar
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aZ != ap {
		goto d
	}
	if z == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if as != a0 {
		goto d
	}
	a1 = Fn27942(m, z+16, o+16, as)
	a = m.M
	if a1 == 0 {
		N = y
		goto i
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if at == -1 {
		goto B
	}
	L = at + J
	au = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if au != o {
		y = L
		z = au
		goto A
	}
	N = L
i:
	A = N
j:
	if A != 0 {
		goto C
	}
	av = 0
	Fn9215(m, 25491428, av, l2, 2, 1, 15, 8659362, av)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	c = 0
	goto a
k:
	goto v
t:
	R = q - 43
	if 3 < uint32(R) {
		goto k
	}
	if R == 1 {
		goto k
	}
	goto u
D:
	if l2&8192 != 0 {
		c = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a4 == 0 {
		c = f
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if a5 == 1 {
		goto E
	}
	P = 0
	if l2&8 == P {
		c = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	Fn8924(m, 0, 2, 9206934, d+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	c = P
	goto a
h:
	S = Fn11250(m, l, l0, b)
	a = m.M
	if S != 0 {
		goto F
	}
	n = Fn9495(m, l0, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if b != 0 {
		goto G
	}
H:
	U = Fn11250(m, l, n, b)
	a = m.M
	if U == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9438(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	f = aI
J:
	Y = 8833270
	if b == 0 {
		goto K
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 0 {
		goto L
	}
	ad = Y
M:
	t = ad
	u = 0
e:
	aM = Fn27806(m, u)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aO = Fn27806(m, aN)
	a = m.M
	ae = aM - aO
N:
	if ae != 0 {
		goto D
	}
	af = 9212265
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ag != 0 {
		goto O
	}
	aj = af
P:
	v = aj
	w = 0
f:
	aR = Fn27806(m, w)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aT = Fn27806(m, aS)
	a = m.M
	ak = aR - aT
	if ak == 0 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if al == 0 {
		goto g
	}
	if al == 47 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	am = 0
	Fn9215(m, 25491428, am, l2, 2, 1, 44, 8579297, d+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = am
	goto a
Q:
	if l0 == 0 {
		e = g
		goto c
	}
	goto h
w:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if az == 47 {
		goto Q
	}
	goto x
F:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	f = aC
	goto J
b:
	return 0
G:
	r = n
R:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	T = r + 1
	if uint32(T) < uint32(n+b) {
		r = T
		goto R
	}
	goto H
I:
	V = 31
	if uint32(V) <= uint32(b) {
		goto S
	}
	s = b
T:
	if s != 0 {
		goto U
	}
V:
	W = d - -64
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(W+s))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	Fn8924(m, X, 2, 9137518, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Fn9438(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	e = g
	goto c
S:
	s = V
	goto T
U:
	base.MemoryCopy(m, d - -64, l0, s)
	goto V
K:
	ae = 0
	goto N
L:
	aa = 1
	B = l0 + aa
	h = Y
	C = b - aa
	i = Z
W:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		t = h
		u = i
		goto e
	}
	if C == 0 {
		t = h
		u = i
		goto e
	}
	if i != D {
		goto X
	}
Y:
	E = 1
	ab = h + E
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ac != 0 {
		B = B + E
		h = ab
		C = C - E
		i = ac
		goto W
	}
	ad = ab
	goto M
X:
	aK = Fn27806(m, i)
	a = m.M
	aL = Fn27806(m, D)
	a = m.M
	if aK != aL {
		t = h
		u = i
		goto e
	}
	goto Y
g:
	if l1 != 0 {
		goto Z
	}
aa:
	e = f
	goto c
O:
	F = l0 + 1
	j = af
	G = 16
	k = ag
ab:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H == 0 {
		v = j
		w = k
		goto f
	}
	if G == 0 {
		v = j
		w = k
		goto f
	}
	if k != H {
		goto ac
	}
ad:
	I = 1
	ah = j + I
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ai != 0 {
		F = F + I
		j = ah
		G = G - I
		k = ai
		goto ab
	}
	aj = ah
	goto P
ac:
	aP = Fn27806(m, k)
	a = m.M
	aQ = Fn27806(m, H)
	a = m.M
	if aP != aQ {
		v = j
		w = k
		goto f
	}
	goto ad
Z:
	if ak != 0 {
		goto ae
	}
	an = 12
af:
	x = l0 + an + b + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ao = x + 1
	if aV == 47 {
		x = ao
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao - 2
	goto aa
ae:
	an = 1
	goto af
y:
	c = 25491428
	goto a
z:
	A = 0
	goto j
B:
	A = 0
	goto j
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	c = a2
	goto a
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if (a6|int32(uint32(l2)>>7))&1 == 0 {
		c = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if a7&1 != 0 {
		c = f
		goto a
	}
	O = 0
	if l2&8 == O {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	Fn8924(m, 0, 2, 9207125, d+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	c = O
	goto a
o:
	aw = 0
	goto p
}
func Fn9359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, C, i, V, W, D, X, E, r, F, e, j, s int32
	var k, G, H, I, J, t, Y, d, K, l, L, Z, u, n, h, aa int32
	var b, ab, f, ac, N, v, o, O, P, g, Q, ad, c, w, p, R int32
	var S, T, q, U, x, ae int32
	y = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = (A<<2 + 4) & -8
	C = int32(uint32(A+31)>>3) & 536870908
	i = B + C
	if 32769 <= uint32(i) {
		goto g
	}
	E = y - (i+15)&-16
	m.G0 = E
	r = C
	F = B
	e = E
	j = z
h:
	s = F + e
	if r != 0 {
		goto i
	}
j:
	k = base.I32_div_s(l2-j, int32(56))
	G = s + int32(uint32(k)>>3)&536870908
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if int32(uint32(H)>>(uint(k)%32))&1 == 0 {
		goto k
	}
l:
	if 32769 <= uint32(i) {
		goto m
	}
c:
	m.G0 = y
	return
g:
	V = Fn9485(m, i)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l1)))
		X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		r = int32(uint32(D+31)>>3) & 536870908
		F = (D<<2 + 4) & -8
		e = V
		j = X
		goto h
	}
n:
	return
i:
	base.MemoryFill(m, s, int32(0), r)
	goto j
k:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(I<<(uint(k)%32)) | int64(H))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = I
o:
	t = J - 1
	Y = *(*int32)(unsafe.Add(a, uint32(e+t<<2)))
	d = j + Y*56
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K | -2147483648
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K | -2147483640
	x = t
q:
	if x != 0 {
		J = x
		goto o
	}
	goto l
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Z
	n = 0
	h = t
r:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	b = z + aa*56
	if L != 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = ad | 2
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	w = c
d:
	if w < 0 {
		q = h
		goto e
	}
	p = base.I32_div_s(b-j, int32(56))
	R = s + int32(uint32(p)>>3)&536870908
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if int32(uint32(S)>>(uint(p)%32))&1 != 0 {
		q = h
		goto e
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(S) | int64(T<<(uint(p)%32)))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = p
	q = h + T
e:
	U = n + 1
	if uint32(U) < uint32(l) {
		u = u + 4
		n = U
		h = q
		goto r
	}
	x = q
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L*28+ab*28-4))))
	if f == 195 {
		goto t
	}
	if uint32((f+69)&255) <= 1 {
		goto u
	}
	if l == 1 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = Q | 4
		goto a
	}
	c = Q | 2
	goto a
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = ac | 4
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == l-1 {
		c = N | 6
		goto a
	}
	c = N | 4
	goto a
v:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 42 {
		c = v | 4
		goto a
	}
	o = v | 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if O&1073741824 == 0 {
		g = o
		goto b
	}
	switch f - 130 {
	case 0, 1, 9, 30, 36:
		goto f
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 31, 32, 33, 34, 35:
		g = o
		goto b
	default:
	}
	switch f - 60 {
	case 0, 13:
		goto f
	default:
		g = o
	}
b:
	if 1 < uint32((f-63)&255) {
		w = g
		goto d
	}
	if O&16777216 == 0 {
		w = g
		goto d
	}
	c = g | 4096
	goto a
f:
	P = v | 18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	g = P
	goto b
m:
	Fn9438(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	goto c
	goto c
}
func Fn9683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, U, V, c, b, d, W, X, s, Y, x, Z, aa, y, ab, ac int32
	var ad, h, ae, af, z, ag, A, ah, ai, i, aj, B, C, j, k, D int32
	var E, F, G, ak, al, am, an, t, u, H, ao, ap, aq, e, ar, v int32
	var as, I, l, at, au, av, aw, ax, f, ay, az, J, g, aA, aB, K int32
	var L, aC, aD, aE, aF, N, O, P, Q, n, o, R, S, aG, aH, aI int32
	var w, T, p, q, aJ int32
	r = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < r {
		goto d
	}
	c = l0
	b = l1
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch d + -64 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if d&128 != 0 {
		goto h
	}
	if d != 3 {
		goto i
	}
	av = 3
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto j
	}
	J = r
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto l
	}
	K = 0
m:
	L = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c = aD
	b = L
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = m.G0
	m.G0 = aJ + 32
	return q
b:
	q = p
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	N = 8
	O = int32(uint32(d) >> (uint(N) % 32))
	P = O << 2
	Q = b + P + N
	if O == 0 {
		p = Q
		goto b
	}
	n = 0
	o = Q
o:
	R = n + b
	S = n + (c + 8)
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 0
	w = o
q:
	T = n + 4
	if P != T {
		n = T
		o = w
		goto o
	}
	p = w
	goto b
g:
	ac = 65
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ad)
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	z = 262
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag&65534 == 64 {
		goto t
	}
	A = 4
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c+A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	q = b + 24
	goto a
f:
	W = 64
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(X)
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if x&65280 != 0 {
		goto v
	}
w:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa&65534 == 64 {
		goto x
	}
	y = 4
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	q = b + 24
	goto a
v:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
	goto w
x:
	y = 20
	goto y
r:
	z = 6
	goto s
t:
	A = 20
	goto u
h:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ai)
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	B = 12
	C = b + i<<2 + B
	if i == 0 {
		p = C
		goto b
	}
	j = B
	k = C
	D = r
	E = i
z:
	F = b + j
	G = c + j
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if ak != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	t = k
	u = E
B:
	H = D + 1
	if uint32(H) < uint32(u) {
		j = j + 4
		k = t
		D = H
		E = u
		goto z
	}
	p = t
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = Fn9683(m, al, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = am
	u = an
	goto B
i:
	if d != 66 {
		goto n
	}
	ao = 66
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar == 2 {
		goto C
	}
D:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
c:
	q = b + 12
	goto a
C:
	v = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if v != 0 {
		goto E
	}
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	goto F
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ay&64 == 0 {
		goto G
	}
H:
	J = f
	goto k
G:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	goto H
l:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 == 0 {
		goto I
	}
J:
	K = g
	goto m
I:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	goto J
p:
	*(*int32)(unsafe.Add(a, uint32(R+8))) = o
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = Fn9683(m, aH, o)
	a = m.M
	w = aI
	goto q
}
func Fn9795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ab, f, ac, ad, ae, g, af, ag, y, ah, ai, j, b, z, A int32
	var k, aj, ak, r, B, C, D, al, E, am, an, ao, ap, aq, s, F int32
	var ar, as, at, au, av, G, aw, ax, H, c, I, l, h, ay, az, t int32
	var J, K, L, aA, u, aB, aC, aD, aE, aF, aG, n, N, O, aH, o int32
	var P, aI, Q, R, aJ, aK, S, T, v, aL, aM, aN, U, aO, aP, i int32
	var d, V, p, W, aQ, aR, X, Y, w, Z, aS, x, aT, aU, aV, aW int32
	var aX, aY, q, aa int32
	_, _, _ = ao, aE, aW
	e = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	ad = Fn9560(m, ac, 9289563, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ar != 7 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g+19)))
	if as^1852534357|(at^1853321070) != 0 {
		goto e
	}
	au = Fn11253(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	if G == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[93]))
	ax = *(*int32)(unsafe.Add(a, _consts[94]))
	H = e
	c = ax
	I = G
	l = e
	h = aw
i:
	if h&4 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = ay
	J = az
	K = l
	L = c + 24
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aA == 0 {
		n = h
		goto c
	}
	if t != 0 {
		n = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 0 < aB {
		n = h
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = Fn11299(m, aD, J, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[93]))
	n = aG
c:
	N = I - 1
	if N != 0 {
		H = t
		c = L
		I = N
		l = K
		h = n
		goto i
	}
b:
	m.G0 = f + 16
	return
a:
	return
h:
	af = Fn11253(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	if y == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[93]))
	ai = *(*int32)(unsafe.Add(a, _consts[94]))
	j = ah
	b = ai
	z = y
	A = e
	k = e
l:
	if j&4 != 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = aj
	B = k
	C = ak
	D = b + 24
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if al == 0 {
		s = j
		goto f
	}
	if r != 0 {
		s = j
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = Fn11299(m, an, C, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[93]))
	s = aq
f:
	F = z - 1
	if F != 0 {
		j = s
		b = D
		z = F
		A = r
		k = B
		goto l
	}
	goto b
m:
	r = A
	B = k + 1
	C = k
	D = b + 16
	goto n
e:
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	if O != 0 {
		goto o
	}
p:
	v = 0
q:
	if v <= 0 {
		goto r
	}
	aM = Fn11253(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	if U == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	aP = *(*int32)(unsafe.Add(a, _consts[94]))
	i = aO
	d = aP
	V = U
	p = e
	W = e
s:
	if i&4 != 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = aR
	Y = p
	w = aQ
	Z = d + 24
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS == 0 {
		q = i
		goto d
	}
	if w != 0 {
		q = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aT != v {
		q = i
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = Fn11299(m, aV, X, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[93]))
	q = aY
d:
	aa = V - 1
	if aa != 0 {
		i = q
		d = Z
		V = aa
		p = Y
		W = w
		goto s
	}
	goto b
j:
	t = H
	J = l
	K = l + 1
	L = c + 16
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, _consts[96]))
	o = aH
	P = O << 4
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aI == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R == 0 {
		goto g
	}
	aJ = Fn27948(m, g+16, R)
	a = m.M
	if aJ == 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
		v = aK
		goto q
	}
g:
	S = 16
	T = P - S
	if T != 0 {
		o = o + S
		P = T
		goto v
	}
	goto p
r:
	Fn9533(m, 1, 8813575, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
t:
	X = p
	Y = p + 1
	w = W
	Z = d + 16
	goto u
}
func Fn9943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, U, V, x, b, c, k, y, z, A, l, W, B, X, Y, Z int32
	var C, D, aa, ab, h, ac, ad, ae, n, o, E, d, e, p, F, G int32
	var H, q, af, I, ag, ah, ai, J, K, aj, ak, i, al, am, an, r int32
	var s, L, f, g, t, N, O, P, u, ao, Q, ap, aq, ar, R, S int32
	var as, at, j, au, av, aw, v, w int32
	var ax, ay, az int64
	if l2 == 0 {
		goto i
	}
	V = 55
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(V)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(x)
	if x == 1 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(E)
	if E == 1 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(L)
	if L == 1 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return l0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(T)
	U = 54
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(U)
	goto b
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aa != 6 {
		n = D
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	h = m.T0[ab].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&64 == 0 {
		n = h
		goto d
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(ae)
	n = h
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	o = C + c<<4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = Z
	goto c
j:
	b = *(*int32)(unsafe.Add(a, _consts[97]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 1
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(c) < uint32(k) {
		goto n
	}
	y = k
	z = k << 4
o:
	A = z + 256
	l = y + 16
	if uint32(l) <= uint32(c) {
		y = l
		z = A
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = l
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B = Fn9486(m, W, A)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
		C = B
		goto c
	}
a:
	return 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aj != 6 {
		r = K
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[99]))
	i = m.T0[ak].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 == 0 {
		r = i
		goto f
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(an)
	r = i
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	s = J + e<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto l
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+124))
	J = ai
	goto e
k:
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(e) < uint32(p) {
		goto p
	}
	F = p
	G = p << 4
q:
	H = G + 256
	q = F + 16
	if uint32(q) <= uint32(e) {
		F = q
		G = H
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = q
	af = *(*int32)(unsafe.Add(a, uint32(d)+124))
	I = Fn9486(m, af, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = I
	J = I
	goto e
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as != 6 {
		v = S
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[99]))
	j = m.T0[at].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if av&64 == 0 {
		v = j
		goto h
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(aw)
	v = j
h:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	w = R + g<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return l0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+124))
	R = ar
	goto g
m:
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(g) < uint32(t) {
		goto r
	}
	N = t
	O = t << 4
s:
	P = O + 256
	u = N + 16
	if uint32(u) <= uint32(g) {
		N = u
		O = P
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = u
	ao = *(*int32)(unsafe.Add(a, uint32(f)+124))
	Q = Fn9486(m, ao, P)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = Q
	R = Q
	goto g
}
func Fn9966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, ad, b, ae, k, af, q, ag, r, ah, l, ai, aj, s, ak, al int32
	var t, u, v, w, am, an, x, y, ao, z, ap, A, aq, B, n, ar int32
	var C, D, o, as, E, F, G, H, at, I, au, J, av, K, j, L int32
	var N, O, aw, ax, P, Q, R, S, ay, az, T, p, aA, U, V, aB int32
	var aC, aD, aE, e, f, W, aF, X, aG, g, Y, aH, Z, aI, h, aa int32
	var aJ, ab, aK, i, aL, aM, aN, ac, c, aO int32
	d = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	af = *(*int32)(unsafe.Add(a, uint32(k)+308))
	if af == 4 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[100]))
	x = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 <= ao {
		goto f
	}
	z = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != z {
		goto j
	}
	n = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto k
	}
	D = 1
	o = Fn9542(m, n, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if o != 0 {
		i = o
		goto c
	}
	E = n
	F = 9
	G = D
	H = 4
l:
	Fn9525(m, F, G, 0, H, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = Fn9961(m, b+4, k, aL, i, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto d
	}
	c = ac
	goto e
i:
	q = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != q {
		goto m
	}
	l = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 4 {
		goto n
	}
	s = 1
	ak = Fn9548(m, l, b+8, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		i = 0
		goto c
	}
	t = l
	u = 9
	v = s
o:
	w = 0
	Fn9525(m, u, v, w, w, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		t = d
		u = q
		v = d
		goto o
	}
a:
	return
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	i = 0
	goto c
f:
	I = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != I {
		goto p
	}
	j = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto q
	}
	if L == 4 {
		goto r
	}
	O = 1
	aw = Fn9555(m, j, b+12, b+8, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto s
	}
	P = j
	Q = 9
	R = O
	S = 28
t:
	Fn9525(m, Q, R, 0, S, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	A = 1
	Fn9524(m, A, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	E = B
	F = z
	G = d
	H = B
	goto l
k:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	i = C
	goto c
g:
	V = Fn11639(m, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = Fn9961(m, b+4, k, aC, V, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto u
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y&64 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aH - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto b
	}
	if Y&128 != 0 {
		goto v
	}
	Fn9438(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
h:
	if p != 0 {
		i = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = aA
	goto g
q:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	p = T
	goto h
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = az
	goto h
p:
	J = 1
	Fn9524(m, J, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = 0
	P = K
	Q = I
	R = d
	S = K
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	U = N
	goto g
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto d
	}
	if aa&128 != 0 {
		goto x
	}
	Fn9438(m, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W&64 != 0 {
		c = e
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	X = aF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		c = e
		goto e
	}
	if W&128 != 0 {
		goto y
	}
	Fn9438(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = e
	goto e
y:
	Fn27978(m, f)
	a = m.M
	c = e
	goto e
v:
	Fn27978(m, g)
	a = m.M
	goto b
x:
	Fn27978(m, h)
	a = m.M
	goto d
}
func Fn9980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, b, j, d, k, e, l, f, n, g, o int32
	if l1 == 0 {
		goto c
	}
	c = Fn27955(m, l1)
	a = m.M
	b = Fn9485(m, c&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if c != 0 {
		goto d
	}
e:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(k)
	e = Fn9981(m, l0, b, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return e
c:
	h = Fn9981(m, l0, 0, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
a:
	return 0
d:
	base.MemoryCopy(m, d, l1, c)
	goto e
f:
	Fn27978(m, b)
	a = m.M
	return e
}
func Fn10361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, N, h, n, v, w, x, f, d, O, y, P, Q, R, S int32
	var c, o, T, U, V, W, X, b, Y, Z, aa, ab, ac, z, ad, ae int32
	var af, g, ag, i, ah, j, A, B, ai, aj, e, ak, p, C, al, am int32
	var k, an, ao, ap, aq, l, ar, q, as, at, r, D, au, av, aw, s int32
	var ax, E, ay, F, az, aA, aB, aC, t, aD, G, aE, H, aF, aG, aH int32
	var aI, aJ, u, aK, I, aL, J, aM, aN, aO, aP int32
	_ = ap
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 7 {
		goto l
	}
	f = h
m:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) < 2 {
		goto n
	}
	y = Fn11278(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		g = y
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10357(m, g, l0+ag, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if A&6 != 0 {
		goto o
	}
	switch A - 1 {
	case 0:
		goto p
	default:
		e = 0
	case 7:
		goto q
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ak != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	C = p + 8
	al = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if al == 0 {
		k = C
		goto g
	}
	Fn10346(m, p, e, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = C
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + at
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if D&65280 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ax == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ay - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aK == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aL - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = m.G0
	m.G0 = aP + 32
	return aO + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aB&6 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aD == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aE - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
	goto b
j:
	if o == 8 {
		goto s
	}
	if uint32(o) <= 2 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10354(m, c, l0+ae, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
l:
	if n != 10 {
		c = h
		o = n
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x != 7 {
		c = w
		o = x
		goto j
	}
	f = w
	goto m
n:
	g = d
	goto c
a:
	return 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10353(m, T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto u
	}
v:
	b = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Z != 2 {
		g = b
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
u:
	Fn10091(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto v
o:
	e = l0 + j
	goto d
q:
	B = l0 + j
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ai != 0 {
		e = B
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = 25636024
	goto d
p:
	e = j
	goto d
g:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[101])))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = k
	goto r
}
func Fn10367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, L, c, N, k, O, P, f, Q, h, x, y, R, S, b, i int32
	var z, A, T, B, l, U, V, n, W, X, Y, Z, o, d, aa, ab int32
	var j, ac, ad, ae, af, p, C, ag, ah, e, q, ai, aj, ak, al, am int32
	var an, g, ao, r, ap, aq, s, D, ar, as, at, au, E, av, aw, ax int32
	var t, ay, F, az, G, aA, aB, aC, u, aD, H, aE, I, aF, aG, aH int32
	var v, aI, J, aJ, K, aK, aL, aM int32
	_ = am
	w = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if O == 12 {
		goto l
	}
	f = k
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if x&6 != 0 {
		goto n
	}
	switch x - 1 {
	case 0:
		goto o
	default:
		b = w
	case 7:
		goto p
	}
d:
	i = l0 + Q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z != 8 {
		goto q
	}
	B = f
r:
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if U == 6 {
		goto s
	}
	n = Fn11641(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n != 0 {
		o = n
		d = n
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aD == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aE - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aI == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aM + 56
l:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	f = P
	goto m
n:
	b = l0 + h
	goto d
p:
	y = l0 + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		b = y
		goto d
	}
	Fn10097(m, h, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 25636024
	goto d
o:
	b = h
	goto d
a:
	return 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	j = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		goto t
	}
	Fn10366(m, l, o, c, b, l1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	Fn10314(m, f, i, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	if z != 10 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if T != 8 {
		goto i
	}
	B = A + 8
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	o = V
	d = 0
	goto f
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ad - 10 {
	case 0:
		goto u
	default:
		e = j
	case 5:
		goto v
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ai&33554431 == 0 {
		goto j
	}
	Fn10365(m, q, e, b, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = e
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aq
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if D&65280 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
	goto c
u:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	C = p + 8
	ag = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ag == 0 {
		e = C
		goto w
	}
	Fn10346(m, p, b, l1, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = C
	goto k
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 1
	goto c
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[101])))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = e
	goto k
}
func Fn10375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, u, K, L, N, v, O, w, i, f, P, Q, R, S, T int32
	var U, V, W, X, x, Y, Z, g, c, aa, y, ab, k, ac, ad, ae int32
	var af, ag, l, ah, ai, aj, ak, al, n, am, z, an, A, ao, ap, aq int32
	var j, B, C, ar, as, d, at, o, D, au, av, e, aw, ax, ay, az int32
	var aA, aB, h, aC, p, aD, aE, q, E, aF, aG, aH, r, aI, F, aJ int32
	var G, aK, aL, aM, aN, aO, aP, aQ, s, aR, H, aS, I, aT, aU, aV int32
	var t int32
	_, _ = U, aA
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K != 1 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch L {
	case 0:
		goto p
	case 1:
		goto g
	default:
	}
c:
	x = Fn10095(m, b+20, u, 2, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = x
	c = Z
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aa&28 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	if y == 0 {
		goto q
	}
	k = y
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == ac {
		goto s
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ad&8 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = Fn11543(m, af, k)
	a = m.M
	l = ag
k:
	if l != 0 {
		goto j
	}
	Fn10064(m, c, 8405026)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 != 0 {
		goto u
	}
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	A = an - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = aq
l:
	m.G0 = b + 32
	return t
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 != 0 {
		goto w
	}
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aP&6 == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aR == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = aV
	goto l
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = O + u
	i = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(w+8)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P != 0 {
		g = i
		c = f
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if Q&33554431 == 0 {
		g = i
		c = f
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = Fn9852(m, T, b+28, b+24, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Fn11869(m, 0, 8656150, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = 1
	if uint32(v) < uint32(N&15-v) {
		goto c
	}
	goto g
a:
	return 0
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if B&6 != 0 {
		goto y
	}
	switch B - 1 {
	case 0:
		goto z
	default:
		d = 0
	case 7:
		goto A
	}
b:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at != 10 {
		e = g
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = o + 8
	au = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if au == 0 {
		e = D
		goto m
	}
	Fn10346(m, o, d, l1, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = D
n:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aE
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if E&65280 == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = aM + 56
	goto l
q:
	ab = Fn10026(m)
	a = m.M
	k = ab
	goto r
s:
	l = 1
	goto k
t:
	l = 0
	goto k
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto v
y:
	d = l0 + j
	goto b
A:
	C = l0 + j
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		d = C
		goto b
	}
	Fn10097(m, j, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = 25636024
	goto b
z:
	d = j
	goto b
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw&33554431 != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[101])))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, e, e, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = e
	goto n
B:
	Fn10365(m, c, e, d, l1, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = e
	goto n
w:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto x
}
func Fn10756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, w, b, r, J, K, x, L, n, i, y, N, O, P, e int32
	var s, Q, R, o, z, j, S, T, f, k, U, V, W, X, A, Y int32
	var B, t, u, Z, aa, g, p, ab, ac, ad, l, ae, af, c, q, ag int32
	var C, ah, ai, h, aj, ak, D, al, am, v, an, E, ao, F, ap, aq int32
	var ar, as, at, G, au, H, av, aw, ax, ay, az int32
	var aA, aB, aC, aD int64
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto j
	}
	b = d
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&3 != 0 {
		goto f
	}
	if r != 4 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J == 2 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = K
	t = l1 + 4
m:
	u = l0 + B
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Z != 12 {
		g = u
		p = t
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	g = aa
	p = t
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab != 1 {
		c = g
		q = p
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac == 10 {
		c = g
		q = p
		goto c
	}
	Fn11863(m, 8, 8870582, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = Fn9460(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149697
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
b:
	ar = *(*int32)(unsafe.Add(a, _consts[103]))
	if ar == l0 {
		goto n
	}
h:
	if b != d {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if at == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = au - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	Fn10755(m, l0, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn10483(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = d + 16
	return ay
j:
	b = w
	goto k
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag == 10 {
		goto o
	}
	h = Fn9460(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	D = h
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	v = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if an == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	k = Fn9460(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149697
	aB = *(*int64)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if W != 1 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if X == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
	goto b
l:
	o = l1 + 4
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 8 {
		B = z
		t = o
		goto m
	}
	j = l0 + z
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if S != 0 {
		c = j
		q = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T != 4 {
		c = j
		q = o
		goto c
	}
	g = j
	p = o
	goto g
f:
	x = 0
	Fn11863(m, 8, 8870582, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto q
	}
	if i != 8 {
		goto r
	}
	y = l0 + n
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if N != 0 {
		f = y
		goto d
	}
	Fn10097(m, n, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	e = 25636024
	s = P
i:
	if s&255 != 4 {
		f = e
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q != 10 {
		f = e
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aA
	goto b
a:
	return 0
q:
	e = l0 + n
	s = i
	goto i
r:
	if i != 1 {
		e = x
		s = i
		goto i
	}
	f = n
	goto d
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai
	goto p
n:
	Fn11604(m, l0, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn11304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, P, p, Q, R, S, e, T, U, V, W, X, b, Y, Z int32
	var aa, ab, ac, ad, ae, h, af, ag, q, ah, ai, aj, c, ak, al, am int32
	var an, r, s, t, i, u, ao, v, ap, w, x, f, aq, ar, y, as int32
	var at, au, z, A, B, g, av, C, aw, ax, ay, D, E, az, F, G int32
	var H, I, j, J, K, L, N, O, aA, k, l int32
	var d int64
	_, _, _, _ = R, U, W, at
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto h
	}
	if n&8 != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(ap|l1)<<2)))
	if w != -1 {
		goto j
	}
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(as) < uint32(ao) {
		goto b
	}
	at = Fn11287(m, l0, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = z * 24
	g = A + B
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = (av | l1) << 2
	aw = *(*int32)(unsafe.Add(a, uint32(A+C)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ax+C))) = B
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ay <= l1 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az + 1
	k = g
n:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	l = k
d:
	return l
c:
	F = l1 << 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(H) < uint32(l1) {
		goto o
	}
e:
	N = 1
	O = l1 + N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA + N
	k = F + G
	goto n
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(o) {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(T) <= uint32(int32(uint32(e)>>1)) {
		goto f
	}
	U = Fn11259(m, l0, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = P + l1<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Q != 0 {
		l = p
		goto d
	}
	R = Fn11266(m, l0, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return 0
f:
	if uint32(e) <= uint32(o) {
		goto q
	}
r:
	W = Fn11266(m, l0, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto r
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ah&128 != 0 {
		goto t
	}
	if b == 8 {
		goto u
	}
	am = Fn9485(m, b<<5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = am
v:
	s = 0
	t = s - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = b << 3
	u = r + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if i == s {
		goto b
	}
	base.MemoryFill(m, u+t<<2, int32(255), i)
	goto b
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Y&128 != 0 {
		goto w
	}
	if b == 8 {
		goto x
	}
	ad = Fn9485(m, b<<4|8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
g:
	af = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = h - ag<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(q-8))) = -1
	goto c
w:
	Z = Fn9436(m, b<<4|8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto g
x:
	ab = Fn9469(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = ab
	goto g
t:
	ai = Fn9436(m, b<<5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = ai
	goto v
u:
	c = Fn9472(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	al = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
j:
	x = w
y:
	f = x + v
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == aq {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != -1 {
		x = y
		goto y
	}
	goto k
z:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ar == 0 {
		l = f
		goto d
	}
	goto A
l:
	D = l1 + 1
	if D < l1 {
		goto B
	}
	E = D
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	goto m
B:
	E = 2147483647
	goto C
o:
	I = H << 4
	j = I + G + 8
	J = F - I
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	K = 16
	L = J - K
	if L != 0 {
		j = j + K
		J = L
		goto D
	}
	goto e
	goto e
}
func Fn11309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, ao, c, L, ap, N, r, s, aq, l, t, u, j, v, O, w int32
	var f, x, P, y, ar, z, as, A, B, C, Q, R, S, D, T, E int32
	var n, F, G, e, H, b, o, at, g, au, av, aw, ax, ay, az, aA int32
	var aB, U, aC, V, aD, W, aE, aF, aG, aH, X, Y, k, aI, aJ, I int32
	var J, aK, p, d, Z, aa, aL, ab, h, K, ac, ad, aM, aN, ae, af int32
	var ag, i, aO, ah, ai, aj, aP, ak, al, am, an, aQ, aR, aS, aT, aU int32
	var aV int32
	q = 0
	ao = m.G0
	c = ao - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == q {
		goto i
	}
	r = L
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(s+(aq|r)<<2)))
	if l == -1 {
		goto a
	}
	t = l + s
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l1 == u {
		e = u
		H = l
		b = t
		o = q
		goto e
	}
	v = u
	w = l
	x = t
	y = q
	j = v
	O = w
	f = x
	P = y
k:
	if j == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar != r {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != as {
		goto b
	}
	A = 0
	if z == A {
		E = A
		goto f
	}
	B = j + 16
	C = l1 + 16
	Q = z
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R == S {
		goto m
	}
	E = R - S
f:
	if E != 0 {
		goto b
	}
	e = j
	H = O
	b = f
	o = P
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if at == 12 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto d
	}
	if U&128 != 0 {
		goto o
	}
	Fn9438(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aE+(aF|aG)<<2))) = W
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH - X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = Y - X
	aI = base.I32_div_u_s(H, int32(24))
	if k != aI {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if k == 0 {
		d = k
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = k
	J = aJ + Y*24 - 40
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aK != 0 {
		d = I
		goto h
	}
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if p != 0 {
		I = p
		J = J - 24
		goto r
	}
	d = p
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Z) < uint32(d) {
		goto s
	}
	aa = d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aL == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[104]))
	if ab == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[105]))
	K = 12
	ac = ab * K
	ad = ac - K
	aM = base.I32_div_u_s(ad, K)
	if aM&1 == 0 {
		goto u
	}
	ag = h
v:
	if uint32(ad) < 12 {
		goto c
	}
	i = ag
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == aO {
		goto x
	}
y:
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if l0 == aP {
		goto z
	}
A:
	an = i + 24
	if an != h+ac {
		i = an
		goto w
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aQ != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
a:
	m.G0 = c + 16
	return
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11766(m, l1+16, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	r = N
	goto j
C:
	e = G
	H = n
	b = F
	o = f
	goto e
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == -1 {
		goto a
	}
	F = n + s
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != l1 {
		v = G
		w = n
		x = F
		y = f
		j = v
		O = w
		f = x
		P = y
		goto k
	}
	goto C
m:
	D = 1
	T = Q - D
	if T != 0 {
		B = B + D
		C = C + D
		Q = T
		goto l
	}
	E = A
	goto f
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if av != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB | 32
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[az].(func(*base.Module, int32))(m, c)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto E
	}
g:
	return
o:
	Fn27978(m, e)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	goto q
s:
	aa = Z
	goto t
u:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aN {
		goto F
	}
G:
	ag = h + 12
	goto v
F:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ae) < uint32(d) {
		goto H
	}
	af = d
I:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af
	goto G
H:
	af = ae
	goto I
x:
	ah = i + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) < uint32(d) {
		goto J
	}
	aj = d
K:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	goto y
J:
	aj = ai
	goto K
z:
	ak = i + 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(al) < uint32(d) {
		goto L
	}
	am = d
M:
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	goto A
L:
	am = al
	goto M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aU].(func(*base.Module, int32))(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, i, j, r, s, t, I, k, u, J, g, K, L, N, O int32
	var v, P, w, Q, d, x, R, S, y, z, l, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, c, ad, ae, af, ag, A, ah, ai, e, B, aj int32
	var ak, al, C, D, n, am, an, ao, ap, aq, ar, as, at, au, av, f int32
	var aw, h, ax, E, ay, az, aA, aB, aC, aD, o int32
	var p, aE, F, q, aF, G float64
	H = m.G0
	b = H - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+248))
	if j != 0 {
		goto j
	}
	Fn11561(m, i)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
g:
	m.G0 = b + 32
	return o
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&65280 == 0 {
		g = l1
		goto h
	}
	if r&255 == 10 {
		goto k
	}
	k = l1
l:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	g = k
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = 0
	Fn10032(m, P, l0, i, b+16, v, b, w, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = b + 16
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 10 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ai + 8
	goto m
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = s + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if I == 0 {
		g = t
		goto h
	}
	k = t
	goto l
a:
	return 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ax - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if E == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA&-1008 == 0 {
		goto p
	}
i:
	Fn11796(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = h
	goto g
q:
	e = b + 16
r:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if base.B2i32(B != 10) == 0 {
		goto s
	}
	switch B - 3 {
	case 0:
		goto e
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
z:
	f = 0
b:
	Fn11796(m, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = f
	goto d
n:
	switch x - 3 {
	case 0:
		goto f
	case 1:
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
	default:
	}
G:
	c = 0
c:
	Fn11796(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l2 == 0 {
		h = c
		goto d
	}
	if c == 0 {
		h = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if ae != 0 {
		h = c
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 0
	Fn10032(m, af, l0, ag, b+16, 1, b, A, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
F:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c = base.B2i32(ac != 0)
	goto c
E:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if Y == 3283 {
		goto H
	}
	Z = Fn11660(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto c
D:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	c = base.B2i32(V != 0)
	goto c
f:
	c = 1
	goto c
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if 1 < uint32(z) {
		goto f
	}
	l = 0
	if z == l {
		c = l
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if T == 48 {
		c = l
		goto c
	}
	goto f
B:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto I
	}
	F = p
J:
	if base.F64_ne(F, float64(0)) != 0 {
		goto f
	}
	goto G
A:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	c = base.B2i32(R != 0)
	goto c
I:
	Fn11636(m, 18)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(d)))
	F = aE
	goto J
H:
	c = 1
	goto c
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	e = aj + 8
	goto r
y:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	f = base.B2i32(av != 0)
	goto b
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if ar == 3283 {
		goto K
	}
	as = Fn11660(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	f = base.B2i32(ao != 0)
	goto b
e:
	f = 1
	goto b
v:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 1 < uint32(D) {
		goto e
	}
	n = 0
	if D == n {
		f = n
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if am == 48 {
		f = n
		goto b
	}
	goto e
u:
	q = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(q, q) != 0 {
		goto L
	}
	G = q
M:
	if base.F64_ne(G, float64(0)) != 0 {
		goto e
	}
	goto z
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(ak != 0)
	goto b
L:
	Fn11636(m, 18)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e)))
	G = aF
	goto M
K:
	f = 1
	goto b
o:
	Fn11591(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = h
	goto g
p:
	Fn11207(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, e, n, J, K, L, N, b, O, P, c, o, Q, p, k, q int32
	var h, R, S, T, r, U, s, V, W, X, Y, Z, t, aa, ab, ac int32
	var ad, ae, af, u, ag, v, w, ah, ai, x, aj, ak, al, am, an, ao int32
	var y, ap, z, aq, l, i, j, f, ar, A, B, as, g, C, at, au int32
	var av, aw, D, E, ax, F, ay, az, G, aA, H, aB, aC, d int32
	I = m.G0
	e = I - 16
	m.G0 = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 4 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K != 4 {
		b = l1
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = N & L
d:
	d = 0
b:
	m.G0 = e + 16
	return d
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 10 {
		goto l
	}
	c = l2
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch o - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if o != 8 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if t == 0 {
		goto e
	}
	aa = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, b, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = 0
		goto b
	}
e:
	ac = Fn11631(m, b, e+15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ae != 1 {
		v = ac
		goto i
	}
	Fn11650(m, 9272114, b, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = -1
	if l0 == b {
		d = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = u
	goto b
k:
	if n != 10 {
		b = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = J + 8
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = P + 8
	goto m
f:
	f = Fn9485(m, i&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if as != 0 {
		goto p
	}
	F = A
q:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(F+f)+16)) = uint8(ay)
	if l0 != b {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 4 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ap
s:
	if l0 == b {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = z & v
	goto d
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	v = ag
	goto i
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(k) < uint32(h) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if h != 1 {
		l = b
		i = h
		j = c
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if l0 != b {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(R&S&255<<2)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto d
v:
	l = c
	i = k
	j = b
	goto f
w:
	l = b
	i = h
	j = c
	goto f
a:
	return 0
r:
	if w != 8 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if x == 0 {
		goto j
	}
	aj = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, b, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = 0
		goto b
	}
j:
	al = Fn11631(m, c, e+14)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if an != 1 {
		z = al
		goto s
	}
	Fn11650(m, 9272114, b, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = y
	goto b
t:
	Fn11796(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
p:
	g = 16
	C = B
x:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+g))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	aw = au & av
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(aw)
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g-15) < uint32(ax) {
		g = D
		C = E
		goto x
	}
	F = D - 16
	goto q
}
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, e, n, J, K, L, N, b, O, P, c, o, Q, p, k, q int32
	var h, R, S, T, r, U, s, V, W, X, Y, Z, t, aa, ab, ac int32
	var ad, ae, af, u, ag, v, w, ah, ai, x, aj, ak, al, am, an, ao int32
	var y, ap, z, aq, l, i, j, f, ar, A, B, as, g, C, at, au int32
	var av, aw, D, E, ax, F, ay, az, G, aA, H, aB, aC, d int32
	I = m.G0
	e = I - 16
	m.G0 = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 4 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K != 4 {
		b = l1
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = N ^ L
d:
	d = 0
b:
	m.G0 = e + 16
	return d
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 10 {
		goto l
	}
	c = l2
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch o - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if o != 8 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if t == 0 {
		goto e
	}
	aa = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, b, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = 0
		goto b
	}
e:
	ac = Fn11631(m, b, e+15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ae != 1 {
		v = ac
		goto i
	}
	Fn11650(m, 9005077, b, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = -1
	if l0 == b {
		d = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = u
	goto b
k:
	if n != 10 {
		b = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = J + 8
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = P + 8
	goto m
f:
	f = Fn9485(m, i&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if as != 0 {
		goto p
	}
	F = A
q:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(F+f)+16)) = uint8(ay)
	if l0 != b {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 4 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ap
s:
	if l0 == b {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = z ^ v
	goto d
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	v = ag
	goto i
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(k) < uint32(h) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if h != 1 {
		l = b
		i = h
		j = c
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if l0 != b {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32((R^S)&255<<2)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto d
v:
	l = c
	i = k
	j = b
	goto f
w:
	l = b
	i = h
	j = c
	goto f
a:
	return 0
r:
	if w != 8 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if x == 0 {
		goto j
	}
	aj = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, b, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = 0
		goto b
	}
j:
	al = Fn11631(m, c, e+14)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if an != 1 {
		z = al
		goto s
	}
	Fn11650(m, 9005077, b, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = y
	goto b
t:
	Fn11796(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
p:
	g = 16
	C = B
x:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+g))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	aw = au ^ av
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(aw)
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g-15) < uint32(ax) {
		g = D
		C = E
		goto x
	}
	F = D - 16
	goto q
}
func Fn11922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, N, p, O, c, P, q, r, k, Q, s, t, u, v, w int32
	var R, S, T, x, U, V, W, y, X, Y, Z, aa, ab, l, z, A int32
	var B, ac, ad, C, D, b, e, ae, af, ag, E, h, F, ah, G, ai int32
	var aj, H, i, I, ak, J, al, n, am, an, ao, ap, aq, ar, K, j int32
	var as, o, at, au, av, aw, ax, ay, L, f int32
	_, _, _, _ = aa, ad, ap, ax
	g = m.G0
	d = g + -64
	m.G0 = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+360)))
	if N != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	if p < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if O != 0 {
		goto e
	}
	c = Fn9436(m, 131092)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 131072
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	r = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	k = Fn12017(m, p, r, q)
	a = m.M
	if k < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = c
m:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		l = z
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if A != 0 {
		goto n
	}
	B = l1 + 364
o:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = l
	if k != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	ad = Fn12021(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = -1
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if C != 0 {
		goto p
	}
	o = 0
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	if 0 <= at {
		L = o
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 16
	Fn11919(m, 3, 8753829, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = Fn11311(m, l0+16444, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	f = -1
c:
	m.G0 = d - -64
	return f
d:
	f = 0
	goto c
a:
	return 0
l:
	Q = *(*int32)(unsafe.Add(a, _consts[107]))
	if 2 <= Q {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == c {
		goto g
	}
	Fn27978(m, y)
	a = m.M
g:
	Fn27978(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X + 16
	Fn11919(m, 3, 8753829, g+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = Fn11311(m, l0+16444, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = -1
	goto c
r:
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	if t == 0 {
		goto t
	}
	v = t
u:
	if uint32(s) <= 76 {
		goto v
	}
	w = 0
w:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[74]))))
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	T = Fn27816(m, R+24457136, S)
	a = m.M
	x = Fn9515(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = x
	Fn11919(m, 2, 8580213, g+-16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn27978(m, x)
	a = m.M
	goto s
t:
	u = 25709480
	*(*int32)(unsafe.Add(a, _consts[73])) = u
	v = u
	goto u
v:
	w = s
	goto w
n:
	B = A
	goto o
f:
	if L != 0 {
		f = -1
		goto c
	}
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = C
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch ae {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if e != 0 {
		b = e
		goto h
	}
i:
	j = 0
j:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if as != 0 {
		L = j
		goto f
	}
	o = j
	goto q
z:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = K
	j = K
	goto j
b:
	Fn27978(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = e
	if e != 0 {
		b = e
		goto h
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F - h
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + h
	goto i
k:
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	switch n {
	case 0, 6:
		j = base.B2i32(n != 0) & base.B2i32(n != 6)
		goto j
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am + 16
	Fn11919(m, 3, 8753829, g+-48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn11311(m, l0+16444, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = -1
	goto c
y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 0
	i = Fn12016(m, D, ai, aj, H)
	a = m.M
	if i < H {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I - i
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al + i
	goto i
x:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	h = Fn12016(m, D, af, ag, E)
	a = m.M
	if h < E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != h {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == b {
		goto b
	}
	Fn27978(m, G)
	a = m.M
	goto b
B:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == b {
		goto b
	}
	Fn27978(m, J)
	a = m.M
	goto b
}
func Fn12077(m *base.Module) {
	a := m.M
	var Y, b, x, c, d, y, H, k, I, J, z, Z, K, aa, ab, p int32
	var L, N, ac, q, O, P, ad, ae int32
	var af, l, r, s, A, B, n, Q, R, S, T, U, C, V, e, t int64
	var u, g, h, D, E, W, f, v, w, i, j, F, G, ag, o, X int64
	Y = m.G0
	b = Y - 48
	m.G0 = b
	af = *(*int64)(unsafe.Add(a, _consts[108]))
	x = b + 28
	l = af
	r = 1
g:
	s = int64(1) << (uint(r) % 64)
	if l&s == 0 {
		o = l
		goto a
	}
	A = *(*int64)(unsafe.Add(a, _consts[109]))
	if A&s != 0 {
		o = l
		goto a
	}
	B = l & (s ^ -1)
	*(*int64)(unsafe.Add(a, _consts[108])) = B
	c = base.I32_wrap_i64(r)
	d = c * 136
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	if y == 3205 {
		o = B
		goto a
	}
	if y == 0 {
		goto h
	}
	n = 1
	k = 9
	Q = 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+25686052+int32(uint32(k-8)>>3)))))
	J = 1
	if int32(uint32(I)>>(uint((k-J)&7)%32))&J != 0 {
		goto j
	}
	R = 0
k:
	S = R | Q
	if n != 63 {
		goto l
	}
	U = S | A
	*(*int64)(unsafe.Add(a, _consts[109])) = U
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	if z&1073741824 == 0 {
		goto m
	}
n:
	if z&4 != 0 {
		goto o
	}
	if z < 0 {
		goto p
	}
q:
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
r:
	*(*int64)(unsafe.Add(a, _consts[109])) = A
	Fn12077(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, _consts[108]))
	o = ag
a:
	X = r + 1
	if X != 64 {
		l = o
		r = X
		goto g
	}
	m.G0 = b + 48
	return
h:
	if int32(1)<<(uint(c)%32)&277217280 != 0 {
		goto s
	}
	H = 0
t:
	if H != 0 {
		o = B
		goto a
	}
	Fn27720(m, c|128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = base.B2i32(uint32(c) <= 28)
	goto t
j:
	R = int64(1) << (uint(n) % 64)
	goto k
l:
	if int32(uint32(I)>>(uint(k&7)%32))&1 != 0 {
		goto u
	}
	T = 0
v:
	n = n + 2
	k = k + 2
	Q = T | S
	goto i
u:
	T = int64(2) << (uint(n) % 64)
	goto v
m:
	*(*int64)(unsafe.Add(a, _consts[109])) = U | s
	goto n
o:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42
	Z = Fn12051(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x))) = C
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = C
	K = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	if ab < K {
		goto w
	}
x:
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, c, b+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))) = 0
	V = 0
	e = 1
	p = 25686320
	t = V
	u = V
y:
	L = *(*int32)(unsafe.Add(a, uint32(p-136)))
	if L == 3205 {
		goto z
	}
	if L == 0 {
		g = t
		h = u
		goto c
	}
	g = int64(1)<<(uint(e)%64) | t
	h = u
c:
	if e != 63 {
		goto A
	}
	m.Gophper.Sig_watch(m, g, h)
	a = m.M
	goto x
z:
	g = t
	h = u | int64(1)<<(uint(e)%64)
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 3205 {
		goto B
	}
	D = g
	E = h | int64(2)<<(uint(e)%64)
d:
	e = e + 2
	p = p + 272
	t = D
	u = E
	goto y
B:
	if N == 0 {
		D = g
		E = h
		goto d
	}
	D = int64(2)<<(uint(e)%64) | g
	E = h
	goto d
b:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))) = 0
	W = 0
	f = 1
	q = 25686320
	v = W
	w = W
C:
	O = *(*int32)(unsafe.Add(a, uint32(q-136)))
	if O == 3205 {
		goto D
	}
	if O == 0 {
		i = v
		j = w
		goto e
	}
	i = int64(1)<<(uint(f)%64) | v
	j = w
e:
	if f != 63 {
		goto E
	}
	m.Gophper.Sig_watch(m, i, j)
	a = m.M
	goto q
D:
	i = v
	j = w | int64(1)<<(uint(f)%64)
	goto e
E:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P != 3205 {
		goto F
	}
	F = i
	G = j | int64(2)<<(uint(f)%64)
f:
	f = f + 2
	q = q + 272
	v = F
	w = G
	goto C
F:
	if P == 0 {
		F = i
		G = j
		goto f
	}
	F = int64(2)<<(uint(f)%64) | i
	G = j
	goto f
}
func Fn12243(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, N, O, P, Q, r, C, s, f, l, t, g, n, u, D, v int32
	var E, b, c, F, G, R, w, H, h, o, I, i, x, S, y, J int32
	var p, z, d, T, U, V, q, j, A, K, L, k, e int32
	if l0 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch B - 73 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto i
	default:
	}
	switch B - 105 {
	case 0:
		goto j
	default:
	case 15:
		goto k
	}
c:
	s = 0
l:
	f = s + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if uint32((l&223-65)&255) < 26 {
		s = f
		goto l
	}
	t = f - 1
	if 4 <= t {
		goto m
	}
	if t < 2 {
		goto a
	}
	g = 1
	if l == 0 {
		e = g
		goto b
	}
	if l != 45 {
		goto a
	}
	n = l0 + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((u-48)&255) < 10 {
		goto n
	}
	if uint32((u&223-65)&255) <= 25 {
		goto o
	}
	b = n
	c = u
p:
	F = b - l0
	G = F - f
	switch G - 2 {
	case 0:
		q = b
		j = c
		goto e
	default:
	case 2:
		i = b
		x = c
		goto q
	}
	if uint32(G-5) < 4 {
		k = c
		goto f
	}
	if F-3 != f {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	if c != 45 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((R-48)&255) < 10 {
		goto r
	}
	w = 0
s:
	H = 1
	h = w + H
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w+b+H))))
	if uint32((o&223-65)&255) < 26 {
		w = h
		goto s
	}
	I = b + h
	if h == 3 {
		q = I
		j = o
		goto e
	}
	if uint32(h-6) < 4 {
		k = o
		goto f
	}
	if h != 5 {
		goto a
	}
	i = I
	x = o
q:
	if x == 0 {
		e = g
		goto b
	}
	if x != 45 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((S-48)&255) < 10 {
		goto t
	}
	y = 0
u:
	J = 1
	p = y + J
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+i+J))))
	if uint32((z&223-65)&255) < 26 {
		y = p
		goto u
	}
	if uint32(p-6) < 4 {
		k = z
		goto f
	}
	if p != 3 {
		goto a
	}
	q = i + p
	j = z
e:
	if j == 0 {
		e = g
		goto b
	}
	if j != 45 {
		goto a
	}
	A = g
v:
	K = A + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q+A))))
	if uint32((L&223-65)&255) < 26 {
		A = K
		goto v
	}
	if uint32(K-11) < 4294967292 {
		e = 0
		goto b
	}
	k = L
f:
	return base.B2i32(k == 0) | base.B2i32(k == 45)
b:
	return e
a:
	e = 0
	goto b
d:
	r = l0 + 2
w:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((C&223-65)&255) < 26 {
		r = r + 1
		goto w
	}
	return base.B2i32(C == 0)
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if Q != 45 {
		goto c
	}
	goto d
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if P == 45 {
		goto d
	}
	goto c
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if O != 45 {
		goto c
	}
	goto d
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if N != 45 {
		goto c
	}
	goto d
m:
	return base.B2i32(l == 0) & base.B2i32(uint32(t) < 9)
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((T-48)&255) {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((U-48)&255) {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	q = d + 3
	j = V
	goto e
n:
	d = n
	goto g
o:
	D = n
x:
	v = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((E&223-65)&255) < 26 {
		D = v
		goto x
	}
	b = v
	c = E
	goto p
r:
	d = b + 1
	goto g
t:
	d = i + 1
	goto g
}
func Fn12643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var E, c, p, i, F, G, q, H, I, b, J, j, K, L, g, N int32
	var h, O, d, r, P, s, Q, R, S, t, T, u, U, V, W, X int32
	var Y, Z, aa, v, ab, w, ac, ad, ae, x, af, ag, y, ah, ai, e int32
	var z, aj, A, ak, al, am, B, an, C, ao, ap, aq, ar, as, at, au int32
	var k, av, f int32
	var D, l, n, o int64
	E = m.G0
	c = E - 80
	m.G0 = c
	if l6 != 0 {
		goto d
	}
	p = 0
e:
	if p == 0 {
		goto f
	}
	if uint32(l3) <= 2 {
		goto g
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	Fn12644(m, k, k, 115, k, 9303953, c - -64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = c + 80
	return f
d:
	p = l0
	goto e
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn12644(m, i, i, 115, i, 9303953, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = -1
		goto b
	}
a:
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if G != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	b = m.T0[I].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	L = *(*int32)(unsafe.Add(a, _consts[112]))
	g = m.T0[L].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn12202(m, h, h, h, 21, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9303009
	v = 0
	Fn12644(m, v, l0, 1950, v, 8580213, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 9303203
	q = 0
	Fn12644(m, q, l0, 1951, q, 8580213, c+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = -1
	goto b
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l3 == 1 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	ac = Fn12645(m, b, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= ac {
		goto c
	}
	Fn12646(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = -1
	goto b
i:
	j = 0
	Fn12202(m, j, j, j, 21, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t != 0 {
		goto r
	}
s:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[X].(func(*base.Module, int32))(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = P << 2
	if s != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[R].(func(*base.Module, int32))(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
t:
	base.MemoryFill(m, r, int32(0), s)
	goto u
r:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = T << 2
	if u != 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
v:
	base.MemoryFill(m, t, int32(0), u)
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
	goto o
c:
	x = Fn12597(m, l6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if x < 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e != 0 {
		goto y
	}
z:
	at = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[at].(func(*base.Module, int32))(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = x
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8609196
	y = 0
	Fn12644(m, b, y, ag, y, 8580213, c+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn12646(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = -1
	goto b
y:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if z != 0 {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B != 0 {
		goto C
	}
D:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	ar = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[ar].(func(*base.Module, int32))(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = aj << 2
	if A != 0 {
		goto E
	}
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
E:
	base.MemoryFill(m, z, int32(0), A)
	goto F
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = an << 2
	if C != 0 {
		goto G
	}
H:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[ap].(func(*base.Module, int32))(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto D
G:
	base.MemoryFill(m, B, int32(0), C)
	goto H
}
func Fn13662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, g, ap, H, e, n, I, J, K, L, aq, j, w, k, ar int32
	var N, o, x, as, y, at, O, P, au, Q, p, z, av, A, aw, R int32
	var S, ax, T, U, ay, V, q, W, az, X, aA, Y, r, B, aB, C int32
	var aC, Z, aa, aD, ab, s, D, aE, E, aF, ac, ad, aG, ae, aH, aI int32
	var af, aJ, ag, ah, aK, ai, aL, aM, aN, t, u, F, f, aO, aP, aQ int32
	var aR, aj, aS, h, ak, aT, aU, aV, al, l, v, i, aW, am, aX, G int32
	var an, aY, ao, b int32
	d = 0
	c = m.G0
	g = c + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	if l0 == d {
		b = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 62 {
		b = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = base.B2i32(H == 63)
	n = l1 - e
	if 39 < n {
		b = d
		goto a
	}
	if n != 0 {
		goto g
	}
h:
	I = c + -48
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(I+n))) = uint8(J)
	K = 43
	L = Fn27947(m, I, K)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aq == K {
		goto i
	}
	j = J
j:
	if j == 0 {
		goto k
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ai)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aL == ai {
		b = d
		goto a
	}
	Fn13663(m, c+-52, c+-56, c+-48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	Fn13663(m, c+-52, c+-56, j+1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if F != 0 {
		goto n
	}
	f = d
o:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	if u == aO {
		goto p
	}
q:
	if f == 1800 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	if u == aQ {
		goto s
	}
t:
	f = f + 120
	goto o
a:
	m.G0 = g - -64
	return b
g:
	base.MemoryCopy(m, c+-48, l0+base.B2i32(H == 63), n)
	goto h
c:
	b = 1
	goto a
b:
	v = 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + v
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l2+i<<(uint(v)%32))+4)) = uint16(aW)
	if i == 0 {
		b = v
		goto a
	}
	am = l2 + 4
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(am+i<<1))))
	G = am
	an = i
u:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if aX != aY {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto c
n:
	aj = *(*int32)(unsafe.Add(a, uint32(F)+960))
	if aj == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)+968))
	h = aS
	ak = aj
x:
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT != u {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if aU != t {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if aV != 0 {
		l = h
		goto b
	}
	goto c
y:
	l = f + 23322128
	goto b
f:
	l = k + 23322128
	goto b
i:
	j = L
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if w == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+960))
	if ay == 0 {
		goto A
	}
	V = w
	q = d
	W = 0
B:
	az = *(*int32)(unsafe.Add(a, uint32(V)+968))
	X = az + q
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if Y != 0 {
		goto C
	}
D:
	s = c + -48
	D = aA
E:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	E = Fn15801(m, aE)
	a = m.M
	aF = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ac = Fn15801(m, aF)
	a = m.M
	if E != ac {
		ae = ac
		goto F
	}
	ad = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG != 0 {
		s = s + ad
		D = D + ad
		goto E
	}
	ae = E
F:
	if E-ae != 0 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+968))
	af = aI + q
	aJ = *(*int32)(unsafe.Add(a, uint32(af+36)))
	if aJ != 0 {
		l = af
		goto b
	}
	goto c
z:
	k = d
I:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	if N != 0 {
		goto J
	}
K:
	p = c + -48
	z = ar
L:
	av = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = Fn15801(m, av)
	a = m.M
	aw = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	R = Fn15801(m, aw)
	a = m.M
	if A != R {
		T = R
		goto M
	}
	S = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax != 0 {
		p = p + S
		z = z + S
		goto L
	}
	T = A
M:
	if A-T == 0 {
		goto f
	}
	U = k + 60
	if U != 1860 {
		k = U
		goto I
	}
	b = e
	goto a
J:
	o = c + -48
	x = N
N:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = Fn15801(m, as)
	a = m.M
	at = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	O = Fn15801(m, at)
	a = m.M
	if y != O {
		Q = O
		goto O
	}
	P = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au != 0 {
		o = o + P
		x = x + P
		goto N
	}
	Q = y
O:
	if y-Q == 0 {
		goto f
	}
	goto K
A:
	b = e
	goto a
P:
	b = e
	goto a
G:
	ag = W + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)+960))
	if uint32(ag) < uint32(aK) {
		V = ah
		q = q + 60
		W = ag
		goto B
	}
	goto P
C:
	r = c + -48
	B = Y
Q:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = Fn15801(m, aB)
	a = m.M
	aC = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	Z = Fn15801(m, aC)
	a = m.M
	if C != Z {
		ab = Z
		goto R
	}
	aa = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD != 0 {
		r = r + aa
		B = B + aa
		goto Q
	}
	ab = C
R:
	if C-ab == 0 {
		goto H
	}
	goto D
d:
	return 0
l:
	b = e
	goto a
m:
	b = e
	goto a
S:
	l = f + 23322188
	goto b
p:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	if aP == t {
		goto y
	}
	goto q
r:
	b = e
	goto a
s:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	if aR == t {
		goto S
	}
	goto t
w:
	b = e
	goto a
T:
	b = e
	goto a
e:
	al = ak - 1
	if al != 0 {
		h = h + 60
		ak = al
		goto x
	}
	goto T
v:
	ao = an - 1
	if ao != 0 {
		G = G + 2
		an = ao
		goto u
	}
	b = v
	goto a
}
func Fn14666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, am, B, x, an, ao, K, L, z, v, A, ap, N, H, O, I int32
	var y, i, f, aq, P, Q, R, c, ar, d, as, at, S, au, T, av int32
	var b, g, aw, U, h, ax, u, ay, az, aA, V, w, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, C, aK, aL, W, aM, D, E, F, G, X, Y int32
	var Z, aa, ab, ac, j, k, l, n, o, p, q, r, s, t, aN, aO int32
	var ad, aP, aQ, ae, J, af, ag, ah, ai, aj, ak, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, al int32
	e = 0
	am = m.G0
	B = am - 16
	m.G0 = B
	if l1 <= e {
		goto d
	}
	x = e
g:
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	if l1 != an {
		goto h
	}
	L = x + 23350512
i:
	z = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = 524291
	A = Fn14312(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	N = 0
	H = 2907
	O = z + 16
	I = *(*int32)(unsafe.Add(a, uint32(z)+4))
	y = O + I
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f = Fn14349(m, y, i, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	P = N
	Q = H
l:
	R = 0
	X = P
	Y = Q
	Z = v
	aa = R
	ab = e
	ac = R
m:
	j = X
	k = 0
	l = Y
	n = Z
	o = e
	p = aa
	q = ab
	r = e
	s = ac
	t = e
b:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8984415, l, 8995486)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 16, n, ad, ad)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14786(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ae = j
	J = 0
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	ak = t
n:
	Fn14787(m, ai)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14316(m, A)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14339(m, ag)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14339(m, ae)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14339(m, ah)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14339(m, aj)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14339(m, af)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14339(m, ak)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if J != 0 {
		al = J
		goto o
	}
d:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8984415, 3027, 8420258)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn16069(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	Fn14961(m, 16, 129, 8560351, B)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = 0
o:
	m.G0 = B + 16
	return al
p:
	L = x + 23350528
	goto i
h:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	if ao == l1 {
		goto p
	}
	K = x + 32
	if K != 1312 {
		x = K
		goto g
	}
	goto d
k:
	c = Fn14349(m, i+y, i, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	d = Fn14349(m, y+i<<1, i, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if at == 406 {
		goto s
	}
	T = Fn14723(m, f, c, d, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if T != 0 {
		b = T
		goto e
	}
	D = c
	E = 2927
	F = 524304
	G = d
c:
	X = D
	Y = E
	Z = F
	aa = f
	ab = G
	ac = 0
	goto m
a:
	return 0
j:
	P = 0
	Q = 2876
	goto l
q:
	D = 0
	E = H
	F = v
	G = e
	goto c
r:
	D = c
	E = H
	F = v
	G = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.B2i32(l1 != 0)
	g = Fn14790(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	U = 2942
	h = Fn14349(m, y+i*3, i, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if h == 0 {
		goto u
	}
	u = Fn14349(m, y+i<<2, i, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if u == 0 {
		goto v
	}
	az = Fn14805(m, b, g, h, u, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto w
	}
	V = 2951
	w = Fn14349(m, y+i*5, i, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aD = Fn14348(m, h, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		j = c
		k = b
		l = V
		n = v
		o = h
		p = f
		q = d
		r = g
		s = w
		t = u
		goto b
	}
	aF = Fn14793(m, b, g, w, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto y
	}
	if I == 0 {
		goto f
	}
	aH = Fn14798(m, b, O, I)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto f
	}
	j = c
	k = b
	l = 2960
	n = 524304
	o = h
	p = f
	q = d
	r = g
	s = w
	t = u
	goto b
s:
	S = Fn14722(m, f, c, d, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if S != 0 {
		b = S
		goto e
	}
	D = c
	E = 2918
	F = 524304
	G = d
	goto c
t:
	j = c
	k = b
	l = 2936
	n = 524304
	o = e
	p = f
	q = d
	r = 0
	s = e
	t = e
	goto b
u:
	j = c
	k = b
	l = U
	n = v
	o = 0
	p = f
	q = d
	r = g
	s = e
	t = e
	goto b
v:
	j = c
	k = b
	l = U
	n = v
	o = h
	p = f
	q = d
	r = g
	s = e
	t = 0
	goto b
w:
	j = c
	k = b
	l = 2946
	n = 524304
	o = h
	p = f
	q = d
	r = g
	s = e
	t = u
	goto b
x:
	j = c
	k = b
	l = V
	n = v
	o = h
	p = f
	q = d
	r = g
	s = 0
	t = u
	goto b
y:
	j = c
	k = b
	l = 2955
	n = 524304
	o = h
	p = f
	q = d
	r = g
	s = w
	t = u
	goto b
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aJ == 1 {
		goto z
	}
A:
	ae = c
	J = b
	af = h
	ag = f
	ah = d
	ai = g
	aj = w
	ak = u
	goto n
z:
	C = Fn16067(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if C == 0 {
		goto B
	}
	if C == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	W = aL
D:
	if W == 0 {
		goto E
	}
F:
	Fn14046(m, C)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto A
B:
	j = c
	k = b
	l = 2982
	n = 524296
	o = h
	p = f
	q = d
	r = g
	s = w
	t = u
	goto b
C:
	W = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto F
}
func Fn15030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, j, E, e, F, G, H, I, J, c, K, k, l int32
	var L, N, O, P, Q, R, S, T, U, n, V, W, o, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, p, q, r, ag, ah, b, d, ai, aj, ak int32
	var al, s, t, am, an, ao, ap, aq, g, u, ar, as, v, at, au, av int32
	var h, aw, ax, w, x, y, ay, az, aA, z, aB, aC, aD, aE, aF, aG int32
	var i, f, aH int32
	var aI, aJ, aK, aL, aM, aN int64
	_ = ai
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if R != 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8975110, 491, 8418955)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 190, n, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 0
d:
	aH = m.G0
	m.G0 = aH + 32
	return f
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8975110, 477, 8418955)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 786690, j, j)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = 0
		goto d
	}
a:
	return 0
e:
	f = i
	goto d
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax & -1025
	w = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		i = w
		goto e
	}
	y = Fn15649(m, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	if y != 0 {
		i = w
		goto e
	}
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8975110, 533, 8418955)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 6, 190, z, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC&1024 == 0 {
		goto o
	}
p:
	Fn15011(m, l0, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15844(m, l0, 24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = 0
	goto d
l:
	if l0 != 0 {
		goto q
	}
r:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k - l
	if l < k {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15841(m, L, 8975110, 1011)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn15975(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, c, 8975110, 1014)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F&1024 == 0 {
		goto s
	}
t:
	Fn15011(m, l0, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15844(m, l0, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15645(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != e {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if o == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[o].(func(*base.Module, int32, int32))(m, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15645(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if S != 0 {
		goto u
	}
	goto n
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad&1024 == 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto x
	}
y:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = base.B2i32(b == d)
	if b == d {
		goto g
	}
	if d == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak + 1
g:
	if b == 0 {
		goto c
	}
	if b == d {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s - t
	if t < s {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, am, 8975110, 1011)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15975(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15841(m, b, 8975110, 1014)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == g {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	v = m.T0[as].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	if v != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8975110, 520, 8418955)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 190, h, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = h
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15645(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto w
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if r == 0 {
		goto i
	}
	m.T0[r].(func(*base.Module, int32))(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah | 2
	goto y
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15645(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto p
}
func Fn15143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, d, v, w, x, e, y, z, A, f, b, B, g, C, h, i int32
	var D, E, F, G, H, I, J, j, K, k, l, L, N, O, P, Q int32
	var R, S, c, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, n, ap, aq, o, ar, as, p int32
	var q, at, au, av, aw, ax, ay, az, aA, aB, r, aC, aD, aE, s, t int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d = u
g:
	v = Fn15787(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn15795(m, v, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	f = A
i:
	b = Fn15839(m, 64, 8982381, 43)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = Fn15767(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn16247(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto k
	}
	c = z
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T {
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
	case 5:
		goto r
	case 6:
		goto s
	default:
	case 10:
		goto t
	case 11:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	}
b:
	c = c + 8
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	return b
c:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	aN = aM | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(aN)
	return 0
f:
	d = 0
	goto g
a:
	return 0
h:
	f = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h - i
	if i < h {
		goto c
	}
	Fn15841(m, 0, 8982381, 71)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15841(m, b, 8982381, 75)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k - l
	if l < k {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, L, 8982381, 71)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15841(m, b, 8982381, 75)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(ao == n) != base.B2i32(ap == n) {
		goto x
	}
y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as != 0 {
		goto z
	}
A:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p - q
	if p <= q {
		goto B
	}
e:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8982381, 287, 8695515)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 59, 786696, r, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto b
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	goto b
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	goto b
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	goto b
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	goto b
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	goto b
z:
	if l1 == 0 {
		goto d
	}
	aD = Fn15978(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s - t
	if t < s {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, aF, 8982381, 71)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15841(m, b, 8982381, 75)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(aq == o)^base.B2i32(ar == o) != 0 {
		goto A
	}
	goto y
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, at, 8982381, 71)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15841(m, b, 8982381, 75)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var l, at, bI, bJ, bK, bL, au, bM, q, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, av, b0, b1, b2, b3, aw, b4, c, b5, d int32
	var b6, ax, b7, b, n, B, C, D, b8, ay, b9, E, r, az, aA, aB int32
	var F, aC, aD, G, H, aE, aF, I, J, aG, K, L, aH, N, O, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, ca, P, aQ, aR, Q, aS, R, S, aT int32
	var T, U, aU, V, W, aV, aW, g, cb, cc, h, cd, ce, cf, cg, X int32
	var aX, ch, ci, cj, ck, cl, cm, Y, cn, f, co, s, Z, cp, t, aY int32
	var aa, aZ, a0, u, ab, a1, cq, v, a2, cr, w, ac, a3, a4, a5, cs int32
	var x, o, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ad int32
	var a6, cG, cH, cI, ae, af, cJ, a7, cK, i, e, a8, cL, a9, cM, ba int32
	var cN, bb, cO, bc, cP, bd, be, p, j, bf, cQ, bg, bh, cR, bi, ag int32
	var cS, bj, bk, bl, cT, bm, ah, bn, bo, ai, cU, bp, bq, br, cV, bs int32
	var bt, bu, cW, bv, cX, cY, cZ, c0, c1, c2, c3, bw, k, c4, c5, aj int32
	var c6, c7, c8, c9, da, db, dc, dd, bx, by, de, bz, ak, df, y, bA int32
	var z, al, am, bB, bC, dg, dh, an, ao, ap, bD, di, dj, aq, dk, dl int32
	var bE, bF, ar, A, dm, dn, bG, do, dp, dq, as, bH, dr, ds, dt int32
	l = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == l {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bI == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ != 0 {
		goto p
	}
g:
	Fn14959(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14960(m, 8980864, 230, 8623921)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 10, 101, au, au)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bN == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if bP == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if bT != 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if bV != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if base.B2i32(bX != 0) == 0 {
		goto q
	}
c:
	Fn14959(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn14960(m, 8980864, 241, 8623921)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 10, 112, av, av)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		return 0
	}
a:
	return 0
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b1 == 0 {
		goto r
	}
	c = Fn14340(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = Fn14340(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if c == 0 {
		A = l
		goto e
	}
	if d == 0 {
		A = l
		goto e
	}
	if l1 == 0 {
		goto s
	}
	b = l1
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = C - 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b8&4 != 0 {
		goto u
	}
	if C == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(ca+D<<2)))
	aQ = 0
	aR = 16
	Q = int32(uint32(P) >> (uint(aR) % 32))
	if Q != 0 {
		goto w
	}
	aS = aQ
x:
	if Q != 0 {
		goto y
	}
	R = P
z:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto A
	}
	aT = 0
B:
	if S != 0 {
		goto C
	}
	T = R
D:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto E
	}
	aU = 0
F:
	if U != 0 {
		goto G
	}
	V = T
H:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto I
	}
	aV = 0
J:
	if W != 0 {
		goto K
	}
	aW = V
L:
	g = D<<5 | base.B2i32(P != aQ) | aS | aT | aU | aV + base.B2i32(1 < uint32(aW))
h:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if g < 128 {
		goto b
	}
	h = cc + 2
	cd = Fn14345(m, c, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto b
	}
	cf = Fn14345(m, d, h)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto b
	}
M:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l4 != 0 {
		goto N
	}
	cl = Fn14682(m, c, X, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
i:
	Y = 0
	cn = m.G0
	f = cn - 16
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co != 0 {
		o = Y
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		o = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cp == Y {
		goto O
	}
	t = 0
P:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t ^ -1
	aY = 1
	aa = t & aY
	if s < 2 {
		o = aa
		goto d
	}
	if s != 2 {
		goto Q
	}
	a4 = aa
	a5 = aY
R:
	cs = *(*int32)(unsafe.Add(a, uint32(Z+a5<<2)))
	if cs != 0 {
		goto S
	}
	x = -1
T:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x ^ -1
	o = x & a4
d:
	if o != 0 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct | 4
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu | 4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cv&1 != 0 {
		goto U
	}
V:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = Fn14380(m, d, c, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cE = Fn14380(m, c, d, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto b
	}
	ad = 0
	if g < ad {
		ae = ad
		goto j
	}
	a6 = int32(uint32(g) >> 5)
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cG <= a6 {
		ae = ad
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+a6<<2)))
	ae = int32(uint32(cI)>>(uint(g)%32)) & 1
j:
	af = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = m.G0
	i = cK - 16
	if ae != 0 {
		goto W
	}
	e = af
X:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	a8 = e & (a7 ^ cJ)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7 ^ a8
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cL ^ a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ba = e & (a9 ^ cM)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 ^ ba
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bc = e & (bb ^ cO) & 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb ^ bc
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cP ^ bc
	if h <= 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 1 {
		goto Y
	}
	bn = af
Z:
	bo = bn << 2
	ai = bd + bo
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	bp = bo + be
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	br = e & (bq ^ cU)
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq ^ br
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV ^ br
k:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	if bv != 0 {
		goto aa
	}
	cZ = Fn14331(m, q, bu, c, bt, b, bs)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto b
	}
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c2 = Fn14329(m, 0, q, q, c1, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn14340(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if k == 0 {
		ar = 0
		goto ac
	}
	Fn14317(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aj = Fn14319(m, b)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if aj == 0 {
		goto f
	}
	c7 = Fn14348(m, k, 2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		goto f
	}
	c9 = Fn14383(m, aj, bw, k)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto f
	}
	db = Fn14331(m, k, c, aj, bw, b, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		bx = k
		goto ad
	}
f:
	Fn14339(m, k)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bx = 0
ad:
	if b != 0 {
		goto ae
	}
l:
	ar = bx
ac:
	if ar != 0 {
		goto af
	}
b:
	A = b
e:
	Fn14959(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn14960(m, 8980864, 347, 8623921)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bG = 0
	Fn14961(m, 10, 524291, bG, bG)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	as = A
	bH = l
ag:
	if l1 != as {
		goto ah
	}
m:
	Fn14337(m, c)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn14337(m, d)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	return bH
r:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8980864, 245, 8623921)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aw = 0
	Fn14961(m, 10, 111, aw, aw)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	return 0
af:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn14337(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	as = b
	bH = 1
	goto ag
s:
	ax = Fn14312(m, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ax == 0 {
		A = l
		goto e
	}
	b = ax
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < ay {
		goto ai
	}
	aO = B
aj:
	if C != 0 {
		goto ak
	}
	aP = 0
al:
	g = aP
	goto h
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	E = b9
	r = D
	az = B
	aA = ay
	aB = B
am:
	if r != 0 {
		goto an
	}
	F = -1
ao:
	aC = 0
	aD = 16
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = int32(uint32(G) >> (uint(aD) % 32))
	if H != 0 {
		goto ap
	}
	aE = aC
aq:
	aF = 0
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto at
	}
	aG = aF
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto ax
	}
	aH = 0
ay:
	if L != 0 {
		goto az
	}
	N = K
aA:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto aB
	}
	aI = 0
aC:
	if O != 0 {
		goto aD
	}
	aJ = N
aE:
	if r != 0 {
		goto aF
	}
	aK = aE | base.B2i32(G != aF) | aG | aH | aI + base.B2i32(1 < uint32(aJ))
aG:
	aL = (F^-1)&32 + az + aK
	aM = 1
	aN = aA - aM
	if aN != 0 {
		E = E + 4
		r = r - aM
		az = aL
		aA = aN
		aB = F
		goto am
	}
	aO = aL
	goto aj
an:
	F = aB
	goto ao
ap:
	aE = aD
	goto aq
ar:
	I = H
	goto as
at:
	aG = 8
	goto au
av:
	K = J
	goto aw
ax:
	aH = 4
	goto ay
az:
	N = L
	goto aA
aB:
	aI = 2
	goto aC
aD:
	aJ = O
	goto aE
aF:
	aK = aC
	goto aG
ak:
	aP = aO
	goto al
v:
	g = 0
	goto h
w:
	aS = aR
	goto x
y:
	R = Q
	goto z
A:
	aT = 8
	goto B
C:
	T = S
	goto D
E:
	aU = 4
	goto F
G:
	V = U
	goto H
I:
	aV = 2
	goto J
K:
	aW = W
	goto L
N:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(l6 != 1) == 0 {
		goto aH
	}
	cj = Fn14683(m, c, X, aX, l4, l5, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto i
	}
	goto b
aH:
	ch = Fn15803(m, c, X, aX, l4, l5, l7, l8, l9)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto i
	}
	goto b
O:
	t = -1
	goto P
Q:
	aZ = 1
	a0 = s - aZ
	u = Z + 8
	ab = 0
	a1 = aa
aI:
	cq = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if cq != 0 {
		goto aJ
	}
	v = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	a2 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v ^ a2
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if cr != 0 {
		goto aL
	}
	w = a2
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w ^ -1
	ac = w & (a1 & v)
	a3 = ab + 2
	if a0&-2 != a3 {
		u = u + 8
		ab = a3
		a1 = ac
		goto aI
	}
	if a0&aZ == 0 {
		o = ac
		goto d
	}
	a4 = ac
	a5 = ab + 3
	goto R
aJ:
	v = 0
	goto aK
aL:
	w = 0
	goto aM
S:
	x = 0
	goto T
U:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = Fn14408(m, l0+76, cw, cx, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto b
	}
	goto V
W:
	e = -1
	goto X
Y:
	p = be
	j = bd
	bf = af
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bh = e & (bg ^ cQ)
	*(*int32)(unsafe.Add(a, uint32(p))) = bg ^ bh
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cR ^ bh
	bi = 4
	ag = j + bi
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = p + bi
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bl = e & (bk ^ cS)
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk ^ bl
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT ^ bl
	bm = 8
	ah = bf + 2
	if h&2147483646 != ah {
		p = p + bm
		j = j + bm
		bf = ah
		goto aN
	}
	if h&1 == 0 {
		goto k
	}
	bn = ah
	goto Z
aa:
	cX = m.T0[bv].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, q, bu, c, bt, b, bs)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto ab
	}
	goto b
ae:
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if by != 0 {
		goto aO
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = de - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(df+bz<<2)))
	if uint32(ak) <= uint32(y) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ak - y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA - z
	al = 1
	am = (bA - al) & 15
	if z&al == 0 {
		an = z
		ao = am
		goto o
	}
	bB = 1
	bC = z - bB
	if am != 0 {
		an = bC
		ao = am - bB
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	an = bC
	ao = 15
o:
	if ak == y+al {
		goto n
	}
	ap = ao
	bD = an
aP:
	if ap == 0 {
		goto aQ
	}
	aq = ap - 1
aR:
	if aq != 0 {
		goto aS
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	bE = 15
aT:
	bF = bD - 2
	if bF != 0 {
		ap = bE
		bD = bF
		goto aP
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	goto l
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by - 1
	goto l
aQ:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	aq = 15
	goto aR
aS:
	bE = aq - 1
	goto aT
ah:
	Fn14316(m, as)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn16292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var an, b, e, ao, D, E, ap, v, aq, ar, as, w, at, f, au, av int32
	var aw, ax, x, ay, F, az, G, aA, H, aB, aC, aD, aE, aF, c, I int32
	var y, J, aG, K, L, N, l, O, r, P, aH, Q, g, aI, R, z int32
	var S, aJ, T, U, V, n, A, W, aK, X, aL, h, s, o, Y, aM int32
	var Z, aN, j, aa, B, ab, aO, ac, ad, ae, p, af, aP, aQ, k, ag int32
	var C, ah, aR, ai, aj, ak, t, aS, d, u, aT, i, aU, aV, aW, aX int32
	var aY, aZ, al, a0, a1, q int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, am, be, bf int64
	an = m.G0
	b = an - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l2
	e = Fn15762(m, l0, 5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if e == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if D != 0 {
		goto i
	}
	E = 9098093
j:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = Fn16270(m, l0, E, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	f = Fn16274(m, v, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn16273(m, v)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if az != 0 {
		goto m
	}
	c = 0
n:
	if c == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		goto c
	}
	y = c
	J = I
o:
	aG = Fn27948(m, 8607473, J)
	a = m.M
	if aG == 0 {
		goto p
	}
	K = y + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		y = K
		J = L
		goto o
	}
c:
	N = 0
q:
	if N != 0 {
		goto r
	}
	g = b + 32
s:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aI == 0 {
		h = g
		goto d
	}
	if c == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		goto e
	}
	z = c
	S = R
t:
	aJ = Fn27948(m, 8445505, S)
	a = m.M
	if aJ == 0 {
		goto u
	}
	T = z + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		z = T
		S = U
		goto t
	}
e:
	V = 0
v:
	if V == 0 {
		h = g
		goto d
	}
	n = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	W = 0
	if A == W {
		X = W
		goto w
	}
	aK = Fn27955(m, A)
	a = m.M
	X = aK
w:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = 8445505
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aL
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = a3
	h = g + 20
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if s != 0 {
		goto x
	}
	j = h
y:
	if c == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		goto f
	}
	B = c
	ab = aa
z:
	aO = Fn27948(m, 8972298, ab)
	a = m.M
	if aO == 0 {
		goto A
	}
	ac = B + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		B = ac
		ab = ad
		goto z
	}
f:
	ae = 0
B:
	if ae != 0 {
		goto C
	}
	k = j
D:
	if c == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto g
	}
	C = c
	ah = ag
E:
	aR = Fn27948(m, 8651430, ah)
	a = m.M
	if aR == 0 {
		goto F
	}
	ai = C + 20
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		C = ai
		ah = aj
		goto E
	}
g:
	ak = 0
G:
	if ak != 0 {
		goto H
	}
	d = k
I:
	u = b + 8
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 236
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(u))) = 8501161
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	i = b + 8
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 224
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = 8715149
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aU
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	am = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aV
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bf
	aW = Fn16276(m, f, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto J
	}
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8987293, 675, 8766351)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 36, 108, al, al)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn16275(m, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = 0
b:
	m.G0 = b + 240
	return q
a:
	return 0
h:
	q = 0
	goto b
i:
	E = D
	goto j
k:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8987293, 642, 8766351)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 36, 144, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = w
	goto b
l:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8987293, 648, 8766351)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 36, 143, x, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = x
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+108))
	H = aA
L:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aB, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
	goto n
K:
	H = 0
	goto L
p:
	N = y
	goto q
r:
	l = b + 32
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if O != 0 {
		goto M
	}
	r = 9052561
N:
	P = 0
	if r == P {
		Q = P
		goto O
	}
	aH = Fn27955(m, r)
	a = m.M
	Q = aH
O:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 8607473
	g = b + 52
	goto s
M:
	r = O
	goto N
u:
	V = z
	goto v
x:
	o = b + 8
	Y = 0
	if s == Y {
		Z = Y
		goto P
	}
	aM = Fn27955(m, s)
	a = m.M
	Z = aM
P:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 8549431
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aN
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = a5
	j = h + 20
	goto y
A:
	ae = B
	goto B
C:
	p = b + 8
	af = 9128487
	aP = Fn27955(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = 8972298
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aQ
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = a7
	k = j + 20
	goto D
F:
	ak = C
	goto G
H:
	t = b + 8
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = 8651430
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = a9
	d = k + 20
	goto I
J:
	q = f
	goto b
}
func Fn16719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, R, e, o, S, z, d, T, A, U, V, W, X, Y, Z, aa int32
	var f, B, p, ab, ac, ad, C, q, b, ae, af, r, ag, c, ah, D int32
	var ai, aj, ak, E, al, am, an, F, ao, G, ap, aq, i, ar, as, at int32
	var j, s, t, au, av, aw, ax, ay, az, aA, H, g, aB, aC, aD, aE int32
	var aF, aG, k, aH, aI, aJ, h, u, v, aK, aL, aM, aN, aO, aP, I int32
	var aQ, J, K, aR, aS, L, N, O, P, w, x, l, aT, aU, Q, aV int32
	var aW, aX, aY, aZ, n int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ac, ai, al, ap, au, aw, ay, aB, aD, aF, aK, aM, aO
	y = 0
	R = m.G0
	e = R - 48
	m.G0 = e
	if l1 != 0 {
		goto k
	}
	o = y
l:
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	d = Fn16686(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, 0, e+44, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
o:
	if f == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if K == 0 {
		goto e
	}
	aR = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, f, l0, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = 0
	N = base.B2i32(aR != 0)
s:
	w = y
	x = L
	l = N
f:
	Fn16460(m, w, 9587)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15841(m, x, 8979084, 130)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.T0[aY].(func(*base.Module, int32))(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = l
c:
	m.G0 = e + 48
	return n
k:
	o = l1 + 8
	goto l
a:
	return 0
m:
	n = 0
	goto c
n:
	U = m.T0[A].(func(*base.Module) int32)(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn14112(m, 0, e+44, z, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
	goto o
p:
	n = 0
	goto c
g:
	P = 0
	w = P
	x = O
	l = P
	goto f
e:
	O = 0
	goto g
q:
	p = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l2
	ac = Fn14268(m, l0, 8558260, e+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	L = p
	N = 1
	goto s
r:
	q = 0
	b = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, d, f, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if b == 0 {
		O = q
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = af & 4
	ag = m.G0
	c = ag - 80
	m.G0 = c
	if b == 0 {
		goto b
	}
	if r != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	ai = Fn14268(m, l0, 8558177, c - -64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	E = ak
x:
	if E == 0 {
		goto y
	}
z:
	if b == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	F = an
B:
	if F <= 0 {
		goto b
	}
	if r == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	ap = Fn14268(m, l0, 8558177, c+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
C:
	i = 0
	if b == i {
		j = i
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar <= i {
		j = i
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as+0)))
	j = at
h:
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if t != 0 {
		goto E
	}
	ay = Fn14245(m, l0, s)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	if b == 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aA
G:
	if H < 2 {
		goto b
	}
	g = 1
H:
	if r != 0 {
		goto I
	}
	aF = Fn14268(m, l0, 9298037, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
J:
	k = 0
	if b == k {
		h = k
		goto d
	}
	if g < 0 {
		h = k
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if aH <= g {
		h = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+g<<2)))
	h = aJ
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == 0 {
		goto K
	}
	if u == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	aO = Fn14268(m, l0, 8560941, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
j:
	I = g + 1
	if b == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aQ
N:
	if I < J {
		g = I
		goto H
	}
b:
	m.G0 = c + 80
	w = b
	x = q
	l = 1
	goto f
O:
	if b == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ao
Q:
	if G <= 0 {
		goto b
	}
	goto D
u:
	if b == 0 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	D = ah
S:
	if D != 0 {
		goto O
	}
	goto v
R:
	D = -1
	goto S
w:
	E = -1
	goto x
y:
	al = Fn14245(m, l0, 9335874)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
A:
	F = -1
	goto B
P:
	G = -1
	goto Q
E:
	if s != 0 {
		goto T
	}
	aw = Fn14245(m, l0, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	au = Fn14268(m, l0, 8560941, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
F:
	H = -1
	goto G
I:
	aB = Fn14268(m, l0, 9355080, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	aD = Fn14268(m, l0, 8558177, c+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto J
K:
	aK = Fn14245(m, l0, u)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto j
L:
	aM = Fn14245(m, l0, v)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto j
M:
	J = -1
	goto N
t:
	aV = m.T0[Q].(func(*base.Module) int32)(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14126(m, f, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	n = l
	goto c
}
func Fn17233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, P, d, D, E, e, j, f, n, k, l, o, p, Q, R, S int32
	var F, G, T, t, u, U, V, W, q, c, r, s, h, i, H, I int32
	var X, Y, Z, v, aa, J, K, ab, ac, w, ad, ae, af, ag, x, ah int32
	var y, ai, aj, ak, z, al, am, an, ao, ap, A, aq, B, ar, L, as int32
	var at, au, av, N, O, aw, ax, C, ay, b int32
	g = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	if l0 == g {
		b = g
		goto b
	}
	D = 1
	if l1 == 0 {
		b = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		b = D
		goto b
	}
	e = l1
	j = 0
	f = E
	n = g
	k = g
	l = g
	o = g
	p = g
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch Q - 105 {
	case 0:
		goto j
	default:
		q = j
		c = n
		r = k
		s = l
		h = o
		i = p
	case 2:
		goto k
	case 11:
		goto l
	}
c:
	H = e + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		e = H
		j = q
		f = I
		n = c
		k = r
		l = s
		o = h
		p = i
		goto i
	}
	if c == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 5 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ae&2 != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if y != ai {
		goto p
	}
	if y == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+796, J, y)
d:
	if h == 0 {
		goto g
	}
	am = Fn15912(m, h, d+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(B-16) < 4294967281 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ar == B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
g:
	L = 1
	if i == 0 {
		b = L
		goto b
	}
	as = Fn15912(m, i, d+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if au == av {
		b = L
		goto b
	}
	N = 412
	O = 105
t:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8987504, N, 8529847)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, O, C, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = C
b:
	m.G0 = d + 16
	return b
e:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8967181, u, 8612231)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = 0
	goto b
u:
	if l == 0 {
		q = j
		c = e
		r = k
		s = e
		h = o
		i = p
		goto c
	}
	u = 68
	goto e
f:
	q = j
	c = n
	r = k
	s = l
	h = o
	i = p
	goto c
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if F != 97 {
		goto v
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if G != 103 {
		goto w
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	t = 0 - T
h:
	if t == 0 {
		goto u
	}
	goto f
k:
	S = Fn27948(m, 8685434, f+1)
	a = m.M
	if S != 0 {
		goto f
	}
	if k == 0 {
		q = j
		c = n
		r = e
		s = l
		h = o
		i = e
		goto c
	}
	u = 57
	goto e
j:
	R = Fn27948(m, 8685448, f+1)
	a = m.M
	if R != 0 {
		goto f
	}
	if j == 0 {
		q = e
		c = n
		r = k
		s = l
		h = e
		i = p
		goto c
	}
	u = 46
	goto e
v:
	t = 97 - F
	goto h
w:
	t = 103 - G
	goto h
a:
	return 0
m:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8987504, 367, 8529847)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 103, v, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = v
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(17 <= uint32(K)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+784)) = K
		goto d
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8987504, 373, 8529847)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 118, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = w
	goto b
o:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8987504, 379, 8529847)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 524550, x, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = x
	goto b
p:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8987504, 383, 8529847)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 118, z, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = z
	goto b
q:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8987504, 392, 8529847)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 103, A, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = A
	goto b
r:
	b = 0
	goto b
s:
	N = 408
	O = 103
	goto t
}
func Fn17652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, j, c, d, C, k, D, e, f, l, g, E, n int32
	var F, o, G, p, H, q, I, r, J, s, K, t, L, u, N, v int32
	var O, w, P, x, Q, y, R, z, S, A, T, h, i, B, U, V int32
	var ab, ac, W, X int32
	Y = m.G0
	b = Y - 16
	m.G0 = b
	Z = Fn15867(m, l1, 96, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		return 0
	}
	if Z != 0 {
		j = -32
		for {
			c = 2
			d = l0 + j
			C = 32
			k = *(*int32)(unsafe.Add(a, uint32(d+C)))
			D = c - k
			e = 8380420
			f = 31
			l = D & (k - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
			g = -1
			E = l ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
			n = *(*int32)(unsafe.Add(a, uint32(d+36)))
			F = c - n
			o = F & (n - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
			G = o ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
			p = *(*int32)(unsafe.Add(a, uint32(d+40)))
			H = c - p
			q = H & (p - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
			I = q ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
			r = *(*int32)(unsafe.Add(a, uint32(d+44)))
			J = c - r
			s = J & (r - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
			K = s ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
			t = *(*int32)(unsafe.Add(a, uint32(d+48)))
			L = c - t
			u = L & (t - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
			N = u ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
			v = *(*int32)(unsafe.Add(a, uint32(d+52)))
			O = c - v
			w = O & (v - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
			P = w ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
			x = *(*int32)(unsafe.Add(a, uint32(d+56)))
			Q = c - x
			y = Q & (x - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
			R = y ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
			z = *(*int32)(unsafe.Add(a, uint32(d+60)))
			S = c - z
			A = S & (z - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
			T = A ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
			h = *(*int32)(unsafe.Add(a, uint32(b)+8))
			i = 8380419
			B = 3
			U = D&E | l&(i-k) | (F&G|o&(i-n))<<(uint(B)%32) | (H&I|q&(i-p))<<6
			V = U | ((J&K|s&(i-r))<<9 | (L&N|u&(1040387-t))<<12 | (O&P|w&(122883-v))<<15)
			ab = int32(uint32(V) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ab)
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + B
			ac = int32(uint32((Q&R|y&(8195-x))<<18|(S&T|A&(B-z))<<21|V) >> 16)
			*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ac)
			W = j + C
			if uint32(W) < 992 {
				j = W
				continue
			}
			break
			break
		}
		X = 1
	} else {
		X = 0
	}
	m.G0 = b + 16
	return X
}
func Fn18778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aN, o, aO, b, aP, S, aQ, aR, aS, aT, aU, c, aV, d, T int32
	var aW, aX, U, aY, aZ, a0, V, W, X, Y, a1, a2, a3, Z, aa, a4 int32
	var p, ab, ac, a5, a6, a7, a8, t, a9, ba, bb, bc, bd, be, bf, bg int32
	var j, bh, ad, bi, bj, bk, q, bl, ae, af, bm, e, bn, ag, ah, bo int32
	var bp, n, u, v, w, bq, ai, br, x, r, aj, ak, al, y, am, an int32
	var z, A, ao, ap, B, C, aq, D, E, ar, F, G, as, at, au, av int32
	var aw, ax, ay, az, bs, H, aA, aB, I, aC, J, K, aD, L, N, aE int32
	var O, P, aF, aG, Q, bt, bu, aH, aI, bv, k, g, bw, bx, by, bz int32
	var bA, bB, bC, bD, aJ, bE, h, i, l, bF, bG, bH, bI, bJ, aK, f int32
	var bK, aL, aM, bL, R int32
	var bM, bN int64
	s = 0
	aN = m.G0
	o = aN - 16
	m.G0 = o
	if l0 == s {
		R = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15254(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if b == 0 {
		R = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S == 2 {
		goto k
	}
	if uint32(S) < 3 {
		goto f
	}
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8976130, 648, 8687457)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	Fn14961(m, 57, 786691, 8956753, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = 0
b:
	Fn15255(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aL = f
	aM = 0
l:
	Fn14377(m, aL)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = aM
e:
	m.G0 = o + 16
	return R
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	c = Fn14376(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
n:
	d = b + 8
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		goto o
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != -1 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Y != 0 {
		goto t
	}
u:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a2&4 != 0 {
		goto v
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba == 1 {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bc & -5
y:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bd&3 != 0 {
		goto z
	}
A:
	aL = c
	aM = b
	goto l
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(uint32(aQ) < 2048)
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13053
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto n
o:
	aW = Fn15699(m, d, T)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		f = c
		goto b
	}
	goto p
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aZ = Fn15694(m, d, U, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		f = c
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if W == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	goto d
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Y
	goto u
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = m.G0
	p = a4 - 16
	m.G0 = p
	ab = b + 8
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 1 {
		goto B
	}
	a7 = Fn15707(m, ac, ab, 0, Z, aa, p+12, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	t = a7
C:
	if 0 < t {
		goto D
	}
E:
	m.G0 = p + 16
	if t <= 0 {
		f = c
		goto b
	}
	goto w
B:
	a5 = Fn15708(m, ac, ab, Z, aa, p+12, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = a5
	goto C
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9 + 1
	goto E
x:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bb | 4
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be == 0 {
		f = c
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 0 {
		f = c
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg == 0 {
		f = c
		goto b
	}
	j = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	if ad != 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = Fn14312(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto G
	}
	e = ae
H:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = b + 8
	ah = 0
	bo = Fn15710(m, bn, ag, ah, ah)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = v - 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bq&4 != 0 {
		goto J
	}
	if v == 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(bs+w<<2)))
	aA = 0
	aB = 16
	I = int32(uint32(H) >> (uint(aB) % 32))
	if I != 0 {
		goto L
	}
	aC = aA
M:
	if I != 0 {
		goto N
	}
	J = H
O:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto P
	}
	aD = 0
Q:
	if K != 0 {
		goto R
	}
	L = J
S:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto T
	}
	aE = 0
U:
	if N != 0 {
		goto V
	}
	O = L
W:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto X
	}
	aF = 0
Y:
	if P != 0 {
		goto Z
	}
	aG = O
aa:
	Q = w<<5 | base.B2i32(H != aA) | aC | aD | aE | aF + base.B2i32(1 < uint32(aG))
h:
	bt = Fn15685(m, q, ag, Q, 80, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH == 0 {
		goto ab
	}
	k = aH
ac:
	g = Fn14340(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if g == 0 {
		h = k
		i = e
		l = j
		goto c
	}
	bM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bN
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bx&-4 | (by&1 | 4) | 2
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = Fn14330(m, k, bz, g, bA, q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14337(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bB == 0 {
		h = k
		i = e
		l = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aJ = 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE + aJ
	h = k
	i = e
	l = aJ
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF != h {
		goto ad
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH != i {
		goto af
	}
j:
	Fn14316(m, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aK = l
ag:
	if aK <= 0 {
		f = c
		goto b
	}
	goto A
F:
	bi = m.T0[ad].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aK = bi
	goto ag
g:
	h = j
	i = 0
	l = j
	goto c
G:
	af = Fn14341(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	e = af
	goto H
I:
	h = 0
	i = e
	l = j
	goto c
i:
	h = 0
	i = e
	l = j
	goto c
J:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < ai {
		goto ah
	}
	ay = u
ai:
	if v != 0 {
		goto aj
	}
	az = 0
ak:
	Q = az
	goto h
ah:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	x = br
	r = w
	aj = u
	ak = ai
	al = u
al:
	if r != 0 {
		goto am
	}
	y = -1
an:
	am = 0
	an = 16
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	A = int32(uint32(z) >> (uint(an) % 32))
	if A != 0 {
		goto ao
	}
	ao = am
ap:
	ap = 0
	if A != 0 {
		goto aq
	}
	B = z
ar:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto as
	}
	aq = ap
at:
	if C != 0 {
		goto au
	}
	D = B
av:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto aw
	}
	ar = 0
ax:
	if E != 0 {
		goto ay
	}
	F = D
az:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto aA
	}
	as = 0
aB:
	if G != 0 {
		goto aC
	}
	at = F
aD:
	if r != 0 {
		goto aE
	}
	au = ao | base.B2i32(z != ap) | aq | ar | as + base.B2i32(1 < uint32(at))
aF:
	av = (y^-1)&32 + aj + au
	aw = 1
	ax = ak - aw
	if ax != 0 {
		x = x + 4
		r = r - aw
		aj = av
		ak = ax
		al = y
		goto al
	}
	ay = av
	goto ai
am:
	y = al
	goto an
ao:
	ao = an
	goto ap
aq:
	B = A
	goto ar
as:
	aq = 8
	goto at
au:
	D = C
	goto av
aw:
	ar = 4
	goto ax
ay:
	F = E
	goto az
aA:
	as = 2
	goto aB
aC:
	at = G
	goto aD
aE:
	au = am
	goto aF
aj:
	az = ay
	goto ak
K:
	Q = 0
	goto h
L:
	aC = aB
	goto M
N:
	J = I
	goto O
P:
	aD = 8
	goto Q
R:
	L = K
	goto S
T:
	aE = 4
	goto U
V:
	O = N
	goto W
X:
	aF = 2
	goto Y
Z:
	aG = P
	goto aa
ab:
	aI = Fn14340(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aI == 0 {
		goto i
	}
	k = aI
	goto ac
ad:
	Fn14339(m, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ae
af:
	Fn14339(m, i)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn20086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, w, ag, x, h, ah, ai, aj, ak, al, y, am, an, z int32
	var A, k, B, C, D, ao, i, E, l, F, G, H, I, n, ap, J int32
	var aq, ar, K, L, N, O, P, Q, R, j, as, at, o, p, q, S int32
	var au, av, T, U, r, V, aw, W, ax, ay, X, Y, s, az, e, t int32
	var aA, Z, u, aa, ab, aB, ac, v, ad, g, ae, aC, aD, aE, aF, aG int32
	var aH, af, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l1
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w == 176 {
		goto k
	}
	x = w
l:
	h = x & 255
	if uint32(h) <= 167 {
		goto m
	}
	switch h - 168 {
	case 0:
		goto c
	default:
	case 2:
		goto n
	case 4:
		goto o
	case 5:
		goto g
	case 9:
		goto h
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y&512 == 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto p
	}
q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y&4096 != 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA != 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if Z <= 0 {
		goto u
	}
	u = t + 8
	aa = Z
v:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if aB&2 != 0 {
		v = ab
		goto i
	}
	ac = aa - 1
	if ac != 0 {
		u = u + 16
		aa = ac
		goto v
	}
	if e != 0 {
		b = e
		goto b
	}
	d = c
a:
	return d
e:
	ae = 0
	if g == ae {
		d = ae
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aC != 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+84)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = Fn20413(m, l0, aE, g, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
	if aG != 0 {
		goto y
	}
	af = 0
z:
	d = af
	goto a
A:
	ad = 20
	g = V + ap*ad - ad
	goto e
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if X != 0 {
		b = X
		goto b
	}
	d = c
	goto a
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ax != 88 {
		goto d
	}
	goto h
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W != 0 {
		b = W
		goto b
	}
	d = c
	goto a
c:
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if y < 0 {
		d = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	z = an + y*12
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+10)))
	if A&512 != 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = aw
	goto e
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	x = ag
	goto l
m:
	if h == 36 {
		goto g
	}
	if h == 78 {
		goto c
	}
	if h != 114 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = Fn20413(m, l0, ah, 0, ai)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		g = aj
		goto e
	}
x:
	return 0
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		goto d
	}
	goto c
B:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	B = Fn27955(m, k)
	a = m.M
	C = B + k
	if A&4 != 0 {
		goto C
	}
	i = C
D:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if E == 0 {
		goto E
	}
	l = i + 2
	F = E
	G = c
F:
	H = (G + F&223) * -1640531535
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if I != 0 {
		l = l + 1
		F = I
		G = H
		goto F
	}
	n = H
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if J != 0 {
		goto H
	}
	L = f + 436
	N = f + 440
I:
	O = 25702500
	P = *(*int32)(unsafe.Add(a, uint32(L)))
	if P == 0 {
		r = O
		goto f
	}
	Q = N
	R = P
J:
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if n != as {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = i + 1
	p = at
K:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q == S {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[122]))))
	if au != av {
		goto j
	}
M:
	T = 1
	o = o + T
	p = p + T
	goto K
C:
	D = 1
	ao = Fn27955(m, C+D)
	a = m.M
	i = ao + k + B + D
	goto D
E:
	n = c
	goto G
H:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+432))
	ar = base.I32_rem_u_s(n, aq)
	K = J + ar<<3
	L = K
	N = K + 4
	goto I
f:
	V = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if V != 0 {
		goto A
	}
	return 0
N:
	r = O
	goto f
j:
	U = R - 1
	if U != 0 {
		Q = j
		R = U
		goto J
	}
	goto N
L:
	if q != 0 {
		goto M
	}
	r = j
	goto f
i:
	if v != 0 {
		b = v
		goto b
	}
	d = c
	goto a
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if az&2 != 0 {
		v = s
		goto i
	}
	goto q
r:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
s:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
t:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
u:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
w:
	return g
y:
	af = g
	goto z
}
func Fn20101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ab, H, ac, h, I, ad, J, ae, K, d, j, L, k, l, n int32
	var N, af, ag, O, i, o, P, ah, ai, aj, f, p, Q, q, r, s int32
	var R, t, u, ak, v, w, x, al, c, S, T, am, y, an, ao, U int32
	var V, z, ap, aq, ar, as, at, au, b, av, W, X, aw, Y, A, e int32
	var B, Z, C, ax, D, ay, E, az, g, aA, F, aB, aC, aD, aa, aE int32
	_, _, _ = an, av, aB
	if l3 < l0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	if G != 0 {
		goto o
	}
p:
	H = 0
	ac = m.G0
	h = ac - 32
	m.G0 = h
	I = 12
	if l2 == H {
		f = I
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ad == 0 {
		f = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if J <= 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = J - 1
	d = K
	j = ae + K<<4
q:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		goto g
	}
	k = L
	l = l2
r:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == N {
		goto s
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[122]))))
	if af != ag {
		goto g
	}
t:
	O = 1
	k = k + O
	l = l + O
	goto r
d:
	return 0
o:
	m.T0[G].(func(*base.Module))(m)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto p
	}
a:
	return 0
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if aD == 0 {
		goto u
	}
v:
	m.G0 = h + 32
	aa = *(*int32)(unsafe.Add(a, _consts[124]))
	if aa == 0 {
		goto d
	}
	m.T0[aa].(func(*base.Module))(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
f:
	aB = Fn19916(m, l1, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+456)) = p
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q <= p {
		goto w
	}
	q = H
	r = p
	s = 0
	R = Q
	t = 4
x:
	if f == 12 {
		goto i
	}
	if s == f {
		goto i
	}
	Y = q
	A = r
	e = 0
	B = R
y:
	Z = s + 1
	if Z < B {
		goto z
	}
A:
	if e != 0 {
		goto j
	}
	if A == 0 {
		goto j
	}
	C = 5
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = C
	Fn19925(m, l1, C)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = C
k:
	if g != 0 {
		F = g
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA == 0 {
		goto h
	}
	F = g
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l2
	Fn19930(m, l1, 1, 8573716, h+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 1
	goto f
g:
	if d != 0 {
		goto l
	}
	i = 0
B:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[125]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if o == P {
		goto C
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[122]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[122]))))
	if ah != ai {
		goto l
	}
D:
	i = i + 1
	goto B
s:
	if n != 0 {
		goto t
	}
	if d < 0 {
		goto e
	}
	f = d
	goto b
l:
	if 0 < d {
		d = d - 1
		j = j - 16
		goto q
	}
	goto e
C:
	if o != 0 {
		goto D
	}
	f = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = -1
	g = D
	goto k
m:
	Fn19925(m, l1, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = E
	goto k
n:
	D = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	if ay == D {
		goto E
	}
	E = D
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto n
i:
	u = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(ak+t)))
	if v == u {
		b = u
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if al != 0 {
		b = 6
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if S == 0 {
		goto F
	}
	V = S
G:
	z = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+168))
	as = *(*int32)(unsafe.Add(a, uint32(c)+224))
	at = Fn20102(m, V, x, z, z, ap, aq, ar, as, q, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = at
c:
	av = base.B2i32(b == 5)
	if b == 5 {
		goto H
	}
	W = r
I:
	if b == 5 {
		goto J
	}
	X = b
K:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = u
	A = W
	e = X
	B = aw
	goto y
F:
	T = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if am != 5 {
		b = T
		goto c
	}
	y = 0
	an = Fn19908(m, x, 8442250, y, y, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if U == 0 {
		b = T
		goto c
	}
	V = U
	goto G
H:
	W = 1
	goto I
J:
	X = 0
	goto K
z:
	if e == 0 {
		q = Y
		r = A
		s = Z
		R = B
		t = t + 16
		goto x
	}
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = e
	if e != 0 {
		E = e
		goto m
	}
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+296)) = 0
	goto v
}
func Fn20113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, r, g, s, t, u, h, v, w, T, U, x, y, z, A int32
	var B, C, D, f, V, W, i, j, k, E, X, Y, F, G, l, n int32
	var Z, H, o, aa, ab, ac, ad, b, ae, d, af, I, J, c, ag, ah int32
	var ai, aj, ak, K, al, L, am, N, O, e, an, P, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, Q, R, aF int32
	var S int64
	_, _ = az, aB
	p = 0
	if l2 == 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		return aF
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q == 0 {
		goto h
	}
	r = q
	g = l2 + 1
	s = p
i:
	t = (s + r&223) * -1640531535
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		r = u
		g = g + 1
		s = t
		goto i
	}
	h = t
j:
	v = l0 + 432
	w = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if w != 0 {
		goto k
	}
	y = l0 + 436
	z = l0 + 440
l:
	A = 25702500
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if B == 0 {
		l = A
		goto c
	}
	C = z
	D = B
m:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h != V {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = W
	j = l2
n:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == E {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[122]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[122]))))
	if X != Y {
		goto d
	}
p:
	F = 1
	i = i + F
	j = j + F
	goto n
h:
	h = p
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = base.I32_rem_u_s(h, T)
	x = w + U<<3
	y = x
	z = x + 4
	goto l
c:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if l3 == 0 {
		goto e
	}
	if n != 0 {
		goto e
	}
	Z = Fn27955(m, l2)
	a = m.M
	H = Z & 1073741823
	o = H + 61
	S = base.I64_extend_i32_u(o)
	if l0 != 0 {
		goto q
	}
	ac = Fn19863(m, S)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = ac
r:
	if b == 0 {
		goto s
	}
	if o != 0 {
		goto t
	}
u:
	ae = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ae)
	d = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	J = H + I
	if J != 0 {
		goto v
	}
w:
	c = Fn20100(m, v, d, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c == 0 {
		Q = b
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 0 {
		goto b
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < ak {
		goto x
	}
y:
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(K)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = al + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if L == K {
		goto b
	}
	Fn19917(m, L, 8397341, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 7
	O = *(*int32)(unsafe.Add(a, uint32(N)+168))
	if O == 0 {
		goto b
	}
	e = O
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	an = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = an + 1
	P = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if P != 0 {
		e = P
		goto z
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ao) <= uint32(c) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ap) <= uint32(c) {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(ar) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	return 0
B:
	l = A
	goto c
d:
	G = D - 1
	if G != 0 {
		C = f
		D = G
		goto m
	}
	goto B
o:
	if k != 0 {
		goto p
	}
	l = f
	goto c
f:
	R = 20
	return Q + l1*R - R
e:
	if n != 0 {
		Q = n
		goto f
	}
	return 0
q:
	aa = Fn19876(m, l0, S)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		b = aa
		goto r
	}
a:
	return 0
s:
	return 0
t:
	base.MemoryFill(m, b, int32(0), o)
	goto u
v:
	base.MemoryCopy(m, d, l2, J)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto y
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if at != 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, _consts[126]))
	if av != 0 {
		goto D
	}
E:
	aD = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[aD].(func(*base.Module, int32))(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return 0
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	return 0
C:
	Fn19856(m, l0, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
D:
	aw = *(*int32)(unsafe.Add(a, _consts[128]))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 25702016
	aA = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aA - ax
	aB = 25702052
	aC = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aC - 1
	goto E
}
func Fn20120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, ac, u, ad, b, e, g, v, w, x, k, ae, h, y, af, z int32
	var l, A, ag, ah, n, f, o, B, C, D, E, i, F, G, H, I int32
	var J, ai, aj, K, ak, al, am, j, an, ao, ap, aq, ar, p, as, at int32
	var au, q, av, aw, L, ax, d, N, O, P, Q, R, S, T, U, ay int32
	var az, r, s, V, aA, aB, t, W, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, c, aM int32
	var X, Y, Z, aa int64
	_, _, _ = at, aG, aI
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < 0 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
i:
	c = 0
b:
	aM = m.G0
	m.G0 = aM + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = *(*int32)(unsafe.Add(a, _consts[126]))
	if ai != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[131]))
	L = m.T0[aw].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if L != 0 {
		d = L
		goto c
	}
	c = 7
	goto b
h:
	u = l1 - 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4001 <= uint32(ad) {
		goto k
	}
	z = l0
	l = u
l:
	A = z + int32(uint32(l)>>3)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	ah = int32(int64(ag) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(ah)
	c = 0
	goto b
m:
	n = e + 1
	f = b + 12
	o = base.I32_rem_u_s(e, int32(125))
	B = *(*int32)(unsafe.Add(a, uint32(f+o<<2)))
	if B != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 124 <= uint32(H) {
		goto e
	}
	I = o
	J = H
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 1
	*(*int32)(unsafe.Add(a, uint32(f+I<<2))) = n
	goto i
k:
	b = l0
	e = u
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto m
	}
	v = base.I32_div_u_s(e, g)
	w = b + v<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		h = x
		goto f
	}
	k = Fn20119(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w+12))) = k
	if k != 0 {
		h = k
		goto f
	}
	c = 7
	goto b
q:
	z = h
	l = y
	goto l
f:
	y = e - g*v
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4000 < uint32(af) {
		b = h
		e = y
		goto p
	}
	goto q
a:
	return 0
n:
	C = o
	D = B
r:
	if D == n {
		goto s
	}
	E = C + 1
	if uint32(E) <= 124 {
		goto t
	}
	i = 0
u:
	F = *(*int32)(unsafe.Add(a, uint32(f+i<<2)))
	if F != 0 {
		C = i
		D = F
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(G) < 62 {
		I = i
		J = G
		goto o
	}
	goto e
s:
	c = 0
	goto b
t:
	i = E
	goto u
c:
	N = 500
	base.MemoryCopy(m, d, f, N)
	O = 0
	base.MemoryFill(m, f, O, N)
	P = 4000
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = 125
	S = base.I32_div_u_s(Q, R)
	T = S + base.B2i32(Q != S*R)
	if uint32(T) <= uint32(P) {
		goto v
	}
	U = T
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	ay = Fn20120(m, b, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = O
	s = ay
x:
	V = *(*int32)(unsafe.Add(a, uint32(r+d)))
	if V != 0 {
		goto y
	}
	t = s
z:
	W = r + 4
	if W != 500 {
		r = W
		s = t
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, _consts[126]))
	if aC != 0 {
		goto A
	}
B:
	aK = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[aK].(func(*base.Module, int32))(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = t
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, _consts[132]))
	K = m.T0[aj].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(al) <= 499 {
		goto C
	}
D:
	X = *(*int64)(unsafe.Add(a, _consts[134]))
	if X <= 0 {
		goto d
	}
	Y = base.I64_extend_i32_s(K)
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if X-Y <= Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
d:
	am = *(*int32)(unsafe.Add(a, _consts[131]))
	j = m.T0[am].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[128]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	p = ap + ar
	*(*int32)(unsafe.Add(a, _consts[129])) = p
	as = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(as) < uint32(p) {
		goto G
	}
H:
	at = 25702052
	au = *(*int32)(unsafe.Add(a, _consts[130]))
	q = au + 1
	*(*int32)(unsafe.Add(a, _consts[130])) = q
	av = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(q) <= uint32(av) {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = q
	d = j
	goto c
C:
	*(*int32)(unsafe.Add(a, _consts[133])) = 500
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[135])) = 1
	aa = *(*int64)(unsafe.Add(a, _consts[138]))
	if aa == 0 {
		goto d
	}
	if Z < aa-Y {
		goto d
	}
	c = 7
	goto b
F:
	c = 7
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[136])) = p
	goto H
v:
	U = P
	goto w
y:
	aA = Fn20120(m, b, V)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = aA | s
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, _consts[128]))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 25702016
	aH = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aH - aE
	aI = 25702052
	aJ = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aJ - 1
	goto B
}
func Fn20137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, K, L, N, O, P, Q, R, S, s, T, U, V, W, d int32
	var h, X, Y, t, u, v, Z, e, aa, ab, i, ac, w, ad, x, y int32
	var ae, z, af, ag, A, ah, B, ai, aj, ak, al, am, an, ao, j, ap int32
	var aq, k, ar, as, at, au, av, l, aw, ax, ay, az, aA, aB, n, C int32
	var b int32
	var aC, D, E, aD, F, o, f, aE, G, p, H, q, r, aF, g, I int64
	var aG, aH, aI int64
	_, _ = N, au
	J = m.G0
	c = J - 160
	m.G0 = c
	switch l1 - 1 {
	case 0:
		goto i
	default:
		b = 12
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 9:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 15:
		goto p
	case 19:
		goto q
	case 39:
		goto r
	case 42:
		goto s
	}
a:
	m.G0 = c + 160
	return b
r:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	b = C
	goto a
q:
	l = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == l {
		n = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, _consts[139]))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, ax, c+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		n = 1
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	n = base.B2i32(aH != aI)
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	b = l
	goto a
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = int64(*(*int32)(unsafe.Add(a, uint32(ao)+8)))
	j = 0
	ap = Fn19861(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		b = j
		goto a
	}
	k = Fn19863(m, aG)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if k == 0 {
		b = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = Fn19887(m, at, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	b = j
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = Fn19881(m, 8580213, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	b = 0
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < 0 {
		goto t
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if A == 0 {
		goto u
	}
	aj = B | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aj)
	b = 0
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < 0 {
		goto v
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if y == 0 {
		goto w
	}
	ag = z | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ag)
	b = 0
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S <= 0 {
		goto x
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, _consts[140]))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, T, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto y
	}
	D = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	E = aC + D - 1
	aD = base.I64_rem_s(E, D)
	F = E - aD
	o = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if F <= o {
		b = s
		goto a
	}
	f = int64(*(*int32)(unsafe.Add(a, uint32(c)+72)))
	aE = base.I64_rem_s(o, f)
	G = o + (aE ^ -1) + f
	p = F - 1
	H = p + f
	if H <= G {
		b = s
		goto a
	}
	q = G
z:
	if q < p {
		goto A
	}
	r = p
B:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
C:
	h = 0
	X = base.B2i32(d < h)
	if d < h {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[141]))
	if Y <= d {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	if t == 0 {
		goto D
	}
	u = t + d*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		e = v
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Z != 1 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 8
	g = -1
d:
	if g < 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, _consts[143]))
	i = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, 9355702, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	if base.B2i32(i < 0)&base.B2i32(w == 27) != 0 {
		goto C
	}
	if i < 0 {
		x = w
		goto g
	}
	if i != 1 {
		goto h
	}
	I = r + f
	if H <= I {
		b = 0
		goto a
	}
	q = I
	goto z
l:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	b = 0
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	b = 0
	goto a
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	b = 0
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, _consts[144]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		b = 0
		goto a
	}
b:
	return 0
x:
	b = 0
	goto a
y:
	b = 1802
	goto a
h:
	b = 778
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	x = ad
	goto g
A:
	r = q
	goto B
c:
	aa = Fn12000(m, e)
	a = m.M
	if aa != 0 {
		goto F
	}
	aF = Fn27710(m, e, r, h)
	a = m.M
	g = aF
	goto d
f:
	if X == 0 {
		e = d
		goto c
	}
	g = -1
	goto d
D:
	e = d
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[72])) = 70
	g = -1
	goto d
v:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(ae)>>2) & 1
	b = 0
	goto a
w:
	af = z & 65531
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(af)
	b = 0
	goto a
t:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(ah)>>4) & 1
	b = 0
	goto a
u:
	ai = B & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ai)
	b = 0
	goto a
}
func Fn20174(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, N, c, O, d, P, r, Q, R, s, S, T, t, u, U, h int32
	var v, i, e, V, j, b, W, w, x, X, Y, Z, aa, ab, ac, y int32
	var ad, ae, z, af, A, ag, ah, ai, B, aj, C, ak, al, am, D, an int32
	var E, ao, F, f, k, G, H, l, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, n, o, I, aB, J, K, aC, aD, aE, aF, p, L int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, g int32
	var aT int64
	_, _, _, _, _, _, _ = Z, at, av, aE, aH, aN, aP
	q = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O == q {
		h = q
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 4 <= uint32(d) {
		goto f
	}
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if P == 0 {
		goto h
	}
	u = 2
i:
	U = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(U)
	h = u
c:
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = V + 120
	b = Fn19863(m, base.I64_extend_i32_u(j))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	g = 7
b:
	m.G0 = c + 16
	return g
j:
	if j != 0 {
		goto k
	}
l:
	y = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ad = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	ae = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(h)
	z = 524294
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	A = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, v, y, z, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if D != 2 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < E {
		goto p
	}
	J = D
q:
	if J&255 == 2 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 0 {
		goto t
	}
u:
	aJ = *(*int32)(unsafe.Add(a, _consts[126]))
	if aJ != 0 {
		goto v
	}
w:
	aR = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[aR].(func(*base.Module, int32))(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = A
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if X == 0 {
		goto y
	}
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ab == 5 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(d)
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ac)
	g = s
	goto b
f:
	if d != 5 {
		h = 2
		goto c
	}
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	s = m.T0[R].(func(*base.Module, int32, int32) int32)(m, r, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T != 0 {
		goto A
	}
	t = 0
B:
	u = t
	goto i
a:
	return 0
A:
	t = 2
	goto B
y:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, w, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
k:
	base.MemoryFill(m, b, int32(0), j)
	goto l
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ah&1 != 0 {
		goto C
	}
D:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+48))
	C = m.T0[aj].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C&1024 != 0 {
		goto E
	}
F:
	if C&4096 == 0 {
		goto e
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(am)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b
	g = 0
	goto b
C:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(ai)
	goto D
E:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(al)
	goto F
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if an == 0 {
		goto s
	}
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = 0
	f = F
	k = ao
	G = F
	H = E
G:
	l = *(*int32)(unsafe.Add(a, uint32(f+k)))
	if l != 0 {
		goto H
	}
	n = k
	o = H
I:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = 0
	I = G + 1
	if I < o {
		f = f + 4
		k = n
		G = I
		H = o
		goto G
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	J = aB
	goto q
H:
	ap = *(*int32)(unsafe.Add(a, _consts[126]))
	if ap != 0 {
		goto J
	}
K:
	ax = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[ax].(func(*base.Module, int32))(m, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = aA
	o = az
	goto I
J:
	aq = *(*int32)(unsafe.Add(a, _consts[128]))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 25702016
	au = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = au - ar
	av = 25702052
	aw = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aw - 1
	goto K
t:
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	aK = *(*int32)(unsafe.Add(a, _consts[128]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25702016
	aO = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aO - aL
	aP = 25702052
	aQ = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aQ - 1
	goto w
}
func Fn20441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, ah, b, k, l, n, ai, z, aj, d, o, A, B, C, ak, D int32
	var e, E, al, am, F, G, H, p, q, r, s, an, I, ao, f, t int32
	var J, K, L, ap, N, g, O, aq, ar, P, Q, as, R, S, u, v int32
	var w, at, T, au, h, x, U, V, W, av, X, i, Y, aw, ax, Z int32
	var aa, ay, ab, ac, y, c, ad, ae, af, az, ag int32
	j = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l1 == j {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = j
j:
	n = l * 3
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[145]))))
	if k != ai {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto e
	}
	if k == 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[146]))))
	d = aj + 23784512
	o = z
	A = k + 1
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 0 {
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[122]))))
	F = 0
	G = am
m:
	if F == G {
		goto b
	}
e:
	H = l + 1
	if H != 7 {
		l = H
		goto j
	}
	y = 0
f:
	c = y | 128
a:
	if c&56 == 32 {
		goto g
	}
	ad = 33
	if c&ad == ad {
		goto g
	}
	if c&128 == 0 {
		ag = c
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		goto o
	}
	ae = 9298504
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l2 != 0 {
		goto q
	}
	af = 9298504
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	Fn19917(m, l0, 9029808, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto s
	}
	ag = 1
n:
	m.G0 = b + 32
	return ag
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))))
	if l2 == 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = 0
t:
	s = r * 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[145]))))
	if q != an {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto c
	}
	if q == 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))))
	f = ao + 23784512
	t = I
	J = q + 1
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 0 {
		goto v
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[122]))))
	P = 0
	Q = ar
w:
	if P != Q {
		goto c
	}
h:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))))
	R = p | as
	S = R & 255
	if l3 == 0 {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = 0
x:
	w = v * 3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[145]))))
	if u != at {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T == 0 {
		goto d
	}
	if u == 0 {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[146]))))
	h = au + 23784512
	x = T
	U = u + 1
y:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 0 {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[122]))))
	Z = 0
	aa = ax
A:
	if Z != aa {
		goto d
	}
i:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))))
	c = ay | R&255
	goto a
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[122]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[122]))))
	if C != D {
		F = C
		G = D
		goto m
	}
	e = 1
	E = A - e
	if uint32(e) < uint32(E) {
		d = d + e
		o = o + e
		A = E
		goto k
	}
	goto b
B:
	y = p
	goto f
c:
	ac = r + 1
	if ac != 7 {
		r = ac
		goto t
	}
	goto B
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[122]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[122]))))
	if L != N {
		P = L
		Q = N
		goto w
	}
	g = 1
	O = J - g
	if uint32(g) < uint32(O) {
		f = f + g
		t = t + g
		J = O
		goto u
	}
	goto h
C:
	y = S
	goto f
d:
	ab = v + 1
	if ab != 7 {
		v = ab
		goto x
	}
	goto C
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[122]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[122]))))
	if W != X {
		Z = W
		aa = X
		goto A
	}
	i = 1
	Y = U - i
	if uint32(i) < uint32(Y) {
		h = h + i
		x = x + i
		U = Y
		goto y
	}
	goto i
o:
	ae = 9298503
	goto p
q:
	af = 9298503
	goto r
s:
	return 0
}
func Fn21104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, s, w, x, aq, ar, d, as, i, y, at, au, av, N, O, z int32
	var c, P, aw, f, A, j, Q, ax, k, R, ay, S, l, T, B, U int32
	var V, W, X, az, aA, n, aB, aC, Y, aD, aE, Z, aF, C, b, aG int32
	var g, D, o, aa, aH, p, ab, aI, ac, q, ad, E, ae, af, ag, ah int32
	var aJ, aK, r, aL, aM, ai, aN, aO, aP, h, F, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, G, e, aj, ak, H, al, I int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, J, am, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, an int32
	var K, L, t, bp, bq, u, ao, br, bs, v, bt, bu int64
	_, _, _, _, _, _ = aU, aW, a8, ba, bj, bl
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ap != 0 {
		goto g
	}
	s = 0
	w = 8
	x = 1
	K = base.I64_extend_i32_s(l3) + base.I64_extend_i32_u(l2)<<37 + 68719476736
	L = 32
k:
	aq = Fn19861(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	d = Fn19865(m, s, L&4294967264|8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	i = d + w
	t = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	y = Fn21093(m, l0, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto l
	}
	N = 0
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O|N == 0 {
		s = d
		w = w + 32
		x = x + 1
		K = K + 2147483648
		L = L + 32
		goto k
	}
	if O != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if C != 0 {
		G = C
		goto c
	}
	if z <= 0 {
		G = C
		goto c
	}
	u = base.I64_extend_i32_u(z)
o:
	ao = u - 1
	b = d + 8 + base.I32_wrap_i64(ao)<<5
p:
	aG = m.G0
	g = aG - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q)+1)))
	E = ad & 255
	if 0 <= ad {
		goto r
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(q)+2)))
	af = ae & 255
	if 0 <= ae {
		goto s
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(q)+3)))
	if 0 <= ag {
		goto t
	}
	ah = 1
	aJ = Fn21085(m, q+ah, g+8)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK & 2147483647
	r = aJ + ah
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	aL = Fn21085(m, r+q, b+24)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = g + 16
	if aP == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if uint64(u) < 2 {
		goto e
	}
	h = b - 32
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		goto u
	}
v:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(h))) = v
	bt = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	a0 = Fn21093(m, l0, bt+(u<<31+bu<<37)+64424509440)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a2 == 0 {
		u = ao
		goto o
	}
	e = d
b:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < aj {
		goto w
	}
x:
	bf = *(*int32)(unsafe.Add(a, _consts[126]))
	if bf != 0 {
		goto y
	}
z:
	bn = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[bn].(func(*base.Module, int32))(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
g:
	an = 0
A:
	return an
c:
	if G == 0 {
		an = d
		goto A
	}
	e = d
	goto b
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = a3
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	if s == 0 {
		goto g
	}
	e = s
	goto b
a:
	return 0
l:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	N = (av ^ -1) & 1
	goto m
n:
	if z <= 0 {
		goto e
	}
	c = d + 8
	P = 0
B:
	aw = m.G0
	f = aw - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	B = T & 255
	if 0 <= T {
		goto D
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	V = U & 255
	if 0 <= U {
		goto E
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if 0 <= W {
		goto F
	}
	X = 1
	az = Fn21085(m, l+X, f+8)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA & 2147483647
	n = az + X
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	aB = Fn21085(m, n+l, c+24)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = aB + aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
j:
	m.G0 = f + 16
	Z = P + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z < aF {
		c = c + 32
		P = Z
		goto B
	}
	goto e
G:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD + k + 1
	aE = Fn21085(m, R, f+8)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bp + bq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE + j + k
	goto j
C:
	Q = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if j < Q {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto j
H:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	k = 0
J:
	R = k + (ax + j)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ay != 0 {
		goto G
	}
	S = k + 1
	if j-Q+S != 0 {
		k = S
		goto J
	}
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	n = 2
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B<<7&16256 | V
	n = 3
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V<<7&16256 | B<<14&2080768 | W
	n = 4
	goto f
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + p + 1
	aO = Fn21085(m, ab, g+8)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br + bs
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + o + p
	goto i
q:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if o < aa {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto i
L:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	p = 0
N:
	ab = p + (aH + o)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aI != 0 {
		goto K
	}
	ac = p + 1
	if o-aa+ac != 0 {
		p = ac
		goto N
	}
	goto M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	r = 2
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E<<7&16256 | af
	r = 3
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af<<7&16256 | E<<14&2080768 | ag
	r = 4
	goto d
u:
	aQ = *(*int32)(unsafe.Add(a, _consts[126]))
	if aQ != 0 {
		goto O
	}
P:
	aY = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[aY].(func(*base.Module, int32))(m, F)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto v
O:
	aR = *(*int32)(unsafe.Add(a, _consts[128]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25702016
	aV = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aV - aS
	aW = 25702052
	aX = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aX - 1
	goto P
w:
	ak = aj
	H = e + 8
	al = 0
Q:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto R
	}
	J = ak
S:
	am = al + 1
	if am < J {
		ak = J
		H = H + 32
		al = am
		goto Q
	}
	goto x
R:
	a4 = *(*int32)(unsafe.Add(a, _consts[126]))
	if a4 != 0 {
		goto T
	}
U:
	bc = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[bc].(func(*base.Module, int32))(m, I)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	J = be
	goto S
T:
	a5 = *(*int32)(unsafe.Add(a, _consts[128]))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 25702016
	a9 = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = a9 - a6
	ba = 25702052
	bb = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = bb - 1
	goto U
y:
	bg = *(*int32)(unsafe.Add(a, _consts[128]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 25702016
	bk = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = bk - bh
	bl = 25702052
	bm = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = bm - 1
	goto z
}
func Fn21108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c0, f, c1, c2, a8, c3, c4, a9, c5, S, ba, c6, c7, h, i int32
	var an, bb, bc, bd, ao, be, E, bf, T, bg, ap, bh, bi, aq, U, bj int32
	var bk, bl, bm, bn, bo, c8, bp, j, V, c9, bq, k, l, ar, br, bs int32
	var bt, as, bu, F, bv, W, bw, at, bx, by, au, X, bz, bA, bB, bC int32
	var bD, bE, da, bF, n, bG, bH, o, Y, B, G, b, bI, db, dc, dd int32
	var H, I, av, Z, de, aw, ax, df, dg, bJ, bK, C, ay, aa, bL, dh int32
	var bM, bN, di, dj, dk, bO, ab, bP, bQ, az, aA, bR, dl, aB, bS, aC int32
	var z, dm, dn, do, dp, dq, dr, ds, dt, bT, aD, du, dv, p, q, aE int32
	var bU, bV, bW, aF, bX, J, bY, ac, bZ, aG, b0, b1, aH, ad, b2, b3 int32
	var b4, b5, b6, b7, dw, b8, r, c, b9, dx, dy, dz, K, L, aI, ae int32
	var dA, aJ, aK, dB, dC, ca, cb, D, aL, af, cc, dD, cd, ce, dE, dF int32
	var dG, cf, ag, cg, ch, aM, aN, ci, dH, aO, cj, aP, A, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, ck, aQ, dQ, dR, s, t, aR, cl, cm, cn, aS int32
	var co, N, cp, ah, cq, aT, cr, cs, aU, ai, ct, cu, cv, cw, cx, cy int32
	var dS, cz, u, aV, dT, dU, v, w, aW, cA, cB, cC, aX, cD, O, cE int32
	var aj, cF, aY, cG, cH, aZ, ak, cI, cJ, cK, cL, cM, cN, dV, cO, x int32
	var cP, cQ, P, al, cR, a0, cS, cT, a1, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5 int32
	var Q, d6, cU, d7, cV, y, g, am, d, a2, cW, d8, e, a3, cX, d9 int64
	var a4, ea, cY, cZ, a5, a6, a7 int64
	_, _ = d0, d2
	R = 0
	c0 = m.G0
	f = c0 - 16
	m.G0 = f
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = c1 + c2
	if a8 == R {
		goto n
	}
	Q = 64
o:
	if uint64(Q) < uint64(base.I64_extend_i32_u(a8)) {
		Q = Q << 1
		goto o
	}
	c3 = Fn19861(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto f
	}
	if c3 != 0 {
		goto h
	}
	a9 = Fn19865(m, 0, Q)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto f
	}
	if a9 == 0 {
		goto h
	}
	S = a9
	ba = base.I32_wrap_i64(Q)
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c6 != 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c7 <= 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = f + 8
	an = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= an {
		goto r
	}
	bb = 255
	bc = an & bb
	bd = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	ao = bd & bb
	if 0 <= bd {
		goto s
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	E = (be&127 | bc<<14) & 2080895
	if 0 <= be {
		goto t
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	T = (ao<<14 | bf&127) & 2080895
	if 0 <= bf {
		goto u
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ap = bg | E<<14
	bh = base.I32_extend8_s(bg)
	if 0 <= bh {
		goto v
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	aq = bi&255 | T<<14
	U = T | E<<7
	if 0 <= bi {
		goto w
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	bk = bj&255 | ap<<14
	if 0 <= bj {
		goto x
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	bn = bm&255 | aq<<14
	bo = bk & 2080895
	if 0 <= bm {
		goto y
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bp = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bn<<8&532709120|(c8|bo<<(uint(bp)%32))) | base.I64_extend_i32_u(int32(uint32(bh)>>3)&bp|U<<4)<<32
	j = 9
a:
	d6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = j
	cU = d6
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < c9 {
		goto A
	}
	if V < 0 {
		cT = R
		goto B
	}
	bG = 1
	bH = -1
	cV = 0
C:
	o = V
	Y = bG
	y = cU
	B = bH
	G = R
	g = cV
	am = 0
i:
	if Y&1 == 0 {
		goto j
	}
	if base.B2i32(0 <= B)&base.B2i32(g <= y) != 0 {
		goto j
	}
	b = G + S
	d = y - am
	if uint64(d) <= 127 {
		goto D
	}
	if uint64(d) <= 16383 {
		goto E
	}
	if uint64(d) <= 72057594037927935 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	aC = base.I32_wrap_i64(d)
	z = 128
	dm = int32(uint32(aC)>>8) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dm)
	dn = int32(uint32(aC)>>15) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dn)
	do = int32(uint32(aC)>>22) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(do)
	dp = base.I32_wrap_i64(int64(uint64(d)>>29)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dp)
	dq = base.I32_wrap_i64(int64(uint64(d)>>36)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dq)
	dr = base.I32_wrap_i64(int64(uint64(d)>>43)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dr)
	ds = base.I32_wrap_i64(int64(uint64(d)>>50)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ds)
	dt = base.I32_wrap_i64(int64(uint64(d)>>57)) | z
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dt)
	bT = 9
G:
	aD = bT
k:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if du <= o {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = dv + o
	q = f + 8
	aE = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= aE {
		goto I
	}
	bU = 255
	bV = aE & bU
	bW = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	aF = bW & bU
	if 0 <= bW {
		goto J
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	J = (bX&127 | bV<<14) & 2080895
	if 0 <= bX {
		goto K
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	ac = (aF<<14 | bY&127) & 2080895
	if 0 <= bY {
		goto L
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aG = bZ | J<<14
	b0 = base.I32_extend8_s(bZ)
	if 0 <= b0 {
		goto M
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	aH = b1&255 | ac<<14
	ad = ac | J<<7
	if 0 <= b1 {
		goto N
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	b3 = b2&255 | aG<<14
	if 0 <= b2 {
		goto O
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	b6 = b5&255 | aH<<14
	b7 = b3 & 2080895
	if 0 <= b5 {
		goto P
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	b8 = 15
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(b6<<8&532709120|(dw|b7<<(uint(b8)%32))) | base.I64_extend_i32_u(int32(uint32(b0)>>3)&b8|ad<<4)<<32
	r = 9
b:
	d8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cQ = r + o
	cZ = d8 + y
Q:
	P = cQ
	a5 = cZ
	al = B
	cR = aD
	a6 = g
	a7 = y
R:
	a0 = cR + G
	cS = base.B2i32(0 <= P)
	if 0 <= P {
		o = P
		Y = cS
		y = a5
		B = al
		G = a0
		g = a6
		am = a7
		goto i
	}
	if 0 <= al {
		o = P
		Y = cS
		y = a5
		B = al
		G = a0
		g = a6
		am = a7
		goto i
	}
	cT = a0
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cT
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if a1 == 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, _consts[126]))
	if dW != 0 {
		goto S
	}
T:
	d4 = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[d4].(func(*base.Module, int32))(m, a1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto f
	}
g:
	m.G0 = f + 16
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto g
n:
	S = R
	ba = 0
	goto p
f:
	return
q:
	V = -1
	cU = 0
	goto z
r:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(an) & 255
	j = 1
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bc<<7&16256 | ao)
	j = 2
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(E | ao<<7&16256)
	j = 3
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(T | E<<7)
	j = 4
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ap|T<<7) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	j = 5
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aq|ap<<7&266354560) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	j = 6
	goto a
x:
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bk&-266354561|aq<<(uint(bl)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(U)>>11))<<32
	j = bl
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bn&-266354561|bo<<7) | base.I64_extend_i32_u(int32(uint32(U)>>4))<<32
	j = 8
	goto a
A:
	bq = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = f + 8
	ar = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if bq <= ar {
		goto U
	}
	br = 255
	bs = ar & br
	bt = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	as = bt & br
	if 0 <= bt {
		goto V
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	F = (bu&127 | bs<<14) & 2080895
	if 0 <= bu {
		goto W
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	W = (as<<14 | bv&127) & 2080895
	if 0 <= bv {
		goto X
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	at = bw | F<<14
	bx = base.I32_extend8_s(bw)
	if 0 <= bx {
		goto Y
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	au = by&255 | W<<14
	X = W | F<<7
	if 0 <= by {
		goto Z
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	bA = bz&255 | at<<14
	if 0 <= bz {
		goto aa
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	bD = bC&255 | au<<14
	bE = bA & 2080895
	if 0 <= bC {
		goto ab
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	bF = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bD<<8&532709120|(da|bE<<(uint(bF)%32))) | base.I64_extend_i32_u(int32(uint32(bx)>>3)&bF|X<<4)<<32
	n = 9
c:
	d7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bG = base.B2i32(bq <= V)
	bH = n
	cV = d7
	goto C
U:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ar) & 255
	n = 1
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bs<<7&16256 | as)
	n = 2
	goto c
W:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(F | as<<7&16256)
	n = 3
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(W | F<<7)
	n = 4
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(at|W<<7) | base.I64_extend_i32_u(int32(uint32(F)>>18))<<32
	n = 5
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(au|at<<7&266354560) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	n = 6
	goto c
aa:
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bA&-266354561|au<<(uint(bB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(X)>>11))<<32
	n = bB
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bD&-266354561|bE<<7) | base.I64_extend_i32_u(int32(uint32(X)>>4))<<32
	n = 8
	goto c
j:
	c = G + S
	e = g - am
	if uint64(e) <= 127 {
		goto ac
	}
	if uint64(e) <= 16383 {
		goto ad
	}
	if uint64(e) <= 72057594037927935 {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	aP = base.I32_wrap_i64(e)
	A = 128
	dI = int32(uint32(aP)>>8) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(dI)
	dJ = int32(uint32(aP)>>15) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(dJ)
	dK = int32(uint32(aP)>>22) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dK)
	dL = base.I32_wrap_i64(int64(uint64(e)>>29)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dL)
	dM = base.I32_wrap_i64(int64(uint64(e)>>36)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(dM)
	dN = base.I32_wrap_i64(int64(uint64(e)>>43)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(dN)
	dO = base.I32_wrap_i64(int64(uint64(e)>>50)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(dO)
	dP = base.I32_wrap_i64(int64(uint64(e)>>57)) | A
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dP)
	ck = 9
af:
	aQ = ck
l:
	if base.B2i32(g == y)&Y == 0 {
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dQ <= o {
		aV = -1
		a4 = g
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = dR + o
	t = f + 8
	aR = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= aR {
		goto ah
	}
	cl = 255
	cm = aR & cl
	cn = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	aS = cn & cl
	if 0 <= cn {
		goto ai
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	N = (co&127 | cm<<14) & 2080895
	if 0 <= co {
		goto aj
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	ah = (aS<<14 | cp&127) & 2080895
	if 0 <= cp {
		goto ak
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	aT = cq | N<<14
	cr = base.I32_extend8_s(cq)
	if 0 <= cr {
		goto al
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	aU = cs&255 | ah<<14
	ai = ah | N<<7
	if 0 <= cs {
		goto am
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	cu = ct&255 | aT<<14
	if 0 <= ct {
		goto an
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	cx = cw&255 | aU<<14
	cy = cu & 2080895
	if 0 <= cw {
		goto ao
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	cz = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cx<<8&532709120|(dS|cy<<(uint(cz)%32))) | base.I64_extend_i32_u(int32(uint32(cr)>>3)&cz|ai<<4)<<32
	u = 9
d:
	d9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aV = u + o
	a4 = d9 + g
m:
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dT <= B {
		goto ap
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = dU + B
	w = f + 8
	aW = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= aW {
		goto aq
	}
	cA = 255
	cB = aW & cA
	cC = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	aX = cC & cA
	if 0 <= cC {
		goto ar
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	O = (cD&127 | cB<<14) & 2080895
	if 0 <= cD {
		goto as
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	aj = (aX<<14 | cE&127) & 2080895
	if 0 <= cE {
		goto at
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	aY = cF | O<<14
	cG = base.I32_extend8_s(cF)
	if 0 <= cG {
		goto au
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(v)+5)))
	aZ = cH&255 | aj<<14
	ak = aj | O<<7
	if 0 <= cH {
		goto av
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(v)+6)))
	cJ = cI&255 | aY<<14
	if 0 <= cI {
		goto aw
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(v)+7)))
	cM = cL&255 | aZ<<14
	cN = cJ & 2080895
	if 0 <= cL {
		goto ax
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	cO = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cM<<8&532709120|(dV|cN<<(uint(cO)%32))) | base.I64_extend_i32_u(int32(uint32(cG)>>3)&cO|ak<<4)<<32
	x = 9
e:
	ea = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cP = x + B
	cY = ea + g
ay:
	P = aV
	a5 = a4
	al = cP
	cR = aQ
	a6 = cY
	a7 = g
	goto R
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	aD = 1
	goto k
E:
	bI = base.I32_wrap_i64(d)
	db = bI & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(db)
	dc = int32(uint32(bI)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dc)
	aD = 2
	goto k
F:
	dd = m.G0
	H = dd - 16
	a2 = d
	I = 1
	av = H + 3
	Z = 0
az:
	de = base.I32_wrap_i64(a2) | 128
	*(*uint8)(unsafe.Add(a, uint32(Z+(H+6)))) = uint8(de)
	aw = 1
	ax = Z + aw
	cW = int64(uint64(a2) >> 7)
	if cW != 0 {
		a2 = cW
		I = I + aw
		av = av + aw
		Z = ax
		goto az
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	dg = df & 127
	*(*uint8)(unsafe.Add(a, uint32(H)+6)) = uint8(dg)
	bJ = I & 3
	bK = 0
	if 4 <= uint32(I) {
		goto aA
	}
	bP = Z
	bQ = bK
aB:
	az = b + bQ
	aA = H + 6 + bP
	bR = bJ
aC:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dl)
	aB = 1
	bS = bR - aB
	if bS != 0 {
		az = az + aB
		aA = aA - aB
		bR = bS
		goto aC
	}
aD:
	bT = ax
	goto G
aA:
	C = av
	ay = bK
aE:
	aa = b + ay
	bL = 3
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(C+bL))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(dh)
	bM = 1
	bN = 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(C+bN))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bM))) = uint8(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(C+bM))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bN))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bL))) = uint8(dk)
	bO = 4
	ab = ay + bO
	if I&-4 != ab {
		C = C - bO
		ay = ab
		goto aE
	}
	if bJ == 0 {
		goto aD
	}
	bP = ab ^ -1 + ax
	bQ = ab
	goto aB
H:
	cQ = -1
	cZ = y
	goto Q
I:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(aE) & 255
	r = 1
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(bV<<7&16256 | aF)
	r = 2
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(J | aF<<7&16256)
	r = 3
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(ac | J<<7)
	r = 4
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(aG|ac<<7) | base.I64_extend_i32_u(int32(uint32(J)>>18))<<32
	r = 5
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(aH|aG<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	r = 6
	goto b
O:
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(b3&-266354561|aH<<(uint(b4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
	r = b4
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(b6&-266354561|b7<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
	r = 8
	goto b
ac:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	aQ = 1
	goto l
ad:
	b9 = base.I32_wrap_i64(e)
	dx = b9 & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(dx)
	dy = int32(uint32(b9)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dy)
	aQ = 2
	goto l
ae:
	dz = m.G0
	K = dz - 16
	a3 = e
	L = 1
	aI = K + 3
	ae = 0
aF:
	dA = base.I32_wrap_i64(a3) | 128
	*(*uint8)(unsafe.Add(a, uint32(ae+(K+6)))) = uint8(dA)
	aJ = 1
	aK = ae + aJ
	cX = int64(uint64(a3) >> 7)
	if cX != 0 {
		a3 = cX
		L = L + aJ
		aI = aI + aJ
		ae = aK
		goto aF
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	dC = dB & 127
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(dC)
	ca = L & 3
	cb = 0
	if 4 <= uint32(L) {
		goto aG
	}
	cg = ae
	ch = cb
aH:
	aM = c + ch
	aN = K + 6 + cg
	ci = ca
aI:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(dH)
	aO = 1
	cj = ci - aO
	if cj != 0 {
		aM = aM + aO
		aN = aN - aO
		ci = cj
		goto aI
	}
aJ:
	ck = aK
	goto af
aG:
	D = aI
	aL = cb
aK:
	af = c + aL
	cc = 3
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(D+cc))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dD)
	cd = 1
	ce = 2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(D+ce))))
	*(*uint8)(unsafe.Add(a, uint32(af+cd))) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D+cd))))
	*(*uint8)(unsafe.Add(a, uint32(af+ce))) = uint8(dF)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(af+cc))) = uint8(dG)
	cf = 4
	ag = aL + cf
	if L&-4 != ag {
		D = D - cf
		aL = ag
		goto aK
	}
	if ca == 0 {
		goto aJ
	}
	cg = ag ^ -1 + aK
	ch = ag
	goto aH
ag:
	aV = o
	a4 = y
	goto m
ah:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aR) & 255
	u = 1
	goto d
ai:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cm<<7&16256 | aS)
	u = 2
	goto d
aj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(N | aS<<7&16256)
	u = 3
	goto d
ak:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ah | N<<7)
	u = 4
	goto d
al:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aT|ah<<7) | base.I64_extend_i32_u(int32(uint32(N)>>18))<<32
	u = 5
	goto d
am:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aU|aT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	u = 6
	goto d
an:
	cv = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cu&-266354561|aU<<(uint(cv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>11))<<32
	u = cv
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cx&-266354561|cy<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>4))<<32
	u = 8
	goto d
ap:
	cP = -1
	cY = g
	goto ay
aq:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aW) & 255
	x = 1
	goto e
ar:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cB<<7&16256 | aX)
	x = 2
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(O | aX<<7&16256)
	x = 3
	goto e
at:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aj | O<<7)
	x = 4
	goto e
au:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aY|aj<<7) | base.I64_extend_i32_u(int32(uint32(O)>>18))<<32
	x = 5
	goto e
av:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aZ|aY<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
	x = 6
	goto e
aw:
	cK = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cJ&-266354561|aZ<<(uint(cK)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>11))<<32
	x = cK
	goto e
ax:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cM&-266354561|cN<<7) | base.I64_extend_i32_u(int32(uint32(ak)>>4))<<32
	x = 8
	goto e
S:
	dX = *(*int32)(unsafe.Add(a, _consts[128]))
	dY = m.T0[dX].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto f
	}
	d0 = 25702016
	d1 = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = d1 - dY
	d2 = 25702052
	d3 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = d3 - 1
	goto T
}
func Fn21131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, ad, r, D, E, ae, F, af, ag, k, l, s, j, G, n, H int32
	var f, t, I, ah, ai, J, u, aj, ak, K, o, v, w, L, N, al int32
	var am, O, P, g, an, Q, R, h, x, ao, y, c, ap, S, T, U int32
	var V, z, i, aq, A, W, p, X, ar, Y, as, at, au, av, aw, ax int32
	var ay, Z, b, az, aA, aa, aB, aC, d, aD, q, aE, ab, aF, B, ac int32
	var e, aG, aH, aI, aJ, aK, aL, aM int64
	_, _ = an, ao
	C = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad != 0 {
		goto a
	}
	r = l2 + 32
	D = r + l1*12
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)+8))
	F = ae + E*56
	af = *(*int32)(unsafe.Add(a, uint32(F-48)))
	ag = *(*int32)(unsafe.Add(a, uint32(F-52)))
	k = af - ag + 1
	if l1 <= 0 {
		goto e
	}
	l = l1*12 + l2 + 28
	s = l1 + 1
f:
	j = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if j != 0 {
		goto g
	}
	G = s - 1
	if 2 <= G {
		l = l - 12
		s = G
		goto f
	}
	h = -1
	x = 0
b:
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	y = h
i:
	c = r + y*12
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto a
	}
	S = y + 1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if T <= S {
		goto a
	}
	if h < 0 {
		goto j
	}
	U = x
k:
	V = T
	z = S
l:
	i = r + z*12
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < A {
		goto m
	}
	B = V
n:
	ac = z + 1
	if ac < B {
		V = B
		z = ac
		goto l
	}
a:
	return
e:
	h = -1
	x = 0
	goto b
g:
	n = 0
	if j <= n {
		g = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if j != 1 {
		goto o
	}
	w = n
	L = C
p:
	N = H + L*56
	al = *(*int32)(unsafe.Add(a, uint32(N)+8))
	am = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = al - am + 1
	if O < w {
		goto q
	}
	P = O
r:
	g = P
c:
	an = base.B2i32(g < k)
	if g < k {
		goto s
	}
	Q = s - 2
t:
	if g < k {
		goto u
	}
	R = g
v:
	h = Q
	x = R
	goto b
o:
	f = H + 60
	t = n
	I = C
w:
	ah = *(*int32)(unsafe.Add(a, uint32(f-52)))
	ai = *(*int32)(unsafe.Add(a, uint32(f-56)))
	J = ah - ai + 1
	if J < t {
		goto x
	}
	u = J
y:
	aj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aj - ak + 1
	if K < u {
		goto z
	}
	o = K
A:
	v = I + 2
	if j&2147483646 != v {
		f = f + 112
		t = o
		I = v
		goto w
	}
	if j&1 == 0 {
		g = o
		goto c
	}
	w = o
	L = v
	goto p
x:
	u = t
	goto y
z:
	o = u
	goto A
q:
	P = w
	goto r
s:
	Q = -1
	goto t
u:
	R = 0
	goto v
h:
	y = l1
	goto i
j:
	U = k
	goto k
m:
	W = 56
	p = A*W - W
	X = A + 1
B:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = ar + p
	as = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	at = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if U < as-at+1 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = Fn19861(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	if ax == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto a
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	B = aF
	goto n
F:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = aA * 56
	if aa != 0 {
		goto G
	}
H:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aC + p
	aG = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD + q
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aE - q
	ab = X - q
	if uint32(q) < uint32(ab) {
		p = p - 56
		X = ab
		goto B
	}
	goto E
d:
	return
C:
	Z = 56
	b = Fn19865(m, av, base.I64_extend_i32_u(aw*Z+Z))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if b != 0 {
		goto F
	}
	goto D
G:
	base.MemoryCopy(m, b+56, b, aa)
	goto H
}
func Fn21189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, L, N, w, k, O, P, Q, R, x, S, T, U, f, V, W int32
	var X, Y, Z, l, aa, ab, ac, n, ad, ae, y, af, b, o, z, p int32
	var g, h, q, A, ag, ah, i, r, B, C, s, t, ai, D, aj, ak int32
	var E, u, v, al, F, G, am, an, ao, ap, aq, ar, as, at, au, av int32
	var d, e, j, aw int32
	var H, I, J, K int64
	_, _, _ = ab, aq, as
	c = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < c {
		goto i
	}
	w = 1
	if l2&w != 0 {
		d = w
		e = c
		goto b
	}
	k = 7
	O = Fn19861(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = k
		e = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[126]))
	if Q != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[131]))
	y = m.T0[ae].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y == 0 {
		d = k
		e = c
		goto b
	}
	b = y
f:
	base.MemoryCopy(m, b, int32(23795712), int32(128))
	if l2 <= 0 {
		goto k
	}
	o = c
l:
	z = l1 + o<<2
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	if p == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = 0
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	if q == A {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[122]))))
	if ag == ah {
		goto h
	}
	i = 0
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[149]))))
	if r == B {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[122]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[122]))))
	if aj != ak {
		goto g
	}
q:
	i = i + 1
	goto o
i:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G0
	m.G0 = aw + 32
	return j
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	j = d
	goto c
a:
	return 0
j:
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	x = m.T0[R].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(T) <= 127 {
		goto r
	}
s:
	H = *(*int64)(unsafe.Add(a, _consts[134]))
	if H <= 0 {
		goto e
	}
	I = base.I64_extend_i32_s(x)
	J = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if H-I <= J {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
e:
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	f = m.T0[U].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		d = k
		e = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[128]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[129]))
	l = X + Z
	*(*int32)(unsafe.Add(a, _consts[129])) = l
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(aa) < uint32(l) {
		goto u
	}
v:
	ab = 25702052
	ac = *(*int32)(unsafe.Add(a, _consts[130]))
	n = ac + 1
	*(*int32)(unsafe.Add(a, _consts[130])) = n
	ad = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(n) <= uint32(ad) {
		b = f
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = n
	b = f
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[133])) = 128
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[135])) = 1
	K = *(*int64)(unsafe.Add(a, _consts[138]))
	if K == 0 {
		goto e
	}
	if J < K-I {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	j = 7
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[136])) = l
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	j = 0
	goto c
w:
	am = *(*int32)(unsafe.Add(a, _consts[126]))
	if am != 0 {
		goto x
	}
y:
	au = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[au].(func(*base.Module, int32))(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 1
	e = 0
	goto b
g:
	goto w
h:
	h = h + 1
	goto m
d:
	G = o + 2
	if G < l2 {
		o = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	j = 0
	goto c
z:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E == 0 {
		goto d
	}
	u = E
	v = g + 1
A:
	if 0 <= base.I32_extend8_s(u) {
		goto B
	}
C:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F != 0 {
		u = F
		v = v + 1
		goto A
	}
	goto d
n:
	if q == 0 {
		goto z
	}
	goto h
p:
	if r != 0 {
		goto q
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C == 0 {
		goto d
	}
	s = C
	t = g + 1
D:
	if 0 <= base.I32_extend8_s(s) {
		goto E
	}
F:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if D != 0 {
		s = D
		t = t + 1
		goto D
	}
	goto d
E:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b+s&255))) = uint8(ai)
	goto F
B:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b+u&255))) = uint8(al)
	goto C
x:
	an = *(*int32)(unsafe.Add(a, _consts[128]))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 25702016
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ar - ao
	as = 25702052
	at = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = at - 1
	goto y
}
func Fn22559(m *base.Module, l0 int32) {
	a := m.M
	var w, ab, ac, c, ad, x, H, ae, j, af, I, ag, ah, ai, aj, J int32
	var ak, y, K, e, f, q, L, al, g, k, h, d, r, s, z, t int32
	var N, A, u, O, am, an, B, P, ao, Q, C, D, R, S, T, ap int32
	var E, U, b, i, v, V, W, F, l, G, X, Y, Z, n, o, p int32
	var aa, aq int32
	w = 0
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < w {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < ad {
		goto d
	}
e:
	y = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if y < K {
		goto f
	}
	aa = y
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aq = m.G0
	m.G0 = aq + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = l0 + 332
	H = w
h:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	j = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(j) <= 3 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 50
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[ah].(func(*base.Module, int32))(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
k:
	Fn22552(m, l0, 1, j, c+28+j<<2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	J = H + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if J < ak {
		x = x + 4
		H = J
		goto h
	}
	goto e
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0+180+j<<2)))
	if af != 0 {
		goto k
	}
	goto j
b:
	return
f:
	e = y
	f = w
	q = K
l:
	L = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0+360+f<<(uint(L)%32))))
	g = *(*int32)(unsafe.Add(a, uint32(l0+332+al<<(uint(L)%32))))
	k = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if k <= 0 {
		n = e
		o = f
		p = q
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if 0 < d {
		goto m
	}
	E = k & 3
	U = 0
	if 4 <= uint32(k) {
		goto n
	}
	W = U
	F = e
o:
	l = c + 136 + F*12
	G = W
	X = E
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l-4))) = G
	*(*int32)(unsafe.Add(a, uint32(l-8))) = h
	Y = 1
	Z = X - Y
	if Z != 0 {
		l = l + 12
		G = G + Y
		X = Z
		goto p
	}
	n = F + E
	o = f
	p = q
a:
	if o < p {
		e = n
		f = o
		q = p
		goto l
	}
	aa = n
	goto g
m:
	r = e
	s = d
	z = 0
	t = f
	N = k
q:
	A = c + 128 + r*12
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	if 0 < s {
		goto r
	}
	Q = s
	C = t
	D = N
s:
	R = 1
	S = r + R
	T = z + R
	if T < D {
		r = S
		s = Q
		z = T
		t = C
		N = D
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	n = S
	o = C
	p = ap
	goto a
r:
	u = c + 248 + t<<2
	O = 0
t:
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c+28+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(u-204))) = an
	B = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if B < P {
		u = u + 4
		O = B
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+56))
	Q = P
	C = B + t
	D = ao
	goto s
n:
	b = c + e*12
	i = U
u:
	*(*int32)(unsafe.Add(a, uint32(b+172))) = d
	*(*int32)(unsafe.Add(a, uint32(b+168))) = i + 3
	*(*int32)(unsafe.Add(a, uint32(b+164))) = h
	*(*int32)(unsafe.Add(a, uint32(b+160))) = d
	*(*int32)(unsafe.Add(a, uint32(b+156))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b+152))) = h
	*(*int32)(unsafe.Add(a, uint32(b+148))) = d
	*(*int32)(unsafe.Add(a, uint32(b+144))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b+140))) = h
	*(*int32)(unsafe.Add(a, uint32(b+136))) = d
	*(*int32)(unsafe.Add(a, uint32(b+132))) = i
	*(*int32)(unsafe.Add(a, uint32(b+128))) = h
	v = i + 4
	if v != k&2147483644 {
		b = b + 48
		i = v
		goto u
	}
	V = v + e
	if E == 0 {
		n = V
		o = f
		p = q
		goto a
	}
	W = v
	F = V
	goto o
}
func Fn22564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, Y, Z, aa, x, b, y, ab, ac, f, z, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, k, ap, aq, ar, A, as, at, au, B int32
	var av, C, aw, D, E, F, ax, G, l, n, c, H, ay, I, g, J int32
	var az, K, d, o, p, q, L, r, aA, aB, N, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, O, P, Q, aO, aP, h, s, R, t int32
	var S, u, aQ, v, T, aR, U, V, e, W, aS, aT, i, X, aU, aV int32
	var aW, j, aX int32
	w = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < w {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(y) < uint32(ab) {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < D {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	v = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(T) <= uint32(v) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	U = v
	V = T
	e = aR
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(U) < uint32(V-1) {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aT
	i = e
d:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = X
	j = 3
b:
	aX = m.G0
	m.G0 = aX + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f = y
	z = ac
l:
	if z == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.T0[ak].(func(*base.Module, int32))(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	ao = base.I32_div_u_s(am, an)
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = ao
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	A = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+56, f, k, ap-k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if A != at-k {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if B != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	C = f + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(C) < uint32(aw) {
		f = C
		z = B
		goto l
	}
	goto h
a:
	return 0
m:
	j = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au + A
	j = 0
	goto b
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av - 1
	goto p
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.T0[aV].(func(*base.Module, int32))(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = 4
	goto b
i:
	E = aa - 1
	F = 96
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = D
	l = ax
	n = w
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0+332+n<<2)))
	if l == E {
		goto r
	}
	H = 12
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c+H)))
	if 0 < ay {
		goto t
	}
	h = G
	s = l
u:
	R = n + 1
	if R < h {
		G = h
		l = s
		n = R
		goto q
	}
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = t
	S = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(S) <= uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if h < 2 {
		U = t
		V = S
		e = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = 1
	i = u
	goto d
r:
	H = 72
	goto s
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I << 2
	J = g + (b + F)
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = 0
	o = K
	q = K
	r = az - 1
	d = o
	p = q
	L = r
v:
	aA = *(*int32)(unsafe.Add(a, uint32(g+(b+56))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+d)))
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	aC = *(*int32)(unsafe.Add(a, uint32(N+L<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+N)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(g+(x+F))))
	m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, I, aB, aC, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+d)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+136))
	m.T0[aM].(func(*base.Module, int32, int32, int32, int32))(m, l0, aI, aK, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if P == E {
		goto w
	}
	Q = 12
x:
	aO = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	if O < aO {
		o = d + 4
		q = O
		r = p
		d = o
		p = q
		L = r
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = aP
	s = P
	goto u
w:
	Q = 72
	goto x
k:
	aS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aS
	i = e
	goto d
}
func Fn22633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ao, b, ap, G, c, H, aq, ar, n, as, at, au, av, aw, ax int32
	var o, I, J, ay, p, az, i, aA, K, aB, L, N, O, aC, P, j int32
	var q, r, Q, aD, aE, R, s, k, l, t, S, u, T, U, V, W int32
	var aF, aG, aH, v, f, d, e, h, aI, aJ, aK, aL, X, w, Y, aM int32
	var x, Z, aa, ab, ac, ad, aN, aO, aP, aQ, aR, ae, y, af, ag, ah int32
	var z, A, B, ai, aj, C, D, E, aS, aT, ak, al, am, an, aU, g int32
	var aV, aW int64
	F = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if H == F {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aq != 0 {
		i = H
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	as = *(*int32)(unsafe.Add(a, uint32(n)+24))
	at = base.I32_div_s(ar, int32(8))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = as + at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		g = F
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < ax {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	az = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if az != 0 {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = p
c:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aA == 0 {
		goto i
	}
	am = i
j:
	an = 1
	if am == 0 {
		g = an
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU - 1
	g = an
a:
	m.G0 = b + 32
	return g
f:
	i = 0
	goto c
b:
	return 0
g:
	o = c + 32
	I = 0
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	J = I + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if J < ay {
		o = o + 4
		I = J
		goto k
	}
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aV
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if O <= G {
		goto m
	}
	ai = L
	aj = N
n:
	C = ai
	D = aj
	E = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(aS))) = aW
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	ak = aT
	al = E
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	am = ak
	goto j
l:
	ak = i
	al = K - 1
	goto o
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	j = L
	q = N
	r = O
p:
	if j <= 7 {
		goto q
	}
	k = j
	l = q
r:
	t = 8
	S = *(*int32)(unsafe.Add(a, uint32(P+148+int32(uint32(l)>>(uint(k-t)%32))&255<<2)))
	u = S >> (uint(t) % 32)
	if t < u {
		T = k
		U = l
		V = u
		goto e
	}
	v = S & 255
	f = l
	d = k - u
s:
	e = int32(uint32(v) >> 4)
	h = v & 15
	if h != 0 {
		goto t
	}
	if e != 15 {
		goto u
	}
	z = r + 15
	A = d
	B = f
v:
	if z < G {
		j = A
		q = B
		r = z + 1
		goto p
	}
	ai = A
	aj = B
	goto n
e:
	W = Fn22554(m, b+12, U, T, P, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if W < 0 {
		g = 0
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = W
	f = aG
	d = aH
	goto s
q:
	Q = 0
	aD = Fn22553(m, b+12, q, j, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		g = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s < 8 {
		T = s
		U = R
		V = 1
		goto e
	}
	k = s
	l = R
	goto r
t:
	if d < h {
		goto w
	}
	X = d
	w = f
x:
	Y = e + r
	aM = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[150])))
	x = 1
	Z = -1
	aa = Z << (uint(h) % 32)
	ab = X - h
	ac = int32(int64(aa)^int64(Z)) & int32(uint32(w)>>(uint(ab)%32))
	if int32(uint32(ac)>>(uint(h-x)%32)) != 0 {
		goto y
	}
	ad = int32(int64(aa) | int64(x))
z:
	aN = (ad + ac) << (uint(ap) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aC+aM<<(uint(x)%32)))) = uint16(aN)
	z = Y
	A = ab
	B = w
	goto v
w:
	aI = Fn22553(m, b+12, f, d, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
		X = aL
		w = aK
		goto x
	}
	g = 0
	goto a
y:
	ad = 0
	goto z
u:
	if e == 0 {
		C = d
		D = f
		E = e
		goto d
	}
	if d < e {
		goto A
	}
	ae = d
	y = f
B:
	af = -1
	ag = int32(int64(af<<(uint(e)%32)) ^ int64(af))
	ah = ae - e
	C = ah
	D = y
	E = ag&int32(uint32(y)>>(uint(ah)%32)) + ag
	goto d
A:
	aO = Fn22553(m, b+12, f, d, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
		ae = aR
		y = aQ
		goto B
	}
	g = 0
	goto a
}
func Fn22891(m *base.Module, l0 int32) {
	a := m.M
	var b8, b9, O, aU, ca, cb, P, aV, cc, cd, Q, aW, ce, cf, R, aX int32
	var cg, ch, S, aY, ci, cj, T, aZ, ck, cl, U, a0, cm, cn, V, a1 int32
	var co, a2, bm, bn, am, W, an, X, cp, cq, Y, a3, cr, cs, Z, a4 int32
	var ct, cu, aa, a5, cv, cw, ab, a6, cx, cy, ac, a7, cz, a8, bo, bp int32
	var ao, ad, ap, cA, ae, a9, cB, cC, af, ba, cD, ag int32
	var cE, cF, cG, cH, bq, br, bs, bt, bu, bv, bb, ah, cI, cJ, bw, bx float64
	var by, cK, bz, bA, cL, cM, cN, bB, bC, bc, bD, bE, bF, bd, bG, bH float64
	var bI, bJ, F, cO, aq, ar, cP, cQ, cR, cS, y, bK, G, cT, as, at float64
	var cU, cV, cW, cX, s, bL, t, H, cY, au, av, cZ, c0, c1, c2, z float64
	var c3, aw, ax, c4, c5, c6, c7, A, bM, bN, I, c8, ay, az, c9, da float64
	var db, dc, B, bO, J, dd, aA, aB, de, df, dg, dh, C, bP, f, di float64
	var aC, aD, dj, dk, dl, dm, u, q, dn, aE, aF, do, dp, dq, dr, g float64
	var ds, dt, du, ai, dv, be, h, c, dw, l, n, bQ, d, bR, K, bS float64
	var bT, aj, bU, bf, bV, bW, b, dx, dy, bX, bY, L, i, dz, aG, aH float64
	var dA, dB, dC, dD, v, dE, dF, dG, dH, aI, dI, aJ, aK, dJ, dK, dL float64
	var dM, w, dN, aL, aM, dO, dP, dQ, dR, x, r, dS, aN, aO, dT, dU float64
	var dV, dW, j, dX, dY, dZ, ak, d0, bg, k, d1, aP, aQ, d2, d3, d4 float64
	var d5, D, d6, aR, aS, d7, d8, d9, ea, E, o, p, bZ, e, b0, N float64
	var b1, b2, al, b3, bh, b4, b5, aT float64
	var b6, bi, bj, b7, bk, bl int64
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b8 == 0 {
		goto v
	}
w:
	return
v:
	cE = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(cE)&9223372036854775807) {
		goto x
	}
y:
	cL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(cL)&9223372036854775807)) == 0 {
		goto z
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l0)))
	bB = base.F64_div(base.F64_add(cN, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = bB
A:
	bc = base.F64_add(bC, float64(-2.4478915e+06))
	bD = base.F64_add(base.F64_mul(bc, float64(0.22997150421858628)), float64(5.556284436750021))
	bE = float64(6.283185307179586)
	bF = float64(-6.283185307179586)
	bd = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bD, bE)), bF), bD)
	bG = base.F64_add(base.F64_add(base.F64_mul(bc, float64(-0.001944368345221015)), bd), float64(-0.6342598060246725))
	bH = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bG, bE)), bF), bG)
	bI = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	bJ = base.F64_sub(bd, bI)
	F = base.F64_sub(base.F64_add(bJ, bJ), bH)
	b9 = m.G0
	O = b9 - 16
	m.G0 = O
	aU = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if uint32(aU) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(aU) {
		goto C
	}
	ca = Fn27828(m, F, O)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(O)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(O)))
	switch ca&3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	cP = Fn27829(m, ar, aq, 1)
	a = m.M
	y = cP
c:
	m.G0 = O + 16
	bK = base.F64_mul(y, float64(0.022233749341155764))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	cb = m.G0
	P = cb - 16
	m.G0 = P
	aV = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if uint32(aV) <= 1072243195 {
		goto G
	}
	if 2146435072 <= uint32(aV) {
		goto H
	}
	cc = Fn27828(m, G, P)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(P)+8))
	at = *(*float64)(unsafe.Add(a, uint32(P)))
	switch cc&3 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	cU = Fn27829(m, at, as, 1)
	a = m.M
	s = cU
d:
	m.G0 = P + 16
	bL = base.F64_mul(s, float64(0.003242821750205464))
	t = base.F64_add(bH, base.F64_add(base.F64_sub(bK, bL), base.F64_mul(s, float64(-0.00645771823237902))))
	H = base.F64_add(t, t)
	cd = m.G0
	Q = cd - 16
	m.G0 = Q
	aW = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if uint32(aW) <= 1072243195 {
		goto L
	}
	if 2146435072 <= uint32(aW) {
		goto M
	}
	ce = Fn27828(m, H, Q)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	av = *(*float64)(unsafe.Add(a, uint32(Q)))
	switch ce&3 - 1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	cZ = Fn27829(m, av, au, 1)
	a = m.M
	z = cZ
e:
	m.G0 = Q + 16
	cf = m.G0
	R = cf - 16
	m.G0 = R
	aX = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if uint32(aX) <= 1072243195 {
		goto Q
	}
	if 2146435072 <= uint32(aX) {
		goto R
	}
	cg = Fn27828(m, t, R)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(R)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(R)))
	switch cg&3 - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	c4 = Fn27829(m, ax, aw, 1)
	a = m.M
	A = c4
f:
	m.G0 = R + 16
	bM = base.F64_add(base.F64_mul(z, float64(0.0037350045992678655)), base.F64_sub(base.F64_add(base.F64_add(bd, bK), base.F64_mul(A, float64(0.10975677534091541))), bL))
	bN = base.F64_sub(bM, bI)
	I = base.F64_add(bN, bN)
	ch = m.G0
	S = ch - 16
	m.G0 = S
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(I))>>32)) & 2147483647
	if uint32(aY) <= 1072243195 {
		goto V
	}
	if 2146435072 <= uint32(aY) {
		goto W
	}
	ci = Fn27828(m, I, S)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(S)+8))
	az = *(*float64)(unsafe.Add(a, uint32(S)))
	switch ci&3 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	c9 = Fn27829(m, az, ay, 1)
	a = m.M
	B = c9
g:
	m.G0 = S + 16
	bO = base.F64_add(base.F64_mul(bc, float64(-0.0009242199067718253)), float64(5.559050068029439))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	cj = m.G0
	T = cj - 16
	m.G0 = T
	aZ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(J))>>32)) & 2147483647
	if uint32(aZ) <= 1072243195 {
		goto aa
	}
	if 2146435072 <= uint32(aZ) {
		goto ab
	}
	ck = Fn27828(m, J, T)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(T)+8))
	aB = *(*float64)(unsafe.Add(a, uint32(T)))
	switch ck&3 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	de = Fn27829(m, aB, aA, 1)
	a = m.M
	C = de
h:
	m.G0 = T + 16
	bP = base.F64_add(base.F64_mul(C, float64(-0.0027925268031909274)), base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bO, float64(6.283185307179586))), float64(-6.283185307179586)), bO))
	f = base.F64_sub(base.F64_add(bM, base.F64_mul(B, float64(0.011489502465878671))), bP)
	cl = m.G0
	U = cl - 16
	m.G0 = U
	a0 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(a0) <= 1072243195 {
		goto af
	}
	if 2146435072 <= uint32(a0) {
		goto ag
	}
	cm = Fn27828(m, f, U)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(U)+8))
	aD = *(*float64)(unsafe.Add(a, uint32(U)))
	switch cm&3 - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	dj = Fn27829(m, aD, aC, 1)
	a = m.M
	u = dj
i:
	m.G0 = U + 16
	q = base.F64_mul(u, float64(0.9959703679307047))
	cn = m.G0
	V = cn - 16
	m.G0 = V
	a1 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(a1) <= 1072243195 {
		goto ak
	}
	if 2146435072 <= uint32(a1) {
		g = base.F64_sub(f, f)
		goto j
	}
	co = Fn27828(m, f, V)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(V)+8))
	aF = *(*float64)(unsafe.Add(a, uint32(V)))
	switch co&3 - 1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
	}
	do = Fn27827(m, aF, aE)
	a = m.M
	g = do
j:
	m.G0 = V + 16
	if base.F64_eq(g, g)&base.F64_eq(q, q) == 0 {
		goto ao
	}
	b6 = base.I64_reinterpret_f64(g)
	a2 = base.I32_wrap_i64(int64(uint64(b6) >> 32))
	bm = base.I32_wrap_i64(b6)
	if a2-1072693248|bm == 0 {
		goto ap
	}
	bn = int32(uint32(a2)>>30) & 2
	bi = base.I64_reinterpret_f64(q)
	am = bn | base.I32_wrap_i64(int64(uint64(bi)>>63))
	W = base.I32_wrap_i64(int64(uint64(bi)>>32)) & 2147483647
	if W|base.I32_wrap_i64(bi) == 0 {
		goto aq
	}
	an = a2 & 2147483647
	if an|bm == 0 {
		goto ar
	}
	if an != 2146435072 {
		goto as
	}
	if W != 2146435072 {
		goto at
	}
	dt = *(*float64)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[151])))
	h = dt
a:
	c = base.F64_add(bP, h)
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = c
	dw = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = base.F64_mul(u, float64(0.08968292035820834))
	bj = base.I64_reinterpret_f64(l)
	X = base.I32_wrap_i64(int64(uint64(bj)>>32)) & 2147483647
	if 1072693248 <= uint32(X) {
		goto au
	}
	if uint32(X) <= 1071644671 {
		goto av
	}
	bQ = float64(1)
	d = base.F64_mul(base.F64_sub(bQ, base.F64_abs(l)), float64(0.5))
	bR = base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bQ))
	K = base.F64_sqrt(d)
	if 1072640819 <= uint32(X) {
		goto aw
	}
	bT = float64(0.7853981633974483)
	aj = base.F64_reinterpret_i64(base.I64_reinterpret_f64(K) & -4294967296)
	bU = base.F64_div(base.F64_sub(d, base.F64_mul(aj, aj)), base.F64_add(K, aj))
	bf = base.F64_add(base.F64_sub(base.F64_sub(bT, base.F64_add(aj, aj)), base.F64_sub(base.F64_mul(base.F64_add(K, K), bR), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(bU, bU)))), bT)
ax:
	if bj < 0 {
		goto ay
	}
	bV = bf
az:
	bW = bV
aA:
	b = bW
q:
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(dw)&9223372036854775807)) == 0 {
		goto aB
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l0)))
	bX = base.F64_div(base.F64_add(dy, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = bX
aC:
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(cp)
	L = base.F64_div(base.F64_add(bY, float64(-2.451545e+06)), float64(36525))
	i = base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(L, base.F64_mul(L, float64(5.027777777777778e-07))), L), base.F64_add(base.F64_mul(base.F64_mul(L, float64(-1.6666666666666665e-07)), L), base.F64_add(base.F64_mul(L, float64(-0.013004166666666666)), float64(23.439292)))), float64(0.017453292519943295))
	cq = m.G0
	Y = cq - 16
	m.G0 = Y
	a3 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a3) <= 1072243195 {
		goto aD
	}
	if 2146435072 <= uint32(a3) {
		goto aE
	}
	cr = Fn27828(m, i, Y)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(Y)))
	switch cr&3 - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	dA = Fn27829(m, aH, aG, 1)
	a = m.M
	v = dA
k:
	m.G0 = Y + 16
	cs = m.G0
	Z = cs - 16
	m.G0 = Z
	a4 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(a4) <= 1072243195 {
		goto aI
	}
	if 2146435072 <= uint32(a4) {
		goto aJ
	}
	ct = Fn27828(m, b, Z)
	a = m.M
	dF = *(*float64)(unsafe.Add(a, uint32(Z)))
	dG = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	dH = Fn27854(m, dF, dG, ct&1)
	a = m.M
	aI = dH
r:
	m.G0 = Z + 16
	cu = m.G0
	aa = cu - 16
	m.G0 = aa
	a5 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a5) <= 1072243195 {
		goto aK
	}
	if 2146435072 <= uint32(a5) {
		w = base.F64_sub(i, i)
		goto l
	}
	cv = Fn27828(m, i, aa)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(aa)))
	switch cv&3 - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	dJ = Fn27827(m, aK, aJ)
	a = m.M
	w = dJ
l:
	m.G0 = aa + 16
	cw = m.G0
	ab = cw - 16
	m.G0 = ab
	a6 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(a6) <= 1072243195 {
		goto aO
	}
	if 2146435072 <= uint32(a6) {
		goto aP
	}
	cx = Fn27828(m, c, ab)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(ab)))
	switch cx&3 - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	dO = Fn27829(m, aM, aL, 1)
	a = m.M
	x = dO
m:
	m.G0 = ab + 16
	r = base.F64_sub(base.F64_mul(w, x), base.F64_mul(aI, v))
	cy = m.G0
	ac = cy - 16
	m.G0 = ac
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(a7) <= 1072243195 {
		goto aT
	}
	if 2146435072 <= uint32(a7) {
		j = base.F64_sub(c, c)
		goto n
	}
	cz = Fn27828(m, c, ac)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	aO = *(*float64)(unsafe.Add(a, uint32(ac)))
	switch cz&3 - 1 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	dT = Fn27827(m, aO, aN)
	a = m.M
	j = dT
n:
	m.G0 = ac + 16
	if base.F64_eq(j, j)&base.F64_eq(r, r) == 0 {
		goto aX
	}
	b7 = base.I64_reinterpret_f64(j)
	a8 = base.I32_wrap_i64(int64(uint64(b7) >> 32))
	bo = base.I32_wrap_i64(b7)
	if a8-1072693248|bo == 0 {
		goto aY
	}
	bp = int32(uint32(a8)>>30) & 2
	bk = base.I64_reinterpret_f64(r)
	ao = bp | base.I32_wrap_i64(int64(uint64(bk)>>63))
	ad = base.I32_wrap_i64(int64(uint64(bk)>>32)) & 2147483647
	if ad|base.I32_wrap_i64(bk) == 0 {
		goto aZ
	}
	ap = a8 & 2147483647
	if ap|bo == 0 {
		goto a0
	}
	if ap != 2146435072 {
		goto a1
	}
	if ad != 2146435072 {
		goto a2
	}
	dY = *(*float64)(unsafe.Add(a, uint32(ao<<3)+uint32(_consts[151])))
	k = dY
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = k
	cA = m.G0
	ae = cA - 16
	m.G0 = ae
	a9 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(a9) <= 1072243195 {
		goto a3
	}
	if 2146435072 <= uint32(a9) {
		goto a4
	}
	cB = Fn27828(m, b, ae)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(ae)))
	switch cB&3 - 1 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	default:
	}
	d2 = Fn27829(m, aQ, aP, 1)
	a = m.M
	D = d2
o:
	m.G0 = ae + 16
	cC = m.G0
	af = cC - 16
	m.G0 = af
	ba = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(ba) <= 1072243195 {
		goto a8
	}
	if 2146435072 <= uint32(ba) {
		E = base.F64_sub(b, b)
		goto p
	}
	cD = Fn27828(m, b, af)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, uint32(af)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(af)))
	switch cD&3 - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	d7 = Fn27827(m, aS, aR)
	a = m.M
	E = d7
p:
	m.G0 = af + 16
	o = base.F64_add(base.F64_mul(w, D), base.F64_mul(x, base.F64_mul(v, E)))
	bl = base.I64_reinterpret_f64(o)
	ag = base.I32_wrap_i64(int64(uint64(bl)>>32)) & 2147483647
	if 1072693248 <= uint32(ag) {
		goto bc
	}
	if uint32(ag) <= 1071644671 {
		goto bd
	}
	bZ = float64(1)
	e = base.F64_mul(base.F64_sub(bZ, base.F64_abs(o)), float64(0.5))
	b0 = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bZ))
	N = base.F64_sqrt(e)
	if 1072640819 <= uint32(ag) {
		goto be
	}
	b2 = float64(0.7853981633974483)
	al = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & -4294967296)
	b3 = base.F64_div(base.F64_sub(e, base.F64_mul(al, al)), base.F64_add(N, al))
	bh = base.F64_add(base.F64_sub(base.F64_sub(b2, base.F64_add(al, al)), base.F64_sub(base.F64_mul(base.F64_add(N, N), b0), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(b3, b3)))), b2)
bf:
	if bl < 0 {
		goto bg
	}
	b4 = bh
bh:
	b5 = b4
bi:
	aT = b5
s:
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = aT
	goto w
x:
	cF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(cF)&9223372036854775807)) == 0 {
		goto bj
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l0)))
	bq = base.F64_div(base.F64_add(cH, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = bq
bk:
	bs = base.F64_mul(base.F64_add(br, float64(-2.4478915e+06)), float64(0.017202791632524146))
	bt = float64(6.283185307179586)
	bu = float64(-6.283185307179586)
	bv = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bs, bt)), bu), bs), float64(4.87650757829735)), float64(-4.935239984568769))
	bb = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bv, bt)), bu), bv)
	*(*float64)(unsafe.Add(a, uint32(l0+24))) = bb
	ah = bb
bl:
	cI = Fn27830(m, ah)
	a = m.M
	cJ = Fn27852(m, ah)
	a = m.M
	bw = float64(-0.016713)
	bx = base.F64_sub(base.F64_add(base.F64_mul(cJ, bw), ah), bb)
	by = base.F64_sub(ah, base.F64_div(bx, base.F64_add(base.F64_mul(cI, bw), float64(1))))
	if base.F64_gt(base.F64_abs(bx), float64(1e-05)) != 0 {
		ah = by
		goto bl
	}
	cK = Fn27855(m, base.F64_mul(by, float64(0.5)))
	a = m.M
	bz = Fn27824(m, base.F64_mul(cK, float64(1.016855026112798)))
	a = m.M
	bA = base.F64_add(base.F64_add(bz, bz), float64(4.935239984568769))
	*(*float64)(unsafe.Add(a, uint32(l0+16))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bA, float64(6.283185307179586))), float64(-6.283185307179586)), bA)
	goto y
bj:
	cG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	br = cG
	goto bk
z:
	cM = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	bC = cM
	goto A
B:
	if uint32(aU) < 1045430272 {
		y = F
		goto c
	}
	cO = Fn27829(m, F, float64(0), 0)
	a = m.M
	y = cO
	goto c
C:
	y = base.F64_sub(F, F)
	goto c
F:
	cS = Fn27827(m, ar, aq)
	a = m.M
	y = base.F64_neg(cS)
	goto c
E:
	cR = Fn27829(m, ar, aq, 1)
	a = m.M
	y = base.F64_neg(cR)
	goto c
D:
	cQ = Fn27827(m, ar, aq)
	a = m.M
	y = cQ
	goto c
G:
	if uint32(aV) < 1045430272 {
		s = G
		goto d
	}
	cT = Fn27829(m, G, float64(0), 0)
	a = m.M
	s = cT
	goto d
H:
	s = base.F64_sub(G, G)
	goto d
K:
	cX = Fn27827(m, at, as)
	a = m.M
	s = base.F64_neg(cX)
	goto d
J:
	cW = Fn27829(m, at, as, 1)
	a = m.M
	s = base.F64_neg(cW)
	goto d
I:
	cV = Fn27827(m, at, as)
	a = m.M
	s = cV
	goto d
L:
	if uint32(aW) < 1045430272 {
		z = H
		goto e
	}
	cY = Fn27829(m, H, float64(0), 0)
	a = m.M
	z = cY
	goto e
M:
	z = base.F64_sub(H, H)
	goto e
P:
	c2 = Fn27827(m, av, au)
	a = m.M
	z = base.F64_neg(c2)
	goto e
O:
	c1 = Fn27829(m, av, au, 1)
	a = m.M
	z = base.F64_neg(c1)
	goto e
N:
	c0 = Fn27827(m, av, au)
	a = m.M
	z = c0
	goto e
Q:
	if uint32(aX) < 1045430272 {
		A = t
		goto f
	}
	c3 = Fn27829(m, t, float64(0), 0)
	a = m.M
	A = c3
	goto f
R:
	A = base.F64_sub(t, t)
	goto f
U:
	c7 = Fn27827(m, ax, aw)
	a = m.M
	A = base.F64_neg(c7)
	goto f
T:
	c6 = Fn27829(m, ax, aw, 1)
	a = m.M
	A = base.F64_neg(c6)
	goto f
S:
	c5 = Fn27827(m, ax, aw)
	a = m.M
	A = c5
	goto f
V:
	if uint32(aY) < 1045430272 {
		B = I
		goto g
	}
	c8 = Fn27829(m, I, float64(0), 0)
	a = m.M
	B = c8
	goto g
W:
	B = base.F64_sub(I, I)
	goto g
Z:
	dc = Fn27827(m, az, ay)
	a = m.M
	B = base.F64_neg(dc)
	goto g
Y:
	db = Fn27829(m, az, ay, 1)
	a = m.M
	B = base.F64_neg(db)
	goto g
X:
	da = Fn27827(m, az, ay)
	a = m.M
	B = da
	goto g
aa:
	if uint32(aZ) < 1045430272 {
		C = J
		goto h
	}
	dd = Fn27829(m, J, float64(0), 0)
	a = m.M
	C = dd
	goto h
ab:
	C = base.F64_sub(J, J)
	goto h
ae:
	dh = Fn27827(m, aB, aA)
	a = m.M
	C = base.F64_neg(dh)
	goto h
ad:
	dg = Fn27829(m, aB, aA, 1)
	a = m.M
	C = base.F64_neg(dg)
	goto h
ac:
	df = Fn27827(m, aB, aA)
	a = m.M
	C = df
	goto h
af:
	if uint32(a0) < 1045430272 {
		u = f
		goto i
	}
	di = Fn27829(m, f, float64(0), 0)
	a = m.M
	u = di
	goto i
ag:
	u = base.F64_sub(f, f)
	goto i
aj:
	dm = Fn27827(m, aD, aC)
	a = m.M
	u = base.F64_neg(dm)
	goto i
ai:
	dl = Fn27829(m, aD, aC, 1)
	a = m.M
	u = base.F64_neg(dl)
	goto i
ah:
	dk = Fn27827(m, aD, aC)
	a = m.M
	u = dk
	goto i
ak:
	if uint32(a1) < 1044816030 {
		g = float64(1)
		goto j
	}
	dn = Fn27827(m, f, float64(0))
	a = m.M
	g = dn
	goto j
an:
	dr = Fn27829(m, aF, aE, 1)
	a = m.M
	g = dr
	goto j
am:
	dq = Fn27827(m, aF, aE)
	a = m.M
	g = base.F64_neg(dq)
	goto j
al:
	dp = Fn27829(m, aF, aE, 1)
	a = m.M
	g = base.F64_neg(dp)
	goto j
ao:
	h = base.F64_add(q, g)
	goto a
ap:
	ds = Fn27824(m, q)
	a = m.M
	h = ds
	goto a
t:
	h = be
	goto a
at:
	dv = *(*float64)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[152])))
	be = dv
	goto t
as:
	if base.B2i32(W != 2146435072)&base.B2i32(uint32(W) <= uint32(an+67108864)) == 0 {
		goto bm
	}
	if bn != 0 {
		goto bn
	}
bo:
	du = Fn27824(m, base.F64_abs(base.F64_div(q, g)))
	a = m.M
	ai = du
bp:
	switch am - 1 {
	case 0:
		goto bq
	case 1:
		goto br
	case 2:
		goto bs
	default:
		be = ai
		goto t
	}
bt:
	h = float64(-3.141592653589793)
	goto a
bu:
	h = float64(3.141592653589793)
	goto a
aq:
	switch am - 2 {
	case 0:
		goto bu
	case 1:
		goto bt
	default:
		be = q
		goto t
	}
ar:
	h = base.F64_copysign(float64(1.5707963267948966), q)
	goto a
bm:
	h = base.F64_copysign(float64(1.5707963267948966), q)
	goto a
bn:
	if uint32(W+67108864) < uint32(an) {
		ai = float64(0)
		goto bp
	}
	goto bo
bs:
	h = base.F64_add(base.F64_add(ai, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
br:
	h = base.F64_sub(float64(3.141592653589793), base.F64_add(ai, float64(-1.2246467991473532e-16)))
	goto a
bq:
	h = base.F64_neg(ai)
	goto a
au:
	if base.I32_wrap_i64(bj)|(X-1072693248) != 0 {
		b = base.F64_div(float64(0), base.F64_sub(l, l))
		goto q
	}
	b = base.F64_add(base.F64_mul(l, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto q
av:
	if uint32(X+-1048576) < 1044381696 {
		bW = l
		goto aA
	}
	n = base.F64_mul(l, l)
	b = base.F64_add(base.F64_mul(l, base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l)
	goto q
aw:
	bS = base.F64_add(base.F64_mul(K, bR), K)
	bf = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(bS, bS), float64(-6.123233995736766e-17)))
	goto ax
ay:
	bV = base.F64_neg(bf)
	goto az
aB:
	dx = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	bY = dx
	goto aC
aD:
	if uint32(a3) < 1045430272 {
		v = i
		goto k
	}
	dz = Fn27829(m, i, float64(0), 0)
	a = m.M
	v = dz
	goto k
aE:
	v = base.F64_sub(i, i)
	goto k
aH:
	dD = Fn27827(m, aH, aG)
	a = m.M
	v = base.F64_neg(dD)
	goto k
aG:
	dC = Fn27829(m, aH, aG, 1)
	a = m.M
	v = base.F64_neg(dC)
	goto k
aF:
	dB = Fn27827(m, aH, aG)
	a = m.M
	v = dB
	goto k
aI:
	if uint32(a4) < 1044381696 {
		aI = b
		goto r
	}
	dE = Fn27854(m, b, float64(0), 0)
	a = m.M
	aI = dE
	goto r
aJ:
	aI = base.F64_sub(b, b)
	goto r
aK:
	if uint32(a5) < 1044816030 {
		w = float64(1)
		goto l
	}
	dI = Fn27827(m, i, float64(0))
	a = m.M
	w = dI
	goto l
aN:
	dM = Fn27829(m, aK, aJ, 1)
	a = m.M
	w = dM
	goto l
aM:
	dL = Fn27827(m, aK, aJ)
	a = m.M
	w = base.F64_neg(dL)
	goto l
aL:
	dK = Fn27829(m, aK, aJ, 1)
	a = m.M
	w = base.F64_neg(dK)
	goto l
aO:
	if uint32(a6) < 1045430272 {
		x = c
		goto m
	}
	dN = Fn27829(m, c, float64(0), 0)
	a = m.M
	x = dN
	goto m
aP:
	x = base.F64_sub(c, c)
	goto m
aS:
	dR = Fn27827(m, aM, aL)
	a = m.M
	x = base.F64_neg(dR)
	goto m
aR:
	dQ = Fn27829(m, aM, aL, 1)
	a = m.M
	x = base.F64_neg(dQ)
	goto m
aQ:
	dP = Fn27827(m, aM, aL)
	a = m.M
	x = dP
	goto m
aT:
	if uint32(a7) < 1044816030 {
		j = float64(1)
		goto n
	}
	dS = Fn27827(m, c, float64(0))
	a = m.M
	j = dS
	goto n
aW:
	dW = Fn27829(m, aO, aN, 1)
	a = m.M
	j = dW
	goto n
aV:
	dV = Fn27827(m, aO, aN)
	a = m.M
	j = base.F64_neg(dV)
	goto n
aU:
	dU = Fn27829(m, aO, aN, 1)
	a = m.M
	j = base.F64_neg(dU)
	goto n
aX:
	k = base.F64_add(r, j)
	goto b
aY:
	dX = Fn27824(m, r)
	a = m.M
	k = dX
	goto b
u:
	k = bg
	goto b
a2:
	d0 = *(*float64)(unsafe.Add(a, uint32(ao<<3)+uint32(_consts[152])))
	bg = d0
	goto u
a1:
	if base.B2i32(ad != 2146435072)&base.B2i32(uint32(ad) <= uint32(ap+67108864)) == 0 {
		goto bv
	}
	if bp != 0 {
		goto bw
	}
bx:
	dZ = Fn27824(m, base.F64_abs(base.F64_div(r, j)))
	a = m.M
	ak = dZ
by:
	switch ao - 1 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
		bg = ak
		goto u
	}
bC:
	k = float64(-3.141592653589793)
	goto b
bD:
	k = float64(3.141592653589793)
	goto b
aZ:
	switch ao - 2 {
	case 0:
		goto bD
	case 1:
		goto bC
	default:
		bg = r
		goto u
	}
a0:
	k = base.F64_copysign(float64(1.5707963267948966), r)
	goto b
bv:
	k = base.F64_copysign(float64(1.5707963267948966), r)
	goto b
bw:
	if uint32(ad+67108864) < uint32(ap) {
		ak = float64(0)
		goto by
	}
	goto bx
bB:
	k = base.F64_add(base.F64_add(ak, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
bA:
	k = base.F64_sub(float64(3.141592653589793), base.F64_add(ak, float64(-1.2246467991473532e-16)))
	goto b
bz:
	k = base.F64_neg(ak)
	goto b
a3:
	if uint32(a9) < 1045430272 {
		D = b
		goto o
	}
	d1 = Fn27829(m, b, float64(0), 0)
	a = m.M
	D = d1
	goto o
a4:
	D = base.F64_sub(b, b)
	goto o
a7:
	d5 = Fn27827(m, aQ, aP)
	a = m.M
	D = base.F64_neg(d5)
	goto o
a6:
	d4 = Fn27829(m, aQ, aP, 1)
	a = m.M
	D = base.F64_neg(d4)
	goto o
a5:
	d3 = Fn27827(m, aQ, aP)
	a = m.M
	D = d3
	goto o
a8:
	if uint32(ba) < 1044816030 {
		E = float64(1)
		goto p
	}
	d6 = Fn27827(m, b, float64(0))
	a = m.M
	E = d6
	goto p
bb:
	ea = Fn27829(m, aS, aR, 1)
	a = m.M
	E = ea
	goto p
ba:
	d9 = Fn27827(m, aS, aR)
	a = m.M
	E = base.F64_neg(d9)
	goto p
a9:
	d8 = Fn27829(m, aS, aR, 1)
	a = m.M
	E = base.F64_neg(d8)
	goto p
bc:
	if base.I32_wrap_i64(bl)|(ag-1072693248) != 0 {
		aT = base.F64_div(float64(0), base.F64_sub(o, o))
		goto s
	}
	aT = base.F64_add(base.F64_mul(o, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto s
bd:
	if uint32(ag+-1048576) < 1044381696 {
		b5 = o
		goto bi
	}
	p = base.F64_mul(o, o)
	aT = base.F64_add(base.F64_mul(o, base.F64_div(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), o)
	goto s
be:
	b1 = base.F64_add(base.F64_mul(N, b0), N)
	bh = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(b1, b1), float64(-6.123233995736766e-17)))
	goto bf
bg:
	b4 = base.F64_neg(bh)
	goto bh
}
func Fn24834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, W, b, X, Y, A, B, C, D, Z, j, g, aa, e, ab, p int32
	var ac, k, ad, ae, af, ag, E, F, ah, ai, G, aj, H, c, ak, al int32
	var am, I, an, ao, ap, aq, J, h, ar, q, r, K, as, l, at, s int32
	var n, t, L, N, O, o, au, P, av, Q, aw, R, ax, S, T, ay int32
	var u, az, aA, aB, aC, aD, aE, v, aF, aG, aH, d, aI, U, aJ, w int32
	var aK, aL, x, V, f int32
	var y, z, aM, aN, aO, aP, aQ, aR, aS int64
	_ = ad
	i = 0
	W = m.G0
	b = W - 464
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < X {
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if A < 0 {
		goto h
	}
	B = A >> 5
i:
	if 124 <= B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 48
	C = b + 44
	D = 128
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto k
	}
	g = j >> 5
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa <= 0 {
		goto m
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < af {
		f = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < 0 {
		goto n
	}
	F = E >> 5
o:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(b+48+F<<1))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = Fn26376(m, ai, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if G == 0 {
		goto p
	}
	x = G
q:
	if x != 23940004 {
		goto r
	}
	V = 0
s:
	f = V
a:
	m.G0 = b + 464
	return f
h:
	B = Y
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = i
	goto a
k:
	g = Z
	goto l
m:
	if j&1 != 0 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e != 0 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
u:
	if g <= 0 {
		k = e
		goto c
	}
	if D < g {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&2 != 0 {
		goto v
	}
	p = ab
w:
	if p == e {
		k = e
		goto c
	}
	Fn26902(m, e, p, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	k = ac
c:
	ad = Fn26906(m, k, D, g, l2)
	a = m.M
	goto d
v:
	p = l1 + 6
	goto w
n:
	F = ag
	goto o
e:
	f = v
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
b:
	return 0
p:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940288
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	c = b + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < ak {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(I) <= 31 {
		goto z
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = base.I32_extend16_s(I)
	if J < 0 {
		goto A
	}
	h = J >> 5
B:
	if uint32(h-124) <= 4294967165 {
		goto C
	}
	q = 0
	r = b + 320 | 5
	K = 124
	as = m.G0
	l = as - 16
	m.G0 = l
	if r == 0 {
		Q = q
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if s < 0 {
		goto E
	}
	n = s >> 5
F:
	if q < n {
		goto G
	}
	t = n
H:
	L = n - t
	if h < L {
		goto I
	}
	N = L
J:
	O = 0
	if O <= h {
		goto K
	}
	o = O
L:
	if o <= K {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	av = Fn26907(m, r, K, o, l+12)
	a = m.M
	Q = av
D:
	m.G0 = l + 16
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+b+325))) = uint8(aw)
f:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = R
	Fn26790(m, am, b+320, b+12, b+460)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if S <= 0 {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay != 23940666 {
		u = T
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = T
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az == 23940666 {
		goto Q
	}
R:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == 23940666 {
		goto S
	}
T:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aB == 23940666 {
		goto U
	}
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC == 23940666 {
		goto W
	}
X:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aD == 23940666 {
		goto Y
	}
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 23940666 {
		goto aa
	}
ab:
	v = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < aF {
		goto e
	}
	aG = Fn25330(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aO = *(*int64)(unsafe.Add(a, uint32(b+32)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(b+40))))
	if aM|aN|(aO|aP) == 0 {
		goto ac
	}
	d = Fn25405(m, 32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if d == 0 {
		goto x
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(U)
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(U)
	w = d
ad:
	Fn26378(m, u, aG, w, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aL {
		f = v
		goto a
	}
	x = w
	goto q
y:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = al
	goto g
z:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(an)
	goto f
A:
	h = aq
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(ar)
	goto f
E:
	n = at
	goto F
G:
	t = q
	goto H
I:
	N = h
	goto J
K:
	o = N
	goto L
M:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s&2 != 0 {
		goto ae
	}
	P = au
af:
	Fn26399(m, t<<1+P, r, o)
	a = m.M
	goto N
ae:
	P = l1 + 6
	goto af
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto ab
ac:
	w = 23940004
	goto ad
r:
	V = x
	goto s
}
func Fn26482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, I, J, K, g, f, s, t, j, k, L, u, N, v, O, w int32
	var P, x, h, l, i, n, Q, b, c, y, z, A, B, o, R, C int32
	var D, p, q, S, E, T, F, U, V, G, d, H, W, e, X, Y int32
	r = l0 + l1 + 52
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I == 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 <= 4095 {
		goto f
	}
	C = f + 16
	if g < C {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	if f < 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 2
	d = V + f<<(uint(G)%32)
	H = l1 << (uint(G) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(H+W)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y+H))) = f
b:
	return f
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J+l1<<2)))
	return K
f:
	s = f - -64
	if g < s {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if f < 0 {
		goto b
	}
	w = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = P
	h = l1&-4 + 52
	l = f
	i = l1 << (uint(w) % 32) & -16
	n = f << (uint(w) % 32)
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Q + n
	c = *(*int32)(unsafe.Add(a, uint32(x+i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b+60))) = c
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c
	y = 52
	*(*int32)(unsafe.Add(a, uint32(b+y))) = c
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c
	*(*int32)(unsafe.Add(a, uint32(b+44))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	*(*int32)(unsafe.Add(a, uint32(b+36))) = c
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	z = 16
	*(*int32)(unsafe.Add(a, uint32(b+z))) = c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b+A))) = c
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(B)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o+i))) = l
	if h-y < l1|3 {
		x = o
		h = h + B
		l = l + z
		i = i + A
		n = n - -64
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+l1<<2)))
	return R
i:
	t = 131072
	if g < t {
		j = t
		goto c
	}
	if uint32(g) <= 1114111 {
		j = 1114112
		goto c
	}
	return -1
c:
	k = Fn25405(m, j<<2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = N << 2
	if v != 0 {
		goto m
	}
n:
	Fn25407(m, u)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
		goto j
	}
a:
	return 0
l:
	return -1
m:
	base.MemoryCopy(m, k, u, v)
	goto n
g:
	D = 131072
	if g < D {
		p = D
		goto d
	}
	if uint32(g) <= 1114111 {
		p = 1114112
		goto d
	}
	return -1
d:
	q = Fn25405(m, p<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = T << 2
	if F != 0 {
		goto p
	}
q:
	Fn25407(m, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	goto h
o:
	return -1
p:
	base.MemoryCopy(m, q, E, F)
	goto q
}
func Fn26707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, f, d, I, p, J, K, L, N, O, P, Q, R, S int32
	var q, T, U, r, V, s, W, X, Y, t, Z, e, aa, ab, ac, c int32
	var u, ad, v, h, i, ae, af, w, ag, j, x, g, ah, y, ai, z int32
	var aj, A, ak, k, l, n, al, am, B, C, D, E, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, F, ax, o, ay int32
	var az int64
	G = m.G0
	b = G - 32
	m.G0 = b
	if l2 < -1 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l2 == -1 {
		goto f
	}
	f = l2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn26160(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p != 117 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if L != 116 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if N != 102 {
		goto b
	}
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	switch O - 45 {
	case 0:
		goto j
	default:
	case 11:
		goto k
	}
b:
	q = b + 28
	T = *(*int32)(unsafe.Add(a, _consts[155]))
	if T != 0 {
		goto l
	}
m:
	s = Fn26126(m, 0, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 < X {
		goto n
	}
	t = s
o:
	e = t
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < aa {
		goto q
	}
	ac = m.G0
	c = ac - 16
	m.G0 = c
	u = b + 28
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < ad {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	v = 29
	if f <= v {
		goto r
	}
	h = int32(uint32(f)>>2) + f
s:
	i = 0
	ae = Fn26635(m, l0, h, h, i, i, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto t
	}
u:
	Fn26629(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < aq {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, _consts[155]))
	if as == 0 {
		goto x
	}
	o = e
y:
	if o != 0 {
		goto z
	}
c:
	m.G0 = b + 32
	return
f:
	H = Fn27955(m, l1)
	a = m.M
	f = H
	goto g
a:
	return
h:
	if p != 85 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J != 84 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if K == 70 {
		goto i
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	az = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn26650(m, l0, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R != 0 {
		goto b
	}
	goto e
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P != 56 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if Q != 0 {
		goto b
	}
	goto e
A:
	*(*int32)(unsafe.Add(a, _consts[155])) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn27779(m, Z)
	a = m.M
	e = r
	goto p
l:
	Fn26494(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if r != 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn27779(m, V)
	a = m.M
	goto m
n:
	Fn26128(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	goto o
q:
	Fn26629(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
r:
	h = v
	goto s
t:
	w = l1 + f
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	x = j & 2
	if x != 0 {
		goto C
	}
	g = ag
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < 0 {
		goto E
	}
	y = j >> 5
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + y<<1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto G
	}
	z = ai
H:
	Fn26135(m, e, c+8, g+z<<1, c+12, w, c+4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = (ak - g) >> 1
	if k <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	l = A | -32
J:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 15 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = base.I32_extend16_s(l)
	if B < 0 {
		goto L
	}
	C = B >> 5
M:
	D = (w-al)<<1 + C
	E = 0
	an = Fn26635(m, l0, D, D, 1, E, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto B
	}
	goto u
C:
	g = l0 + 6
	goto D
E:
	y = ah
	goto F
G:
	z = 29
	goto H
I:
	l = A&31 | k<<5
	goto J
K:
	if n <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	goto d
L:
	C = am
	goto M
v:
	Fn26629(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
x:
	if e != 0 {
		goto N
	}
O:
	Fn26125(m, 21, 17882)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn26494(m, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[155]))
	if aw == 0 {
		goto P
	}
	F = e
Q:
	ax = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn27779(m, ax)
	a = m.M
	o = F
	goto y
N:
	Fn26133(m, e, 0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[155])) = e
	F = 0
	goto Q
z:
	Fn26128(m, o)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, V, d, e, W, f, g, X, h, i, Y, j, k, Z, l int32
	var n, aa, o, p, ab, q, r, ac, s, t, ad, u, v, ae, w, x int32
	var af, y, z, ag, A, B, ah, C, D, ai, E, F, aj, G, H, ak int32
	var I, J, al, am, K, L, an, N, O, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, P, Q int32
	var R, S, T, U int32
	var aJ, aK, aL, aM, aN int64
	b = 40
	c = l1 + b
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 4
	e = l1 + d
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 44
	g = l1 + f
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 8
	i = l1 + h
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 48
	k = l1 + j
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 12
	n = l1 + l
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 52
	p = l1 + o
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 16
	r = l1 + q
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 56
	t = l1 + s
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 20
	v = l1 + u
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 60
	x = l1 + w
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 24
	z = l1 + y
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = -64
	B = l1 - A
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 28
	D = l1 + C
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 68
	F = l1 + E
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 32
	H = l1 + G
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 72
	J = l1 + I
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = 36
	L = l1 + K
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 76
	O = l1 + N
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l0+K))) = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0+G))) = ak + al
	*(*int32)(unsafe.Add(a, uint32(l0+C))) = ai + aj
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = ag + ah
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = ae + af
	*(*int32)(unsafe.Add(a, uint32(l0+q))) = ac + ad
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = aa + ab
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = W + X
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + am
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(l0+N))) = aH - aI
	*(*int32)(unsafe.Add(a, uint32(l0+I))) = aF - aE
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = aD - aC
	*(*int32)(unsafe.Add(a, uint32(l0-A))) = aB - aA
	*(*int32)(unsafe.Add(a, uint32(l0+w))) = az - ay
	*(*int32)(unsafe.Add(a, uint32(l0+s))) = ax - aw
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = av - au
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = at - as
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = ar - aq
	*(*int32)(unsafe.Add(a, uint32(l0+b))) = ap - aG
	P = 80
	aJ = *(*int64)(unsafe.Add(a, uint32(l1+P)))
	*(*int64)(unsafe.Add(a, uint32(l0+P))) = aJ
	Q = 88
	aK = *(*int64)(unsafe.Add(a, uint32(l1+Q)))
	*(*int64)(unsafe.Add(a, uint32(l0+Q))) = aK
	R = 96
	aL = *(*int64)(unsafe.Add(a, uint32(l1+R)))
	*(*int64)(unsafe.Add(a, uint32(l0+R))) = aL
	S = 104
	aM = *(*int64)(unsafe.Add(a, uint32(l1+S)))
	*(*int64)(unsafe.Add(a, uint32(l0+S))) = aM
	T = 112
	aN = *(*int64)(unsafe.Add(a, uint32(l1+T)))
	*(*int64)(unsafe.Add(a, uint32(l0+T))) = aN
	U = 120
	Fn27416(m, l0+U, l1+U, 24422944)
	a = m.M
	return
}
func Fn27624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var y, r, as, bV, at, bW, bX, au, av, aw, I, ax, ay, J, bY, az int64
	var bZ, aA, b0, aB, b1, aC, aD, T, aE, U, aF, b2, aG, b3, b4, V int64
	var e int64
	var b5, g, b6, z, aH, b7, b8, aI, b9, ca, cb, A, aJ, cc, cd, aK int32
	var ce, cf, W, X, cg, ch, aL, h, s, k, K, ci, cj, Y, aM, aN int32
	var aO, ck, Z, cl, aa, aP, aQ, cm, cn, ab, aR, aS, aT, co, cp, aU int32
	var t, w, x, ac, aV, aW, u, aX, aY, aZ, a0, a1, cq, L, B, f int32
	var cr, C, cs, D, ct, E, F, cu, a2, cv, N, cw, cx, cy, cz, a3 int32
	var cA, O, cB, cC, cD, cE, a4, cF, P, cG, cH, cI, cJ, a5, cK, Q int32
	var cL, cM, cN, cO, a6, a7, a8, v, a9, ba, bb, bc, bd, cP, cQ, cR int32
	var cS, cT, be, b, c, d, cU, bf, cV, bg, cW, bh, cX, bi, cY, bj int32
	var cZ, bk, c0, bl, c1, bm, c2, bn, c3, bo, c4, bp, c5, bq, c6, br int32
	var c7, bs, c8, bt, c9, bu, da, bv, db, bw, dc, bx, dd, ad, R, ae int32
	var i, by, af, de, n, l, df, j, bz, dg, dh, bA, di, dj, bB, dk int32
	var dl, bC, dm, dn, bD, do, dp, bE, dq, dr, bF, bG, ds, dt, bH, bI int32
	var ag, o, p, S, du, dv, ah, dw, bJ, dx, ai, dy, dz, aj, dA, dB int32
	var ak, dC, dD, al, dE, dF, am, dG, dH, q, an, dI, ao, bK, dJ, dK int32
	var G, bL, dL, dM, bM, bN, bO, dN, bP, ap, bQ, dO, bR, aq, bS, ar int32
	var dP, dQ, dR, dS, H, bT, dT, dU, bU, dV, dW int32
	y = 0
	b5 = m.G0
	g = b5 - 112
	m.G0 = g
	switch l4 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		e = y
		goto a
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
	default:
	case 14:
		goto w
	}
	b4 = Fn27643(m, l0, l2, l3, l4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto d
	}
	e = b4
a:
	m.G0 = g + 112
	return e
f:
	e = -1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = V
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = dW
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA | 236
	e = 0
	goto a
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	e = b3
	goto a
u:
	if uint64(l3) <= 15 {
		goto x
	}
	if l2 == 0 {
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dQ = Fn27653(m, l0, b2, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto d
	}
	if 0 <= dQ {
		goto y
	}
z:
	H = l1 + 8
	if l0 == 0 {
		goto A
	}
	bT = Fn27625(m, l0)
	a = m.M
	if H == 0 {
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = dU
B:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bU
h:
	e = -1
	goto a
w:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aD < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g+40))) = -1
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 81604378639
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 42949672969
	bN = 16
	bO = g + bN
	dN = m.G0
	bP = dN - bN
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bO
	ap = bO
	T = int64(1) << (uint(base.I64_extend_i32_u(int32(8))) % 64)
D:
	bQ = ap + 4
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bQ
	aE = int64(*(*int32)(unsafe.Add(a, uint32(ap))))
	if 0 <= aE {
		ap = bQ
		T = T | int64(1)<<(uint(aE)%64)
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	dO = m.G0
	bR = dO - 16
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = g
	aq = g
	U = int64(1) << (uint(base.I64_extend_i32_u(int32(5))) % 64)
E:
	bS = aq + 4
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bS
	aF = int64(*(*int32)(unsafe.Add(a, uint32(aq))))
	if 0 <= aF {
		aq = bS
		U = U | int64(1)<<(uint(aF)%64)
		goto E
	}
	e = U | aD&(T^-1)
	goto a
t:
	Fn27978(m, l1)
	a = m.M
	e = y
	goto a
s:
	bK = l1 + 8
	if 8 <= uint64(l3) {
		goto F
	}
	aC = -1
G:
	e = aC
	goto a
r:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dI == 0 {
		e = y
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aA&4 == 0 {
		goto H
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aB == b1 {
		V = aB
		goto g
	}
	ao = l1 + 8
	if ao != 0 {
		goto I
	}
J:
	e = -1
	goto a
q:
	r = Fn27651(m, l0, l2, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	if r < 0 {
		goto K
	}
	if r == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cg != 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if uint64(au) < uint64(av) {
		goto b
	}
	aw = au - av
	if uint64(r) <= uint64(aw) {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = aw
	aL = ch
M:
	h = l2 + base.I32_wrap_i64(I)
	ax = 4294967295
	ay = r - I
	if uint64(ax) <= uint64(ay) {
		goto N
	}
	J = ay
O:
	s = base.I32_wrap_i64(J)
	k = 0
	if h == k {
		goto P
	}
	K = aL ^ -1
	if 23 <= uint32(s) {
		goto Q
	}
	ad = h
	R = s
	ae = K
R:
	if 8 <= uint32(R) {
		goto S
	}
	o = ad
	p = R
	S = ae
T:
	if p == 0 {
		q = S
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dv = *(*int32)(unsafe.Add(a, uint32((du^S)&255<<2)+uint32(_consts[157])))
	ah = dv ^ int32(uint32(S)>>8)
	if p == 1 {
		q = ah
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bJ = 2
	dx = *(*int32)(unsafe.Add(a, uint32((dw^ah)&255<<(uint(bJ)%32))+uint32(_consts[157])))
	ai = dx ^ int32(uint32(ah)>>8)
	if p == bJ {
		q = ai
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dz = *(*int32)(unsafe.Add(a, uint32((dy^ai)&255<<2)+uint32(_consts[157])))
	aj = dz ^ int32(uint32(ai)>>8)
	if p == 3 {
		q = aj
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	dB = *(*int32)(unsafe.Add(a, uint32((dA^aj)&255<<2)+uint32(_consts[157])))
	ak = dB ^ int32(uint32(aj)>>8)
	if p == 4 {
		q = ak
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dD = *(*int32)(unsafe.Add(a, uint32((dC^ak)&255<<2)+uint32(_consts[157])))
	al = dD ^ int32(uint32(ak)>>8)
	if p == 5 {
		q = al
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	dF = *(*int32)(unsafe.Add(a, uint32((dE^al)&255<<2)+uint32(_consts[157])))
	am = dF ^ int32(uint32(al)>>8)
	if p == 6 {
		q = am
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	dH = *(*int32)(unsafe.Add(a, uint32((dG^am)&255<<2)+uint32(_consts[157])))
	q = dH ^ int32(uint32(am)>>8)
c:
	an = q ^ -1
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bY + J
	az = I + J
	if uint64(az) < uint64(r) {
		I = az
		aL = an
		goto M
	}
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = bZ + r
	e = r
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	e = y
	goto a
d:
	return 0
K:
	z = l1 + 8
	if l0 == 0 {
		goto V
	}
	aH = Fn27625(m, l0)
	a = m.M
	if z == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = b8
W:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aI
i:
	e = -1
	goto a
V:
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 18
	aI = 0
	goto W
L:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if as != bV {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b9 == 0 {
		goto b
	}
	ca = Fn27656(m, l0, g+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	if ca < 0 {
		goto X
	}
	at = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if at&32 == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ce == cf {
		goto j
	}
	W = l1 + 8
	if W != 0 {
		goto Y
	}
Z:
	goto f
X:
	A = l1 + 8
	if l0 == 0 {
		goto aa
	}
	aJ = Fn27625(m, l0)
	a = m.M
	if A == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = cd
ab:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aK
k:
	e = -1
	goto a
aa:
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 18
	aK = 0
	goto ab
j:
	if at&4 == 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(g)+72))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if bW == bX {
		goto b
	}
	X = l1 + 8
	if X != 0 {
		goto ac
	}
ad:
	e = -1
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 7
	goto Z
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 2147483411
	*(*int32)(unsafe.Add(a, uint32(X))) = 21
	goto ad
N:
	J = ax
	goto O
P:
	an = 0
	goto U
Q:
	if h&3 == 0 {
		t = h
		w = s
		x = K
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^K)&255<<2)+uint32(_consts[157])))
	Y = cj ^ int32(uint32(K)>>8)
	aM = 1
	aN = h + aM
	aO = s - aM
	if aO == 0 {
		goto l
	}
	if aN&3 == 0 {
		goto l
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	Z = 2
	cl = *(*int32)(unsafe.Add(a, uint32((ck^Y)&255<<(uint(Z)%32))+uint32(_consts[157])))
	aa = cl ^ int32(uint32(Y)>>8)
	aP = h + Z
	aQ = s - Z
	if aQ == 0 {
		goto m
	}
	if aP&3 == 0 {
		goto m
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^aa)&255<<2)+uint32(_consts[157])))
	ab = cn ^ int32(uint32(aa)>>8)
	aR = 3
	aS = h + aR
	aT = s - aR
	if aT == 0 {
		goto n
	}
	if aS&3 == 0 {
		goto n
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^ab)&255<<2)+uint32(_consts[157])))
	aU = 4
	t = h + aU
	w = s - aU
	x = cp ^ int32(uint32(ab)>>8)
e:
	ac = base.I32_div_u_s(w, int32(20))
	aV = ac - 1
	if aV == 0 {
		goto ae
	}
	aW = x
	u = t
	aX = k
	aY = k
	aZ = k
	a0 = k
	a1 = aV
af:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	L = cq ^ aW
	B = 22
	f = 1020
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(B)%32))&f)+uint32(_consts[158])))
	C = 14
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(C)%32))&f)+uint32(_consts[159])))
	D = 6
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(D)%32))&f)+uint32(_consts[160])))
	E = 255
	F = 2
	cu = *(*int32)(unsafe.Add(a, uint32(L&E<<(uint(F)%32))+uint32(_consts[161])))
	a2 = cr ^ (cs ^ (ct ^ cu))
	cv = *(*int32)(unsafe.Add(a, uint32(u+16)))
	N = cv ^ a0
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(B)%32))&f)+uint32(_consts[158])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(C)%32))&f)+uint32(_consts[159])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(D)%32))&f)+uint32(_consts[160])))
	cz = *(*int32)(unsafe.Add(a, uint32(N&E<<(uint(F)%32))+uint32(_consts[161])))
	a3 = cw ^ (cx ^ (cy ^ cz))
	cA = *(*int32)(unsafe.Add(a, uint32(u+12)))
	O = cA ^ aZ
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(B)%32))&f)+uint32(_consts[158])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(C)%32))&f)+uint32(_consts[159])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(D)%32))&f)+uint32(_consts[160])))
	cE = *(*int32)(unsafe.Add(a, uint32(O&E<<(uint(F)%32))+uint32(_consts[161])))
	a4 = cB ^ (cC ^ (cD ^ cE))
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	P = cF ^ aX
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(B)%32))&f)+uint32(_consts[158])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(C)%32))&f)+uint32(_consts[159])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(D)%32))&f)+uint32(_consts[160])))
	cJ = *(*int32)(unsafe.Add(a, uint32(P&E<<(uint(F)%32))+uint32(_consts[161])))
	a5 = cG ^ (cH ^ (cI ^ cJ))
	cK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Q = cK ^ aY
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(B)%32))&f)+uint32(_consts[158])))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(C)%32))&f)+uint32(_consts[159])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(D)%32))&f)+uint32(_consts[160])))
	cO = *(*int32)(unsafe.Add(a, uint32(Q&E<<(uint(F)%32))+uint32(_consts[161])))
	a6 = cL ^ (cM ^ (cN ^ cO))
	a7 = a1 - 1
	if a7 != 0 {
		aW = a2
		u = u + 20
		aX = a5
		aY = a6
		aZ = a4
		a0 = a3
		a1 = a7
		goto af
	}
	a8 = 20
	v = t + ac*a8 - a8
	a9 = a2
	ba = a5
	bb = a6
	bc = a4
	bd = a3
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	be = cT ^ a9
	b = 8
	c = 255
	d = 2
	cU = *(*int32)(unsafe.Add(a, uint32(be&c<<(uint(d)%32))+uint32(_consts[157])))
	bf = int32(uint32(be)>>(uint(b)%32)) ^ cU
	cV = *(*int32)(unsafe.Add(a, uint32(bf&c<<(uint(d)%32))+uint32(_consts[157])))
	bg = int32(uint32(bf)>>(uint(b)%32)) ^ cV
	cW = *(*int32)(unsafe.Add(a, uint32(bg&c<<(uint(d)%32))+uint32(_consts[157])))
	bh = int32(uint32(bg)>>(uint(b)%32)) ^ cW
	cX = *(*int32)(unsafe.Add(a, uint32(bh&c<<(uint(d)%32))+uint32(_consts[157])))
	bi = cS ^ (cX ^ bb) ^ int32(uint32(bh)>>(uint(b)%32))
	cY = *(*int32)(unsafe.Add(a, uint32(bi&c<<(uint(d)%32))+uint32(_consts[157])))
	bj = int32(uint32(bi)>>(uint(b)%32)) ^ cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bj&c<<(uint(d)%32))+uint32(_consts[157])))
	bk = int32(uint32(bj)>>(uint(b)%32)) ^ cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bk&c<<(uint(d)%32))+uint32(_consts[157])))
	bl = int32(uint32(bk)>>(uint(b)%32)) ^ c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bl&c<<(uint(d)%32))+uint32(_consts[157])))
	bm = cR ^ (c1 ^ ba) ^ int32(uint32(bl)>>(uint(b)%32))
	c2 = *(*int32)(unsafe.Add(a, uint32(bm&c<<(uint(d)%32))+uint32(_consts[157])))
	bn = int32(uint32(bm)>>(uint(b)%32)) ^ c2
	c3 = *(*int32)(unsafe.Add(a, uint32(bn&c<<(uint(d)%32))+uint32(_consts[157])))
	bo = int32(uint32(bn)>>(uint(b)%32)) ^ c3
	c4 = *(*int32)(unsafe.Add(a, uint32(bo&c<<(uint(d)%32))+uint32(_consts[157])))
	bp = int32(uint32(bo)>>(uint(b)%32)) ^ c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bp&c<<(uint(d)%32))+uint32(_consts[157])))
	bq = cQ ^ (c5 ^ bc) ^ int32(uint32(bp)>>(uint(b)%32))
	c6 = *(*int32)(unsafe.Add(a, uint32(bq&c<<(uint(d)%32))+uint32(_consts[157])))
	br = int32(uint32(bq)>>(uint(b)%32)) ^ c6
	c7 = *(*int32)(unsafe.Add(a, uint32(br&c<<(uint(d)%32))+uint32(_consts[157])))
	bs = int32(uint32(br)>>(uint(b)%32)) ^ c7
	c8 = *(*int32)(unsafe.Add(a, uint32(bs&c<<(uint(d)%32))+uint32(_consts[157])))
	bt = int32(uint32(bs)>>(uint(b)%32)) ^ c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bt&c<<(uint(d)%32))+uint32(_consts[157])))
	bu = cP ^ (c9 ^ bd) ^ int32(uint32(bt)>>(uint(b)%32))
	da = *(*int32)(unsafe.Add(a, uint32(bu&c<<(uint(d)%32))+uint32(_consts[157])))
	bv = int32(uint32(bu)>>(uint(b)%32)) ^ da
	db = *(*int32)(unsafe.Add(a, uint32(bv&c<<(uint(d)%32))+uint32(_consts[157])))
	bw = int32(uint32(bv)>>(uint(b)%32)) ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(bw&c<<(uint(d)%32))+uint32(_consts[157])))
	bx = int32(uint32(bw)>>(uint(b)%32)) ^ dc
	dd = *(*int32)(unsafe.Add(a, uint32(bx&c<<(uint(d)%32))+uint32(_consts[157])))
	ad = v + 20
	R = w + ac*-20
	ae = int32(uint32(bx)>>(uint(b)%32)) ^ dd
	goto R
l:
	t = aN
	w = aO
	x = Y
	goto e
m:
	t = aP
	w = aQ
	x = aa
	goto e
n:
	t = aS
	w = aT
	x = ab
	goto e
ae:
	v = t
	a9 = x
	ba = k
	bb = k
	bc = k
	bd = k
	goto ag
S:
	i = ad
	by = R
	af = ae
ah:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = 255
	l = 2
	df = *(*int32)(unsafe.Add(a, uint32((de^af)&n<<(uint(l)%32))+uint32(_consts[157])))
	j = 8
	bz = df ^ int32(uint32(af)>>(uint(j)%32))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^bz)&n<<(uint(l)%32))+uint32(_consts[157])))
	bA = int32(uint32(bz)>>(uint(j)%32)) ^ dh
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	dj = *(*int32)(unsafe.Add(a, uint32((di^bA)&n<<(uint(l)%32))+uint32(_consts[157])))
	bB = int32(uint32(bA)>>(uint(j)%32)) ^ dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	dl = *(*int32)(unsafe.Add(a, uint32((dk^bB)&n<<(uint(l)%32))+uint32(_consts[157])))
	bC = int32(uint32(bB)>>(uint(j)%32)) ^ dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	dn = *(*int32)(unsafe.Add(a, uint32((dm^bC)&n<<(uint(l)%32))+uint32(_consts[157])))
	bD = int32(uint32(bC)>>(uint(j)%32)) ^ dn
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	dp = *(*int32)(unsafe.Add(a, uint32((do^bD)&n<<(uint(l)%32))+uint32(_consts[157])))
	bE = int32(uint32(bD)>>(uint(j)%32)) ^ dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	dr = *(*int32)(unsafe.Add(a, uint32((dq^bE)&n<<(uint(l)%32))+uint32(_consts[157])))
	bF = int32(uint32(bE)>>(uint(j)%32)) ^ dr
	bG = 7
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i+bG))))
	dt = *(*int32)(unsafe.Add(a, uint32((ds^bF)&n<<(uint(l)%32))+uint32(_consts[157])))
	bH = int32(uint32(bF)>>(uint(j)%32)) ^ dt
	bI = i + j
	ag = by - j
	if uint32(bG) < uint32(ag) {
		i = bI
		by = ag
		af = bH
		goto ah
	}
	o = bI
	p = ag
	S = bH
	goto T
H:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	V = b0
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = 33
	goto J
F:
	dJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dK
	aC = 8
	goto G
C:
	G = l1 + 8
	if l0 == 0 {
		goto ai
	}
	bL = Fn27625(m, l0)
	a = m.M
	if G == 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = dM
aj:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bM
o:
	e = -1
	goto a
ai:
	if G == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 18
	bM = 0
	goto aj
x:
	ar = l1 + 8
	if ar != 0 {
		goto ak
	}
al:
	e = -1
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = 18
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aG
	e = y
	goto a
y:
	aG = Fn27658(m, l0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto d
	}
	if 0 <= aG {
		goto am
	}
	goto z
A:
	if H == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 18
	bU = 0
	goto B
}
func Fn27931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var S, ap, a, z, q, aq, T, ar, U, A, V, as, at, W, j, c int32
	var X, Y, r, g, B, Z, au, C, aa, h, av, aw, ax, ab, ac, ay int32
	var ad, s, D, ae, E, k, t, u, F, G, v, H, I, az, af, f int32
	var d, e, i, w, ag, ah, ai, aj, J, K, x, ak, al, L, aA, aB int32
	var N, am, aC, O, l, P, Q, y, an, ao, n, o, p, R int32
	_ = ay
	S = 0
	ap = m.G0
	a = ap - 208
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1
	z = l1 * l2
	if z == S {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	q = a + 16
h:
	aq = *(*int32)(unsafe.Add(b, uint32(q)))
	T = q + 4
	ar = *(*int32)(unsafe.Add(b, uint32(T)))
	U = aq + l2 + ar
	*(*int32)(unsafe.Add(b, uint32(q+8))) = U
	if uint32(U) < uint32(z) {
		q = T
		goto h
	}
	A = z - l2
	if A <= 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(b, uint32(a)+12))
	at = *(*int32)(unsafe.Add(b, uint32(a)+8))
	W = 1
	j = l0
	c = W
	X = at
	Y = as
	r = S
	g = W
	B = A
j:
	Z = 3
	if g&Z == Z {
		goto k
	}
	h = c - 1
	av = *(*int32)(unsafe.Add(b, uint32(a+16+h<<2)))
	if uint32(B) <= uint32(av) {
		goto l
	}
	Fn27932(m, j, l2, l3, c, a+16)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	if c == 1 {
		goto n
	}
	ay = base.B2i32(31 < uint32(h))
	if 31 < uint32(h) {
		goto o
	}
	ad = Y
p:
	if 31 < uint32(h) {
		goto q
	}
	s = h
r:
	if 31 < uint32(h) {
		goto s
	}
	D = g
t:
	ae = int32(int64(ad<<(uint(s)%32)) | int64(int32(uint32(D)>>(uint(32-s)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ae
	E = D << (uint(s) % 32)
	k = ae
	t = 1
e:
	u = E | 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = u
	F = j + l2
	if uint32(F) < uint32(l0+A) {
		j = F
		c = t
		X = u
		Y = k
		r = k
		g = u
		B = B - l2
		goto j
	}
	G = F
	v = t
	H = u
	I = k
u:
	Fn27933(m, G, l2, l3, a+8, v, 0, a+16)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if v != 1 {
		goto f
	}
	if H != 1 {
		goto f
	}
	if I == 0 {
		goto d
	}
f:
	af = 0 - l2
	f = v
	d = H
	e = I
	i = G + af
b:
	if f <= 1 {
		goto v
	}
	aj = int32(uint32(d) >> 30)
	J = 2
	K = aj | e<<(uint(J)%32)
	x = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(K) >> (uint(x) % 32))
	ak = d<<(uint(x)%32)&2147483646 | aj<<31 ^ 3
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ak
	al = a + 16
	L = f - J
	aA = *(*int32)(unsafe.Add(b, uint32(al+L<<(uint(J)%32))))
	Fn27933(m, i-aA, l2, l3, a+8, f-x, x, al)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = K
	N = 1
	am = ak<<(uint(N)%32) | N
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = am
	Fn27933(m, i, l2, l3, a+8, L, N, a+16)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = L
	o = am
	p = K
w:
	R = i + af
	if n != 1 {
		f = n
		d = o
		e = p
		i = R
		goto b
	}
	if o != 1 {
		f = n
		d = o
		e = p
		i = R
		goto b
	}
	if p != 0 {
		f = n
		d = o
		e = p
		i = R
		goto b
	}
d:
	m.G0 = a + 208
	return
i:
	V = 1
	G = l0
	v = V
	H = V
	I = 0
	goto u
k:
	Fn27932(m, j, l2, l3, c, a+16)
	b = m.M
	au = m.ExcPending
	if au == 0 {
		C = 2
		aa = int32(uint32(r) >> (uint(C) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = aa
		E = r<<30 | int32(uint32(g)>>(uint(C)%32))
		k = aa
		t = c + C
		goto e
	}
a:
	return
l:
	Fn27933(m, j, l2, l3, a+8, c, 0, a+16)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
n:
	ab = 1
	ac = r<<(uint(ab)%32) | int32(uint32(g)>>31)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ac
	E = g << (uint(ab) % 32)
	k = ac
	t = 0
	goto e
o:
	ad = X
	goto p
q:
	s = c - 33
	goto r
s:
	D = 0
	goto t
c:
	an = int32(uint32(y) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = an
	ao = int32(int64(y<<(uint(32-l)%32)) | int64(int32(uint32(P)>>(uint(l)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ao
	n = f + Q
	o = ao
	p = an
	goto w
g:
	l = O - 32
	P = e
	Q = O
	y = 0
	goto c
v:
	w = base.I32_ctz(d - 1)
	if w == 0 {
		goto x
	}
	ai = 32
	if uint32(ai) <= uint32(w) {
		O = ai
		goto g
	}
	l = w
	P = d
	Q = w
	y = e
	goto c
x:
	ag = base.I32_ctz(e)
	if ag == 0 {
		ah = 0
		l = ah
		P = d
		Q = ah
		y = e
		goto c
	}
	O = ag + 32
	goto g
}
