//go:build !arm64 && !amd64

package p99

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p98"
	"unsafe"
)

func Fn498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, V, b, W, X, Y, Z, aa, ab, ac, ad, z, u, ae, af, A int32
	var ag, ah, k, ai, B, aj, ak, x, C, al, am, D, an, E, ao, l int32
	var ap, d, aq, F, G, ar, e, as, at, H, au, av, c, aw, ax, ay int32
	var I, az, aA, aB, p, aC, aD, aE, n, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, J, f, g, h, aN, aO, aP, K, aQ, aR, aS, aT, aU, aV, aW int32
	var y, aX, aY, L, aZ, a0, i, N, a1, a2, a3, q, a4, r, a5, O int32
	var a6, a7, a8, a9, ba, s, t, bb, P, bc, Q, R, bd, o, S, be int32
	var v, bf, bg, T, U, bh, w, bi, bj, bk, bl int32
	_ = as
	j = 0
	V = m.G0
	b = V - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 68
	X = Fn9560(m, W, 9286828, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z < 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab < 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = 0
	u = Fn526(m, ad, z, 9355702, z, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = Fn542(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	if k == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = ak
n:
	if x <= 0 {
		E = j
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x == am {
		E = C
		goto g
	}
	D = 0
	Fn8924(m, D, 2, 8890710, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	Fn15598(m, u)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn544(m, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
a:
	return
i:
	Fn9533(m, 1, 8750295, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
j:
	Fn9533(m, 3, 8749968, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
k:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if af == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	A = 0
	Fn8924(m, A, 2, 8409096, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
l:
	B = 0
	Fn8924(m, B, 2, 8696057, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = Fn9485(m, ao+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = Fn15058(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = m.G0
	e = ar - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if k != 0 {
		goto r
	}
s:
	if u == 0 {
		goto t
	}
	c = Fn15648(m, u)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	aA = Fn14985(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		goto v
	}
	p = 0
	aC = Fn14986(m, c, p, e+12, F, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		f = p
		g = c
		h = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = Fn15838(m, aE, 8979710, 45)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if n == 0 {
		goto w
	}
	aG = Fn14986(m, c, n, e+12, F, G)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG <= 0 {
		f = p
		g = c
		h = n
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = Fn15072(m, d, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= 0 {
		f = p
		g = c
		h = n
		goto b
	}
	aL = Fn15071(m, d, 0, n, E)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = base.B2i32(aL != 0)
	g = c
	h = n
b:
	Fn15645(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15843(m, h, aO, 8979710, 58)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = f
x:
	m.G0 = e + 16
	if K == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = Fn15066(m, d, l, b+84, aQ, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = Fn15069(m, d, l+aU, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto y
	}
	L = 0
z:
	if L == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = aZ + a0
	if 0 < i {
		goto A
	}
d:
	N = Fn14949(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if N != 0 {
		goto B
	}
	w = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	Fn9438(m, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15059(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
m:
	x = 0
	goto n
o:
	Fn9533(m, 6, 8696082, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
B:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		goto C
	}
	o = Q
D:
	S = N
E:
	be = *(*int32)(unsafe.Add(a, uint32(o)+64))
	v = base.I32_rem_s(be+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = v
	bf = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if bf == v {
		goto F
	}
G:
	T = 2
	*(*int32)(unsafe.Add(a, uint32(o+v<<(uint(T)%32)))) = S
	U = Fn14949(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if U != 0 {
		S = U
		goto E
	}
	w = T
	goto f
A:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l))) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if a4 != 0 {
		goto H
	}
	Fn11797(m, q+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = a9 + ba
	t = Fn9485(m, s&-8+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	P = t + 16
	if s != 0 {
		goto I
	}
J:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(s+P))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = t
	w = 3
	goto f
h:
	J = 0
	f = J
	g = J
	h = j
	goto b
r:
	as = Fn15056(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 0
	au = Fn15071(m, d, k, H, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto h
	}
	goto s
t:
	K = 1
	goto x
u:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8979710, 37, 8475240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 6, 524294, I, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
v:
	f = 0
	g = c
	h = j
	goto b
w:
	f = p
	g = c
	h = 0
	goto b
y:
	y = 0
	aX = Fn15071(m, d, y, y, y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	L = aX
	goto z
H:
	r = Fn9485(m, i&2147483640+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	O = r + 16
	if i != 0 {
		goto K
	}
L:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+O))) = uint8(a6)
	Fn9637(m, q, r)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = 3
	goto f
K:
	base.MemoryCopy(m, O, l, i)
	goto L
I:
	base.MemoryCopy(m, P, l, s)
	goto J
C:
	R = Fn9514(m, 1, 72)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	o = R
	goto D
F:
	bg = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = bg
	goto G
}
func Fn504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, R, b, u, S, T, U, V, W, v, p, X, Y, w, x, Z int32
	var aa, ab, y, ac, z, d, c, e, ad, ae, af, ag, g, ah, A, ai int32
	var i, aj, ak, B, al, am, j, C, an, q, r, ao, D, ap, s, t int32
	var n, aq, E, ar, as, at, F, k, G, au, av, aw, ax, h, H, ay int32
	var az, aA, I, J, aB, aC, aD, aE, K, aF, o, aG, L, N, aH, aI int32
	var aJ, aK, aL, aM, O, aN, aO, aP, aQ, aR, f, aS, P int32
	var Q int64
	_ = aO
	l = 0
	R = m.G0
	b = R - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	u = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 104
	T = Fn9560(m, S, 9287301, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if p < e {
		goto i
	}
	if w < 0 {
		goto j
	}
	if z < 0 {
		goto k
	}
	if y < 0 {
		goto l
	}
	g = Fn542(m, X)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	i = Fn15058(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	if g == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = am & 983047
p:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	if base.B2i32(1 < uint32(j-6))&base.B2i32(2 <= uint32(j-65539)) == C {
		goto q
	}
	r = 0
	if g == r {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ao
s:
	if D != 1018 {
		s = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 9
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 73014444048
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ap)
	s = r
f:
	t = 0
	if x&1 != 0 {
		goto t
	}
	n = Fn7281(m, v, p, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	F = at
	k = n
	G = n + 16
v:
	au = Fn534(m, g, i, d+-40, d+-4, d+-8, d+-50, d+-12, d+-16, d+-49, ab, y, x, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		o = t
		goto d
	}
	aw = Fn535(m, g, i, d+-40, d+-56, d+-48, G, F, ac, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		o = t
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s != 0 {
		goto w
	}
	ay = Fn15069(m, i, h+H+16, d+-44)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = aA
y:
	J = H + I
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(h+J+16))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	o = h
d:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aG == 1 {
		goto z
	}
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aI == 1 {
		goto B
	}
C:
	if k == 0 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aL&64 != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	O = aM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto e
	}
	Fn9438(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	aO = Fn15056(m, i)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15059(m, i)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn544(m, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = o
b:
	m.G0 = c - -64
	if f != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 112
	return
a:
	return
h:
	Fn9538(m, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
i:
	Fn11873(m, 8750295, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = e
	goto b
j:
	Fn11873(m, 8750221, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = e
	goto b
k:
	Fn11873(m, 8750263, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = e
	goto b
l:
	Fn11873(m, 8750098, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = e
	goto b
m:
	A = 0
	Fn8924(m, A, 2, 8696057, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = e
	goto b
n:
	Fn544(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	Fn8924(m, B, 2, 8434061, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = e
	goto b
o:
	j = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 9
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 73014444048
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(base.B2i32(j == 65539))
	q = base.B2i32(j == 7)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(base.B2i32(j == 65540))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(q)
	s = q
	goto f
r:
	D = 0
	goto s
t:
	F = p
	k = 0
	G = v
	goto v
u:
	E = 0
	Fn8924(m, E, 2, 8436892, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15059(m, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = t
	goto b
x:
	Fn441(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aD&64 != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aE - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto g
	}
	Fn9438(m, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	o = 0
	goto d
w:
	I = 0
	goto y
z:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if N != 0 {
		goto E
	}
F:
	Fn9438(m, L)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
E:
	base.MemoryFill(m, L, int32(0), N)
	goto F
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn9438(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aS&64 != 0 {
		goto G
	}
	P = 262
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	goto c
G:
	P = 6
	goto H
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, K, p, am, L, r, q, k, d, N, an, x, s, O, P, ao int32
	var ap, aq, ar, y, Q, as, at, z, R, t, au, av, A, S, aw, B int32
	var C, D, T, U, V, E, W, F, ax, b, c, G, e, ay, az, u int32
	var aA, aB, X, aC, aD, H, Y, aE, Z, aF, aa, aG, ab, f, g, ac int32
	var h, aH, aI, v, aJ, aK, ad, aL, aM, I, ae, aN, af, aO, ag, aP int32
	var ah, aQ, l, i, j, n, aR, aS, ai, aT, aU, J, aj, o, ak, w int32
	al = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(l0) < uint32(al) {
		goto h
	}
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+129)))
	if am&2 != 0 {
		ak = 0
		goto e
	}
	return -1
d:
	return w
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	w = 0
	goto d
j:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	r = L + p
	q = *(*int32)(unsafe.Add(a, uint32(K+92)))
	k = q - p
	d = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if l1 != 0 {
		goto k
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+60)))
	if as != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aw-d) < uint32(k) {
		goto m
	}
	B = 0
	if k == B {
		F = B
		goto f
	}
	C = r
	D = d
	T = k
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if U == V {
		goto o
	}
	F = U - V
f:
	if F != 0 {
		goto p
	}
	o = d + k
a:
	ak = o - d
	goto e
h:
	K = l2 + l0<<2
	p = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if p != -1 {
		goto j
	}
	goto i
q:
	if uint32(q) <= uint32(p) {
		o = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	b = r
	c = d
r:
	if uint32(ax) <= uint32(c) {
		w = 1
		goto d
	}
	G = c + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N&524288 != 0 {
		goto s
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = G
	i = e
	j = aQ
	n = b + 1
b:
	if i == j {
		goto g
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[2]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<8+9812320+j&127<<1))))
	ai = aS * 12
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	if i == aT+j {
		goto g
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))))
	J = aU<<2 + 9774896
t:
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(i) < uint32(aj) {
		goto u
	}
	if i != aj {
		J = J + 4
		goto t
	}
g:
	if uint32(n) < uint32(q+L) {
		b = n
		c = l
		goto r
	}
	o = l
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if N&655360 != 0 {
		goto q
	}
	if k == 0 {
		o = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	x = r
	s = d
	O = p - q
v:
	if uint32(an) <= uint32(s) {
		w = 1
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P+ao))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P+aq))))
	if ap != ar {
		goto w
	}
	y = 1
	Q = O + y
	if Q != 0 {
		x = x + y
		s = s + y
		O = Q
		goto v
	}
	o = d + k
	goto a
w:
	return -1
l:
	if k == 0 {
		o = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	z = r
	R = p - q
	t = d
x:
	if uint32(at) <= uint32(t) {
		w = 1
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != av {
		goto y
	}
	A = 1
	S = R + A
	if S != 0 {
		z = z + A
		R = S
		t = t + A
		goto x
	}
	o = d + k
	goto a
y:
	return -1
m:
	return 1
o:
	E = 1
	W = T - E
	if W != 0 {
		C = C + E
		D = D + E
		T = W
		goto n
	}
	F = B
	goto f
p:
	return -1
s:
	if uint32(e) < 192 {
		f = e
		g = G
		goto c
	}
	if e&32 == 0 {
		goto z
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	u = az & 63
	if e&16 == 0 {
		goto A
	}
	if e&8 == 0 {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	H = 63
	Y = aD & H
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = aE & H
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = aF & H
	if e&4 == 0 {
		goto C
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ab = 6
	f = aG&63 | (e<<30&1073741824 | u<<24 | aa<<18 | Z<<12 | Y<<(uint(ab)%32))
	g = c + ab
c:
	ac = b + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(h) < 192 {
		l = g
		i = f
		j = h
		n = ac
		goto b
	}
	if h&32 == 0 {
		goto D
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	v = aI & 63
	if h&16 == 0 {
		goto E
	}
	if h&8 == 0 {
		goto F
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	I = 63
	ae = aM & I
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	af = aN & I
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ag = aO & I
	if h&4 == 0 {
		goto G
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ah = 6
	l = g
	i = f
	j = aP&63 | (h<<30&1073741824 | v<<24 | ag<<18 | af<<12 | ae<<(uint(ah)%32))
	n = b + ah
	goto b
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	f = e<<6&1984 | ay&63
	g = c + 2
	goto c
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	f = aA&63 | (e<<12&61440 | u<<6)
	g = c + 3
	goto c
B:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 63
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	f = aB&X | (e<<18&1835008 | u<<12 | aC&X<<6)
	g = c + 4
	goto c
C:
	f = e<<24&50331648 | u<<18 | aa<<12 | Z<<6 | Y
	g = c + 5
	goto c
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = g
	i = f
	j = h<<6&1984 | aH&63
	n = b + 2
	goto b
E:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = g
	i = f
	j = aJ&63 | (h<<12&61440 | v<<6)
	n = b + 3
	goto b
F:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ad = 63
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = g
	i = f
	j = aK&ad | (h<<18&1835008 | v<<12 | aL&ad<<6)
	n = b + 4
	goto b
G:
	l = g
	i = f
	j = h<<24&50331648 | v<<18 | ag<<12 | af<<6 | ae
	n = b + 5
	goto b
u:
	return -1
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, S, b, n, w, T, U, V, W, X, Y, x, y, z, g, o int32
	var r, Z, k, A, aa, ab, c, B, e, ac, ad, i, s, C, D, ae int32
	var af, E, t, ag, ah, ai, F, aj, ak, G, h, al, d, am, p, an int32
	var ao, ap, H, I, aq, ar, as, at, au, av, aw, ax, u, ay, az, aA int32
	var J, K, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var f, aP, aQ, L, aR, aS, j, aT, N, aU, aV, v, aW, aX, aY, O int32
	var P, aZ, q int32
	var a0, a1 int64
	var a2 float32
	var Q, R float64
	_, _, _ = aa, at, aE
	l = 0
	S = m.G0
	b = S - 208
	m.G0 = b
	n = l2 + l3*12 + 180
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w == l {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = w
	y = X
	z = Y
j:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y
	if 0 < x {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
n:
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	if aY != 0 {
		goto o
	}
	O = 0
p:
	q = O
d:
	m.G0 = b + 208
	return q
h:
	q = 0
	goto d
i:
	T = Fn11253(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(n)))
		x = V
		y = T
		z = 775
		goto j
	}
a:
	return 0
e:
	P = -1
	if l1 == 0 {
		q = P
		goto d
	}
	Fn11796(m, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	q = P
	goto d
k:
	g = l
	o = l
	r = l
q:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	k = Z + r*24
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if A == 0 {
		goto r
	}
	c = A
	B = o
s:
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e == 0 {
		goto t
	}
	i = k + 16
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if uint32(s) <= 12 {
		goto u
	}
v:
	C = Fn27955(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == 0 {
		goto w
	}
	Fn9578(m, b+192, c, C, D, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = g
c:
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	if aT != 0 {
		goto e
	}
	N = r + 1
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if N < aU {
		g = j
		o = B
		r = N
		goto q
	}
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	aa = Fn9111(m, b+128, 64, 8961680, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = b + 128
	B = o + 1
	goto s
t:
	ac = Fn27955(m, c)
	a = m.M
	Fn9573(m, b+192, c, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = g
	goto c
x:
	F = base.B2i32(e < 2)
	if F == 0 {
		goto y
	}
	if e != 1 {
		j = g
		goto c
	}
z:
	G = i
	h = 0
A:
	if F == 0 {
		goto B
	}
	d = G
C:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	switch am - 1 {
	case 0:
		goto D
	default:
		f = d
	case 2, 3:
		goto f
	case 4:
		goto E
	case 5:
		goto F
	case 7, 8:
		goto g
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto I
	}
b:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP != 0 {
		goto J
	}
	L = h + 1
	if L != e {
		G = f
		h = L
		goto A
	}
	if e < 2 {
		j = g
		goto c
	}
	aR = Fn27955(m, c)
	a = m.M
	Fn9579(m, b+192, c, aR, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = g
	goto c
K:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		goto L
	}
	t = 9355702
M:
	if base.B2i32(l3 != 5) == 0 {
		goto N
	}
	ah = Fn27955(m, c)
	a = m.M
	Fn9577(m, b+192, c, ah, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = g
	goto c
u:
	if int32(1)<<(uint(s)%32)&7992 != 0 {
		goto x
	}
	if s == 2 {
		goto K
	}
	goto v
w:
	Fn9578(m, b+192, c, C, 9355702, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = g
	goto c
L:
	t = E
	goto M
N:
	Fn9584(m, b+192, g, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = g + 1
	goto c
y:
	aj = Fn11253(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	goto z
B:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	d = al + h<<3
	goto C
I:
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	if e == 1 {
		goto O
	}
	Fn9583(m, b+112, h, R)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = d
	goto b
H:
	a2 = *(*float32)(unsafe.Add(a, uint32(d)))
	Q = base.F64_promote_f32(a2)
	if e == 1 {
		goto P
	}
	Fn9583(m, b+112, h, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = d
	goto b
G:
	a1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	aE = Fn9111(m, b+48, 64, 8733306, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 1 {
		goto Q
	}
	Fn9584(m, b+112, h, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = d
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 1 {
		goto R
	}
	Fn9580(m, b+112, h, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = d
	goto b
F:
	if e < 2 {
		goto g
	}
	u = 0
S:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*int8)(unsafe.Add(a, uint32(ay+u))))
	Fn9580(m, b+112, h, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = u + 1
	if e != J {
		u = J
		goto S
	}
	f = i
	goto b
E:
	a0 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	at = Fn9111(m, b+48, 64, 8431218, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 1 {
		goto T
	}
	Fn9584(m, b+112, h, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = d
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 1 {
		goto U
	}
	Fn9580(m, b+112, h, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = d
	goto b
D:
	if e < 2 {
		goto f
	}
	p = 0
V:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(an+p))))
	Fn9580(m, b+112, p, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = p + 1
	if e != H {
		p = H
		goto V
	}
	f = i
	goto b
U:
	aq = Fn27955(m, c)
	a = m.M
	Fn9572(m, b+192, c, aq, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = d
	goto b
T:
	av = Fn27955(m, c)
	a = m.M
	Fn9577(m, b+192, c, av, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = d
	goto b
R:
	aB = Fn27955(m, c)
	a = m.M
	Fn9572(m, b+192, c, aB, K)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = d
	goto b
Q:
	aG = Fn27955(m, c)
	a = m.M
	Fn9577(m, b+192, c, aG, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = d
	goto b
P:
	aJ = Fn27955(m, c)
	a = m.M
	Fn9575(m, b+192, c, aJ, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = d
	goto b
O:
	aM = Fn27955(m, c)
	a = m.M
	Fn9575(m, b+192, c, aM, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = d
	goto b
J:
	if e < 2 {
		goto e
	}
	Fn11796(m, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
m:
	if uint32(l3) <= 13 {
		goto W
	}
	v = 9355702
X:
	aW = Fn27955(m, v)
	a = m.M
	Fn9579(m, l0, v, aW, b+192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto n
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[6])))
	v = aV
	goto X
o:
	O = -1
	goto p
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, as, h, at, t, C, x, au, n, D, i, d, E, F, G, H int32
	var I, av, P, y, z, J, aw, Q, K, ax, o, p, j, f, R, S int32
	var ay, T, az, U, V, q, e, k, u, aA, L, aB, W, X, r, s int32
	var N, Y, Z, A, v, aa, O, ab, ac, ad, B, ae, af, ag, ah, ai int32
	var aj, ak, g, w, aC, aD, al, aE, aF, l, am, aG, aH, an, aI, aJ int32
	var ao, ap, aK, aL, aM, aq, c int32
	var ar int64
	b = 0
	as = m.G0
	h = as - 16
	m.G0 = h
	at = Fn27941(m, l0, 58, l1)
	a = m.M
	if at == b {
		goto m
	}
	t = Fn27941(m, l0, 46, l1)
	a = m.M
	if t != 0 {
		goto n
	}
	U = l1
	V = 0
o:
	q = l0 + U
	e = V
	k = l0
	u = -1
p:
	if uint32(q) <= uint32(k) {
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aA != 58 {
		goto r
	}
	L = k + 1
	if uint32(q) <= uint32(L) {
		c = b
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aB == 58 {
		goto s
	}
	if l0 == k {
		c = b
		goto a
	}
	r = e
	s = L
	N = u
e:
	if uint32(q) <= uint32(s) {
		goto t
	}
	Y = q - s
	Z = 0
	A = Z
	v = Z
u:
	aa = A + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = (O - 48) & 255
	if uint32(ab) <= 9 {
		goto v
	}
	ac = (O - 97) & 255
	if uint32(ac) <= 5 {
		goto w
	}
	ad = (O - 65) & 255
	if 5 < uint32(ad) {
		af = A
		ag = v
		ah = aa
		goto x
	}
	B = ad + v<<4 + 10
f:
	ae = A + 1
	if Y != ae {
		A = ae
		v = B
		goto u
	}
	af = Y
	ag = B
	ah = q
x:
	ai = ag
	aj = ah
	ak = base.B2i32(uint32(af-5) < 4294967292)
y:
	if l2 == 0 {
		goto g
	}
	if 7 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2+r<<2))) = ai
g:
	if ak|base.B2i32(7 < r) == 0 {
		e = r + 1
		k = aj
		u = N
		goto p
	}
	c = b
a:
	m.G0 = h + 16
	return c
m:
	c = b
	goto a
n:
	if uint32(t) <= uint32(l0) {
		n = t
		goto h
	}
	C = t
z:
	x = C - 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if au == 58 {
		n = C
		goto h
	}
	if uint32(l0) < uint32(x) {
		C = x
		goto z
	}
	n = x
h:
	D = n - l0
	i = n + (l1 - D)
	d = n
	E = b
A:
	if uint32(i) <= uint32(d) {
		goto B
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((F-58)&255) < 246 {
		goto C
	}
	G = (F - 48) & 255
	H = i - d
	if H == 1 {
		goto D
	}
	I = d + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	P = (av - 48) & 255
	if 9 < uint32(P) {
		goto E
	}
	y = G*10 + P
	if 255 < uint32(y) {
		c = b
		goto a
	}
	z = 1
	if H == 2 {
		goto F
	}
	J = d + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Q = (aw - 48) & 255
	if 9 < uint32(Q) {
		goto G
	}
	K = y*10 + Q
	if 255 < uint32(K) {
		c = b
		goto a
	}
	if H == 3 {
		goto H
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32((ax-48)&255) < 10 {
		c = b
		goto a
	}
	o = J
	p = z
	j = K
	f = d + 3
c:
	if F&255 != 48 {
		goto i
	}
	R = 0
	if (base.B2i32(j != R)|p)&1 == R {
		goto i
	}
	c = b
	goto a
I:
	if uint32(D) < 2 {
		goto J
	}
	if i != f {
		c = b
		goto a
	}
	T = 2
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n-T))))
	U = D - base.B2i32(az != 58)
	V = T
	goto o
B:
	c = b
	goto a
C:
	c = b
	goto a
D:
	o = d
	p = 0
	j = G
	f = i
	goto c
E:
	o = d
	p = 0
	j = G
	f = I
	goto c
F:
	o = I
	p = z
	j = y
	f = i
	goto c
G:
	o = I
	p = z
	j = y
	f = J
	goto c
H:
	o = J
	p = z
	j = K
	f = i
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(E+h))) = j
	S = E + 4
	if S == 16 {
		goto I
	}
	if uint32(i) <= uint32(f) {
		goto K
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ay == 46 {
		d = o + 2
		E = S
		goto A
	}
	c = b
	goto a
K:
	c = b
	goto a
J:
	c = b
	goto a
j:
	if l2 == 0 {
		goto k
	}
	if t == 0 {
		goto k
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 281470681743360
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	al = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aC + aD<<(uint(al)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aE + aF<<(uint(al)%32)
d:
	c = base.B2i32(g == 8) | base.B2i32(0 <= w)
	goto a
L:
	if 7 < e {
		c = b
		goto a
	}
	g = W
	w = e
	goto j
q:
	g = e
	w = u
	goto j
r:
	r = e
	s = k
	N = u
	goto e
s:
	if 0 <= u {
		c = b
		goto a
	}
	if l2 == 0 {
		goto l
	}
	if 7 < e {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2+e<<2))) = -1
l:
	W = e + 1
	X = k + 2
	if X == q {
		goto L
	}
	r = W
	s = X
	N = e
	goto e
t:
	ai = 0
	aj = s
	ak = 1
	goto y
v:
	B = v<<4 | ab
	goto f
w:
	B = ac + v<<4 + 10
	goto f
k:
	if l2 == 0 {
		goto d
	}
	if w < 0 {
		goto d
	}
	l = w - g + 8
	if 7 <= uint32(l) {
		goto b
	}
	am = l2 + g<<2
	aG = *(*int32)(unsafe.Add(a, uint32(am-4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aG
	if l == 6 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(am-8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aH
	if 4 < uint32(l) {
		goto b
	}
	an = l2 + g<<2
	aI = *(*int32)(unsafe.Add(a, uint32(an-12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aI
	if l == 4 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(an-16)))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aJ
	if 2 < uint32(l) {
		goto b
	}
	ao = 2
	ap = l2 + g<<(uint(ao)%32)
	aK = *(*int32)(unsafe.Add(a, uint32(ap-20)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aK
	if l == ao {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ap-24)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aL
	if l != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2+g<<2-28)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aM
b:
	aq = 36 - g<<2
	if aq == 0 {
		goto d
	}
	base.MemoryFill(m, l2+w<<2, int32(0), aq)
	goto d
}
func Fn2347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aO, b, D, aP, E, aQ, F, aR, G, d, aS, aT, aU, S, T int32
	var U, aV, i, V, aW, aX, H, I, aY, W, J, X, t, u, aZ, Y int32
	var a0, a1, Z, K, aa, L, j, ab, ac, a2, ad, ae, af, a3, a4, k int32
	var a5, a6, v, ag, ah, a7, ai, aj, ak, al, a8, am, n, a9, ba, w int32
	var an, ao, bb, ap, aq, ar, as, bc, at, o, bd, be, x, au, av, bf int32
	var N, aw, bg, bh, bi, p, O, bj, bk, y, ax, ay, bl, P, az, Q int32
	var bm, bn, e, q, r, z, A, B, aA, aB, bo, aC, bp, aD, bq, br int32
	var f, bs, aE, c, g, bt, bu, bv, s, bw, bx, l, by, aF, aG, aH int32
	var aI, bz, bA, R, aJ, bB, C, bC, aK, bD, bE, aL, bF, aM, bG, bH int32
	var aN, bI int32
	_ = aW
	h = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D != 0 {
		goto p
	}
q:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E != 0 {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if F != 0 {
		goto t
	}
u:
	G = 9164328
f:
	d = G
v:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	aT = Fn9560(m, aS, 8993385, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		goto b
	}
	S = 9350794
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if V == 0 {
		goto x
	}
	H = V
y:
	I = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(I+(aY|H)<<2)))
	if W == -1 {
		goto z
	}
	J = W + I
	X = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if X == i {
		L = J
		goto g
	}
	t = J
	u = X
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != H {
		goto c
	}
	if u == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Y != a0 {
		goto c
	}
	a1 = Fn27942(m, u+16, i+16, Y)
	a = m.M
	if a1 == 0 {
		L = t
		goto g
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Z == -1 {
		goto B
	}
	K = Z + I
	aa = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aa != i {
		t = K
		u = aa
		goto A
	}
	L = K
g:
	j = L
h:
	if j == 0 {
		k = h
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ab == 10 {
		goto C
	}
	ad = j
	ae = ab
D:
	if ae&255 != 6 {
		k = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if a3 == 0 {
		k = h
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	k = base.B2i32((a4-81)&223 == 0)
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	v = Fn11250(m, a6, 8479933, 13)
	a = m.M
	if v == 0 {
		n = d
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ag == 10 {
		goto E
	}
	ai = v
	aj = ag
F:
	if aj&255 != 6 {
		n = d
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if 64 <= uint32(al) {
		goto G
	}
	if al != 0 {
		goto H
	}
	am = d
I:
	n = am
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	w = Fn11250(m, ba, 8479918, 14)
	a = m.M
	if w == 0 {
		o = d
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if an == 10 {
		goto J
	}
	ap = w
	aq = an
K:
	if aq&255 != 6 {
		o = d
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if 64 <= uint32(as) {
		goto L
	}
	if as != 0 {
		goto M
	}
	at = d
N:
	o = at
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	x = Fn11250(m, be, 8735271, 11)
	a = m.M
	if x == 0 {
		p = 76
		goto k
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if au == 10 {
		goto O
	}
	N = x
	aw = au
P:
	if aw&255 == 4 {
		goto Q
	}
	bh = Fn11633(m, N, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	p = bh
k:
	O = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	y = Fn11250(m, bk, 8521577, 16)
	a = m.M
	if y == O {
		e = O
		q = o
		r = n
		z = S
		A = p
		B = k
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ax == 10 {
		goto R
	}
	P = y
	az = ax
S:
	if az&255 != 6 {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	e = O
	q = o
	r = n
	z = bn + 16
	A = p
	B = k
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aB = 16
	bo = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = Fn2348(m, b+56, aA+aB, bo, aC+aB, bp, A, z, B, q, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2340(m, aD, q, r)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto U
	}
	if f != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aM = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	if e == 0 {
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bG&64 != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = bH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aP != 0 {
		d = D
		goto v
	}
	goto q
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aQ != 0 {
		G = E
		goto f
	}
	goto s
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aR != 0 {
		G = F
		goto f
	}
	goto u
a:
	return
w:
	e = 0
	q = d
	r = d
	z = S
	A = 76
	B = h
	goto e
x:
	aW = Fn11765(m, i)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = aX
	goto y
z:
	j = 0
	goto h
B:
	j = 0
	goto h
C:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	ad = ac + 8
	ae = a2
	goto D
E:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	ai = ah + 8
	aj = a7
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64
	Fn8924(m, 0, 2, 8518105, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	am = ak + 16
	goto I
J:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	ap = ao + 8
	aq = bb
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	Fn8924(m, 0, 2, 8518105, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	at = ar + 16
	goto N
O:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	N = av + 8
	aw = bf
	goto P
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	p = bg
	goto k
R:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	P = ay + 8
	az = bl
	goto S
T:
	Q = Fn11641(m, P)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	e = Q
	q = o
	r = n
	z = Q + 16
	A = p
	B = k
	goto e
U:
	if f != 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	C = bB
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bC&64 != 0 {
		goto Z
	}
	aK = 262
aa:
	aM = aK
	goto X
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(f+bs)+16)) = uint8(aE)
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c != 0 {
		goto ab
	}
	aJ = aE
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	C = aJ
	goto l
ab:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bt) <= uint32(g) {
		goto ad
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&64 != 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv != 1 {
		goto m
	}
	s = Fn9490(m, c, 1, g, 24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bx & -513
	R = s
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aJ = R
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	C = c
	goto l
m:
	l = Fn9485(m, g&-8+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(aF) {
		goto ae
	}
	aG = aF
af:
	aH = aG + 1
	if aH != 0 {
		goto ag
	}
ah:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bz&64 != 0 {
		R = l
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA - 1
	R = l
	goto n
ae:
	aG = g
	goto af
ag:
	aI = 16
	base.MemoryCopy(m, l+aI, c+aI, aH)
	goto ah
Z:
	aK = 6
	goto aa
V:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bD&64 != 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = bE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto o
	}
	Fn9438(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto W
}
func Fn2473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, cW, d, bp, cX, bq, cY, aw, cZ, c0, br, bs, c1, bt, bu, bv int32
	var bw, c2, bx, c3, e, ax, c4, Y, am, c5, c6, c7, c8, by, c9, bz int32
	var bA, ay, B, bB, Z, C, bC, bD, da, az, aA, db, bE, aB, T, an int32
	var aC, bF, aD, dc, bG, dd, aE, aF, t, D, E, bH, bI, ao, de, aG int32
	var bJ, df, dg, dh, U, bK, bL, bM, bN, ap, aq, aH, aI, u, F, bO int32
	var bP, di, aJ, aK, dj, bQ, aL, bR, aa, ab, G, bS, aM, dk, bT, dl int32
	var aN, bU, f, j, k, v, bV, H, bW, bX, dm, aO, aP, dn, bY, aQ int32
	var bZ, ac, ad, I, b0, aR, do, b1, dp, aS, b2, g, l, n, b3, b4 int32
	var b5, dq, aT, aU, dr, b6, b7, b8, ds, dt, aV, b9, du, dv, aW, aX int32
	var ca, J, aY, b, dw, dx, dy, dz, dA, dB, dC, dD, cb, w, dE, cc int32
	var dF, dG, aZ, V, cd, dH, ae, af, dI, dJ, dK, dL, ce, dM, cf, cg int32
	var a0, K, ch, ag, L, ci, cj, dN, a1, a2, dO, ck, a3, W, ar, a4 int32
	var cl, a5, dP, cm, dQ, a6, a7, x, N, O, cn, co, as, dR, a8, cp int32
	var cq, dS, dT, X, cr, cs, ct, cu, at, au, a9, ba, y, P, cv, cw int32
	var dU, bb, bc, dV, cx, bd, cy, ah, ai, Q, cz, be, dW, cA, dX, bf int32
	var cB, h, o, p, z, cC, R, cD, cE, dY, bg, bh, dZ, cF, bi, cG int32
	var aj, ak, S, cH, bj, d0, cI, d1, bk, cJ, i, q, r, cK, cL, cM int32
	var d2, bl, av, d3, cN, cO, cP, d4, d5, bm, cQ, d6, cR, d7, bn, bo int32
	var cS, cT, d8, s, c, d9, ea, eb, ec, ed, ee, ef, eg, cU, A, eh int32
	var ei, ej, ek, cV int32
	al = 0
	cW = m.G0
	d = cW - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	bp = 1
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cX != bp {
		goto W
	}
	aw = l0 + 48
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cZ == 6 {
		goto X
	}
	br = 1
	bs = Fn9542(m, aw, br)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if bs != 0 {
		bx = bs
		goto q
	}
	bt = aw
	bu = br
	bv = 9
	bw = 4
Y:
	Fn9525(m, bv, bu, 0, bw, bt)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
l:
	m.G0 = d + 32
	return
q:
	Fn2371(m, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e = bx + 16
	ax = 0
	c4 = m.G0
	Y = c4 + -64
	m.G0 = Y
	am = d + 28
	c5 = Fn26186(m, am)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		J = ax
		goto i
	}
	if e == 0 {
		goto Z
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c7 == 0 {
		J = ax
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	if by != 0 {
		goto aa
	}
	aG = e
ab:
	bJ = *(*int32)(unsafe.Add(a, _consts[13]))
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	dg = *(*int32)(unsafe.Add(a, _consts[15]))
	dh = *(*int32)(unsafe.Add(a, _consts[16]))
	U = int32(uint32(bJ) >> 1)
	bK = bJ
	bL = al
ac:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(dg+U<<1))))
	if by == 0 {
		goto ad
	}
	dq = Fn27948(m, aG, dh+bM<<1)
	a = m.M
	aT = dq
ae:
	if aT < 0 {
		aW = U
		aX = bL
		goto r
	}
	if aT != 0 {
		aW = bK
		aX = U
		goto r
	}
	aU = 0
	dr = *(*int32)(unsafe.Add(a, _consts[17]))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(dr+U<<1))))
	if b6 < aU {
		goto af
	}
ag:
	b7 = *(*int32)(unsafe.Add(a, _consts[18]))
	b8 = b6 & 4095
	if uint32(b7) <= uint32(b8) {
		J = aU
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, _consts[19]))
	dt = *(*int32)(unsafe.Add(a, _consts[20]))
	aV = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ds+(dt-aV)*b7<<(uint(aV)%32)+b8<<(uint(aV)%32)))))
	if b9 == 0 {
		J = aU
		goto i
	}
	du = *(*int32)(unsafe.Add(a, _consts[21]))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du+b9<<1))))
	J = dv
i:
	m.G0 = Y - -64
	aY = J & 65535
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < b {
		goto ah
	}
	cc = Fn11256(m, aY)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cc
	Fn11262(m, cc)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if aY == 0 {
		goto l
	}
	aZ = 0
ai:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	cd = aZ & 65535
	dH = m.G0
	ae = dH + -64
	m.G0 = ae
	af = d + 28
	dI = Fn26186(m, af)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		s = V
		goto f
	}
	if e == 0 {
		goto aj
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dK == 0 {
		s = V
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, _consts[12]))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if ce != 0 {
		goto ak
	}
	a8 = e
al:
	cp = *(*int32)(unsafe.Add(a, _consts[13]))
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	dS = *(*int32)(unsafe.Add(a, _consts[15]))
	dT = *(*int32)(unsafe.Add(a, _consts[16]))
	X = int32(uint32(cp) >> 1)
	cr = V
	cs = cp
am:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(dS+X<<1))))
	if ce == 0 {
		goto an
	}
	d2 = Fn27948(m, a8, dT+ct<<1)
	a = m.M
	bl = d2
ao:
	if bl < 0 {
		bn = X
		bo = cr
		goto s
	}
	if bl != 0 {
		bn = cs
		bo = X
		goto s
	}
	av = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[17]))
	cN = int32(*(*int16)(unsafe.Add(a, uint32(d3+X<<1))))
	if cN < av {
		goto ap
	}
aq:
	cO = *(*int32)(unsafe.Add(a, _consts[18]))
	cP = cN & 4095
	if uint32(cO) <= uint32(cP) {
		s = av
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[19]))
	d5 = *(*int32)(unsafe.Add(a, _consts[20]))
	bm = 1
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(d4+(d5-bm)*cO<<(uint(bm)%32)+cP<<(uint(bm)%32)))))
	if cQ == 0 {
		s = av
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[21]))
	cR = d6 + cQ<<1
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if uint32(cd) < uint32(d7) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 8
	s = av
f:
	m.G0 = ae - -64
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < c {
		goto as
	}
	Fn9592(m, l1, s)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cV = aZ + 1
	if uint32(cV&65535) < uint32(aY) {
		aZ = cV
		goto ai
	}
	goto l
W:
	bq = 1
	Fn9524(m, bq, bq)
	a = m.M
	cY = m.ExcPending
	if cY == 0 {
		bt = al
		bu = al
		bv = bp
		bw = 0
		goto Y
	}
a:
	return
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	bx = c0
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	J = ax
	goto i
t:
	J = 0
	goto i
aa:
	c9 = Fn27955(m, e)
	a = m.M
	if 60 <= uint32(c9) {
		goto at
	}
	bz = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bA == bz {
		ao = Y
		goto m
	}
	ay = e
	B = bA
	bB = bz
	Z = Y
au:
	C = ay + 1
	if base.I32_extend8_s(B) < 0 {
		goto u
	}
	bC = 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[22]))))
	switch bD {
	case 0:
		goto u
	case 1:
		goto av
	case 2:
		t = C
		D = B
		E = bC
		goto j
	default:
	}
	t = C
	D = bD
	E = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(D)
	bH = Z + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bI != 0 {
		ay = t
		B = bI
		bB = E
		Z = bH
		goto au
	}
	ao = bH
m:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(de)
	aG = Y
	goto ab
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = 15
	goto t
n:
	t = T
	D = an
	E = aF
	goto j
aw:
	aF = 1
	goto n
v:
	if aB&255 == 0 {
		ao = Z
		goto m
	}
	T = ay + 2
	an = aB
ax:
	if base.I32_extend8_s(an) < 0 {
		goto w
	}
	aC = 0
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(an&255)+uint32(_consts[22]))))
	switch bF {
	case 0:
		goto w
	case 1:
		goto ay
	case 2:
		goto aw
	default:
		t = T
		D = bF
		E = aC
		goto j
	}
av:
	if bB&255 != 0 {
		t = C
		D = B
		E = bC
		goto j
	}
	az = 0
	aA = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if aA < az {
		t = C
		D = B
		E = az
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[22]))))
	bE = 1
	if uint32(bE) < uint32((db-bE)&255) {
		t = C
		D = B
		E = az
		goto j
	}
	aB = aA
	goto v
u:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aB = da
	goto v
az:
	ao = Z
	goto m
x:
	if aE&255 != 0 {
		T = T + 1
		an = aE
		goto ax
	}
	goto az
w:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aE = dd
	goto x
ay:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if aD < 0 {
		aF = aC
		goto n
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[22]))))
	bG = 1
	if uint32((dc-bG)&255) <= uint32(bG) {
		aE = aD
		goto x
	}
	aF = aC
	goto n
ad:
	bN = 0
	ap = aG
	aq = df + bM<<1
	aH = bN
	aI = bN
aA:
	u = ap + 1
	F = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if F == 0 {
		goto aB
	}
	if F < 0 {
		goto y
	}
	bO = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))))
	switch bP {
	case 0:
		goto y
	case 1:
		goto aC
	case 2:
		f = F
		j = u
		k = bO
		goto b
	default:
	}
	f = bP
	j = u
	k = 0
b:
	v = aq + 1
	bV = 0
	H = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if H == bV {
		goto aD
	}
	if H < 0 {
		goto z
	}
	bW = 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))))
	switch bX {
	case 0:
		goto z
	case 1:
		goto aE
	case 2:
		g = H
		l = v
		n = bW
		goto c
	default:
	}
	g = bX
	l = v
	n = 0
c:
	if (g|f)&255 != 0 {
		goto aF
	}
	b5 = bV
aG:
	aT = b5
	goto ae
aB:
	f = 0
	j = u
	k = aH
	goto b
A:
	f = ab
	j = G
	k = aa
	goto b
aH:
	f = ab
	j = G
	k = 1
	goto b
B:
	bR = ap + 2
	aa = 0
	if aL&255 == aa {
		goto aI
	}
	ab = aL
	G = bR
aJ:
	if base.I32_extend8_s(ab) < 0 {
		goto C
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ab&255)+uint32(_consts[22]))))
	switch bS {
	case 0:
		goto C
	case 1:
		goto aK
	case 2:
		goto aH
	default:
		f = bS
		j = G
		k = aa
		goto b
	}
aC:
	if aH&255 != 0 {
		f = F
		j = u
		k = bO
		goto b
	}
	aJ = 0
	aK = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if aK < aJ {
		f = F
		j = u
		k = aJ
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[22]))))
	bQ = 1
	if uint32(bQ) < uint32((dj-bQ)&255) {
		f = F
		j = u
		k = aJ
		goto b
	}
	aL = aK
	goto B
y:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aL = di
	goto B
aI:
	f = 0
	j = bR
	k = aa
	goto b
aL:
	f = 0
	j = bU
	k = aa
	goto b
D:
	bU = G + 1
	if aN&255 != 0 {
		ab = aN
		G = bU
		goto aJ
	}
	goto aL
C:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aN = dl
	goto D
aK:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if aM < 0 {
		goto A
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))))
	bT = 1
	if uint32(bT) < uint32((dk-bT)&255) {
		goto A
	}
	aN = aM
	goto D
aD:
	g = 0
	l = v
	n = aI
	goto c
E:
	g = ad
	l = I
	n = ac
	goto c
aM:
	g = ad
	l = I
	n = 1
	goto c
F:
	bZ = aq + 2
	ac = 0
	if aQ&255 == ac {
		goto aN
	}
	ad = aQ
	I = bZ
aO:
	if base.I32_extend8_s(ad) < 0 {
		goto G
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad&255)+uint32(_consts[22]))))
	switch b0 {
	case 0:
		goto G
	case 1:
		goto aP
	case 2:
		goto aM
	default:
		g = b0
		l = I
		n = ac
		goto c
	}
aE:
	if aI&255 != 0 {
		g = H
		l = v
		n = bW
		goto c
	}
	aO = 0
	aP = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aP < aO {
		g = H
		l = v
		n = aO
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[22]))))
	bY = 1
	if uint32(bY) < uint32((dn-bY)&255) {
		g = H
		l = v
		n = aO
		goto c
	}
	aQ = aP
	goto F
z:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aQ = dm
	goto F
aN:
	g = 0
	l = bZ
	n = ac
	goto c
aQ:
	g = 0
	l = b2
	n = ac
	goto c
H:
	b2 = I + 1
	if aS&255 != 0 {
		ad = aS
		I = b2
		goto aO
	}
	goto aQ
G:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aS = dp
	goto H
aP:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if aR < 0 {
		goto E
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[22]))))
	b1 = 1
	if uint32(b1) < uint32((do-b1)&255) {
		goto E
	}
	aS = aR
	goto H
aF:
	b3 = 255
	b4 = f&b3 - g&b3
	if b4 == 0 {
		ap = j
		aq = l
		aH = k
		aI = n
		goto aA
	}
	b5 = b4
	goto aG
r:
	ca = int32(uint32(aW+aX) >> 1)
	if U != ca {
		U = ca
		bK = aW
		bL = aX
		goto ac
	}
	goto t
af:
	*(*int32)(unsafe.Add(a, uint32(am))) = -122
	goto ag
ah:
	if uint32(b) <= 31 {
		goto aR
	}
	if uint32(b+128) <= 8 {
		goto aS
	}
	if uint32(b-65536) <= 34 {
		goto aT
	}
	if uint32(b-65792) <= 32 {
		goto aU
	}
	if uint32(b-66048) <= 13 {
		goto aV
	}
	if uint32(b-66304) <= 21 {
		goto aW
	}
	if uint32(b-66560) <= 8 {
		goto aX
	}
	if b&-2 == 66816 {
		goto aY
	}
	cb = 9005711
aZ:
	w = cb
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn2451(m, 0, b, 8576972, d+16)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	w = dw
	goto g
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	w = dx
	goto g
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	w = dy
	goto g
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	w = dz
	goto g
aV:
	dA = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	w = dA
	goto g
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	w = dB
	goto g
aX:
	dC = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	w = dC
	goto g
aY:
	dD = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	cb = dD
	goto aZ
aj:
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	s = V
	goto f
ak:
	dM = Fn27955(m, e)
	a = m.M
	if 60 <= uint32(dM) {
		goto a0
	}
	cf = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cg == cf {
		as = ae
		goto o
	}
	a0 = e
	K = cg
	ch = cf
	ag = ae
a1:
	L = a0 + 1
	if base.I32_extend8_s(K) < 0 {
		goto I
	}
	ci = 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(K&255)+uint32(_consts[22]))))
	switch cj {
	case 0:
		goto I
	case 1:
		goto a2
	case 2:
		x = L
		N = K
		O = ci
		goto k
	default:
	}
	x = L
	N = cj
	O = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(N)
	cn = ag + 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if co != 0 {
		a0 = x
		K = co
		ch = O
		ag = cn
		goto a1
	}
	as = cn
o:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dR)
	a8 = ae
	goto al
a0:
	*(*int32)(unsafe.Add(a, uint32(af))) = 15
	s = V
	goto f
p:
	x = W
	N = ar
	O = a7
	goto k
a3:
	a7 = 1
	goto p
J:
	if a3&255 == 0 {
		as = ag
		goto o
	}
	W = a0 + 2
	ar = a3
a4:
	if base.I32_extend8_s(ar) < 0 {
		goto K
	}
	a4 = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ar&255)+uint32(_consts[22]))))
	switch cl {
	case 0:
		goto K
	case 1:
		goto a5
	case 2:
		goto a3
	default:
		x = W
		N = cl
		O = a4
		goto k
	}
a2:
	if ch&255 != 0 {
		x = L
		N = K
		O = ci
		goto k
	}
	a1 = 0
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if a2 < a1 {
		x = L
		N = K
		O = a1
		goto k
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[22]))))
	ck = 1
	if uint32(ck) < uint32((dO-ck)&255) {
		x = L
		N = K
		O = a1
		goto k
	}
	a3 = a2
	goto J
I:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a3 = dN
	goto J
a6:
	as = ag
	goto o
L:
	if a6&255 != 0 {
		W = W + 1
		ar = a6
		goto a4
	}
	goto a6
K:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a6 = dQ
	goto L
a5:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if a5 < 0 {
		a7 = a4
		goto p
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[22]))))
	cm = 1
	if uint32((dP-cm)&255) <= uint32(cm) {
		a6 = a5
		goto L
	}
	a7 = a4
	goto p
ar:
	cT = 1
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(cR+cd<<(uint(cT)%32))+2)))
	s = cq + d8<<(uint(cT)%32)
	goto f
a7:
	s = 0
	goto f
an:
	cu = 0
	at = a8
	au = cq + ct<<1
	a9 = cu
	ba = cu
a8:
	y = at + 1
	P = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if P == 0 {
		goto a9
	}
	if P < 0 {
		goto M
	}
	cv = 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[22]))))
	switch cw {
	case 0:
		goto M
	case 1:
		goto ba
	case 2:
		h = P
		o = y
		p = cv
		goto d
	default:
	}
	h = cw
	o = y
	p = 0
d:
	z = au + 1
	cC = 0
	R = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if R == cC {
		goto bb
	}
	if R < 0 {
		goto N
	}
	cD = 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[22]))))
	switch cE {
	case 0:
		goto N
	case 1:
		goto bc
	case 2:
		i = R
		q = z
		r = cD
		goto e
	default:
	}
	i = cE
	q = z
	r = 0
e:
	if (i|h)&255 != 0 {
		goto bd
	}
	cM = cC
be:
	bl = cM
	goto ao
a9:
	h = 0
	o = y
	p = a9
	goto d
O:
	h = ai
	o = Q
	p = ah
	goto d
bf:
	h = ai
	o = Q
	p = 1
	goto d
P:
	cy = at + 2
	ah = 0
	if bd&255 == ah {
		goto bg
	}
	ai = bd
	Q = cy
bh:
	if base.I32_extend8_s(ai) < 0 {
		goto Q
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ai&255)+uint32(_consts[22]))))
	switch cz {
	case 0:
		goto Q
	case 1:
		goto bi
	case 2:
		goto bf
	default:
		h = cz
		o = Q
		p = ah
		goto d
	}
ba:
	if a9&255 != 0 {
		h = P
		o = y
		p = cv
		goto d
	}
	bb = 0
	bc = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if bc < bb {
		h = P
		o = y
		p = bb
		goto d
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[22]))))
	cx = 1
	if uint32(cx) < uint32((dV-cx)&255) {
		h = P
		o = y
		p = bb
		goto d
	}
	bd = bc
	goto P
M:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bd = dU
	goto P
bg:
	h = 0
	o = cy
	p = ah
	goto d
bj:
	h = 0
	o = cB
	p = ah
	goto d
R:
	cB = Q + 1
	if bf&255 != 0 {
		ai = bf
		Q = cB
		goto bh
	}
	goto bj
Q:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bf = dX
	goto R
bi:
	be = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if be < 0 {
		goto O
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[22]))))
	cA = 1
	if uint32(cA) < uint32((dW-cA)&255) {
		goto O
	}
	bf = be
	goto R
bb:
	i = 0
	q = z
	r = ba
	goto e
S:
	i = ak
	q = S
	r = aj
	goto e
bk:
	i = ak
	q = S
	r = 1
	goto e
T:
	cG = au + 2
	aj = 0
	if bi&255 == aj {
		goto bl
	}
	ak = bi
	S = cG
bm:
	if base.I32_extend8_s(ak) < 0 {
		goto U
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ak&255)+uint32(_consts[22]))))
	switch cH {
	case 0:
		goto U
	case 1:
		goto bn
	case 2:
		goto bk
	default:
		i = cH
		q = S
		r = aj
		goto e
	}
bc:
	if ba&255 != 0 {
		i = R
		q = z
		r = cD
		goto e
	}
	bg = 0
	bh = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if bh < bg {
		i = R
		q = z
		r = bg
		goto e
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[22]))))
	cF = 1
	if uint32(cF) < uint32((dZ-cF)&255) {
		i = R
		q = z
		r = bg
		goto e
	}
	bi = bh
	goto T
N:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bi = dY
	goto T
bl:
	i = 0
	q = cG
	r = aj
	goto e
bo:
	i = 0
	q = cJ
	r = aj
	goto e
V:
	cJ = S + 1
	if bk&255 != 0 {
		ak = bk
		S = cJ
		goto bm
	}
	goto bo
U:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bk = d1
	goto V
bn:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if bj < 0 {
		goto S
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[22]))))
	cI = 1
	if uint32(cI) < uint32((d0-cI)&255) {
		goto S
	}
	bk = bj
	goto V
bd:
	cK = 255
	cL = h&cK - i&cK
	if cL == 0 {
		at = o
		au = q
		a9 = p
		ba = r
		goto a8
	}
	cM = cL
	goto be
s:
	cS = int32(uint32(bn+bo) >> 1)
	if X != cS {
		X = cS
		cr = bo
		cs = bn
		goto am
	}
	goto a7
ap:
	*(*int32)(unsafe.Add(a, uint32(af))) = -122
	goto aq
as:
	if uint32(c) <= 31 {
		goto bp
	}
	if uint32(c+128) <= 8 {
		goto bq
	}
	if uint32(c-65536) <= 34 {
		goto br
	}
	if uint32(c-65792) <= 32 {
		goto bs
	}
	if uint32(c-66048) <= 13 {
		goto bt
	}
	if uint32(c-66304) <= 21 {
		goto bu
	}
	if uint32(c-66560) <= 8 {
		goto bv
	}
	if c&-2 == 66816 {
		goto bw
	}
	cU = 9005711
bx:
	A = cU
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn2451(m, 0, c, 8576972, d)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto l
bp:
	d9 = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[23])))
	A = d9
	goto h
bq:
	ea = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[24])))
	A = ea
	goto h
br:
	eb = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[25])))
	A = eb
	goto h
bs:
	ec = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[26])))
	A = ec
	goto h
bt:
	ed = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[27])))
	A = ed
	goto h
bu:
	ee = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[28])))
	A = ee
	goto h
bv:
	ef = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[29])))
	A = ef
	goto h
bw:
	eg = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[30])))
	cU = eg
	goto bx
}
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, az, d, b, U, V, z, h, A, W, q, aA, X, aB, Y, B int32
	var aC, r, f, i, j, C, Z, s, aD, aa, aE, ab, D, k, E, ac int32
	var t, aF, ad, aG, ae, F, af, u, ag, G, aH, H, ah, aI, aJ, aK int32
	var aL, v, ai, aM, aj, ak, l, I, al, w, aN, am, aO, an, J, ao int32
	var ap, aP, n, K, aq, aQ, aR, aS, L, aT, aU, aV, ar, aW, aX, N int32
	var aY, aZ, e, a0, as, at, o, x, O, P, Q, au, R, p, S, av int32
	var y, a1, aw, a2, ax, T, c, a3 int32
	var g int64
	_ = aH
	ay = m.G0
	m.G0 = ay - 32
	az = m.G0
	if az < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto g
	}
	d = l1
	b = l1
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch U {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		o = d
		x = b
		goto c
	case 13:
		goto j
	default:
	}
	if U != 93 {
		o = d
		x = b
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = b - d
	if uint32(V) < uint32(z+h) {
		goto k
	}
	Y = d
	B = z
l:
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2589
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = b
	c = b + 1
a:
	a3 = m.G0
	m.G0 = a3 + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = Q - P
	if uint32(au) < uint32(R+p) {
		goto t
	}
	ax = P
	T = R
u:
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + T
	c = Q
	goto a
g:
	P = l1
	Q = l1
	goto d
x:
	P = o
	Q = O
	goto d
c:
	O = x + 1
	if O != l2 {
		d = o
		b = O
		goto h
	}
	goto x
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aI == 1 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	if at == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = at + 1
	o = d
	x = b
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = b + 1
	if uint32(l2) <= uint32(i) {
		goto A
	}
	k = i - d
	if uint32(r) < uint32(f+k) {
		goto B
	}
	ae = d
	F = f
C:
	if k != 0 {
		goto D
	}
E:
	af = F + k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(af-1))) = uint8(u)
	ag = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aH = base.B2i32(G == u)
	if G == u {
		goto F
	}
	H = i
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = H
	if G == u {
		goto H
	}
	ah = b
I:
	o = H
	x = ah
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = h + V - A + 4096
	q = Fn3530(m, A, W)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + W
	X = q + (z - A)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aB
	B = X
	goto l
b:
	return 0
m:
	base.MemoryCopy(m, B, Y, h)
	goto n
A:
	j = b - d
	if uint32(r) < uint32(f+j) {
		goto J
	}
	ab = d
	D = f
K:
	if j != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2588
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + j
	c = i
	goto a
J:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = j + r - C + 4096
	s = Fn3530(m, C, Z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + Z
	aa = s + (f - C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aE
	D = aa
	goto K
L:
	base.MemoryCopy(m, D, ab, j)
	goto M
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = k + r - E + 4096
	t = Fn3530(m, E, ac)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + ac
	ad = t + (f - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = aG
	F = ad
	goto C
D:
	base.MemoryCopy(m, F, ae, k)
	goto E
F:
	H = ag
	goto G
H:
	ah = i
	goto I
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, aJ, aK, 12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aM != 0 {
		goto N
	}
	n = ai
	K = v
O:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = K
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aq
	if K == aq {
		e = n
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aQ&16 == 0 {
		goto P
	}
	L = n
Q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+44)))
	if aT&1 != 0 {
		goto R
	}
	ar = L
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, l0, ar, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	if N != 0 {
		e = N
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aZ != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
N:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = b - ak
	if uint32(aj) < uint32(v+l) {
		goto U
	}
	an = ak
	J = v
V:
	if l != 0 {
		goto W
	}
X:
	ao = J + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aP
	n = ap
	K = ao
	goto O
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = l + aj - I + 4096
	w = Fn3530(m, I, al)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + al
	am = w + (v - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = aO
	J = am
	goto V
W:
	base.MemoryCopy(m, J, an, l)
	goto X
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a0
	c = l2
	goto a
P:
	Fn3365(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = aS
	goto Q
R:
	Fn3366(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = aV
	goto S
T:
	c = l2
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13
	c = l2
	goto a
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = p + au - S + 4096
	y = Fn3530(m, S, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + av
	aw = y + (R - S)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aw
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ax = a2
	T = aw
	goto u
v:
	base.MemoryCopy(m, T, ax, p)
	goto w
}
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, u, J, h, v, l, K, i, w, x, n, j, k, L, N int32
	var y, e, f, O, P, Q, R, z, S, T, g, A, B, C, D, E int32
	var o, U, p, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, d, al, q, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, c, aC, r, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, F, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var s, aZ, t, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, b, G, bg int32
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto q
	}
	if uint32(l0) <= 1119 {
		h = l0<<1 + 22085152
		goto g
	}
	if l0 == 8254 {
		goto r
	}
	if uint32(l0+-8192) <= 4351 {
		h = l0<<1 + 22071008
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		h = l0<<1 + 22056160
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	if l0 < u {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	if J <= l0 {
		goto k
	}
	h = (l0-u)<<1 + 22138080
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if v != 0 {
		i = v
		goto l
	}
s:
	if l0 <= 65339 {
		goto t
	}
	switch l0 - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if l0 != 65340 {
		goto h
	}
	c = 8512
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aC<<8 != 512 {
		goto x
	}
y:
	F = -1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8), aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 0 {
		b = F
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c&255, aT)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV < 0 {
		b = F
		goto b
	}
d:
	G = 0
z:
	bg = m.G0
	m.G0 = bg + 32
	return G
q:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = b
	goto z
e:
	b = -1
	goto b
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aZ<<8 != 1024 {
		goto A
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, s&127, bc)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 0 {
		goto e
	}
	goto d
B:
	if 65535 < uint32(d) {
		s = d
		goto i
	}
	aX = Fn3927(m, l0, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 <= aX {
		goto d
	}
	goto e
n:
	if uint32(d-160) <= 63 {
		goto C
	}
	if 37502 < uint32(d) {
		goto B
	}
	c = d
	goto c
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if U != 0 {
		goto D
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, o, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto d
	}
	goto e
h:
	j = 22138544
	k = 1
F:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if L == l0 {
		goto G
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	if l0 == N {
		D = k
		goto o
	}
	y = k + 2
	if y != 95 {
		j = j + 4
		k = y
		goto F
	}
	e = 22139072
	f = 3
H:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if O == l0 {
		goto I
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	if l0 == P {
		goto J
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if l0 == Q {
		goto K
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	if l0 == R {
		g = f
		goto f
	}
	z = f + 4
	if z != 379 {
		e = e + 8
		f = z
		goto H
	}
	if l0 == 0 {
		goto L
	}
	S = Fn3927(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 <= S {
		goto d
	}
	goto e
l:
	w = 0
	if i&128 != 0 {
		goto M
	}
	x = w
N:
	if x != 0 {
		goto h
	}
	n = i & 65535
	if 127 < uint32(n) {
		d = n
		goto n
	}
	o = n
	goto j
k:
	l = l0 - 57344
	if 1879 < uint32(l) {
		goto s
	}
	K = base.I32_div_u_s(l&65535, int32(94))
	i = K*162 + l + 32545
	goto l
r:
	s = 65662
	goto i
M:
	x = base.B2i32(base.I32_extend16_s(i) < w)
	goto N
w:
	c = 8780
	goto c
v:
	c = 8562
	goto c
u:
	c = 8561
	goto c
O:
	c = 8514
	goto c
t:
	if l0 == 165 {
		goto P
	}
	if l0 == 8741 {
		goto O
	}
	if l0 != 65293 {
		goto h
	}
	c = 8541
	goto c
P:
	s = 65628
	goto i
p:
	if l0 != 0 {
		d = E
		goto n
	}
	o = 0
	goto j
o:
	E = D + 11553
	goto p
G:
	D = k - 1
	goto o
f:
	A = 65535
	B = 94
	C = base.I32_div_u_s(g&A, B)
	E = (g - C*B + C<<8 + 31009) & A
	goto p
J:
	g = f - 2
	goto f
K:
	g = f - 1
	goto f
I:
	g = f - 3
	goto f
L:
	o = 0
	goto j
a:
	return 0
D:
	p = -1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, 27, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		b = p
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, 40, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		b = p
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, 66, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		b = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto E
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if al<<8 != 1280 {
		goto Q
	}
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d-128, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= aA {
		goto d
	}
	goto e
Q:
	q = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, 27, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		b = q
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 40, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		b = q
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, 73, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1280
	goto R
x:
	r = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, 27, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		b = r
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 36, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		b = r
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, 66, aL)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		b = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	goto y
A:
	t = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, 27, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		b = t
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, 40, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		b = t
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, 74, a8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 0 {
		b = t
		goto b
	}
	goto m
	goto m
}
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ab, p, v, J, i, g, b, e, o, h, K, w, x, ac, L, q int32
	var N, O, r, ad, y, s, P, Q, c, z, A, ae, R, B, af, S int32
	var C, ag, T, D, ah, U, E, ai, V, F, aj, W, G, ak, X, H int32
	var al, Y, k, l, Z, am, aa, n, j, d, f, t, u, I int32
	ab = m.G0
	p = ab - 16
	m.G0 = p
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = v + J
	if J == 0 {
		goto e
	}
	if uint32(l3) < 2 {
		goto e
	}
	g = v
	b = l2
o:
	e = g + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.I32_extend8_s(o)
	if 0 <= h {
		goto p
	}
	if 29 < uint32((h+62)&255) {
		goto f
	}
	if uint32(i) <= uint32(e) {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if K&192 == 128 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = e
	f = b
a:
	t = f + 4
	if uint32(i) <= uint32(d) {
		u = d
		I = t
		goto g
	}
	if uint32(t) < uint32(l2+l3<<2-4) {
		g = d
		b = t
		goto o
	}
	u = d
	I = t
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - u
	m.G0 = p + 16
	return (I - l2) >> 2
e:
	u = v
	I = l2
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = e
	f = b
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = g + 2
	f = b
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(A) <= uint32(c) {
		goto r
	}
s:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+10)))
	if uint32(B) <= uint32(c) {
		goto t
	}
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+16)))
	if uint32(C) <= uint32(c) {
		goto v
	}
w:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+22)))
	if uint32(D) <= uint32(c) {
		goto x
	}
y:
	if l6 == 4 {
		n = c
		j = b
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+28)))
	if uint32(E) <= uint32(c) {
		goto z
	}
A:
	if l6 == 5 {
		n = c
		j = b
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+34)))
	if uint32(F) <= uint32(c) {
		goto B
	}
C:
	if l6 == 6 {
		n = c
		j = b
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+40)))
	if uint32(G) <= uint32(c) {
		goto D
	}
E:
	if l6 == 7 {
		n = c
		j = b
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+46)))
	if uint32(c) < uint32(H) {
		n = c
		j = b
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+44)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+42)))
	if al+(H-Y) < c {
		n = c
		j = b
		goto b
	}
	k = H
	l = Y
c:
	Z = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, c-k+l, p+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa == 0 {
		n = Z
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	n = Z
	j = b + 4
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	d = z
	f = j
	goto a
f:
	if h&-16 == -32 {
		goto G
	}
	if uint32((h+16)&255) <= 4 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = e
	f = b
	goto a
q:
	c = K&63 | o<<6&1984
	z = g + 2
	goto d
I:
	c = N&63 | (q<<6&4032 | o<<12&61440)
	z = g + 3
	goto d
G:
	if i-e <= 1 {
		goto J
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if q&192 != 128 {
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if base.B2i32(h == -32)&base.B2i32(uint32(q) < 160) != 0 {
		goto i
	}
	if h != -19 {
		goto j
	}
	if uint32(q) < 160 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = e
	f = b
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	if uint32(i) <= uint32(e) {
		d = e
		f = b
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	switch o - 224 {
	case 0:
		goto K
	default:
	case 13:
		goto L
	}
	if -65 < w {
		d = e
		f = b
		goto a
	}
k:
	x = g + 2
	if uint32(i) <= uint32(x) {
		d = x
		f = b
		goto a
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if ac < -64 {
		goto M
	}
	L = x
N:
	d = L
	f = b
	goto a
L:
	if w < -96 {
		goto k
	}
	d = e
	f = b
	goto a
K:
	if w&-32 == -96 {
		goto k
	}
	d = e
	f = b
	goto a
M:
	L = g + 3
	goto N
j:
	if N&192 == 128 {
		goto I
	}
	goto h
H:
	if i-e <= 2 {
		goto O
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if s&192 != 128 {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if base.B2i32(h == -16)&base.B2i32(uint32(s) < 144) != 0 {
		goto l
	}
	if h != -12 {
		goto m
	}
	if uint32(s) < 144 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = e
	f = b
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	if uint32(i) <= uint32(e) {
		d = e
		f = b
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(h == -16)&base.B2i32(143 < uint32(O)) != 0 {
		goto n
	}
	if base.B2i32(h == -12)&base.B2i32(uint32(O&255) < 144) != 0 {
		goto n
	}
	if 2 < uint32((h+15)&255) {
		d = e
		f = b
		goto a
	}
n:
	r = e
P:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -65 < ad {
		d = r
		f = b
		goto a
	}
	y = r + 1
	if uint32(y) < uint32(i) {
		r = y
		goto P
	}
	d = y
	f = b
	goto a
m:
	if Q&192 != 128 {
		goto h
	}
	if P&192 == 128 {
		c = P&63 | (Q<<6&4032 | (s<<12&258048 | o<<18&1835008))
		z = g + 4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = g + 3
	f = b
	goto a
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+2)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if c <= ae+(A-R) {
		k = A
		l = R
		goto c
	}
	goto s
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+8)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+6)))
	if c <= af+(B-S) {
		k = B
		l = S
		goto c
	}
	goto u
v:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+14)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+12)))
	if c <= ag+(C-T) {
		k = C
		l = T
		goto c
	}
	goto w
x:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+20)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+18)))
	if c <= ah+(D-U) {
		k = D
		l = U
		goto c
	}
	goto y
z:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+26)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+24)))
	if c <= ai+(E-V) {
		k = E
		l = V
		goto c
	}
	goto A
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+32)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+30)))
	if c <= aj+(F-W) {
		k = F
		l = W
		goto c
	}
	goto C
D:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+38)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+36)))
	if c <= ak+(G-X) {
		k = G
		l = X
		goto c
	}
	goto E
F:
	return 0
}
func Fn5466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, b, d, cv, aL, cw, aM, cx, cy, l, n, cz, cA, cB, aN, cC int32
	var aO, cD, aP, aQ, A, cE, cF, aR, V, B, aS, aT, W, aU, X, o int32
	var p, Y, cG, cH, aV, aW, aX, C, D, cI, cJ, cK, q, Z, aY, cL int32
	var cM, cN, aZ, cO, a0, cP, a1, a2, E, cQ, cR, a3, aa, F, a4, cS int32
	var cT, cU, cV, cW, cX, ab, cY, cZ, c0, a5, c1, a6, c2, c3, a7, G int32
	var a8, ac, a9, ad, r, s, ae, c4, c5, ba, bb, bc, H, I, c6, c7 int32
	var c8, bd, af, be, ag, t, u, ah, c9, da, bf, bg, bh, J, K, db int32
	var dc, dd, bi, de, bj, L, df, bk, dg, bl, i, bm, dh, di, ai, bn int32
	var dj, dk, bo, dl, dm, dn, do, dp, aj, dq, dr, bp, ds, dt, bq, br int32
	var bs, bt, ak, du, dv, c, v, dw, dx, dy, bu, dz, bv, dA, bw, bx int32
	var N, dB, dC, by, al, e, dD, am, bz, bA, bB, an, ao, bC, dE, bD int32
	var dF, bE, ap, bF, aq, bG, dG, bH, bI, bJ, bK, ar, as, bL, dH, bM int32
	var dI, bN, at, bO, au, bP, dJ, bQ, bR, av, aw, bS, dK, bT, dL, bU int32
	var ax, bV, ay, dM, bW, dN, bX, dO, bY, az, bZ, dP, dQ, dR, b0, dS int32
	var b1, dT, b2, b3, O, dU, dV, b4, aA, w, dW, x, f, b5, dX, dY int32
	var dZ, b6, d0, b7, d1, b8, b9, P, d2, d3, ca, aB, g, d4, Q, cb int32
	var d5, d6, d7, cc, d8, cd, d9, ce, cf, R, ea, eb, cg, aC, y, ch int32
	var ci, h, cj, ec, ed, aD, aE, ee, ck, aF, cl, S, T, ef, cm, eg int32
	var eh, cn, aG, co, aH, U, z, aI, aJ, ei, ej, ek, el, cp, em, cq int32
	var en, eo, ep, eq, er, es, aK, et, cr, cs, eu, ct, ev, ew, j, k int32
	var ex, ey, ez, eA, eB, eC, eD, eE int64
	_, _, _ = cY, dq, ec
	cu = m.G0
	b = cu - 96
	m.G0 = b
	d = Fn9462(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aL = 0
	Fn11252(m, d, aL, 4160, aL)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aM - 1
	if aM != 0 {
		goto q
	}
N:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	a8 = 8875294
	ac = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a9 == ac {
		H = a8
		I = ac
		goto f
	}
	ad = G + 1
	r = a8
	s = a9
O:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae == 0 {
		goto P
	}
	if s == ae {
		goto r
	}
	c4 = Fn27806(m, s)
	a = m.M
	c5 = Fn27806(m, ae)
	a = m.M
	if c4 == c5 {
		goto r
	}
	H = r
	I = s
f:
	c6 = Fn27806(m, I)
	a = m.M
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c8 = Fn27806(m, c7)
	a = m.M
	if c6-c8 != 0 {
		goto Q
	}
	bi = 2
R:
	Fn9438(m, l4)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bj = l2 + bi<<2
	L = bj + 76
	df = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if df != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	bq = 3
	if d == 0 {
		goto T
	}
	br = 16
	bs = l0 + br
	bt = b + 32
	ak = b + br
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	du = Fn5467(m, l2, b+80)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dw&4 != 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+(dA|v)<<2)))
	if bw == -1 {
		al = v
		goto g
	}
	bx = bw
W:
	N = bx + bv
	dB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dB != v {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if dC != 0 {
		goto s
	}
	e = N
t:
	if e == 0 {
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dD != 6 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bz == 7 {
		goto X
	}
	bH = am
	bI = bz
Y:
	if bI != 8 {
		goto h
	}
	bJ = bH + 16
	bK = 8847160
	if bJ == bK {
		goto Z
	}
	ar = bJ
	as = bK
	bL = 8
aa:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[33]))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[33]))))
	if bM == bN {
		goto ab
	}
	au = bM - bN
u:
	if au == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if dJ != 8 {
		goto h
	}
	bQ = bP + 16
	bR = 8847135
	if bQ == bR {
		goto ac
	}
	av = bQ
	aw = bR
	bS = 8
ad:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[33]))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[33]))))
	if bT == bU {
		goto ae
	}
	ay = bT - bU
w:
	if ay != 0 {
		goto h
	}
v:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	if bW == 112 {
		goto af
	}
	x = 0
	f = 1
ag:
	b5 = 0
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dX&4 != 0 {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+(d1|f)<<2)))
	if b8 == -1 {
		aB = b5
		goto i
	}
	b9 = b8
ai:
	P = b9 + b7
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if d2 != f {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if d3 != 0 {
		goto x
	}
	g = P
y:
	if g == 0 {
		goto b
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if d4 != 6 {
		goto b
	}
	Q = f + 1
	cb = 0
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d5&4 != 0 {
		goto aj
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+(d9|Q)<<2)))
	if ce == -1 {
		aC = cb
		goto j
	}
	cf = ce
ak:
	R = cf + cd
	ea = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ea != Q {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if eb != 0 {
		goto z
	}
	y = R
A:
	if y == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if x != 0 {
		goto al
	}
	ci = g
am:
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cj == 0 {
		goto an
	}
	aD = cj
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aE+(ee|aD)<<2)))
	if ck == -1 {
		goto ap
	}
	aF = ck + aE
	cl = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if cl == h {
		aH = aF
		goto B
	}
	S = aF
	T = cl
aq:
	ef = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if ef != aD {
		goto k
	}
	if T == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cm != eg {
		goto k
	}
	eh = Fn27942(m, T+16, h+16, cm)
	a = m.M
	if eh == 0 {
		aH = S
		goto B
	}
k:
	cn = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cn == -1 {
		goto ar
	}
	aG = cn + aE
	co = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if co != h {
		S = aG
		T = co
		goto aq
	}
	aH = aG
B:
	U = aH
C:
	if U == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	ex = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ey
	if bW == 112 {
		goto as
	}
	aI = bt
	aJ = ak
at:
	eB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = f + 2
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = b - -64
	ei = Fn10030(m, z, z+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != 0 {
		goto b
	}
	Fn11796(m, b - -64)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if el == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	em = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = em - 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	if cq != 0 {
		goto d
	}
au:
	en = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11795(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
d:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if ep != 0 {
		goto U
	}
	j = 0
	k = bq
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.G0 = b + 96
	return j
a:
	return 0
b:
	aK = 2
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if et == 0 {
		goto av
	}
	cr = -1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eu = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = eu - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		j = cr
		k = aK
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11795(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	j = cr
	k = aK
	goto c
e:
	Fn9438(m, l4)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn11312(m, d)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cx = Fn5467(m, l2, b+80)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = 0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if cz&4 != 0 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+(cD|n)<<2)))
	if aP == -1 {
		V = n
		goto l
	}
	aQ = aP
ax:
	A = aQ + aO
	cE = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cE != n {
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cF != 0 {
		goto D
	}
	B = A
E:
	if B == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	W = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if aU == W {
		C = aT
		D = W
		goto m
	}
	X = aS + 17
	o = aT
	p = aU
ay:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y == 0 {
		goto az
	}
	if p == Y {
		goto F
	}
	cG = Fn27806(m, p)
	a = m.M
	cH = Fn27806(m, Y)
	a = m.M
	if cG == cH {
		goto F
	}
	C = o
	D = p
m:
	cI = Fn27806(m, D)
	a = m.M
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cK = Fn27806(m, cJ)
	a = m.M
	if cI-cK != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 1
	aY = 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cL&4 != 0 {
		goto aA
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+(cP|Z)<<2)))
	if a1 == -1 {
		aa = aY
		goto n
	}
	a2 = a1
aB:
	E = a2 + a0
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cQ != Z {
		goto G
	}
	cR = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if cR != 0 {
		goto G
	}
	F = E
H:
	if F == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	cS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cT&128 != 0 {
		goto aC
	}
	cW = Fn9465(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ab = cW
aD:
	base.MemoryCopy(m, ab, l4+8, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	cY = Fn11292(m, d, a4+16, cS, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if c0 == 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto I
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11795(m, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = a7 - 1
	if a7 != 0 {
		goto q
	}
	goto N
l:
	B = V
	goto E
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(n) < uint32(cA) {
		goto aE
	}
aF:
	B = 0
	goto E
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = cB + 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	if cC != 0 {
		V = aN
		goto l
	}
	goto aF
aG:
	V = n
	goto l
D:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aR != -1 {
		aQ = aR
		goto ax
	}
	goto aG
aH:
	C = aW
	D = W
	goto m
az:
	C = o
	D = p
	goto m
F:
	aV = 1
	aW = o + aV
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aX != 0 {
		X = X + aV
		o = aW
		p = aX
		goto ay
	}
	goto aH
n:
	F = aa
	goto H
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(Z) < uint32(cM) {
		goto aI
	}
aJ:
	F = 0
	goto H
aI:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = cN + 16
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if cO != 0 {
		aa = aZ
		goto n
	}
	goto aJ
aK:
	aa = aY
	goto n
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a3 != -1 {
		a2 = a3
		goto aB
	}
	goto aK
aC:
	cU = Fn9436(m, 72)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ab = cU
	goto aD
aL:
	H = bb
	I = ac
	goto f
P:
	H = r
	I = s
	goto f
r:
	ba = 1
	bb = r + ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bc != 0 {
		ad = ad + ba
		r = bb
		s = bc
		goto O
	}
	goto aL
Q:
	bd = 8875305
	af = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if be == af {
		J = bd
		K = af
		goto o
	}
	ag = G + 1
	t = bd
	u = be
aM:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah == 0 {
		goto aN
	}
	if u == ah {
		goto J
	}
	c9 = Fn27806(m, u)
	a = m.M
	da = Fn27806(m, ah)
	a = m.M
	if c9 == da {
		goto J
	}
	J = t
	K = u
o:
	db = Fn27806(m, K)
	a = m.M
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dd = Fn27806(m, dc)
	a = m.M
	bi = base.B2i32(db-dd == 0)
	goto R
aO:
	J = bg
	K = af
	goto o
aN:
	J = t
	K = u
	goto o
J:
	bf = 1
	bg = t + bf
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bh != 0 {
		ag = ag + bf
		t = bg
		u = bh
		goto aM
	}
	goto aO
S:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bk != 0 {
		goto aP
	}
aQ:
	Fn11312(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	j = 0
	k = 3
	goto c
aP:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = 0
	i = dg
	bm = bk
aR:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dh&4 != 0 {
		goto aS
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ai = di
	bn = i + 24
aT:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if dj != 0 {
		goto aU
	}
aV:
	bp = bm - 1
	if bp != 0 {
		bl = ai
		i = bn
		bm = bp
		goto aR
	}
	goto aQ
aS:
	ai = bl
	bn = i + 16
	goto aT
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if dl&128 != 0 {
		goto aW
	}
	do = Fn9465(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aj = do
aX:
	base.MemoryCopy(m, aj, dk, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	dq = Fn11285(m, bo, ai, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aV
aW:
	dm = Fn9436(m, 72)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aj = dm
	goto aX
T:
	j = 0
	k = bq
	goto c
g:
	e = al
	goto t
V:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(v) < uint32(dx) {
		goto aY
	}
aZ:
	e = 0
	goto t
aY:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = dy + 0
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if dz != 0 {
		al = bu
		goto g
	}
	goto aZ
a0:
	al = v
	goto g
s:
	by = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if by != -1 {
		bx = by
		goto W
	}
	goto a0
af:
	az = 1
	bZ = 0
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dP&4 != 0 {
		goto a1
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+(dT|az)<<2)))
	if b2 == -1 {
		aA = bZ
		goto p
	}
	b3 = b2
a2:
	O = b3 + b1
	dU = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if dU != az {
		goto K
	}
	dV = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if dV != 0 {
		goto K
	}
	w = O
L:
	if w == 0 {
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if dW != 6 {
		goto b
	}
	x = w
	f = 2
	goto ag
h:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if dN == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = dO - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY == 0 {
		goto au
	}
	goto d
X:
	bA = am + 16
	bB = 8848424
	if bA == bB {
		goto a3
	}
	an = bA
	ao = bB
	bC = 7
a4:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[33]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[33]))))
	if bD == bE {
		goto a5
	}
	aq = bD - bE
M:
	if aq == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	bI = dG
	goto Y
a3:
	aq = 0
	goto M
a6:
	aq = 0
	goto M
a5:
	ap = 1
	bF = bC - ap
	if bF != 0 {
		an = an + ap
		ao = ao + ap
		bC = bF
		goto a4
	}
	goto a6
Z:
	au = 0
	goto u
a7:
	au = 0
	goto u
ab:
	at = 1
	bO = bL - at
	if bO != 0 {
		ar = ar + at
		as = as + at
		bL = bO
		goto aa
	}
	goto a7
ac:
	ay = 0
	goto w
a8:
	ay = 0
	goto w
ae:
	ax = 1
	bV = bS - ax
	if bV != 0 {
		av = av + ax
		aw = aw + ax
		bS = bV
		goto ad
	}
	goto a8
p:
	w = aA
	goto L
a1:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(az) < uint32(dQ) {
		goto a9
	}
ba:
	w = 0
	goto L
a9:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = dR + 16
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+8)))
	if dS != 0 {
		aA = b0
		goto p
	}
	goto ba
bb:
	aA = bZ
	goto p
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if b4 != -1 {
		b3 = b4
		goto a2
	}
	goto bb
i:
	g = aB
	goto y
ah:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(f) < uint32(dY) {
		goto bc
	}
bd:
	g = 0
	goto y
bc:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = dZ + f<<4
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+8)))
	if d0 != 0 {
		aB = b6
		goto i
	}
	goto bd
be:
	aB = b5
	goto i
x:
	ca = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ca != -1 {
		b9 = ca
		goto ai
	}
	goto be
j:
	y = aC
	goto A
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(Q) < uint32(d6) {
		goto bf
	}
bg:
	y = 0
	goto A
bf:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = d7 + Q<<4
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	if d8 != 0 {
		aC = cc
		goto j
	}
	goto bg
bh:
	aC = cb
	goto j
z:
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if cg != -1 {
		cf = cg
		goto ak
	}
	goto bh
al:
	ci = x
	goto am
an:
	ec = Fn11765(m, h)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = ed
	goto ao
ap:
	U = 0
	goto C
ar:
	U = 0
	goto C
as:
	ez = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = eA
	aI = b + 48
	aJ = bt
	goto at
av:
	j = -1
	k = aK
	goto c
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, R, a2, S, a3, a4, B, a5, a6, a7, a8, a9, d, f, ba int32
	var bb, bc, T, bd, U, be, V, W, q, bf, bg, X, C, r, Y, Z int32
	var D, aa, E, g, h, F, bh, bi, ab, ac, ad, s, t, bj, bk, bl int32
	var bm, ae, bn, af, bo, bp, bq, br, ag, bs, ah, bt, bu, bv, ai, bw int32
	var aj, bx, by, ak, bz, bA, bB, bC, al, bD, bE, am, an, ao, G, bF int32
	var ap, bG, aq, H, bH, bI, bJ, bK, bL, bM, bN, bO, bP, e, i, bQ int32
	var bR, bS, ar, bT, as, bU, at, au, u, bV, bW, av, I, v, j, bX int32
	var bY, bZ, b0, aw, b1, ax, ay, k, J, az, b2, b3, b4, aA, b5, aB int32
	var b6, aC, aD, w, b7, b8, aE, K, x, L, c, l, aF, b9, ca, cb int32
	var aG, cc, aH, cd, aI, aJ, y, ce, cf, aK, N, n, o, z, aL, cg int32
	var ch, ci, aM, cj, aN, ck, aO, aP, A, cl, cm, aQ, O, p, P, Q int32
	var cn, co, cp, cq, aR, cr, aS, cs, ct, cu, cv, cw, cx, aT, cy, aU int32
	var cz, cA, cB int32
	var cC, aV, aW, aX, cD, aY, aZ, a0, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM int64
	_ = bL
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = R - 1
	if R == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if a2 != 42 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	if cC == -1 {
		goto c
	}
	S = Fn11253(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	if aV != 0 {
		goto E
	}
	d = S
F:
	f = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&4 != 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(be|f)<<2)))
	if V == -1 {
		C = f
		goto e
	}
	W = V
H:
	q = W + U
	bf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bf != f {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bg != 0 {
		goto l
	}
	r = q
m:
	if r != 0 {
		goto I
	}
J:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bm == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11795(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
n:
	Fn9438(m, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
o:
	m.G0 = b + 128
	return
k:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[37]))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = b + 72
	al = l2 + 83024
	bD = Fn5912(m, l2, al)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD < 0 {
		goto b
	}
	am = 16
	an = l0 + am
	ao = b + 32
	G = b + am
K:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if bF != 42 {
		goto b
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	if cD == -1 {
		goto b
	}
	ap = Fn11253(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	if aY != 0 {
		goto L
	}
	e = ap
M:
	i = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bQ&4 != 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as+(bU|i)<<2)))
	if at == -1 {
		I = i
		goto f
	}
	au = at
O:
	u = au + as
	bV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bV != i {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bW != 0 {
		goto p
	}
	v = u
q:
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch bX - 7 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
r:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if b0 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax == 0 {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	cu = Fn5912(m, l2, al)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if 0 <= cu {
		goto K
	}
b:
	cw = 65535
	*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[37]))) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if cx == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11795(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
t:
	Fn9438(m, l3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
R:
	Fn9438(m, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
c:
	goto R
a:
	return
S:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bv == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bw - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11795(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ak - 1
	if ak == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	bz = Fn5912(m, l2, l2+83024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 0 <= bz {
		goto D
	}
	goto c
T:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if br == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bs - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11795(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[38])))
	aW = aV
U:
	B = Fn5458(m, a4, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if B == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9593(m, b+88, B, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9438(m, B)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aX = aW - 1
	if aX != 0 {
		aW = aX
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = a9
	goto F
e:
	r = C
	goto m
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(bb) {
		goto V
	}
W:
	r = 0
	goto m
V:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = bc + 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if bd != 0 {
		C = T
		goto e
	}
	goto W
X:
	C = f
	goto e
l:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X != -1 {
		W = X
		goto H
	}
	goto X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if aa == D {
		s = Z
		t = D
		goto g
	}
	E = Y + 17
	g = Z
	h = aa
Y:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		goto Z
	}
	if h == F {
		goto v
	}
	bh = Fn27806(m, h)
	a = m.M
	bi = Fn27806(m, F)
	a = m.M
	if bh == bi {
		goto v
	}
	s = g
	t = h
g:
	bj = Fn27806(m, t)
	a = m.M
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bl = Fn27806(m, bk)
	a = m.M
	if bj-bl == 0 {
		goto S
	}
	goto J
aa:
	s = ac
	t = D
	goto g
Z:
	s = g
	t = h
	goto g
v:
	ab = 1
	ac = g + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad != 0 {
		E = E + ab
		g = ac
		h = ad
		goto Y
	}
	goto aa
L:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[38])))
	aZ = aY
ab:
	H = Fn5458(m, aq, b+124)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if H != 0 {
		goto ac
	}
	Fn9588(m, b+88, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ad:
	a0 = aZ - 1
	if a0 != 0 {
		aZ = a0
		goto ab
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = bP
	goto M
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5459(m, aq, H, bI, b+104)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bL = Fn11300(m, bK, b+104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn9438(m, H)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ad
f:
	v = I
	goto q
N:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(i) < uint32(bR) {
		goto ae
	}
af:
	v = 0
	goto q
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = bS + 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bT != 0 {
		I = ar
		goto f
	}
	goto af
ag:
	I = i
	goto f
p:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if av != -1 {
		au = av
		goto O
	}
	goto ag
s:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11795(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ay != 112 {
		goto ah
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = 1
	az = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if b2&4 != 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+(b6|J)<<2)))
	if aC == -1 {
		K = az
		goto h
	}
	aD = aC
aj:
	w = aD + aB
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b7 != J {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if b8 != 0 {
		goto x
	}
	x = w
y:
	if x == 0 {
		goto b
	}
	L = x
	c = 2
ak:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aF = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if b9&4 != 0 {
		goto al
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+(cd|c)<<2)))
	if aI == -1 {
		N = aF
		goto i
	}
	aJ = aI
am:
	y = aJ + aH
	ce = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ce != c {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cf != 0 {
		goto z
	}
	n = y
A:
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	z = c + 1
	aL = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if cg&4 != 0 {
		goto an
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+(ck|z)<<2)))
	if aO == -1 {
		O = aL
		goto j
	}
	aP = aO
ao:
	A = aP + aN
	cl = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cl != z {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cm != 0 {
		goto B
	}
	p = A
C:
	if p == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	if ay == 112 {
		goto ap
	}
	P = G
	Q = ao
aq:
	cJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(P))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = c + 2
	cn = Fn10030(m, l3+8, l3+56)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto b
	}
	Fn11796(m, b+72)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if cq == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cr - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto d
	}
	goto s
P:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(j+19)))
	if bY^1936942445|(bZ^1701273971) == 0 {
		goto w
	}
	goto r
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if cE != 7306916068917079408 {
		goto r
	}
	goto w
ah:
	L = 0
	c = 1
	goto ak
h:
	x = K
	goto y
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(J) < uint32(b3) {
		goto ar
	}
as:
	x = 0
	goto y
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = b4 + 16
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if b5 != 0 {
		K = aA
		goto h
	}
	goto as
at:
	K = az
	goto h
x:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aE != -1 {
		aD = aE
		goto aj
	}
	goto at
i:
	n = N
	goto A
al:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(c) < uint32(ca) {
		goto au
	}
av:
	n = 0
	goto A
au:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = cb + c<<4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if cc != 0 {
		N = aG
		goto i
	}
	goto av
aw:
	N = aF
	goto i
z:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aK != -1 {
		aJ = aK
		goto am
	}
	goto aw
j:
	p = O
	goto C
an:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(z) < uint32(ch) {
		goto ax
	}
ay:
	p = 0
	goto C
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = ci + z<<4
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if cj != 0 {
		O = aM
		goto j
	}
	goto ay
az:
	O = aL
	goto j
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aQ != -1 {
		aP = aQ
		goto ao
	}
	goto az
ap:
	cH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cI
	P = ao
	Q = b + 48
	goto aq
}
func Fn6751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, b, ai, aj, c, ak, al, am, I, an, ao, z, d, ap, q, aq int32
	var ar, as, at, k, au, av, aw, A, ax, J, ay, B, r, K, az, C int32
	var aA, L, D, E, F, aB, s, N, O, P, Q, e, aC, l, aD, R int32
	var aE, aF, f, aG, aH, g, h, G, t, S, n, o, aI, T, aJ, U int32
	var i, u, v, aK, aL, j, aM, aN, V, aO, aP, W, aQ, X, Y, Z int32
	var aR, w, aS, aT, x, aU, aV, p, aW, aX, aY, H, aZ, a0, a1, aa int32
	var y, a2, a3, ab, a4, ac, a5, a6, ad, a7, ae, a8, a9, ba, af, bb int32
	var ag, bc, bd int32
	_ = as
	ah = m.G0
	b = ah - 32
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ak) {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I != 0 {
		z = I
		goto f
	}
	an = Fn11534(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = an
f:
	d = Fn11278(m, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = c - 4148
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	switch aq {
	case 0, 2:
		goto g
	case 1:
		goto q
	default:
	}
h:
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	A = 6
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	ax = *(*int32)(unsafe.Add(a, _consts[39]))
	J = 8
	Fn6886(m, ax, 8827543, J, d, b+J)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = c - 4152
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	if r != 0 {
		goto r
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X == 1 {
		goto t
	}
	aa = X
u:
	if aa == 2 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
x:
	m.G0 = b + 32
	return
o:
	Fn9523(m)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto x
	}
a:
	return
p:
	al = Fn11495(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = al
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if au&64 != 0 {
		A = 6
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	A = 262
	goto i
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c-4104))))
	if ar == 0 {
		goto h
	}
	as = Fn6721(m, c-4168)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto g
r:
	K = 1
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az != K {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA != 23125776 {
		goto c
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	D = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if E == L {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if F == 0 {
		goto j
	}
	if D == 0 {
		P = F
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)+60))
	N = aB
	O = F
z:
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	P = O
y:
	Q = P
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto B
	}
	l = Fn9485(m, e&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	R = l + 16
	if e != 0 {
		goto C
	}
D:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(e+R))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	g = aF
	h = l
k:
	G = 0
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t == G {
		i = g
		u = h
		v = G
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(S) <= uint32(t) {
		i = g
		u = h
		v = G
		goto d
	}
	n = S + (t ^ -1)
	o = Fn9485(m, n&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	T = o + 16
	if n != 0 {
		goto E
	}
F:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(n+T))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	j = h
l:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aM&64 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	V = aN - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	Fn9438(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	W = 8
	Fn6886(m, aP, 8827734, W, d, b+W)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	if v != 0 {
		goto b
	}
	j = u
	goto l
m:
	i = U
	u = 0
	v = K
	goto d
c:
	f = *(*int32)(unsafe.Add(a, uint32(c-4160)))
	if f == 0 {
		U = r
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aG&64 != 0 {
		g = r
		h = f
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	g = r
	h = f
	goto k
j:
	s = 0
	if D == s {
		Q = s
		goto A
	}
	N = s
	O = s
	goto z
B:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	U = aC
	goto m
C:
	base.MemoryCopy(m, R, Q, e)
	goto D
E:
	base.MemoryCopy(m, T, g+t+17, n)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	if v == 0 {
		j = u
		goto l
	}
	goto b
t:
	Y = 2
	Z = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if Z == 0 {
		x = Y
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aR != 23125776 {
		x = Y
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c-4160)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aS&64 != 0 {
		x = 6
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	x = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aU = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn6886(m, aU, 8990712, 4, d, b+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c-4124)))
	if p != 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	H = 6
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	aZ = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn6886(m, aZ, 8827552, 11, d, b+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = a1
	goto u
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aW&64 != 0 {
		H = 6
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
	H = 262
	goto n
v:
	y = *(*int32)(unsafe.Add(a, uint32(c-4116)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if a2&64 != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	ab = 262
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	a4 = *(*int32)(unsafe.Add(a, _consts[42]))
	ac = 8
	Fn6886(m, a4, 8866683, ac, d, b+ac)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c-4060))))
	ad = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a7&64 != 0 {
		goto K
	}
	ae = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6886(m, a8, 8599704, 9, d, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c-4059))))
	af = *(*int32)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bb&64 != 0 {
		goto M
	}
	ag = 262
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	bc = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6886(m, bc, 8803570, 9, d, b+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto w
I:
	ab = 6
	goto J
K:
	ae = 6
	goto L
M:
	ag = 6
	goto N
}
func Fn7087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, I, aq, ar, as, at, g, au, av, k, aw, ax, w, ay, az int32
	var aA, aB, aC, aD, J, x, d, K, l, aE, y, aF, L, aG, aH, aI int32
	var N, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, c, O, aT, aU, z int32
	var A, aV, P, B, Q, n, o, aW, R, aX, aY, S, C, T, D, p int32
	var q, U, aZ, a0, a1, V, a2, W, a3, X, Y, r, a4, a5, Z, E int32
	var s, a6, a7, F, a8, a9, aa, ba, t, bb, bc, bd, be, bf, bg, ab int32
	var ac, bh, bi, bj, bk, bl, bm, h, i, bn, j, u, ad, ae, e, af int32
	var ag, bo, ah, bp, ai, bq, br, G, aj, v, ak, bs, al, am, bt, an int32
	var ao, bu, f, bv, bw, bx, H, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO int32
	_, _ = aT, bN
	ap = m.G0
	b = ap - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	ar = Fn9560(m, aq, 8580241, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	au = Fn8012(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aw != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ax != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 2
	w = Fn8017(m, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = Fn8018(m, w, b+68, g+az, b - -64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC != 4 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < 0 {
		goto b
	}
	if x != 0 {
		goto o
	}
	f = J
p:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bv != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bw != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bx != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 3
	H = Fn8017(m, b - -64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = Fn8018(m, H, b+68, g+bz, b - -64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bC != 7 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9568(m, I, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8013(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
c:
	m.G0 = b + 80
	return
a:
	return
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8013(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = bK - bL
	bM = *(*int32)(unsafe.Add(a, _consts[44]))
	bN = Fn10001(m, bM, 0, 8540904, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
o:
	d = I + -64
	K = x + 1
q:
	l = Fn8017(m, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aF != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch L - 67 {
	case 0, 12:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto b
	default:
	}
	if L != 114 {
		goto b
	}
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = Fn8018(m, l, b+68, g+aG, b - -64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aJ == 44 {
		goto s
	}
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN != 8 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = Fn7066(m, b+56, d, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ&4 != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W+(a3|q)<<2)))
	if X == -1 {
		E = U
		goto d
	}
	Y = X
x:
	r = Y + W
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a4 != q {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a5 != 0 {
		goto g
	}
	s = r
h:
	if s == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	t = a6
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if bb != 0 {
		goto z
	}
A:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn8016(m, b - -64, b+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
i:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bg != 0 {
		goto B
	}
	ab = 0
C:
	ac = Fn7064(m, d, bf, ab)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ac != 0 {
		goto D
	}
	Fn11796(m, b+40)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if bj == 0 {
		goto b
	}
E:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8013(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = bu
	goto p
D:
	h = b + 40
	i = ac + 8
	bn = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	j = bn + 32
G:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u <= 0 {
		goto j
	}
	ad = u & 3
	ae = 0
	if 4 <= uint32(u) {
		goto H
	}
	aj = ae
I:
	v = j + aj<<2 + 8
	ak = ad
J:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == bs {
		goto K
	}
L:
	al = ak - 1
	if al != 0 {
		v = v + 4
		ak = al
		goto J
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if am != 0 {
		j = am
		goto G
	}
	Fn11796(m, b+40)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	an = 1
	ao = K - an
	if uint32(an) < uint32(ao) {
		K = ao
		goto q
	}
	goto F
f:
	Fn11796(m, b+40)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = Fn8018(m, b+40, b+68, g+aK, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto f
	}
	goto t
u:
	Fn11796(m, b+40)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if aS != 0 {
		goto E
	}
	goto b
k:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto l
	}
	Fn9438(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	if F == 0 {
		goto i
	}
	t = F
	goto y
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	F = a7
	goto k
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto N
	}
	z = O
O:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A+(aV|z)<<2)))
	if P == -1 {
		goto P
	}
	B = P + A
	Q = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Q == c {
		D = B
		goto m
	}
	n = B
	o = Q
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aW != z {
		goto e
	}
	if o == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != aX {
		goto e
	}
	aY = Fn27942(m, o+16, c+16, R)
	a = m.M
	if aY == 0 {
		D = n
		goto m
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S == -1 {
		goto R
	}
	C = S + A
	T = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if T != c {
		n = C
		o = T
		goto Q
	}
	D = C
m:
	p = D
n:
	if p != 0 {
		goto M
	}
	F = 0
	goto k
N:
	aT = Fn11765(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aU
	goto O
P:
	p = 0
	goto n
R:
	p = 0
	goto n
d:
	s = E
	goto h
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(q) < uint32(a0) {
		goto S
	}
T:
	s = 0
	goto h
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = a1 + q<<4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if a2 != 0 {
		E = V
		goto d
	}
	goto T
U:
	E = U
	goto d
g:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Z != -1 {
		Y = Z
		goto x
	}
	goto U
z:
	Fn8016(m, b - -64, t+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto A
B:
	ab = b + 40
	goto C
H:
	e = j + 20
	af = ae
V:
	ag = e - 12
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if h == bo {
		goto W
	}
X:
	ah = e - 8
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if h == bp {
		goto Y
	}
Z:
	ai = e - 4
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if h == bq {
		goto aa
	}
ab:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == br {
		goto ac
	}
ad:
	G = af + 4
	if u&2147483644 != G {
		e = e + 16
		af = G
		goto V
	}
	if ad == 0 {
		goto j
	}
	aj = G
	goto I
W:
	*(*int32)(unsafe.Add(a, uint32(ag))) = i
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(ah))) = i
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto ad
K:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	goto L
}
func Fn7554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, l, aj, t, ak, al, G, am, an, u, ao, ap, H, aq int32
	var ar, v, as, at, I, J, au, K, n, e, av, aw, ax, w, ay, az int32
	var aA, x, aB, f, aC, aD, L, aE, N, y, aF, aG, O, aH, aI, P int32
	var Q, z, h, A, g, aJ, aK, R, aL, aM, o, S, aN, aO, T, p int32
	var U, aP, aQ, V, i, W, q, aR, aS, X, aT, Y, aU, Z, aa, ab int32
	var j, ac, r, ad, aV, s, B, aW, ae, aX, aY, aZ, a0, af, ag, ah int32
	var ai, C, D, E, F, a1 int32
	var k int64
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 11
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(l) {
		goto m
	}
	if l == 0 {
		n = d
		goto c
	}
	t = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 4 {
		goto n
	}
	G = 1
	am = Fn9548(m, t, c+-52, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		ah = t
		ai = G
		goto g
	}
o:
	if l == 1 {
		n = d
		goto c
	}
	u = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto p
	}
	H = 2
	aq = Fn9548(m, u, c+-56, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		ah = u
		ai = H
		goto g
	}
q:
	if l != 3 {
		n = d
		goto c
	}
	v = l0 + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if as == 6 {
		goto r
	}
	I = 3
	J = Fn9542(m, v, I)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto h
	}
	C = v
	D = I
	E = 4
	F = 9
i:
	Fn9525(m, F, D, 0, E, C)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
m:
	Fn9524(m, 0, 3)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		C = d
		D = d
		E = 0
		F = 1
		goto i
	}
a:
	return
g:
	C = ah
	D = ai
	E = 0
	F = 9
	goto i
c:
	e = Fn7545(m, n, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = ax & 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32(aw != 0) & base.B2i32(w != 16) & base.B2i32(uint32(e) < 9)
	ay = Fn11253(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != 0 {
		goto s
	}
	if w != 0 {
		goto t
	}
	Q = 23074672
u:
	z = c + -48 | 1
	h = 0
v:
	A = Q + h*12
	g = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if g == 0 {
		goto b
	}
	switch h - 34 {
	case 0:
		goto w
	default:
	case 5:
		goto x
	}
j:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(h)
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	aL = 38
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aM == R {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V == 0 {
		goto b
	}
	i = g + 12
	W = 1
B:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+8))))
	aR = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aR)
	if q != 0 {
		goto C
	}
D:
	X = c + -48
	aT = 59
	*(*uint8)(unsafe.Add(a, uint32(X+q)+1)) = uint8(aT)
	Y = 2
	Fn9578(m, l1, c+-9, Y, X, q+Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Z = W + 1
	if uint32(Z) <= uint32(V) {
		i = i + 12
		W = Z
		goto B
	}
b:
	aa = h + 1
	if aa != 64 {
		h = aa
		goto v
	}
	goto d
n:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	goto q
h:
	n = K + 16
	goto c
r:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	K = at
	goto h
E:
	if e != 1 {
		goto F
	}
	ab = 4
G:
	j = d
H:
	ac = *(*int32)(unsafe.Add(a, uint32(x+j<<2)))
	if ac != 22921888 {
		goto I
	}
J:
	if e == 1 {
		goto d
	}
	if uint32(j) < 29 {
		j = j + 1
		goto H
	}
	goto d
s:
	if w == 48 {
		goto K
	}
	x = 23013360
L:
	if uint32(e) < 2 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[45])))
	f = 0
M:
	switch f - 34 {
	case 0:
		goto N
	default:
	case 5:
		goto O
	}
k:
	L = 4
	aE = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>(uint(L)%32))&268435452)))
	N = 63
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aE+f&N<<1))))
	aF = *(*int32)(unsafe.Add(a, uint32(x+int32(uint32(y)>>10)&60)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+int32(uint32(y)>>(uint(L)%32))&252)))
	O = aG + y&N*12
	aH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aH == 0 {
		goto f
	}
	Fn7555(m, O, f, e, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	P = f + 1
	if P != 256 {
		f = P
		goto M
	}
	goto d
K:
	x = 23013232
	goto L
N:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aD&2 == 0 {
		goto f
	}
	goto k
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aC&1 != 0 {
		goto k
	}
	goto f
t:
	Q = 23010192
	goto u
w:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aK&2 == 0 {
		goto b
	}
	goto j
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aJ&1 != 0 {
		goto j
	}
	goto b
y:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	if o != 0 {
		goto P
	}
Q:
	S = c + -48
	aN = 59
	*(*uint8)(unsafe.Add(a, uint32(S+o)+1)) = uint8(aN)
	Fn9578(m, l1, c+-9, 1, S, o+2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
P:
	base.MemoryCopy(m, z, g, o)
	goto Q
z:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if p != 0 {
		goto R
	}
S:
	U = c + -48
	aP = 59
	*(*uint8)(unsafe.Add(a, uint32(U+p)+1)) = uint8(aP)
	Fn9578(m, l1, c+-9, 1, U, p+2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto A
R:
	base.MemoryCopy(m, z, T, p)
	goto S
C:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, z, aS, q)
	goto D
F:
	ab = 64
	goto G
I:
	r = 0
T:
	ad = ac + r<<2
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aV != 22922144 {
		goto U
	}
V:
	ag = r + 1
	if ag != ab {
		r = ag
		goto T
	}
	goto J
U:
	s = r<<6 | j<<12
	B = 4
W:
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aW + B
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aX == 0 {
		goto e
	}
	switch s - 34 {
	case 0:
		goto X
	default:
	case 5:
		goto Y
	}
l:
	Fn7555(m, ae-4, s, e, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
e:
	af = B + 12
	if af != 772 {
		s = s + 1
		B = af
		goto W
	}
	goto V
X:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aZ&2 == 0 {
		goto e
	}
	goto l
Y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aY&1 != 0 {
		goto l
	}
	goto e
	goto e
}
func Fn8537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var d, ad, b, ae, C, af, w, ag, ah, e, D, ai, l, x, aj, ak int32
	var f, g, al, am, an, E, ao, ap, h, F, p, y, G, H, aq, z int32
	var I, ar, J, as, q, at, K, au, L, N, av, aw, j, ax, ay, az int32
	var aA, aB, O, n, aC, aD, aE, aF, aG, aH, aI, aJ, P, c, A, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, Q, R, aU, S, aV, aW, aX int32
	var aY, aZ, T, a0, a1, a2, a3, a4, a5, a6, U, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, V, k, bh, bi, W, o, bj, bk, r, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, X, bv, Y, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, s, bF, bG, bH, bI, Z, bJ, bK, bL, t, bM, i int32
	var bN, u, v, bO, aa int32
	var ab, B, bP, ac int64
	_, _, _, _, _, _, _, _, _ = ag, ao, ay, aA, br, bt, bx, bz, bD
	d = 0
	ad = m.G0
	b = ad - 12624
	m.G0 = b
	if l3 < 0 {
		goto o
	}
	B = l3
p:
	C = Fn9457(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ag = Fn11805(m, b+104, l2, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		u = e
		v = d
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		u = e
		v = d
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ai != 47 {
		goto q
	}
	f = e + 1
g:
	g = Fn27955(m, f)
	a = m.M
	if 4095 < uint32(g) {
		u = e
		v = d
		goto f
	}
	al = Fn27664(m, l0, B, 0, b+12416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		i = d
		goto c
	}
	if uint32(g) < 2 {
		goto i
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+g-1))))
	if an != 47 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	E = 0
	ao = Fn11843(m, b+4216, E, 8561871, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = f
	A = E
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aL = Fn9261(m, aK, 2, b+12480, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 <= aL {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aO = Fn9260(m, aN, 511, 9, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Fn9438(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aS&64 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		t = c
		goto d
	}
b:
	i = d
c:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = bN
	v = i
f:
	Fn9438(m, u)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aa = v
s:
	m.G0 = b + 12624
	return aa
o:
	ab = Fn27593(m, l0, l2, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ab < 0 {
		aa = d
		goto s
	}
	B = ab
	goto p
a:
	return 0
q:
	l = D
t:
	x = l + e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aj != 47 {
		goto u
	}
	if l == 1 {
		f = e
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if ak == 46 {
		f = x + 1
		goto g
	}
v:
	l = l - 1
	goto t
u:
	if l != 1 {
		goto v
	}
	f = e
	goto g
d:
	Fn9438(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
i:
	if g != 0 {
		goto w
	}
x:
	h = b + 112
	F = 0
	if g == F {
		goto y
	}
	p = h + g
	y = F
z:
	G = y + (p - 1)
	if uint32(G) < uint32(h) {
		goto A
	}
	H = y - 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aq == 47 {
		y = H
		goto z
	}
	z = H
B:
	I = z + (p - 1)
	if uint32(I) < uint32(h) {
		goto C
	}
	J = z - 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if as != 47 {
		z = J
		goto B
	}
	q = J
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	if at != 47 {
		goto E
	}
	K = q - 1
	if uint32(h) <= uint32(p+K) {
		q = K
		goto D
	}
	au = 47
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(au)
	j = 1
e:
	if j != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	ay = Fn11843(m, b+4216, 0, 8580213, b - -64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
H:
	O = 0
	n = Fn7854(m, f, g, O, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	aE = Fn8907(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Fn9438(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aI&64 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	P = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto b
	}
	t = n
	goto d
w:
	base.MemoryCopy(m, b+112, f, g)
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 112
	aA = Fn11843(m, b+4216, 0, 8561871, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto H
y:
	j = 0
	goto e
A:
	aw = 47
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aw)
	j = 1
	goto e
C:
	ar = 46
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ar)
	j = 1
	goto e
E:
	L = g + q
	N = 1
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(L+h+N))) = uint8(av)
	j = L + N
	goto e
F:
	if j != 1 {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ax != 46 {
		goto k
	}
	goto G
I:
	c = n
	A = 1
	goto r
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if A == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 16
	S = Fn11843(m, b+4220, 0, 8561871, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if S == 0 {
		goto K
	}
	if 4097 <= uint32(S) {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	a9 = Fn8907(m, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto M
	}
	k = Fn27577(m, l0, B, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if k == 0 {
		s = d
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	W = 0
	o = Fn9264(m, bi, 8993324, 8, W, W)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if o != 0 {
		goto l
	}
	bD = Fn27566(m, k)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = d
h:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	Fn9438(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bH&64 != 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bI - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
m:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Fn9438(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	i = s
	goto c
J:
	Fn9438(m, R)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = 1
	goto c
K:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Fn9438(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T == 0 {
		t = c
		goto d
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8924(m, 0, 2, 9236022, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	Fn9438(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Fn9438(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a5&64 != 0 {
		i = d
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	U = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		i = d
		goto c
	}
	Fn9438(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	i = d
	goto c
M:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	Fn9438(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Fn9438(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bf&64 != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bg - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V == 0 {
		t = c
		goto d
	}
	goto b
l:
	bP = Fn27579(m, k, b+4224, 8192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = base.I32_wrap_i64(bP)
	if 0 < r {
		goto N
	}
	if 0 <= r {
		goto O
	}
P:
	bn = Fn8538(m, k, b+88)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto Q
	}
R:
	br = Fn9230(m, o, 3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn27566(m, k)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	s = d
	goto h
O:
	X = *(*int32)(unsafe.Add(a, uint32(o)+40))
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	if Y != 0 {
		goto S
	}
n:
	bz = Fn9230(m, o, 3)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn27566(m, k)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = base.B2i32(bB == 0)
	goto h
N:
	bl = Fn9240(m, o, b+4224, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == r {
		goto l
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	Fn8924(m, 0, 2, 9281893, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto R
S:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	bw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	bx = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, X, bw, 1, b+88, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn9181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var az, b, aA, aB, n, o, aC, aD, c, j, p, X, aE, k, f, C int32
	var Y, aF, D, aG, aH, aI, Z, aJ, aK, aL, E, F, v, aa, ab, g int32
	var q, r, l, aM, aN, aO, ac, aP, w, G, ad, aQ, ae, H, af, I int32
	var aR, ag, aS, aT, J, x, aU, aV, ah, aW, aX, aY, aZ, K, ai, a0 int32
	var aj, L, s, a1, N, t, h, O, P, a2, Q, a3, R, a4, ak, al int32
	var a5, y, S, am, an, T, a6, u, U, ao, z, a7, ap, d, a8, a9 int32
	var V, ba, bb, i, bc, bd, aq, be, bf, bg, bh, W, ar, as, bi, bj int32
	var bk, bl, bm, bn, bo, A, at, au, av, B, bp, bq, br, aw, bs, ax int32
	var bt, bu, bv, ay, bw, e int32
	var bx, by, bz int64
	_, _ = bg, bi
	az = m.G0
	b = az - 16
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if aA^1635017060|(aB^58) != 0 {
		e = 0
		goto b
	}
	n = l1 + 5
	o = Fn27955(m, n)
	a = m.M
	if uint32(o) < 2 {
		c = n
		j = o
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC != 47 {
		c = n
		j = o
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aD != 47 {
		c = n
		j = o
		goto d
	}
	c = l1 + 7
	j = o - 2
d:
	p = Fn27941(m, c, 44, j)
	a = m.M
	if p == 0 {
		goto k
	}
	if p != c {
		goto l
	}
	aY = Fn11253(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	K = j
g:
	ai = 0
	Fn9574(m, b, 9180715, 6, ai)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = 1
	L = K - aj
	s = Fn9495(m, p+aj, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if L != 0 {
		goto m
	}
	T = s
n:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a6)
	u = ai
	U = s
	ao = T - s
o:
	z = Fn9493(m, 1, 40)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 4294967295
	d = Fn9228(m, 23125904, z, ap, 8993324)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a9 | 2
	V = Fn9458(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 0
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(V))) = bb
	i = Fn9228(m, 23125868, V, 0, 8993324)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	bd = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aq = bd | 2
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	be = int32(*(*uint16)(unsafe.Add(a, uint32(i)+64)))
	bf = be | 16
	*(*uint16)(unsafe.Add(a, uint32(i)+64)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = aq | 128
	bg = Fn9171(m, d, U, ao)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if ar != 0 {
		goto p
	}
	A = W
q:
	at = d + 66
	au = 15
	av = Fn27955(m, l2)
	a = m.M
	if uint32(au) <= uint32(av) {
		goto r
	}
	B = av
s:
	if B != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23125940
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(B+at))) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bq == 114 {
		goto v
	}
	aw = 0
w:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aw
	bz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bz
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bs
	if u != 0 {
		goto x
	}
	Fn9438(m, U)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	return e
k:
	X = 0
	Fn9217(m, l0, l5, l3, 61, 9078845, X)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		e = X
		goto b
	}
a:
	return 0
e:
	Fn11796(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = 0
	Fn9217(m, l0, l5, l3, 61, 8813999, ay)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = ay
	goto b
l:
	k = p - c
	f = Fn27941(m, c, 59, k)
	a = m.M
	C = Fn27941(m, c, 47, k)
	a = m.M
	if f|C == 0 {
		goto y
	}
	D = j - k
	aG = Fn11253(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if f == 0 {
		goto z
	}
	if C == 0 {
		goto h
	}
	if uint32(f) <= uint32(C) {
		goto h
	}
	Z = f - c
	Fn9578(m, b, 8807631, 9, c, Z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	E = f
	F = k - Z
A:
	if E != f {
		I = F
		goto f
	}
	v = E
	aa = F
B:
	ab = 1
	g = v + ab
	q = aa - ab
	r = Fn27941(m, g, 61, q)
	a = m.M
	l = Fn27941(m, g, 59, q)
	a = m.M
	if r != 0 {
		goto C
	}
D:
	if q == 6 {
		goto E
	}
F:
	Fn11796(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ac = 0
	Fn9217(m, l0, l5, l3, 64, 8600790, ac)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = ac
	goto b
y:
	Y = 0
	Fn9217(m, l0, l5, l3, 61, 8813999, Y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = Y
	goto b
z:
	Fn9578(m, b, 8807631, 9, c, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = D
	goto g
h:
	if k != 7 {
		goto e
	}
	if c != f {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+3)))
	if aK^1935761979|(aL^875980147) != 0 {
		goto e
	}
	E = c
	F = 7
	goto A
G:
	Fn9574(m, b, 9180715, 6, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	J = 1
	x = Fn7281(m, p+J, D-J, J)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if x == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	u = x
	U = x + 16
	ao = aX
	goto o
f:
	if I == 0 {
		K = D
		goto g
	}
	Fn11796(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ag = 0
	Fn9217(m, l0, l5, l3, 61, 9078908, ag)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = ag
	goto b
I:
	I = H
	goto f
i:
	w = r - g
	if l != 0 {
		goto J
	}
	G = q - w
K:
	if w == 9 {
		goto L
	}
M:
	ad = 1
	Fn9578(m, b, g, w, r+ad, G-ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
N:
	ae = w + G
	H = q - ae
	if l == 0 {
		I = H
		goto f
	}
	af = g + ae
	if l == af {
		v = af
		aa = H
		goto B
	}
	goto I
C:
	if l == 0 {
		goto i
	}
	if uint32(r) <= uint32(l) {
		goto i
	}
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(v+5))))
	if aM^1702060386|(aN^13366) == 0 {
		goto G
	}
	goto F
J:
	G = l - r
	goto K
L:
	bx = *(*int64)(unsafe.Add(a, uint32(g)))
	by = int64(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	if bx^8104636966158755181|(by^101) == 0 {
		goto N
	}
	goto M
H:
	Fn11796(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = 0
	Fn9217(m, l0, l5, l3, 70, 8865219, ah)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = ah
	goto b
m:
	N = L
	t = s
	h = s
O:
	O = N - 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P == 43 {
		goto P
	}
	if uint32(O) < 2 {
		goto c
	}
	if P != 37 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	a3 = Fn27805(m, Q)
	a = m.M
	if a3 == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	a4 = Fn27805(m, R)
	a = m.M
	if a4 == 0 {
		goto c
	}
	ak = 6
	al = 9
	a5 = int32(uint32(R)>>(uint(ak)%32))*al + (R&15 | (int32(uint32(Q)>>(uint(ak)%32))*al+Q)<<4)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a5)
	y = N - 3
	S = h + 2
j:
	am = 1
	an = t + am
	if y != 0 {
		N = y
		t = an
		h = S + am
		goto O
	}
	T = an
	goto n
P:
	a2 = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a2)
	y = O
	S = h
	goto j
c:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(P)
	y = O
	S = h
	goto j
p:
	as = 0
	bi = Fn9248(m, ar, as, as)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+64)))
	bn = bl&65527 | bm&8
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = bo
	goto q
r:
	B = au
	goto s
t:
	base.MemoryCopy(m, at, l2, B)
	goto u
v:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	aw = base.B2i32(br != 43)
	goto w
x:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ax&64 != 0 {
		e = d
		goto b
	}
	if ax&128 != 0 {
		goto Q
	}
	Fn9438(m, u)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = d
	goto b
Q:
	Fn27978(m, u)
	a = m.M
	e = d
	goto b
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, Y, c, Z, C, w, aa, D, ab, ac, ad, ae, af, ag, ah, ai int32
	var q, aj, E, F, j, f, d, k, ak, G, al, am, H, an, I, ao int32
	var J, ap, K, n, aq, ar, as, at, o, au, av, aw, b, ax, ay, az int32
	var aA, aB, L, aC, aD, aE, aF, e, x, aG, aH, aI, aJ, aK, aL, aM int32
	var y, aN, aO, z, aP, N, p, aQ, aR, aS, aT, aU, aV, u, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, O, a4, a5, r, a6, A, a7, a8, a9, ba int32
	var bb, bc, bd, B, P, be, bf, bg, bh, Q, bi, R, S, bj, T, bk int32
	var U, bl, bm, bn, g, h, bo, l, i, bp, bq, V, br, s, bs, bt int32
	var W, bu, X, t int32
	_, _, _, _, _ = aD, aZ, a1, a4, bf
	v = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	if l3 != 0 {
		goto q
	}
	w = v
r:
	if l0 != 0 {
		goto s
	}
t:
	D = 0
	Fn11873(m, 8391831, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = D
d:
	m.G0 = c + 16
	return t
q:
	if l2&65536 != 0 {
		goto u
	}
	C = v
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	w = C
	goto r
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = Z
	goto v
w:
	if l2&1 != 0 {
		goto x
	}
	j = l0
	f = v
	d = l2
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = Fn9259(m, j, c+12, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto z
	}
	if d&256 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if am != 0 {
		goto i
	}
	H = 0
	Fn9215(m, k, l4, d, 2, 1, 44, 8556809, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = H
	i = f
c:
	if i == 0 {
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bp&64 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	V = bq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	Fn9438(m, i)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	if l3 == 0 {
		t = l
		goto d
	}
	if l != 0 {
		t = l
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto A
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bs&64 != 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	W = bt - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		goto j
	}
	Fn9438(m, s)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	t = X
	goto d
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto w
	}
	goto t
a:
	return 0
x:
	if w != 0 {
		goto B
	}
	af = Fn27955(m, l0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[50]))
	ah = Fn8908(m, l0, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = ah
C:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if aj != 0 {
		l = 0
		i = q
		goto c
	}
	if q != 0 {
		goto D
	}
	E = l0
E:
	if q != 0 {
		goto F
	}
	F = l2
G:
	j = E
	f = q
	d = F
	goto y
B:
	ac = *(*int32)(unsafe.Add(a, _consts[49]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = ad
	goto C
D:
	E = q + 16
	goto E
F:
	F = l2&-16386 | 16384
	goto G
z:
	G = 0
	Fn9212(m, 9001149, l4, d, 21, 8882409, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = G
	i = f
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao == 0 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+20))
	n = l2 & 2048
	if n != 0 {
		goto I
	}
	as = Fn9494(m, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = as
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, au, l1, d&-9, l3, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b == 0 {
		goto K
	}
	Fn9221(m, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aB&1 != 0 {
		goto k
	}
	L = 0
	Fn9215(m, k, l4, d, 2, 1, 41, 8531588, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9230(m, b, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn27978(m, o)
	a = m.M
	l = L
	i = f
	goto c
H:
	J = 0
	Fn9215(m, k, l4, d, 2, 1, 40, 8685039, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = J
	i = f
	goto c
I:
	aq = Fn9515(m, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = aq
	goto J
b:
	if n != 0 {
		goto L
	}
	Fn9438(m, o)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	l = g
	i = h
	goto c
K:
	if d&8 != 0 {
		goto M
	}
N:
	Fn9221(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = 0
	h = f
	goto b
M:
	Fn9220(m, o, l4, 8700582)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if l3 == 0 {
		e = f
		goto h
	}
	if f == 0 {
		e = f
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF != 0 {
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	e = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x != 0 {
		goto O
	}
	if n == 0 {
		goto l
	}
	aI = Fn9515(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = aI
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	if l4 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN != 0 {
		goto e
	}
	if n != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[51]))
	if l4 == aO {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
e:
	if d&16 != 0 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if Q == 0 {
		g = b
		h = e
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if bi&1 != 0 {
		g = b
		h = e
		goto b
	}
	R = 97
	S = Fn27947(m, l1, R)
	a = m.M
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bj == R {
		goto Q
	}
	T = 0
R:
	if T == 0 {
		g = b
		h = e
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk != 0 {
		g = b
		h = e
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	bl = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, U, 1, c+8)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		g = b
		h = e
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	g = b
	h = e
	goto b
l:
	aL = Fn9494(m, j)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = aL
	goto m
S:
	Fn9438(m, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto l
O:
	if n == 0 {
		goto S
	}
	Fn27978(m, x)
	a = m.M
	aG = Fn9515(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = aG
	goto m
P:
	N = int32(uint32(d)>>5) & 1
	p = c + 8
	if p == 0 {
		r = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if N&2 != 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if aR == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	r = 0
f:
	switch r {
	case 0:
		g = b
		h = e
		goto b
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn9215(m, k, l4, d, 2, 1, 6, 8578783, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn9230(m, b, 3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = 0
	h = e
	goto b
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	if A != 0 {
		goto U
	}
	if n == 0 {
		goto o
	}
	a9 = Fn9515(m, j)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = a9
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+96)) = B
	g = P
	h = e
	goto b
n:
	if N&1 != 0 {
		goto V
	}
	aU = Fn9180(m, 0, 2097152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	u = aU
W:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	if u == 0 {
		r = 2
		goto f
	}
	aW = Fn9253(m, b, u, -1, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto X
	}
	a1 = Fn9230(m, b, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	O = 0
	a4 = Fn9248(m, a3, O, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	r = 1
	goto f
V:
	aS = Fn9183(m, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	u = aS
	goto W
X:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = Fn9230(m, aY, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = 3
	goto f
o:
	bc = Fn9494(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = bc
	goto p
Y:
	Fn9438(m, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto o
U:
	if n == 0 {
		goto Y
	}
	Fn27978(m, A)
	a = m.M
	a7 = Fn9515(m, j)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = a7
	goto p
Q:
	T = S
	goto R
L:
	Fn27978(m, o)
	a = m.M
	l = g
	i = h
	goto c
A:
	t = 0
	goto d
}
func Fn10317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, f, aB, x, aC, aD, o, T, U, aE, aF, b, V, W, aG, X int32
	var c, Y, aH, aI, q, aJ, r, aK, aL, i, aM, y, aN, aO, d, z int32
	var aP, aQ, aR, aS, j, Z, aT, aa, aU, A, B, ab, aV, ac, C, ad int32
	var s, t, aW, ae, aX, aY, af, D, ag, E, u, ah, aZ, a0, a1, ai int32
	var aj, a2, a3, F, ak, a4, k, a5, a6, a7, a8, G, a9, ba, H, al int32
	var bb, I, bc, am, bd, be, bf, J, an, K, bg, bh, bi, g, bj, bk int32
	var L, bl, bm, bn, bo, bp, ao, bq, N, br, h, bs, bt, v, O, bu int32
	var ap, bv, p, bw, P, bx, by, Q, aq, bz, l, bA, bB, bC, bD, ar int32
	var bE, bF, bG, bH, bI, bJ, e, bK, as, at, au, bL, R, av, bM, w int32
	var bN, aw, bO, n, bP, ax, bQ, bR, bS, bT, S, bU, ay, bV, az, bW int32
	var bX, bY int32
	var bZ int64
	_, _ = aR, a6
	aA = m.G0
	f = aA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aC == 12 {
		goto q
	}
	o = x
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aE == 0 {
		goto s
	}
	b = U
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if V != 8 {
		goto u
	}
	X = o
v:
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aH + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y != aJ {
		l = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto w
	}
	if r < 0 {
		goto x
	}
	if r&4 == 0 {
		l = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if bc&33554431 != 0 {
		goto y
	}
	am = 0
z:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	J = am
	an = bd
A:
	K = c + an
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bg == 0 {
		l = c
		goto c
	}
	if J == 0 {
		g = K
		goto g
	}
	bh = Fn10315(m, J, K, b, f+12, 0, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = bh
e:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bK == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as&65280 == 0 {
		w = e
		goto h
	}
	if as&255 == 10 {
		goto B
	}
	R = e
C:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
	w = R
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(w)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = l0 + bN
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(aw))) = bZ
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax == 0 {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bR&-1008 != 0 {
		goto d
	}
	Fn11207(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
d:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = l0 + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bU == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bV - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11795(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
i:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bY + 56
q:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	o = aD
	goto r
s:
	Fn10097(m, T, l0)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		b = 25636024
		goto t
	}
a:
	return 0
c:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bC == 10 {
		goto E
	}
	ar = b
F:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bB, ar, bE+bF)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	e = bI
	goto e
g:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bj == 0 {
		h = g
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bk == 10 {
		goto G
	}
	N = g
H:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br
	h = N
j:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bs == 10 {
		goto I
	}
	v = b
J:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ap&65280 == 0 {
		p = h
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bv + 1
	p = h
k:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bw == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + by
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if aq&65280 == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bz + 1
	goto b
l:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10314(m, o, be, l1, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = 25636024
	goto e
u:
	if V != 10 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if aG != 8 {
		goto l
	}
	X = W + 8
	goto v
w:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	J = aK
	an = r
	goto A
x:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aM) {
		goto K
	}
	d = c
	z = Y
L:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if aP != 0 {
		goto m
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aQ&128 == 0 {
		goto m
	}
	aR = Fn11534(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto M
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aZ != 0 {
		l = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if a0&128 == 0 {
		l = d
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a1 == 10 {
		goto O
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a3 == 0 {
		k = b
		goto n
	}
	F = b
P:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
	k = F
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = Fn11284(m, a5, i, k)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + ba
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if al&65280 == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
	goto b
K:
	y = Fn11492(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if y == 0 {
		e = 25636024
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = y
	z = aO
	goto L
M:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Z) {
		goto Q
	}
	A = j
R:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B+(ab|aV)<<2)))
	if ac == -1 {
		goto S
	}
	C = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ad == i {
		E = C
		goto o
	}
	s = C
	t = ad
T:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aW != ab {
		goto f
	}
	if t == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != aX {
		goto f
	}
	aY = Fn27942(m, t+16, i+16, ae)
	a = m.M
	if aY == 0 {
		E = s
		goto o
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af == -1 {
		goto U
	}
	D = af + B
	ag = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ag != i {
		s = D
		t = ag
		goto T
	}
	E = D
o:
	u = E
p:
	if u != 0 {
		g = u
		goto g
	}
	goto N
Q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aT&64 == 0 {
		goto V
	}
W:
	aa = Fn11278(m, j)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	A = aa
	goto R
V:
	*(*int32)(unsafe.Add(a, uint32(j))) = Z - 1
	goto W
S:
	u = 0
	goto p
U:
	u = 0
	goto p
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = ai + 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a2 != 0 {
		F = aj
		goto P
	}
	k = aj
	goto n
y:
	am = I
	goto z
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bl != 0 {
		goto X
	}
	ao = L + 8
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bq == 0 {
		h = ao
		goto j
	}
	N = ao
	goto H
X:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = Fn10099(m, g, b, 8, int32(uint32(bn)>>31), f+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	p = bo
	goto k
I:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	v = bt + 8
	goto J
E:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bD + 8
	goto F
B:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = at + 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(at)+17)))
	if bL == 0 {
		w = au
		goto h
	}
	R = au
	goto C
D:
	Fn11795(m, n)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, aI, b, aJ, d, aK, aL, aM, aN, C, n, aO, D, aP, aQ, aR int32
	var aS, aT, aU, aV, E, F, g, aW, o, p, i, aX, aY, G, aZ, a0 int32
	var H, t, I, a1, J, K, L, N, h, O, P, q, Q, R, S, T int32
	var u, U, V, W, X, v, Y, Z, aa, j, ab, ac, ad, a2, r, ae int32
	var af, w, x, ag, ah, ai, aj, ak, c, al, f, am, an, y, a3, a4 int32
	var ao, ap, a5, aq, a6, a7, a8, a9, ar, as, ba, at, bb, bc, bd, au int32
	var be, bf, av, k, aw, bg, ax, bh, ay, bi, bj, az, bk, bl, bm, s int32
	var z, bn, l, bo, aA, bp, bq, br, bs, bt, e, aB, bu, aC, aD, bv int32
	var bw, bx, aE, by, bz, bA, bB, bC, A, bD, aF, aG, B, bE int32
	var bF, bG, bH, bI int64
	_, _, _, _ = bc, bt, bv, bz
	aH = m.G0
	m.G0 = aH - 32
	aI = m.G0
	if aI < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aK&8 == 0 {
		goto f
	}
	Fn10074(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if aM == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aN&64 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = C - 48
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	D = aO - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C-44)))
	if aQ&-1008 != 0 {
		goto c
	}
	Fn11207(m, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS&6 == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if av != 0 {
		goto p
	}
q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if bk&8 == 0 {
		s = l0
		z = l1
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = l0
	z = l1
h:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if bn&32 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = bo - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bq&-1008 != 0 {
		goto d
	}
	Fn11207(m, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if bs&4 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = b
b:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	if bC != 0 {
		goto t
	}
	aG = z + 28
u:
	B = aG
i:
	bE = m.G0
	m.G0 = bE + 32
	return B
n:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aU == 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 1
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	if as != 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+56))
	at = ba
x:
	m.T0[at].(func(*base.Module, int32, int32))(m, b, ar)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25491588
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	au = bd - 1
	*(*int32)(unsafe.Add(a, _consts[55])) = au
	if au == 0 {
		goto y
	}
z:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if be == 1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[53])) = l0
	goto g
a:
	return 0
o:
	Fn11591(m, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + aV
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aW) < uint32(g) {
		goto C
	}
	if F&256 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + g*28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(r) <= uint32(g) {
		goto j
	}
	ae = b + g<<4 + 48
	af = r - g
	w = af & 7
	if w != 0 {
		goto D
	}
	aj = ae
	ak = af
E:
	if 4294967288 < uint32(g-r) {
		goto j
	}
	c = aj
	al = ak
F:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = f
	*(*int32)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(c+56))) = f
	*(*int32)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	am = 8
	*(*int32)(unsafe.Add(a, uint32(c+am))) = f
	an = al - am
	if an != 0 {
		c = c + 128
		al = an
		goto F
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y&1 != 0 {
		goto G
	}
	ao = y
H:
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[57]))
	if ap == 7408 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7 | 131072
	m.T0[ap].(func(*base.Module, int32))(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = aq
	z = a6
	goto h
C:
	if F&262144 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aX&1 == 0 {
		goto J
	}
K:
	G = o << 4
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	H = aZ + a0
	if i == H {
		goto L
	}
	K = b + G
	L = (H - i) << 4
	if i+1 == o {
		goto M
	}
	N = o - i
	h = K
	O = 0
	P = N & -2
N:
	q = h + L
	Q = 40
	R = h + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(q+Q))) = S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	u = 32
	bF = *(*int64)(unsafe.Add(a, uint32(h+u)))
	*(*int64)(unsafe.Add(a, uint32(q+u))) = bF
	U = 24
	V = h + U
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(q+U))) = W
	X = 16
	bG = *(*int64)(unsafe.Add(a, uint32(h+X)))
	*(*int64)(unsafe.Add(a, uint32(q+X))) = bG
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	v = W | (O | S)
	Y = h - u
	Z = P - 2
	if Z != 0 {
		h = Y
		O = v
		P = Z
		goto N
	}
	if N&1 == 0 {
		ad = v
		goto O
	}
	aa = v
	j = Y + 32
P:
	ab = L + j
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ac
	bH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = bH
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	ad = aa | ac
O:
	if ad&65280 == 0 {
		goto k
	}
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2 | 524288
k:
	goto e
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + i*28
	goto K
L:
	t = b + G + 41
	I = i - o
R:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 != 0 {
		goto Q
	}
	J = I + 1
	if J != 0 {
		t = t - 16
		I = J
		goto R
	}
	goto k
M:
	aa = 0
	j = K + 32
	goto P
D:
	x = ae
	ag = w
S:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 0
	ah = x + 16
	ai = ag - 1
	if ai != 0 {
		x = ah
		ag = ai
		goto S
	}
	aj = ah
	ak = r - g - w
	goto E
G:
	a3 = *(*int32)(unsafe.Add(a, _consts[58]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+y)))
	ao = a4
	goto H
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	B = a5 | 1
	goto i
w:
	at = as
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[55])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
A:
	Fn10106(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto B
p:
	k = b + 48
	aw = av
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if bg == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bh - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	az = aw - 1
	if az != 0 {
		k = k + 16
		aw = az
		goto T
	}
	goto q
r:
	Fn11591(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
s:
	bt = 25636336
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[59])) = aB
	bI = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, _consts[52])) = bI
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = bu - e
	if aC == 16384 {
		goto U
	}
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	if 31 < uint32(aE) {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, _consts[61]))
	if aC != by {
		goto m
	}
	bz = 25637460
	bA = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bA
	*(*int32)(unsafe.Add(a, _consts[60])) = aE + 1
	*(*int32)(unsafe.Add(a, _consts[62])) = e
	goto b
U:
	aD = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(aD) <= 31 {
		goto V
	}
	Fn9438(m, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
V:
	bv = 25637468
	bw = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw
	*(*int32)(unsafe.Add(a, _consts[63])) = aD + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = e
	goto b
m:
	Fn9438(m, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
t:
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if bD == 149 {
		aG = A
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = A
	aF = 25636712
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	B = aF
	goto i
}
func Fn12713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, r, s, t, u, v, w, d, x, y, z, A, B int32
	var C, D, E, F, G, H, g, I, J, K, h, L, i, N, O, P int32
	var e, j, Q, k, R, S, c, b, f, l, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, q, t, v, y, C, E, J, N, R, T, V, X, Z, ab, ad
	_ = af
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if n&-2 == 4 {
		goto f
	}
	q = Fn12586(m, l0, 9, 9293610)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = Fn12618(m, l0, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12586(m, l0, 1, 9298503)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if 5 < uint32(d) {
		e = d
		goto b
	}
	if int32(1)<<(uint(d)%32)&44 == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if x != 0 {
		goto h
	}
	E = Fn12586(m, l0, 7, 9294046)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn12619(m, l0, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if g != 3 {
		e = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if I != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	e = P
b:
	switch e - 1 {
	case 0, 3:
		goto l
	default:
	}
c:
	af = Fn12586(m, l0, 2, 9336385)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
f:
	o = Fn12586(m, l0, 11, 9298206)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto g
	}
a:
	return
h:
	y = Fn12586(m, l0, 7, 9294960)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn12619(m, l0, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn12586(m, l0, 1, 9298503)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	J = Fn12586(m, l0, 7, 9294968)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	i = L
n:
	N = Fn12618(m, l0, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
m:
	i = h
	goto n
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j != 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k == 0 {
		goto c
	}
	R = Fn12586(m, l0, 1, 9286291)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = k
d:
	b = 0
p:
	f = b + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch l - 34 {
	case 0:
		goto q
	case 1, 2:
		goto r
	case 3:
		goto s
	default:
	}
	if l == 0 {
		goto t
	}
r:
	b = b + 1
	goto p
o:
	Fn12619(m, l0, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
t:
	if b != 0 {
		goto u
	}
e:
	ad = Fn12586(m, l0, 1, 9286291)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
s:
	if b != 0 {
		goto v
	}
w:
	Z = Fn12586(m, l0, 6, 9155576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = f + 1
	goto d
q:
	if b != 0 {
		goto x
	}
y:
	V = Fn12586(m, l0, 6, 9155422)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = f + 1
	goto d
x:
	T = Fn12586(m, l0, b, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto y
v:
	X = Fn12586(m, l0, b, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
u:
	ab = Fn12586(m, l0, b, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12921(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, i, j, d, k, l, e, n, b, f, o, p, q, r int32
	var s, t, u, v, w int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	w = m.G0
	m.G0 = w + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i != 0 {
		goto b
	}
	Fn12417(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	Fn12923(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12153(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto g
	}
a:
	return
h:
	Fn12922(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto l
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12922(m *base.Module, l0 int32) {
	a := m.M
	var p, ah, q, ai, r, aj, f, s, ak, t, al, am, an, ao, ap, u int32
	var aq, ar, v, as, at, w, au, x, g, y, av, z, A, aw, ax, ay int32
	var B, az, aA, C, aB, aC, D, d, E, F, aD, aE, G, aF, aG, aH int32
	var H, e, I, J, aI, aJ, K, aK, aL, aM, L, h, N, aN, aO, aP int32
	var O, P, i, Q, aQ, b, aR, R, aS, aT, S, aU, aV, aW, T, aX int32
	var aY, U, aZ, V, a0, a1, W, j, X, a2, a3, a4, a5, Y, a6, a7 int32
	var a8, a9, Z, ba, aa, k, ab, ac, l, bb, bc, bd, ad, be, bf, n int32
	var bg, bh, o, ae, bi, bj, bk, bl, af, bm, ag, bn, bo, bp, bq int32
	var c int64
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if r != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if w != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D != 0 {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if H != 0 {
		goto r
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if L != 0 {
		goto t
	}
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aP != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Z != 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if o != 0 {
		goto z
	}
A:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if af != 0 {
		goto B
	}
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ag != 0 {
		goto D
	}
b:
	bp = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bp].(func(*base.Module, int32))(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
h:
	Fn13094(m, p)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto i
	}
a:
	return
j:
	Fn12921(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto k
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < aj {
		goto E
	}
	v = r
F:
	as = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[as].(func(*base.Module, int32))(m, v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto m
E:
	f = 0
	s = 0
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	t = *(*int32)(unsafe.Add(a, uint32(ak+f)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[am].(func(*base.Module, int32))(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ao].(func(*base.Module, int32))(m, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = s + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if u < aq {
		f = f + 4
		s = u
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	v = ar
	goto F
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < au {
		goto H
	}
	C = w
I:
	aB = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aB].(func(*base.Module, int32))(m, C)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto o
H:
	x = 0
	g = x
	y = x
J:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	z = *(*int32)(unsafe.Add(a, uint32(av+g)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		goto K
	}
L:
	ax = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ax].(func(*base.Module, int32))(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = y + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if B < az {
		g = g + 4
		y = B
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	C = aA
	goto I
K:
	Fn13094(m, A)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto L
p:
	d = D
M:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != 0 {
		goto N
	}
O:
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G != 0 {
		goto P
	}
Q:
	aG = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aG].(func(*base.Module, int32))(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if E != 0 {
		d = E
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto q
N:
	aD = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aD].(func(*base.Module, int32))(m, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto O
P:
	Fn12722(m, G)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto Q
r:
	e = H
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		goto S
	}
T:
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if K != 0 {
		goto U
	}
V:
	aL = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aL].(func(*base.Module, int32))(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if I != 0 {
		e = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto s
S:
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aI].(func(*base.Module, int32))(m, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto T
U:
	Fn12722(m, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto V
t:
	h = L
W:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aN].(func(*base.Module, int32))(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if N != 0 {
		h = N
		goto W
	}
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if O != 0 {
		goto X
	}
Y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if 0 < a1 {
		goto Z
	}
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a8 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a8].(func(*base.Module, int32))(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto w
X:
	if 0 < O {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto Y
ab:
	P = 0
	i = P
	Q = P
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b = *(*int32)(unsafe.Add(a, uint32(aQ+i)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aR&1 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto ae
	}
af:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aU].(func(*base.Module, int32))(m, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aW&2 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aX].(func(*base.Module, int32))(m, T)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	V = Q + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if V < a0 {
		i = i + 4
		Q = V
		goto ad
	}
	goto ac
ae:
	aS = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aS].(func(*base.Module, int32))(m, R)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto af
ag:
	Fn13094(m, U)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto ah
Z:
	W = 0
	j = W
	X = W
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+j)))
	a4 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a4].(func(*base.Module, int32))(m, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Y = X + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Y < a6 {
		j = j + 4
		X = Y
		goto ai
	}
	goto aa
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ba <= 0 {
		n = Z
		goto e
	}
	aa = 0
	k = aa
	ab = aa
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = *(*int32)(unsafe.Add(a, uint32(ac+k)))
	if l == 0 {
		n = ac
		goto e
	}
	Fn12924(m, l0, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bc].(func(*base.Module, int32))(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ad = ab + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ad < be {
		k = k + 4
		ab = ad
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = bf
e:
	bg = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bg].(func(*base.Module, int32))(m, n)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto y
z:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if ae != 0 {
		goto ak
	}
al:
	bk = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bk].(func(*base.Module, int32))(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto A
ak:
	bi = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bi].(func(*base.Module, int32))(m, ae)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto al
B:
	Fn12153(m, af)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto C
D:
	bn = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bn].(func(*base.Module, int32))(m, ag)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, aU, b, aa, i, aV, w, ab, x, y, ac, aW, ad, l, ae, af int32
	var aX, aY, ag, ah, aZ, ai, a0, a1, a2, a3, a4, a5, z, aj, a6, c int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, d, bh, j, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, ak, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, al, h, am, A, an, B, C int32
	var ao, bJ, ap, n, D, aq, E, F, ar, bK, as, o, G, at, H, I int32
	var au, bL, av, p, bM, aw, ax, k, bN, J, ay, K, L, az, bO, aA int32
	var q, aB, bP, bQ, f, bR, N, aC, O, P, aD, bS, aE, r, bT, Q int32
	var aF, R, S, aG, bU, aH, s, bV, bW, bX, bY, bZ, b0, b1, e, b2 int32
	var T, aI, U, V, aJ, b3, aK, t, b4, W, aL, X, Y, aM, b5, aN int32
	var u, b6, b7, aO, v, aP, b8, b9, aQ, aR, ca, aS, cb, cc int32
	var g, aT int64
	_, _, _ = aX, bP, b8
	Z = 0
	aU = m.G0
	b = aU - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aa != 0 {
		goto r
	}
s:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	aX = Fn12938(m, b+44, af, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = 8826753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	Fn12946(m, l0, l2, 3036, 2, ah, ag, 0, 9340861, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ai == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a0].(func(*base.Module, int32))(m, ai)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
t:
	a2 = Fn13090(m, 22)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn12949(m, l0, i, a2, b+40)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, _consts[67]))
	c = m.T0[a6].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bd == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bg = *(*int32)(unsafe.Add(a, _consts[67]))
	d = m.T0[bg].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if d != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bj + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bk, bl, bm, 16, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bo].(func(*base.Module, int32))(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
r:
	i = aa
x:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aV == 0 {
		goto y
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ae != 0 {
		i = ae
		goto x
	}
	goto s
y:
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = 8826753
	if w == ab {
		goto A
	}
	if w == 0 {
		goto B
	}
	x = w
	y = ab
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ac != aW {
		goto D
	}
	ad = 1
	if ac != 0 {
		x = x + ad
		y = y + ad
		goto C
	}
	l = 1
d:
	if l != 0 {
		goto t
	}
	goto z
A:
	l = 1
	goto d
B:
	l = 0
	goto d
D:
	l = 0
	goto d
a:
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, a9, ba, bb, 16, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
p:
	br = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bs = Fn12968(m, br+44, 5, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs < 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = Fn12968(m, bB+20, 10, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC < 0 {
		goto F
	}
G:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if al == 0 {
		goto e
	}
	h = al
H:
	am = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if am == 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(am)+8))
	at = 9001877
	if G == at {
		goto J
	}
	if G == 0 {
		goto K
	}
	H = G
	I = at
L:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if au != bL {
		goto M
	}
	av = 1
	if au != 0 {
		H = H + av
		I = I + av
		goto L
	}
	p = 1
f:
	if p == 0 {
		goto g
	}
N:
	Fn12953(m, l0, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aw != 0 {
		h = aw
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ax == 0 {
		goto e
	}
	k = ax
O:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if bN == 0 {
		goto P
	}
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aB != 0 {
		k = aB
		goto O
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bR == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = 8656946
	if N == aC {
		goto R
	}
	if N == 0 {
		goto S
	}
	O = N
	P = aC
T:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aD != bS {
		goto U
	}
	aE = 1
	if aD != 0 {
		O = O + aE
		P = P + aE
		goto T
	}
	r = 1
h:
	if r == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aF = 9001877
	if Q == aF {
		goto V
	}
	if Q == 0 {
		goto W
	}
	R = Q
	S = aF
X:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aG != bU {
		goto Y
	}
	aH = 1
	if aG != 0 {
		R = R + aH
		S = S + aH
		goto X
	}
	s = 1
i:
	if s == 0 {
		goto c
	}
	bV = Fn12952(m, l0, f, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV
	bX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
c:
	bY = Fn13040(m, l0, l1, b+36, c+56, 16, b+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b0 != 0 {
		goto Z
	}
aa:
	if bY == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if b2 == 0 {
		v = e
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = 8785803
	if T == aI {
		goto ab
	}
	if T == 0 {
		goto ac
	}
	U = T
	V = aI
ad:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aJ != b3 {
		goto ae
	}
	aK = 1
	if aJ != 0 {
		U = U + aK
		V = V + aK
		goto ad
	}
	t = 1
k:
	if t == 0 {
		v = e
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	W = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aL = 9001877
	if W == aL {
		goto af
	}
	if W == 0 {
		goto ag
	}
	X = W
	Y = aL
ah:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aM != b5 {
		goto ai
	}
	aN = 1
	if aM != 0 {
		X = X + aN
		Y = Y + aN
		goto ah
	}
	u = 1
l:
	if u == 0 {
		v = e
		goto j
	}
	b6 = Fn13041(m, l0, l1, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b6
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aO == 0 {
		goto b
	}
	v = aO
j:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	b8 = Fn12938(m, b+44, aP, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aQ = 9249723
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn12946(m, l0, v, 3033, 2, aR, aQ, 0, 9339512, b+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aS == 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cb].(func(*base.Module, int32))(m, aS)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
v:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ak = be
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	ak = j
	goto p
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	goto q
w:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bi != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
	goto q
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bv, bw, bx, 16, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bz].(func(*base.Module, int32))(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bE + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bF, bG, bH, 16, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto G
I:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = 8826753
	if A == an {
		goto ak
	}
	if A == 0 {
		goto al
	}
	B = A
	C = an
am:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao != bJ {
		goto an
	}
	ap = 1
	if ao != 0 {
		B = B + ap
		C = C + ap
		goto am
	}
	n = 1
m:
	if n != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = 8893217
	if D == aq {
		goto ao
	}
	if D == 0 {
		goto ap
	}
	E = D
	F = aq
aq:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ar != bK {
		goto ar
	}
	as = 1
	if ar != 0 {
		E = E + as
		F = F + as
		goto aq
	}
	o = 1
n:
	if o == 0 {
		goto N
	}
	goto g
ak:
	n = 1
	goto m
al:
	n = 0
	goto m
an:
	n = 0
	goto m
ao:
	o = 1
	goto n
ap:
	o = 0
	goto n
ar:
	o = 0
	goto n
J:
	p = 1
	goto f
K:
	p = 0
	goto f
M:
	p = 0
	goto f
as:
	bP = Fn12948(m, l0, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto e
P:
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = 8893217
	if J == ay {
		goto at
	}
	if J == 0 {
		goto au
	}
	K = J
	L = ay
av:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if az != bO {
		goto aw
	}
	aA = 1
	if az != 0 {
		K = K + aA
		L = L + aA
		goto av
	}
	q = 1
o:
	if q != 0 {
		goto as
	}
	goto Q
at:
	q = 1
	goto o
au:
	q = 0
	goto o
aw:
	q = 0
	goto o
R:
	r = 1
	goto h
S:
	r = 0
	goto h
U:
	r = 0
	goto h
V:
	s = 1
	goto i
W:
	s = 0
	goto i
Y:
	s = 0
	goto i
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b1 | 16
	goto aa
ab:
	t = 1
	goto k
ac:
	t = 0
	goto k
ae:
	t = 0
	goto k
af:
	u = 1
	goto l
ag:
	u = 0
	goto l
ai:
	u = 0
	goto l
}
func Fn12967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bo, c, aq, i, bp, z, ar, A, B, as, bq, at, l, au, av, br int32
	var bs, aw, ax, bt, ay, bu, bv, bw, bx, by, bz, C, az, bA, d, bB int32
	var bC, bD, bE, bF, bG, aA, bH, bI, bJ, bK, e, bL, j, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, aB, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aC, g, aD, D, aE, E, F int32
	var aF, cd, aG, n, G, aH, H, I, aI, ce, aJ, o, J, aK, K, L int32
	var aL, cf, aM, p, cg, aN, aO, k, ch, N, aP, O, P, aQ, ci, aR int32
	var q, aS, cj, ck, f, cl, Q, aT, R, S, aU, cm, aV, r, cn, T int32
	var aW, U, V, aX, co, aY, s, cp, cq, aZ, b, cr, W, a0, X, Y int32
	var a1, cs, a2, t, ct, Z, a3, aa, ab, a4, cu, a5, u, cv, ac, a6 int32
	var ad, ae, a7, cw, a8, v, cx, af, a9, ag, ah, ba, cy, bb, w, cz int32
	var ai, bc, aj, ak, bd, cA, be, x, cB, al, bf, am, an, bg, cC, bh int32
	var y, ao, cD, cE, bi, h, bj, cF, cG, bk, bl, cH, bm, cI, cJ int32
	var ap, bn int64
	_, _, _ = br, cj, cF
	bo = m.G0
	c = bo - 32
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aq != 0 {
		goto y
	}
z:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	br = Fn12938(m, c+28, av, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = 8826753
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	Fn12946(m, l0, l2, 3036, 2, ax, aw, 0, 9340861, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bu].(func(*base.Module, int32))(m, ay)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
A:
	bw = Fn13090(m, 22)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn12949(m, l0, i, bw, c+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = *(*int32)(unsafe.Add(a, _consts[67]))
	d = m.T0[bA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if d == 0 {
		goto B
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ap
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bH == aA {
		goto C
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bK = *(*int32)(unsafe.Add(a, _consts[67]))
	e = m.T0[bK].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if e != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bN + 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bO, bP, bQ, 16, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bS].(func(*base.Module, int32))(m, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
y:
	i = aq
E:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bp == 0 {
		goto F
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if au != 0 {
		i = au
		goto E
	}
	goto z
F:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = 8826753
	if z == ar {
		goto H
	}
	if z == 0 {
		goto I
	}
	A = z
	B = ar
J:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as != bq {
		goto K
	}
	at = 1
	if as != 0 {
		A = A + at
		B = B + at
		goto J
	}
	l = 1
d:
	if l != 0 {
		goto A
	}
	goto G
H:
	l = 1
	goto d
I:
	l = 0
	goto d
K:
	l = 0
	goto d
a:
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bC + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bD, bE, bF, 16, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
t:
	bV = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bW = Fn12968(m, bV+44, 5, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW < 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b6 = Fn12968(m, b5+20, 10, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 < 0 {
		goto M
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aC == 0 {
		goto e
	}
	g = aC
O:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aD == 0 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aK = 9001877
	if J == aK {
		goto Q
	}
	if J == 0 {
		goto R
	}
	K = J
	L = aK
S:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aL != cf {
		goto T
	}
	aM = 1
	if aL != 0 {
		K = K + aM
		L = L + aM
		goto S
	}
	p = 1
f:
	if p == 0 {
		goto g
	}
U:
	Fn12953(m, l0, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aN != 0 {
		g = aN
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aO == 0 {
		goto e
	}
	k = aO
V:
	ch = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ch == 0 {
		goto W
	}
X:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aS != 0 {
		k = aS
		goto V
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cl == 0 {
		b = f
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = 8656946
	if Q == aT {
		goto Y
	}
	if Q == 0 {
		goto Z
	}
	R = Q
	S = aT
aa:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU != cm {
		goto ab
	}
	aV = 1
	if aU != 0 {
		R = R + aV
		S = S + aV
		goto aa
	}
	r = 1
i:
	if r == 0 {
		b = f
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	T = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	aW = 9001877
	if T == aW {
		goto ac
	}
	if T == 0 {
		goto ad
	}
	U = T
	V = aW
ae:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aX != co {
		goto af
	}
	aY = 1
	if aX != 0 {
		U = U + aY
		V = V + aY
		goto ae
	}
	s = 1
j:
	if s == 0 {
		b = f
		goto h
	}
	cp = Fn12952(m, l0, f, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = cp
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aZ == 0 {
		goto b
	}
	b = aZ
h:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cr == 0 {
		h = b
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = 8712293
	if W == a0 {
		goto ag
	}
	if W == 0 {
		goto ah
	}
	X = W
	Y = a0
ai:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a1 != cs {
		goto aj
	}
	a2 = 1
	if a1 != 0 {
		X = X + a2
		Y = Y + a2
		goto ai
	}
	t = 1
k:
	if t == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	a3 = 9001877
	if Z == a3 {
		goto ak
	}
	if Z == 0 {
		goto al
	}
	aa = Z
	ab = a3
am:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a4 != cu {
		goto an
	}
	a5 = 1
	if a4 != 0 {
		aa = aa + a5
		ab = ab + a5
		goto am
	}
	u = 1
l:
	if u == 0 {
		goto u
	}
	ao = 8
v:
	cD = Fn13039(m, l0, l1, b, ao, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bi == 0 {
		goto b
	}
	h = bi
c:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bj
	cF = Fn12938(m, c+28, bj, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bk = 9246828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	Fn12946(m, l0, h, 3033, 2, bl, bk, 0, 9339512, c+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bm == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cI].(func(*base.Module, int32))(m, bm)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aB = bI
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	aB = j
	goto t
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e
	goto w
D:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = bn
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bM != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bZ, b0, b1, 16, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[b3].(func(*base.Module, int32))(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, b9, ca, cb, 16, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto N
P:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = 8826753
	if D == aE {
		goto ap
	}
	if D == 0 {
		goto aq
	}
	E = D
	F = aE
ar:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aF != cd {
		goto as
	}
	aG = 1
	if aF != 0 {
		E = E + aG
		F = F + aG
		goto ar
	}
	n = 1
m:
	if n != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = 8893217
	if G == aH {
		goto at
	}
	if G == 0 {
		goto au
	}
	H = G
	I = aH
av:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI != ce {
		goto aw
	}
	aJ = 1
	if aI != 0 {
		H = H + aJ
		I = I + aJ
		goto av
	}
	o = 1
n:
	if o == 0 {
		goto U
	}
	goto g
ap:
	n = 1
	goto m
aq:
	n = 0
	goto m
as:
	n = 0
	goto m
at:
	o = 1
	goto n
au:
	o = 0
	goto n
aw:
	o = 0
	goto n
Q:
	p = 1
	goto f
R:
	p = 0
	goto f
T:
	p = 0
	goto f
ax:
	cj = Fn12948(m, l0, k)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto e
W:
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = 8893217
	if N == aP {
		goto ay
	}
	if N == 0 {
		goto az
	}
	O = N
	P = aP
aA:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aQ != ci {
		goto aB
	}
	aR = 1
	if aQ != 0 {
		O = O + aR
		P = P + aR
		goto aA
	}
	q = 1
o:
	if q != 0 {
		goto ax
	}
	goto X
ay:
	q = 1
	goto o
az:
	q = 0
	goto o
aB:
	q = 0
	goto o
Y:
	r = 1
	goto i
Z:
	r = 0
	goto i
ab:
	r = 0
	goto i
ac:
	s = 1
	goto j
ad:
	s = 0
	goto j
af:
	s = 0
	goto j
u:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cv == 0 {
		h = b
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = 8873102
	if ac == a6 {
		goto aC
	}
	if ac == 0 {
		goto aD
	}
	ad = ac
	ae = a6
aE:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a7 != cw {
		goto aF
	}
	a8 = 1
	if a7 != 0 {
		ad = ad + a8
		ae = ae + a8
		goto aE
	}
	v = 1
p:
	if v == 0 {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	a9 = 9001877
	if af == a9 {
		goto aG
	}
	if af == 0 {
		goto aH
	}
	ag = af
	ah = a9
aI:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ba != cy {
		goto aJ
	}
	bb = 1
	if ba != 0 {
		ag = ag + bb
		ah = ah + bb
		goto aI
	}
	w = 1
q:
	if w == 0 {
		goto x
	}
	ao = 7
	goto v
ag:
	t = 1
	goto k
ah:
	t = 0
	goto k
aj:
	t = 0
	goto k
ak:
	u = 1
	goto l
al:
	u = 0
	goto l
an:
	u = 0
	goto l
x:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cz == 0 {
		h = b
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = 8869495
	if ai == bc {
		goto aK
	}
	if ai == 0 {
		goto aL
	}
	aj = ai
	ak = bc
aM:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bd != cA {
		goto aN
	}
	be = 1
	if bd != 0 {
		aj = aj + be
		ak = ak + be
		goto aM
	}
	x = 1
r:
	if x == 0 {
		h = b
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	bf = 9001877
	if al == bf {
		goto aO
	}
	if al == 0 {
		goto aP
	}
	am = al
	an = bf
aQ:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bg != cC {
		goto aR
	}
	bh = 1
	if bg != 0 {
		am = am + bh
		an = an + bh
		goto aQ
	}
	y = 1
s:
	if y == 0 {
		h = b
		goto c
	}
	ao = 6
	goto v
aC:
	v = 1
	goto p
aD:
	v = 0
	goto p
aF:
	v = 0
	goto p
aG:
	w = 1
	goto q
aH:
	w = 0
	goto q
aJ:
	w = 0
	goto q
aK:
	x = 1
	goto r
aL:
	x = 0
	goto r
aN:
	x = 0
	goto r
aO:
	y = 1
	goto s
aP:
	y = 0
	goto s
aR:
	y = 0
	goto s
}
func Fn13219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, ay, b, az, r, J, u, K, v, L, w, x, N, O, aA, s int32
	var aB, P, Q, R, S, y, l, aC, f, aD, T, aE, U, aF, aG, V int32
	var aH, aI, aJ, aK, aL, g, W, n, X, Y, Z, aa, e, aM, aN, aO int32
	var ab, d, o, z, aP, A, ac, aQ, ad, h, ae, af, ag, ah, B, aR int32
	var aS, ai, aT, aU, C, aV, aW, c, aX, aj, ak, aY, aZ, a0, al, am int32
	var a1, a2, a3, a4, a5, a6, D, an, a7, ao, a8, i, E, ap, aq, ar int32
	var as, F, p, a9, j, ba, at, bb, au, bc, bd, av, be, bf, bg, bh int32
	var bi, k, aw, bj, G, bk, bl, bm, bn, q, ax, H int32
	var I int64
	t = 0
	if l1 == t {
		H = t
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[67]))
	b = m.T0[ay].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if b == 0 {
		H = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = l1
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch J {
	case 0:
		goto k
	default:
	case 9, 10, 13, 32:
		goto s
	}
	u = l1
	K = J
	v = r
t:
	L = K
	w = v
	x = v - u
u:
	switch L & 255 {
	case 0, 9, 10, 13, 32:
		goto v
	default:
	}
	N = 1
	O = w + N
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	L = aA
	w = O
	x = x + N
	goto u
f:
	return H
a:
	return 0
k:
	H = b
	goto f
s:
	r = r + 1
	goto r
v:
	s = Fn12621(m, u, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if s == 0 {
		goto w
	}
	n = 0
	if l0 == n {
		e = n
		goto c
	}
	if s == 0 {
		e = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if X == 0 {
		e = n
		goto c
	}
	Y = Fn12230(m, X, s)
	a = m.M
	if Y == 0 {
		e = n
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto x
	}
	aa = l0
y:
	e = aa
c:
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aM].(func(*base.Module, int32))(m, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch aO - 1 {
	case 0:
		d = e
		goto l
	case 1:
		goto z
	default:
	}
g:
	q = w
A:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch ax {
	case 0:
		goto k
	default:
	case 9, 10, 13, 32:
		goto B
	}
	u = q
	K = ax
	v = q
	goto t
h:
	bm = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bm].(func(*base.Module, int32))(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	return 0
i:
	bk = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bk].(func(*base.Module, int32))(m, G)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto h
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = bj
	goto i
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q <= 0 {
		G = P
		goto i
	}
	R = 0
	S = R
	y = R
	l = Q
C:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aC+y)))
	if f == 0 {
		g = l
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aD != 18 {
		g = l
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		g = l
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aE == 18 {
		g = l
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U != 0 {
		goto D
	}
E:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if V != 0 {
		goto F
	}
G:
	aJ = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aJ].(func(*base.Module, int32))(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	g = aL
d:
	W = S + 1
	if W < g {
		S = W
		y = y + 4
		l = g
		goto C
	}
	goto m
D:
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aF].(func(*base.Module, int32))(m, U)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto E
F:
	aH = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aH].(func(*base.Module, int32))(m, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto G
x:
	aa = Z
	goto y
l:
	o = -1
	if b == 0 {
		i = o
		goto b
	}
	if d == 0 {
		i = o
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < z {
		goto H
	}
I:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h <= z {
		goto J
	}
K:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU == 18 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a8+ao<<2))) = d
n:
	i = 0
b:
	E = i
o:
	if 0 <= E {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq <= 0 {
		G = ap
		goto i
	}
	ar = 0
	as = ar
	F = ar
	p = aq
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(a9+F)))
	if j == 0 {
		k = p
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ba != 18 {
		k = p
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if at == 0 {
		k = p
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bb == 18 {
		k = p
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if au != 0 {
		goto N
	}
O:
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if av != 0 {
		goto P
	}
Q:
	bg = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bg].(func(*base.Module, int32))(m, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	k = bi
e:
	aw = as + 1
	if aw < k {
		as = aw
		F = F + 4
		p = k
		goto M
	}
	goto m
z:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ab == 0 {
		goto g
	}
	d = ab
	goto l
H:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = aP
	ac = z
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aQ == d {
		goto n
	}
	ad = ac - 1
	if ad != 0 {
		A = A + 4
		ac = ad
		goto R
	}
	goto I
J:
	if h <= 0 {
		goto S
	}
	if 9999999 < uint32(h) {
		i = o
		goto b
	}
	ae = 10000000
	af = 1
	ag = int32(uint32(h+af) >> (uint(af) % 32))
	if uint32(ae-ag) < uint32(h) {
		goto T
	}
	ah = ag + h
U:
	B = ah
V:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = *(*int32)(unsafe.Add(a, _consts[68]))
	ai = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, aR, B<<2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ai == 0 {
		i = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	goto K
S:
	B = 10
	goto V
T:
	ah = ae
	goto U
L:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aV == 18 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	c = m.T0[aW].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		i = o
		goto b
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		goto p
	}
	ak = Fn12622(m, aj)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	if ak != 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aZ].(func(*base.Module, int32))(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = -1
	goto o
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a7+an<<2))) = D
	goto n
W:
	D = d
	goto j
X:
	D = d
	goto j
p:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if al == 0 {
		goto q
	}
	am = Fn12622(m, al)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	if am != 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a5].(func(*base.Module, int32))(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	E = -1
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = c
	goto j
N:
	bc = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bc].(func(*base.Module, int32))(m, au)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto O
P:
	be = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[be].(func(*base.Module, int32))(m, av)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto Q
B:
	q = q + 1
	goto A
}
func Fn13280(m *base.Module, l0 int32) {
	a := m.M
	var u, eZ, ba, e0, ao, ap, e1, bb, bc, e2, e3, U, e4, e5, I, bd int32
	var e6, be, i, bf, bg, bh, V, bi, bj, bk, bl, bm, bn, v, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var e7, bG, bH, bI, bJ, W, bK, bL, bM, bN, bO, bP, w, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, X, b7 int32
	var k, Y, b8, b, e8, f, e9, fa, fb, b9, A, B, fc, aq, ar, ca int32
	var cb, cc, as, cd, ce, cf, cg, ch, at, h, fd, ci, fe, cj, ff, ck int32
	var fg, cl, fh, cm, fi, cn, fj, co, fk, cp, fl, cq, fm, cr, fn, cs int32
	var fo, ct, fp, cu, fq, cv, fr, cw, fs, au, cx, cy, cz, Z, aa, cA int32
	var av, C, cB, cC, cD, cE, g, cF, cG, cH, ft, cI, fu, cJ, fv, cK int32
	var fw, cL, fx, cM, fy, cN, fz, cO, fA, cP, fB, cQ, fC, cR, fD, cS int32
	var fE, cT, fF, cU, fG, cV, fH, cW, cX, fI, ab, aw, cY, cZ, ac, ax int32
	var J, ay, az, c0, c1, c2, aA, c3, c4, c5, aB, c6, c7, fJ, aC, c8 int32
	var c9, da, db, aD, aE, dc, D, dd, de, fK, df, fL, dg, fM, dh, fN int32
	var aF, di, dj, dk, K, aG, dl, fO, dm, dn, aH, do, dp, dq, aI, dr int32
	var ds, fP, aJ, dt, du, dv, dw, aK, aL, dx, E, dy, dz, fQ, dA, fR int32
	var dB, fS, dC, fT, aM, dD, dE, dF, aN, aO, dG, fU, fV, dH, dI, dJ int32
	var aP, fW, o, ad, fX, fY, aQ, dK, dL, dM, fZ, aR, f0, aS, dN, dO int32
	var f1, f2, aT, dP, dQ, dR, f3, f4, dS, x, F, G, aU, dT, dU, y int32
	var dV, dW, dX, dY, dZ, f5, ae, L, j, f6, N, f7, O, f8, P, Q int32
	var f9, d0, ga, af, gb, gc, gd, ge, d1, gf, ag, gg, gh, gi, gj, d2 int32
	var gk, ah, gl, gm, gn, gp, d3, gq, ai, gr, gs, gt, gu, d4, d5, d6 int32
	var z, d7, d8, d9, ea, eb, gv, gw, gx, gy, gz, ec, c, d, e, gA int32
	var ed, gB, ee, gC, ef, gD, eg, gE, eh, gF, ei, gG, ej, gH, ek, gI int32
	var el, gJ, em, gK, en, gL, eo, gM, ep, gN, eq, gO, er, gP, es, gQ int32
	var et, gR, eu, gS, ev, gT, aV, aj, aW, l, ew, aX, gU, q, p, gV int32
	var n, ex, gW, gX, ey, gY, gZ, ez, g0, g1, eA, g2, g3, eB, g4, g5 int32
	var eC, g6, g7, eD, eE, g8, g9, eF, eG, aY, r, s, ak, ha, hb, aZ int32
	var hc, eH, hd, a0, he, hf, a1, hg, hh, a2, hi, hj, a3, hk, hl, a4 int32
	var hm, hn, t, eI, ho, hp, hq, eJ, R, a5, eK, hr, eL, eM, eN, hs int32
	var eO, eP, eQ, eR, a6, S, ht, hu, al, hv, hw, a7, eS, hx, a8, hy int32
	var hz, a9, H, hA, hB, T, eT, eU, am, hC, eV, eW, eX, an, hD, hE int32
	var eY int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ba = eZ
o:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ap = e0 - (ba + ao)
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(u-262+e1) <= uint32(ao) {
		goto p
	}
	X = ap
	b7 = ao
q:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Y == 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(Y) < uint32(X) {
		goto r
	}
	b = X
s:
	if X != 0 {
		goto t
	}
	eJ = b8
u:
	R = b + eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = R
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
	if uint32(a5+R) < 3 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eL = hr - a5
	eM = eK + eL
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eN
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eM+1))))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eQ = int32(int64(hs)^int64(eN<<(uint(eO)%32))) & eP
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eQ
	eR = eQ
	a6 = a5
	S = eL
v:
	if a6 == 0 {
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = 1
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(S+(eK+2)))))
	a7 = int32(int64(hw)^int64(eR<<(uint(eO)%32))) & eP
	eS = hv + a7<<(uint(al)%32)
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	*(*uint16)(unsafe.Add(a, uint32(ht+hu&S<<(uint(al)%32)))) = uint16(hx)
	a8 = a6 - al
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a7
	*(*uint16)(unsafe.Add(a, uint32(eS))) = uint16(S)
	if 2 < uint32(a8+R) {
		eR = a7
		a6 = a8
		S = S + al
		goto v
	}
e:
	if 261 < uint32(R) {
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	if hz != 0 {
		ba = R
		goto o
	}
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if uint32(a9) <= uint32(H) {
		goto f
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	T = hA + hB
	if uint32(H) < uint32(T) {
		goto w
	}
	eV = T + 258
	if uint32(eV) <= uint32(H) {
		goto f
	}
	eW = eV - H
	eX = a9 - H
	if uint32(eW) < uint32(eX) {
		goto x
	}
	an = eX
y:
	if an != 0 {
		goto z
	}
A:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	eY = hE + an
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = eY
f:
	return
p:
	bb = u - ap
	if bb != 0 {
		goto C
	}
D:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e2 - u
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = e3 - u
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e4 - u
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
	if uint32(U) < uint32(e5) {
		goto E
	}
F:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bd = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	be = e6 + I<<(uint(bd)%32)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bf = I & 3
	if bf != 0 {
		goto G
	}
	bm = be
	bn = I
H:
	if 3 <= uint32(I-bd) {
		goto I
	}
J:
	bF = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bG = e7 + i<<(uint(bF)%32)
	bH = i & 3
	if bH == 0 {
		goto K
	}
	bI = bH
	bJ = bG
L:
	W = bJ - 2
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	bL = bK - i
	if uint32(bL) <= uint32(bK) {
		goto M
	}
	bM = 0
N:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bM)
	bN = bI - 1
	if bN != 0 {
		bI = bN
		bJ = W
		goto L
	}
	bO = W
	bP = i & -4
O:
	if 3 <= uint32(i-bF) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = 1
	X = ap + u
	b7 = U
	goto q
C:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, bc, bc+u, bb)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))) = U
	goto F
G:
	bg = bf
	bh = be
R:
	V = bh - 2
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bj = bi - i
	if uint32(bj) <= uint32(bi) {
		goto S
	}
	bk = 0
T:
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(bk)
	bl = bg - 1
	if bl != 0 {
		bg = bl
		bh = V
		goto R
	}
	bm = V
	bn = I & -4
	goto H
S:
	bk = bj
	goto T
I:
	v = bm - 8
	bo = bn
U:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	bq = bp - i
	if uint32(bq) <= uint32(bp) {
		goto V
	}
	br = 0
W:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(br)
	bs = v + 6
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	bu = bt - i
	if uint32(bu) <= uint32(bt) {
		goto X
	}
	bv = 0
Y:
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(bv)
	bw = v + 4
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	by = bx - i
	if uint32(by) <= uint32(bx) {
		goto Z
	}
	bz = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(bz)
	bA = v + 2
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	bC = bB - i
	if uint32(bC) <= uint32(bB) {
		goto ab
	}
	bD = 0
ac:
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(bD)
	bE = bo - 4
	if bE != 0 {
		v = v - 8
		bo = bE
		goto U
	}
	goto J
V:
	br = bq
	goto W
X:
	bv = bu
	goto Y
Z:
	bz = by
	goto aa
ab:
	bD = bC
	goto ac
K:
	bO = bG
	bP = i
	goto O
M:
	bM = bL
	goto N
P:
	w = bO - 8
	bQ = bP
ad:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bS = bR - i
	if uint32(bS) <= uint32(bR) {
		goto ae
	}
	bT = 0
af:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bT)
	bU = w + 6
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	bW = bV - i
	if uint32(bW) <= uint32(bV) {
		goto ag
	}
	bX = 0
ah:
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(bX)
	bY = w + 4
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	b0 = bZ - i
	if uint32(b0) <= uint32(bZ) {
		goto ai
	}
	b1 = 0
aj:
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(b1)
	b2 = w + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	b4 = b3 - i
	if uint32(b4) <= uint32(b3) {
		goto ak
	}
	b5 = 0
al:
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(b5)
	b6 = bQ - 4
	if b6 != 0 {
		w = w - 8
		bQ = b6
		goto ad
	}
	goto Q
ae:
	bT = bS
	goto af
ag:
	bX = bW
	goto ah
ai:
	b1 = b0
	goto aj
ak:
	b5 = b4
	goto al
r:
	b = Y
	goto s
t:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = e8 + b7 + b8
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Y - b
	if b != 0 {
		goto am
	}
an:
	fa = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+24))
	switch fb - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
g:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ho + b
	hp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hp + b
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eJ = hq
	goto u
am:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, f, e9, b)
	goto an
ap:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+48))
	o = 0
	if f == o {
		goto aq
	}
	ad = fW ^ -1
	if 23 <= uint32(b) {
		goto ar
	}
	aV = f
	aj = b
	aW = ad
as:
	if 8 <= uint32(aj) {
		goto at
	}
	r = aV
	s = aj
	ak = aW
au:
	if s == 0 {
		t = ak
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	hb = *(*int32)(unsafe.Add(a, uint32((ha^ak)&255<<2)+uint32(_consts[72])))
	aZ = hb ^ int32(uint32(ak)>>8)
	if s == 1 {
		t = aZ
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	eH = 2
	hd = *(*int32)(unsafe.Add(a, uint32((hc^aZ)&255<<(uint(eH)%32))+uint32(_consts[72])))
	a0 = hd ^ int32(uint32(aZ)>>8)
	if s == eH {
		t = a0
		goto a
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	hf = *(*int32)(unsafe.Add(a, uint32((he^a0)&255<<2)+uint32(_consts[72])))
	a1 = hf ^ int32(uint32(a0)>>8)
	if s == 3 {
		t = a1
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	hh = *(*int32)(unsafe.Add(a, uint32((hg^a1)&255<<2)+uint32(_consts[72])))
	a2 = hh ^ int32(uint32(a1)>>8)
	if s == 4 {
		t = a2
		goto a
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	hj = *(*int32)(unsafe.Add(a, uint32((hi^a2)&255<<2)+uint32(_consts[72])))
	a3 = hj ^ int32(uint32(a2)>>8)
	if s == 5 {
		t = a3
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	hl = *(*int32)(unsafe.Add(a, uint32((hk^a3)&255<<2)+uint32(_consts[72])))
	a4 = hl ^ int32(uint32(a3)>>8)
	if s == 6 {
		t = a4
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	hn = *(*int32)(unsafe.Add(a, uint32((hm^a4)&255<<2)+uint32(_consts[72])))
	t = hn ^ int32(uint32(a4)>>8)
a:
	eI = t ^ -1
av:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eI
	goto g
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	A = b9 & 65535
	B = int32(uint32(b9) >> 16)
	if b == 1 {
		goto aw
	}
	if f != 0 {
		goto ax
	}
	dJ = 1
ay:
	aP = dJ
h:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aP
	goto g
aw:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aq = A + fc
	if 65520 < uint32(aq) {
		goto az
	}
	ar = aq
aA:
	ca = ar + B
	cb = ca << 16
	if 65520 < uint32(ca) {
		goto aB
	}
	cc = cb
aC:
	aP = cc | ar
	goto h
az:
	ar = aq - 65521
	goto aA
aB:
	cc = cb + 983040
	goto aC
ax:
	if 16 <= uint32(b) {
		goto aD
	}
	if b == 0 {
		K = A
		aG = B
		goto i
	}
	c1 = b & 3
	if c1 == 0 {
		goto aE
	}
	c2 = b
	aA = f
	c3 = A
	c4 = B
	c5 = c1
aF:
	aB = 1
	c6 = aA + aB
	c7 = c2 - aB
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = c3 + fJ
	c8 = aC + c4
	c9 = c5 - aB
	if c9 != 0 {
		c2 = c7
		aA = c6
		c3 = aC
		c4 = c8
		c5 = c9
		goto aF
	}
	da = c7
	db = c6
	aD = aC
	aE = c8
aG:
	if uint32(b) < 4 {
		K = aD
		aG = aE
		goto i
	}
	dc = da
	D = db
	dd = aD
	de = aE
aH:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	df = dd + fK
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	dg = df + fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	dh = dg + fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	aF = dh + fN
	di = aF + (dh + (dg + (de + df)))
	dj = 4
	dk = dc - dj
	if dk != 0 {
		dc = dk
		D = D + dj
		dd = aF
		de = di
		goto aH
	}
	K = aF
	aG = di
i:
	dl = 65521
	fO = base.I32_rem_u_s(aG, dl)
	if 65520 < uint32(K) {
		goto aI
	}
	dm = K
aJ:
	aP = fO<<16 | dm
	goto h
j:
	dJ = dI<<16 | dH
	goto ay
c:
	dG = 65521
	fU = base.I32_rem_u_s(aO, dG)
	fV = base.I32_rem_u_s(aN, dG)
	dH = fV
	dI = fU
	goto j
k:
	if uint32(J) < 4 {
		aN = aK
		aO = aL
		goto c
	}
	dx = dv
	E = dw
	dy = aK
	dz = aL
aK:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dA = dy + fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	dB = dA + fR
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dC = dB + fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aM = dC + fT
	dD = aM + (dC + (dB + (dz + dA)))
	dE = 4
	dF = dx - dE
	if dF != 0 {
		dx = dF
		E = E + dE
		dy = aM
		dz = dD
		goto aK
	}
	aN = aM
	aO = dD
	goto c
aL:
	dn = J
	aH = ax
	do = ay
	dp = az
	dq = c0
aM:
	aI = 1
	dr = aH + aI
	ds = dn - aI
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aJ = do + fP
	dt = aJ + dp
	du = dq - aI
	if du != 0 {
		dn = ds
		aH = dr
		do = aJ
		dp = dt
		dq = du
		goto aM
	}
	dv = ds
	dw = dr
	aK = aJ
	aL = dt
	goto k
aD:
	if 5552 <= uint32(b) {
		goto aN
	}
	cB = f
	cC = b
	cD = A
	cE = B
aO:
	g = cB
	cF = cC
	cG = cD
	cH = cE
aP:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cI = cG + ft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	cJ = cI + fu
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	cK = cJ + fv
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	cL = cK + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	cM = cL + fx
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	cN = cM + fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	cO = cN + fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	cP = cO + fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	cQ = cP + fB
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	cR = cQ + fC
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	cS = cR + fD
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	cT = cS + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	cU = cT + fF
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	cV = cU + fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	cW = cV + fH
	cX = 15
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g+cX))))
	ab = cW + fI
	aw = cI + cH + cJ + cK + cL + cM + cN + cO + cP + cQ + cR + cS + cT + cU + cV + cW + ab
	cY = 16
	cZ = g + cY
	ac = cF - cY
	if uint32(cX) < uint32(ac) {
		g = cZ
		cF = ac
		cG = ab
		cH = aw
		goto aP
	}
	if ac == 0 {
		aN = ab
		aO = aw
		goto c
	}
	ax = cZ
	J = ac
	ay = ab
	az = aw
aQ:
	c0 = J & 3
	if c0 != 0 {
		goto aL
	}
	dv = J
	dw = ax
	aK = ay
	aL = az
	goto k
aN:
	as = f
	cd = b
	ce = A
	cf = B
aR:
	cg = ce
	ch = cf
	at = 0
aS:
	h = as + at
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ci = cg + fd
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	cj = ci + fe
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ck = cj + ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	cl = ck + fg
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	cm = cl + fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	cn = cm + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	co = cn + fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	cp = co + fk
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	cq = cp + fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	cr = cq + fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	cs = cr + fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	ct = cs + fo
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	cu = ct + fp
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	cv = cu + fq
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	cw = cv + fr
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(h+15))))
	au = cw + fs
	cx = ci + ch + cj + ck + cl + cm + cn + co + cp + cq + cr + cs + ct + cu + cv + cw + au
	cy = at + 16
	if cy != 5552 {
		cg = au
		ch = cx
		at = cy
		goto aS
	}
	cz = 65521
	Z = base.I32_rem_u_s(cx, cz)
	aa = base.I32_rem_u_s(au, cz)
	cA = 5552
	av = as + cA
	C = cd - cA
	if 5551 < uint32(C) {
		as = av
		cd = C
		ce = aa
		cf = Z
		goto aR
	}
	if C == 0 {
		dH = aa
		dI = Z
		goto j
	}
	if uint32(C) < 16 {
		ax = av
		J = C
		ay = aa
		az = Z
		goto aQ
	}
	cB = av
	cC = C
	cD = aa
	cE = Z
	goto aO
aE:
	da = b
	db = f
	aD = A
	aE = B
	goto aG
aI:
	dm = K - dl
	goto aJ
aq:
	eI = 0
	goto av
ar:
	if f&3 == 0 {
		x = f
		F = b
		G = ad
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fY = *(*int32)(unsafe.Add(a, uint32((fX^ad)&255<<2)+uint32(_consts[72])))
	aQ = fY ^ int32(uint32(ad)>>8)
	dK = 1
	dL = f + dK
	dM = b - dK
	if dM == 0 {
		goto l
	}
	if dL&3 == 0 {
		goto l
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aR = 2
	f0 = *(*int32)(unsafe.Add(a, uint32((fZ^aQ)&255<<(uint(aR)%32))+uint32(_consts[72])))
	aS = f0 ^ int32(uint32(aQ)>>8)
	dN = f + aR
	dO = b - aR
	if dO == 0 {
		goto m
	}
	if dN&3 == 0 {
		goto m
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	f2 = *(*int32)(unsafe.Add(a, uint32((f1^aS)&255<<2)+uint32(_consts[72])))
	aT = f2 ^ int32(uint32(aS)>>8)
	dP = 3
	dQ = f + dP
	dR = b - dP
	if dR == 0 {
		goto n
	}
	if dQ&3 == 0 {
		goto n
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	f4 = *(*int32)(unsafe.Add(a, uint32((f3^aT)&255<<2)+uint32(_consts[72])))
	dS = 4
	x = f + dS
	F = b - dS
	G = f4 ^ int32(uint32(aT)>>8)
b:
	aU = base.I32_div_u_s(F, int32(20))
	dT = aU - 1
	if dT == 0 {
		goto aT
	}
	dU = G
	y = x
	dV = o
	dW = o
	dX = o
	dY = o
	dZ = dT
aU:
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = f5 ^ dU
	L = 22
	j = 1020
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(L)%32))&j)+uint32(_consts[73])))
	N = 14
	f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(N)%32))&j)+uint32(_consts[74])))
	O = 6
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(O)%32))&j)+uint32(_consts[75])))
	P = 255
	Q = 2
	f9 = *(*int32)(unsafe.Add(a, uint32(ae&P<<(uint(Q)%32))+uint32(_consts[76])))
	d0 = f6 ^ (f7 ^ (f8 ^ f9))
	ga = *(*int32)(unsafe.Add(a, uint32(y+16)))
	af = ga ^ dY
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(L)%32))&j)+uint32(_consts[73])))
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(N)%32))&j)+uint32(_consts[74])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(O)%32))&j)+uint32(_consts[75])))
	ge = *(*int32)(unsafe.Add(a, uint32(af&P<<(uint(Q)%32))+uint32(_consts[76])))
	d1 = gb ^ (gc ^ (gd ^ ge))
	gf = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ag = gf ^ dX
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(L)%32))&j)+uint32(_consts[73])))
	gh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(N)%32))&j)+uint32(_consts[74])))
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(O)%32))&j)+uint32(_consts[75])))
	gj = *(*int32)(unsafe.Add(a, uint32(ag&P<<(uint(Q)%32))+uint32(_consts[76])))
	d2 = gg ^ (gh ^ (gi ^ gj))
	gk = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ah = gk ^ dV
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(L)%32))&j)+uint32(_consts[73])))
	gm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(N)%32))&j)+uint32(_consts[74])))
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(O)%32))&j)+uint32(_consts[75])))
	gp = *(*int32)(unsafe.Add(a, uint32(ah&P<<(uint(Q)%32))+uint32(_consts[76])))
	d3 = gl ^ (gm ^ (gn ^ gp))
	gq = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ai = gq ^ dW
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(L)%32))&j)+uint32(_consts[73])))
	gs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(N)%32))&j)+uint32(_consts[74])))
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(O)%32))&j)+uint32(_consts[75])))
	gu = *(*int32)(unsafe.Add(a, uint32(ai&P<<(uint(Q)%32))+uint32(_consts[76])))
	d4 = gr ^ (gs ^ (gt ^ gu))
	d5 = dZ - 1
	if d5 != 0 {
		dU = d0
		y = y + 20
		dV = d3
		dW = d4
		dX = d2
		dY = d1
		dZ = d5
		goto aU
	}
	d6 = 20
	z = x + aU*d6 - d6
	d7 = d0
	d8 = d3
	d9 = d4
	ea = d2
	eb = d1
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	ec = gz ^ d7
	c = 8
	d = 255
	e = 2
	gA = *(*int32)(unsafe.Add(a, uint32(ec&d<<(uint(e)%32))+uint32(_consts[72])))
	ed = int32(uint32(ec)>>(uint(c)%32)) ^ gA
	gB = *(*int32)(unsafe.Add(a, uint32(ed&d<<(uint(e)%32))+uint32(_consts[72])))
	ee = int32(uint32(ed)>>(uint(c)%32)) ^ gB
	gC = *(*int32)(unsafe.Add(a, uint32(ee&d<<(uint(e)%32))+uint32(_consts[72])))
	ef = int32(uint32(ee)>>(uint(c)%32)) ^ gC
	gD = *(*int32)(unsafe.Add(a, uint32(ef&d<<(uint(e)%32))+uint32(_consts[72])))
	eg = gy ^ (gD ^ d9) ^ int32(uint32(ef)>>(uint(c)%32))
	gE = *(*int32)(unsafe.Add(a, uint32(eg&d<<(uint(e)%32))+uint32(_consts[72])))
	eh = int32(uint32(eg)>>(uint(c)%32)) ^ gE
	gF = *(*int32)(unsafe.Add(a, uint32(eh&d<<(uint(e)%32))+uint32(_consts[72])))
	ei = int32(uint32(eh)>>(uint(c)%32)) ^ gF
	gG = *(*int32)(unsafe.Add(a, uint32(ei&d<<(uint(e)%32))+uint32(_consts[72])))
	ej = int32(uint32(ei)>>(uint(c)%32)) ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(ej&d<<(uint(e)%32))+uint32(_consts[72])))
	ek = gx ^ (gH ^ d8) ^ int32(uint32(ej)>>(uint(c)%32))
	gI = *(*int32)(unsafe.Add(a, uint32(ek&d<<(uint(e)%32))+uint32(_consts[72])))
	el = int32(uint32(ek)>>(uint(c)%32)) ^ gI
	gJ = *(*int32)(unsafe.Add(a, uint32(el&d<<(uint(e)%32))+uint32(_consts[72])))
	em = int32(uint32(el)>>(uint(c)%32)) ^ gJ
	gK = *(*int32)(unsafe.Add(a, uint32(em&d<<(uint(e)%32))+uint32(_consts[72])))
	en = int32(uint32(em)>>(uint(c)%32)) ^ gK
	gL = *(*int32)(unsafe.Add(a, uint32(en&d<<(uint(e)%32))+uint32(_consts[72])))
	eo = gw ^ (gL ^ ea) ^ int32(uint32(en)>>(uint(c)%32))
	gM = *(*int32)(unsafe.Add(a, uint32(eo&d<<(uint(e)%32))+uint32(_consts[72])))
	ep = int32(uint32(eo)>>(uint(c)%32)) ^ gM
	gN = *(*int32)(unsafe.Add(a, uint32(ep&d<<(uint(e)%32))+uint32(_consts[72])))
	eq = int32(uint32(ep)>>(uint(c)%32)) ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(eq&d<<(uint(e)%32))+uint32(_consts[72])))
	er = int32(uint32(eq)>>(uint(c)%32)) ^ gO
	gP = *(*int32)(unsafe.Add(a, uint32(er&d<<(uint(e)%32))+uint32(_consts[72])))
	es = gv ^ (gP ^ eb) ^ int32(uint32(er)>>(uint(c)%32))
	gQ = *(*int32)(unsafe.Add(a, uint32(es&d<<(uint(e)%32))+uint32(_consts[72])))
	et = int32(uint32(es)>>(uint(c)%32)) ^ gQ
	gR = *(*int32)(unsafe.Add(a, uint32(et&d<<(uint(e)%32))+uint32(_consts[72])))
	eu = int32(uint32(et)>>(uint(c)%32)) ^ gR
	gS = *(*int32)(unsafe.Add(a, uint32(eu&d<<(uint(e)%32))+uint32(_consts[72])))
	ev = int32(uint32(eu)>>(uint(c)%32)) ^ gS
	gT = *(*int32)(unsafe.Add(a, uint32(ev&d<<(uint(e)%32))+uint32(_consts[72])))
	aV = z + 20
	aj = F + aU*-20
	aW = int32(uint32(ev)>>(uint(c)%32)) ^ gT
	goto as
l:
	x = dL
	F = dM
	G = aQ
	goto b
m:
	x = dN
	F = dO
	G = aS
	goto b
n:
	x = dQ
	F = dR
	G = aT
	goto b
aT:
	z = x
	d7 = G
	d8 = o
	d9 = o
	ea = o
	eb = o
	goto aV
at:
	l = aV
	ew = aj
	aX = aW
aW:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = 255
	p = 2
	gV = *(*int32)(unsafe.Add(a, uint32((gU^aX)&q<<(uint(p)%32))+uint32(_consts[72])))
	n = 8
	ex = gV ^ int32(uint32(aX)>>(uint(n)%32))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	gX = *(*int32)(unsafe.Add(a, uint32((gW^ex)&q<<(uint(p)%32))+uint32(_consts[72])))
	ey = int32(uint32(ex)>>(uint(n)%32)) ^ gX
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	gZ = *(*int32)(unsafe.Add(a, uint32((gY^ey)&q<<(uint(p)%32))+uint32(_consts[72])))
	ez = int32(uint32(ey)>>(uint(n)%32)) ^ gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	g1 = *(*int32)(unsafe.Add(a, uint32((g0^ez)&q<<(uint(p)%32))+uint32(_consts[72])))
	eA = int32(uint32(ez)>>(uint(n)%32)) ^ g1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	g3 = *(*int32)(unsafe.Add(a, uint32((g2^eA)&q<<(uint(p)%32))+uint32(_consts[72])))
	eB = int32(uint32(eA)>>(uint(n)%32)) ^ g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	g5 = *(*int32)(unsafe.Add(a, uint32((g4^eB)&q<<(uint(p)%32))+uint32(_consts[72])))
	eC = int32(uint32(eB)>>(uint(n)%32)) ^ g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	g7 = *(*int32)(unsafe.Add(a, uint32((g6^eC)&q<<(uint(p)%32))+uint32(_consts[72])))
	eD = int32(uint32(eC)>>(uint(n)%32)) ^ g7
	eE = 7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+eE))))
	g9 = *(*int32)(unsafe.Add(a, uint32((g8^eD)&q<<(uint(p)%32))+uint32(_consts[72])))
	eF = int32(uint32(eD)>>(uint(n)%32)) ^ g9
	eG = l + n
	aY = ew - n
	if uint32(eE) < uint32(aY) {
		l = eG
		ew = aY
		aX = eF
		goto aW
	}
	r = eG
	s = aY
	ak = eF
	goto au
w:
	eT = 258
	eU = a9 - T
	if uint32(eT) <= uint32(eU) {
		goto aX
	}
	am = eU
aY:
	if am != 0 {
		goto aZ
	}
a0:
	eY = T + am
	goto B
aX:
	am = eT
	goto aY
aZ:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hC+T, int32(0), am)
	goto a0
x:
	an = eW
	goto y
z:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hD+H, int32(0), an)
	goto A
}
func Fn13394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, ad, e, ae, c, af, C, D, ag, b, ah, u, E, ai, F, aj int32
	var G, ak, al, H, am, f, I, an, J, ao, ap, aq, h, K, i, L int32
	var j, ar, as, v, k, l, at, au, w, av, aw, ax, ay, x, az, aA int32
	var y, aB, aC, N, aD, n, o, aE, aF, z, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, O, p, aT, aU, P, A, aV, aW, aX int32
	var Q, aY, aZ, a0, a1, a2, a3, q, a4, a5, R, S, a6, a7, a8, r int32
	var a9, ba, T, U, bb, bc, bd, s, t, be, bf, V, bg, d, bh, bi int32
	var bj, W int32
	var X, bk, Y, Z, B, aa, ab, ac, bl, bm int64
	g = 0
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	c = Fn14112(m, g, e+12, l2, 23312080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	if l0 != 0 {
		goto k
	}
l:
	D = Fn13587(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D == 0 {
		d = g
		goto b
	}
	b = D
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 1 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = u >> 8
	if E == 3 {
		goto c
	}
	if E == 254 {
		goto c
	}
	if u == 256 {
		goto c
	}
	s = 259
	t = 295
d:
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8988693, t, 8420451)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 20, s, V, V)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = b
b:
	Fn14126(m, c, 23312080)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l0 != 0 {
		goto o
	}
e:
	Fn13588(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
p:
	W = 0
q:
	m.G0 = e + 16
	return W
a:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		b = C
		goto m
	}
	goto l
n:
	s = 254
	t = 288
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	ai = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ai
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj != 2 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	H = ak<<8 | al | 50331648
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = H
	am = m.G0
	f = am + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	I = Fn13534(m, f, 25496672, 9)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if I != 0 {
		h = I
		goto f
	}
	J = Fn13534(m, f, 25497248, 167)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if J != 0 {
		h = J
		goto f
	}
	ap = Fn13534(m, f, 25507936, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = ap
f:
	m.G0 = f - -64
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = h
	if h == 0 {
		d = b
		goto b
	}
	K = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == K {
		v = K
		goto g
	}
	L = 0
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == L {
		v = L
		goto g
	}
	if 32 < uint32(j) {
		d = b
		goto b
	}
	if j != 0 {
		goto s
	}
t:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	v = as
g:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = v
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		w = g
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		w = g
		goto h
	}
	if 512 < uint32(l) {
		d = b
		goto b
	}
	if l != 0 {
		goto u
	}
v:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	w = au
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if X != 0 {
		goto w
	}
	bk = Fn16051(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Y = bk
x:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if Z == 0 {
		goto y
	}
	B = Z * 1000000000
z:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	ab = aa + B
	if uint64(ab) < uint64(aa) {
		goto A
	}
	ac = ab
B:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	aw = *(*int32)(unsafe.Add(a, uint32(b)+672))
	Fn17028(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ay
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	az = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Fn15598(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if y != 0 {
		goto C
	}
D:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		z = x
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		z = x
		goto i
	}
	if 32 < uint32(o) {
		d = b
		goto b
	}
	if o != 0 {
		goto E
	}
F:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aF
i:
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = z
	aG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aI = Fn13395(m, b+736, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		d = b
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aL = Fn13395(m, b+656, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = b
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aO = Fn13395(m, b+660, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		d = b
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*uint32)(unsafe.Add(a, uint32(b)+748)) = uint32(bl)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+740))
	Fn15841(m, aR, 8988693, 373)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if p != 0 {
		goto G
	}
	P = O
H:
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = P
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != 0 {
		goto I
	}
	Q = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = Q
	aY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aZ = Fn13395(m, b+772, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		d = b
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*uint32)(unsafe.Add(a, uint32(b)+784)) = uint32(bm)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	Fn15841(m, a2, 8988693, 401)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if q != 0 {
		goto K
	}
	R = O
	S = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*uint8)(unsafe.Add(a, uint32(b)+768)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	Fn15841(m, a7, 8988693, 413)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if r != 0 {
		goto M
	}
	T = 0
	U = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = T
	Fn14126(m, c, 23312080)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l0 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bc != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
j:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd
	W = b
	goto q
r:
	s = 137
	t = 304
	goto d
s:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	base.MemoryCopy(m, b+588, ar, j)
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	base.MemoryCopy(m, b+72, at, l)
	goto v
w:
	Y = X * 1000000000
	goto x
y:
	B = 3000000000
	goto z
A:
	ac = -1
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	N = Fn17008(m, e+8, aC, l3, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = N
	if N == 0 {
		d = b
		goto b
	}
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	base.MemoryCopy(m, b+624, aE, o)
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	P = aU
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV == 1 {
		aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
		Q = aX
		goto J
	}
	s = 271
	t = 384
	goto d
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	R = a4
	S = a5
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	T = a9
	U = ba
	goto N
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi == d {
		goto p
	}
	goto e
	goto e
}
func Fn13456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aa, b, C, ab, D, ac, l, ad, ae, E, af, q, ag, ah, F int32
	var ai, u, n, G, H, I, aj, v, ak, al, am, an, ao, J, ap, w int32
	var x, K, k, aq, ar, as, at, au, av, aw, ax, ay, y, az, aA, r int32
	var s, L, aB, aC, c, aD, aE, aF, aG, d, aH, aI, aJ, N, aK, aL int32
	var aM, aN, aO, aP, O, aQ, aR, aS, aT, aU, t, z, aV, aW, aX, A int32
	var aY, aZ, a0, o, a1, a2, P, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, Q, i, bd, R, S, be, bf, e, bg, bh, B, bi, bj, bk, bl int32
	var T, bm, bn, bo, U, V, p, bp, W, bq, br, bs, bt, bu, bv, X int32
	var Y, bw, bx, f, g, by, bz int32
	var h, Z, bA, bB, bC int64
	_, _, _, _, _ = aM, aR, bd, bs, bw
	j = 0
	aa = m.G0
	b = aa - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = Fn13382(m, l0)
	a = m.M
	D = ab & 255
	if uint32(D) <= 14 {
		goto g
	}
	l = j
h:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	if q == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	if l1 == 0 {
		goto k
	}
	I = -8
	if u != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if aj != 0 {
		w = n
		x = I
		goto d
	}
	v = 0
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = Fn16293(m, ak, l2, 8, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 < al {
		f = v
		g = 1
		goto c
	}
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1062, 8693810)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = 0
	Fn13931(m, l0, 80, 424, J, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = v
	g = 0
c:
	Fn15841(m, 0, 8981437, 1107)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15016(m, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.G0 = b + 208
	return g
g:
	ac = *(*int32)(unsafe.Add(a, uint32(C+D<<2)+840))
	l = ac
	goto h
i:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1038, 8693810)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 424, E, E)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		f = j
		g = j
		goto c
	}
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1042, 8693810)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 80, 424, F, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = j
	g = j
	goto c
d:
	K = w + q + x
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	k = Fn15015(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	ar = Fn15022(m, k, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		goto e
	}
	at = Fn15023(m, k, q, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		goto e
	}
	av = Fn15025(m, k, b, b+72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 < av {
		goto m
	}
e:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1078, 8693810)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = k
	g = y
	goto c
k:
	G = n - l3
	if u != 0 {
		goto n
	}
	H = G - 4
o:
	w = H
	x = 30
	goto d
n:
	H = G
	goto o
l:
	w = n
	x = I
	goto d
m:
	Fn15016(m, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	s = 961
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)+672))
	c = Fn15643(m, aB, 9100185, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if c == 0 {
		e = s
		goto b
	}
	aE = Fn15427(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 1 {
		e = s
		goto b
	}
	aG = m.G0
	d = aG - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 1
	if c != 0 {
		goto p
	}
q:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8987182, 907, 8851740)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 6, 147, N, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	A = -2
f:
	m.G0 = d + 80
	if A != 1 {
		e = s
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = Fn15661(m, c, l, base.B2i32(aY == 0), 2048, 4099)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 1 {
		e = s
		goto b
	}
	o = 977
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a2 != 0 {
		goto r
	}
	P = 2540
s:
	a3 = Fn15662(m, c, base.B2i32(a1 == 0), 8410788, 2048, 4101, l0+P, 32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 1 {
		e = o
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = Fn15662(m, c, base.B2i32(a5 == 0), 8473094, 2048, 4100, b+80, r)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 1 {
		e = o
		goto b
	}
	a8 = Fn15429(m, c, 0, b+76)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 1 {
		e = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != ba {
		e = o
		goto b
	}
	bb = Fn15429(m, c, b+144, b+76)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 1 {
		e = o
		goto b
	}
	Q = 988
	if uint32(r) < 8 {
		e = Q
		goto b
	}
	i = 1
	bd = base.B2i32(l1 == i)
	if l1 == i {
		goto t
	}
	R = 23318256
u:
	if l1 == i {
		goto v
	}
	S = 23
w:
	be = Fn13675(m, l0, l, b+144, R, S, b, r, l2, 8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto x
	}
	e = Q
b:
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8981437, e, 8630076)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 80, 786691, B, B)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15645(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1088, 8693810)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	T = 0
	Fn13931(m, l0, 80, 786691, T, T)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = B
	g = 0
	goto c
x:
	Fn15645(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bo != 0 {
		goto y
	}
	U = l0 + 2504
z:
	if l1 == 1 {
		goto A
	}
	V = l2
B:
	bC = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bC
	p = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bp == p {
		f = p
		g = i
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if W != 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	bs = Fn13454(m, l0, bq, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bu == 0 {
		f = p
		g = i
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	X = bv
D:
	if X != 2 {
		f = p
		g = i
		goto c
	}
	if u != 0 {
		goto E
	}
	Y = l3 + 4
F:
	bw = Fn13454(m, l0, q, n-Y)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	f = p
	g = i
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aL == 0 {
		goto H
	}
	t = d + 32
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d + 76
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = 8854400
	z = d + 12
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(z))) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bB
	aW = Fn15651(m, c, d+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	A = aW
	goto f
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aH&8 != 0 {
		goto G
	}
	goto q
H:
	aM = Fn14963(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1183, 8995661)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 6, 147, O, O)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn14964(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn15657(m, c, -1, 2048, 4103, 1, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	A = aT
	goto f
r:
	P = 260
	goto s
t:
	R = 23318224
	goto u
v:
	S = 27
	goto w
y:
	U = l2
	goto z
A:
	V = U
	goto B
C:
	X = W
	goto D
E:
	Y = l3
	goto F
}
func Fn13472(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, h, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, f, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var i, aR, aS, aT, j, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, k, a9, ba, d, l, c, bb, n, bc, bd, be, bf int32
	var o, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, b, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, e, p, bR, bS, q, bT, bU int32
	_, _, _, _ = A, D, F, aa
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u != 0 {
		goto f
	}
g:
	F = Fn13696(m, l0+2708)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	Fn16941(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	if f != 0 {
		goto h
	}
i:
	Fn16460(m, f, 9057)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	Fn16528(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+968)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	Fn17028(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+984)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+972)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn14433(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	Fn16448(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	Fn16448(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	Fn16448(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+996))
	Fn16448(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if Z != 0 {
		goto j
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	Fn13588(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	Fn15841(m, ag, 8987124, 1525)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	Fn13400(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	Fn15841(m, ak, 8987124, 1528)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	Fn15841(m, am, 8987124, 1531)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	Fn13463(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2144))
	Fn15841(m, aq, 8987124, 1533)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	Fn15841(m, as, 8987124, 1534)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	Fn15841(m, au, 8987124, 1535)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2176))
	Fn15841(m, aw, 8987124, 1536)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+2184))
	Fn15841(m, ay, 8987124, 1537)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	Fn15841(m, aA, 8987124, 1538)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	Fn16460(m, aC, 9058)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15841(m, aE, 8987124, 1542)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	Fn16460(m, aG, 9059)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if g != 0 {
		goto l
	}
m:
	Fn16460(m, g, 9022)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+2588))
	Fn14655(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+2100))
	Fn15841(m, aL, 8987124, 1552)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	Fn15841(m, aN, 8987124, 1554)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	Fn15841(m, aP, 8987124, 1555)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if i != 0 {
		goto n
	}
	j = 0
o:
	Fn15841(m, j, 8987124, 1558)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	Fn15841(m, aV, 8987124, 1559)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	Fn15016(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1996))
	Fn16460(m, aZ, 9020)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2000))
	Fn16460(m, a1, 9020)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	Fn15841(m, a3, 8987124, 1565)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	Fn15841(m, a5, 8987124, 1566)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	Fn16528(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto p
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if d != 0 {
		goto r
	}
s:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	Fn15841(m, bi, 8987124, 1576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	Fn16448(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14256(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14256(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15841(m, bq, 8987124, 1593)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	b = l0 + 2284
	if b != 0 {
		goto t
	}
b:
	bU = m.G0
	m.G0 = bU + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = Fn14253(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, x, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = Fn14230(m, C)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		goto g
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 9056
	goto i
j:
	aa = Fn13599(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9060
	goto m
n:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+620))
	Fn15841(m, aR, 8987124, 1557)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	j = aT
	goto o
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		goto u
	}
v:
	Fn15841(m, d, 8976307, 41)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto s
u:
	c = l
w:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bb != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, d, bc, bd, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn15841(m, c, 8976307, 37)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto w
	}
	goto v
t:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn13450(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, bu, 8981437, 185)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, bw, 8981437, 186)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15841(m, by, 8981437, 187)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, bA, 8981437, 188)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15841(m, bC, 8981437, 189)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15841(m, bE, 8981437, 190)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15841(m, bG, 8981437, 191)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn15841(m, bI, 8981437, 192)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn15841(m, bK, 8981437, 193)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn15719(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15841(m, bO, 8981437, 195)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bQ != 0 {
		goto x
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto b
x:
	e = l0 + 2512
	p = 0
y:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn15598(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	q = p + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if q != bT {
		e = e + 4
		p = q
		goto y
	}
	goto d
	goto d
}
func Fn13621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, f, d, l, R, aU, aV, aW, aX, aY, h, aZ, a0, a1, S, a2 int32
	var b, T, n, U, a3, V, W, i, a4, a5, a6, o, a7, a8, X, a9 int32
	var g, Y, p, Z, ba, aa, ab, j, bb, bc, bd, ac, be, bf, ad, bg int32
	var ae, q, af, bh, ag, ah, r, bi, bj, ai, bk, bl, aj, bm, ak, s int32
	var al, bn, am, an, k, bo, bp, bq, ao, br, bs, ap, bt, aq, t, ar int32
	var bu, as, at, u, bv, bw, bx, by, v, bz, au, w, av, bA, aw, ax int32
	var x, bB, bC, ay, bD, bE, y, bF, az, aA, z, aB, bG, aC, aD, A int32
	var B, bH, bI, bJ, bK, C, bL, aE, D, aF, bM, aG, aH, E, bN, bO int32
	var bP, bQ, F, bR, aI, G, aJ, bS, aK, aL, H, I, bT, bU, bV, bW int32
	var J, bX, aM, K, aN, bY, aO, aP, L, bZ, b0, b1, b2, N, b3, b4 int32
	var b5, aQ, b6, b7, b8, b9, ca, aR, cb, cc, cd, aS, ce, cf, O, P int32
	var e, c, cg, ch, ci, cj, ck, cl, Q int32
	_, _ = b6, ce
	aT = m.G0
	f = aT - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)+984))
	R = *(*int32)(unsafe.Add(a, uint32(d)+980))
	if l == R {
		goto q
	}
	S = R
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+976))
	b = a2 + S*40
	if l0 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto d
	}
	n = l0
	U = T
s:
	a3 = Fn27948(m, 8824604, U)
	a = m.M
	if a3 == 0 {
		goto t
	}
	V = n + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		n = V
		U = W
		goto s
	}
d:
	i = 0
u:
	if i != 0 {
		goto v
	}
w:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 268, 8521775)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 20, 524550, o, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	O = o
	P = b
x:
	if P == 0 {
		Q = O
		goto e
	}
	e = O
	c = P
b:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15841(m, cg, 8987455, 363)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15841(m, ci, 8987455, 364)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, ck, 8987455, 365)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Q = e
e:
	m.G0 = f + 16
	return Q
q:
	if l == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+976))
	aX = Fn15746(m, aW, l+10, 40, 8987455, 254)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = aX
z:
	if h == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+976)) = h
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+984))
	base.MemoryFill(m, h+aZ*40, int32(0), int32(400))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+984))
	*(*int32)(unsafe.Add(a, uint32(d)+984)) = a0 + 10
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+980))
	S = a1
	goto r
y:
	aU = Fn15743(m, 10, 40, 8987455, 249)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		h = aU
		goto z
	}
a:
	return 0
A:
	Q = 0
	goto e
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = Fn15852(m, a8, 8987455, 271)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	g = 0
	if X == g {
		e = g
		c = b
		goto b
	}
	if l0 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		goto f
	}
	p = l0
	Z = Y
C:
	ba = Fn27948(m, 8716753, Z)
	a = m.M
	if ba == 0 {
		goto D
	}
	aa = p + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		p = aa
		Z = ab
		goto C
	}
f:
	j = 0
E:
	if j != 0 {
		goto F
	}
G:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8987455, 277, 8521775)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 20, 524550, ac, ac)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = g
	c = b
	goto b
t:
	i = n
	goto u
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a4 == 4 {
		goto B
	}
	goto w
H:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = Fn15852(m, bf, 8987455, 280)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if ad == 0 {
		e = g
		c = b
		goto b
	}
	if l0 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		goto g
	}
	q = l0
	af = ae
I:
	bh = Fn27948(m, 8892990, af)
	a = m.M
	if bh == 0 {
		goto J
	}
	ag = q + 20
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		q = ag
		af = ah
		goto I
	}
g:
	r = 0
K:
	if r == 0 {
		goto h
	}
	bi = Fn15912(m, r, f+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ai) < 65536 {
		goto L
	}
h:
	Fn14959(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14960(m, 8987455, 286, 8521775)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 20, 524550, aj, aj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = g
	c = b
	goto b
D:
	j = p
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bb == 4 {
		goto H
	}
	goto G
L:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ai)
	if l0 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto i
	}
	s = l0
	al = ak
M:
	bn = Fn27948(m, 8764915, al)
	a = m.M
	if bn == 0 {
		goto N
	}
	am = s + 20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		s = am
		al = an
		goto M
	}
i:
	k = 0
O:
	if k != 0 {
		goto P
	}
Q:
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8987455, 293, 8521775)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 20, 524550, ao, ao)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	e = g
	c = b
	goto b
J:
	r = q
	goto K
R:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = Fn15852(m, bs, 8987455, 296)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if ap == 0 {
		e = g
		c = b
		goto b
	}
	if l0 == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto j
	}
	t = l0
	ar = aq
S:
	bu = Fn27948(m, 8507718, ar)
	a = m.M
	if bu == 0 {
		goto T
	}
	as = t + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		t = as
		ar = at
		goto S
	}
j:
	u = 0
U:
	if u != 0 {
		goto V
	}
W:
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8987455, 302, 8521775)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 20, 524550, v, v)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = v
	c = b
	goto b
N:
	k = s
	goto O
P:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bo == 4 {
		goto R
	}
	goto Q
X:
	if l0 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto k
	}
	w = l0
	av = au
Y:
	bA = Fn27948(m, 8698635, av)
	a = m.M
	if bA == 0 {
		goto Z
	}
	aw = w + 20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		w = aw
		av = ax
		goto Y
	}
k:
	x = 0
aa:
	if x == 0 {
		goto ab
	}
	bB = Fn15912(m, x, f+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto ac
	}
ad:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8987455, 308, 8521775)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 20, 524550, y, y)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = y
	c = b
	goto b
T:
	u = t
	goto U
V:
	bv = Fn15912(m, u, b+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto X
	}
	goto W
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(az)
	if l0 == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == 0 {
		goto m
	}
	z = l0
	aB = aA
ae:
	bG = Fn27948(m, 8531975, aB)
	a = m.M
	if bG == 0 {
		goto af
	}
	aC = z + 20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		z = aC
		aB = aD
		goto ae
	}
m:
	A = 0
ag:
	if A != 0 {
		goto ah
	}
ai:
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8987455, 315, 8521775)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 20, 524550, C, C)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	e = C
	c = b
	goto b
Z:
	x = w
	goto aa
ab:
	az = 0
	goto l
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ay) < 2 {
		az = ay
		goto l
	}
	goto ad
aj:
	if l0 == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto n
	}
	D = l0
	aF = aE
ak:
	bM = Fn27948(m, 8531963, aF)
	a = m.M
	if bM == 0 {
		goto al
	}
	aG = D + 20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		D = aG
		aF = aH
		goto ak
	}
n:
	E = 0
am:
	if E != 0 {
		goto an
	}
ao:
	Fn14959(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14960(m, 8987455, 321, 8521775)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 20, 524550, F, F)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	e = F
	c = b
	goto b
af:
	A = z
	goto ag
ah:
	B = b + 20
	bH = Fn15907(m, A, B)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto aj
	}
	goto ai
ap:
	if l0 == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI == 0 {
		goto o
	}
	G = l0
	aJ = aI
aq:
	bS = Fn27948(m, 8531950, aJ)
	a = m.M
	if bS == 0 {
		goto ar
	}
	aK = G + 20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		G = aK
		aJ = aL
		goto aq
	}
o:
	H = 0
as:
	if H != 0 {
		goto at
	}
au:
	Fn14959(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn14960(m, 8987455, 327, 8521775)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 20, 524550, J, J)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = J
	c = b
	goto b
al:
	E = D
	goto am
an:
	bN = Fn15907(m, E, b+24)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto ap
	}
	goto ao
av:
	if l0 == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto p
	}
	K = l0
	aN = aM
aw:
	bY = Fn27948(m, 8531937, aN)
	a = m.M
	if bY == 0 {
		goto ax
	}
	aO = K + 20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 0 {
		K = aO
		aN = aP
		goto aw
	}
p:
	L = 0
ay:
	if L != 0 {
		goto az
	}
aA:
	Fn14959(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 333, 8521775)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 20, 524550, N, N)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = N
	c = b
	goto b
ar:
	H = G
	goto as
at:
	I = b + 28
	bT = Fn15907(m, H, I)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto av
	}
	goto au
aB:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if 4 < uint32((b4-256)&65535) {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 772 <= b5 {
		goto aC
	}
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ == 256 {
		goto c
	}
	if 65276 < aQ {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 65279
c:
	b6 = Fn14963(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+672))
	aR = Fn15463(m, b8, b9, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aR != 0 {
		goto aE
	}
	aS = b
aF:
	ce = Fn14964(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	O = 1
	P = aS
	goto x
ax:
	L = K
	goto ay
az:
	bZ = Fn15907(m, L, b+32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto aB
	}
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(B))) = 769
	goto aD
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+980))
	*(*int32)(unsafe.Add(a, uint32(d)+980)) = cc + 1
	Fn15461(m, aR)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aS = 0
	goto aF
}
func Fn13652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, ao, b, x, o, G, ap, aq, H, I, ar, g, as, j, at, J int32
	var K, au, av, aw, ax, ay, az, y, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, L, aJ, aK, N, O, P, Q, aL, aM, aN, aO, A, t, R, aP int32
	var aQ, aR, aS, aT, aU, k, u, B, aV, S, r, aW, aX, aY, aZ, T int32
	var v, z, U, V, a0, W, a1, X, a2, a3, C, D, E, Y, a4, a5 int32
	var Z, aa, ab, p, l, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ac int32
	var bg, bh, s, bi, bj, bk, bl, bm, bn, bo, ad, c, d, e, bp, bq int32
	var br, bs, bt, w, bu, F, n, h, ae, af, ag, ah, ai, bv, aj, bw int32
	var bx, by, ak, al, i, q, bz, am, bA, bB, an int32
	var bC, bD, bE, bF int64
	f = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	if l2 == f {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G)+116))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+40)))
	if aq&8 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 772 {
		goto g
	}
	if H != 65536 {
		goto m
	}
g:
	I = 4
	if uint32(l2) < 32 {
		w = I
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+2200))
	if ar != 0 {
		w = I
		goto d
	}
n:
	g = Fn13653(m, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	j = Fn15058(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+368))
	if J == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aL, l1, l1+16, j, aM, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = aN
r:
	if A < 0 {
		goto s
	}
	switch A {
	case 0:
		c = l2
		d = 4
		e = f
		goto b
	default:
	case 2:
		t = 6
		goto f
	}
	t = 5
f:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R != 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR != 0 {
		goto u
	}
v:
	c = l2
	d = 1
	e = f
b:
	Fn15059(m, j)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn15487(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn13688(m, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15841(m, g, 8987455, 5032)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	F = c
	n = d
	h = e
w:
	if uint32(n) < 3 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+640))
	if af == 0 {
		goto y
	}
	ag = 1
	ah = 16
	if uint32(ah) <= uint32(F) {
		goto z
	}
	ai = F
A:
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+644))
	aj = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, h, l1, ai, n, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	switch aj - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2, 3:
		goto D
	default:
		i = ag
		q = h
	}
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2200))
	if bz != 0 {
		goto E
	}
h:
	if 6 < uint32(i) {
		goto e
	}
	if int32(1)<<(uint(i)%32)&88 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	m.G0 = b + 80
	return i
d:
	Fn15059(m, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	F = l2
	n = w
	h = f
	goto w
l:
	w = 3
	goto d
m:
	if 32 <= uint32(l2) {
		goto n
	}
	w = 4
	goto d
a:
	return 0
o:
	w = 0
	goto d
p:
	c = l2
	d = 0
	e = f
	goto b
i:
	c = ad
	d = 4
	e = 0
	goto b
j:
	u = 1
	if k == 0 {
		c = l2
		d = u
		e = f
		goto b
	}
	B = Fn15099(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if B < 0 {
		c = l2
		d = u
		e = f
		goto b
	}
	S = B + 16
	if uint32(l2) <= uint32(S+k) {
		goto F
	}
	r = l2 - k
	aW = Fn13655(m, g, l1, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW <= 0 {
		c = r
		d = u
		e = f
		goto b
	}
	aY = Fn13656(m, g, b, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		c = r
		d = u
		e = f
		goto b
	}
	T = l1 + r
	v = 0
	if k == v {
		goto G
	}
	if k != 1 {
		goto H
	}
	E = v
	Y = v
I:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+E))))
	Z = Y | (a4 ^ a5)
J:
	aa = Z
K:
	if aa != 0 {
		goto L
	}
	ab = l1 + B + 16
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	p = r - S
	l = Fn15838(m, p, 8987455, 3345)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l != 0 {
		goto M
	}
N:
	Fn15841(m, l, 8987455, 3347)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = p
	d = u
	e = f
	goto b
u:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = Fn15714(m, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = aT
	goto j
q:
	K = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if K != 0 {
		goto O
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(o)+344))
	bE = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	bF = *(*int64)(unsafe.Add(a, uint32(o+352)))
	if bC^bD|(bE^bF) != 0 {
		ad = l2
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+672))
	y = Fn15078(m, ay, 9128023, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+360))
	aC = Fn13654(m, g, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+360))
	aF = Fn15071(m, j, y, aE+32, l1+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < aF {
		goto P
	}
k:
	Fn15057(m, y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
O:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, au, l1, l1+16, j, av, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = aw
	goto r
P:
	Fn15057(m, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+116))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+40)))
	if aK&8 != 0 {
		goto Q
	}
	N = 5
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	if O == 65536 {
		goto R
	}
	P = 6
S:
	if O < 772 {
		goto T
	}
	Q = P
U:
	t = Q
	goto f
Q:
	t = 5
	goto f
R:
	P = N
	goto S
T:
	Q = N
	goto U
s:
	c = l2
	d = 1
	e = f
	goto b
t:
	aP = Fn15489(m, R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = aP
	goto j
F:
	c = l2
	d = 4
	e = f
	goto b
G:
	aa = 0
	goto K
H:
	z = v
	U = v
V:
	V = b + z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = T + z
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V+X))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	C = U | (a0 ^ a1) | (a2 ^ a3)
	D = z + 2
	if k&-2 != D {
		z = D
		U = C
		goto V
	}
	if k&1 == 0 {
		Z = C
		goto J
	}
	E = D
	Y = C
	goto I
L:
	c = r
	d = 4
	e = f
	goto b
W:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bb = Fn15069(m, j, l+ba, b+68)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb <= 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = be + bf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+672))
	s = Fn13394(m, 0, b+76, ac, bg, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj + (l - bk)
	Fn15841(m, l, 8987455, 3361)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s == 0 {
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm == 0 {
		goto Z
	}
	Fn13588(m, s)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
aa:
	c = p
	d = 4
	e = 0
	goto b
M:
	a7 = Fn15066(m, j, l, b+72, ab, p)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < a7 {
		goto W
	}
	goto N
Y:
	Fn14946(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = p
	goto i
Z:
	if l4 == 0 {
		goto ab
	}
	if l4 != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(s)+584)) = l4
	c = p
	d = t
	e = s
	goto b
X:
	Fn15841(m, l, 8987455, 3352)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto aa
ab:
	c = p
	d = t
	e = s
	goto b
ac:
	base.MemoryCopy(m, s+588, l3, l4)
	goto ad
x:
	i = n
	q = h
	goto c
y:
	i = n
	q = h
	goto c
D:
	if uint32(n) < 5 {
		i = ag
		q = h
		goto c
	}
	if aj == 3 {
		goto ae
	}
	al = 6
af:
	i = al
	q = h
	goto c
C:
	Fn13588(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if uint32(n-5) < 4294967294 {
		goto ag
	}
	ak = n
ah:
	i = ak
	q = 0
	goto c
B:
	Fn13588(m, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	i = 2
	q = 0
	goto c
z:
	ai = ah
	goto A
ag:
	ak = 4
	goto ah
ae:
	al = 5
	goto af
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+116))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+40)))
	if bB&8 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 772 {
		goto e
	}
	if an == 65536 {
		goto e
	}
	goto h
	goto h
}
func Fn16146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, aj, b, G, ak, q, al, H, am, I, an, ao, c, J, l, K int32
	var ap, aq, L, ar, as, at, au, r, N, av, O, h, aw, ax, ay, az int32
	var aA, aB, aC, aD, s, aE, aF, P, n, aG, aH, aI, Q, aJ, R, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX, aY, aZ int32
	var T, a0, a1, a2, a3, U, t, a4, a5, V, a6, a7, a8, a9, W, ba int32
	var bb, bc, bd, be, o, bf, bg, u, bh, bi, bj, bk, bl, v, bm, i int32
	var bn, w, bo, bp, e, X, Y, bq, br, bs, bt, Z, x, bu, bv, bw int32
	var bx, by, bz, y, z, A, aa, bA, bB, f, ab, bC, B, C, D, bD int32
	var ac, bE, bF, ad, p, bG, bH, bI, bJ, bK, bL, ae, bM, bN, d, af int32
	var bO, bP, bQ, bR, ag, bS, bT, bU, ah, bV, bW, j, bX, bY, bZ, b0 int32
	var b1, b2, b3, ai, b4, b5, b6, b7, b8, b9, k, ca, cb, cc, cd, ce int32
	var E int32
	var F int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, az, aH, aK, aM, aR, a1, a6, bc, b2, b4, b6, b8, cb, cd
	g = 0
	aj = m.G0
	b = aj - 1072
	m.G0 = b
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = Fn14237(m, l0, 133, g, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if G < 0 {
		goto p
	}
	c = l0
	J = G
	l = g
q:
	if l1 != 0 {
		goto r
	}
	K = 10243
s:
	ap = Fn15951(m, b+8, K, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		k = g
		goto e
	}
	L = b + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	as = ar | 1
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(as)
	at = Fn14963(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	N = Fn14237(m, c, 133, r, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N < 0 {
		goto h
	}
	O = 0
	h = Fn14935(m, b+32, 9076920, O, O, l5, l3, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	ax = Fn14929(m, h, 10246, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	az = Fn14963(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn14894(m, h, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto t
	}
u:
	s = N
i:
	aE = Fn14248(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto j
	}
	P = 0
	n = Fn14237(m, c, 133, P, P)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if n < 0 {
		goto j
	}
	if s < n {
		goto v
	}
j:
	aH = Fn14966(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	Fn14922(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		ai = U
		goto k
	}
h:
	t = 0
	a4 = Fn14237(m, c, 128, J, t)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 0 <= a4 {
		goto w
	}
x:
	b2 = Fn14966(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	k = t
e:
	Fn15949(m, b+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if l == 0 {
		E = k
		goto l
	}
	cb = Fn14253(m, l)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn14230(m, l)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	E = k
l:
	m.G0 = b + 1072
	return E
a:
	return 0
p:
	q = Fn14229(m, 23370688)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if q == 0 {
		E = g
		goto l
	}
	H = Fn14252(m, q, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	I = 0
	an = Fn14237(m, H, 133, I, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = H
	J = an
	l = q
	goto q
r:
	K = l1
	goto s
m:
	b6 = Fn14964(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn14966(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	k = t
	goto e
k:
	b4 = Fn14964(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = ai
	goto e
y:
	a1 = Fn14966(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
n:
	aR = Fn14964(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l5&1 != 0 {
		goto z
	}
	S = l5
A:
	aU = Fn15454(m, aT, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto B
	}
	goto c
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD != 0 {
		goto n
	}
	goto u
v:
	Q = Fn14951(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if Q < 0 {
		goto C
	}
	R = 8388607
D:
	if R&Q != 524556 {
		goto y
	}
	aK = Fn14964(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn14963(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn14894(m, h, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		s = n
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ == 0 {
		s = n
		goto i
	}
	goto n
C:
	R = 2147483647
	goto D
z:
	S = 133
	goto A
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15598(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8972794, 86, 8610376)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 9, 126, T, T)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
w:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = V
	a6 = Fn14963(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l5&1 != 0 {
		goto E
	}
	if l5&2 != 0 {
		goto F
	}
	W = 9040213
G:
	ba = Fn16127(m, b+1060, b+1056, b+1068, W, c, 10246, b+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto m
	}
H:
	bc = Fn14966(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+1060))
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = be
	o = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	bf = Fn27948(m, o, 9010890)
	a = m.M
	if bf == 0 {
		goto I
	}
	bl = Fn27948(m, o, 9010607)
	a = m.M
	if bl == 0 {
		goto J
	}
	y = 0
	z = Fn27955(m, o)
	a = m.M
	A = Fn27955(m, 9010890)
	a = m.M
	if z <= A+1 {
		f = y
		goto f
	}
	aa = o + z - A
	bA = Fn27948(m, aa, 9010890)
	a = m.M
	if bA != 0 {
		f = y
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aa-1))))
	if bB != 32 {
		f = y
		goto f
	}
	f = z + (A ^ -1)
f:
	if 0 < f {
		goto K
	}
	if l5&3 != 2 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	ae = 0
	bM = Fn17007(m, b+1064, bL, ae, ae, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = bM
b:
	if d != 0 {
		j = d
		goto g
	}
d:
	af = 0
	bO = Fn14952(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		j = af
		goto g
	}
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8972794, 208, 8412681)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 9, 524301, ag, ag)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	j = af
g:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn15841(m, bX, 8972794, 210)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1060))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	Fn15848(m, bZ, b0, 8972794, 211)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if j != 0 {
		ai = j
		goto k
	}
	goto x
E:
	a8 = Fn16128(m, b+1060, b+1056, b+1068, 9010550, c, 10246, b+8, 3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto H
	}
	goto m
F:
	W = 9011543
	goto G
L:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8972794, 160, 8412681)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 9, 104, ah, ah)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn16143(m, i)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	j = v
	goto g
I:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	u = Fn14101(m, b+1064, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	bi = Fn15415(m, u, l3, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14103(m, u)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = bi
	goto b
J:
	v = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	i = Fn16141(m, b+1064, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if i == 0 {
		d = v
		goto b
	}
	w = Fn15955(m, b+32, 1024, 0, b+8)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if w < 0 {
		goto L
	}
	bp = m.G0
	e = bp - 16
	m.G0 = e
	X = e + 12
	Y = e + 8
	if X != 0 {
		goto M
	}
N:
	if Y != 0 {
		goto O
	}
P:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = 0
	x = Fn16169(m, bs, 23327772, b+32, w, bt, Z, Z)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.G0 = e + 16
	Fn16143(m, i)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15844(m, b+32, w)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if x == 0 {
		d = v
		goto b
	}
	bx = Fn15415(m, x, l3, l4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14103(m, x)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d = bx
	goto b
M:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bq
	goto N
O:
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	goto P
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if f == -1 {
		goto Q
	}
	B = f
R:
	C = 56
S:
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bD&1 != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bE = Fn27955(m, ac)
	a = m.M
	if bE != B {
		goto o
	}
	bF = Fn15865(m, ac, ab, B)
	a = m.M
	if bF == 0 {
		p = D
		goto T
	}
o:
	ad = C - 4
	if ad != -4 {
		C = ad
		goto S
	}
	p = 0
T:
	if p == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if bG == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	bJ = Fn14095(m, bH, 0, b+1064, bI, l3, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = bJ
	goto b
Q:
	bC = Fn27955(m, ab)
	a = m.M
	B = bC
	goto R
}
func Fn16898(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ad, b, O, ae, af, ag, g, ah, j, ai, aj, A, P, ak, al int32
	var am, Q, B, an, ao, ap, h, aq, R, ar, i, as, C, o, at, p int32
	var v, au, av, aw, w, k, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, D, aK, aL, S, aM, aN, q, aO, aP, c, aQ, aR, r int32
	var aS, T, aT, U, s, x, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, y, a5, E, a6, F, z, a7, a8, a9, l, V, G, ba, bb int32
	var n, bc, bd, be, bf, bg, bh, bi, bj, bk, W, bl, bm, bn, bo, X int32
	var Y, bp, Z, e, bq, t, br, bs, bt, f, bu, bv, bw, H, bx, by int32
	var I, J, bz, aa, ab, bA, bB, K, bC, ac, bD, L, bE, bF, bG, N int32
	u = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if O != 0 {
		N = O
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(af == 1) == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ag != 0 {
		goto d
	}
	g = Fn15838(m, 20, 8985192, 94)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = g
	j = Fn16848(m, l0, 401, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ak == 258 {
		goto r
	}
	al = Fn14033(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Q == 0 {
		goto j
	}
	B = Q
s:
	an = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if an == 258 {
		goto t
	}
	ao = Fn14033(m, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ao
j:
	h = Fn16848(m, l0, 89, b+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if h == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	C = as
w:
	if C <= 0 {
		goto x
	}
	o = Fn16447(m, 10702)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
z:
	if o != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	if o == 0 {
		goto C
	}
	p = u
D:
	v = 0
	if h == v {
		w = v
		goto e
	}
	if p < 0 {
		w = v
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au <= p {
		w = v
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+p<<2)))
	w = aw
e:
	k = Fn16896(m, w, 0, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = Fn16077(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 746 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aD = Fn16455(m, aC, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 <= aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = Fn16457(m, aF, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8985192, 61, 8791578)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 34, 524303, D, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = k
	J = D
m:
	Fn16895(m, I)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ac = J
G:
	Fn16460(m, h, 10440)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L != 0 {
		goto H
	}
I:
	Fn16460(m, L, 10701)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	Fn16711(m, j)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
d:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	N = bG
i:
	m.G0 = b + 16
	return N
o:
	N = 0
	goto i
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn14960(m, 8985192, aa, 8791578)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 34, ab, K, K)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ac = K
	goto G
f:
	Fn16711(m, j)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14084(m, H)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
J:
	bv = Fn14033(m, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bv
	H = t
	goto f
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bu | 2048
	H = f
	goto f
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == -1 {
		goto j
	}
	f = u
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P != 0 {
		B = P
		goto s
	}
	f = 0
	goto b
r:
	f = 0
	goto b
t:
	f = 0
	goto b
u:
	if R != -1 {
		goto K
	}
	Fn16711(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
K:
	f = 0
	goto b
v:
	C = -1
	goto w
x:
	I = 0
	J = u
	goto m
y:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 10703
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 10700
	goto B
C:
	aa = 38
	ab = 524303
	goto n
L:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn16464(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = 0
	Fn16895(m, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn16460(m, h, 10440)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	c = Fn16848(m, l0, 747, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if c == 0 {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aS
O:
	if T == 0 {
		goto P
	}
	if c == 0 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aT
R:
	if U <= 0 {
		e = 1
		goto c
	}
	s = u
S:
	x = 0
	if c == x {
		d = x
		goto g
	}
	if s < 0 {
		d = x
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU <= s {
		d = x
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+s<<2)))
	d = aW
g:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = Fn16077(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 746 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = Fn16077(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 746 {
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a3
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = Fn16455(m, a5, y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = 0
	if F == z {
		l = z
		goto h
	}
	if E < 0 {
		l = z
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a7 <= E {
		l = z
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+E<<2)))
	l = a9
h:
	m.G0 = y + 16
	if l == 0 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bk | 1
	W = l
W:
	bl = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = Fn16457(m, bl, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
Y:
	X = 1
	Y = s + X
	if c == 0 {
		goto Z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bp
aa:
	if Y < Z {
		s = Y
		goto S
	}
	e = X
c:
	Fn16460(m, c, 10612)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e <= 0 {
		f = q
		goto b
	}
ab:
	t = Fn16848(m, l0, 748, b+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if t == 0 {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bt != 258 {
		goto J
	}
	f = t
	goto b
E:
	aa = 45
	ab = 524299
	goto n
l:
	S = p + 1
	if C != S {
		p = S
		goto D
	}
	goto L
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aL | 2048
	I = k
	J = -1
	goto m
F:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto l
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aR == -1 {
		goto ab
	}
	f = q
	goto b
N:
	T = -1
	goto O
P:
	e = -1
	goto c
Q:
	U = -1
	goto R
T:
	e = -1
	goto c
U:
	e = -1
	goto c
V:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V == 0 {
		goto Y
	}
	G = 0
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	n = Fn16896(m, G, ba, bb&16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if n == 0 {
		e = G
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bf | 6
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bh = Fn16457(m, bg, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		W = n
		goto W
	}
	Fn16895(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = G
	goto c
X:
	e = 0
	goto c
Z:
	Z = -1
	goto aa
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bs != -1 {
		f = q
		goto b
	}
	H = q
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 10700
	goto I
}
func Fn17161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, G, s, t, h, U, H, V, I, W, J, X, Q, R, g, o int32
	var p, q, r, K, Y, u, v, Z, w, c, aa, x, ab, y, ac, i int32
	var ad, ae, af, ag, ah, j, ai, aj, ak, al, am, k, an, ao, ap, aq int32
	var ar, l, as, z, A, at, B, d, au, C, av, D, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, S, aH, aI, aJ, aK, aL, E, aM, e int32
	var aN, f, aO, n, aP, b, aQ, L, F, aR, aS, aT, aU, aV, N, aW int32
	var aX, aY, aZ, a0, O, a1, a2, a3, a4, a5, P int32
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 16
	t = -16711936
	h = 8
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	Q = 1
	R = X >> (uint(Q) % 32)
	g = l2
	o = T ^ (int32(uint32((G^base.I32_rotr(G, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(G, h))
	p = W ^ (int32(uint32((J^base.I32_rotr(J, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(J, h))
	q = U ^ (int32(uint32((H^base.I32_rotr(H, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(H, h))
	r = V ^ (int32(uint32((I^base.I32_rotr(I, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(I, h))
	K = R - Q
	for {
		Y = *(*int32)(unsafe.Add(a, uint32(g+28)))
		u = 255
		v = 2
		Z = *(*int32)(unsafe.Add(a, uint32(p&u<<(uint(v)%32))+uint32(_consts[82])))
		w = 6
		c = 1020
		aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(w)%32))&c)+uint32(_consts[83])))
		x = 14
		ab = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(x)%32))&c)+uint32(_consts[84])))
		y = 22
		ac = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(y)%32))&c)+uint32(_consts[85])))
		i = Y ^ (Z ^ (aa ^ (ab ^ ac)))
		ad = *(*int32)(unsafe.Add(a, uint32(g+24)))
		ae = *(*int32)(unsafe.Add(a, uint32(o&u<<(uint(v)%32))+uint32(_consts[82])))
		af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(w)%32))&c)+uint32(_consts[83])))
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(x)%32))&c)+uint32(_consts[84])))
		ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(y)%32))&c)+uint32(_consts[85])))
		j = ad ^ (ae ^ (af ^ (ag ^ ah)))
		ai = *(*int32)(unsafe.Add(a, uint32(g+20)))
		aj = *(*int32)(unsafe.Add(a, uint32(q&u<<(uint(v)%32))+uint32(_consts[82])))
		ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(w)%32))&c)+uint32(_consts[83])))
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(x)%32))&c)+uint32(_consts[84])))
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(y)%32))&c)+uint32(_consts[85])))
		k = ai ^ (aj ^ (ak ^ (al ^ am)))
		an = *(*int32)(unsafe.Add(a, uint32(g+16)))
		ao = *(*int32)(unsafe.Add(a, uint32(r&u<<(uint(v)%32))+uint32(_consts[82])))
		ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(w)%32))&c)+uint32(_consts[83])))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(x)%32))&c)+uint32(_consts[84])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(y)%32))&c)+uint32(_consts[85])))
		l = an ^ (ao ^ (ap ^ (aq ^ ar)))
		if K != 0 {
			as = *(*int32)(unsafe.Add(a, uint32(g+44)))
			z = 255
			A = 2
			at = *(*int32)(unsafe.Add(a, uint32(l&z<<(uint(A)%32))+uint32(_consts[82])))
			B = 6
			d = 1020
			au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(B)%32))&d)+uint32(_consts[83])))
			C = 14
			av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(C)%32))&d)+uint32(_consts[84])))
			D = 22
			aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(D)%32))&d)+uint32(_consts[85])))
			ax = *(*int32)(unsafe.Add(a, uint32(g+40)))
			ay = *(*int32)(unsafe.Add(a, uint32(i&z<<(uint(A)%32))+uint32(_consts[82])))
			az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(B)%32))&d)+uint32(_consts[83])))
			aA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(C)%32))&d)+uint32(_consts[84])))
			aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(D)%32))&d)+uint32(_consts[85])))
			aC = *(*int32)(unsafe.Add(a, uint32(g+36)))
			aD = *(*int32)(unsafe.Add(a, uint32(j&z<<(uint(A)%32))+uint32(_consts[82])))
			aE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(B)%32))&d)+uint32(_consts[83])))
			aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(C)%32))&d)+uint32(_consts[84])))
			aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(D)%32))&d)+uint32(_consts[85])))
			S = g + 32
			aH = *(*int32)(unsafe.Add(a, uint32(S)))
			aI = *(*int32)(unsafe.Add(a, uint32(k&z<<(uint(A)%32))+uint32(_consts[82])))
			aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(B)%32))&d)+uint32(_consts[83])))
			aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(C)%32))&d)+uint32(_consts[84])))
			aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(D)%32))&d)+uint32(_consts[85])))
			g = S
			o = as ^ (at ^ (au ^ (av ^ aw)))
			p = aH ^ (aI ^ (aJ ^ (aK ^ aL)))
			q = ax ^ (ay ^ (az ^ (aA ^ aB)))
			r = aC ^ (aD ^ (aE ^ (aF ^ aG)))
			K = K - 1
			continue
		}
		break
		break
	}
	E = l2 + R<<5
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	e = 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k&e)+uint32(_consts[86]))))
	f = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(f)%32))&e)+uint32(_consts[86]))))
	n = 24
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(n)%32)))+uint32(_consts[86]))))
	b = 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(b)%32))&e)+uint32(_consts[86]))))
	L = aM ^ (aN | (aO<<(uint(f)%32) | aP<<(uint(n)%32) | aQ<<(uint(b)%32)))
	F = -16711936
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((L^base.I32_rotr(L, f))&F)>>(uint(b)%32)) ^ base.I32_rotr(L, b)
	aR = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j&e)+uint32(_consts[86]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(f)%32))&e)+uint32(_consts[86]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(n)%32)))+uint32(_consts[86]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(b)%32))&e)+uint32(_consts[86]))))
	N = aR ^ (aS | (aT<<(uint(f)%32) | aU<<(uint(n)%32) | aV<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((N^base.I32_rotr(N, f))&F)>>(uint(b)%32)) ^ base.I32_rotr(N, b)
	aW = *(*int32)(unsafe.Add(a, uint32(E+b)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i&e)+uint32(_consts[86]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(f)%32))&e)+uint32(_consts[86]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(n)%32)))+uint32(_consts[86]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(b)%32))&e)+uint32(_consts[86]))))
	O = aW ^ (aX | (aY<<(uint(f)%32) | aZ<<(uint(n)%32) | a0<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((O^base.I32_rotr(O, f))&F)>>(uint(b)%32)) ^ base.I32_rotr(O, b)
	a1 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l&e)+uint32(_consts[86]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(f)%32))&e)+uint32(_consts[86]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(n)%32)))+uint32(_consts[86]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(b)%32))&e)+uint32(_consts[86]))))
	P = a1 ^ (a2 | (a3<<(uint(f)%32) | a4<<(uint(n)%32) | a5<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((P^base.I32_rotr(P, f))&F)>>(uint(b)%32)) ^ base.I32_rotr(P, b)
	return
}
func Fn17209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, P, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, L, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, Q, d, aU, p, R, S, aV, T, U, n, V int32
	var W, aW, aX, X, Y, Z, aa, ab, ac, ad, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var f, q, r, s, t, u, v, w, g, h, x, y, z, A, B, C int64
	var D, i, be, bf, N, O, bg, ae, e, bh, l, bi, o, bj, af, bk int64
	var bl, ag, bm, ah, bn, ai, bo, aj, bp, ak, bq, al, br, am, bs, bt int64
	var bu, bv, bw, bx, by, bz, j, E, F, G, H, I, J, K, k int64
	an = m.G0
	b = an - 32
	m.G0 = b
	P = l1 & 7
	if P != 0 {
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
		*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ar)
		as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
		*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(az)
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aA)
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aB)
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aC)
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		q = 56
		r = 65280
		s = 40
		t = 16711680
		u = 24
		v = 4278190080
		w = 8
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f<<(uint(q)%64) | f&r<<(uint(s)%64) | (f&t<<(uint(u)%64) | f&v<<(uint(w)%64)) | (int64(uint64(f)>>(uint(w)%64))&v | int64(uint64(f)>>(uint(u)%64))&t | (int64(uint64(f)>>(uint(s)%64))&r | int64(uint64(f)>>(uint(q)%64))))
		g = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g<<(uint(q)%64) | g&r<<(uint(s)%64) | (g&t<<(uint(u)%64) | g&v<<(uint(w)%64)) | (int64(uint64(g)>>(uint(w)%64))&v | int64(uint64(g)>>(uint(u)%64))&t | (int64(uint64(g)>>(uint(s)%64))&r | int64(uint64(g)>>(uint(q)%64))))
	}
	if l3 != 0 {
		L = 0
		for {
			c = l2 + L
			if l2&7 != 0 {
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aF)
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aG)
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
				*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aH)
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aI)
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aJ)
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aK)
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aL)
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
				*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aM)
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
				*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aN)
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
				*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aO)
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
				*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aP)
				aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aQ)
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aR)
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aS)
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aT)
			} else {
				h = *(*int64)(unsafe.Add(a, uint32(c)))
				x = 56
				y = 65280
				z = 40
				A = 16711680
				B = 24
				C = 4278190080
				D = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = h<<(uint(x)%64) | h&y<<(uint(z)%64) | (h&A<<(uint(B)%64) | h&C<<(uint(D)%64)) | (int64(uint64(h)>>(uint(D)%64))&C | int64(uint64(h)>>(uint(B)%64))&A | (int64(uint64(h)>>(uint(z)%64))&y | int64(uint64(h)>>(uint(x)%64))))
				i = *(*int64)(unsafe.Add(a, uint32(c+8)))
				*(*int64)(unsafe.Add(a, uint32(b))) = i<<(uint(x)%64) | i&y<<(uint(z)%64) | (i&A<<(uint(B)%64) | i&C<<(uint(D)%64)) | (int64(uint64(i)>>(uint(D)%64))&C | int64(uint64(i)>>(uint(B)%64))&A | (int64(uint64(i)>>(uint(z)%64))&y | int64(uint64(i)>>(uint(x)%64))))
			}
			Q = 16
			d = b + Q
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
			p = b
			R = Q
			S = aU
			for {
				aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
				T = aV ^ S&255
				U = l0 + T&15<<4
				be = *(*int64)(unsafe.Add(a, uint32(U)+8))
				bf = *(*int64)(unsafe.Add(a, uint32(U)))
				n = 14
				N = bf
				V = T
				O = be
				for {
					W = l0 + V&-16
					bg = *(*int64)(unsafe.Add(a, uint32(W)+8))
					ae = 4
					e = bg ^ (N<<60 | int64(uint64(O)>>(uint(ae)%64)))
					bh = *(*int64)(unsafe.Add(a, uint32(W)))
					l = bh ^ int64(uint64(N)>>(uint(ae)%64))
					bi = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&15<<2)+uint32(_consts[87]))))
					o = l ^ bi<<32
					if base.B2i32(n == -1) == 0 {
						aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+n))))
						aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
						X = aW ^ aX
						Y = 15
						Z = l0 + X&Y<<4
						bj = *(*int64)(unsafe.Add(a, uint32(Z)+8))
						af = 4
						bk = *(*int64)(unsafe.Add(a, uint32(Z)))
						bl = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&Y<<2)+uint32(_consts[87]))))
						n = n - 1
						N = bk ^ int64(uint64(o)>>(uint(af)%64)) ^ bl<<32
						V = X
						O = bj ^ (l<<60 | int64(uint64(e)>>(uint(af)%64)))
						continue
					}
					break
					break
				}
				*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(l)
				aa = base.I32_wrap_i64(e)
				*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aa)
				ag = 8
				bm = int64(uint64(e) >> (uint(ag) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(bm)
				ah = 16
				bn = int64(uint64(e) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bn)
				ai = 24
				bo = int64(uint64(e) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bo)
				aj = 32
				bp = int64(uint64(e) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bp)
				ak = 40
				bq = int64(uint64(e) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bq)
				al = 48
				br = int64(uint64(e) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(br)
				am = 56
				bs = int64(uint64(e) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bs)
				bt = int64(uint64(l) >> (uint(ag) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bt)
				bu = int64(uint64(l) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bu)
				bv = int64(uint64(l) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bv)
				bw = int64(uint64(o) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bw)
				bx = int64(uint64(o) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bx)
				by = int64(uint64(o) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(by)
				bz = int64(uint64(o) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
				ab = 16
				ac = R - ab
				if ac != 0 {
					p = p + ab
					R = ac
					S = aa
					continue
				}
				break
				break
			}
			ad = L + 16
			if uint32(ad) < uint32(l3) {
				L = ad
				continue
			}
			break
			break
		}
	} else {
	}
	if P != 0 {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aY)
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aZ)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(a1)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a2)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(a3)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(a4)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(a5)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(a6)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a7)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(a8)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(a9)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(ba)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(bb)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(bd)
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		E = 56
		F = 65280
		G = 40
		H = 16711680
		I = 24
		J = 4278190080
		K = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = j<<(uint(E)%64) | j&F<<(uint(G)%64) | (j&H<<(uint(I)%64) | j&J<<(uint(K)%64)) | (int64(uint64(j)>>(uint(K)%64))&J | int64(uint64(j)>>(uint(I)%64))&H | (int64(uint64(j)>>(uint(G)%64))&F | int64(uint64(j)>>(uint(E)%64))))
		k = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k<<(uint(E)%64) | k&F<<(uint(G)%64) | (k&H<<(uint(I)%64) | k&J<<(uint(K)%64)) | (int64(uint64(k)>>(uint(K)%64))&J | int64(uint64(k)>>(uint(I)%64))&H | (int64(uint64(k)>>(uint(G)%64))&F | int64(uint64(k)>>(uint(E)%64))))
	}
	m.G0 = b + 32
	return
}
func Fn17407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, ad, q, R, S, T, g, k, c, r, s, t, l, n, o, p int32
	var u, v, ae, af, ag, ah, U, ai, V, aj, ak, W, X, al, D, am int32
	var B, an, ao, ap, w, d, e, f, x, y, z, A, h, i, Y, Z int32
	var aq, ar, as, at, E, au, av, aw, ax, F, ay, az, aA, aB, aC, G int32
	var aD, aE, aF, aG, H, aH, aI, aJ, aK, I, aL, C, aM, aN, J, aO int32
	var aa, aP, aQ, aR, K, aS, aT, ab, aU, aV, aW, L, aX, aY, aZ, a0 int32
	var N, a1, a2, a3, O, a4, ac, a5, a6, a7, P, a8, a9, ba, bb, bc int32
	var bd, be, bf, Q, bg, b int32
	j = 0
	ad = m.G0
	q = ad - 16
	m.G0 = q
	R = 1
	if l1 == j {
		b = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 0 {
		b = R
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = l1
	k = 0
	c = S
	r = j
	s = j
	t = j
	l = j
	n = j
	o = j
	p = j
	u = j
	v = j
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ae - 105 {
	case 0:
		goto i
	default:
		w = k
		d = r
		e = s
		f = t
		x = l
		y = n
		z = o
		A = p
		h = u
		i = v
	case 2:
		goto j
	case 11:
		goto k
	}
c:
	Y = g + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		g = Y
		k = w
		c = Z
		r = d
		s = e
		t = f
		l = x
		n = y
		o = z
		p = A
		u = h
		v = i
		goto h
	}
	if i == 0 {
		goto f
	}
	aq = Fn15912(m, i, q+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if av == 32 {
		goto f
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8988076, 178, 8529967)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 105, F, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = F
b:
	m.G0 = q + 16
	return b
d:
	w = k
	d = r
	e = s
	f = t
	x = l
	y = n
	z = o
	A = p
	h = u
	i = v
	goto c
e:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8967292, B, 8612414)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	Fn14961(m, 57, 252, 8908320, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = 0
	goto b
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ah - 97 {
	case 0:
		goto m
	default:
		w = k
		d = r
		e = s
		f = t
		x = l
		y = n
		z = o
		A = p
		h = u
		i = v
		goto c
	case 11:
		goto n
	}
j:
	ag = Fn27948(m, 8685434, c+1)
	a = m.M
	if ag != 0 {
		goto d
	}
	if o == 0 {
		w = k
		d = r
		e = s
		f = t
		x = l
		y = n
		z = g
		A = p
		h = u
		i = g
		goto c
	}
	B = 167
	goto e
i:
	af = Fn27948(m, 8685448, c+1)
	a = m.M
	if af != 0 {
		goto d
	}
	if k == 0 {
		w = g
		d = r
		e = s
		f = t
		x = l
		y = n
		z = o
		A = p
		h = g
		i = v
		goto c
	}
	B = 156
	goto e
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aj != 115 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch ak - 97 {
	case 0:
		goto o
	default:
		w = k
		d = r
		e = s
		f = t
		x = l
		y = n
		z = o
		A = p
		h = u
		i = v
		goto c
	case 8:
		goto p
	}
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if U != 103 {
		goto q
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	V = ai
r:
	if V != 0 {
		goto d
	}
	if n == 0 {
		w = k
		d = g
		e = s
		f = t
		x = l
		y = g
		z = o
		A = p
		h = u
		i = v
		goto c
	}
	B = 182
	goto e
q:
	V = 103 - U
	goto r
p:
	am = Fn27948(m, 8894799, c+4)
	a = m.M
	if am != 0 {
		goto d
	}
	if l == 0 {
		w = k
		d = r
		e = s
		f = g
		x = g
		y = n
		z = o
		A = p
		h = u
		i = v
		goto c
	}
	B = 212
	goto e
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W != 97 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if X != 100 {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	D = al
g:
	if D != 0 {
		goto d
	}
	if p == 0 {
		w = k
		d = r
		e = g
		f = t
		x = l
		y = n
		z = o
		A = g
		h = u
		i = v
		goto c
	}
	B = 201
	goto e
s:
	D = 97 - W
	goto g
t:
	D = 100 - X
	goto g
a:
	return 0
f:
	if h != 0 {
		goto u
	}
v:
	if d != 0 {
		goto w
	}
x:
	if e != 0 {
		goto y
	}
z:
	ac = 1
	if f == 0 {
		b = ac
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 != 5 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(T)+24))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, l0, a9, ba)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		b = ac
		goto b
	}
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8988076, 235, 8529967)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 109, Q, Q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b = Q
	goto b
l:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8988076, 174, 8529967)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 103, E, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = E
	goto b
u:
	az = Fn15912(m, h, q+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aE != 12 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 0
	goto v
B:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8988076, 185, 8529967)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 57, 103, G, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b = G
	goto b
C:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8988076, 189, 8529967)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 109, H, H)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = H
	goto b
w:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != 5 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(C-17) <= 4294967279 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa != 0 {
		goto F
	}
	ab = C
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+684)) = ab
	goto x
D:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8988076, 197, 8529967)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 57, 103, I, I)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b = I
	goto b
E:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8988076, 201, 8529967)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, 118, J, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b = J
	goto b
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aP&2 != 0 {
		goto H
	}
	if C != 0 {
		goto I
	}
J:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = aT
	goto G
H:
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8988076, 206, 8529967)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 120, K, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = K
	goto b
I:
	base.MemoryCopy(m, l0+628, aa, C)
	goto J
y:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aU != 5 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	N = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+692)) = N
	goto z
K:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8988076, 216, 8529967)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 57, 103, L, L)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b = L
	goto b
L:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8988076, 221, 8529967)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 57, 115, O, O)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b = O
	goto b
A:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8988076, 229, 8529967)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 57, 103, P, P)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b = P
	goto b
}
func Fn17553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, ag, o, N, O, g, j, c, p, q, r, k, l, n, s, ah int32
	var ai, aj, P, ak, Q, al, am, R, S, an, A, ao, z, ap, aq, ar int32
	var t, d, e, f, u, v, w, h, T, U, as, at, au, B, av, x int32
	var V, aw, ax, C, ay, W, X, az, aA, D, aB, aC, aD, Y, aE, aF int32
	var aG, aH, E, aI, Z, aJ, aK, F, aL, aa, aM, aN, aO, aP, aQ, aR int32
	var G, aS, ab, aT, aU, aV, ac, ad, H, y, aW, I, ae, aX, af, aY int32
	var aZ, a0, J, a1, a2, a3, a4, a5, a6, K, a7, a8, a9, L, ba, b int32
	var bb, bc int64
	i = 0
	ag = m.G0
	o = ag - 16
	m.G0 = o
	if l0 == i {
		b = i
		goto b
	}
	N = 1
	if l1 == 0 {
		b = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		b = N
		goto b
	}
	g = l1
	j = 0
	c = O
	p = i
	q = i
	r = i
	k = i
	l = i
	n = i
	s = i
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ah - 105 {
	case 0:
		goto k
	default:
		t = j
		d = p
		e = q
		f = r
		u = k
		v = l
		w = n
		h = s
	case 11:
		goto l
	}
c:
	T = g + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		g = T
		j = t
		c = U
		p = d
		q = e
		r = f
		k = u
		l = v
		n = w
		s = h
		goto j
	}
	if d != 0 {
		goto m
	}
n:
	if h == 0 {
		goto g
	}
	aE = Fn15912(m, h, o+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(Z-14) <= 4294967288 {
		goto p
	}
	aa = 15 - Z
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == aM {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aO = aN & 251
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aO)
g:
	if e != 0 {
		goto q
	}
r:
	af = 1
	if f == 0 {
		b = af
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY != 5 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a2 == 4 {
		goto t
	}
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8980499, 141, 8529501)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 109, K, K)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b = K
b:
	m.G0 = o + 16
	return b
d:
	t = j
	d = p
	e = q
	f = r
	u = k
	v = l
	w = n
	h = s
	goto c
e:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8965511, z, 8611340)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	Fn14961(m, 57, 252, 8908320, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = 0
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aj - 97 {
	case 0:
		goto u
	default:
		t = j
		d = p
		e = q
		f = r
		u = k
		v = l
		w = n
		h = s
		goto c
	case 11:
		goto v
	}
k:
	ai = Fn27948(m, 8685448, c+1)
	a = m.M
	if ai != 0 {
		goto d
	}
	if j == 0 {
		t = g
		d = p
		e = q
		f = r
		u = k
		v = l
		w = n
		h = g
		goto c
	}
	z = 48
	goto e
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if al != 115 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch am - 97 {
	case 0:
		goto w
	default:
		t = j
		d = p
		e = q
		f = r
		u = k
		v = l
		w = n
		h = s
		goto c
	case 8:
		goto x
	}
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if P != 103 {
		goto y
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Q = ak
z:
	if Q != 0 {
		goto d
	}
	if l == 0 {
		t = j
		d = g
		e = q
		f = r
		u = k
		v = g
		w = n
		h = s
		goto c
	}
	z = 63
	goto e
y:
	Q = 103 - P
	goto z
x:
	ao = Fn27948(m, 8894799, c+4)
	a = m.M
	if ao != 0 {
		goto d
	}
	if k == 0 {
		t = j
		d = p
		e = q
		f = g
		u = g
		v = l
		w = n
		h = s
		goto c
	}
	z = 93
	goto e
w:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R != 97 {
		goto A
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if S != 100 {
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	A = an
h:
	if A != 0 {
		goto d
	}
	if n == 0 {
		t = j
		d = p
		e = g
		f = r
		u = k
		v = l
		w = g
		h = s
		goto c
	}
	z = 82
	goto e
A:
	A = 97 - R
	goto h
B:
	A = 100 - S
	goto h
a:
	return 0
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as != 5 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = 0
	if base.B2i32(4294967283 <= uint32(x-17))&base.B2i32(x&1 == V) == V {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto E
	}
	Y = x
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	goto n
C:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8980499, 87, 8529501)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 57, 103, B, B)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = B
	goto b
D:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8980499, 91, 8529501)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 118, C, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = C
	goto b
E:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X&1 != 0 {
		goto G
	}
	if x != 0 {
		goto H
	}
I:
	aC = X | 8
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aD
	goto F
G:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8980499, 97, 8529501)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 120, D, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = D
	goto b
H:
	base.MemoryCopy(m, l0+40, W, x)
	goto I
o:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8980499, 108, 8529501)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 103, E, E)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = E
	goto b
p:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8980499, 113, 8529501)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 109, F, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b = F
	goto b
i:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8980499, 129, 8529501)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 57, 115, L, L)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b = L
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto i
q:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP != 5 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT != 13 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(ab)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+45)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 13
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	ac = 8
	ad = aU | aV<<(uint(ac)%32)
	if uint32(ad) < uint32(ac) {
		goto f
	}
	H = ad - 8
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aW&1 == 0 {
		goto K
	}
	I = H
L:
	ae = 8
	aX = I<<(uint(ae)%32) | int32(uint32(I&65280)>>(uint(ae)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+51)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	goto r
J:
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8980499, 124, 8529501)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 57, 103, G, G)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = G
	goto b
K:
	if uint32(H) < uint32(y) {
		goto f
	}
	I = H - y
	goto L
s:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8980499, 137, 8529501)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, 103, J, J)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b = J
	goto b
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4
	b = af
	goto b
}
func Fn18068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, Z, b, aa, r, ab, ac, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, c, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, g, aE, aF, e, aG, aH, h, s, D, aI, E, t int32
	var aJ, F, n, u, aK, v, aL, G, H, aM, I, o, w, aN, x, aO int32
	var J, K, aP, L, aQ, aR, N, aS, O, aT, aU, P, Q, p, y, aV int32
	var z, aW, R, S, aX, T, aY, aZ, a0, U, a1, V, a2, a3, d, i int32
	var j, W, a4, X, a5, k, a6, a7, a8, q, a9, A, ba, bb, bc, l int32
	var bd, be, bf, bg, bh, bi, B int32
	var bj, bk, bl, bm, bn, bo, Y, bp, bq int64
	_ = ae
	f = 0
	Z = m.G0
	b = Z - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn17066(m, aa, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	ac = Fn16135(m, r, b+156, b+152, b+148, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn14230(m, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ac <= 0 {
		B = 1
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ag = Fn27955(m, C)
	a = m.M
	if uint32(ag) < 11 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	ah = Fn16130(m, C, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto l
	}
m:
	l = 0
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15841(m, bd, 8978249, 262)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn15841(m, bf, 8978249, 263)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn15841(m, bh, 8978249, 264)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = l
e:
	m.G0 = b + 160
	return B
a:
	return 0
k:
	B = 1
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	am = Fn27948(m, c, 9010607)
	a = m.M
	if am == 0 {
		goto n
	}
	an = Fn27948(m, c, 9010890)
	a = m.M
	if an == 0 {
		goto o
	}
	ao = Fn27948(m, c, 9011543)
	a = m.M
	if ao != 0 {
		goto p
	}
	P = 23656848
	Q = 8638432
q:
	if l2&2 != 0 {
		goto g
	}
	p = l0 + 4
	y = 8638432
r:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	z = Fn15801(m, aV)
	a = m.M
	aW = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = Fn15801(m, aW)
	a = m.M
	if z != R {
		T = R
		goto s
	}
	S = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aX != 0 {
		p = p + S
		y = y + S
		goto r
	}
	T = z
s:
	if z-T == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	d = b + 32
	i = Q
h:
	j = b + 12
	W = 0
	if i == W {
		X = W
		goto t
	}
	a4 = Fn27955(m, i)
	a = m.M
	X = a4
t:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8802118
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5
	bj = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	k = b + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8998211
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	bl = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bm
	q = b + 12
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = 8814154
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a9
	bn = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bo
	A = b + 12
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(A))) = Y
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ba
	bp = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = bq
	bb = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+32, l4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = bb
	goto c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ak = Fn16131(m, b+32, aj, b+144, 11785, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	goto m
i:
	if l2&1 != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	F = l0 + 4
	n = F
	u = 8636901
u:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	v = Fn15801(m, aK)
	a = m.M
	aL = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	G = Fn15801(m, aL)
	a = m.M
	if v != G {
		I = G
		goto v
	}
	H = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aM != 0 {
		n = n + H
		u = u + H
		goto u
	}
	I = v
v:
	if v-I == 0 {
		goto j
	}
	o = F
	w = 8637626
w:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	x = Fn15801(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	J = Fn15801(m, aO)
	a = m.M
	if x != J {
		L = J
		goto x
	}
	K = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP != 0 {
		o = o + K
		w = w + K
		goto w
	}
	L = x
x:
	if x-L != 0 {
		P = t
		Q = aJ
		goto q
	}
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = aS
z:
	aT = Fn18042(m, aQ, aR, l3, l4, l5, l6, O, l0+36)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = aT
	goto c
n:
	t = 23656816
	goto i
o:
	t = 23656832
	goto i
b:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = 0
	if s == D {
		E = D
		goto A
	}
	aI = Fn27955(m, s)
	a = m.M
	E = aI
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8808780
	d = b + 52
	i = aH
	goto h
d:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = b + 32
	i = aF
	goto h
p:
	ap = Fn27948(m, c, 9040166)
	a = m.M
	if ap == 0 {
		goto B
	}
	aq = Fn27948(m, c, 9040160)
	a = m.M
	if aq == 0 {
		goto C
	}
	ar = Fn27948(m, c, 9010660)
	a = m.M
	if ar == 0 {
		goto D
	}
	as = Fn27948(m, c, 9011324)
	a = m.M
	if as == 0 {
		goto E
	}
	at = Fn27948(m, c, 9040194)
	a = m.M
	if at == 0 {
		goto F
	}
	au = Fn27948(m, c, 9010629)
	a = m.M
	if au == 0 {
		goto G
	}
	av = Fn27948(m, c, 9040180)
	a = m.M
	if av == 0 {
		goto H
	}
	aw = Fn27948(m, c, 9010863)
	a = m.M
	if aw == 0 {
		goto I
	}
	ax = Fn27948(m, c, 9040209)
	a = m.M
	if ax == 0 {
		goto J
	}
	ay = Fn27948(m, c, 9010644)
	a = m.M
	if ay == 0 {
		goto K
	}
	az = Fn27948(m, c, 9011309)
	a = m.M
	if az == 0 {
		goto L
	}
	aA = Fn27948(m, c, 9105203)
	a = m.M
	if aA == 0 {
		goto M
	}
	aB = Fn27948(m, c, 9105178)
	a = m.M
	if aB == 0 {
		goto N
	}
	aC = Fn27948(m, c, 9105198)
	a = m.M
	if aC == 0 {
		goto O
	}
	aD = Fn27948(m, c, 9079284)
	a = m.M
	if aD != 0 {
		l = 1
		goto c
	}
	g = 23657088
	goto d
B:
	e = 23656864
	goto b
C:
	e = 23656880
	goto b
D:
	e = 23656896
	goto b
E:
	e = 23656912
	goto b
F:
	e = 23656928
	goto b
G:
	e = 23656944
	goto b
H:
	e = 23656960
	goto b
I:
	e = 23656976
	goto b
J:
	e = 23656992
	goto b
K:
	e = 23657008
	goto b
L:
	e = 23657024
	goto b
M:
	g = 23657040
	goto d
N:
	g = 23657056
	goto d
O:
	g = 23657072
	goto d
y:
	O = 0
	goto z
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = a1
Q:
	a2 = Fn18080(m, aZ, a0, l3, l4, V, l0+36)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	l = a2
	goto c
P:
	V = 0
	goto Q
}
func Fn18938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ai, b, o, aj, L, e, j, c, k, l, p, q, r, ak, al int32
	var N, O, am, B, P, an, Q, ao, C, ap, aq, ar, s, t, u, f int32
	var g, h, R, S, x, as, at, au, av, aw, T, ax, ay, az, U, aA int32
	var aB, aC, V, aD, aE, aF, aG, D, aH, aI, aJ, W, aK, aL, X, i int32
	var E, v, F, aM, aN, Y, aO, aP, aQ, G, H, I, Z, aa, ab, J int32
	var ac, K, aR, aS, aT, aU, ad, aV, y, aW, ae, z, aX, aY, A, aZ int32
	var a0, a1, a2, a3, af, a4, ag, a5, a6, a7, a8, a9, ba, bb, ah, bc int32
	var bd, be, bf, bg, bh, bi, bj, n, bk, bl, bm, bn, w int32
	var bo, bp, bq, br, bs, bt, bu, bv int64
	d = 0
	ai = m.G0
	b = ai - 48
	m.G0 = b
	if l1&3 == d {
		w = d
		goto c
	}
	if l0 == 0 {
		w = d
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aj != 0 {
		goto b
	}
	if l2 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L == 0 {
		goto m
	}
	e = l2
	j = d
	c = L
	k = d
	l = d
	p = d
	q = d
	r = d
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ak - 112 {
	case 0:
		goto r
	default:
		s = j
		t = k
		u = l
		f = p
		g = q
		h = r
	case 3:
		goto s
	}
d:
	R = e + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		e = R
		j = s
		c = S
		k = t
		l = u
		p = f
		q = g
		r = h
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto f
	}
	if l1&1 == 0 {
		goto f
	}
	as = Fn15943(m, h, b+36, b+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if au&-65 == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8975846, 418, 8994352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 57, 154, T, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	w = 0
c:
	m.G0 = b + 48
	return w
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		goto h
	}
	if i != 0 {
		goto h
	}
	if v != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8975846, 444, 8994352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 57, 128, Y, Y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
n:
	i = 0
	E = X
	goto g
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aL
	goto n
i:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8964446, C, 8614790)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn14961(m, 57, 252, 8908320, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
t:
	if l == 0 {
		s = j
		t = k
		u = e
		f = p
		g = q
		h = e
		goto d
	}
	C = 73
	goto i
j:
	s = j
	t = k
	u = l
	f = p
	g = q
	h = r
	goto d
s:
	ao = Fn27948(m, 8933189, c+1)
	a = m.M
	if ao == 0 {
		goto t
	}
	goto j
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch al - 114 {
	case 0:
		goto u
	default:
		s = j
		t = k
		u = l
		f = p
		g = q
		h = r
		goto d
	case 3:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if P != 98 {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Q = an
w:
	if Q != 0 {
		goto j
	}
	if k == 0 {
		s = j
		t = e
		u = l
		f = p
		g = e
		h = r
		goto d
	}
	C = 61
	goto i
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if N != 105 {
		goto x
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if O != 118 {
		goto y
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = am
o:
	if B != 0 {
		goto j
	}
	if j == 0 {
		s = e
		t = k
		u = l
		f = e
		g = q
		h = r
		goto d
	}
	C = 50
	goto i
x:
	B = 105 - N
	goto o
y:
	B = 118 - O
	goto o
v:
	Q = 98 - P
	goto w
a:
	return 0
f:
	if f == 0 {
		goto e
	}
	if l1&1 == 0 {
		goto e
	}
	ay = Fn15943(m, f, b+40, b+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if U == aA {
		goto e
	}
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8975846, 427, 8994352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 57, 105, V, V)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
e:
	if g == 0 {
		goto z
	}
	aF = Fn15943(m, g, b+44, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		X = x
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if D == aH {
		i = D
		E = x
		goto g
	}
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8975846, 437, 8994352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 57, 105, W, W)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = aE
	E = x
	goto g
h:
	if i == 0 {
		goto k
	}
	if v == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = 0
	if i == G {
		K = G
		goto p
	}
	H = aP
	I = aQ + (v - i) + -64
	Z = i
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aa == ab {
		goto B
	}
	K = aa - ab
p:
	if K == 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8975846, 453, 8994352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	Fn14961(m, 57, 158, 8787921, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
k:
	if F != 0 {
		goto C
	}
	if v == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = bb
E:
	bc = Fn17919(m, ah, v, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = bc
l:
	if n <= 0 {
		w = n
		goto c
	}
	if l1&1 == 0 {
		w = n
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bl = Fn18928(m, l0, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		w = n
		goto c
	}
	Fn17908(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
B:
	J = 1
	ac = Z - J
	if ac != 0 {
		H = H + J
		I = I + J
		Z = ac
		goto A
	}
	K = G
	goto p
F:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bi = Fn18936(m, bh, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = bi
	goto l
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = Fn17916(m, be, i, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = bf
	goto l
C:
	if v != 0 {
		goto G
	}
	ag = F
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a6 = Fn17915(m, a5, ag, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto b
	}
	a8 = Fn17920(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ba != 0 {
		goto F
	}
	n = 1
	goto l
G:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aV&4 == 0 {
		ah = ad
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aW = m.G0
	ae = 16
	z = aW - ae
	m.G0 = z
	bo = *(*int64)(unsafe.Add(a, uint32(y)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	A = ad + aY - 32
	bp = *(*int64)(unsafe.Add(a, uint32(A)))
	bq = *(*int64)(unsafe.Add(a, uint32(y+40)))
	br = *(*int64)(unsafe.Add(a, uint32(A+8)))
	bs = *(*int64)(unsafe.Add(a, uint32(y+48)))
	bt = *(*int64)(unsafe.Add(a, uint32(A+ae)))
	bu = *(*int64)(unsafe.Add(a, uint32(y+56)))
	bv = *(*int64)(unsafe.Add(a, uint32(A+24)))
	if bo^bp|(bq^br)|(bs^bt|(bu^bv)) == 0 {
		goto I
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8975846, 361, 8932818)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	Fn14961(m, 57, 158, 8933010, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = 0
J:
	m.G0 = z + 16
	if af == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = a4
	goto H
I:
	af = 1
	goto J
}
func Fn20117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, g, d, J, K, L, N, O, q, r, P, s, Q, f, R, h int32
	var S, T, t, U, V, W, X, j, Y, i, Z, aa, ab, ac, ad, ae int32
	var af, k, ag, b, ah, u, l, v, ai, aj, c, ak, al, am, an, n int32
	var ao, ap, o, aq, ar, w, as, x, at, au, e, av, aw, ax, ay, az int32
	var aA, y, aB, aC, z, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, A, aW, aX, aY, aZ, a0, a1, B int32
	var a2, a3, C, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, D, E int32
	var bk, F, G, H, p, bl, bm, bn, bo int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T, W, ae, ax, az, aB, aH, aN, aP, aY, a0, a2, a8, be, bg
	I = m.G0
	g = I - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if J != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	bk = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bk != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == N {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if O == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)+24))
	s = m.T0[P].(func(*base.Module, int32, int32) int32)(m, q, g+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 0 {
		D = s
		goto f
	}
e:
	f = d + 8
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	if R < f {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	if h == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[89])) = S
	T = 25702476
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = t - 1
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[92])) = base.B2i32(t <= U)
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(V) < uint32(f) {
		goto m
	}
n:
	W = 25702020
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	j = X + 1
	*(*int32)(unsafe.Add(a, _consts[94])) = j
	Y = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(j) <= uint32(Y) {
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = j
	b = h
c:
	*(*int64)(unsafe.Add(a, uint32(b+d))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ah + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if u != 0 {
		goto o
	}
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20118(m, ai, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ak != 0 {
		goto q
	}
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if e == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(e) < uint32(av) {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(aw) <= uint32(e) {
		goto i
	}
	ax = 25702472
	ay = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, _consts[89])) = e
	az = 25702020
	aA = *(*int32)(unsafe.Add(a, _consts[94]))
	y = 1
	*(*int32)(unsafe.Add(a, _consts[94])) = aA - y
	aB = 25702476
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	z = aC + y
	*(*int32)(unsafe.Add(a, _consts[90])) = z
	aD = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[92])) = base.B2i32(z < aD)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b
	p = base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = p
	aT = *(*int32)(unsafe.Add(a, _consts[98]))
	aU = base.I32_div_u_s(aT, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aU + 1
	bl = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bm = base.I64_div_s(p+bl-1, p)
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(bm)
b:
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bn)
	if l2 < 0 {
		goto s
	}
	A = l2
t:
	*(*uint16)(unsafe.Add(a, uint32(l0)+150)) = uint16(A)
	E = 0
u:
	m.G0 = g + 16
	return E
f:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bo)
	E = D
	goto u
d:
	D = 7
	goto f
v:
	aW = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(b) < uint32(aW) {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(aX) <= uint32(b) {
		goto j
	}
	aY = 25702472
	aZ = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	a0 = 25702020
	a1 = *(*int32)(unsafe.Add(a, _consts[94]))
	B = 1
	*(*int32)(unsafe.Add(a, _consts[94])) = a1 - B
	a2 = 25702476
	a3 = *(*int32)(unsafe.Add(a, _consts[90]))
	C = a3 + B
	*(*int32)(unsafe.Add(a, _consts[90])) = C
	a4 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[92])) = base.B2i32(C < a4)
	goto d
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 0 {
		goto b
	}
	goto l
a:
	return 0
g:
	i = Fn19863(m, base.I64_extend_i32_s(f))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(ad) < uint32(f) {
		goto w
	}
x:
	ae = 25702024
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	k = af + ab
	*(*int32)(unsafe.Add(a, _consts[100])) = k
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(k) <= uint32(ag) {
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = k
	b = i
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	goto n
w:
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	goto x
o:
	l = u
y:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if v != 0 {
		l = v
		goto y
	}
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	an = *(*int32)(unsafe.Add(a, _consts[102]))
	n = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d, al+48, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if n == 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, _consts[103]))
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o < 0 {
		goto z
	}
	w = o
A:
	m.T0[ap].(func(*base.Module, int32, int32))(m, n, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if x != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	goto r
z:
	F = 1000000000
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = base.I64_div_s(0-base.I64_extend_i32_s(o)<<10, base.I64_extend_i32_s(aq+ar))
	if F <= G {
		goto D
	}
	H = G
E:
	w = base.I32_wrap_i64(H)
	goto A
D:
	H = F
	goto E
B:
	at = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[at].(func(*base.Module, int32))(m, x)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto C
i:
	aE = *(*int32)(unsafe.Add(a, _consts[99]))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 25702024
	aI = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = aI - aF
	aJ = *(*int32)(unsafe.Add(a, _consts[105]))
	if aJ != 0 {
		goto F
	}
G:
	aR = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[aR].(func(*base.Module, int32))(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto h
F:
	aK = *(*int32)(unsafe.Add(a, _consts[99]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25702016
	aO = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = aO - aL
	aP = 25702052
	aQ = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aQ - 1
	goto G
s:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	A = aV
	goto t
j:
	a5 = *(*int32)(unsafe.Add(a, _consts[99]))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 25702024
	a9 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = a9 - a6
	ba = *(*int32)(unsafe.Add(a, _consts[105]))
	if ba != 0 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[bi].(func(*base.Module, int32))(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
H:
	bb = *(*int32)(unsafe.Add(a, _consts[99]))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 25702016
	bf = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = bf - bc
	bg = 25702052
	bh = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = bh - 1
	goto I
}
func Fn20803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, q, r, x, s, aD, aE, aa, aF, aG, aH, ab, aI, k, e, l int32
	var aJ, aK, ac, ad, aL, aM, aN, t, ae, af, aO, aP, aQ, aR, aS, aT int32
	var u, F, ag, ah, aU, aV, aW, aX, y, z, ai, aj, aY, aZ, a0, a1 int32
	var A, B, ak, G, b, a2, a3, al, am, a4, a5, a6, a7, n, H, a8 int32
	var a9, an, ba, bb, bc, f, bd, c, be, ao, ap, bf, bg, bh, bi, bj int32
	var o, bk, I, bl, bm, aq, bn, bo, bp, J, ar, g, p, h, i, d int32
	var j, bq, K, P, Q, br, R, S, T, as, at, au, U, av, V, W int32
	var L, X, aw, ax, bs, ay, az, v, w, bt, Y, Z, N, bu, bv, bw int32
	var C, D, bx, by int32
	var aA, aB, aC, O int64
	E = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if base.I32_wrap_i64(int64(base.Ui64(int64(-6148914691236517206))>>(uint(base.I64_extend_i32_u(r))%64)))&1 != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if base.I32_wrap_i64(int64(base.Ui64(int64(-6148914691236517206))>>(uint(base.I64_extend_i32_u(s))%64)))&1 != 0 {
		goto j
	}
	if r&2 == 0 {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if aD != 1 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = aE
	e = x
	l = s
d:
	if l&2 == 0 {
		goto l
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aJ != 1 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = aK
g:
	if t <= 0 {
		goto m
	}
	aA = 281474976776193
	ae = 63
	aB = base.I64_extend_i32_u(r & ae)
	aC = base.I64_extend_i32_u(s & ae)
	af = base.I32_wrap_i64(int64(uint64(aA)>>(uint(aB)%64)) & int64(uint64(aA)>>(uint(aC)%64)))
	if af&1 != 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(int64(base.Ui64(int64(-281474976776194))>>(uint(aB)%64)))&1 == 0 {
		goto n
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-281474976776194))>>(uint(aC)%64)))&1 == 0 {
		goto n
	}
	F = 0
	if u == F {
		y = F
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	ah = 514
	if ag&ah != ah {
		goto o
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	if aU != 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	y = aV
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if z == 0 {
		ak = F
		goto y
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	aj = 514
	if ai&aj != aj {
		goto p
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	if aY != 1 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = y
	B = aZ
q:
	if B != 0 {
		goto z
	}
	ak = 0
y:
	v = 0
	w = ak
c:
	Fn19997(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	C = v
	D = w
e:
	Fn19980(m, D)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn19980(m, C)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
j:
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bu&144 != 0 {
		goto A
	}
	bw = 4
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(N))) = O
r:
	C = Z
	D = Y
	goto e
m:
	Y = 0
	Z = E
	O = 1
	goto i
l:
	ac = l & 65535
	if l&16 != 0 {
		goto B
	}
	if ac&1 != 0 {
		goto m
	}
	aM = Fn19987(m, e, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	t = aM
	goto g
k:
	if r&16 != 0 {
		goto C
	}
	if r&1 != 0 {
		k = E
		e = x
		l = s
		goto d
	}
	aG = Fn19987(m, q, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+16)))
	k = aG
	e = ab
	l = aI
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r&1024 == 0 {
		k = aa
		e = x
		l = s
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	k = aF + aa
	e = x
	l = s
	goto d
a:
	return
B:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac&1024 == 0 {
		t = ad
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aL + ad
	goto g
b:
	if i < d {
		Y = g
		Z = h
		O = 0
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = p
	P = i
	Q = 1
D:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bq == br {
		goto E
	}
F:
	W = 1
	L = K + W
	X = P + W
G:
	if af&1 != 0 {
		goto H
	}
	aw = 1
	ax = X - aw
	bs = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if bs < -64 {
		L = L + aw
		X = ax
		goto G
	}
	ay = ax
I:
	if d < ay {
		K = L
		P = X - 2
		Q = Q + W
		goto D
	}
	az = 0
J:
	Y = g
	Z = h
	O = base.I64_extend_i32_u(az)
	goto i
z:
	J = 0
	if k == J {
		goto K
	}
	ar = 0
	if A == ar {
		v = ar
		w = J
		goto c
	}
	g = J
	p = A
	h = E
	i = k
	d = t
	j = B
	goto b
n:
	G = 0
	b = Fn19992(m, u)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if b == 0 {
		goto L
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	am = 514
	if al&am != am {
		goto s
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if a4 != 1 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = a5
M:
	if n == 0 {
		v = G
		w = b
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if H&2 == 0 {
		goto t
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if a8 != 1 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = a9
f:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = Fn19992(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		v = G
		w = b
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ap = 514
	if ao&ap != ap {
		goto u
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bf != 1 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = bg
N:
	if o == 0 {
		goto O
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if I&2 == 0 {
		goto v
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bl != 1 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = b
	p = n
	h = c
	i = f
	d = bm
	j = o
	goto b
x:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = Fn19983(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = Fn19983(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	A = aP
	B = aS
	goto q
o:
	if ag&1 != 0 {
		y = 0
		goto h
	}
	aW = Fn19870(m, u, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = aW
	goto h
p:
	if ai&1 != 0 {
		v = 0
		w = F
		goto c
	}
	a0 = Fn19870(m, z, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	A = y
	B = a0
	goto q
L:
	Fn19997(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = G
	D = 0
	goto e
s:
	if al&1 != 0 {
		v = G
		w = b
		goto c
	}
	a6 = Fn19870(m, b, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = a6
	goto M
t:
	if H&16 != 0 {
		goto P
	}
	if H&1 != 0 {
		f = 0
		goto f
	}
	bb = Fn19987(m, b, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = bb
	goto f
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H&1024 == 0 {
		f = an
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	f = ba + an
	goto f
u:
	if ao&1 != 0 {
		goto Q
	}
	bi = Fn19870(m, c, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = bi
	goto N
Q:
	Fn19997(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = c
	D = b
	goto e
O:
	Fn19997(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	C = c
	D = b
	goto e
v:
	if I&16 != 0 {
		goto R
	}
	if I&1 != 0 {
		g = b
		p = n
		h = c
		i = f
		d = 0
		j = o
		goto b
	}
	bo = Fn19987(m, c, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = b
	p = n
	h = c
	i = f
	d = bo
	j = o
	goto b
R:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&1024 == 0 {
		g = b
		p = n
		h = c
		i = f
		d = aq
		j = o
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	g = b
	p = n
	h = c
	i = f
	d = bn + aq
	j = o
	goto b
K:
	g = J
	p = A
	h = E
	i = k
	d = t
	j = B
	goto b
E:
	R = 0
	if d == R {
		V = R
		goto w
	}
	S = K
	T = j
	as = d
S:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if at == au {
		goto T
	}
	V = at - au
w:
	if V == 0 {
		az = Q
		goto J
	}
	goto F
T:
	U = 1
	av = as - U
	if av != 0 {
		S = S + U
		T = T + U
		as = av
		goto S
	}
	V = R
	goto w
H:
	ay = P
	goto I
A:
	Fn19920(m, N, O)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn20829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, cG, o, aX, cH, cI, cJ, x, C, D, s, E, aY, aZ, a0, a1 int64
	var a2, F, a3, cK, t, a4, cL, G, a5, H, a6, a7, a8, a9, ba, I int64
	var bb, bc, cM, u, bd int64
	var cN, i, be, cO, cP, cQ, cR, b, cS, L, cT, cU, cV, J, N, cW int32
	var bf, bg, bh, p, O, cX, cY, bi, y, cZ, c0, c1, c2, q, P, c3 int32
	var c, bj, bk, bl, bm, bn, bo, bp, bq, br, c4, j, bs, bt, bu, bv int32
	var bw, bx, c5, k, by, bz, bA, bB, bC, bD, c6, d, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, c7, c8, bN, z, c9, da, db, dc, dd, e, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, de, K, Q, df, bX, bY, bZ, dg int32
	var dh, r, R, di, f, b0, b1, b2, b3, b4, b5, b6, b7, b8, dj, l int32
	var b9, ca, cb, cc, cd, ce, dk, n, cf, cg, ch, ci, cj, ck, dl, g int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, dm, dn, cu, A, do, dp, dq int32
	var dr, ds, h, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, dt, du, v, S, dv, dw, dx, dy, dz, T, U, V, dA, dB, dC float64
	var dD, dE, W, X, dF, dG, dH, dI, dJ, Y, Z, dK, dL, dM, dN, dO float64
	var aa, ab, ac, dP, dQ, dR, dS, dT, ad, ae, dU, dV, dW, dX, dY, af float64
	var ag, dZ, d0, d1, d2, d3, ah, ai, d4, d5, d6, d7, d8, aj, ak, d9 float64
	var ea, eb, ec, ed, al, am, ee, ef, eg, eh, ei, an, ao, ej, ek, el float64
	var em, en, ap, aq, eo, ep, eq, er, es, ar, as, et, eu, ev, ew, ex float64
	var at, au, ey, ez, eA, eB, eC, eD, eE, w, av, eF, eG, eH, eI, eJ float64
	var cF, aw, ax, eK, eL, eM, eN, eO, ay, az, eP, eQ, eR, eS, eT, aA float64
	var aB, eU, eV, eW, eX, eY, aC, aD, aE, eZ, e0, e1, e2, e3, aF, aG float64
	var e4, e5, e6, e7, e8, aH, aI, e9, fa, fb, fc, fd, aJ, aK, fe, ff float64
	var fg, fh, fi, aL, aM, fj, fk, fl, fm, fn, aN, aO, fo, fp, fq, fr float64
	var fs, aP, aQ, ft, fu, fv, fw, fx, aR, aS, fy, fz, fA, fB, fC, aT float64
	var aU, fD, fE, fF, fG, fH, aV, aW, fI, fJ, fK, fL, fM float64
	_, _, _ = c2, dc, dr
	B = 0
	cN = m.G0
	i = cN - 32
	m.G0 = i
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(be)+16)))
	if 0 <= cO {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	b = cR
l:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = Fn20040(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto c
	}
	if b == 0 {
		goto a
	}
	if L == 5 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cU == 0 {
		goto m
	}
	if L == 1 {
		goto n
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(de)
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	if Q&8 != 0 {
		goto o
	}
	if Q&36 != 0 {
		goto p
	}
	if Q&18 == 0 {
		w = float64(0)
		goto d
	}
	eE = Fn19869(m, K)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	w = eE
d:
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = w
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = av
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_add(av, w)
	bX = base.F64_gt(base.F64_abs(av), base.F64_abs(w))
	if bX != 0 {
		goto q
	}
	bY = i + 24
r:
	eF = *(*float64)(unsafe.Add(a, uint32(bY)))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bX != 0 {
		goto s
	}
	bZ = i + 16
t:
	eH = *(*float64)(unsafe.Add(a, uint32(bZ)))
	eI = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eG, base.F64_add(eH, base.F64_sub(eF, eI)))
	eJ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eJ
a:
	m.G0 = i + 32
	return
k:
	cP = Fn20016(m, l0, 40)
	a = m.M
	cQ = m.ExcPending
	if cQ == 0 {
		b = cP
		goto l
	}
c:
	return
f:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(dg)
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(G-4503599627370496) <= 18437736874454810624 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(G)
	cF = float64(0)
v:
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(dh)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = cF
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if R&36 != 0 {
		goto w
	}
	if R&8 != 0 {
		goto x
	}
	bc = 0
	if R&18 == 0 {
		u = bc
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dm == 0 {
		u = bc
		goto g
	}
	dn = m.G0
	cu = 16
	A = dn - cu
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	dr = Fn20042(m, do, A+8, dp, dq)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + cu
	u = cM
g:
	ds = m.G0
	h = ds - 32
	if uint64(u-4503599627370496) <= 18437736874454810624 {
		goto y
	}
	aV = base.F64_convert_i64_s(u)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aV
	aW = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = aW
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(aW, aV)
	cB = base.F64_gt(base.F64_abs(aW), base.F64_abs(aV))
	if cB != 0 {
		goto z
	}
	cC = h + 24
A:
	fI = *(*float64)(unsafe.Add(a, uint32(cC)))
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cB != 0 {
		goto B
	}
	cD = h + 16
C:
	fK = *(*float64)(unsafe.Add(a, uint32(cD)))
	fL = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fJ, base.F64_add(fK, base.F64_sub(fI, fL)))
	fM = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fM
D:
	goto a
m:
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if L != 1 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if O&36 != 0 {
		goto F
	}
	if O&8 != 0 {
		goto G
	}
	if O&18 == 0 {
		s = B
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cX == 0 {
		s = B
		goto b
	}
	cY = m.G0
	bi = 16
	y = cY - bi
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	c2 = Fn20042(m, cZ, y+8, c0, c1)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + bi
	x = cJ
h:
	if x < 0 {
		D = x
		goto i
	}
	C = x
H:
	if o <= 0 {
		s = C
		goto b
	}
	if uint64(C) <= uint64(o^9223372036854775807) {
		s = C
		goto b
	}
	goto f
E:
	if uint64(o-4503599627370496) <= 18437736874454810624 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(o)
	cE = float64(0)
J:
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(cV)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = cE
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(J)+16)))
	if N&8 != 0 {
		goto K
	}
	if N&36 != 0 {
		goto L
	}
	if N&18 == 0 {
		v = float64(0)
		goto e
	}
	du = Fn19869(m, J)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	v = du
e:
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = v
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = S
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_add(S, v)
	bf = base.F64_gt(base.F64_abs(S), base.F64_abs(v))
	if bf != 0 {
		goto M
	}
	bg = i + 24
N:
	dv = *(*float64)(unsafe.Add(a, uint32(bg)))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bf != 0 {
		goto O
	}
	bh = i + 16
P:
	dx = *(*float64)(unsafe.Add(a, uint32(bh)))
	dy = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dw, base.F64_add(dx, base.F64_sub(dv, dy)))
	dz = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dz
	goto a
I:
	aX = base.I64_rem_s(o, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(o - aX)
	cE = base.F64_convert_i64_s(aX)
	goto J
K:
	dt = *(*float64)(unsafe.Add(a, uint32(J)))
	v = dt
	goto e
L:
	cH = *(*int64)(unsafe.Add(a, uint32(J)))
	v = base.F64_convert_i64_s(cH)
	goto e
M:
	bg = i + 16
	goto N
O:
	bh = i + 24
	goto P
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o + s
	goto a
i:
	if 0 <= o {
		s = D
		goto b
	}
	if D+1 < -9223372036854775807-o {
		goto f
	}
	s = D
	goto b
F:
	cI = *(*int64)(unsafe.Add(a, uint32(p)))
	x = cI
	goto h
G:
	T = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(T, float64(-9.223372036854775e+18)) != 0 {
		D = int64(-9223372036854775807 - 1)
		goto i
	}
	if base.F64_gt(T, float64(9.223372036854775e+18)) != 0 {
		C = 9223372036854775807
		goto H
	}
	x = base.I64_trunc_sat_f64_s(T)
	goto h
n:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if P&36 != 0 {
		goto Q
	}
	if P&8 != 0 {
		goto R
	}
	if P&18 == 0 {
		t = B
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if c7 == 0 {
		t = B
		goto j
	}
	c8 = m.G0
	bN = 16
	z = c8 - bN
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	da = *(*int32)(unsafe.Add(a, uint32(q)+12))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	dc = Fn20042(m, c9, z+8, da, db)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + bN
	t = cK
j:
	dd = m.G0
	e = dd - 32
	if uint64(t-4503599627370496) <= 18437736874454810624 {
		goto S
	}
	at = base.F64_convert_i64_s(t)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = at
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = au
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(au, at)
	bU = base.F64_gt(base.F64_abs(au), base.F64_abs(at))
	if bU != 0 {
		goto T
	}
	bV = e + 24
U:
	ey = *(*float64)(unsafe.Add(a, uint32(bV)))
	ez = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bU != 0 {
		goto V
	}
	bW = e + 16
W:
	eA = *(*float64)(unsafe.Add(a, uint32(bW)))
	eB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ez, base.F64_add(eA, base.F64_sub(ey, eB)))
	eC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eC
X:
	goto a
Q:
	E = *(*int64)(unsafe.Add(a, uint32(q)))
	c3 = m.G0
	c = c3 - 32
	if uint64(E-4503599627370496) <= 18437736874454810624 {
		goto Y
	}
	Y = base.F64_convert_i64_s(E)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(Z, Y)
	bp = base.F64_gt(base.F64_abs(Z), base.F64_abs(Y))
	if bp != 0 {
		goto Z
	}
	bq = c + 24
aa:
	dK = *(*float64)(unsafe.Add(a, uint32(bq)))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bp != 0 {
		goto ab
	}
	br = c + 16
ac:
	dM = *(*float64)(unsafe.Add(a, uint32(br)))
	dN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dL, base.F64_add(dM, base.F64_sub(dK, dN)))
	dO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dO
ad:
	goto a
Y:
	aY = base.I64_rem_s(E, int64(16384))
	U = base.F64_convert_i64_s(E - aY)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(V, U)
	bj = base.F64_gt(base.F64_abs(V), base.F64_abs(U))
	if bj != 0 {
		goto ae
	}
	bk = c + 24
af:
	dA = *(*float64)(unsafe.Add(a, uint32(bk)))
	dB = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bj != 0 {
		goto ag
	}
	bl = c + 16
ah:
	dC = *(*float64)(unsafe.Add(a, uint32(bl)))
	dD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dB, base.F64_add(dC, base.F64_sub(dA, dD)))
	dE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dE
	W = base.F64_convert_i64_s(aY)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = W
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = X
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(X, W)
	bm = base.F64_gt(base.F64_abs(X), base.F64_abs(W))
	if bm != 0 {
		goto ai
	}
	bn = c + 24
aj:
	dF = *(*float64)(unsafe.Add(a, uint32(bn)))
	dG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bm != 0 {
		goto ak
	}
	bo = c + 16
al:
	dH = *(*float64)(unsafe.Add(a, uint32(bo)))
	dI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dG, base.F64_add(dH, base.F64_sub(dF, dI)))
	dJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dJ
	goto ad
ae:
	bk = c + 16
	goto af
ag:
	bl = c + 24
	goto ah
ai:
	bn = c + 16
	goto aj
ak:
	bo = c + 24
	goto al
Z:
	bq = c + 16
	goto aa
ab:
	br = c + 24
	goto ac
R:
	aa = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(aa, float64(-9.223372036854775e+18)) != 0 {
		goto am
	}
	if base.F64_gt(aa, float64(9.223372036854775e+18)) != 0 {
		goto an
	}
	F = base.I64_trunc_sat_f64_s(aa)
	c6 = m.G0
	d = c6 - 32
	if uint64(F-4503599627370496) <= 18437736874454810624 {
		goto ao
	}
	an = base.F64_convert_i64_s(F)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ao, an)
	bK = base.F64_gt(base.F64_abs(ao), base.F64_abs(an))
	if bK != 0 {
		goto ap
	}
	bL = d + 24
aq:
	ej = *(*float64)(unsafe.Add(a, uint32(bL)))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bK != 0 {
		goto ar
	}
	bM = d + 16
as:
	el = *(*float64)(unsafe.Add(a, uint32(bM)))
	em = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ek, base.F64_add(el, base.F64_sub(ej, em)))
	en = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = en
at:
	goto a
am:
	aZ = int64(-9223372036854775807 - 1)
	c4 = m.G0
	j = c4 - 32
	a0 = base.I64_rem_s(aZ, int64(16384))
	ab = base.F64_convert_i64_s(aZ - a0)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ab
	ac = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = ac
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(ac, ab)
	bs = base.F64_gt(base.F64_abs(ac), base.F64_abs(ab))
	if bs != 0 {
		goto au
	}
	bt = j + 24
av:
	dP = *(*float64)(unsafe.Add(a, uint32(bt)))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bs != 0 {
		goto aw
	}
	bu = j + 16
ax:
	dR = *(*float64)(unsafe.Add(a, uint32(bu)))
	dS = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dQ, base.F64_add(dR, base.F64_sub(dP, dS)))
	dT = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dT
	ad = base.F64_convert_i64_s(a0)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ad
	ae = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = ae
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(ae, ad)
	bv = base.F64_gt(base.F64_abs(ae), base.F64_abs(ad))
	if bv != 0 {
		goto ay
	}
	bw = j + 24
az:
	dU = *(*float64)(unsafe.Add(a, uint32(bw)))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bv != 0 {
		goto aA
	}
	bx = j + 16
aB:
	dW = *(*float64)(unsafe.Add(a, uint32(bx)))
	dX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dV, base.F64_add(dW, base.F64_sub(dU, dX)))
	dY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dY
	goto a
au:
	bt = j + 16
	goto av
aw:
	bu = j + 24
	goto ax
ay:
	bw = j + 16
	goto az
aA:
	bx = j + 24
	goto aB
an:
	a1 = 9223372036854775807
	c5 = m.G0
	k = c5 - 32
	a2 = base.I64_rem_s(a1, int64(16384))
	af = base.F64_convert_i64_s(a1 - a2)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = af
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = ag
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(ag, af)
	by = base.F64_gt(base.F64_abs(ag), base.F64_abs(af))
	if by != 0 {
		goto aC
	}
	bz = k + 24
aD:
	dZ = *(*float64)(unsafe.Add(a, uint32(bz)))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if by != 0 {
		goto aE
	}
	bA = k + 16
aF:
	d1 = *(*float64)(unsafe.Add(a, uint32(bA)))
	d2 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d0, base.F64_add(d1, base.F64_sub(dZ, d2)))
	d3 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = d3
	ah = base.F64_convert_i64_s(a2)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = ah
	ai = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = ai
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(ai, ah)
	bB = base.F64_gt(base.F64_abs(ai), base.F64_abs(ah))
	if bB != 0 {
		goto aG
	}
	bC = k + 24
aH:
	d4 = *(*float64)(unsafe.Add(a, uint32(bC)))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bB != 0 {
		goto aI
	}
	bD = k + 16
aJ:
	d6 = *(*float64)(unsafe.Add(a, uint32(bD)))
	d7 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d5, base.F64_add(d6, base.F64_sub(d4, d7)))
	d8 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = d8
	goto a
aC:
	bz = k + 16
	goto aD
aE:
	bA = k + 24
	goto aF
aG:
	bC = k + 16
	goto aH
aI:
	bD = k + 24
	goto aJ
ao:
	a3 = base.I64_rem_s(F, int64(16384))
	aj = base.F64_convert_i64_s(F - a3)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aj
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ak, aj)
	bE = base.F64_gt(base.F64_abs(ak), base.F64_abs(aj))
	if bE != 0 {
		goto aK
	}
	bF = d + 24
aL:
	d9 = *(*float64)(unsafe.Add(a, uint32(bF)))
	ea = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bE != 0 {
		goto aM
	}
	bG = d + 16
aN:
	eb = *(*float64)(unsafe.Add(a, uint32(bG)))
	ec = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ea, base.F64_add(eb, base.F64_sub(d9, ec)))
	ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = ed
	al = base.F64_convert_i64_s(a3)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = al
	am = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = am
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(am, al)
	bH = base.F64_gt(base.F64_abs(am), base.F64_abs(al))
	if bH != 0 {
		goto aO
	}
	bI = d + 24
aP:
	ee = *(*float64)(unsafe.Add(a, uint32(bI)))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bH != 0 {
		goto aQ
	}
	bJ = d + 16
aR:
	eg = *(*float64)(unsafe.Add(a, uint32(bJ)))
	eh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ef, base.F64_add(eg, base.F64_sub(ee, eh)))
	ei = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = ei
	goto at
aK:
	bF = d + 16
	goto aL
aM:
	bG = d + 24
	goto aN
aO:
	bI = d + 16
	goto aP
aQ:
	bJ = d + 24
	goto aR
ap:
	bL = d + 16
	goto aq
ar:
	bM = d + 24
	goto as
S:
	a4 = base.I64_rem_s(t, int64(16384))
	ap = base.F64_convert_i64_s(t - a4)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ap
	aq = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aq
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aq, ap)
	bO = base.F64_gt(base.F64_abs(aq), base.F64_abs(ap))
	if bO != 0 {
		goto aS
	}
	bP = e + 24
aT:
	eo = *(*float64)(unsafe.Add(a, uint32(bP)))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bO != 0 {
		goto aU
	}
	bQ = e + 16
aV:
	eq = *(*float64)(unsafe.Add(a, uint32(bQ)))
	er = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ep, base.F64_add(eq, base.F64_sub(eo, er)))
	es = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = es
	ar = base.F64_convert_i64_s(a4)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ar
	as = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = as
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(as, ar)
	bR = base.F64_gt(base.F64_abs(as), base.F64_abs(ar))
	if bR != 0 {
		goto aW
	}
	bS = e + 24
aX:
	et = *(*float64)(unsafe.Add(a, uint32(bS)))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bR != 0 {
		goto aY
	}
	bT = e + 16
aZ:
	ev = *(*float64)(unsafe.Add(a, uint32(bT)))
	ew = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eu, base.F64_add(ev, base.F64_sub(et, ew)))
	ex = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = ex
	goto X
aS:
	bP = e + 16
	goto aT
aU:
	bQ = e + 24
	goto aV
aW:
	bS = e + 16
	goto aX
aY:
	bT = e + 24
	goto aZ
T:
	bV = e + 16
	goto U
V:
	bW = e + 24
	goto W
o:
	eD = *(*float64)(unsafe.Add(a, uint32(K)))
	w = eD
	goto d
p:
	cL = *(*int64)(unsafe.Add(a, uint32(K)))
	w = base.F64_convert_i64_s(cL)
	goto d
q:
	bY = i + 16
	goto r
s:
	bZ = i + 24
	goto t
u:
	a5 = base.I64_rem_s(G, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(G - a5)
	cF = base.F64_convert_i64_s(a5)
	goto v
w:
	H = *(*int64)(unsafe.Add(a, uint32(r)))
	di = m.G0
	f = di - 32
	if uint64(H-4503599627370496) <= 18437736874454810624 {
		goto a0
	}
	aA = base.F64_convert_i64_s(H)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aA
	aB = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(aB, aA)
	b6 = base.F64_gt(base.F64_abs(aB), base.F64_abs(aA))
	if b6 != 0 {
		goto a1
	}
	b7 = f + 24
a2:
	eU = *(*float64)(unsafe.Add(a, uint32(b7)))
	eV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b6 != 0 {
		goto a3
	}
	b8 = f + 16
a4:
	eW = *(*float64)(unsafe.Add(a, uint32(b8)))
	eX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eV, base.F64_add(eW, base.F64_sub(eU, eX)))
	eY = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eY
a5:
	goto a
a0:
	a6 = base.I64_rem_s(H, int64(16384))
	aw = base.F64_convert_i64_s(H - a6)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aw
	ax = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ax
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(ax, aw)
	b0 = base.F64_gt(base.F64_abs(ax), base.F64_abs(aw))
	if b0 != 0 {
		goto a6
	}
	b1 = f + 24
a7:
	eK = *(*float64)(unsafe.Add(a, uint32(b1)))
	eL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b0 != 0 {
		goto a8
	}
	b2 = f + 16
a9:
	eM = *(*float64)(unsafe.Add(a, uint32(b2)))
	eN = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eL, base.F64_add(eM, base.F64_sub(eK, eN)))
	eO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eO
	ay = base.F64_convert_i64_s(a6)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ay
	az = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = az
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(az, ay)
	b3 = base.F64_gt(base.F64_abs(az), base.F64_abs(ay))
	if b3 != 0 {
		goto ba
	}
	b4 = f + 24
bb:
	eP = *(*float64)(unsafe.Add(a, uint32(b4)))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b3 != 0 {
		goto bc
	}
	b5 = f + 16
bd:
	eR = *(*float64)(unsafe.Add(a, uint32(b5)))
	eS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eQ, base.F64_add(eR, base.F64_sub(eP, eS)))
	eT = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eT
	goto a5
a6:
	b1 = f + 16
	goto a7
a8:
	b2 = f + 24
	goto a9
ba:
	b4 = f + 16
	goto bb
bc:
	b5 = f + 24
	goto bd
a1:
	b7 = f + 16
	goto a2
a3:
	b8 = f + 24
	goto a4
x:
	aC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(aC, float64(-9.223372036854775e+18)) != 0 {
		goto be
	}
	if base.F64_gt(aC, float64(9.223372036854775e+18)) != 0 {
		goto bf
	}
	I = base.I64_trunc_sat_f64_s(aC)
	dl = m.G0
	g = dl - 32
	if uint64(I-4503599627370496) <= 18437736874454810624 {
		goto bg
	}
	aP = base.F64_convert_i64_s(I)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aP
	aQ = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = aQ
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(aQ, aP)
	cr = base.F64_gt(base.F64_abs(aQ), base.F64_abs(aP))
	if cr != 0 {
		goto bh
	}
	cs = g + 24
bi:
	ft = *(*float64)(unsafe.Add(a, uint32(cs)))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cr != 0 {
		goto bj
	}
	ct = g + 16
bk:
	fv = *(*float64)(unsafe.Add(a, uint32(ct)))
	fw = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fu, base.F64_add(fv, base.F64_sub(ft, fw)))
	fx = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fx
bl:
	goto a
be:
	a7 = int64(-9223372036854775807 - 1)
	dj = m.G0
	l = dj - 32
	a8 = base.I64_rem_s(a7, int64(16384))
	aD = base.F64_convert_i64_s(a7 - a8)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aD
	aE = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = aE
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_add(aE, aD)
	b9 = base.F64_gt(base.F64_abs(aE), base.F64_abs(aD))
	if b9 != 0 {
		goto bm
	}
	ca = l + 24
bn:
	eZ = *(*float64)(unsafe.Add(a, uint32(ca)))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b9 != 0 {
		goto bo
	}
	cb = l + 16
bp:
	e1 = *(*float64)(unsafe.Add(a, uint32(cb)))
	e2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e0, base.F64_add(e1, base.F64_sub(eZ, e2)))
	e3 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e3
	aF = base.F64_convert_i64_s(a8)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aF
	aG = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = aG
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_add(aG, aF)
	cc = base.F64_gt(base.F64_abs(aG), base.F64_abs(aF))
	if cc != 0 {
		goto bq
	}
	cd = l + 24
br:
	e4 = *(*float64)(unsafe.Add(a, uint32(cd)))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cc != 0 {
		goto bs
	}
	ce = l + 16
bt:
	e6 = *(*float64)(unsafe.Add(a, uint32(ce)))
	e7 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e5, base.F64_add(e6, base.F64_sub(e4, e7)))
	e8 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e8
	goto a
bm:
	ca = l + 16
	goto bn
bo:
	cb = l + 24
	goto bp
bq:
	cd = l + 16
	goto br
bs:
	ce = l + 24
	goto bt
bf:
	a9 = 9223372036854775807
	dk = m.G0
	n = dk - 32
	ba = base.I64_rem_s(a9, int64(16384))
	aH = base.F64_convert_i64_s(a9 - ba)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aH
	aI = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = aI
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_add(aI, aH)
	cf = base.F64_gt(base.F64_abs(aI), base.F64_abs(aH))
	if cf != 0 {
		goto bu
	}
	cg = n + 24
bv:
	e9 = *(*float64)(unsafe.Add(a, uint32(cg)))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cf != 0 {
		goto bw
	}
	ch = n + 16
bx:
	fb = *(*float64)(unsafe.Add(a, uint32(ch)))
	fc = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fa, base.F64_add(fb, base.F64_sub(e9, fc)))
	fd = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fd
	aJ = base.F64_convert_i64_s(ba)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aJ
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = aK
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_add(aK, aJ)
	ci = base.F64_gt(base.F64_abs(aK), base.F64_abs(aJ))
	if ci != 0 {
		goto by
	}
	cj = n + 24
bz:
	fe = *(*float64)(unsafe.Add(a, uint32(cj)))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ci != 0 {
		goto bA
	}
	ck = n + 16
bB:
	fg = *(*float64)(unsafe.Add(a, uint32(ck)))
	fh = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ff, base.F64_add(fg, base.F64_sub(fe, fh)))
	fi = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fi
	goto a
bu:
	cg = n + 16
	goto bv
bw:
	ch = n + 24
	goto bx
by:
	cj = n + 16
	goto bz
bA:
	ck = n + 24
	goto bB
bg:
	bb = base.I64_rem_s(I, int64(16384))
	aL = base.F64_convert_i64_s(I - bb)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aL
	aM = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = aM
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(aM, aL)
	cl = base.F64_gt(base.F64_abs(aM), base.F64_abs(aL))
	if cl != 0 {
		goto bC
	}
	cm = g + 24
bD:
	fj = *(*float64)(unsafe.Add(a, uint32(cm)))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cl != 0 {
		goto bE
	}
	cn = g + 16
bF:
	fl = *(*float64)(unsafe.Add(a, uint32(cn)))
	fm = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fk, base.F64_add(fl, base.F64_sub(fj, fm)))
	fn = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fn
	aN = base.F64_convert_i64_s(bb)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aN
	aO = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = aO
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(aO, aN)
	co = base.F64_gt(base.F64_abs(aO), base.F64_abs(aN))
	if co != 0 {
		goto bG
	}
	cp = g + 24
bH:
	fo = *(*float64)(unsafe.Add(a, uint32(cp)))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if co != 0 {
		goto bI
	}
	cq = g + 16
bJ:
	fq = *(*float64)(unsafe.Add(a, uint32(cq)))
	fr = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fp, base.F64_add(fq, base.F64_sub(fo, fr)))
	fs = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fs
	goto bl
bC:
	cm = g + 16
	goto bD
bE:
	cn = g + 24
	goto bF
bG:
	cp = g + 16
	goto bH
bI:
	cq = g + 24
	goto bJ
bh:
	cs = g + 16
	goto bi
bj:
	ct = g + 24
	goto bk
y:
	bd = base.I64_rem_s(u, int64(16384))
	aR = base.F64_convert_i64_s(u - bd)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aR
	aS = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = aS
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(aS, aR)
	cv = base.F64_gt(base.F64_abs(aS), base.F64_abs(aR))
	if cv != 0 {
		goto bK
	}
	cw = h + 24
bL:
	fy = *(*float64)(unsafe.Add(a, uint32(cw)))
	fz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cv != 0 {
		goto bM
	}
	cx = h + 16
bN:
	fA = *(*float64)(unsafe.Add(a, uint32(cx)))
	fB = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fz, base.F64_add(fA, base.F64_sub(fy, fB)))
	fC = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fC
	aT = base.F64_convert_i64_s(bd)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aT
	aU = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = aU
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(aU, aT)
	cy = base.F64_gt(base.F64_abs(aU), base.F64_abs(aT))
	if cy != 0 {
		goto bO
	}
	cz = h + 24
bP:
	fD = *(*float64)(unsafe.Add(a, uint32(cz)))
	fE = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cy != 0 {
		goto bQ
	}
	cA = h + 16
bR:
	fF = *(*float64)(unsafe.Add(a, uint32(cA)))
	fG = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fE, base.F64_add(fF, base.F64_sub(fD, fG)))
	fH = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fH
	goto D
bK:
	cw = h + 16
	goto bL
bM:
	cx = h + 24
	goto bN
bO:
	cz = h + 16
	goto bP
bQ:
	cA = h + 24
	goto bR
z:
	cC = h + 16
	goto A
B:
	cD = h + 24
	goto C
}
func Fn20838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, ai, E, aj, ak, al, am, b, F, an, ao, ap, G, aq, H, I int32
	var J, w, ar, as, K, c, L, N, at, au, av, aw, ax, g, l, q int32
	var ay, az, O, aA, aB, aC, d, x, P, Q, aD, aE, aF, r, y, aG int32
	var s, aH, aI, aJ, j, aK, z, R, S, T, e, A, U, h, V, B int32
	var W, C, X, Y, t, aL, aM, Z, aN, aO, aP, n, aa, aQ, aR, aS int32
	var ab, aT, aU, aV, aW, o, u, ac, aX, k, ad, ae, aY, aZ, a0, a1 int32
	var a2, i, p, v, a3, a4, af, a5, a6, a7, f, ag, ah, a8, a9, ba int32
	var bb, bc, bd int64
	D = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = int64(*(*uint16)(unsafe.Add(a, uint32(ai)+16)))
	if int64(1)<<(uint(bb)%64)&-6148914691236517206 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(E)+16)))
	if 0 <= aj {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b = am
t:
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if l1 == 1 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != 0 {
		goto v
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&2 == 0 {
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aL != 1 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = aM
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX + 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ae = 514
	if ad&ae != ae {
		goto j
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aY != 1 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	i = k
	p = aZ
k:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if v&2 == 0 {
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if a3 != 1 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = a4
e:
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = ag + f
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(a8) <= uint32(ah) {
		goto w
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if f == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, ba+ag, p, f)
c:
	return
s:
	ak = Fn20016(m, l0, 36)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		b = ak
		goto t
	}
a:
	return
u:
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
		goto b
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	if uint64(bc) <= uint64(bd+1) {
		goto x
	}
	H = 1
y:
	I = H + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + w
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = 44
	*(*uint8)(unsafe.Add(a, uint32(J+ar))) = uint8(as)
	K = I - w
	if uint32(w) < uint32(K) {
		I = K
		goto z
	}
	goto b
x:
	G = Fn19871(m, b, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	H = G
	goto y
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < ac {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto b
g:
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aV == 0 {
		goto b
	}
	Fn19873(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = Fn19861(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto g
	}
	ab = Fn19865(m, y, base.I64_extend_i32_u(aQ<<2))
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ab != 0 {
		o = ab
		u = aa
		goto f
	}
	goto g
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = 514
	if L&N != N {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if at != 1 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = c
	l = au
o:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if q&2 == 0 {
		goto p
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ay != 1 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = az
h:
	x = 0
	if l == x {
		r = x
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = P + d
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aD) <= uint32(Q) {
		goto C
	}
	if d == 0 {
		r = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if d == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, aF+P, l, d)
r:
	r = d
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aG == r {
		goto D
	}
	s = b + 32
	if y != 0 {
		aa = s
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = Fn19861(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto g
	}
	j = Fn19863(m, base.I64_extend_i32_u(aH<<2+4))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z < 2 {
		o = j
		u = s
		goto f
	}
	R = z - 1
	S = 7
	T = R & S
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(S) <= uint32(z-2) {
		goto E
	}
	W = D
F:
	C = j + W<<2
	X = T
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	Y = X - 1
	if Y != 0 {
		C = C + 4
		X = Y
		goto G
	}
	o = j
	u = s
	goto f
n:
	if L&1 != 0 {
		g = c
		l = 0
		goto o
	}
	av = Fn19870(m, c, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = ax
	l = av
	goto o
p:
	if q&16 != 0 {
		goto H
	}
	if q&1 != 0 {
		d = 0
		goto h
	}
	aB = Fn19987(m, g, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto h
H:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q&1024 == 0 {
		d = O
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aA + O
	goto h
C:
	Fn19867(m, b, l, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto r
D:
	if y == 0 {
		goto b
	}
	aa = b + 32
	goto m
E:
	A = 0
	U = D
I:
	h = A + j
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h+28))) = e
	*(*int32)(unsafe.Add(a, uint32(h+24))) = e
	*(*int32)(unsafe.Add(a, uint32(h+20))) = e
	*(*int32)(unsafe.Add(a, uint32(h+16))) = e
	*(*int32)(unsafe.Add(a, uint32(h+12))) = e
	V = 8
	*(*int32)(unsafe.Add(a, uint32(h+V))) = e
	*(*int32)(unsafe.Add(a, uint32(h+4))) = e
	B = U + V
	if R&-8 != B {
		A = A + 32
		U = B
		goto I
	}
	if T == 0 {
		o = j
		u = s
		goto f
	}
	W = B
	goto F
i:
	if t&16 != 0 {
		goto J
	}
	if t&1 != 0 {
		n = 0
		goto d
	}
	aO = Fn19987(m, c, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = aO
	goto d
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t&1024 == 0 {
		n = Z
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aN + Z
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(o+ac<<2-4))) = r
	goto B
j:
	if ad&1 != 0 {
		i = k
		p = 0
		goto k
	}
	a0 = Fn19870(m, k, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = a2
	p = a0
	goto k
l:
	if v&16 != 0 {
		goto K
	}
	if v&1 != 0 {
		f = 0
		goto e
	}
	a6 = Fn19987(m, i, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = a6
	goto e
K:
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if v&1024 == 0 {
		f = af
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	f = a5 + af
	goto e
w:
	Fn19867(m, b, p, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
}
func Fn21167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, c, aa, E, ab, f, ac, ad, u, ae, v, F, af, ag, ah, ai int32
	var aj, w, ak, al, G, am, g, an, ao, ap, h, H, x, aq, d, y int32
	var z, ar, as, I, at, e, au, av, aw, ax, ay, J, az, aA, aB, p int32
	var aC, aD, aE, aF, aG, A, aH, aI, aJ, B, aK, aL, K, aM, L, aN int32
	var aO, i, aP, aQ, aR, aS, aT, N, aU, aV, O, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, P, a7, j, Q, a8, q, r, k, l, n int32
	var o, a9, ba, R, bb, S, bc, bd, be, bf, C, b int32
	var bg, bh, bi, bj, s, t, T, U, V, W, X, Y, D int64
	_, _, _ = aI, a1, a3
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aa&8 != 0 {
		goto m
	}
n:
	f = 25
	if l1 < 0 {
		b = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ac <= l1 {
		b = f
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = ad + l1*12
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(u)+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if F != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 5 <= af {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	s = bj
i:
	if v < 0 {
		b = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ak <= v {
		b = f
		goto b
	}
	if l2 < 0 {
		b = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+20))
	G = *(*int32)(unsafe.Add(a, uint32(al+v<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if am <= l2 {
		b = f
		goto b
	}
	g = G + l2*24 + 20
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+60))
	if ao == 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if H != 0 {
		j = H
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int32)(unsafe.Add(a, uint32(h)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	z = x + 1
	if z == y {
		e = y
		goto j
	}
	t = 64
t:
	if uint64(t) < uint64(base.I64_extend_i32_u(z)) {
		t = t << 1
		goto t
	}
	ar = Fn19861(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	e = 0
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if au == 0 {
		goto w
	}
x:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	O = L
y:
	Fn21059(m, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
z:
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	if P != 0 {
		b = P
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	j = a7
s:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Q <= 0 {
		goto k
	}
	X = base.I64_extend_i32_s(l2+ae) + bg<<32
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = 0
	r = Q
A:
	k = int32(uint32(q+r) >> 1)
	l = a8 + k*24
	Y = *(*int64)(unsafe.Add(a, uint32(l)))
	if Y < s {
		goto B
	}
	if s < Y {
		goto C
	}
	D = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if D < X {
		goto D
	}
	if D <= X {
		goto l
	}
	n = q
	o = k
d:
	if n < o {
		q = n
		r = o
		goto A
	}
	b = 0
b:
	m.G0 = c + 16
	return b
m:
	E = Fn21151(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if E != 0 {
		b = E
		goto b
	}
	goto n
a:
	return 0
o:
	bh = *(*int64)(unsafe.Add(a, uint32(F)+8))
	s = bh
	goto i
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bi = Fn19906(m, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = bi
	goto i
k:
	b = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	goto k
c:
	aX = *(*int32)(unsafe.Add(a, _consts[105]))
	if aX != 0 {
		goto E
	}
F:
	a5 = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[a5].(func(*base.Module, int32))(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto z
G:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	goto c
f:
	base.MemoryFill(m, i, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aP != 0 {
		O = i
		goto y
	}
	aQ = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aQ)
	if x != 0 {
		goto H
	}
I:
	Fn21112(m, d, 0, e, z, 1, 14188, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn21113(m, d, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aU == 0 {
		goto G
	}
	Fn21059(m, N)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
J:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = aO
	goto e
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ap == 0 {
		goto J
	}
	goto r
u:
	I = Fn19863(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if I != 0 {
		e = I
		goto j
	}
	goto v
w:
	av = Fn19861(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[105]))
	if ax != 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, _consts[109]))
	K = m.T0[aL].(func(*base.Module, int32) int32)(m, 136)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if K != 0 {
		i = K
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	goto x
K:
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	J = m.T0[ay].(func(*base.Module, int32) int32)(m, 136)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(aA) <= 135 {
		goto L
	}
M:
	T = *(*int64)(unsafe.Add(a, _consts[112]))
	if T <= 0 {
		goto h
	}
	U = base.I64_extend_i32_s(J)
	V = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	if T-U <= V {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
h:
	aB = *(*int32)(unsafe.Add(a, _consts[109]))
	p = m.T0[aB].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[99]))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[107]))
	A = aE + aG
	*(*int32)(unsafe.Add(a, _consts[107])) = A
	aH = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(aH) < uint32(A) {
		goto O
	}
P:
	aI = 25702052
	aJ = *(*int32)(unsafe.Add(a, _consts[108]))
	B = aJ + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = B
	aK = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(B) <= uint32(aK) {
		i = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = B
	i = p
	goto f
L:
	*(*int32)(unsafe.Add(a, _consts[111])) = 136
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
	W = *(*int64)(unsafe.Add(a, _consts[116]))
	if W == 0 {
		goto h
	}
	if V < W-U {
		goto h
	}
	goto g
O:
	*(*int32)(unsafe.Add(a, _consts[114])) = A
	goto P
H:
	base.MemoryCopy(m, e+1, aq, x)
	goto I
E:
	aY = *(*int32)(unsafe.Add(a, _consts[99]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25702016
	a2 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = a2 - aZ
	a3 = 25702052
	a4 = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = a4 - 1
	goto F
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if a9 == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = be + bf
	C = bd
	goto e
l:
	goto Q
B:
	n = k + 1
	o = r
	goto d
C:
	n = q
	o = k
	goto d
D:
	if D < 0 {
		goto l
	}
	n = k + 1
	o = r
	goto d
R:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+16))
	R = *(*int32)(unsafe.Add(a, uint32(j+ba<<2+56)))
	bb = *(*int32)(unsafe.Add(a, uint32(R)+156))
	S = 1
	bc = *(*int32)(unsafe.Add(a, uint32(R)+152))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc + S
	C = bb - S
	goto e
}
func Fn22224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ad, q, ae, af, j, ag, d, ah, E, F, ai, G, aj, ak, H int32
	var al, am, r, an, I, ao, b, J, K, ap, aq, ar, as, at, au, L int32
	var N, O, av, aw, ax, ay, az, aA, P, h, c, Q, aB, aC, k, aD int32
	var f, aE, R, s, t, l, aF, S, aG, aH, T, U, aI, aJ, aK, u int32
	var V, n, W, i, aL, e, aM, X, aN, aO, v, Y, aP, w, x, aQ int32
	var aR, aS, aT, y, z, aU, aV, A, o, aW, aX, p, Z, B, aY, aZ int32
	var C, D, a0, a1, a2, aa, ab, a3, a4, ac, a5, a6, a7, a8 int32
	_ = a5
	g = l2 + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(ad) < uint32(g) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if q != 0 {
		goto j
	}
k:
	j = Fn22183(m, l0, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	if g != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = j
	d = j
n:
	Fn22187(m, l0, d, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	F = 768
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ai&32 != 0 {
		goto o
	}
	G = base.B2i32(E&2048 == 0)
p:
	if G == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ak = Fn13275(m, aj, d, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ak
d:
	H = 0
	al = Fn22194(m, l0, H, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto q
	}
	r = l2 + d
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(an)
	I = Fn27955(m, d)
	a = m.M
	if l2-I <= 12 {
		goto r
	}
	b = I + d
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	K = J & 255
	if J < 0 {
		goto s
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	L = as | (at<<16 | K<<24 | au<<8)
t:
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	O = N & 255
	if N < 0 {
		goto u
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	P = ay | (az<<16 | O<<24 | aA<<8)
v:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if base.B2i32(h == 0)&base.B2i32(c != 2) != 0 {
		goto e
	}
	Q = 1
	if base.B2i32(c != 3)&base.B2i32(uint32((h-Q)&255) <= uint32(Q)) != 0 {
		goto e
	}
	if h != 3 {
		goto f
	}
	if c == 4 {
		goto f
	}
e:
	Fn22175(m, l0, 8456313)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return 0
w:
	Fn22175(m, l0, 8397341)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return 0
c:
	a5 = Fn22194(m, l0, l2, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(g) <= uint32(ae) {
		d = q
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22180(m, l0, q)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto k
	}
a:
	return 0
l:
	base.MemoryFill(m, j, int32(0), g)
	goto m
o:
	G = base.B2i32(E&F != F)
	goto p
q:
	ac = 0
x:
	return ac
r:
	Fn22175(m, l0, 8891348)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	L = 0 - (ap*2147418112-(aq|(ar<<8|K<<24)))&2147483647
	goto t
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	P = 0 - (av*2147418112-(aw|(ax<<8|O<<24)))&2147483647
	goto v
f:
	if 4 <= uint32(h) {
		goto y
	}
z:
	k = b + 11
	aD = Fn27955(m, k)
	a = m.M
	f = Fn22185(m, l0, c<<2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if f == 0 {
		goto w
	}
	if c != 0 {
		goto A
	}
B:
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	U = 0
	if base.B2i32(f == U)&base.B2i32(U < c) != 0 {
		goto b
	}
	aI = Fn27955(m, d)
	a = m.M
	if 4 <= uint32(h) {
		goto C
	}
	if uint32(c) <= 255 {
		goto D
	}
	Fn22176(m, l0, 8456337)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	Fn22180(m, l0, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ac = 3
	goto x
y:
	Fn22175(m, l0, 8811201)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	R = b + aD + 11
	s = 0
E:
	t = R + 1
	*(*int32)(unsafe.Add(a, uint32(f+s<<2))) = t
	if uint32(t) <= uint32(r) {
		goto F
	}
G:
	Fn22180(m, l0, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn22175(m, l0, 8997548)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return 0
H:
	T = s + 1
	if T != c {
		R = l
		s = T
		goto E
	}
	goto B
F:
	l = t
I:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aF == 0 {
		goto H
	}
	S = l + 1
	if uint32(S) <= uint32(r) {
		l = S
		goto I
	}
	goto G
C:
	Fn22176(m, l0, 8811228)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
g:
	w = aI + 1
	x = Fn22185(m, l0, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = x
	if x == 0 {
		goto J
	}
	if w != 0 {
		goto K
	}
L:
	*(*uint8)(unsafe.Add(a, uint32(l1)+197)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l1)+196)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = L
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aS | 128
	aT = Fn27955(m, k)
	a = m.M
	y = aT + 1
	z = Fn22185(m, l0, y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+188)) = z
	if z == 0 {
		goto M
	}
	if y != 0 {
		goto N
	}
O:
	A = c<<2 + 4
	o = Fn22185(m, l0, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = o
	if o == 0 {
		goto P
	}
	if A != 0 {
		goto Q
	}
R:
	if c != 0 {
		goto S
	}
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a3 | 1024
	goto b
U:
	u = f
	V = c
V:
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n == 0 {
		goto h
	}
	W = Fn27955(m, n)
	a = m.M
	i = 0
	aL = m.G0
	e = aL - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aM = Fn22157(m, n, W, e+12, e+8)
	a = m.M
	if aM == i {
		v = i
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W != X {
		goto W
	}
X:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aO
i:
	m.G0 = e + 16
	if v == 0 {
		goto h
	}
	Y = V - 1
	if Y != 0 {
		u = u + 4
		V = Y
		goto V
	}
	goto g
D:
	if c == 0 {
		goto g
	}
	goto U
Y:
	Fn22176(m, l0, 8601039)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
h:
	goto Y
W:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+X))))
	if aN != 0 {
		v = i
		goto i
	}
	goto X
J:
	Fn22176(m, l0, 8797558)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
K:
	base.MemoryCopy(m, x, d, w)
	goto L
M:
	Fn22167(m, l0, 8507032)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
N:
	base.MemoryCopy(m, z, k, y)
	goto O
P:
	Fn22167(m, l0, 8531478)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
Q:
	base.MemoryFill(m, o, int32(0), A)
	goto R
S:
	p = f
	Z = c
	B = o
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = Fn27955(m, aY)
	a = m.M
	C = aZ + 1
	D = Fn22185(m, l0, C)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	if D == 0 {
		goto aa
	}
	if C != 0 {
		goto ab
	}
ac:
	aa = 4
	ab = Z - 1
	if ab != 0 {
		p = p + aa
		Z = ab
		B = B + aa
		goto Z
	}
	goto T
aa:
	Fn22167(m, l0, 8601000)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	base.MemoryCopy(m, D, a2, C)
	goto ac
}
func Fn22698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, o, aL, aM, aN, aO, B, i, c, aP, d, p, e, k, C, aQ int32
	var r, aR, D, s, aS, q, aT, E, F, G, aU, aV, t, H, aW, aX int32
	var u, I, J, K, aY, aZ, L, a0, a1, N, O, P, a2, a3, l, v int32
	var Q, a4, a5, R, S, T, U, j, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, f, w, a6, g, ai, aj, ak, al, am, n, an int32
	var x, ao, y, ap, aq, ar, as, at, au, a7, z, b, A, av, aw, h int32
	var a8, a9, ax, ay, az, aA, aB, aC, ba, bb, aD, aE, bc, bd, aF, aG int32
	var be, bf, aH, aI, bg, bh, aJ int32
	aK = m.G0
	o = aK - 320
	m.G0 = o
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+124))
	if aN == 8 {
		aO = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if aO == 12 {
			B = 16
		} else {
			B = 1
		}
		i = B
	} else {
		i = 1
	}
	c = aL + 4096
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	d = l2
	p = 0
	for {
		e = p + o
		k = p + aP
		C = 192
		aQ = *(*int32)(unsafe.Add(a, uint32(k+C)))
		r = 96
		aR = int32(*(*int16)(unsafe.Add(a, uint32(d+r))))
		D = aQ * (i * aR)
		s = -64
		aS = *(*int32)(unsafe.Add(a, uint32(k-s)))
		q = 32
		aT = int32(*(*int16)(unsafe.Add(a, uint32(d+q))))
		E = aS * (i * aT)
		F = (D + E) * 6810
		G = F + E*4209
		aU = *(*int32)(unsafe.Add(a, uint32(k)))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(d))))
		t = aU*(i<<13*aV) | 2048
		H = 128
		aW = *(*int32)(unsafe.Add(a, uint32(k+H)))
		aX = int32(*(*int16)(unsafe.Add(a, uint32(d-s))))
		u = aW * (i * aX)
		I = t + u*9373
		J = G + I
		K = 224
		aY = *(*int32)(unsafe.Add(a, uint32(k+K)))
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(d+112))))
		L = aY * (i * aZ)
		a0 = *(*int32)(unsafe.Add(a, uint32(k+r)))
		a1 = int32(*(*int16)(unsafe.Add(a, uint32(d+48))))
		N = a0 * (i * a1)
		O = L + N
		P = O * 7791
		a2 = *(*int32)(unsafe.Add(a, uint32(k+q)))
		a3 = int32(*(*int16)(unsafe.Add(a, uint32(d+16))))
		l = a2 * (i * a3)
		v = N - L
		Q = 160
		a4 = *(*int32)(unsafe.Add(a, uint32(k+Q)))
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(d+80))))
		R = a4 * (i * a5)
		S = R << 13
		T = v*2531 + S
		U = P + l*11443 + T
		j = 12
		*(*int32)(unsafe.Add(a, uint32(e+288))) = (J - U) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(e))) = (J + U) >> (uint(j) % 32)
		V = F + D*-17828
		W = u*-3580 + t
		X = V + W
		Y = O * 4815
		Z = v*-6627 + S
		aa = l*10323 - (Y + Z)
		*(*int32)(unsafe.Add(a, uint32(e+256))) = (X - aa) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(e+q))) = (X + aa) >> (uint(j) % 32)
		ab = (l - (R + v)) << 1
		ac = (u*-11586 + t) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(e-s))) = ab + ac
		*(*int32)(unsafe.Add(a, uint32(e+K))) = ac - ab
		ad = l*5260 - Y + Z
		ae = W - V
		*(*int32)(unsafe.Add(a, uint32(e+r))) = (ad + ae) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(e+C))) = (ae - ad) >> (uint(j) % 32)
		af = l*1812 - P + T
		ag = I - G
		*(*int32)(unsafe.Add(a, uint32(e+H))) = (af + ag) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(e+Q))) = (ag - af) >> (uint(j) % 32)
		ah = p + 4
		if ah != q {
			d = d + 2
			p = ah
			continue
		}
		break
		break
	}
	f = o
	w = 0
	for {
		a6 = *(*int32)(unsafe.Add(a, uint32(l3+w)))
		g = a6 + l4<<1
		ai = *(*int32)(unsafe.Add(a, uint32(f+28)))
		aj = *(*int32)(unsafe.Add(a, uint32(f+12)))
		ak = ai + aj
		al = ak * 7791
		am = 4
		n = *(*int32)(unsafe.Add(a, uint32(f+am)))
		an = *(*int32)(unsafe.Add(a, uint32(f+20)))
		x = 13
		ao = an << (uint(x) % 32)
		y = aj - ai
		ap = ao + y*2531
		aq = al + n*11443 + ap
		ar = *(*int32)(unsafe.Add(a, uint32(f+24)))
		as = *(*int32)(unsafe.Add(a, uint32(f+8)))
		at = (ar + as) * 6810
		au = at + as*4209
		a7 = *(*int32)(unsafe.Add(a, uint32(f)))
		z = a7<<(uint(x)%32) + 65536
		b = 16
		A = *(*int32)(unsafe.Add(a, uint32(f+b)))
		av = z + A*9373
		aw = au + av
		h = 32766
		a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aq+aw)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a8)
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aw-aq)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(a9)
		ax = ak * 4815
		ay = y*-6627 + ao
		az = n*10323 - (ax + ay)
		aA = at + ar*-17828
		aB = A*-3580 + z
		aC = aA + aB
		ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(az+aC)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ba)
		bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aC-az)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bb)
		aD = (n - (y + an)) << (uint(x) % 32)
		aE = A*-11586 + z
		bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD+aE)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bc)
		bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aE-aD)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(bd)
		aF = n*5260 - ax + ay
		aG = aB - aA
		be = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aF+aG)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(be)
		bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aG-aF)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(bf)
		aH = n*1812 - al + ap
		aI = av - au
		bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aH+aI)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(bg)
		bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aI-aH)>>(uint(b)%32))&h))))
		*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(bh)
		aJ = w + am
		if aJ != 40 {
			f = f + 32
			w = aJ
			continue
		}
		break
		break
	}
	m.G0 = o + 320
	return
}
func Fn22716(m *base.Module, l0 int32) {
	a := m.M
	var n, aM, aN, aO, T, aP, f, U, V, i, p, v, aQ, W, aR, aS int32
	var X, aT, aU, aV, aW, w, x, Y, y, z, Z, j, q, A, aX, aa int32
	var aY, ab, aZ, ac, a0, a1, a2, a3, B, C, ad, D, r, a4, E, a5 int32
	var ae, af, s, a6, ag, o, ah, b, a7, F, ai, aj, a8, a9, ba, ak int32
	var bb, bc, bd, be, al, am, c, bf, G, an, ao, bg, bh, bi, g, bj int32
	var d, ap, bk, aq, bl, bm, H, I, bn, J, h, t, ar, e, K, bo int32
	var bp, bq, br, L, bs, bt, bu, bv, k, bw, bx, by, bz, bA, as, bB int32
	var at, au, av, aw, N, ax, O, P, ay, az, aA, aB, aC, aD, Q, R int32
	var l, aE, aF, S, aG, aH, aI, aJ, aK, u, bC, aL, bD int32
	n = 0
	aM = m.G0
	m.G0 = aM - 32
	aN = m.G0
	if aN < n {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO != 0 {
		goto e
	}
	T = 56
f:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if U != 0 {
		goto g
	}
	y = n
	z = n
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if Z != 0 {
		goto i
	}
	D = y
	r = z
j:
	if r == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	ae = E - a5
	if uint32(ae) <= uint32(E) {
		goto k
	}
	af = 0
l:
	if E != 0 {
		goto m
	}
	s = D
n:
	if uint32(s) < uint32(D) {
		goto o
	}
	o = 1000000000
p:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ah != 0 {
		goto q
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if am == 0 {
		goto b
	}
	c = am
s:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf == 0 {
		goto t
	}
u:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aL != 0 {
		c = aL
		goto s
	}
b:
	bD = m.G0
	m.G0 = bD + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = 212
	goto f
g:
	V = base.B2i32(8 < aP)
	i = U
	p = n
	v = n
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aQ == 0 {
		goto w
	}
	w = p
	x = v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if Y != 0 {
		i = Y
		p = w
		v = x
		goto v
	}
	y = w
	z = x
	goto h
w:
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = W * aS << (uint(V) % 32)
	if uint32(p^-1) < uint32(X) {
		goto y
	}
z:
	w = int32(int64(p) + int64(X))
	x = int32(int64(v) + int64(W*aR<<(uint(V)%32)))
	goto x
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aT)+20)) = 42949673014
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.T0[aV].(func(*base.Module, int32))(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		goto z
	}
a:
	return
i:
	j = Z
	q = y
	A = z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if aX == 0 {
		goto B
	}
	B = q
	C = A
C:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if ad != 0 {
		j = ad
		q = B
		A = C
		goto A
	}
	D = B
	r = C
	goto j
B:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = 7
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = aZ * aa << (uint(ab) % 32)
	if uint32(q^-1) < uint32(ac) {
		goto D
	}
E:
	B = q + ac
	C = A + aa*aY<<(uint(ab)%32)
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(a0)+20)) = 47244640310
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto E
k:
	af = ae
	goto l
m:
	s = af
	goto n
o:
	a6 = base.I32_div_u_s(s, r)
	if uint32(s) < uint32(r) {
		goto F
	}
	ag = a6
G:
	o = ag
	goto p
F:
	ag = 1
	goto G
q:
	b = ah
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a7 == 0 {
		goto I
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al != 0 {
		b = al
		goto H
	}
	goto r
I:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = base.I32_div_u_s(F-ai, aj)
	if uint32(a8+ai) <= uint32(o) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj * o
	Fn22724(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = ba
L:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = Fn22720(m, l0, 1, bb, ak)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(f)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	ak = F
	goto L
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = base.I32_div_u_s(G-an, ao)
	if uint32(bg+an) <= uint32(o) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao * o
	Fn22724(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bi
N:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = bj << 7
	ap = base.I32_div_u_s(int32(999999988), d)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 999999989 <= uint32(d) {
		goto O
	}
P:
	if ap < g {
		goto Q
	}
	H = g
R:
	*(*int32)(unsafe.Add(a, uint32(bk)+80)) = H
	I = Fn22722(m, l0, 1, g<<2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if g != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(f)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	goto u
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	g = G
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 70
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.T0[bl].(func(*base.Module, int32))(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto P
Q:
	H = ap
	goto R
S:
	J = H
	h = 0
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = g - h
	if uint32(J) < uint32(ar) {
		goto V
	}
	e = ar
W:
	K = e * d
	if 1000000001 <= uint32(K) {
		goto X
	}
Y:
	L = K | 19
	if 1000000001 <= uint32(L) {
		goto Z
	}
aa:
	k = Fn27977(m, L)
	a = m.M
	if k == 0 {
		goto ab
	}
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(t)+64))
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	as = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	bB = *(*int32)(unsafe.Add(a, uint32(t)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = bB + L
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = k
	if e == as {
		u = h
		goto c
	}
	at = k + 12
	au = at & 7
	if au != 0 {
		goto ad
	}
	av = 0
ae:
	aw = at + av
	N = e & 3
	if N == 0 {
		goto af
	}
	ax = N + h
	O = aw
	P = I + h<<2
	ay = N
ag:
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	az = O + d
	aA = ay - 1
	if aA != 0 {
		O = az
		P = P + 4
		ay = aA
		goto ag
	}
	aB = az
	aC = e & -4
	aD = ax
	Q = ax
ah:
	if uint32(e) < 4 {
		u = aD
		goto c
	}
	R = aB
	l = I + Q<<2
	aE = 0 - Q
	aF = aC
ai:
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	S = 4
	aG = R + d
	*(*int32)(unsafe.Add(a, uint32(l+S))) = aG
	aH = aG + d
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aH
	aI = aH + d
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aI
	aJ = aE - S
	aK = aF - S
	if aK != 0 {
		R = aI + d
		l = l + 16
		aE = aJ
		aF = aK
		goto ai
	}
	u = 0 - aJ
c:
	if uint32(u) < uint32(g) {
		J = e
		h = u
		goto U
	}
	goto T
V:
	e = J
	goto W
X:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bo)+20)) = 34359738422
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.T0[bq].(func(*base.Module, int32))(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto Y
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bs)+20)) = 12884901942
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.T0[bu].(func(*base.Module, int32))(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto aa
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bw)+20)) = 17179869238
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.T0[by].(func(*base.Module, int32))(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ac
ad:
	av = 8 - au
	goto ae
af:
	aB = aw
	aC = e
	aD = h
	Q = h
	goto ah
}
func Fn22772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, an, ao, e, ap, w, aq, ar, as, at, x, au, av, aw, j, h int32
	var y, z, ax, ay, az, aA, f, k, aB, aC, aD, aE, A, B, aF, aG int32
	var C, aH, aI, D, l, n, E, aJ, aK, i, aL, o, F, aM, p, aN int32
	var q, aO, aP, aQ, G, r, aR, H, aS, aT, d, I, aU, aV, J, aW int32
	var aX, K, aY, aZ, L, a0, a1, N, a2, a3, O, a4, a5, P, a6, a7 int32
	var Q, a8, a9, R, ba, bb, S, bc, bd, T, be, bf, U, bg, bh, V int32
	var bi, bj, W, bk, bl, X, bm, bn, b, c, Y, bo, Z, aa, bp, s int32
	var ab, t, ac, bq, br, ad, ae, af, u, ag, bs, ah, ai, aj, bt, bu int32
	var ak, bv, al, bw, bx, am, by int32
	var g int64
	v = 0
	an = m.G0
	m.G0 = an - 32
	ao = m.G0
	if ao < v {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ap != 0 {
		goto h
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aH == -1 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if aI <= 0 {
		goto c
	}
	D = e + 32
	l = 0
j:
	n = 2
	E = l << (uint(n) % 32)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	aK = *(*int32)(unsafe.Add(a, uint32(E+(l0+360))))
	i = aK << (uint(n) % 32)
	aL = *(*int32)(unsafe.Add(a, uint32(l0+332+i)))
	o = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	F = e + 68 + o<<(uint(n)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	p = i + (e + 48)
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aM + aN
	aO = Fn22777(m, l0, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto k
	}
	G = 0
	r = Fn22777(m, l0, q+1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	H = q + r + 2
	aS = Fn22777(m, l0, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		b = G
		c = H
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	I = d + 20
	aU = Fn22777(m, l0, I)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto l
	}
	J = d + 21
	aW = Fn22777(m, l0, J)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto m
	}
	K = d + 22
	aY = Fn22777(m, l0, K)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto n
	}
	L = d + 23
	a0 = Fn22777(m, l0, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto o
	}
	N = d + 24
	a2 = Fn22777(m, l0, N)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto p
	}
	O = d + 25
	a4 = Fn22777(m, l0, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto q
	}
	P = d + 26
	a6 = Fn22777(m, l0, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto r
	}
	Q = d + 27
	a8 = Fn22777(m, l0, Q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto s
	}
	R = d + 28
	ba = Fn22777(m, l0, R)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto t
	}
	S = d + 29
	bc = Fn22777(m, l0, S)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto u
	}
	T = d + 30
	be = Fn22777(m, l0, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto v
	}
	U = d + 31
	bg = Fn22777(m, l0, U)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto w
	}
	V = d + 32
	bi = Fn22777(m, l0, V)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto x
	}
	W = d + 33
	bk = Fn22777(m, l0, W)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto y
	}
	X = d + 34
	bm = Fn22777(m, l0, X)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto z
	}
	b = 16384
	c = X
b:
	Y = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(o+(l0+228)))))
	if b < Y<<(uint(bo)%32)>>(uint(Y)%32) {
		s = G
		goto d
	}
	Z = r << 2
	aa = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o+(l0+244)))))
	if aa<<(uint(bp)%32)>>(uint(aa)%32) < b {
		goto A
	}
	s = Z + 4
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	ab = int32(uint32(b) >> 1)
	if ab != 0 {
		goto B
	}
	u = b
C:
	ag = i + D
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if r != 0 {
		goto D
	}
	ah = u + 1
E:
	ai = (bs + ah) & 65535
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	aj = ai
F:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	bu = aj << (uint(bt) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bu)
	ak = l + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if ak < bv {
		l = ak
		goto j
	}
c:
	am = 1
G:
	by = m.G0
	m.G0 = by + 32
	return am
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if w != 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < aw {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	C = aG
M:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = C - 1
	goto i
H:
	C = w
	goto M
a:
	return 0
I:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto J
K:
	j = l0 + 332
	h = e + 48
	y = v
N:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ax != 0 {
		goto O
	}
P:
	aA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e+68+aA<<2)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h-16))) = k
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aB == k {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aC == 0 {
		goto f
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(e+132+aD<<2)))
	base.MemoryFill(m, aE, int32(0), int32(256))
f:
	A = 4
	B = y + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if B < aF {
		j = j + A
		h = h + A
		y = B
		goto N
	}
	goto L
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if ay != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if az != 0 {
		goto f
	}
	goto P
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = 126
	bw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[bw].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = -1
	am = 1
	goto G
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(i+D)))
	aj = aQ
	goto F
l:
	b = 1
	c = I
	goto b
m:
	b = 2
	c = J
	goto b
n:
	b = 4
	c = K
	goto b
o:
	b = 8
	c = L
	goto b
p:
	b = 16
	c = N
	goto b
q:
	b = 32
	c = O
	goto b
r:
	b = 64
	c = P
	goto b
s:
	b = 128
	c = Q
	goto b
t:
	b = 256
	c = R
	goto b
u:
	b = 512
	c = S
	goto b
v:
	b = 1024
	c = T
	goto b
w:
	b = 2048
	c = U
	goto b
x:
	b = 4096
	c = V
	goto b
y:
	b = 8192
	c = W
	goto b
A:
	s = Z + 12
	goto d
B:
	t = ab
	ac = b
Q:
	bq = Fn22777(m, l0, c+14)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto R
	}
	ad = 0
S:
	ae = ad | ac
	af = int32(uint32(t) >> 1)
	if af != 0 {
		t = af
		ac = ae
		goto Q
	}
	u = ae
	goto C
R:
	ad = t
	goto S
D:
	ah = u ^ -1
	goto E
}
func Fn23662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, ac, c, ad, D, r, ae, af, i, s, E, t, ag, g, F, G int32
	var o, H, ah, I, J, K, d, e, f, L, p, q, N, O, u, ai int32
	var aj, ak, al, v, w, x, P, am, an, ao, ap, aq, ar, as, Q, at int32
	var y, R, S, j, au, av, z, aw, ax, ay, az, aA, aB, aC, b, k int32
	var aD, T, l, aE, U, h, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, V, W, A, X, Y, aY, Z int32
	var aZ, a0, B, aa, a1, a2, a3 int32
	var ab, n int64
	_, _, _, _ = ar, aK, aQ, aS
	C = 0
	ac = m.G0
	c = ac - 304
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l7)))
	if C < ad {
		goto d
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = ab
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = D
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = c + 260
	r = Fn23601(m, l1, c+240, l7)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af != 2 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l6)+16)) = i
	s = i * 12
	if 67108863 < uint32(s) {
		goto f
	}
	E = i*768 | 4
g:
	t = Fn25405(m, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t == 0 {
		p = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	g = t + 4
	if i == 0 {
		p = g
		goto b
	}
	F = i*768 + -64
	G = (int32(uint32(F)>>6) + 1) & 4
	if G != 0 {
		goto h
	}
	K = g
i:
	if uint32(F) < 448 {
		p = g
		goto b
	}
	d = K
j:
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(d+452))) = uint16(e)
	f = 24307284
	*(*int32)(unsafe.Add(a, uint32(d+448))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+388))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d+384))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+324))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d+320))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+260))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d+256))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+196))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d+192))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+132))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d+128))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+68))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = f
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	L = d + 512
	if L != g+s<<6 {
		d = L
		goto j
	}
	p = g
b:
	q = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	if q != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l6)+20)) = p
	al = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if 0 < al {
		goto m
	}
n:
	y = 2
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R != 0 {
		goto o
	}
	S = y
p:
	j = Fn23401(m, l0, y, S, l7)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l7)))
	if av <= 0 {
		goto q
	}
	if j == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32))(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = l4
	aC = m.G0
	b = aC - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	k = b + 24
	aD = 17
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(aD)
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k))) = 23903124
	l = b + 36
	aE = 17
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(aE)
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l))) = 23903124
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -2
	aF = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	aG = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 12884901888
	aH = Fn25525(m, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn23586(m, c, b+8, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn25523(m, aH)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn23861(m, b+168)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn23861(m, b+156)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn23744(m, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn23854(m, b+120)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn23435(m, l)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn23435(m, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 240
	Fn23584(m, l6+24, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn23585(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+292))
	Fn24872(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if 0 < V {
		goto s
	}
t:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if a1 == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	Fn25407(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	m.G0 = c + 304
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 16
	goto r
f:
	E = -1
	goto g
h:
	o = g
	H = G
u:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(o+4))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24307284
	I = o - -64
	J = H - 1
	if J != 0 {
		o = I
		H = J
		goto u
	}
	K = I
	goto i
k:
	N = q - 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		goto v
	}
w:
	Fn24872(m, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
v:
	u = O<<6 + q + -64
x:
	ai = Fn26647(m, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != q {
		u = u + -64
		goto x
	}
	goto w
m:
	v = 0
	w = v
	x = v
	P = v
y:
	am = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an+x)))
	Fn23605(m, c, ao, l7)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn23644(m, l0, c, l2, l3, w+am, l7)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn23435(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = P + 1
	at = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if Q < at {
		w = w + 768
		x = x + 4
		P = Q
		goto y
	}
	goto n
o:
	S = base.B2i32(R != y)
	goto p
q:
	z = *(*int32)(unsafe.Add(a, uint32(l6)+264))
	if z != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l6)+264)) = j
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto c
z:
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.T0[ax].(func(*base.Module, int32))(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto A
s:
	W = 0
	A = W
	X = V
	Y = W
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+248))
	Z = *(*int32)(unsafe.Add(a, uint32(aY+A)))
	if Z != 0 {
		goto C
	}
	B = X
D:
	aa = Y + 1
	if aa < B {
		A = A + 4
		X = B
		Y = aa
		goto B
	}
	goto t
C:
	Fn24872(m, Z)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	B = a0
	goto D
}
func Fn25422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, aM, j, W, aN, aO, X, aP, aQ, aR, aS, Y, A, aT, aU, p int32
	var Z, q, e, aa, ab, k, d, r, aV, ac, B, C, D, l, ad, ae int32
	var E, af, F, G, f, H, aW, aX, ag, ah, g, b, aY, ai, aj, ak int32
	var I, al, aZ, am, J, K, an, a0, ao, ap, a1, aq, a2, h, s, L int32
	var N, ar, a3, as, at, a4, au, a5, O, t, a6, av, aw, P, ax, ay int32
	var az, n, Q, aA, c, u, aB, aC, aD, R, S, aE, a7, aF, a8, aG int32
	var a9, i, T, v, U, V, aH, ba, aI, aJ, bb, aK, bc, o, w, x int32
	var aL, y int32
	z = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < aM {
		y = z
		goto a
	}
	j = l0 + 18
	W = int32(*(*int8)(unsafe.Add(a, uint32(l0)+18)))
	if 0 < W {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == 0 {
		goto c
	}
	if Y <= 0 {
		goto c
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(A)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + A
	return A
a:
	return y
d:
	if 0 < p {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e <= q {
		goto m
	}
	ab = 1
	k = q + ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d+q<<(uint(ab)%32)))))
	if uint32(r) <= 4095 {
		goto n
	}
	g = k
	b = r
o:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aY)
	if uint32(b) <= 28671 {
		goto p
	}
	am = int32(uint32(b) >> 6)
	J = am & 63
	if uint32(J) < 61 {
		h = g
		s = J
		goto e
	}
	K = d + g<<1
	if J == 61 {
		goto q
	}
	ao = 2
	ap = g + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(K+ao))))
	aq = 32767
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	h = ap
	s = a1&aq | (am<<30&1073741824 | a2&aq<<15)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	L = b & 63
	if uint32(L) < 61 {
		O = h
		t = L
		goto f
	}
	N = d + h<<1
	if L == 61 {
		goto r
	}
	as = 2
	at = h + as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(N+as))))
	au = 32767
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	O = at
	t = a4&au | (b<<30&1073741824 | a5&au<<15)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if a6 != 0 {
		P = O
		ax = s
		ay = t
		goto g
	}
	return 1
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aN + aO
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aP != 0 {
		goto s
	}
t:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aR + X
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = aS
	goto d
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ + X
	goto t
c:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aU)
	p = Y
	goto d
k:
	if p == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto l
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p - Z
	return Z
m:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	return aa
n:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aV)
	ac = r + 1
	if e <= k {
		F = k
		G = r
		f = ac
		H = z
		goto h
	}
	B = k
	C = ac
	D = q<<1 + d + 2
u:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ad = base.B2i32(4095 < uint32(l))
	if 4095 < uint32(l) {
		F = B
		G = l
		f = C
		H = ad
		goto h
	}
	ae = 1
	E = B + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	af = l + C + ae
	if E != e {
		B = E
		C = af
		D = D + 2
		goto u
	}
	F = e
	G = l
	f = af
	H = ad
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if l1 == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aW + f
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX + f
	if H == 0 {
		goto w
	}
	ah = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	g = ah
	b = G
	goto o
v:
	return 1
w:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	return ag
g:
	if e <= P {
		goto x
	}
	az = 1
	n = P
	Q = ax
	aA = ay
y:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(d+n<<1))))
	if uint32(c) < 4096 {
		y = az
		goto a
	}
	u = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	if uint32(c) <= 28671 {
		goto z
	}
	aD = int32(uint32(c) >> 6)
	R = aD & 63
	if uint32(R) < 61 {
		i = u
		T = R
		goto i
	}
	S = d + u<<1
	if R == 61 {
		goto A
	}
	aF = n + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(S+2))))
	aG = 32767
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	i = aF
	T = a8&aG | (aD<<30&1073741824 | a9&aG<<15)
i:
	v = T + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	U = c & 63
	if uint32(U) < 61 {
		goto B
	}
	V = d + i<<1
	if U == 61 {
		goto C
	}
	aI = 2
	aJ = i + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(V+aI))))
	aK = 32767
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	o = aJ
	w = bb&aK | (c<<30&1073741824 | bc&aK<<15)
	x = v
b:
	aL = w + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	if o < e {
		n = o
		Q = x
		aA = aL
		goto y
	}
	y = az
	goto a
D:
	av = I * al
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = I * ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	P = g
	ax = aw
	ay = av
	goto g
p:
	ai = int32(uint32(b) >> 12)
	aj = 1
	ak = b & 511
	I = ak + aj
	al = int32(uint32(b)>>9) & 7
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aZ != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
	if ak == 0 {
		y = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	return 1
q:
	an = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	h = an
	s = a0 & 32767
	goto e
r:
	ar = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	O = ar
	t = a3 & 32767
	goto f
x:
	return 1
z:
	aB = c&511 + 1
	aC = Q + aB*int32(uint32(c)>>12)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	o = u
	w = int32(uint32(c)>>9) & 7 * aB
	x = aC
	goto b
A:
	aE = n + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	i = aE
	T = a7 & 32767
	goto i
B:
	o = i
	w = U
	x = v
	goto b
C:
	aH = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	o = aH
	w = ba & 32767
	x = v
	goto b
}
func Fn26221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cI, b, bu, v, c, cJ, S, T, bv, U, ax, w, ay, az, aA, aB int32
	var cK, aC, aD, V, aE, aF, aG, aH, aI, cL, aJ, aK, aL, W, aM, aN int32
	var aO, aP, aQ, C, X, k, bw, bx, aR, by, aS, cM, aT, bz, bA, bB int32
	var bC, bD, bE, d, bF, e, cN, bG, cO, bH, cP, bI, cQ, bJ, cR, bK int32
	var cS, bL, cT, bM, cU, Y, bN, f, bO, bP, x, Z, aa, bQ, aU, bR int32
	var cV, cW, bS, bT, bU, bV, bW, D, E, bX, o, ab, aV, bY, F, G int32
	var aW, bZ, ac, ad, H, g, aX, s, b0, b1, cX, aY, b2, aZ, ae, b3 int32
	var cY, cZ, I, b4, b5, a0, b6, a1, a2, b7, af, y, t, J, l, b8 int32
	var c0, a3, ag, b9, c1, c2, ca, ah, cb, a4, cc, K, L, N, ai, O int32
	var cd, u, z, P, ce, cf, a5, p, q, a6, a7, a8, cg, c3, a9, ch int32
	var c4, c5, aj, ak, al, ba, ci, cj, ck, bb, cl, cm, n, A, cn, am int32
	var bc, r, an, bd, be, bf, c6, bg, bh, ao, bi, bj, bk, bl, bm, c7 int32
	var bn, bo, bp, ap, bq, aq, ar, as, at, B, Q, h, co, cp, br, cq int32
	var bs, c8, bt, cr, cs, ct, cu, cv, cw, i, cx, j, c9, cy, da, cz int32
	var db, cA, dc, cB, dd, cC, de, cD, df, cE, dg, au, cF, dh, cG, R int32
	var av, aw, di, dj, dk int32
	var cH int64
	cI = m.G0
	b = cI - 16
	m.G0 = b
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bu == v {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cJ == 1 {
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bO) <= uint32(f) {
		goto t
	}
	bP = (bu - v) >> 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	Z = bO - f
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bQ = aa & 65535
	if bQ == 0 {
		goto c
	}
	if uint32(Z) < 4 {
		goto c
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aU&-1024 != 56320 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aa)
	bR = 8
	cV = int32(uint32(aU) >> (uint(bR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cV)
	cW = int32(uint32(aa) >> (uint(bR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cW)
	bS = f + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	if x != 0 {
		goto u
	}
	bU = 0
v:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	D = v + 2
	E = bS
	bX = bU
	o = bV
	ab = Z - 4
	aV = bP - bV
w:
	bY = aV << 1
	if uint32(ab) < uint32(bY) {
		goto x
	}
	F = bY
y:
	G = ab - F
	aW = int32(uint32(F) >> 1)
	bZ = aV - aW
	if bX != 0 {
		goto z
	}
	if F == 0 {
		u = D
		z = E
		P = o
		goto d
	}
	af = D
	y = E
	t = aW
A:
	J = af + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if l&63488 != 55296 {
		goto B
	}
	if t == 1 {
		goto C
	}
	if l&1024 != 0 {
		goto D
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if a3&64512 != 56320 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(l)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b9 = 8
	c1 = int32(uint32(a3) >> (uint(b9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ag)+3)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(ag)+2)) = uint8(a3)
	c2 = int32(uint32(l) >> (uint(b9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(c2)
	ca = 4
	ah = ag + ca
	cb = t - 1
	a4 = af + ca
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	cc = cb - 1
	if cc != 0 {
		af = a4
		y = ah
		t = cc
		goto A
	}
	u = a4
	z = ah
	P = o
d:
	if bZ == 0 {
		R = u
		av = z
		aw = G
		goto e
	}
	if G == 0 {
		R = u
		av = z
		aw = G
		goto e
	}
	ce = 2
	cf = u + ce
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if a5&63488 != 55296 {
		goto G
	}
	p = a5
	q = cf
	a6 = z
	a7 = P
	a8 = G
l:
	if p&1024 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aj = p
	ak = q
	al = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj & 65535
	ba = ak
	ci = a6
	cj = a7
	ck = a8
	bb = al
I:
	if bb == 0 {
		R = ba
		av = ci
		aw = ck
		goto e
	}
	cl = ba
	cm = cj
	n = bb
J:
	A = b + 4
	cn = b + 12
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	if bc == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(bc)))
	if an == 0 {
		goto m
	}
	if n <= 0 {
		goto K
	}
	if uint32(r) < uint32(am) {
		goto L
	}
	aq = A
	ar = r
	as = n
	at = an
g:
	*(*int32)(unsafe.Add(a, uint32(bc))) = at
	B = aq
	Q = ar
	h = as
a:
	*(*int32)(unsafe.Add(a, uint32(cn))) = Q
	if 0 < h {
		goto M
	}
N:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = cl
	av = cG
	aw = dh - cG
e:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < di {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dj) <= uint32(R) {
		goto h
	}
	if aw != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dk
k:
	m.G0 = b + 16
	return
r:
	S = 24289506
	T = 2
	bv = l0 + 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = l0 + 24
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ax == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == 0 {
		goto n
	}
	if uint32(w) < uint32(U) {
		goto O
	}
	aN = S
	aO = w
	aP = T
	aQ = ay
o:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aQ
	C = aN
	X = aO
	k = aP
i:
	*(*int32)(unsafe.Add(a, uint32(bv))) = X
	if 0 < k {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto s
O:
	aF = S
	aG = T
	aH = w
	aI = ay
R:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(aI))) = -1
	aJ = 1
	aK = aG - aJ
	aL = aI + 4
	W = aH + aJ
	aM = aF + aJ
	if uint32(aG) < 2 {
		aN = aM
		aO = W
		aP = aK
		aQ = aL
		goto o
	}
	if uint32(W) < uint32(U) {
		aF = aM
		aG = aK
		aH = W
		aI = aL
		goto R
	}
	aN = aM
	aO = W
	aP = aK
	aQ = aL
	goto o
n:
	if uint32(U) <= uint32(w) {
		goto S
	}
	az = S
	aA = T
	aB = w
T:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cK)
	aC = 1
	aD = aA - aC
	V = aB + aC
	aE = az + aC
	if uint32(aA) < 2 {
		C = aE
		X = V
		k = aD
		goto i
	}
	if uint32(V) < uint32(U) {
		az = aE
		aA = aD
		aB = V
		goto T
	}
	C = aE
	X = V
	k = aD
	goto i
S:
	C = S
	X = w
	k = T
	goto i
P:
	if c == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(k)
	bw = c + 76
	bx = k & 7
	if bx == 0 {
		goto U
	}
	aR = C
	by = bx
	aS = bw
V:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cM)
	aT = 1
	bz = aS + aT
	bA = aR + aT
	bB = by - aT
	if bB != 0 {
		aR = bA
		by = bB
		aS = bz
		goto V
	}
	bC = bA
	bD = bz
	bE = k & -8
W:
	if uint32(k) < 8 {
		goto p
	}
	d = bC
	bF = bE + 8
	e = bD
X:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cN)
	bG = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d+bG))))
	*(*uint8)(unsafe.Add(a, uint32(e+bG))) = uint8(cO)
	bH = 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d+bH))))
	*(*uint8)(unsafe.Add(a, uint32(e+bH))) = uint8(cP)
	bI = 3
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+bI))))
	*(*uint8)(unsafe.Add(a, uint32(e+bI))) = uint8(cQ)
	bJ = 4
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(e+bJ))) = uint8(cR)
	bK = 5
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d+bK))))
	*(*uint8)(unsafe.Add(a, uint32(e+bK))) = uint8(cS)
	bL = 6
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d+bL))))
	*(*uint8)(unsafe.Add(a, uint32(e+bL))) = uint8(cT)
	bM = 7
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d+bM))))
	*(*uint8)(unsafe.Add(a, uint32(e+bM))) = uint8(cU)
	Y = 8
	bN = bF - Y
	if Y < bN {
		d = d + Y
		bF = bN
		e = e + Y
		goto X
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto Q
U:
	bC = C
	bD = bw
	bE = k
	goto W
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto k
G:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a5)
	cl = cf
	cm = P
	n = ce
	goto J
c:
	bW = 0
	if bQ != 0 {
		p = aa
		q = v
		a6 = f
		a7 = bW
		a8 = Z
		goto l
	}
	D = v
	E = f
	bX = x
	o = bW
	ab = Z
	aV = bP
	goto w
u:
	cH = -1
	*(*int64)(unsafe.Add(a, uint32(x))) = cH
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cH
	bT = x + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = bT
	goto v
x:
	F = ab & -2
	goto y
b:
	cd = ai<<1 + G
	if K != 0 {
		p = K
		q = L
		a6 = N
		a7 = O
		a8 = cd
		goto l
	}
	ba = L
	ci = N
	cj = O
	ck = cd
	bb = bZ
	goto I
z:
	if F == 0 {
		u = D
		z = E
		P = o
		goto d
	}
	ac = D
	ad = E
	H = aW
	g = o
Y:
	aX = ac + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if s&63488 != 55296 {
		goto Z
	}
	if H == 1 {
		goto j
	}
	if s&1024 != 0 {
		goto j
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if aZ&64512 != 56320 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(s)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = 8
	cY = int32(uint32(aZ) >> (uint(b3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ae)+3)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(ae)+2)) = uint8(aZ)
	cZ = int32(uint32(s) >> (uint(b3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ae)+1)) = uint8(cZ)
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	b4 = 4
	b5 = ae + b4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I + 16
	a0 = b5
	b6 = H - 1
	a1 = g + 2
	a2 = ac + b4
aa:
	b7 = b6 - 1
	if b7 != 0 {
		ac = a2
		ad = a0
		H = b7
		g = a1
		goto Y
	}
	u = a2
	z = a0
	P = a1
	goto d
ab:
	K = s
	L = aX
	N = ad
	ai = H
	O = g
	goto b
j:
	goto ab
Z:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(s)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b1 = 8
	cX = int32(uint32(s) >> (uint(b1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b0)+1)) = uint8(cX)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = g
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = g
	b2 = b0 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY + b1
	a0 = b2
	b6 = H
	a1 = g + 1
	a2 = aX
	goto aa
B:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(l)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c0 = int32(uint32(l) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(c0)
	ah = b8 + 2
	cb = t
	a4 = J
	goto F
C:
	K = l
	L = J
	N = y
	ai = t
	O = o
	goto b
D:
	K = l
	L = J
	N = y
	ai = t
	O = o
	goto b
E:
	K = l
	L = J
	N = y
	ai = t
	O = o
	goto b
H:
	cg = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c3) <= uint32(q) {
		aj = p
		ak = q
		al = cg
		goto f
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if a9&64512 != 56320 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 12
		aj = p
		ak = q
		al = cg
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a9)
	ch = 8
	c4 = int32(uint32(a9) >> (uint(ch) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	c5 = int32(uint32(p) >> (uint(ch) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(c5)
	aj = 0
	ak = q + 2
	al = 4
	goto f
L:
	bj = A
	bk = n
	bl = r
	bm = an
ac:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(bm))) = cm
	bn = 1
	bo = bk - bn
	bp = bm + 4
	ap = bl + bn
	bq = bj + bn
	if uint32(bk) < 2 {
		aq = bq
		ar = ap
		as = bo
		at = bp
		goto g
	}
	if uint32(ap) < uint32(am) {
		bj = bq
		bk = bo
		bl = ap
		bm = bp
		goto ac
	}
	aq = bq
	ar = ap
	as = bo
	at = bp
	goto g
m:
	if n <= 0 {
		goto ad
	}
	if uint32(am) <= uint32(r) {
		goto ae
	}
	bd = A
	be = n
	bf = r
af:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(c6)
	bg = 1
	bh = be - bg
	ao = bf + bg
	bi = bd + bg
	if uint32(be) < 2 {
		B = bi
		Q = ao
		h = bh
		goto a
	}
	if uint32(ao) < uint32(am) {
		bd = bi
		be = bh
		bf = ao
		goto af
	}
	B = bi
	Q = ao
	h = bh
	goto a
K:
	aq = A
	ar = r
	as = n
	at = an
	goto g
ad:
	B = A
	Q = r
	h = n
	goto a
ae:
	B = A
	Q = r
	h = n
	goto a
M:
	if c == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(h)
	co = c + 76
	cp = h & 7
	if cp == 0 {
		goto ag
	}
	br = B
	cq = cp
	bs = co
ah:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(c8)
	bt = 1
	cr = bs + bt
	cs = br + bt
	ct = cq - bt
	if ct != 0 {
		br = cs
		cq = ct
		bs = cr
		goto ah
	}
	cu = cs
	cv = cr
	cw = h & -8
ai:
	if uint32(h) < 8 {
		goto q
	}
	i = cu
	cx = cw + 8
	j = cv
aj:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c9)
	cy = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+cy))))
	*(*uint8)(unsafe.Add(a, uint32(j+cy))) = uint8(da)
	cz = 2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(i+cz))))
	*(*uint8)(unsafe.Add(a, uint32(j+cz))) = uint8(db)
	cA = 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(i+cA))))
	*(*uint8)(unsafe.Add(a, uint32(j+cA))) = uint8(dc)
	cB = 4
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i+cB))))
	*(*uint8)(unsafe.Add(a, uint32(j+cB))) = uint8(dd)
	cC = 5
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i+cC))))
	*(*uint8)(unsafe.Add(a, uint32(j+cC))) = uint8(de)
	cD = 6
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i+cD))))
	*(*uint8)(unsafe.Add(a, uint32(j+cD))) = uint8(df)
	cE = 7
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i+cE))))
	*(*uint8)(unsafe.Add(a, uint32(j+cE))) = uint8(dg)
	au = 8
	cF = cx - au
	if au < cF {
		i = i + au
		cx = cF
		j = j + au
		goto aj
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto N
ag:
	cu = B
	cv = co
	cw = h
	goto ai
}
func Fn26243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, D, aw, ax, E, ad, bd, ae, be, w, bf, ay, X, i, x, Y int32
	var q, r, af, s, ag, az, aA, ah, F, y, z, G, aB, t, aC, aD int32
	var aE, ai, aj, aF, aG, aH, aI, aJ, H, Z, I, aa, ak, al, aK, aL int32
	var aM, e, g, b, A, c, d, f, u, J, ab, aN, h, aO, aP, aQ int32
	var bg, aR, aS, aT, aU, aV, bh, aW, aX, aY, bi, aZ, a0, bj, a1, ac int32
	var am, a2, a3, an, a4, bk, a5, v, j, k, l, n, o, a6, a7, a8 int32
	var a9, ba, K, L, N, O, P, Q, R, S, p, B, T, U, C, V int32
	var W, bl, bm, bb, bc, ao, ap, aq, ar, as, at, au int32
	av = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D)+36)))
	if aw != 0 {
		goto i
	}
	ax = av
j:
	E = D + 37
	ad = *(*int32)(unsafe.Add(a, uint32(D)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad&16777216 != 0 {
		goto k
	}
	ay = 1
l:
	X = ax
	i = bf
	x = bd
	Y = aw
	q = be
	r = ad
	af = ay
	s = int32(uint32(ad) >> 16)
	ag = av
d:
	if af == 0 {
		goto m
	}
	if uint32(w) <= uint32(i) {
		goto n
	}
	aM = 0
	e = X
	g = i
	b = x
	A = Y
	c = q
	d = r
	f = s
	u = ag
o:
	if uint32(ae) <= uint32(c) {
		goto p
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(E+A&255))) = uint8(J)
	ab = A + 1
	if 125 < uint32(J) {
		goto q
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[117]))))
	h = base.I32_extend8_s(aN)
	aO = 253
	if aN&aO != aO {
		goto r
	}
	aP = h
s:
	aQ = 255
	if f&aQ == aQ {
		goto t
	}
	aR = 16777216
	aS = 12
	if d&65535 != 0 {
		goto u
	}
	aT = 0
	if aP&255 == 253 {
		goto v
	}
	ap = u
	aq = g
	ar = b
	as = c
	at = aT
	au = f
e:
	X = ap
	i = aq
	x = ar
	Y = A
	q = as
	r = at
	af = 0
	s = au
	ag = u
	goto d
i:
	ax = -1
	goto j
k:
	ay = 0
	goto l
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bl {
		ao = p
		goto f
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bm == 0 {
		ao = p
		goto f
	}
	if C&65535 != 0 {
		goto w
	}
	bb = 0
x:
	if B == w {
		goto y
	}
	bc = p
z:
	ao = bc
f:
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = C&65535 | (V&255<<16 | W)
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	p = K
	B = L
	T = N
	U = O
	C = P
	V = Q
	W = R
	goto b
m:
	az = w - i
	aA = (ae - q) >> 1
	if az < aA {
		goto A
	}
	ah = aA
B:
	if 0 < ah {
		goto C
	}
	aH = i
	aI = x
	aJ = q
D:
	H = aH
	Z = aI
	I = aJ
	aa = 0
E:
	ak = 16777216
	if uint32(w) <= uint32(H) {
		p = aa
		B = H
		T = Z
		U = I
		C = r
		V = s
		W = ak
		goto b
	}
	if uint32(I) < uint32(ae) {
		p = aa
		B = H
		T = Z
		U = I
		C = r
		V = s
		W = ak
		goto b
	}
	K = aa
	L = H
	N = Z
	O = I
	P = r
	Q = s
	R = ak
	S = 15
	goto c
F:
	al = 1
	aK = 0
	aL = F + al
	X = aL
	i = y + al
	x = z
	Y = aK
	q = G
	r = aK
	af = al
	s = 255
	ag = aL
	goto d
A:
	ah = az
	goto B
C:
	F = X
	y = i
	z = x
	G = q
	aB = ah + 1
G:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(t != 92)&base.B2i32(uint32((t-32)&255) < 94) == 0 {
		goto H
	}
	if t == 43 {
		goto F
	}
I:
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(t)
	if z != 0 {
		goto J
	}
	aE = F
	ai = 0
K:
	aj = 1
	aF = G + 2
	aG = aB - aj
	if aj < aG {
		F = aE
		y = y + aj
		z = ai
		G = aF
		aB = aG
		goto G
	}
	aH = y + 1
	aI = ai
	aJ = aF
	goto D
H:
	if int32(1)<<(uint(t)%32)&9728 != 0 {
		goto L
	}
	aC = 0
M:
	if aC != 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aD = 1
	H = y + aD
	Z = z
	I = G
	aa = aD
	goto E
L:
	aC = base.B2i32(uint32(t) <= 13)
	goto M
J:
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	aE = F + 1
	ai = z + 4
	goto K
n:
	p = Y
	B = i
	T = x
	U = q
	C = r
	V = s
	W = 0
	goto b
g:
	K = ab
	L = a7
	N = b
	O = c
	P = a8
	Q = f
	R = a9
	S = ba
	goto c
v:
	a7 = g + 1
	a8 = aT
	a9 = aR
	ba = aS
	goto g
N:
	p = o
	B = w
	T = j
	U = k
	C = l
	V = n
	W = aM
	goto b
p:
	K = A
	L = g
	N = b
	O = c
	P = d
	Q = f
	R = aM
	S = 15
	goto c
r:
	if 0 <= h {
		goto O
	}
	a2 = 1
	a3 = u + a2
	an = g + a2
	a4 = 255
	if f&a4 == a4 {
		goto P
	}
	if d&65535 == 0 {
		goto Q
	}
	a7 = an
	a8 = d
	a9 = 16777216
	ba = 12
	goto g
q:
	aP = 253
	goto s
t:
	bg = 43
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bg)
	K = 1
	L = g
	N = b
	O = c
	P = d
	Q = 255
	R = 16777216
	S = 12
	goto c
u:
	K = A
	L = g
	N = b
	O = c
	P = d
	Q = f
	R = aR
	S = aS
	goto c
a:
	a6 = g + 1
	if a6 != w {
		e = v
		g = a6
		b = j
		A = o
		c = k
		d = l
		f = n
		u = aU
		goto o
	}
	goto N
h:
	v = e
	j = b
	k = c
	l = h
	n = 1
	o = ab
	goto a
O:
	aU = u + 1
	aV = f & 255
	switch aV {
	case 0:
		goto h
	case 1, 3, 4, 6:
		goto R
	case 2:
		goto S
	case 5:
		goto T
	case 7:
		goto U
	default:
	}
	if aV == 255 {
		goto h
	}
	v = e
	j = b
	k = c
	l = d
	n = f
	o = ab
	goto a
U:
	bj = d<<6 | h
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bj)
	a1 = c + 2
	if b == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	am = 0
	v = aU
	j = b + 4
	k = a1
	l = am
	n = am
	o = am
	goto a
T:
	bi = d<<2 | int32(uint32(h)>>4)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bi)
	if b != 0 {
		goto W
	}
	aZ = e
	a0 = 0
X:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(J)
	v = aZ
	j = a0
	k = c + 2
	l = h & 15
	n = 6
	o = 1
	goto a
S:
	bh = d<<4 | int32(uint32(h)>>2)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bh)
	if b != 0 {
		goto Y
	}
	aW = e
	aX = 0
Z:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(J)
	aY = 3
	v = aW
	j = aX
	k = c + 2
	l = h & aY
	n = aY
	o = 1
	goto a
R:
	v = e
	j = b
	k = c
	l = d&65535<<6 | h
	n = f + 1
	o = ab
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aW = u
	aX = b + 4
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aZ = u
	a0 = b + 4
	goto X
V:
	ac = 0
	v = e
	j = ac
	k = a1
	l = ac
	n = ac
	o = ac
	goto a
P:
	bk = 43
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	if b != 0 {
		goto aa
	}
	a5 = 0
ab:
	ap = a3
	aq = an
	ar = a5
	as = c + 2
	at = d
	au = 255
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = e - 1
	a5 = b + 4
	goto ab
Q:
	ap = a3
	aq = an
	ar = b
	as = c
	at = 0
	au = f
	goto e
w:
	bb = p
	goto x
y:
	bc = bb
	goto z
}
func Fn26256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, av, aw, F, b3, ax, ay, b4, az, aA, aB, aC, R, n, o, t int32
	var g, p, aD, S, u, aE, v, w, h, aF, aG, T, aH, aI, U, aJ int32
	var aK, x, G, H, I, b5, J, b6, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var V, b, e, f, k, q, r, y, z, K, j, L, W, aT, aU, aV int32
	var c, l, b7, aW, aX, aY, aZ, a0, a1, X, a2, a3, Y, a4, a5, N int32
	var a6, a7, b8, a8, a9, ba, bb, bc, Z, b9, bd, aa, be, bf, ab, ca int32
	var bg, cb, ac, cc, bh, ad, bi, bj, ae, cd, bk, bl, af, ce, bm, cf int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, ag, cg, bw, bx, ah, by, ai int32
	var bz, bA, O, ch, bB, bC, bD, bE, bF, bG, bH, bI, aj, ci, bJ, bK int32
	var ak, bL, al, bM, bN, P, cj, bO, bP, bQ, am, bR, an, Q, ck, bS int32
	var cl, bT, d, bU, A, B, cm, cn, bV, bW, ao, co, ap, cp, bX, aq int32
	var cq, ar, cr, as, bY, bZ, b0, b1, b2, at, au, C, s, D, E int32
	_ = b6
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if av != 0 {
		goto q
	}
	aw = 64
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+56))
	ay = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = b4 - az
	if ay < aA {
		goto s
	}
	aB = ay
t:
	if aB != 0 {
		goto u
	}
	aC = 0
v:
	R = aC
	n = az
	o = ax
	t = aA
	g = b3
	p = aw
e:
	if R == 0 {
		goto w
	}
	if uint32(g) < uint32(F) {
		goto x
	}
	C = n
	s = 0 - o
	D = g
	E = p
b:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0 - s&(s>>31)
	return
q:
	aw = av
	goto r
s:
	aB = ax
	goto t
u:
	aC = 1
	goto v
f:
	V = aN
	b = aO
	e = aP
	f = aQ
	k = aR
	q = aS
g:
	if V == 0 {
		goto y
	}
	c = e - q
	if uint32(e-55204) <= 4294924443 {
		l = e&-128 | 64
		goto c
	}
	if uint32(e) < 12448 {
		l = 12400
		goto c
	}
	if uint32(e-19968) < 20902 {
		l = 30481
		goto c
	}
	if 44031 < uint32(e) {
		l = 49617
		goto c
	}
	l = e&65408 | 64
c:
	if uint32(c - -64) <= 127 {
		goto z
	}
	if 21025 < uint32(c+10513) {
		goto h
	}
	if uint32(f) < 2 {
		goto h
	}
	if 0 <= c {
		goto A
	}
	X = 243
	a2 = -64 - c
	a3 = base.I32_div_u_s(a2, X)
	Y = a2 - a3*X
	if Y != 0 {
		goto B
	}
	a4 = 0
C:
	a5 = a4 - a3 + 80
	if Y == 0 {
		goto D
	}
	N = X - Y
	a6 = a5
E:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
	if N < 20 {
		a7 = N
		goto i
	}
	a8 = N + 13
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a8)
	a9 = 2
	at = b + a9
	au = f - a9
j:
	V = 0
	b = at
	f = au
	q = l
	goto g
w:
	aD = (F - g) >> 1
	if t < aD {
		goto G
	}
	S = aD
H:
	if S <= 0 {
		x = n
		G = o
		H = g
		I = p
		goto d
	}
	u = n
	aE = S + 1
	v = g
	w = p
I:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 12287 < uint32(h) {
		x = u
		G = h
		H = v
		I = w
		goto d
	}
	if uint32(h) <= 32 {
		goto J
	}
	aG = h - w
	if 127 < uint32(aG - -64) {
		x = u
		G = h
		H = v
		I = w
		goto d
	}
	T = h&16256 | 64
	aH = aG - 112
K:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aH)
	aI = v + 2
	U = 1
	aJ = u + U
	aK = aE - U
	if U < aK {
		u = aJ
		aE = aK
		v = aI
		w = T
		goto I
	}
	x = aJ
	G = h
	H = aI
	I = T
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = 0
	aO = x
	aP = G
	aQ = b5 - x
	aR = H
	aS = I
	goto f
G:
	S = t
	goto H
J:
	if h != 32 {
		goto L
	}
	aF = w
M:
	T = aF
	aH = h
	goto K
L:
	aF = 64
	goto M
x:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	b6 = base.B2i32(J&64512 == 56320)
	if J&64512 == 56320 {
		goto N
	}
	aL = o
O:
	if J&64512 == 56320 {
		goto P
	}
	aM = 0
Q:
	aN = 1
	aO = n
	aP = aL
	aQ = t
	aR = g + aM
	aS = p
	goto f
N:
	aL = J + o<<10 - 56613888
	goto O
P:
	aM = 2
	goto Q
R:
	V = 1
	b = r
	e = j
	f = y
	k = aV
	q = K
	goto g
S:
	R = 0
	n = aY
	o = e
	t = aX
	g = k
	p = l
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	C = bZ
	s = b0
	D = b1
	E = b2
	goto b
T:
	bZ = aU
	b0 = j
	b1 = W
	b2 = L
	goto k
y:
	if uint32(F) <= uint32(k) {
		C = b
		s = e
		D = k
		E = q
		goto b
	}
	if f <= 0 {
		bZ = b
		b0 = e
		b1 = k
		b2 = q
		goto k
	}
	r = b
	y = f
	z = k
	K = q
U:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if 32 < uint32(j) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(j)
	if j != 32 {
		goto W
	}
	L = K
X:
	W = z + 2
	if uint32(W) < uint32(F) {
		goto Y
	}
	C = r + 1
	s = j
	D = z + 2
	E = L
	goto b
V:
	aV = z + 2
	if j&64512 != 55296 {
		goto R
	}
	R = 1
	n = r
	o = j
	t = y
	g = aV
	p = K
	goto e
W:
	L = 64
	goto X
Y:
	aT = 1
	aU = r + aT
	if y < 2 {
		goto T
	}
	r = aU
	y = y - aT
	z = W
	K = L
	goto U
z:
	b7 = c - 112
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b7)
	aW = 1
	aX = f - aW
	aY = b + aW
	if e < 12288 {
		goto S
	}
	at = aY
	au = aX
	goto j
h:
	if -64 <= c {
		goto Z
	}
	if 4294956783 <= uint32(c) {
		goto aa
	}
	if 4294779636 <= uint32(c) {
		goto ab
	}
	bK = -187660 - c
	ak = 243
	bL = base.I32_div_u_s(bK, ak)
	al = bK - bL*ak
	bM = 0
	bN = bL + base.B2i32(al != bM)
	if al != 0 {
		goto ac
	}
	P = bM
ad:
	if 20 <= uint32(P) {
		goto ae
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[118]))))
	bO = cj
af:
	bP = 243
	bQ = base.I32_div_u_s(bN, bP)
	am = bN - bQ*bP
	if am != 0 {
		goto ag
	}
	bR = 0
ah:
	an = bR - bQ
	if am != 0 {
		goto ai
	}
	Q = 0
aj:
	if 20 <= uint32(Q) {
		goto ak
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(Q)+uint32(_consts[118]))))
	bS = ck
al:
	if -223 <= an {
		goto am
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[119]))))
	bT = cl
an:
	d = bO | bS<<8 | bT<<16 | 553648128
a:
	bU = d >> 24
	if 67108864 <= uint32(d) {
		goto ao
	}
	A = bU
ap:
	if A <= f {
		goto aq
	}
	bW = i + 76
	ao = A - f
	switch ao - 1 {
	case 0:
		bX = bW
		goto l
	case 1:
		ap = bW
		goto m
	case 2:
		goto ar
	default:
	}
as:
	*(*uint8)(unsafe.Add(a, uint32(i)+63)) = uint8(ao)
	aq = d >> (uint(ao<<3) % 32)
	switch f - 1 {
	case 0:
		as = b
		goto n
	case 1:
		ar = b
		goto o
	case 2:
		goto at
	default:
		bY = b
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	C = bY
	s = e
	D = k
	E = l
	goto b
i:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[118]))))
	a8 = b8
	goto F
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
	a7 = 0
	goto i
A:
	aZ = c + -64
	a0 = 243
	a1 = base.I32_div_s(base.I32_extend16_s(aZ), a0)
	N = base.I32_extend16_s(aZ - a1*a0)
	a6 = (a1 + 208) & 65535
	goto E
B:
	a4 = -1
	goto C
Z:
	if c <= 10512 {
		goto av
	}
	if uint32(c) <= 187659 {
		goto aw
	}
	ad = c - 187660
	bi = 243
	bj = base.I32_div_u_s(ad, bi)
	ae = ad - bj*bi
	if 20 <= uint32(ae) {
		goto ax
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(ae)+uint32(_consts[118]))))
	bk = cd
ay:
	bl = base.I32_div_u_s(ad, int32(59049))
	af = base.I32_rem_u_s(bj, int32(243))
	if 20 <= uint32(af) {
		goto az
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(af)+uint32(_consts[118]))))
	bm = ce
aA:
	if 1368640 <= uint32(c) {
		goto aB
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(bl)+uint32(_consts[118]))))
	bn = cf
aC:
	d = bk | bm<<8 | bn<<16 | -33554432
	goto a
av:
	ba = c + -64
	bb = 243
	bc = base.I32_div_s(base.I32_extend16_s(ba), bb)
	Z = base.I32_extend16_s(ba - bc*bb)
	if 20 <= Z {
		goto aD
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[118]))))
	bd = b9
aE:
	d = bd | (bc&65535<<8 + 53248) | 33554432
	goto a
aD:
	bd = Z + 13
	goto aE
aw:
	aa = c - 10513
	be = 243
	bf = base.I32_div_u_s(aa, be)
	ab = aa - bf*be
	if 20 <= uint32(ab) {
		goto aF
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(ab)+uint32(_consts[118]))))
	bg = ca
aG:
	cb = base.I32_div_u_s(aa, int32(59049))
	ac = base.I32_rem_u_s(bf&65535, int32(243))
	if 20 <= uint32(ac) {
		goto aH
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[118]))))
	bh = cc
aI:
	d = bg | (cb<<16 + 16449536) | bh<<8 | 50331648
	goto a
aF:
	bg = ab + 13
	goto aG
aH:
	bh = ac + 13
	goto aI
ax:
	bk = ae + 13
	goto ay
az:
	bm = af + 13
	goto aA
aB:
	bn = bl + 13
	goto aC
aa:
	bo = -64 - c
	bp = 65535
	bq = 243
	br = base.I32_div_u_s(bo&bp, bq)
	bs = bo - br*bq
	bt = bs & bp
	if bt != 0 {
		goto aJ
	}
	bu = 0
aK:
	if bt != 0 {
		goto aL
	}
	bv = 0
aM:
	ag = bv & 65535
	if 20 <= uint32(ag) {
		goto aN
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ag)+uint32(_consts[118]))))
	bw = cg
aO:
	d = bw | ((bu-br)<<8 + 20480) | 33554432
	goto a
aJ:
	bu = -1
	goto aK
aL:
	bv = 243 - bs
	goto aM
aN:
	bw = ag + 13
	goto aO
ab:
	bx = -10513 - c
	ah = 243
	by = base.I32_div_u_s(bx, ah)
	ai = bx - by*ah
	bz = 0
	bA = by + base.B2i32(ai != bz)
	if ai != 0 {
		goto aP
	}
	O = bz
aQ:
	if 20 <= uint32(O) {
		goto aR
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[118]))))
	bB = ch
aS:
	bC = 65535
	bD = 243
	bE = base.I32_div_u_s(bA&bC, bD)
	bF = bA - bE*bD
	bG = bF & bC
	if bG != 0 {
		goto aT
	}
	bH = 0
aU:
	if bG != 0 {
		goto aV
	}
	bI = 0
aW:
	aj = bI & 65535
	if 20 <= uint32(aj) {
		goto aX
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[118]))))
	bJ = ci
aY:
	d = bB | ((bH-bE)<<16 + 2424832) | bJ<<8 | 50331648
	goto a
aP:
	O = ah - ai
	goto aQ
aR:
	bB = O + 13
	goto aS
aT:
	bH = -1
	goto aU
aV:
	bI = 243 - bF
	goto aW
aX:
	bJ = aj + 13
	goto aY
ac:
	P = ak - al
	goto ad
ae:
	bO = P + 13
	goto af
ag:
	bR = -1
	goto ah
ai:
	Q = 243 - am
	goto aj
ak:
	bS = Q + 13
	goto al
am:
	bT = an + 256
	goto an
ao:
	A = 4
	goto ap
aq:
	switch A - 3 {
	case 0:
		B = b
		goto p
	case 1:
		goto aZ
	default:
		bV = b
	}
a0:
	at = bV
	au = f - A
	goto j
p:
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(d)
	cm = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(cm)
	cn = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cn)
	bV = B + 3
	goto a0
aZ:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bU)
	B = b + 1
	goto p
l:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(d)
	goto as
m:
	cp = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cp)
	bX = ap + 1
	goto l
ar:
	co = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(co)
	ap = i + 77
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(aq)
	bY = as + 1
	goto au
o:
	cr = int32(uint32(aq) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cr)
	as = ar + 1
	goto n
at:
	cq = int32(uint32(aq) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cq)
	ar = b + 1
	goto o
}
func Fn26980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aK, A, X, aL, d, Y, B, C, Z, D, aa, ab, k, aM, ac int32
	var t, E, F, ad, ae, af, l, u, G, g, H, b, I, v, ag, ah int32
	var n, w, J, K, L, h, N, x, aN, o, ai, aj, O, ak, aO, al int32
	var am, an, aP, aQ, P, y, aR, Q, R, ao, ap, aq, S, ar, aS, T int32
	var c, as, p, aT, U, V, at, f, au, aU, av, aw, q, aV, ax, z int32
	var ay, az, e, i, aA, W, aB, aC, aW, aX, r, aD, aE, j, aF, aG int32
	var aH, aI, aJ int32
	s = 0
	if l4 == s {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aK <= 0 {
		goto k
	}
	aJ = 0
l:
	return aJ
j:
	return 0
k:
	if l0 == 0 {
		goto d
	}
	if l1 < -1 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	if l3 == 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
e:
	if l1 == -1 {
		goto m
	}
	d = l1
n:
	if 2001 <= d {
		goto o
	}
	if d <= 0 {
		goto p
	}
	Y = d<<1 - 2
	B = d
	C = l0 + Y
	Z = l2 + Y
q:
	D = 2
	aa = Z - D
	ab = C - D
	k = B - 1
	if uint32(B) < uint32(D) {
		goto r
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aM&65535 != 45 {
		B = k
		C = ab
		Z = aa
		goto q
	}
r:
	ac = k + 1
	if ac < 2 {
		l = k
		u = s
		goto f
	}
	t = k
	E = ab
	F = aa
s:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 128 <= uint32(ad) {
		goto t
	}
	if t <= l3 {
		goto u
	}
v:
	ae = 1
	af = 2
	if uint32(ae) < uint32(t) {
		t = t - ae
		E = E - af
		F = F - af
		goto s
	}
	l = k
	u = ac
f:
	if u < d {
		goto w
	}
	j = l
x:
	if l4 == 0 {
		goto a
	}
	if j < 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aF {
		goto a
	}
	if j < l3 {
		goto y
	}
	if l3 == j {
		goto z
	}
	aH = 15
A:
	aI = aH
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aI
a:
	aJ = j
	goto l
m:
	A = 0
C:
	X = A + 2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+A))))
	if aL != 0 {
		A = X
		goto C
	}
	d = (X - 2) >> 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 31
	return 0
p:
	l = d
	u = s
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	return 0
u:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	goto v
w:
	G = 72
	g = l
	H = 128
	b = 1000000000
	I = u
	v = s
	ag = l
D:
	ah = 1
	n = ah
	w = 36
	J = v
	K = l0 + I<<(uint(ah)%32)
	L = I
E:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(h) <= 90 {
		goto F
	}
	if 122 < uint32(h) {
		goto g
	}
	N = h - 97
G:
	if 0 <= N {
		x = N
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	return 0
H:
	j = V
	goto x
I:
	am = o - v
	an = 0
	if v != 0 {
		goto J
	}
	aQ = base.I32_div_s(am, int32(700))
	P = aQ
K:
	y = ag + 1
	aR = base.I32_div_s(P, y)
	Q = P + aR
	if 456 <= Q {
		goto L
	}
	S = Q
	ar = an
M:
	aS = base.I32_div_s(S*36, S+38)
	T = base.I32_div_s(o, y)
	if H^2147483647 < T {
		goto N
	}
	c = T + H
	if base.B2i32(c <= 1114111)&base.B2i32(c&-2048 != 55296) == 0 {
		goto O
	}
	as = T * y
	p = o - as
	aT = base.B2i32(65535 < uint32(c))
	if 65535 < uint32(c) {
		goto P
	}
	U = 1
Q:
	V = U + g
	if l2 == 0 {
		r = b
		goto b
	}
	if l3 < V {
		r = b
		goto b
	}
	if p <= b {
		goto R
	}
	if p-b <= 0 {
		goto S
	}
	f = b
	au = o - as - b + 1
T:
	if f < g {
		goto U
	}
	if 0 <= g {
		e = f
		i = b
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l2+f<<1))))
	if av == 0 {
		e = f
		i = b
		goto c
	}
	aw = av
V:
	q = f + 1
	if aw&64512 != 55296 {
		z = q
		goto i
	}
	if q == g {
		z = q
		goto i
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l2+q<<1))))
	if aV&64512 == 56320 {
		goto W
	}
	ax = q
X:
	z = ax
i:
	ay = 1
	az = au - ay
	if ay < az {
		f = z
		au = az
		goto T
	}
	e = z
	i = b
c:
	if e < g {
		goto Y
	}
	if aT == 0 {
		goto Z
	}
aa:
	aC = l2 + e<<1
	aW = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(aW)
	aX = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aC+2))) = uint16(aX)
	r = i
b:
	aD = 1
	aE = L + aD
	if aE < d {
		G = ar + aS
		g = V
		H = c
		b = r
		I = aE
		v = p + aD
		ag = y
		goto D
	}
	goto H
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
h:
	aN = base.I32_div_s(J^2147483647, n)
	if aN < x {
		goto ac
	}
	o = n*x + J
	ai = w + (0 - G)
	if G+26 <= w {
		goto ad
	}
	aj = ai
ae:
	if ai <= 0 {
		goto af
	}
	O = aj
ag:
	if x < O {
		goto I
	}
	ak = 36 - O
	aO = base.I32_div_u_s(int32(2147483647), ak)
	if aO < n {
		goto ah
	}
	al = L + 1
	if al < d {
		n = n * ak
		w = w + 36
		J = o
		K = K + 2
		L = al
		goto E
	}
	goto ab
F:
	if !(uint32(h) <= 57) {
		N = h - 65
		goto G
	}
	if uint32(h) < 48 {
		goto g
	}
	x = h - 22
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
ad:
	aj = 26
	goto ae
af:
	O = 1
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
J:
	aP = base.I32_div_s(am, int32(2))
	P = aP
	goto K
L:
	R = Q
	ao = an
ai:
	ap = ao + 36
	aq = base.I32_div_u_s(R, int32(35))
	if 15959 < uint32(R) {
		R = aq
		ao = ap
		goto ai
	}
	S = aq
	ar = ap
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
P:
	U = 2
	goto Q
R:
	if 65535 < uint32(c) {
		goto aj
	}
	at = b + 1
ak:
	e = p
	i = at
	goto c
aj:
	at = p
	goto ak
S:
	e = b
	i = b
	goto c
U:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2+f<<1))))
	aw = aU
	goto V
W:
	ax = f + 2
	goto X
Z:
	*(*uint16)(unsafe.Add(a, uint32(l2+e<<1))) = uint16(c)
	r = i
	goto b
Y:
	aA = 1
	W = l2 + e<<(uint(aA)%32)
	aB = (g - e) << (uint(aA) % 32)
	if aB != 0 {
		goto al
	}
am:
	if 65535 < uint32(c) {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(c)
	r = i
	goto b
al:
	base.MemoryCopy(m, W+U<<1, W, aB)
	goto am
y:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+j<<1))) = uint16(aG)
	if aF == -124 {
		aI = aG
		goto B
	}
	goto a
z:
	aH = -124
	goto A
}
func Fn27430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aO, d, e, f, aP, g, h, i, aQ, j, k, l, aR, n, o int32
	var p, aS, q, r, s, aT, t, u, v, aU, w, x, y, aV, z, A int32
	var B, aW, C, D, b, E, aX, F, G, H, aY, I, J, K, aZ, L int32
	var N, O, a0, P, Q, R, a1, S, T, U, a2, V, W, X, a3, Y int32
	var Z, aa, a4, ab, ac, ad, a5, ae, af, ag, a6, ah, ai, aj, a7, ak int32
	var al, am, a8, an, ao, ap, a9, aq, ar, as, ba, at, au, av, bb, aw int32
	var ax, ay, bc, az, aA, aB, bd, aC, aD, aE, be, aF, aG, aH, bf, aI int32
	var aJ, aK, bg, aL, aM, aN, bh int32
	c = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	d = l0 + c
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 8
	aP = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	g = l0 + f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 12
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	j = l0 + i
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 16
	aR = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 20
	aS = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	q = l0 + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 24
	aT = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = l0 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = 28
	aU = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = l0 + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = 32
	aV = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	z = l0 + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = 36
	aW = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	C = l0 + B
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	b = 0 - l2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&(E^aX) ^ E
	*(*int32)(unsafe.Add(a, uint32(C))) = D ^ (D^aW)&b
	*(*int32)(unsafe.Add(a, uint32(z))) = A ^ (A^aV)&b
	*(*int32)(unsafe.Add(a, uint32(w))) = x ^ (x^aU)&b
	*(*int32)(unsafe.Add(a, uint32(t))) = u ^ (u^aT)&b
	*(*int32)(unsafe.Add(a, uint32(q))) = r ^ (r^aS)&b
	*(*int32)(unsafe.Add(a, uint32(n))) = o ^ (o^aR)&b
	*(*int32)(unsafe.Add(a, uint32(j))) = k ^ (k^aQ)&b
	*(*int32)(unsafe.Add(a, uint32(g))) = h ^ (h^aP)&b
	*(*int32)(unsafe.Add(a, uint32(d))) = e ^ (e^aO)&b
	F = 40
	G = l0 + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	I = 44
	J = l0 + I
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	L = 48
	N = l0 + L
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	P = 52
	Q = l0 + P
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	S = 56
	T = l0 + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	V = 60
	W = l0 + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	Y = -64
	Z = l0 - Y
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1-Y)))
	ab = 68
	ac = l0 + ab
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	ae = 72
	af = l0 + ae
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	ah = 76
	ai = l0 + ah
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = (aj^a7)&b ^ aj
	*(*int32)(unsafe.Add(a, uint32(af))) = ag ^ (ag^a6)&b
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad ^ (ad^a5)&b
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa ^ (aa^a4)&b
	*(*int32)(unsafe.Add(a, uint32(W))) = X ^ (X^a3)&b
	*(*int32)(unsafe.Add(a, uint32(T))) = U ^ (U^a2)&b
	*(*int32)(unsafe.Add(a, uint32(Q))) = R ^ (R^a1)&b
	*(*int32)(unsafe.Add(a, uint32(N))) = O ^ (O^a0)&b
	*(*int32)(unsafe.Add(a, uint32(J))) = K ^ (K^aZ)&b
	*(*int32)(unsafe.Add(a, uint32(G))) = H ^ (H^aY)&b
	ak = 80
	al = l0 + ak
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+ak)))
	an = 84
	ao = l0 + an
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	aq = 88
	ar = l0 + aq
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	at = 92
	au = l0 + at
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	aw = 96
	ax = l0 + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1+aw)))
	az = 100
	aA = l0 + az
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1+az)))
	aC = 104
	aD = l0 + aC
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = *(*int32)(unsafe.Add(a, uint32(l1+aC)))
	aF = 108
	aG = l0 + aF
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1+aF)))
	aI = 112
	aJ = l0 + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+aI)))
	aL = 116
	aM = l0 + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = (aN^bh)&b ^ aN
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK ^ (aK^bg)&b
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH ^ (aH^bf)&b
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE ^ (aE^be)&b
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB ^ (aB^bd)&b
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay ^ (ay^bc)&b
	*(*int32)(unsafe.Add(a, uint32(au))) = av ^ (av^bb)&b
	*(*int32)(unsafe.Add(a, uint32(ar))) = as ^ (as^ba)&b
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap ^ (ap^a9)&b
	*(*int32)(unsafe.Add(a, uint32(al))) = am ^ (am^a8)&b
	return
}
