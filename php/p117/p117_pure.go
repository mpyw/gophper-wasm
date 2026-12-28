//go:build !arm64 && !amd64

package p117

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p116"
	"math"
	"unsafe"
)

func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, c, H, k, l, n, o, p, g, I, q, J, K, r int32
	var L, s, t, h, u, i, N, j, O, P, v, Q, w, x, y, R int32
	var S, T, U, V, W, X, Y, Z, aa, d, z, A, ab, ac, B, ad int32
	var C, D, ae, af, ag, ah, f, ai, aj, E, ak int32
	var e int64
	_ = O
	F = m.G0
	b = F - 176
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if G != 0 {
		goto d
	}
	c = Fn11842(m, b+116, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c != 0 {
		goto h
	}
	s = k
	t = 0
i:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto j
	}
	j = c
k:
	O = Fn11736(m, 25526240, j, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = j
	x = v
	y = Q
l:
	if c != 0 {
		goto m
	}
n:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = w
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if U != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	switch l0 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 16
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
d:
	m.G0 = b + 176
	return
a:
	return
h:
	l = c - 1
	n = k + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 10 {
		goto c
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(p)
	if l == p {
		goto c
	}
	g = c - 2
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = I + g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J != 10 {
		goto c
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(K)
	r = g - 1
	if r != -1 {
		g = r
		goto t
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s = L
	t = base.B2i32(o == 10)
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = u + c
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i) < uint32(N) {
		w = i
		x = h
		y = u
		goto l
	}
	j = i
	goto k
m:
	base.MemoryCopy(m, x+y+16, s, c)
	goto n
o:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	W = Fn12622(m, V+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn11514(m, Y, b+120)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	if l1 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if C == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 16
	Fn8924(m, 0, 8, 8961045, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
p:
	if l1 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 16
	Fn8924(m, 0, 2, 8961045, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + B
	Fn8924(m, 0, 2, 8580213, b+B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 16
	Fn8924(m, 0, 2, 8961068, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 16
	Fn8924(m, 0, 2, 8580213, b - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d + 16
	Fn8924(m, 0, 8, 8961068, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto g
	}
	Fn9438(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	goto s
}
func Fn446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, aj, b, ak, al, am, an, F, ao, p, ap, aq, q, ar, as, G int32
	var at, au, g, av, H, aw, c, ax, I, ay, J, K, az, k, L, aA int32
	var r, aB, aC, N, aD, w, aE, O, aF, aG, aH, aI, aJ, aK, P, aL int32
	var Q, aM, aN, x, aO, R, aP, y, aQ, aR, aS, aT, aU, S, aV, z int32
	var aW, s, h, aX, i, aY, o, aZ, T, a0, a1, a2, a3, a4, t, A int32
	var a5, a6, l, u, B, U, V, W, X, a7, a8, C, a9, ba, Y, Z int32
	var aa, bb, d, v, ab, bc, bd, ac, be, ad, ae, af, bf, bg, bh, D int32
	var bi, E, bj, bk, n, bl, ag, bm, bn, ah, bo, bp, bq, ai, e, f int32
	var br, bs, bt int32
	_, _, _ = a2, a6, bb
	j = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	am = Fn9560(m, ak, 8701593, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F < 0 {
		goto h
	}
	p = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = Fn526(m, ap, p, aq, F, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = Fn540(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	c = Fn14131(m, 23329032)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI = Fn14081(m, aG, O, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto d
	}
	Fn441(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = 0
	Fn8924(m, P, 2, 8997400, P)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = c
	f = g
b:
	Fn541(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15598(m, q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Fn14205(m, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
h:
	Fn9533(m, 2, 8750171, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
i:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	if as != 0 {
		e = p
		f = j
		goto b
	}
	G = 0
	Fn8924(m, G, 2, 8408963, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = p
	f = j
	goto b
j:
	H = 0
	Fn8924(m, H, 2, 8695923, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = p
	f = 0
	goto b
k:
	I = Fn14949(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
m:
	w = 0
	Fn8924(m, w, 2, 9128649, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = w
	f = g
	goto b
l:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J == 0 {
		goto n
	}
	k = J
o:
	L = I
p:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+64))
	r = base.I32_rem_s(aA+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = r
	aB = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if aB == r {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(k+r<<2))) = L
	N = Fn14949(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto p
	}
	goto m
n:
	K = Fn9514(m, 1, 72)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = K
	k = K
	goto o
q:
	aC = base.I32_rem_s(base.I32_extend8_s(r+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = aC
	goto r
d:
	if c == 0 {
		x = j
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == 0 {
		x = j
		goto e
	}
	aM = Fn17004(m, Q, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = aM
e:
	if x == 0 {
		goto s
	}
	y = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = Fn14581(m, 23328960, c+4, y, aQ, aR, q, g, y, y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto t
	}
	z = 0
	aW = m.G0
	s = aW - 16
	m.G0 = s
	h = Fn14204(m, c, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if h <= 0 {
		n = z
		goto f
	}
	i = Fn15838(m, h, 8982011, 63)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	o = Fn15743(m, h, 2, 8982011, 64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if o != 0 {
		goto u
	}
	T = 0
v:
	if T == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	a2 = Fn14204(m, c, s+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	A = 23375088
	a5 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	a6 = base.I32_div_s(a5, int32(4))
	if h < 3 {
		goto x
	}
	l = o
	u = 0
y:
	B = i + u
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	V = 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B+V))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(a8)
	C = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A+X<<(uint(C)%32)&48+int32(uint32(U)>>(uint(C)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(A+U<<(uint(V)%32)&60+int32(uint32(W)>>6)))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(ba)
	Y = l + C
	Z = u + 3
	if u+5 < h {
		l = Y
		u = Z
		goto y
	}
	aa = 3
	bb = base.I32_rem_u_s(h-aa, aa)
	d = Y
	v = Z
z:
	switch v ^ -1 + h {
	case 0:
		goto A
	case 1:
		goto B
	default:
		E = d
	}
g:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bj)
	m.G0 = t + 16
	Fn15841(m, i, 8982011, 73)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = o
f:
	m.G0 = s + 16
	if n == 0 {
		goto C
	}
	bn = Fn27955(m, n)
	a = m.M
	ah = Fn11778(m, 9155371, 6, n, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15841(m, n, 8980901, 1049)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bq&64 != 0 {
		goto D
	}
	ai = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	e = c
	f = g
	goto b
s:
	Fn441(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = 0
	Fn8924(m, R, 2, 8410212, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = c
	f = g
	goto b
t:
	Fn441(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = 0
	Fn8924(m, S, 2, 8696010, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = c
	f = g
	goto b
u:
	T = i
	goto v
w:
	Fn15841(m, i, 8982011, 66)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15841(m, o, 8982011, 67)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = z
	goto f
x:
	d = o
	v = 0
	goto z
B:
	ad = i + v
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bf = 61
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ae<<2&60)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bh)
	D = 4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(A+af<<(uint(D)%32)&48+int32(uint32(ae)>>(uint(D)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bi)
	E = d + D
	goto g
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+v))))
	bc = 15677
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bd)
	ac = 4
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ab<<(uint(ac)%32)&48)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(be)
	E = d + ac
	goto g
C:
	Fn441(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = 0
	Fn8924(m, ag, 2, 9128676, ag)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = c
	f = g
	goto b
D:
	ai = 6
	goto E
}
func Fn490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, N, b, O, P, Q, R, s, q, S, T, t, U, d, V, W int32
	var X, r, u, Y, Z, j, aa, v, ab, ac, ad, g, ae, af, ag, ah int32
	var e, w, ai, x, y, aj, h, z, ak, o, al, am, A, B, an, C int32
	var c, ao, D, ap, aq, ar, as, E, at, F, au, G, av, H, I, aw int32
	var i, J, ax, p, ay, az, K, L, aA, aB, aC, aD, k, aE, aF, aG int32
	var l, n, aH, aI, aJ int32
	f = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 76
	P = Fn9560(m, O, 9287484, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = 0
	q = Fn526(m, R, 1, s, s, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	d = Fn15648(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	W = Fn14979(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = Fn16395(m, d, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		e = f
		goto b
	}
	if r == 0 {
		g = f
		goto f
	}
	j = Fn539(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	if u != 4 {
		g = j
		goto f
	}
	ac = Fn16397(m, d, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		e = j
		goto b
	}
	g = j
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = Fn14984(m, d, 0, b+48, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto j
	}
	e = g
b:
	w = Fn14949(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if x == 0 {
		goto l
	}
	h = x
m:
	z = w
n:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+64))
	o = base.I32_rem_s(ak+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = o
	al = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if al == o {
		goto o
	}
p:
	A = 2
	*(*int32)(unsafe.Add(a, uint32(h+o<<(uint(A)%32)))) = z
	B = Fn14949(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if B != 0 {
		z = B
		goto n
	}
	l = A
	n = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	Fn541(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15645(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15598(m, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
a:
	return
h:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	if T == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
q:
	t = 0
	Fn8924(m, t, 2, 8410039, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = Fn9485(m, C&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	D = c + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = Fn14984(m, d, D, b+48, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aE != 0 {
		goto t
	}
	Fn11797(m, k+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
g:
	l = 3
	n = g
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	v = 0
	Fn8924(m, v, 2, 8572858, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = v
	goto b
k:
	l = 2
	n = e
	goto c
l:
	y = Fn9514(m, 1, 72)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = y
	h = y
	goto m
o:
	am = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = am
	goto p
s:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E&64 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	F = at - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto u
	}
	Fn9438(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	G = Fn14949(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if H == 0 {
		goto w
	}
	i = H
x:
	J = G
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+64))
	p = base.I32_rem_s(ax+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = p
	ay = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ay == p {
		goto z
	}
A:
	K = 2
	*(*int32)(unsafe.Add(a, uint32(i+p<<(uint(K)%32)))) = J
	L = Fn14949(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if L != 0 {
		J = L
		goto y
	}
	l = K
	n = g
	goto c
u:
	Fn27978(m, c)
	a = m.M
	goto d
v:
	l = 2
	n = g
	goto c
w:
	I = Fn9514(m, 1, 72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = I
	i = I
	goto x
z:
	az = base.I32_rem_s(base.I32_extend8_s(p+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = az
	goto A
t:
	Fn9637(m, k, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, aV, b, l, d, aW, P, Q, n, aX, aY, aZ, R, S, T, a0 int32
	var a1, U, o, a2, a3, a4, V, W, X, a5, a6, Y, a7, a8, a9, s int32
	var c, Z, ba, aa, ab, bb, bc, bd, ac, be, ad, ae, t, af, u, g int32
	var h, v, bf, bg, ag, ah, ai, p, q, bh, bi, bj, w, aj, bk, bl int32
	var i, ak, bm, x, al, am, an, y, z, ao, bn, ap, bo, aq, A, ar int32
	var B, as, bp, at, au, av, aw, C, D, ax, bq, ay, br, az, E, aA int32
	var F, aB, bs, bt, aC, bu, G, bv, bw, bx, by, aD, aE, bz, bA, bB int32
	var H, bC, aF, aG, bD, I, aH, bE, f, bF, bG, bH, bI, aI, bJ, aJ int32
	var J, K, bK, aK, L, bL, bM, aL, bN, N, aM, aN, aO, bO, aP, bP int32
	var O, bQ, bR, bS, r, aQ, aR, bT, j, bU, bV, aS, bW, aT, bX, aU int32
	var e int32
	_, _ = bG, bL
	k = 0
	aV = m.G0
	b = aV - 544
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if d != 0 {
		goto p
	}
	c = base.B2i32(l1 <= 0)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	switch c - 2 {
	case 0, 1:
		goto q
	default:
	case 3:
		goto r
	case 4:
		e = k
		goto c
	}
s:
	H = Fn14949(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if H < 0 {
		goto t
	}
	aF = 8388607
u:
	if aF&H != 193 {
		goto v
	}
	aT = 0
	Fn9216(m, l0, aT, 2, 1, 60, 9234837, aT)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
d:
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aU
	e = aU
c:
	m.G0 = b + 544
	return e
p:
	if 0 < l1 {
		s = k
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+124))
	switch P - 1 {
	case 0:
		s = P
		goto f
	case 1:
		goto g
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if Q == 3 {
		goto x
	}
	U = Q
y:
	if U == 2 {
		goto z
	}
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Y = a6 - 4
	if uint32(Y) < 5 {
		goto B
	}
j:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if a7&2 == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if a8 != 0 {
		goto g
	}
	c = 6
	goto b
f:
	c = s
	goto b
w:
	c = 1
	goto b
B:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[10]))))
	s = a9
	goto f
g:
	c = 5
	goto b
x:
	n = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aX = Fn14235(m, n, 1)
	a = m.M
	if aX != 0 {
		goto C
	}
	aY = Fn14235(m, n, 2)
	a = m.M
	if aY != 0 {
		goto D
	}
	aZ = Fn14235(m, n, 4)
	a = m.M
	if aZ != 0 {
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	U = a1
	goto y
C:
	c = 2
	goto b
D:
	c = 3
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if R == 3 {
		goto F
	}
	S = 5
G:
	if R == 2 {
		goto H
	}
	T = S
I:
	c = T
	goto b
F:
	S = 8
	goto G
H:
	T = 7
	goto I
z:
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a2 = Fn14235(m, o, 2)
	a = m.M
	if a2 != 0 {
		goto J
	}
	a3 = Fn14235(m, o, 1)
	a = m.M
	if a3 != 0 {
		goto K
	}
	a4 = Fn14235(m, o, 4)
	a = m.M
	if a4 != 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5 != 0 {
		goto j
	}
	goto A
J:
	c = 3
	goto b
K:
	c = 2
	goto b
L:
	V = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if V == 3 {
		goto M
	}
	W = 5
N:
	if V == 2 {
		goto O
	}
	X = W
P:
	c = X
	goto b
M:
	W = 8
	goto N
O:
	X = 7
	goto P
r:
	bb = Fn14951(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto s
	}
	if l1 == 0 {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = 0
	aE = Fn8972(m, by, aD, aD)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn9216(m, l0, 0, 2, 1, 60, 8577497, b+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn9438(m, aE)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = k
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[9])) = 6
	Z = 1
	if l2 != 0 {
		e = Z
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ba != 0 {
		e = Z
		goto c
	}
	aa = 2
	if c == aa {
		goto R
	}
	ab = aa
S:
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = ab
	e = 0
	goto c
R:
	ab = 1
	goto S
a:
	return 0
Q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bd != 7 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ac == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+20))
	ae = 9063477
	t = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if af == t {
		p = ae
		q = t
		goto h
	}
	u = ad + 1
	g = ae
	h = af
T:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 0 {
		goto U
	}
	if h == v {
		goto k
	}
	bf = Fn27806(m, h)
	a = m.M
	bg = Fn27806(m, v)
	a = m.M
	if bf == bg {
		goto k
	}
	p = g
	q = h
h:
	bh = Fn27806(m, q)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bj = Fn27806(m, bi)
	a = m.M
	if bh-bj != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aj == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i = bl
	ak = aj
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bm == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if al == 21 {
		goto W
	}
	at = x
	au = al
X:
	if au != 12 {
		goto l
	}
	av = at + 16
	aw = 9212642
	if av == aw {
		goto Y
	}
	C = av
	D = aw
	ax = 12
Z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[11]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[11]))))
	if ay == az {
		goto aa
	}
	F = ay - az
m:
	if F == 0 {
		goto i
	}
l:
	aB = ak - 1
	if aB != 0 {
		i = i + (bk<<1&8 ^ 24)
		ak = aB
		goto V
	}
e:
	bs = Fn14949(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto i
	}
	aC = 0
	Fn9216(m, l0, aC, 2, 1, 60, 8590366, aC)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if G == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if bv != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = 3
n:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bx = bw | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bx)
	e = k
	goto c
ab:
	p = ah
	q = t
	goto h
U:
	p = g
	q = h
	goto h
k:
	ag = 1
	ah = g + ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ai != 0 {
		u = u + ag
		g = ah
		h = ai
		goto T
	}
	goto ab
W:
	am = x + 16
	an = 9044509
	if am == an {
		goto ac
	}
	y = am
	z = an
	ao = 21
ad:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[11]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[11]))))
	if ap == aq {
		goto ae
	}
	B = ap - aq
o:
	if B == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = as
	au = bp
	goto X
ac:
	B = 0
	goto o
af:
	B = 0
	goto o
ae:
	A = 1
	ar = ao - A
	if ar != 0 {
		y = y + A
		z = z + A
		ao = ar
		goto ad
	}
	goto af
Y:
	F = 0
	goto m
ag:
	F = 0
	goto m
aa:
	E = 1
	aA = ax - E
	if aA != 0 {
		C = C + E
		D = D + E
		ax = aA
		goto Z
	}
	goto ag
t:
	aF = 2147483647
	goto u
v:
	aG = H
ah:
	Fn14955(m, aG, b+32, 512)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f = bE + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bF) <= uint32(f) {
		goto aj
	}
	aI = I
ak:
	bJ = 10
	*(*uint8)(unsafe.Add(a, uint32(aI+f+15))) = uint8(bJ)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = f
	J = Fn27955(m, b+32)
	a = m.M
	K = f + J
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(K) < uint32(bK) {
		N = J
		aM = K
		aN = f
		aO = aJ
		goto al
	}
	aK = J
	L = K
am:
	bL = Fn11736(m, b+24, L, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = aK
	aM = L
	aN = bN
	aO = aL
al:
	if N != 0 {
		goto an
	}
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aM
	aP = Fn14949(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aP != 0 {
		aG = aP
		goto ah
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		goto ap
	}
	r = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if r != 0 {
		goto ar
	}
	aQ = 9355702
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if r != 0 {
		goto at
	}
	aR = 9355702
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9216(m, l0, 0, 2, 1, 60, 8559461, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bU&64 != 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = bV - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto d
	}
	Fn9438(m, j)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto d
ai:
	aH = Fn27955(m, b+32)
	a = m.M
	aK = aH
	L = aH
	goto am
aj:
	bG = Fn11736(m, b+24, f, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = bI
	goto ak
an:
	base.MemoryCopy(m, aN+aO+16, b+32, N)
	goto ao
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(O+bQ)+16)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = bS
	goto aq
ar:
	aQ = 9336983
	goto as
at:
	aR = r + 16
	goto au
}
func Fn1734(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var k, T, b, U, l, n, i, j, v, V, W, w, o, p, x, y int32
	var z, h, A, q, r, X, Y, B, C, s, c, D, E, F, f, G int32
	var d, g, e, H, I, J, Z, K, L, aa, ab int32
	var N, O, ac, P, ad, ae, af, ag, ah, t, ai, Q, R, S, aj, ak int64
	var al, am, an, ao, ap, u int64
	k = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	N = 10000000
	O = base.I64_div_s(l1, N)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_wrap_i64(l1-O*N) * 100
	ac = base.I64_div_s(l1, int64(600000000))
	P = 60
	ad = base.I64_rem_s(ac, P)
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(ad)
	ae = base.I64_rem_s(O, P)
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ae)
	af = base.I64_div_s(l1, int64(36000000000))
	U = base.I32_rem_s(base.I32_wrap_i64(af), int32(24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	ag = base.I64_div_s(l1, int64(315360000000000))
	if l1 <= 2648708639999999999 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
f:
	m.G0 = b + 48
	return
d:
	l = base.I32_wrap_i64(ag)
	ah = base.I64_div_s(l1, int64(864000000000))
	if 315360000000000 <= l1 {
		goto g
	}
	z = k
h:
	h = base.I32_wrap_i64(ah) - z + 1
	if h <= 30 {
		goto i
	}
	A = 0
	q = h - 31
	r = l + 1601
	X = base.I32_rem_s(r, int32(400))
	if X != 0 {
		goto j
	}
	B = 1
k:
	C = base.B2i32(r&3 == A) & B
	if C != 0 {
		goto l
	}
	s = 28
m:
	if uint32(s) <= uint32(q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if h == 31 {
		d = A
		goto a
	}
b:
	if C != 0 {
		goto o
	}
	F = -59
p:
	f = F + h
	if f <= 0 {
		d = 1
		goto a
	}
	if uint32(f) < 32 {
		goto q
	}
	if uint32(f) < 62 {
		goto r
	}
	if uint32(f) < 93 {
		goto s
	}
	if uint32(f) < 123 {
		goto t
	}
	if uint32(f) < 154 {
		goto u
	}
	if uint32(f) < 185 {
		goto v
	}
	if uint32(f) < 215 {
		goto w
	}
	if uint32(f) < 246 {
		goto x
	}
	if uint32(f) < 276 {
		goto y
	}
	if uint32(f) < 307 {
		goto z
	}
	G = 12
A:
	d = G
a:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24630824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l - 299
	g = m.G0
	e = g + -64
	m.G0 = e
	ai = Fn27787(m, b)
	a = m.M
	H = g + -16
	I = g + -12
	J = g + -8
	Fn27785(m, H, I, g+-52, J)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+52))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if L != aa {
		goto B
	}
	Q = t
C:
	if 0 <= L {
		goto D
	}
	R = 0
E:
	S = ai - (R + base.I64_extend_i32_s(K))
	Fn27785(m, H, I, g+-52, J)
	a = m.M
	aj = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	ab = Fn27782(m, S+aj, g+-48)
	a = m.M
	if 0 <= ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 61
	u = -1
G:
	m.G0 = e - -64
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	if u != -1 {
		goto f
	}
	goto e
g:
	n = k
	i = 1601
	j = -1601
	v = k
H:
	V = base.I32_div_u_s(i, int32(100))
	W = base.I32_div_u_s(i, int32(400))
	if (n+1601)&3 != 0 {
		o = 365
		goto c
	}
	if j+V*100 != 0 {
		o = 366
		goto c
	}
	if j+W*400 != 0 {
		goto I
	}
	w = 366
J:
	o = w
c:
	p = 1
	x = o + v
	y = n + p
	if l != y {
		n = y
		i = i + p
		j = j - p
		v = x
		goto H
	}
	z = x
	goto h
I:
	w = 365
	goto J
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 0
	goto a
j:
	Y = base.I32_rem_s(r, int32(100))
	B = base.B2i32(Y != 0)
	goto k
l:
	s = 29
	goto m
n:
	c = q - s
	if 31 <= uint32(c) {
		goto K
	}
	E = c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto b
K:
	if uint32(c) < 61 {
		goto M
	}
	if uint32(c) < 92 {
		goto N
	}
	if uint32(c) < 122 {
		goto O
	}
	if uint32(c) < 153 {
		goto P
	}
	if uint32(c) < 184 {
		goto Q
	}
	if uint32(c) < 214 {
		goto R
	}
	if uint32(c) < 245 {
		goto S
	}
	if uint32(c) < 275 {
		goto T
	}
	if uint32(c) < 306 {
		goto U
	}
	D = -306
V:
	E = D + c
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 31
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 61
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 92
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 122
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 153
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 184
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 214
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - 245
	goto b
U:
	D = -275
	goto V
o:
	F = -60
	goto p
q:
	d = 2
	goto a
r:
	d = 3
	goto a
s:
	d = 4
	goto a
t:
	d = 5
	goto a
u:
	d = 6
	goto a
v:
	d = 7
	goto a
w:
	d = 8
	goto a
x:
	d = 9
	goto a
y:
	d = 10
	goto a
z:
	G = 11
	goto A
B:
	Q = base.I64_extend_i32_s(Z - K)
	goto C
D:
	R = Q
	goto E
F:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	u = S
	goto G
}
func Fn2172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, J, x, y, z, K, d, A, k, L, B, l, e, n, C int32
	var o, f, N, p, D, q, g, O, r, h, E, s, P, t, i, F int32
	var u, Q, v, G, R, H, I, S, T, c, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var j, aG, aH, aI, aJ, aK int64
	w = m.G0
	b = w + -64
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if J != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		y = *(*int32)(unsafe.Add(a, uint32(l1)+73))
		z = x + y
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = z
		K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+77))
		A = base.B2i32(uint32(z) < uint32(x))
		k = K + (d + A)
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k
		L = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		if k == d {
			B = A
		} else {
			B = 0
		}
		if uint32(k) < uint32(d) {
			l = 1
		} else {
			l = B
		}
		e = *(*int32)(unsafe.Add(a, uint32(l1)+81))
		n = L + (l + e)
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = n
		if e == n {
			C = l
		} else {
			C = 0
		}
		if uint32(n) < uint32(e) {
			o = 1
		} else {
			o = C
		}
		f = *(*int32)(unsafe.Add(a, uint32(l1)+85))
		N = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		p = o + (f + N)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = p
		if f == p {
			D = o
		} else {
			D = 0
		}
		if uint32(p) < uint32(f) {
			q = 1
		} else {
			q = D
		}
		g = *(*int32)(unsafe.Add(a, uint32(l1)+89))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		r = q + (g + O)
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+93))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
		if g == r {
			E = q
		} else {
			E = 0
		}
		if uint32(r) < uint32(g) {
			s = 1
		} else {
			s = E
		}
		P = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		t = s + (h + P)
		*(*int32)(unsafe.Add(a, uint32(l1)+52)) = t
		i = *(*int32)(unsafe.Add(a, uint32(l1)+97))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
		if t == h {
			F = s
		} else {
			F = 0
		}
		if uint32(t) < uint32(h) {
			u = 1
		} else {
			u = F
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		v = u + (i + Q)
		*(*int32)(unsafe.Add(a, uint32(l1)+56)) = v
		G = *(*int32)(unsafe.Add(a, uint32(l1)+101))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
		R = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		if i == v {
			H = u
		} else {
			H = 0
		}
		if uint32(v) < uint32(i) {
			I = 1
		} else {
			I = H
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+60)) = G + R + I
		Fn2171(m, l1, w+-32)
		a = m.M
	} else {
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn2171(m, l1, b)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn2171(m, l1, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 8
	U = int32(uint32(T) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(U)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = int32(uint32(Y) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(uint32(ad) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ae)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = int32(uint32(ai) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = int32(uint32(an) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = int32(uint32(as) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(at)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = int32(uint32(ax) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = int32(uint32(aC) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aF)
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = b - -64
	return
}
func Fn2643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, ag, b, ah, E, ai, k, aj, f, d, F, v, l, ak, G, al int32
	var w, x, H, I, J, n, K, o, L, am, an, N, ao, O, ap, aq int32
	var ar, as, at, au, P, p, e, y, z, Q, R, av, aw, S, T, h int32
	var ax, ay, az, aA, U, V, W, aB, A, aC, q, aD, aE, r, B, aF int32
	var aG, aH, s, aI, aJ, aK, aL, aM, X, aN, Y, aO, aP, aQ, aR, aS int32
	var aT, Z, aU, i, aV, aW, aa, aX, c, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, t, a7, ab, ac, a8, a9, C, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, g, bj, ad, bk, bl, bm int32
	var u, ae, af, D float64
	_, _, _ = ay, aI, aZ
	j = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	Fn2371(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto k
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto l
	}
	N = F
m:
	if N&255 == 6 {
		goto n
	}
	O = Fn9542(m, f, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	if aq == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9525(m, 5, 1, at+16, 0, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
k:
	Fn9524(m, 1, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	y = 0
	if E == 1 {
		h = y
		goto f
	}
	z = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 6 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if S == 0 {
		h = y
		goto f
	}
	T = S
q:
	h = T + 16
f:
	if e == 0 {
		r = p
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = Fn9569(m, b+80, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aA&64 != 0 {
		goto r
	}
	U = 262
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)+188))
	A = 0
	Fn10032(m, aB, V, W, A, 1, b - -64, A, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if aD == 0 {
		r = q
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aE | 256
	g = q
t:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl&-1008 != 0 {
		goto b
	}
	Fn11207(m, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
h:
	p = 0
	e = P
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		p = v
		e = j
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if l == d {
		p = v
		e = j
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ak&1 != 0 {
		goto v
	}
	J = l
w:
	n = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(n == d)
	if n == d {
		o = K
		goto g
	}
	if n != 0 {
		J = n
		goto w
	}
	o = K
g:
	L = o
x:
	if L != 0 {
		goto y
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	N = an
	goto m
v:
	G = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if G == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+288))
	w = al
	x = G - 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	I = base.B2i32(H == d)
	if H == d {
		o = I
		goto g
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto A
	}
	o = I
	goto g
z:
	L = 0
	goto x
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	p = am
	e = j
	goto d
n:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	P = ao
	goto h
o:
	Fn9525(m, 9, 1, 0, 34, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	if Q == 1 {
		h = y
		goto f
	}
	R = Fn9542(m, z, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if R != 0 {
		T = R
		goto q
	}
	Fn9525(m, 9, 2, 0, 5, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
i:
	B = r - 8
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	s = 0
	aI = Fn11432(m, r, aH, s, 8627230, 12, b+48, s, s, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aK != 4 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+212))
	if aN == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X)+216))
	Z = Fn2439(m, aT, B, 1, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	i = Z
E:
	if h != 0 {
		goto F
	}
	aV = Fn2382(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = aV
G:
	Fn25538(m, b+8, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = Fn22807(m, i, b+8, b+44)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn25523(m, b+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if c == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	u = base.F64_mul(base.F64_convert_i32_s(a6), float64(1000))
	t = b + 44
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a7 <= 0 {
		goto I
	}
e:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < bc {
		goto J
	}
	Fn2592(m, l1, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	g = r
	goto t
r:
	U = 6
	goto s
B:
	Fn2376(m, 1, 8904974)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
C:
	Fn2376(m, 1, 8926801)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
D:
	Y = Fn24693(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = aR
	goto E
F:
	aa = h
	goto G
H:
	if i != 0 {
		goto K
	}
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2376(m, a4, 8490819)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.T0[a2].(func(*base.Module, int32))(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
I:
	ae = float64(1.838821689216e+17)
	if base.F64_gt(u, ae) != 0 {
		goto N
	}
	af = float64(-1.84303902528e+17)
	if base.F64_lt(u, af) != 0 {
		goto O
	}
	a8 = Fn25718(m, u)
	a = m.M
	if a8 != 0 {
		goto M
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	D = u
	C = a9
j:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = D
	ba = C&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ba)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(bb)
	goto e
N:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if ab&16 != 0 {
		D = ae
		C = ab
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
O:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if ac&16 != 0 {
		D = af
		C = ac
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
J:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.T0[be].(func(*base.Module, int32))(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2376(m, bg, 9255169)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
u:
	Fn11591(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, V, D, k, n, E, i, W, F, G, o, p, X, H, I, q int32
	var r, Y, J, s, t, u, Z, K, L, v, w, aa, N, e, c, ab int32
	var x, y, ac, O, g, h, ad, ae, f, b, P, Q, z, R, l, af int32
	var d, ag, ah, ai, aj, S, T, ak, al, am, A, B, an, ao, ap, aq int32
	var j, ar, U, as int32
	C = 0
	V = base.B2i32(uint32(l1) < uint32(l2))
	if V == C {
		g = l1
		h = C
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[15]))))
	if k == 255 {
		goto f
	}
	n = l1 + 1
	E = l2 - l1
	if uint32(E) <= uint32(l2) {
		goto g
	}
	i = 0
h:
	if i == 1 {
		goto i
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))))
	if F == 255 {
		goto j
	}
	G = 2
	o = l1 + G
	p = k<<4 | F
	if i == G {
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[15]))))
	if H == 255 {
		e = p
		c = o
		goto c
	}
	I = 3
	q = l1 + I
	r = p<<4 | H
	if i == I {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[15]))))
	if J == 255 {
		e = r
		c = q
		goto c
	}
	s = 4
	t = l1 + s
	u = r<<(uint(s)%32) | J
	if i == s {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))))
	if K == 255 {
		e = u
		c = t
		goto c
	}
	L = 5
	v = l1 + L
	w = u<<4 | K
	if i == L {
		goto n
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[15]))))
	if N == 255 {
		e = w
		c = v
		goto c
	}
	e = w<<4 | N
	c = l1 + 6
c:
	if uint32(l2) <= uint32(c) {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = ab - 9
	if 23 < uint32(x) {
		goto p
	}
	if int32(1)<<(uint(x)%32)&8388619 == 0 {
		goto q
	}
	f = c + 1
	b = e
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P-Q <= 5 {
		goto r
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(b&2095104 != 55296)&base.B2i32(4293853185 <= uint32(b-1114112)) == 0 {
		goto t
	}
	if uint32(b) <= 127 {
		goto u
	}
	if uint32(b) <= 2047 {
		goto v
	}
	if uint32(b) <= 65535 {
		goto w
	}
	A = 63
	B = 128
	an = b&A | B
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(an)
	ao = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	ap = int32(uint32(b)>>6)&A | B
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ap)
	aq = int32(uint32(b)>>12)&A | B
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aq)
	j = 4
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = j + ar
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(as)
	return f
b:
	if uint32(l1) < uint32(l2) {
		f = g
		b = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, ad, g, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	f = g
	b = h
	goto a
f:
	f = l1 + 1
	b = D
	goto a
g:
	i = E
	goto h
i:
	g = n
	h = k
	goto b
j:
	e = k
	c = n
	goto c
k:
	g = o
	h = p
	goto b
l:
	g = q
	h = r
	goto b
m:
	g = t
	h = u
	goto b
n:
	g = v
	h = w
	goto b
o:
	f = c
	b = e
	goto a
p:
	f = c
	b = e
	goto a
q:
	if x != 4 {
		goto x
	}
	y = c + 1
	if uint32(l2) <= uint32(y) {
		f = y
		b = e
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac == 10 {
		goto y
	}
	O = y
z:
	f = O
	b = e
	goto a
x:
	f = c
	b = e
	goto a
y:
	O = c + 2
	goto z
e:
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = P - z + 1024
	l = Fn3530(m, z, R)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l + R
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l + (Q - z)
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ah)
	j = 3
	goto d
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	j = 1
	goto d
v:
	ai = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ai)
	aj = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
	j = 2
	goto d
w:
	S = 63
	T = 128
	ak = b&S | T
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ak)
	al = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	am = int32(uint32(b)>>6)&S | T
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(am)
	j = 3
	goto d
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, b, l, Y, Z, A, aa, n, B, ab, ac, ad, o, p, q int32
	var ae, r, C, af, D, E, F, ag, G, ah, H, s, ai, aj, ak, t int32
	var c, e, d, f, g, al, h, I, i, j, u, v, am, w, k, an int32
	var J, K, L, ao, N, ap, O, P, Q, R, S, aq, T, ar, U, V int32
	var W, as, X, at, au, av, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(y) < uint32(l2) {
		goto g
	}
h:
	return 0
g:
	z = y
i:
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(b) <= 127 {
		goto j
	}
	if b == 58853 {
		goto k
	}
	if 65510 < uint32(b) {
		goto a
	}
	if uint32(b) <= 40891 {
		goto l
	}
	if uint32(b) < 57344 {
		goto a
	}
	if b == 65510 {
		goto a
	}
	o = 25403840
	p = -114688
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+(o+b<<1)))))
	if q == 65535 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ae) < uint32(r+2) {
		goto m
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + C
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 65535
	E = 190
	F = base.I32_div_u_s(q&D, E)
	ag = F - 127
	*(*uint8)(unsafe.Add(a, uint32(af+r))) = uint8(ag)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G + C
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = G + ah
	s = q - F*E
	if uint32(s&D) <= 62 {
		goto n
	}
	aj = s + 65
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aj)
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = av + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	if uint32(x) < uint32(l2) {
		z = x
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != Y {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(Z+l))) = uint8(b)
		goto b
	}
	return 15
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(n+B) {
		goto p
	}
	if n != 0 {
		goto q
	}
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	goto b
o:
	return 1
p:
	return 15
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+B, A, n)
	goto r
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ak) < uint32(t+4) {
		goto s
	}
	if b != 59335 {
		goto t
	}
	w = 7457
u:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + k
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 12600
	K = base.I32_div_u_s(w, J)
	L = 127
	ao = K - L
	*(*uint8)(unsafe.Add(a, uint32(an+t))) = uint8(ao)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N + k
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = w - K*J
	P = 65535
	Q = 1260
	R = base.I32_div_u_s(O&P, Q)
	S = 48
	aq = R | S
	*(*uint8)(unsafe.Add(a, uint32(N+ap))) = uint8(aq)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T + k
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = O - R*Q
	V = 10
	W = base.I32_div_u_s(U&P, V)
	as = W - L
	*(*uint8)(unsafe.Add(a, uint32(T+ar))) = uint8(as)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + k
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = U - W*V | S
	*(*uint8)(unsafe.Add(a, uint32(X+at))) = uint8(au)
	goto b
l:
	if uint32(b-164) < 942 {
		goto v
	}
	if uint32(b) <= 7742 {
		goto a
	}
	o = 25337536
	p = -15486
	goto d
v:
	o = 25335648
	p = -328
	goto d
m:
	return 15
n:
	ai = s | 64
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ai)
	goto b
s:
	return 15
t:
	c = 207
	e = 0
w:
	d = int32(uint32(c-e)>>1) + e
	f = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[16])))
	if uint32(f) < uint32(b) {
		goto x
	}
	if uint32(f) <= uint32(b) {
		goto c
	}
	h = d - 1
	if h == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[16])))
	if uint32(I) <= uint32(b) {
		u = h
		v = I
		goto e
	}
	i = h
	j = e
f:
	if uint32(j) < uint32(i) {
		c = i
		e = j
		goto w
	}
	u = d
	v = f
e:
	am = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[17])))
	w = am + (b - v)
	goto u
y:
	u = d
	v = f
	goto e
c:
	goto y
x:
	g = d + 1
	if uint32(c) <= uint32(g) {
		i = c
		j = g
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[16])))
	if uint32(b) < uint32(al) {
		goto c
	}
	i = c
	j = g
	goto f
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, c, B, C, D, E, F, k, G, l, H, I, n, J, o int32
	var p, K, L, q, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var h, Y, Z, r, s, i, aa, j, ab, ac, ad, ae, af, t, ag, u int32
	var v, ah, ai, aj, ak, al, w, am, an, ao, x, ap, aq, e, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, y, b, aD int32
	var f, g int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto d
	}
	if l1 == l2 {
		goto e
	}
	c = l1
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch B {
	case 0:
		goto g
	default:
	case 9, 10, 12, 13, 32:
		goto h
	case 62:
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if au&16 == 0 {
		goto j
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = Fn3352(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2527
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	b = c
b:
	aD = m.G0
	m.G0 = aD + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
n:
	b = l2
	goto b
c:
	goto n
h:
	y = c + 1
	if y != l2 {
		c = y
		goto f
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+44))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = ah | 4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ai, c, 22)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ak&16 == 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	if am&1 != 0 {
		goto q
	}
	x = w
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto s
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	b = c + 1
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if C == 1 {
		goto t
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if S&16 == 0 {
		goto u
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = Fn3352(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(r) < uint32(h+3) {
		goto x
	}
	j = h
y:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + 3
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ad, c, 45)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2527
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+36))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ag | u
	b = c + u
	goto b
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, D, E, 14)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = G | 4
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if H&16 != 0 {
		goto z
	}
	Fn3365(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(n)+44))
	o = n
	p = J
A:
	if p&1 != 0 {
		goto B
	}
	q = o
C:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto D
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	b = l2
	goto b
a:
	return 0
z:
	o = k
	p = l
	goto A
B:
	Fn3366(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = L
	goto C
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto b
u:
	Fn3365(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
x:
	s = r - h + 4099
	i = Fn3530(m, h, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + s
	j = i
	goto y
o:
	Fn3365(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
q:
	Fn3366(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = ao
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if as != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto b
j:
	Fn3365(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var l, s, n, a, j, o, h, t, J, f, u, K, L, e, g, v int32
	var q, r, w, x, y, z, A, B, C, D, E, F, G, H, I, d int32
	var c, p, k, i int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = l + s
	if s == 0 {
		goto g
	}
	if uint32(l3) < 2 {
		goto h
	}
	a = l2
	j = l
i:
	o = j + 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	t = base.I32_extend8_s(h)
	if 0 <= t {
		goto j
	}
	if uint32((t+95)&255) <= 62 {
		goto k
	}
	if o == n {
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	f = j + 2
	u = 1
	K = int32(*(*uint16)(unsafe.Add(b, uint32(J<<(uint(u)%32))+uint32(_consts[18]))))
	L = int32(*(*uint16)(unsafe.Add(b, uint32(h<<(uint(u)%32))+uint32(_consts[19]))))
	e = K + L
	if uint32(e) <= 137 {
		goto m
	}
	if uint32(e-10434) <= 281 {
		goto n
	}
	if uint32(e-1128) <= 93 {
		goto o
	}
	if 7807 < uint32(e) {
		goto p
	}
c:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[20]))))
	if B != 0 {
		goto q
	}
	C = -1
r:
	*(*int32)(unsafe.Add(b, uint32(a))) = C
	d = a
	c = f
a:
	p = d + 4
	if uint32(n) <= uint32(c) {
		k = p
		i = c
		goto b
	}
	if uint32(p) < uint32(l2+l3<<2-4) {
		a = p
		j = c
		goto i
	}
	k = p
	i = c
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l1))) = n - i
	return (k - l2) >> 2
g:
	k = l2
	i = l
	goto b
h:
	k = l2
	i = l
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	d = a
	c = o
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = h + 65216
	d = a
	c = o
	goto a
l:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	k = a + 4
	i = n
	goto b
s:
	if uint32(h-253) < 3 {
		goto d
	}
	if h == 160 {
		goto d
	}
	if h != 128 {
		I = f
		goto t
	}
d:
	I = o
t:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	d = a
	c = I
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(a))) = H
	d = a
	c = f
	goto a
p:
	if uint32(e-8272) <= 375 {
		goto u
	}
	if uint32(e-10716) <= 387 {
		goto v
	}
	if 1879 < uint32(e-8836) {
		goto s
	}
	H = e + 48508
	goto e
m:
	switch e - 31 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto c
	case 29:
		goto z
	case 49:
		goto A
	case 50:
		goto B
	default:
	}
	if e != 137 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	d = a
	c = f
	goto a
B:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	d = a
	c = f
	goto a
A:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	d = a
	c = f
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	d = a
	c = f
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	d = a
	c = f
	goto a
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	d = a
	c = f
	goto a
w:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	d = a
	c = f
	goto a
n:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[21]))))
	v = g | 65536
	if base.B2i32(e != 10596)&base.B2i32(9 < uint32(e-10598)) == 0 {
		goto C
	}
	if 61440 < uint32(g) {
		H = v
		goto e
	}
	if 57344 < uint32(g) {
		goto D
	}
	r = g
E:
	if r != 0 {
		goto F
	}
	w = -1
G:
	*(*int32)(unsafe.Add(b, uint32(a))) = w
	d = a
	c = f
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = x
	y = a + 4
	*(*int32)(unsafe.Add(b, uint32(y))) = 8419
	d = y
	c = f
	goto a
C:
	if 61440 < uint32(g) {
		x = v
		goto f
	}
	if 57344 < uint32(g) {
		goto H
	}
	q = g
I:
	if q != 0 {
		x = q
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 8419
	d = a
	c = f
	goto a
H:
	q = g | 983040
	goto I
D:
	r = g | 983040
	goto E
F:
	w = r
	goto G
o:
	z = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[22]))))
	if z != 0 {
		goto J
	}
	A = -1
K:
	*(*int32)(unsafe.Add(b, uint32(a))) = A
	d = a
	c = f
	goto a
J:
	A = z
	goto K
q:
	C = B
	goto r
u:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[23]))))
	if D != 0 {
		goto L
	}
	E = -1
M:
	*(*int32)(unsafe.Add(b, uint32(a))) = E
	d = a
	c = f
	goto a
L:
	E = D
	goto M
v:
	F = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[24]))))
	if F != 0 {
		goto N
	}
	G = -1
O:
	*(*int32)(unsafe.Add(b, uint32(a))) = G
	d = a
	c = f
	goto a
N:
	G = F
	goto O
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, p, B, C, D, E, F, G, t, ag, ah, H, I, u, v int32
	var w, J, c, d, i, b, K, ai, q, e, aj, ak, x, r, s, L int32
	var N, O, P, Q, R, y, al, am, S, T, an, f, U, ao, ap, z int32
	var V, W, X, Y, Z, aa, A, aq, ar, ab, ac, j, ad, as, ae, at int32
	var au, g, h, af, k, l int32
	n = l1 << 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o-p) < uint32(n) {
		goto h
	}
	u = p
	v = o
i:
	if l1 == 0 {
		k = u
		l = v
		goto c
	}
	w = l0
	J = l1
	c = u
	d = v
	i = n + 1
j:
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == 175 {
		z = 41652
		goto f
	}
	if uint32(b) <= 1119 {
		q = b<<1 + 22085152
		goto e
	}
	if uint32(b+-8192) <= 4351 {
		q = b<<1 + 22071008
		goto e
	}
	if uint32(b-19968) <= 20991 {
		q = b<<1 + 22056160
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(b) < uint32(K) {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(ai) <= uint32(b) {
		goto g
	}
	q = (b-K)<<1 + 22138080
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if e != 0 {
		goto k
	}
g:
	if b <= 65339 {
		goto l
	}
	switch b - 65504 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if b == 65340 {
		f = 8512
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2755, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	x = i - 3
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x) <= uint32(r-s) {
		g = s
		h = r
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = 1
	O = r - L - 16
	P = int32(uint32(O) >> (uint(N) % 32))
	if uint32(x) < uint32(P) {
		goto q
	}
	Q = x
r:
	R = Q + O
	y = Fn9502(m, L, N, R, 17)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if y == 0 {
		k = s
		l = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = y
	S = 16
	T = y + S
	g = T + (s - am) - S
	h = T + R
b:
	af = J - 1
	if af != 0 {
		w = w + 4
		J = af
		c = g
		d = h
		i = i - 2
		goto j
	}
	k = g
	l = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
h:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = 1
	D = o - B - 16
	E = int32(uint32(D) >> (uint(C) % 32))
	if uint32(n) < uint32(E) {
		goto s
	}
	F = n
t:
	G = F + D
	t = Fn9502(m, B, C, G, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if t == 0 {
		k = p
		l = o
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	H = 16
	I = t + H
	u = I + (p - ah) - H
	v = G + I
	goto i
s:
	F = E
	goto t
d:
	return
f:
	if uint32(d-c) < uint32(i) {
		goto u
	}
	j = c
	ad = d
v:
	as = 143
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(as)
	ae = 128
	at = z | ae
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(at)
	au = int32(uint32(z)>>8) | ae
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(au)
	g = j + 3
	h = ad
	goto b
a:
	U = 128
	ao = f | U
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ao)
	ap = int32(uint32(f)>>8) | U
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ap)
	g = c + 2
	h = d
	goto b
k:
	if uint32(e) <= 127 {
		goto w
	}
	if uint32(e) <= 255 {
		goto x
	}
	if 32895 < uint32(e) {
		z = e
		goto f
	}
	f = e
	goto a
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	g = c + 1
	h = d
	goto b
o:
	f = 8780
	goto a
n:
	f = 8562
	goto a
m:
	f = 8561
	goto a
z:
	f = 8514
	goto a
l:
	if b == 0 {
		goto y
	}
	if b == 8741 {
		goto z
	}
	if b != 65293 {
		goto p
	}
	f = 8541
	goto a
q:
	Q = P
	goto r
w:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	g = c + 1
	h = d
	goto b
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	an = 142
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	g = c + 2
	h = d
	goto b
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = 1
	X = d - V - 16
	Y = int32(uint32(X) >> (uint(W) % 32))
	if uint32(i) < uint32(Y) {
		goto A
	}
	Z = i
B:
	aa = Z + X
	A = Fn9502(m, V, W, aa, 17)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if A == 0 {
		k = c
		l = d
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = A
	ab = 16
	ac = A + ab
	j = ac + (c - ar) - ab
	ad = ac + aa
	goto v
A:
	Z = Y
	goto B
}
func Fn4175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, l, q, T, b, d, r, U, V, W, X, Y, s, Z, aa, ab int32
	var n, t, u, ac, v, j, w, x, ad, y, z, k, e, A, ae, af int32
	var ag, ah, ai, B, f, C, aj, ak, al, am, an, D, E, ao, o, F int32
	var G, ap, H, c, I, g, J, aq, ar, as, at, au, K, L, h, N int32
	var av, aw, ax, ay, az, O, P, i, Q, aA, aB, aC, aD, aE, R, S int32
	var aF int32
	var aG, aH, aI, aJ, aK int64
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 19501227087974479
	aG = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = p
	l = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = l
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = aK
	q = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = l0 - q
	if l != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b = l2 + T
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto l
	}
m:
	Fn4178(m, b+204, l0, l1, l2, 3168)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn4178(m, b+160, l0, l1, l2, 3169)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn4180(m, b+4, l0, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+284))
	u = n - t
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ac == 0 {
		goto b
	}
	if n != t {
		goto n
	}
	v = 0
o:
	j = v
	w = p
p:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+284))
	y = x - ad
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	z = y
r:
	k = l2 + z
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e != 0 {
		goto s
	}
t:
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto u
	}
v:
	E = w + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(E) < uint32(ao) {
		j = j + 4
		w = E
		goto p
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if o == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+284))
	G = o - F
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
	ap = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ap == 0 {
		goto c
	}
	if o != F {
		goto w
	}
	H = 0
x:
	c = H
	I = 0
y:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto z
	}
A:
	L = c + 4
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h != 0 {
		goto B
	}
C:
	P = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i != 0 {
		goto D
	}
E:
	S = I + 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(S) < uint32(aF) {
		c = c + 16
		I = S
		goto y
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	return
j:
	base.MemoryCopy(m, l2, q, l)
	goto k
l:
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	U = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if uint32(d) < uint32(U) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if uint32(V) <= uint32(d) {
		goto d
	}
	W = Fn4176(m, d, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = W
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto m
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	s = d - Y
	goto F
a:
	return
n:
	v = l2 + u
	goto o
q:
	z = 0
	goto r
s:
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if uint32(e) < uint32(ae) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+132))
	if uint32(af) <= uint32(e) {
		goto e
	}
	ag = Fn4176(m, e, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = ag
G:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	goto t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+284))
	B = e - ai
	goto G
u:
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if uint32(f) < uint32(aj) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if uint32(ak) <= uint32(f) {
		goto f
	}
	al = Fn4176(m, f, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = al
H:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	goto v
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+284))
	D = f - an
	goto H
w:
	H = l2 + G
	goto x
z:
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if uint32(g) < uint32(aq) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if uint32(ar) <= uint32(g) {
		goto g
	}
	as = Fn4176(m, g, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = as
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto A
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+284))
	K = g - au
	goto I
B:
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	av = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if uint32(h) < uint32(av) {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)+132))
	if uint32(aw) <= uint32(h) {
		goto h
	}
	ax = Fn4176(m, h, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = ax
J:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	goto C
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+284))
	O = h - az
	goto J
D:
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if uint32(i) < uint32(aA) {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	if uint32(aB) <= uint32(i) {
		goto i
	}
	aC = Fn4176(m, i, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	R = aC
K:
	*(*int32)(unsafe.Add(a, uint32(P))) = R
	goto E
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	R = i - aE
	goto K
}
func Fn4758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, f, C, D, c, g, E, h, F, G, i, j, H, I, k int32
	var J, K, l, n, L, N, o, O, P, Q, R, S, d, T, U, p int32
	var V, q, W, X, Y, Z, aa, r, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, s, t, e, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var u, aw, v, ax, ay, az, aA, aB, aC, w, aD, aE, aF, aG, aH, x int32
	var aI, aJ, aK, y, aL, aM, aN, aO, z, aP, aQ, aR, A, aS, aT, aU int32
	var aV, aW int32
	_, _, _, _, _, _, _, _, _, _, _, _ = F, J, L, O, aj, ap, as, ay, aD, aN, aQ, aT
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = f - D
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g)+228)))
	j = i & 128
	H = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if H != 1 {
		goto d
	}
	if j != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	k = 0
	J = Fn10001(m, I, k, 8402419, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	h = 0
	F = Fn10001(m, E, h, 8490495, h)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
d:
	if j != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 132
	R = Fn9556(m, Q, 8701598, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 136
	aG = Fn9560(m, aF, 9051863, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+229)))
	if aI&1 == 0 {
		z = x
		goto e
	}
	aJ = Fn4880(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ != -1 {
		z = y
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	aN = Fn10001(m, aM, 0, 8787063, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	if i&64 != 0 {
		goto k
	}
	o = 0
	O = Fn10001(m, l, o, 8779013, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	n = 0
	L = Fn10001(m, l, n, 8778659, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	d = Fn10019(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn11863(m, 8192, 8912588, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto l
	}
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Z = *(*int32)(unsafe.Add(a, _consts[36]))
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	r = Fn11504(m, Y, 8701267, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	w = 0
	aD = Fn10001(m, aC, w, 8700310, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
l:
	Fn27978(m, d)
	a = m.M
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+229)))
	if ad&1 == 0 {
		goto f
	}
	ae = Fn4880(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	aj = Fn10001(m, ai, 0, 8787063, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s <= 0 {
		goto n
	}
	t = s
o:
	e = Fn9252(m, r, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = Fn4817(m, ar, e, 0, b+140)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&64 != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	u = av - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto g
	}
	Fn9438(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	t = -1
	goto o
p:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = Fn10001(m, ao, 0, 9283138, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	ax = *(*int32)(unsafe.Add(a, _consts[35]))
	ay = Fn10001(m, ax, 0, 8580213, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9438(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto r
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = Fn4817(m, z, aP, 0, b+140)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aS = *(*int32)(unsafe.Add(a, _consts[35]))
	aT = Fn10001(m, aS, 0, 8580213, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9438(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, c, Y, A, Z, q, aa, ab, ac, ad, ae, B, C, r, s int32
	var D, af, E, ag, F, t, G, u, ah, ai, aj, ak, h, H, al, am int32
	var v, w, an, I, x, J, n, o, ao, K, ap, aq, L, y, N, z int32
	var p, O, ar, as, P, at, i, au, av, aw, ax, Q, ay, az, R, aA int32
	var aB, aC, S, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, e, f, d, aR, aS, j, aT, aU, aV, aW, aX, aY, aZ, k, l int32
	var a0, a1, a2, T, a3, a4, a5, a6, a7, a8, U, a9, ba, V, bb, bc int32
	var bd, be, W, bf, g int32
	_, _, _, _, _ = ak, al, aW, a1, a9
	X = m.G0
	b = X - 96
	m.G0 = b
	c = Fn4853(m, l0, l3, l1, 8990680, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ab != 0 {
		goto m
	}
e:
	Fn7980(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9217(m, l0, l3, l2, 61, 9278729, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = b + 96
	return g
a:
	return 0
l:
	A = 0
	Fn9217(m, l0, l3, l2, 24, 8924995, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = A
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ae == 4 {
		goto n
	}
o:
	Fn7980(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	Fn9217(m, l0, l3, l2, 44, 9278550, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = 0
	goto b
p:
	Fn4829(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25545332
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if H == 0 {
		goto q
	}
	v = H
r:
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	an = *(*int32)(unsafe.Add(a, _consts[39]))
	I = *(*int32)(unsafe.Add(a, uint32(w+(an|v)<<2)))
	if I == -1 {
		goto s
	}
	x = I + w
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if J == h {
		z = x
		goto f
	}
	n = x
	o = J
t:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ao != v {
		goto d
	}
	if o == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if K != ap {
		goto d
	}
	aq = Fn27942(m, o+16, h+16, K)
	a = m.M
	if aq == 0 {
		z = n
		goto f
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L == -1 {
		goto u
	}
	y = L + w
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if N != h {
		n = y
		o = N
		goto t
	}
	z = y
f:
	p = z
g:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if p != 0 {
		goto v
	}
	if O&1 != 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = Fn9495(m, P+17, at-1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = 1
	ay = Fn4878(m, b+88, av, i, ax-Q, 8622652, 0, b+92, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if 2 <= aI {
		goto x
	}
	Fn7980(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 1 < aR {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if aS != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j == 0 {
		k = d
		l = f
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if aT == j {
		k = d
		l = f
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if aU == j {
		k = d
		l = f
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if j == aV {
		k = d
		l = f
		goto c
	}
	aW = Fn9230(m, j, 3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	k = aY
	l = aZ
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	a1 = Fn11308(m, l+36, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+176))
	*(*int32)(unsafe.Add(a, uint32(T)+176)) = a3 - 1
	Fn9438(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+228)))
	if a8&16 == 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9217(m, l0, l3, l2, 24, 8580213, b - -64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = 1
	goto b
n:
	B = q + 16
	C = 8620901
	if B == C {
		goto C
	}
	r = B
	s = C
	D = 4
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[11]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[11]))))
	if E == F {
		goto E
	}
	u = E - F
k:
	if u == 0 {
		goto p
	}
	goto o
C:
	u = 0
	goto k
F:
	u = 0
	goto k
E:
	t = 1
	G = D - t
	if G != 0 {
		r = r + t
		s = s + t
		D = G
		goto D
	}
	goto F
q:
	al = Fn11765(m, h)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = am
	goto r
s:
	p = 0
	goto g
u:
	p = 0
	goto g
h:
	Fn7980(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	W = 0
	Fn9217(m, l0, l3, l2, 37, 8401529, W)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = W
	goto b
v:
	if O&1 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+228)))
	if as&128 != 0 {
		goto i
	}
	goto h
w:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	S = 16
	Fn9217(m, l0, l3, l2, S, 8439920, b+S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
H:
	Fn9438(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = 0
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn9217(m, l0, l3, l2, 24, 8576293, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto H
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	Fn9217(m, l0, l3, l2, 24, 8721213, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4816(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = 0
	goto b
j:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	a6 = a5 | 4
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(a6)
	Fn4816(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto y
z:
	U = 0
	a9 = Fn4817(m, f, U, U, b+92)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto A
B:
	g = 1
	goto b
}
func Fn4875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, aj, b, i, x, y, j, g, z, ak, al, am, c, e, an, E int32
	var F, G, ao, H, I, ap, aq, J, K, L, s, t, ar, N, O, q int32
	var A, as, at, au, av, aw, P, Q, u, R, S, T, l, n, ax, U int32
	var V, ay, k, W, X, az, Y, Z, B, aA, aB, aa, aC, aD, ab, aE int32
	var aF, aG, v, aH, aI, aJ, aK, aL, p, ac, aM, aN, aO, aP, r, f int32
	var aQ, ad, aR, ae, aS, aT, aU, aV, af, ag, C, ah, aW, aX, aY, aZ int32
	var a0, a1, d, w, a2, a3, a4, a5, a6, ai, a7, a8, h int32
	var o, a9, ba, bb, bc, bd, be, bf int64
	_ = ar
	D = 0
	aj = m.G0
	b = aj - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l3
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+166)) = o
	i = -1
	x = b + 236
	y = b + 232
	j = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	switch z - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
g:
	c = g
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(e) <= 91 {
		goto r
	}
	if 236 < uint32(e) {
		goto s
	}
	if 193 < uint32(e) {
		goto t
	}
	if e == 92 {
		goto u
	}
	if base.I32_extend8_s(e) < 0 {
		goto b
	}
h:
	c = c + 1
	goto d
c:
	m.G0 = b + 256
	return h
e:
	if 1 < uint32(k) {
		h = i
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if W == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+236))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = base.B2i32(az == 47)
	Z = W - Y
	if uint32(Z) < 5 {
		goto i
	}
	B = X + Y
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(B+4))))
	if aA^1634234414|(aB^114) != 0 {
		goto i
	}
	if Z == 5 {
		h = i
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if aa == 47 {
		h = i
		goto c
	}
	if aa == 92 {
		h = i
		goto c
	}
i:
	if 8 <= uint32(l2) {
		goto v
	}
w:
	ab = Fn8905(m, l1, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ab == 0 {
		goto x
	}
	v = ab
y:
	aH = Fn8907(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		p = v
		goto l
	}
	Fn9438(m, v)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = i
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 46 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if am != 46 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8870195
	k = 3
	goto e
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak != 46 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8870167
	k = 4
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8601491
	k = 7
	goto e
b:
	goto z
m:
	V = U + c
	ay = int32(*(*int8)(unsafe.Add(a, uint32(V)+1)))
	if -64 <= ay {
		goto b
	}
	c = V + 2
	goto d
j:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -64 <= ax {
		goto b
	}
	U = 2
	goto m
k:
	U = 1
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	k = l
	goto e
A:
	P = 4
	Q = 8870167
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if u == 0 {
		l = P
		n = Q
		goto f
	}
	if uint32(u) < 46 {
		c = q
		goto d
	}
	if u != 46 {
		goto B
	}
	R = 3
	S = 8870195
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if T == 47 {
		l = R
		n = S
		goto f
	}
	if T != 0 {
		c = q
		goto d
	}
	l = R
	n = S
	goto f
C:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= aw {
		goto b
	}
	goto j
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32((av+112)&255) {
		goto b
	}
	goto j
E:
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -96 <= au {
		goto b
	}
	goto k
n:
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= at {
		goto b
	}
	goto k
F:
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= as {
		goto b
	}
	c = c + 2
	goto d
G:
	q = c + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(A) < 46 {
		c = q
		goto d
	}
	if A == 46 {
		goto A
	}
	if 48 <= uint32(A) {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8739445
	k = 2
	goto e
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aq == 47 {
		goto I
	}
	s = g
	t = z
J:
	ar = base.B2i32(s^-1+(c+1) == t)
	if s^-1+(c+1) == t {
		goto K
	}
	N = 8601491
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if s^-1+(c+1) == t {
		goto M
	}
	O = 7
N:
	k = O
	goto e
s:
	if uint32(e) <= 240 {
		goto O
	}
	if uint32(e) < 244 {
		goto C
	}
	H = 7
	I = 8601491
	if e != 244 {
		l = H
		n = I
		goto f
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -112 <= ap {
		l = H
		n = I
		goto f
	}
	goto j
t:
	if uint32(e) < 224 {
		goto F
	}
	if e != 224 {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ao&224 != 160 {
		goto b
	}
	goto k
r:
	if uint32(e) <= 41 {
		goto P
	}
	if uint32(e) <= 47 {
		goto Q
	}
	if e != 63 {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if an == 47 {
		goto R
	}
	F = g
S:
	*(*int32)(unsafe.Add(a, uint32(y))) = F ^ -1 + (c + 1)
	G = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	k = G
	goto e
P:
	if uint32(e) <= 12 {
		goto T
	}
	if uint32(e) < 26 {
		goto b
	}
	goto h
T:
	if e == 0 {
		goto H
	}
	goto b
Q:
	switch e - 42 {
	case 0:
		l = 6
		n = 8619935
		goto f
	default:
		goto h
	case 5:
		goto G
	}
R:
	E = g + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	F = E
	goto S
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8739434
	k = 5
	goto e
O:
	switch e - 237 {
	case 0:
		goto E
	default:
		goto n
	case 3:
		goto D
	}
I:
	J = 1
	K = z - J
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	L = g + J
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	s = L
	t = K
	goto J
K:
	N = 0
	goto L
M:
	O = 1
	goto N
B:
	if 48 <= uint32(u) {
		c = q
		goto d
	}
	l = P
	n = Q
	goto f
l:
	ac = 0
	aM = Fn9261(m, p, ac, b+16, ac)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	r = *(*int32)(unsafe.Add(a, uint32(b)+232))
	f = Fn9485(m, r&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ad = f + 16
	if r != 0 {
		goto V
	}
W:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(r+ad))) = uint8(aR)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae&16384 != 0 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = ae
	ag = 17
	C = aV
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ah = Fn11283(m, l0+36, f, b+240)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ah != 0 {
		goto Z
	}
	Fn9438(m, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a5&64 != 0 {
		h = i
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai == 0 {
		goto o
	}
	h = i
	goto c
aa:
	aK = Fn9495(m, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = aK
	goto l
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if aC^1918986352|(aD^791624306) == 0 {
		goto aa
	}
	goto w
a:
	return 0
x:
	aF = Fn9495(m, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = aF
	goto y
U:
	Fn9438(m, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = i
	goto c
V:
	base.MemoryCopy(m, ad, aP, r)
	goto W
o:
	Fn9438(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = i
	goto c
ab:
	Fn9438(m, p)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
X:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	aS = Fn11283(m, l0+124, f, b+240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = aU
	ag = 25
	C = 0
	goto Y
Z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aX&128 != 0 {
		goto ac
	}
	a0 = Fn9467(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = a0
ad:
	*(*int32)(unsafe.Add(a, uint32(ah))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bb
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	bc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = bd
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 3
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = w
	be = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+166))
	*(*int64)(unsafe.Add(a, uint32(d)+98)) = bf
	h = w
	goto c
ac:
	aY = Fn9436(m, 112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
	goto ad
}
func Fn5043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, X, c, Y, Z, b, aa, ab, ac, ad, ae, af, ag, d, x, ah int32
	var y, ai, z, aj, A, B, C, D, ak, j, E, al, F, am, an, h int32
	var G, ao, ap, H, aq, I, ar, as, q, e, k, at, J, au, K, av int32
	var aw, ax, r, L, ay, az, aA, aB, N, aC, aD, aE, l, aF, O, P int32
	var s, f, t, i, Q, u, R, S, n, o, T, U, aG, aH, aI, v int32
	var aJ, aK, g, aL, aM, V, aN, w, aO, W, aP int32
	_, _ = ab, aD
	p = 0
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y == 8 {
		goto g
	}
h:
	aa = *(*int32)(unsafe.Add(a, _consts[40]))
	ab = Fn9980(m, aa, 8413189, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
j:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	x = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != x {
		goto k
	}
	z = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 7 {
		goto l
	}
	A = 6
	B = z
	C = 9
	D = 1
m:
	Fn9525(m, C, D, 0, A, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = -1
d:
	m.G0 = d + 16
	if q == -1 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if at&2 != 0 {
		goto o
	}
	ay = Fn5446(m, b, k, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto e
	}
	Fn9438(m, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ad = Fn5545(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto j
	}
	Fn5012(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	if b != 0 {
		goto p
	}
	goto h
a:
	return
l:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if E == 0 {
		q = -1
		goto d
	}
	Fn5440(m, d, E, 9028205, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if F != 0 {
		goto q
	}
r:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = as
	q = 0
	goto d
k:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = p
	B = p
	C = x
	D = 0
	goto m
q:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	h = an
	G = F
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	switch ao {
	case 0:
		goto t
	default:
		H = h
	case 10:
		goto u
	}
v:
	Fn5482(m, d, H, b, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
t:
	I = G - 1
	if I != 0 {
		h = h + (am<<1&8 ^ 24)
		G = I
		goto s
	}
	goto r
u:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ap + 8
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	Fn9438(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if N == 0 {
		goto w
	}
	if N&2 != 0 {
		goto f
	}
	l = Fn5458(m, b, c+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J != 0 {
		goto z
	}
A:
	Fn11741(m, b+136, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = ax
	L = aw
B:
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + r
	goto e
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(au-K) {
		r = K
		L = J
		goto B
	}
	goto A
C:
	base.MemoryCopy(m, r+L, k, e)
	goto D
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = Fn5454(m, l0, l1, b, 0, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Fn5549(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(v))) = 3827
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(aK)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aL != 10 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if W&65280 == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	goto b
x:
	O = 9121617
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P == 0 {
		goto F
	}
	s = l + 1
	f = O
	t = 6
	i = P
G:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != Q {
		n = f
		o = i
		goto c
	}
	if Q == 0 {
		n = f
		o = i
		goto c
	}
	if t == 0 {
		n = f
		o = i
		goto c
	}
	u = 1
	R = f + u
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if S != 0 {
		s = s + u
		f = R
		t = t - u
		i = S
		goto G
	}
	n = R
	o = 0
c:
	T = n
	U = o
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	Fn9438(m, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if U-aG == 0 {
		goto f
	}
	goto y
F:
	T = O
	U = 0
	goto H
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if V&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
	goto b
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, ah, bG, n, ai, aj, bH, ak, al, e, bI, bJ, c, am, bK, bL int32
	var b, bM, an, ao, o, p, ap, bN, aq, bO, ar, q, as, r, bP, bQ int32
	var bR, at, au, s, t, av, bS, aw, bT, ax, u, ay, v, bU, h, i int32
	var bV, bW, bX, az, bY, aA, bZ, aB, aC, k, b0, b1, aD, w, f, j int32
	var x, aE, b2, b3, b4, aF, b5, aG, b6, aH, aI, l, b7, b8, aJ, y int32
	var g, b9, ca, cb, cc, cd, aK, ce, cf, cg, ch, aL, ci, cj, aM, aN int32
	var z, A, aO, ck, aP, cl, aQ, B, aR, C, cm, aS, cn, aT, aU, D int32
	var E, aV, co, aW, cp, aX, F, aY, G, aZ, cq, a0, a1, H, I, a2 int32
	var cr, a3, cs, a4, J, a5, K, a6, ct, a7, a8, L, N, a9, cu, ba int32
	var cv, bb, O, bc, P, bd, cw, cx, cy, d, be, bf, bg, Q, R, bh int32
	var cz, bi, cA, bj, S, bk, T, cB, cC, bl, bm, bn, U, V, bo, cD int32
	var bp, cE, bq, W, br, X, cF, cG, bs, bt, Y, Z, bu, cH, bv, cI int32
	var bw, aa, bx, ab, cJ, cK, by, bz, ac, ad, bA, cL, bB, cM, bC, ae int32
	var bD, af, cN, bE int32
	var bF int64
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	if l1 == ag {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ah != 7 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ai == 0 {
		goto c
	}
	aj = l2 & 2
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = 0
	al = ai
	e = bH
C:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bI&4 != 0 {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = bJ
	am = e + 24
E:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bK {
	case 0:
		goto a
	default:
		b = e
	case 10:
		goto F
	}
G:
	if c != 0 {
		goto H
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cy != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2&4 == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if be == 7 {
		goto I
	}
	bl = be
J:
	if bl != 5 {
		goto e
	}
	bm = d + 16
	bn = 9013317
	if bm == bn {
		goto K
	}
	U = bm
	V = bn
	bo = 5
L:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[11]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[11]))))
	if bp == bq {
		goto M
	}
	X = bp - bq
l:
	if X != 0 {
		goto e
	}
	cF = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(cF)
a:
	bE = al - 1
	if bE != 0 {
		ak = c
		al = bE
		e = am
		goto C
	}
c:
	return
B:
	if l2&2 == 0 {
		goto c
	}
	if ah != 3 {
		goto c
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bG)
	return
D:
	c = ak
	am = e + 16
	goto E
F:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	b = bL + 8
	goto G
H:
	if aj == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM != 10 {
		goto f
	}
	an = c + 16
	ao = 9049380
	if an == ao {
		goto N
	}
	o = an
	p = ao
	ap = 10
O:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[11]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[11]))))
	if aq == ar {
		goto P
	}
	r = aq - ar
m:
	if r != 0 {
		goto f
	}
	bP = Fn11659(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	goto a
f:
	if l2&16 == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bR != 5 {
		goto d
	}
	at = c + 16
	au = 9026684
	if at == au {
		goto Q
	}
	s = at
	t = au
	av = 5
R:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[11]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[11]))))
	if aw == ax {
		goto S
	}
	v = aw - ax
n:
	if v != 0 {
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bU != 7 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bV&4 != 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+(bZ|i)<<2)))
	if aB == -1 {
		w = i
		goto g
	}
	aC = aB
U:
	k = aC + aA
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b0 != i {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if b1 != 0 {
		goto o
	}
	f = k
p:
	if f == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	x = 1
	aE = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if b2&4 != 0 {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+(b6|x)<<2)))
	if aH == -1 {
		y = aE
		goto h
	}
	aI = aH
W:
	l = aI + aG
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if b7 != x {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if b8 != 0 {
		goto r
	}
	g = l
s:
	if g == 0 {
		goto q
	}
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ca == 4 {
		goto X
	}
	cc = Fn11633(m, f, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	aK = cc
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ce == 4 {
		goto Z
	}
	cg = Fn11633(m, g, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cg
	goto a
N:
	r = 0
	goto m
aa:
	r = 0
	goto m
P:
	q = 1
	as = ap - q
	if as != 0 {
		o = o + q
		p = p + q
		ap = as
		goto O
	}
	goto aa
b:
	return
d:
	if l2&64 == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cj != 9 {
		goto a
	}
	aM = c + 16
	aN = 9104894
	if aM == aN {
		goto ab
	}
	z = aM
	A = aN
	aO = 9
ac:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[11]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[11]))))
	if aP == aQ {
		goto ad
	}
	C = aP - aQ
t:
	if C != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cm != 6 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if cn != 3 {
		goto i
	}
	aT = aS + 16
	aU = 9075466
	if aT == aU {
		goto ae
	}
	D = aT
	E = aU
	aV = 3
af:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[11]))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[11]))))
	if aW == aX {
		goto ag
	}
	G = aW - aX
u:
	if G == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cq != 3 {
		goto i
	}
	a0 = aZ + 16
	a1 = 9073137
	if a0 == a1 {
		goto ah
	}
	H = a0
	I = a1
	a2 = 3
ai:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[11]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[11]))))
	if a3 == a4 {
		goto aj
	}
	K = a3 - a4
v:
	if K == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if ct != 3 {
		goto i
	}
	a7 = a6 + 16
	a8 = 9014512
	if a7 == a8 {
		goto ak
	}
	L = a7
	N = a8
	a9 = 3
al:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[11]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[11]))))
	if ba == bb {
		goto am
	}
	P = ba - bb
w:
	if P == 0 {
		goto j
	}
i:
	bd = 0
	Fn8924(m, bd, 2, 9267706, bd)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	goto a
Q:
	v = 0
	goto n
an:
	v = 0
	goto n
S:
	u = 1
	ay = av - u
	if ay != 0 {
		s = s + u
		t = t + u
		av = ay
		goto R
	}
	goto an
q:
	aL = 0
	Fn8924(m, aL, 2, 8504950, aL)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	goto a
g:
	f = w
	goto p
T:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(i) < uint32(bW) {
		goto ao
	}
ap:
	f = 0
	goto p
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = bX + 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if bY != 0 {
		w = az
		goto g
	}
	goto ap
aq:
	w = i
	goto g
o:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aD != -1 {
		aC = aD
		goto U
	}
	goto aq
h:
	g = y
	goto s
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(x) < uint32(b3) {
		goto ar
	}
as:
	g = 0
	goto s
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aF = b4 + 16
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if b5 != 0 {
		y = aF
		goto h
	}
	goto as
at:
	y = aE
	goto h
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ != -1 {
		aI = aJ
		goto W
	}
	goto at
X:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = cb
	goto Y
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cf
	goto a
ab:
	C = 0
	goto t
au:
	C = 0
	goto t
ad:
	B = 1
	aR = aO - B
	if aR != 0 {
		z = z + B
		A = A + B
		aO = aR
		goto ac
	}
	goto au
j:
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cx
	goto a
ae:
	G = 0
	goto u
av:
	G = 0
	goto u
ag:
	F = 1
	aY = aV - F
	if aY != 0 {
		D = D + F
		E = E + F
		aV = aY
		goto af
	}
	goto av
ah:
	K = 0
	goto v
aw:
	K = 0
	goto v
aj:
	J = 1
	a5 = a2 - J
	if a5 != 0 {
		H = H + J
		I = I + J
		a2 = a5
		goto ai
	}
	goto aw
ak:
	P = 0
	goto w
ax:
	P = 0
	goto w
am:
	O = 1
	bc = a9 - O
	if bc != 0 {
		L = L + O
		N = N + O
		a9 = bc
		goto al
	}
	goto ax
e:
	if l2&8 == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cG != 3 {
		goto k
	}
	bs = d + 16
	bt = 9017015
	if bs == bt {
		goto ay
	}
	Y = bs
	Z = bt
	bu = 3
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[11]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[11]))))
	if bv == bw {
		goto aA
	}
	ab = bv - bw
x:
	if ab != 0 {
		goto k
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(cJ)
	goto a
I:
	bf = d + 16
	bg = 9106973
	if bf == bg {
		goto aB
	}
	Q = bf
	R = bg
	bh = 7
aC:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[11]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[11]))))
	if bi == bj {
		goto aD
	}
	T = bi - bj
y:
	if T == 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = cC
	goto J
aB:
	T = 0
	goto y
aF:
	T = 0
	goto y
aD:
	S = 1
	bk = bh - S
	if bk != 0 {
		Q = Q + S
		R = R + S
		bh = bk
		goto aC
	}
	goto aF
aE:
	cB = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(cB)
	goto a
K:
	X = 0
	goto l
aG:
	X = 0
	goto l
M:
	W = 1
	br = bo - W
	if br != 0 {
		U = U + W
		V = V + W
		bo = br
		goto L
	}
	goto aG
k:
	if aj == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cK != 10 {
		goto a
	}
	by = d + 16
	bz = 9049380
	if by == bz {
		goto aH
	}
	ac = by
	ad = bz
	bA = 10
aI:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[11]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[11]))))
	if bB == bC {
		goto aJ
	}
	af = bB - bC
z:
	if af != 0 {
		goto a
	}
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cN)
	goto a
ay:
	ab = 0
	goto x
aK:
	ab = 0
	goto x
aA:
	aa = 1
	bx = bu - aa
	if bx != 0 {
		Y = Y + aa
		Z = Z + aa
		bu = bx
		goto az
	}
	goto aK
aH:
	af = 0
	goto z
A:
	af = 0
	goto z
aJ:
	ae = 1
	bD = bA - ae
	if bD != 0 {
		ac = ac + ae
		ad = ad + ae
		bA = bD
		goto aI
	}
	goto A
	goto A
}
func Fn6931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, aV, aW, b, aX, s, aY, U, t, G, aZ, V, a0, a1, W, u int32
	var X, a2, l, n, Y, a3, H, Z, aa, a4, ab, a5, ac, ad, ae, v int32
	var af, w, ag, ah, ai, aj, ak, al, d, e, am, an, ao, ap, aq, ar int32
	var as, at, x, a6, I, au, av, aw, ax, ay, a7, f, g, a8, az, a9 int32
	var h, q, o, y, ba, bb, bc, aA, bd, aB, p, aC, be, bf, bg, bh int32
	var J, aD, K, aE, bi, aF, aG, bj, c, L, aH, z, A, i, bk, aI int32
	var bl, bm, aJ, j, bn, bo, bp, r, aK, N, aL, bq, B, br, aM, bs int32
	var k, aN, bt, bu, O, P, bv, aO, Q, aP, C, D, bw, aQ, bx, by int32
	var aR, R, aS, S, E, bz, F, bA, aT int32
	var aU, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	_, _ = a6, bt
	T = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (aV-int32(uint32(aW^-1)>>30)&1)<<4 - -64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	s = b + 16
	Fn11593(m, s, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = U
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == U {
		goto d
	}
	G = b + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aZ&2 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if V == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+V)))
	W = a1
l:
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	X = u + t<<4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 != 1 {
		goto m
	}
	ae = t & 3
	if ae != 0 {
		goto n
	}
	ak = G
	al = u
o:
	if uint32((t-1)&268435455) < 3 {
		goto d
	}
	d = ak
	e = al
p:
	bD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bE
	am = 24
	bF = *(*int64)(unsafe.Add(a, uint32(e+am)))
	*(*int64)(unsafe.Add(a, uint32(d+am))) = bF
	an = 16
	bG = *(*int64)(unsafe.Add(a, uint32(e+an)))
	*(*int64)(unsafe.Add(a, uint32(d+an))) = bG
	ao = 40
	bH = *(*int64)(unsafe.Add(a, uint32(e+ao)))
	*(*int64)(unsafe.Add(a, uint32(d+ao))) = bH
	ap = 32
	bI = *(*int64)(unsafe.Add(a, uint32(e+ap)))
	*(*int64)(unsafe.Add(a, uint32(d+ap))) = bI
	aq = 48
	bJ = *(*int64)(unsafe.Add(a, uint32(e+aq)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = bJ
	ar = 56
	bK = *(*int64)(unsafe.Add(a, uint32(e+ar)))
	*(*int64)(unsafe.Add(a, uint32(d+ar))) = bK
	as = -64
	at = e - as
	if at != X {
		d = d - as
		e = at
		goto p
	}
d:
	if l1 == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	f = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if l2 != 0 {
		goto r
	}
	aG = f
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bj = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	bM = *(*int64)(unsafe.Add(a, uint32(l1-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	return s
a:
	return 0
g:
	W = l0 + 32
	goto l
m:
	l = G
	n = u
t:
	Y = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = 8
	aa = *(*int32)(unsafe.Add(a, uint32(n+Z)))
	*(*int32)(unsafe.Add(a, uint32(l+Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(l+Y))) = a3
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if aa&65280 != 0 {
		goto u
	}
v:
	ab = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(n+ab)))
	*(*int32)(unsafe.Add(a, uint32(l+ab))) = a5
	ac = 16
	ad = n + ac
	if ad != X {
		l = l + ac
		n = ad
		goto t
	}
	goto d
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
	goto v
n:
	v = G
	af = ae
	w = u
w:
	bB = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = bC
	ag = 16
	ah = v + ag
	ai = w + ag
	aj = af - 1
	if aj != 0 {
		v = ah
		af = aj
		w = ai
		goto w
	}
	ak = ah
	al = ai
	goto o
e:
	return s
b:
	aK = 0
	N = l0 + 44
	aL = Fn11250(m, N, 8806858, 7)
	a = m.M
	if aL != 0 {
		goto x
	}
	B = aK
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	br = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if br != r {
		goto z
	}
	aM = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bs = *(*int32)(unsafe.Add(a, _consts[42]))
	k = *(*int32)(unsafe.Add(a, uint32(bs)+304))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aN == 0 {
		goto B
	}
	O = aN
C:
	P = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(P+(bv|O)<<2)))
	if aO == -1 {
		goto D
	}
	Q = aO + P
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aP == k {
		S = Q
		goto h
	}
	C = Q
	D = aP
E:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bw != O {
		goto f
	}
	if D == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aQ != bx {
		goto f
	}
	by = Fn27942(m, D+16, k+16, aQ)
	a = m.M
	if by == 0 {
		S = C
		goto h
	}
f:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR == -1 {
		goto F
	}
	R = aR + P
	aS = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aS != k {
		C = R
		D = aS
		goto E
	}
	S = R
h:
	E = S
i:
	if E != 0 {
		goto G
	}
	F = aK
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bA != r {
		goto I
	}
	aT = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	goto e
j:
	j = Fn9460(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5391
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5406
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 5407
	bo = Fn9493(m, 64, 32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 137438953536
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l0 == x {
		goto e
	}
	r = aJ
	goto b
c:
	i = Fn9460(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5402
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 5403
	if A != 0 {
		goto K
	}
	aI = 5405
L:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	bl = Fn9493(m, 64, 16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 68719476800
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if ax != 0 {
		goto e
	}
	r = z
	goto b
M:
	c = ay
N:
	if c == x {
		aJ = c
		goto j
	}
	L = base.B2i32(c == I)
	if c == I {
		z = c
		A = L
		goto c
	}
	if av == c {
		z = c
		A = L
		goto c
	}
	if c == aw {
		z = c
		A = L
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		c = aH
		goto N
	}
	r = 0
	goto b
q:
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	a6 = base.B2i32(l0 == x)
	if l0 == x {
		aJ = l0
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	au = base.B2i32(l0 == I)
	av = *(*int32)(unsafe.Add(a, _consts[45]))
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = au | base.B2i32(l0 == av) | base.B2i32(l0 == aw)
	if ax != 0 {
		z = l0
		A = au
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay != 0 {
		goto M
	}
	r = 0
	goto b
r:
	g = Fn9460(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bL
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = az
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a9
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	y = Fn9488(m, h, az, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aA = bb * bc
	if aA != 0 {
		goto O
	}
P:
	if q == 0 {
		goto k
	}
	aB = q & 3
	if 4 <= uint32(q) {
		goto Q
	}
	aD = T
R:
	K = y + h*aD
	aE = aB
S:
	m.T0[o].(func(*base.Module, int32))(m, K)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aF = aE - 1
	if aF != 0 {
		K = K + h
		aE = aF
		goto S
	}
k:
	aG = g
	goto s
O:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, y, bd, aA)
	goto P
Q:
	p = y
	aC = T
T:
	m.T0[o].(func(*base.Module, int32))(m, p)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, int32))(m, p+h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, int32))(m, p+h<<1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, int32))(m, p+h*3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	J = aC + 4
	if q&-4 != J {
		p = p + h<<2
		aC = J
		goto T
	}
	if aB == 0 {
		goto k
	}
	aD = J
	goto R
K:
	aI = 5404
	goto L
x:
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = bq
	goto y
z:
	aM = B
	goto A
B:
	bt = Fn11765(m, k)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	O = bu
	goto C
D:
	E = 0
	goto i
F:
	E = 0
	goto i
G:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bz
	goto H
I:
	aT = F
	goto J
}
func Fn6960(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, ax, b, K, c, ay, az, L, aA, N, aB, aC, o, O, aD, P int32
	var aE, aF, d, aG, aH, aI, Q, e, p, R, q, aJ, r, aK, aL, S int32
	var aM, s, T, U, V, W, f, t, X, u, aN, v, aO, aP, Y, aQ int32
	var w, Z, aa, ab, g, aR, aS, x, aT, ac, aU, ad, aV, aW, h, aX int32
	var aY, aZ, ae, i, y, af, z, a0, A, a1, a2, ag, a3, B, ah, ai int32
	var aj, ak, j, C, al, D, a4, E, a5, a6, am, a7, F, an, ao, ap int32
	var k, a8, a9, aq, l, G, ar, H, ba, I, bb, bc, as, bd, J, at int32
	var au, av, aw, be, bf int32
	_, _, _, _, _, _, _, _ = ay, aG, aK, aO, aX, a1, a5, bb
	n = 0
	ax = m.G0
	b = ax - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ay = Fn11736(m, b+24, c, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < aC {
		goto f
	}
	ac = n
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = aU + ac*40
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	h = 0
	aX = Fn11432(m, aV, aW, h, 8436076, 7, b+8, h, h, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch aZ {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		goto j
	}
	E = j
k:
	a5 = Fn11736(m, b+24, E, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = E
	an = am
	ao = a7
l:
	if j == 0 {
		k = F
		goto b
	}
	ap = 16
	base.MemoryCopy(m, an+ao+ap, ak+ap, j)
	k = F
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = k
	Fn11796(m, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G != 0 {
		goto m
	}
	I = l
n:
	bb = Fn11736(m, b+24, I, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = I
	at = bd
	au = as
o:
	if l != 0 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+J)+16)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = J
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.G0 = b + 32
	return bf
a:
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = 16
	base.MemoryCopy(m, L+aA+N, K+N, c)
	goto e
f:
	o = 24
	O = n
r:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aD + o
	aE = *(*int32)(unsafe.Add(a, uint32(P-16)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	d = 0
	aG = Fn11432(m, aE, aF, d, 8436076, 7, b+8, d, d, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch aI {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto u
	}
	v = f
v:
	aO = Fn11736(m, b+24, v, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = v
	Z = Y
	aa = aQ
w:
	if f == 0 {
		g = w
		goto c
	}
	ab = 16
	base.MemoryCopy(m, Z+aa+ab, W+ab, f)
	g = w
c:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = g
	Fn11796(m, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
s:
	x = O + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x < aT {
		o = o + 40
		O = x
		goto r
	}
	ac = x
	goto g
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto x
	}
	r = e
y:
	aK = Fn11736(m, b+24, r, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = r
	T = S
	U = aM
z:
	if e == 0 {
		g = s
		goto c
	}
	V = 16
	base.MemoryCopy(m, T+U+V, Q+V, e)
	g = s
	goto c
x:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = R + e
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(aJ) {
		s = q
		T = p
		U = R
		goto z
	}
	r = q
	goto y
u:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = X + f
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) < uint32(aN) {
		w = u
		Z = t
		aa = X
		goto w
	}
	v = u
	goto v
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto A
	}
	A = i
B:
	a1 = Fn11736(m, b+24, A, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = A
	ah = ag
	ai = a3
C:
	if i == 0 {
		k = B
		goto b
	}
	aj = 16
	base.MemoryCopy(m, ah+ai+aj, ae+aj, i)
	k = B
	goto b
A:
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = af + i
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(z) < uint32(a0) {
		B = z
		ah = y
		ai = af
		goto C
	}
	A = z
	goto B
j:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = al + j
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(D) < uint32(a4) {
		F = D
		an = C
		ao = al
		goto l
	}
	E = D
	goto k
m:
	ar = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = ar + l
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(H) < uint32(ba) {
		J = H
		at = ar
		au = G
		goto o
	}
	I = H
	goto n
p:
	av = 16
	base.MemoryCopy(m, at+au+av, aq+av, l)
	goto q
}
func Fn7007(m *base.Module, l0 int32) {
	a := m.M
	var A, b, B, i, C, D, E, F, p, G, H, f, I, j, J, q int32
	var K, k, r, L, s, N, O, P, Q, t, R, u, v, S, T, U int32
	var w, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, l, aC, aD, aE, aF, aG, n, aH, x, aI, d, aJ int32
	var aK, aL, aM, y, aN, e, aO, aP, aQ, aR, c, o, z, aS, aT, aU int32
	var aV, aW, aX int32
	_, _, _ = V, aa, ao
	A = m.G0
	b = A - 48
	m.G0 = b
	Fn6971(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+64))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(p)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f = m.T0[H].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if q&65280 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
f:
	k = l0 + 48
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(r)+64))
	s = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if s != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
	t = 4
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = t
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if R != 0 {
		goto d
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = u | 65536
	if u&256 != 0 {
		goto l
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if X != 3 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	aa = Fn11432(m, Y, Z, g, 8684355, 11, b+32, g, g, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if ac != 0 {
		goto n
	}
	aj = Fn11659(m, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	ao = Fn11432(m, am, an, h, 8684339, 11, b, h, h, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	if aq != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[47]))
	az = Fn9570(m, l0+88, ay, 2, b, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if az != -1 {
		goto e
	}
	l = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aC&16 == l {
		n = l
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if aE == 25638008 {
		n = l
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	n = base.B2i32(aG == 25638340) ^ 1
g:
	if n == 0 {
		goto b
	}
h:
	Fn9978(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x&9 != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	m.T0[aU].(func(*base.Module, int32))(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aW + 1
b:
	m.G0 = b + 48
	return
a:
	return
d:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aX & -65537
	goto b
i:
	m.T0[s].(func(*base.Module, int32, int32))(m, r, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if O == 0 {
		goto k
	}
	Fn11796(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	goto j
l:
	v = l0 + 32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if T == 10 {
		goto s
	}
	w = v
t:
	V = Fn9594(m, S, k, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
s:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	w = U + 8
	goto t
n:
	Fn11796(m, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ae&16 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if ag == 25638008 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if base.B2i32(ai == 25638340) == 0 {
		goto h
	}
	goto b
o:
	Fn11796(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if as&16 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au == 25638008 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 25638340) == 0 {
		goto h
	}
	goto b
p:
	if x&8 != 0 {
		goto u
	}
	y = l0 + 32
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aN == 6 {
		goto v
	}
	aQ = Fn11646(m, y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aQ
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	goto q
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aI == 6 {
		goto w
	}
	aL = Fn11646(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = aL
	goto c
w:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&64 != 0 {
		c = d
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
	c = d
	goto c
v:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		c = e
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
	c = e
	goto c
r:
	z = 0
	Fn11869(m, z, 8871406, z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, ah, ai, C, aj, j, ak, f, r, D, E, e, k, al, F int32
	var am, s, t, G, H, I, l, J, n, K, an, ao, L, N, O, ap int32
	var P, aq, ar, as, at, d, c, au, av, aw, ax, Q, u, g, h, ay int32
	var R, az, S, v, T, o, w, aA, U, p, aB, aC, aD, aE, V, x int32
	var aF, q, W, y, X, z, A, aG, Y, aH, i, aI, aJ, B, aK, Z int32
	var aa, aL, ab, ac, aM, aN, aO, aP, aQ, ad, aR, aS, aT, aU, aV, aW int32
	var aX, ae, aY, aZ, af, a0, a1, a2, a3 int32
	_, _, _, _ = aM, aR, aV, a0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ah == 1 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 96
	return
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto p
	}
	if C == 1 {
		goto q
	}
	f = l0 - -64
	r = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 8 {
		goto r
	}
	L = D
s:
	N = L & 255
	if N != 6 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	d = r
	c = at
c:
	au = Fn11659(m, l0+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto u
	}
	if d != 0 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if Q != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	if u == 0 {
		goto i
	}
	g = Fn27955(m, u)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	R = h + 16
	if g != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[49])) = 262
	*(*int32)(unsafe.Add(a, _consts[51])) = h
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g+R))) = uint8(az)
y:
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if S != -1 {
		q = S
		goto d
	}
	v = 0
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	if T == v {
		q = v
		goto d
	}
	o = T
z:
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if w != 0 {
		goto A
	}
B:
	U = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if U != 0 {
		o = U
		goto z
	}
	q = v
d:
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	if W != 0 {
		i = W
		goto e
	}
	y = 0
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	if X == y {
		i = y
		goto e
	}
	z = X
C:
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != 0 {
		goto D
	}
E:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if Y != 0 {
		z = Y
		goto C
	}
	i = y
e:
	if i == 0 {
		goto F
	}
	B = i
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	if aK&64 != 0 {
		goto H
	}
	aa = 262
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	if c == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL&64 != 0 {
		goto K
	}
	ab = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = Z
M:
	aM = Fn10029(m, 0, 25551864, b+16, ac, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
N:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aP == 1 {
		goto O
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aX != 1 {
		goto f
	}
	if c != 0 {
		goto P
	}
	ae = 8644872
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	Fn8924(m, 0, 2, 8923457, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aZ == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, _consts[58]))
	if 0 < ai {
		goto o
	}
	goto n
p:
	Fn9524(m, 1, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	return
q:
	d = 0
	c = 0
	goto c
j:
	d = E
	c = 0
	goto c
r:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if k == e {
		goto j
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if al&1 != 0 {
		goto S
	}
	I = k
T:
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(l == e)
	if l == e {
		n = J
		goto g
	}
	if l != 0 {
		I = l
		goto T
	}
	n = J
g:
	K = n
U:
	if K != 0 {
		goto V
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	L = ao
	goto s
S:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = am
	t = F - 1
X:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(G == e)
	if G == e {
		n = H
		goto g
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto X
	}
	n = H
	goto g
W:
	K = 0
	goto U
V:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	d = an
	c = 0
	goto c
t:
	if N == 1 {
		goto Y
	}
	O = Fn9542(m, f, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O != 0 {
		d = r
		c = O
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[59]))
	if P == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn9525(m, 6, 2, ar+16, 0, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
Y:
	d = r
	c = 0
	goto c
Z:
	Fn9525(m, 9, 2, 0, 35, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
v:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
	Fn9975(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	if Q == 0 {
		goto N
	}
	goto y
w:
	base.MemoryCopy(m, R, u, g)
	goto x
aa:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	if aC == 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if aD != 149 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aE != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	if V != 0 {
		x = V
		goto k
	}
h:
	x = p
k:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+20))
	q = aF
	goto d
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 1 {
		goto aa
	}
	goto B
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+68))
	x = aB
	goto k
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+104))
	i = aH
	goto e
D:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aG != 1 {
		goto ac
	}
	goto E
F:
	aI = *(*int32)(unsafe.Add(a, _consts[42]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	B = aJ
	goto G
H:
	aa = 6
	goto I
J:
	ac = 3
	goto M
K:
	ab = 6
	goto L
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[61]))
	if c != 0 {
		goto ad
	}
	ad = 0
ae:
	aR = Fn9980(m, aQ, ad, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aT != 1 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = Fn9976(m, aU, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto f
ad:
	ad = c + 16
	goto ae
P:
	ae = c + 16
	goto Q
R:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if af != 0 {
		goto af
	}
l:
	Fn10005(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
af:
	a0 = Fn9976(m, af, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a2 != 0 {
		goto b
	}
	goto l
	goto l
}
func Fn7377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, ap, b, z, A, aq, j, ar, B, C, as, D, at, k, E, F int32
	var au, G, H, l, av, aw, I, ax, ay, J, K, L, n, o, p, q int32
	var az, aA, N, O, aB, aC, aD, aE, aF, aG, aH, aI, r, f, P, Q int32
	var R, aJ, aK, aL, aM, aN, aO, S, aP, aQ, aR, aS, aT, aU, T, g int32
	var h, aV, U, aW, aX, aY, aZ, s, V, a0, c, t, W, a1, u, X int32
	var a2, Y, a3, Z, aa, a4, ab, v, ac, a5, a6, ad, a7, a8, ae, af int32
	var a9, ba, d, w, ag, bb, x, ah, bc, ai, bd, aj, ak, be, al, y int32
	var am, bf, bg, an, bh, bi, ao int32
	var e int64
	_ = aY
	i = 0
	ap = m.G0
	b = ap - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto i
	}
	j = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar != 6 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D != 0 {
		k = D
		goto e
	}
	at = *(*int32)(unsafe.Add(a, 12))
	G = 0
	H = at
k:
	if z == 1 {
		goto c
	}
	l = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 4 {
		goto l
	}
	I = 2
	ax = Fn9548(m, l, b+220, I)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto c
	}
	J = l
	K = I
	L = 0
m:
	n = 9
	o = J
	p = K
	q = L
f:
	Fn9525(m, n, p, 0, q, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 224
	return
c:
	if 4096 <= uint32(H) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if N&-1073746109 != 0 {
		goto o
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	aC = Fn9039(m, G+16, N&4284, b+168)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	switch aC + 3 {
	case 0:
		goto d
	default:
	case 3:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	A = 1
	Fn9524(m, A, 2)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		n = A
		o = i
		p = i
		q = i
		goto f
	}
a:
	return
e:
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = Fn27955(m, k+E)
	a = m.M
	if F == au {
		G = k
		H = F
		goto k
	}
	n = 9
	o = j
	p = 1
	q = E
	goto f
j:
	B = 1
	C = Fn9542(m, j, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto e
	}
	J = j
	K = B
	L = 16
	goto m
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aw
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8924(m, 0, 2, 8518176, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	O = 0
	Fn8924(m, O, 2, 8693467, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aG = Fn11253(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aI != 0 {
		goto r
	}
	d = b + 168
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != 0 {
		goto s
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak != 0 {
		goto u
	}
v:
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aF != 0 {
		goto q
	}
	goto d
r:
	r = 0
	f = r
	P = r
	Q = r
w:
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	if R == 0 {
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aJ == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+f)))
	aM = Fn8904(m, aL, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		s = 1
		goto x
	}
g:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if aO&64 != 0 {
		goto y
	}
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	T = *(*int32)(unsafe.Add(a, uint32(aU+f)))
	g = Fn27955(m, T)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	U = h + 16
	if g != 0 {
		goto A
	}
B:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(g+U))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = Fn11301(m, aX, b+152)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
h:
	s = P
x:
	V = Q + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(V) < uint32(a0) {
		f = f + 4
		P = s
		Q = V
		goto w
	}
	c = b + 168
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto C
	}
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa != 0 {
		goto E
	}
F:
	if s&1 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if a9 != 0 {
		goto b
	}
	Fn11314(m, af)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	S = b + 8
	base.MemoryFill(m, S, int32(0), int32(144))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+f)))
	aR = Fn12064(m, aQ, S)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aT&61440 != 16384 {
		goto h
	}
	goto z
A:
	base.MemoryCopy(m, U, T, g)
	goto B
C:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto G
	}
	Z = t
H:
	Fn27978(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto D
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = t + a1<<2
	X = W
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn27978(m, a2)
	a = m.M
	Y = X - 1
	if Y != 0 {
		u = u + 4
		X = Y
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = a3
	goto H
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != 0 {
		goto J
	}
	ae = aa
K:
	Fn27978(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto F
J:
	ab = 0
	v = ab
	ac = ab
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+v)))
	Fn27978(m, a6)
	a = m.M
	ad = ac + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ad) < uint32(a7) {
		v = v + 4
		ac = ad
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = a8
	goto K
s:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag != 0 {
		goto M
	}
	aj = w
N:
	Fn27978(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto t
M:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = w + bb<<2
	ah = ag
O:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn27978(m, bc)
	a = m.M
	ai = ah - 1
	if ai != 0 {
		x = x + 4
		ah = ai
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = bd
	goto N
u:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != 0 {
		goto P
	}
	ao = ak
Q:
	Fn27978(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto v
P:
	al = 0
	y = al
	am = al
R:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+y)))
	Fn27978(m, bg)
	a = m.M
	an = am + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(an) < uint32(bh) {
		y = y + 4
		am = an
		goto R
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = bi
	goto Q
}
func Fn8013(m *base.Module, l0 int32) {
	a := m.M
	var H, aC, h, aD, aE, aF, I, aG, b, q, J, K, L, r, N, aH int32
	var s, f, aI, O, i, t, P, c, aJ, u, v, Q, aK, R, aL, d int32
	var S, aM, aN, w, x, aO, T, y, U, j, k, aP, V, aQ, aR, W int32
	var z, X, A, l, aS, Y, aT, aU, Z, aV, n, aW, aX, aa, aY, ab int32
	var ac, aZ, a0, a1, a2, a3, B, a4, ad, a5, o, ae, af, C, a6, a7 int32
	var p, ag, a8, ah, a9, ai, ba, bb, bc, aj, ak, al, bd, D, be, bf int32
	var bg, am, an, bh, E, bi, bj, ao, F, bk, bl, G, ap, aq, bm, ar int32
	var bn, bo, as, bp, g, bq, e, br, at, bs, au, bt, av, bu, aw, ax int32
	var bv, ay, bw, az, aA, bx, by, aB, bz, bA, bB, bC, bD int32
	_, _, _, _, _, _ = aE, aM, aT, a0, bb, bi
	H = 0
	aC = m.G0
	h = aC - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	aD = *(*int32)(unsafe.Add(a, _consts[63]))
	if aD == H {
		goto k
	}
l:
	aG = m.G0
	b = aG - 16
	m.G0 = b
	q = h + 12
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if L != 0 {
		goto m
	}
n:
	if K != 0 {
		goto o
	}
p:
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if aB != 0 {
		goto q
	}
e:
	m.G0 = b + 16
	Fn9438(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
r:
	m.G0 = h + 16
	return
k:
	aE = 25552668
	aF = *(*int32)(unsafe.Add(a, _consts[64]))
	I = aF - 1
	*(*int32)(unsafe.Add(a, _consts[64])) = I
	if I != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	goto l
m:
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9484(m, r, 4080)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if N != 0 {
		r = N
		goto s
	}
	goto n
a:
	return
o:
	s = H
	f = K
t:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aI {
		goto u
	}
	az = s
v:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn9484(m, f, 4088)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aA != 0 {
		s = az
		f = aA
		goto t
	}
	goto p
u:
	O = 0
	i = s
	t = O
	P = O
w:
	c = f + t
	aJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	switch aJ - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		g = i
	}
c:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	if bq == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	at = br - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au == 26 {
		goto A
	}
	aw = e
	ax = au
B:
	if ax&-1008 != 0 {
		goto b
	}
	Fn11207(m, aw)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	ay = P + 1
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay < bw {
		i = g
		t = t + 16
		P = ay
		goto w
	}
	az = g
	goto v
f:
	g = 1
	goto c
y:
	if i&1 == 0 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bp | 256
	goto f
x:
	u = c + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if i&1 != 0 {
		a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
		*(*int32)(unsafe.Add(a, uint32(v)+4)) = a3 | 256
		goto f
	}
	Q = 0
	aK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	R = aK + 44
	aL = *(*int32)(unsafe.Add(a, _consts[42]))
	d = *(*int32)(unsafe.Add(a, uint32(aL)+272))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == Q {
		goto D
	}
	w = S
E:
	x = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(aO|w)<<2)))
	if T == -1 {
		goto F
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == d {
		A = y
		goto g
	}
	j = y
	k = U
G:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aP != w {
		goto d
	}
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != aQ {
		goto d
	}
	aR = Fn27942(m, k+16, d+16, V)
	a = m.M
	if aR == 0 {
		A = j
		goto g
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W == -1 {
		goto H
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != d {
		j = z
		k = X
		goto G
	}
	A = z
g:
	l = A
h:
	if l != 0 {
		goto I
	}
	Y = Q
J:
	aT = 25552652
	aU = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = aU + 1
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	n = 0
	Fn10032(m, Y, Z, aV, b, n, n, n, n)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aa = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = base.B2i32(aX == aa) | base.B2i32(aY != aa)
	if ab != 0 {
		goto K
	}
L:
	a0 = 25552652
	a1 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = a1 - 1
	Fn11796(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = ab
	goto c
D:
	aM = Fn11765(m, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = aN
	goto E
F:
	l = 0
	goto h
H:
	l = 0
	goto h
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = aS
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aZ | 256
	goto L
C:
	B = *(*int32)(unsafe.Add(a, uint32(c+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if ad&65280 != 0 {
		goto M
	}
N:
	o = c + 8
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = 0
	C = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	if a6&32 == af {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if a7 == 0 {
		goto i
	}
	p = ae + 40
	ag = af
O:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a8 == 0 {
		goto P
	}
	ah = p + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 | 2
P:
	ai = ag + 1
	ba = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if uint32(ai) < uint32(ba) {
		p = p + 16
		ag = ai
		goto O
	}
i:
	bb = 25552652
	bc = *(*int32)(unsafe.Add(a, _consts[63]))
	aj = 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bc + aj
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(al)+236))
	D = 0
	Fn10032(m, bd, ak, al, D, aj, b, D, D)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bf | bg
	if am != 0 {
		goto Q
	}
R:
	E = 0
	bi = 25552652
	bj = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = bj - 1
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	if bk&32 == E {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bl == 0 {
		goto j
	}
	G = ao + 40
	ap = E
S:
	aq = G + 4
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm & -3
	ar = ap + 1
	bn = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if uint32(ar) < uint32(bn) {
		G = G + 16
		ap = ar
		goto S
	}
j:
	Fn11796(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = base.B2i32(am != E)
	goto c
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a5 + 1
	goto N
Q:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bh | 256
	goto R
z:
	Fn11795(m, e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bt&2 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = av
	ax = bu
	goto B
q:
	Fn11312(m, aB)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	Fn9482(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, y, c, j, z, k, A, d, l, n, o, B, C, D, E, F int32
	var p, e, G, b, q, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, s int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, t, aC, aD, aE, aF, f, u, aG, aH, aI, g int32
	var aJ, v, aK, w, x, h, aL int32
	_, _, _, _ = J, aa, aj, az
	i = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	j = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != j {
		goto e
	}
	d = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 4 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	e = p
g:
	G = m.G0
	b = G - 80
	m.G0 = b
	if e < 0 {
		goto h
	}
	if uint32(e) < 65536 {
		f = 0
		goto c
	}
	s = Fn11253(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	ai = *(*int32)(unsafe.Add(a, _consts[66]))
	aj = Fn9569(m, b - -64, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[66]))
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9651(m, al, am, 8435126, 7, 9355702)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	ap = Fn9970(m, ao, 8846458)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	ar = *(*int32)(unsafe.Add(a, _consts[66]))
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, _consts[42]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	Fn9644(m, ar, as, au, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[66]))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9648(m, aw, ax, 8805118, 7, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn11300(m, s, b - -64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8448181
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8846458
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9258561
	aB = *(*int32)(unsafe.Add(a, _consts[68]))
	t = Fn10001(m, aB, 0, 8558530, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Fn9645(m, aD, t, 8515591, 6, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = -1
c:
	m.G0 = b + 80
	if f == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9649(m, aG, u, 8448181, 4, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if v&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
b:
	m.G0 = c + 16
	return
d:
	Fn9525(m, w, h, 0, h, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
e:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		w = j
		x = i
		h = i
		goto d
	}
a:
	return
f:
	n = 1
	if l == n {
		goto j
	}
	D = Fn9548(m, d, c+12, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		w = 9
		x = d
		h = n
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = F
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Fn9646(m, B, o, 8448181, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
h:
	q = Fn11253(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	J = Fn9569(m, b - -64, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9651(m, L, N, 8435126, 7, 9355702)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	Q = Fn9970(m, P, 8891356)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = *(*int32)(unsafe.Add(a, _consts[42]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	Fn9644(m, S, T, V, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9648(m, X, Y, 8805118, 7, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn11300(m, q, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8448181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8891356
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9258561
	ac = *(*int32)(unsafe.Add(a, _consts[68]))
	r = Fn10001(m, ac, 0, 8558530, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn9645(m, ae, r, 8515591, 6, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var e, E, f, g, F, G, n, H, k, q, I, J, K, r, L, N int64
	var O, s, P, Q, R, o, S int64
	var T, d, t, U, h, V, W, u, X, Y, i, v, l, w, Z, aa int32
	var x, ab, p, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, an int32
	var ao, ap, aq, ar, as, z, at, A, b, au, B, av, aw, ax, ay, az int32
	var aA, c, j, aB, C, aC, aD, D, aE, aF, aG, aH int32
	_, _, _ = ak, ar, aF
	e = l3
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&2 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto d
	}
	h = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(W) <= uint32(V) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u <= 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	i = X + Y*(u-1)
i:
	v = t & 512
	if v != 0 {
		goto j
	}
	f = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ad != 0 {
		goto l
	}
m:
	if v == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	y = Fn27955(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(e)
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(f)
	g = e - f
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(g)
	ar = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, ap-1, 0, 9228414, d+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = l0 + 96
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	A = Fn11250(m, z, at, y)
	a = m.M
	if A != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	B = Fn11290(m, z, au, y, d+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if aw&128 != 0 {
		goto p
	}
	az = Fn9467(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
c:
	j = l0 + 36
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C <= 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	D = aC + aD*(C-1)
s:
	S = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S + e
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE - 1
	aF = Fn11746(m, j, d+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH - 1
d:
	m.G0 = d + 48
	return 0
h:
	i = 0
	goto i
j:
	l = l0 + 36
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w <= 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	x = Z + aa*(w-1)
u:
	E = *(*int64)(unsafe.Add(a, uint32(x)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab - 1
	f = E
	goto k
t:
	x = 0
	goto u
l:
	ae = Fn27955(m, p)
	a = m.M
	af = Fn11250(m, l0+52, p, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, ai-1, 0, 8560384, d)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	return 0
o:
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if uint64(f) < uint64(F) {
		goto v
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(f) <= uint64(G) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	k = n + 1
	q = base.I64_div_u_s(n*H+f, k)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(g) < uint64(I) {
		goto w
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(g) <= uint64(J) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_div_u_s(K*n+g, k)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if uint64(e) < uint64(L) {
		goto x
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if uint64(e) <= uint64(N) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
g:
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	s = base.I64_div_u_s(O*n+e, k)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	if uint64(k) < 11 {
		goto c
	}
	if uint64(q) < uint64(f) {
		goto y
	}
z:
	if uint64(r) < uint64(g) {
		goto A
	}
B:
	if uint64(e) <= uint64(s) {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R + 1
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	goto e
w:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	goto g
y:
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P + 1
	goto z
A:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q + 1
	goto B
p:
	ax = Fn9436(m, 104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
	goto q
r:
	D = 0
	goto s
}
func Fn9994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, aq, ar, c, as, at, au, av, j, C, k, aw, l, ax, ay int32
	var D, az, E, F, f, G, H, I, aA, n, J, g, o, K, L, aB int32
	var p, aC, aD, h, N, q, O, P, aE, r, s, t, aF, aG, aH, Q int32
	var aI, R, S, aJ, u, T, v, aK, w, aL, aM, U, aN, V, W, X int32
	var Y, aO, aP, aQ, Z, aR, aS, d, aT, x, aa, y, aU, z, aV, aW int32
	var ab, aX, ac, i, ad, ae, aY, aZ, af, ag, A, e, a0, a1, a2, ah int32
	var a3, ai, aj, ak, B, a4, a5, a6, al, a7, am, an, a8, a9, ba, bb int32
	var ao, bc int32
	var bd, be int64
	_, _, _, _, _, _ = ax, aG, aL, aV, a1, a5
	ap = m.G0
	b = ap - 32
	m.G0 = b
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq == 10 {
		goto c
	}
	c = l0
d:
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	at = Fn11742(m, l1, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch av - 7 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	m.G0 = b + 32
	return
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ar + 8
	goto d
a:
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	d = m.T0[aS].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aa + 7
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(y) < uint32(aU) {
		ac = x
		i = y
		ad = aa
		goto i
	}
	z = y
j:
	aV = Fn11736(m, l1, z, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	i = z
	ad = aX
i:
	ae = ac + ad
	aY = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(ae)+19)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aZ
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	ag = d + 16
	A = Fn27955(m, ag)
	a = m.M
	e = A + i
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a0) <= uint32(e) {
		goto k
	}
	ai = i
	aj = af
l:
	if A != 0 {
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = e
	B = e + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= uint32(B) {
		goto o
	}
	am = ak
	an = e
p:
	a8 = 41
	*(*uint8)(unsafe.Add(a, uint32(an+am)+16)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = B
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ba&64 != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = bb - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = T + 5
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(v) < uint32(aK) {
		V = u
		W = v
		X = T
		goto r
	}
	w = v
s:
	aL = Fn11736(m, l1, w, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = U
	W = w
	X = aN
r:
	Y = V + X
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+20)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = W
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = C + 13
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(aw) {
		E = j
		F = C
		f = k
		goto u
	}
	l = k
v:
	ax = Fn11736(m, l1, l, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = D
	F = az
	f = l
u:
	G = E + F
	bd = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(G)+21)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = be
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f
	I = b + 31
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if n < 0 {
		goto w
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	h = n
	N = I
x:
	q = N - 1
	O = 10
	P = base.I32_div_u_s(h, O)
	aE = h - P*O | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aE)
	if 9 < uint32(h) {
		h = P
		N = q
		goto x
	}
	r = q
y:
	s = I - r
	t = s + f
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aF) <= uint32(t) {
		goto z
	}
	R = f
	S = H
A:
	if s != 0 {
		goto B
	}
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = t
	goto b
t:
	l = 13
	goto v
w:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(J)
	g = J - n
	o = b + 30
D:
	K = 10
	L = base.I32_div_u_s(g, K)
	aB = g - L*K | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aB)
	p = o - 1
	if 9 < uint32(g) {
		g = L
		o = p
		goto D
	}
	aC = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aC)
	r = p
	goto y
z:
	aG = Fn11736(m, l1, t, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aI
	S = Q
	goto A
B:
	base.MemoryCopy(m, R+S+16, r, s)
	goto C
q:
	w = 5
	goto s
h:
	z = 7
	goto j
k:
	a1 = Fn11736(m, l1, e, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = a3
	aj = ah
	goto l
m:
	base.MemoryCopy(m, ai+aj+16, ag, A)
	goto n
o:
	a5 = Fn11736(m, l1, B, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = al
	an = a7
	goto p
}
func Fn10352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, U, n, v, w, V, h, o, x, y, z, A, f, c, W int32
	var B, X, Y, Z, aa, d, C, D, ab, E, ac, F, ad, b, ae, af int32
	var ag, ah, ai, G, aj, ak, al, g, am, i, an, j, H, I, ao, ap int32
	var e, aq, p, J, ar, as, k, at, au, av, aw, l, ax, q, ay, az int32
	var r, K, aA, aB, aC, s, aD, L, aE, N, aF, aG, aH, aI, t, aJ int32
	var O, aK, P, aL, aM, aN, aO, aP, u, aQ, Q, aR, R, aS, aT, aU int32
	var aV int32
	_ = av
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + U
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 12 {
		goto l
	}
	h = n
	o = v
m:
	x = o & 255
	if x != 7 {
		goto n
	}
	f = h
o:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(W) < 2 {
		goto p
	}
	B = Fn11278(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		g = B
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z - 1
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aa
c:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10355(m, g, am, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if H&6 != 0 {
		goto q
	}
	switch H - 1 {
	case 0:
		goto r
	default:
		e = 0
	case 7:
		goto s
	}
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aq != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	J = p + 8
	ar = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ar == 0 {
		k = J
		goto g
	}
	Fn10346(m, p, e, l1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = J
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + az
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if K&65280 == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aB&6 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aD == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aE - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aQ == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aR - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = m.G0
	m.G0 = aV + 32
	return aU + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	h = w
	o = V
	goto m
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aH&6 == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aJ == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 1
	goto b
j:
	D = C & 255
	if D == 8 {
		goto u
	}
	if uint32(D) <= 2 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10354(m, d, ak, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
n:
	if x != 10 {
		d = h
		C = o
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A != 7 {
		d = z
		C = A
		goto j
	}
	f = z
	goto o
p:
	g = c
	goto c
a:
	return 0
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ac == 1 {
		goto w
	}
	F = 0
x:
	Fn10353(m, ab, E+F, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
w:
	F = 16
	goto x
v:
	b = Fn11253(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if af != 2 {
		g = b
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ai - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
q:
	e = l0 + j
	goto d
s:
	I = l0 + j
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ao != 0 {
		e = I
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = 25636024
	goto d
r:
	e = j
	goto d
g:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[76])))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = k
	goto t
}
func Fn10389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, K, b, t, u, L, v, j, N, O, w, P, g, o, Q, R int32
	var p, S, T, U, h, V, W, k, X, Y, Z, aa, ab, x, l, ac int32
	var ad, y, ae, af, f, z, A, B, ag, ah, c, ai, aj, ak, al, am int32
	var an, ao, ap, i, aq, ar, C, as, q, D, at, au, d, av, r, aw int32
	var ax, s, E, ay, e, az, F, aA, G, aB, H, aC, I, J, aD int32
	var aE, aF int64
	n = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 8 {
		goto k
	}
	v = l0
l:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 6 {
		goto m
	}
	w = Fn11646(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = w
	o = w
n:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	p = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, o, 1, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ab != 15 {
		x = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g == 0 {
		f = l
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 != 0 {
		f = l
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		f = l
		goto d
	}
	Fn9438(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = l
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if z != 12 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ai&1 == 0 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj == 10 {
		goto g
	}
	ak = Fn10377(m, c, l2, b+12, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = l4 + ax
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	F = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 26 {
		goto r
	}
	I = e
	J = G
s:
	if J&-1008 != 0 {
		goto e
	}
	Fn11207(m, I)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return
i:
	Fn10314(m, l0, l1, l3, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	f = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	goto b
k:
	if t != 10 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if L != 8 {
		goto i
	}
	v = u + 8
	goto l
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = n
	o = O
	goto n
a:
	return
o:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	h = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, o, 1, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == b+16 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa == 0 {
		x = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto b
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 1 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(h))) = aE
	Fn9481(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	A = 25636024
	if z == 15 {
		d = A
		goto c
	}
	B = 0
	Fn11869(m, B, 8492070, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = A
	goto c
g:
	if f == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if am&33554431 == 0 {
		goto j
	}
	an = Fn10408(m, f, c, l2, b+12, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto c
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ap != 10 {
		goto u
	}
	if c == l2 {
		d = c
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	q = C
	D = as + 1
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if at != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	d = c
	goto c
u:
	i = Fn9460(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aF
	q = i
	D = 2
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	goto x
q:
	Fn11795(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
r:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aB&2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = aC
	goto s
}
func Fn10524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, e, J, j, n, K, s, L, d, t, u, N, k, O, P, Q int32
	var o, R, v, S, w, T, U, g, V, x, W, X, p, Y, y, Z int32
	var b, h, z, aa, ab, l, q, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var ak, al, i, am, an, B, ao, ap, aq, ar, as, C, at, D, au, av int32
	var E, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, F int32
	var aG, aH int64
	var c, G, r, H float64
	_, _ = az, aD
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + J
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K&1 != 0 {
		goto h
	}
	if n&255 != 10 {
		b = j
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x == 0 {
		goto i
	}
	p = g + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if Y == 0 {
		b = p
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
	b = p
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if z == 6 {
		E = h
		goto e
	}
	switch z - 1 {
	case 0:
		goto j
	case 1:
		f = 0
		goto b
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 8:
		goto n
	}
	Fn10540(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if as == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = aF + 28
o:
	m.G0 = e + 32
	return F
h:
	if n&255 == 12 {
		goto p
	}
	d = j
	t = n
q:
	if t&255 == 10 {
		goto r
	}
	k = Fn9460(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149698
	aG = *(*int64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = k
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if R == 0 {
		b = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		b = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = d
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	d = s
	t = L
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	goto s
a:
	return 0
i:
	aH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
	Fn9481(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = e + 16
	goto c
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	aD = Fn11302(m, aC, f, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = Fn11285(m, ax, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
n:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	Fn11863(m, 2, 9241943, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = aq
	goto b
m:
	c = *(*float64)(unsafe.Add(a, uint32(h)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	i = base.I32_trunc_sat_f64_s(c)
f:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		f = i
		goto b
	}
	Fn11643(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = i
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q&65280 != 0 {
		goto v
	}
w:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if af == 0 {
		E = 25641172
		goto e
	}
	if q&65280 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = aj
	goto o
k:
	f = 1
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	f = aa
	goto b
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto w
t:
	Fn11644(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	goto f
u:
	Fn11644(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(r, float64(0)) != 0 {
		goto x
	}
	H = r
y:
	i = base.I32_trunc_sat_f64_u(H)
	goto f
x:
	H = base.F64_add(base.F64_ceil(r), G)
	goto y
}
func Fn10557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, d, af, s, ag, o, t, E, F, G, j, h, ah, H, ai, aj int32
	var ak, al, b, e, I, f, u, p, am, v, w, i, J, x, K, y int32
	var L, z, N, O, P, A, an, Q, B, R, S, q, ao, g, ap, aq int32
	var ar, as, at, au, av, aw, ax, k, ay, az, aA, T, aB, aC, aD, aE int32
	var aF, aG, U, aH, aI, aJ, aK, aL, l, aM, aN, aO, V, W, aP, C int32
	var aQ, aR, X, r, Y, aS, Z, aT, aU, aa, aV, aW, aX, n, ab, aY int32
	var aZ, a0 int32
	var c, ac, D, ad float64
	_, _, _, _ = aq, aE, aM, aY
	ae = m.G0
	d = ae - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ag
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if t != 7 {
		goto l
	}
	j = o
m:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto n
	}
	H = Fn11278(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		b = H
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	b = al
g:
	e = s
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 6 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		l = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto q
	}
r:
	v = f + 16
	w = d + 12
	i = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = base.B2i32(J == 45)
	K = v + x
	y = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = i
		goto c
	}
	L = p - x
	if 10 < L {
		g = i
		goto c
	}
	if base.B2i32(L == 10)&base.B2i32(51 <= y) != 0 {
		g = i
		goto c
	}
	z = y - 48
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	if J == 45 {
		goto s
	}
	N = 1
t:
	if p != N {
		goto u
	}
	q = z
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ao == 45 {
		goto w
	}
	if q < 0 {
		g = i
		goto c
	}
x:
	g = 1
c:
	if g == 0 {
		l = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = Fn11311(m, b, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return a0 + 28
h:
	aY = Fn11311(m, b, ab)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ab = n
	goto h
i:
	if W == 0 {
		goto y
	}
	C = V
z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aQ == 0 {
		goto A
	}
	X = s
B:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if r != 8 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	m.T0[aW].(func(*base.Module, int32, int32))(m, aa, X)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
l:
	if t != 10 {
		V = o
		W = t
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G != 7 {
		V = F
		W = G
		goto i
	}
	j = F
	goto m
n:
	b = h
	goto g
a:
	return 0
D:
	Fn10552(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
d:
	aM = Fn11308(m, b, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	Fn10093(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[77]))
	l = aL
	goto d
F:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	Fn11863(m, 2, 9241943, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	n = aJ
	goto e
G:
	n = 1
	goto e
H:
	n = 0
	goto e
I:
	aD = *(*int32)(unsafe.Add(a, _consts[77]))
	aE = Fn11308(m, b, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
J:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 == 0 {
		goto K
	}
L:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto M
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto N
	}
	k = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(c, base.F64_convert_i32_s(k)) != 0 {
		goto f
	}
	Fn11643(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if az&64 != 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	T = aA - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto k
	}
	Fn11314(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
O:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	e = at + 8
	goto o
P:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	n = as
	goto e
p:
	switch I {
	case 0:
		goto E
	case 1:
		goto I
	case 2:
		goto H
	case 3:
		goto G
	case 4:
		goto P
	case 5:
		goto J
	default:
		goto D
	case 9:
		goto F
	case 10:
		goto O
	}
q:
	if u != 45 {
		l = f
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((am-58)&255) < 246 {
		l = f
		goto d
	}
	goto r
s:
	N = 2
	goto t
u:
	O = x ^ -1 + p
	P = z
	A = K + 1
Q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = (an - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto c
	}
	B = P*10 + Q
	*(*int32)(unsafe.Add(a, uint32(w))) = B
	R = 1
	S = O - R
	if S != 0 {
		O = S
		P = B
		A = A + R
		goto Q
	}
	q = B
	goto v
w:
	if q-1 < 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - q
	goto x
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto L
M:
	Fn11644(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 0
	goto j
N:
	Fn11644(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ac = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ac)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto R
	}
	ad = D
S:
	k = base.I32_trunc_sat_f64_u(ad)
	goto j
R:
	ad = base.F64_add(base.F64_ceil(D), ac)
	goto S
k:
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	if aC == 0 {
		ab = k
		goto h
	}
	goto b
y:
	Fn10091(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = 25636024
	goto z
A:
	Fn10093(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = 25636024
	goto B
C:
	if r == 6 {
		goto T
	}
	if 3 <= uint32(r) {
		goto U
	}
	if r != 2 {
		goto b
	}
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
T:
	Y = 0
	Fn11869(m, Y, 8508018, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
U:
	Z = 0
	Fn11869(m, Z, 8839765, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, ad, ae, af, ag, b, E, ah, p, F, G, ai, q, H, I, J int32
	var aj, K, c, ak, e, al, r, f, am, d, L, N, an, s, ao, ap int32
	var aq, ar, as, t, at, u, au, O, av, aw, ax, ay, g, P, az, Q int32
	var aA, v, i, w, R, aB, S, x, T, k, l, aC, U, aD, aE, V int32
	var y, W, z, n, X, aF, aG, A, aH, aI, aJ, h, aK, aL, o, aM int32
	var aN, aO, aP, aQ, Y, aR, Z, aS, B, aT, aa, aU, j, aV, C, D int32
	var aW, ab, aX, aY, aZ, a0 int32
	var a1 int64
	ac = m.G0
	m.G0 = ac - 32
	ad = m.G0
	if ad < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + ag
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ah
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if F == 12 {
		goto l
	}
	q = p
	H = F
m:
	I = H & 255
	if I != 8 {
		goto n
	}
	K = q
o:
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = ae + af
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == al {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	A = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, X, 5, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if A == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	switch aQ {
	case 0:
		goto r
	default:
		Y = A
	case 15:
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if aS == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = aT - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aV != 12 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if ab&65280 == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aX + 1
f:
	Fn11795(m, B)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = m.G0
	m.G0 = a0 + 32
	return aZ + 28
k:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	q = G
	H = ai
	goto m
n:
	if I != 10 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aj != 8 {
		goto g
	}
	K = J + 8
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= r {
		goto u
	}
	if 0 < r {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(P) {
		goto v
	}
	v = g
w:
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	S = *(*int32)(unsafe.Add(a, uint32(w+(R|aB)<<2)))
	if S == -1 {
		goto x
	}
	x = S + w
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if T == i {
		z = x
		goto h
	}
	k = x
	l = T
y:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aC != R {
		goto d
	}
	if l == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != aD {
		goto d
	}
	aE = Fn27942(m, l+16, i+16, U)
	a = m.M
	if aE == 0 {
		z = k
		goto h
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == -1 {
		goto z
	}
	y = V + w
	W = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if W != i {
		k = y
		l = W
		goto y
	}
	z = y
h:
	n = z
i:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
u:
	f = r + c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if am == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 == 0 {
		goto A
	}
B:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 8 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&128 != 0 {
		goto D
	}
	Fn10064(m, d, 8405026)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
A:
	N = *(*int32)(unsafe.Add(a, _consts[78]))
	if N == 0 {
		goto F
	}
	s = N
G:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s == ao {
		goto H
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ap&8 == 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	as = Fn11543(m, ar, s)
	a = m.M
	t = as
j:
	if t != 0 {
		goto a
	}
	goto B
F:
	an = Fn10026(m)
	a = m.M
	s = an
	goto G
H:
	t = 1
	goto j
I:
	t = 0
	goto j
C:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if O&65280 == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
	goto a
D:
	Fn10062(m, d)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto E
	}
b:
	return 0
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if az&64 == 0 {
		goto J
	}
K:
	Q = Fn11278(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	v = Q
	goto w
J:
	*(*int32)(unsafe.Add(a, uint32(g))) = P - 1
	goto K
x:
	n = 0
	goto i
z:
	n = 0
	goto i
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	h = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, X, 5, e, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if b == h {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	if aP == 0 {
		Y = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
L:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aL != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM != 1 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(h))) = a1
	Fn9481(m, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
}
func Fn11042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, I, J, s, d, g, h, K, L, i, N, O, P, b, e int32
	var j, k, Q, R, l, S, T, U, c, V, W, X, n, Y, t, Z int32
	var u, aa, ab, ac, ad, o, ae, v, af, w, ag, ah, ai, aj, x, y int32
	var p, ak, al, z, am, A, an, ao, ap, aq, ar, as, at, au, q, av int32
	var B, aw, C, ax, ay, az, aA, aB, aC, r, aD, D, aE, E, aF, aG int32
	var aH, aI, F, aJ, aK, aL, G, aM int32
	_ = aH
	f = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto k
	}
	switch g - 1 {
	case 0:
		goto l
	default:
		b = f
	case 7:
		goto m
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto n
	}
	switch j - 1 {
	case 0:
		goto o
	default:
		c = f
	case 7:
		goto p
	}
c:
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if V != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, _consts[79]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(aj+x<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if p&1 != 0 {
		goto r
	}
	z = p
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if am == 1 {
		goto t
	}
	A = 25641160
u:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(z+an<<2)))
	if ao != 3 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+x<<2)))
	m.T0[ar].(func(*base.Module, int32, int32, int32))(m, s, b, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if at&6 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if av == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aw - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if az&6 == 0 {
		goto g
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aB&6 == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aD == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aE - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	aH = 25491588
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
	F = aI - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = F
	if F == 0 {
		goto x
	}
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aJ == 1 {
		goto z
	}
i:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = aL + 28
A:
	aM = m.G0
	m.G0 = aM + 32
	return G
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 2 {
		goto B
	}
	h = l0 + d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K != 10 {
		b = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	b = L + 8
	goto b
B:
	b = l0 + d
	goto b
m:
	i = l0 + d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch N {
	case 0:
		goto C
	default:
		b = i
		goto b
	case 10:
		goto D
	}
l:
	b = d
	goto b
D:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	b = P + 8
	goto b
C:
	Fn10097(m, d, l0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = 25636024
		goto b
	}
a:
	return 0
n:
	if j == 2 {
		goto E
	}
	k = l0 + e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Q != 10 {
		c = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	c = R + 8
	goto c
E:
	c = l0 + e
	goto c
p:
	l = l0 + e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch S {
	case 0:
		goto F
	default:
		c = l
		goto c
	case 10:
		goto G
	}
o:
	c = e
	goto c
G:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	c = U + 8
	goto c
F:
	Fn10097(m, e, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 25636024
	goto c
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if W&6 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Z - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ac&6 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ae == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	w = af - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ai
	goto A
r:
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+p)))
	z = al
	goto s
t:
	A = 25641164
	goto u
v:
	Fn10071(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
z:
	Fn10106(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn11663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, e, o, N, O, P, Q, b, R, S, c, p, T, q, h, r int32
	var n, U, V, W, s, X, t, Y, Z, aa, ab, ac, u, ad, ae, af int32
	var ag, ah, ai, v, aj, w, x, ak, al, y, am, an, ao, ap, aq, ar int32
	var z, as, A, at, i, j, k, f, au, B, C, av, g, D, aw, ax int32
	var ay, az, E, F, aA, l, G, aB, H, I, aC, J, aD, K, aE, aF int32
	var d int32
	L = m.G0
	e = L - 16
	m.G0 = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o != 4 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O != 4 {
		b = l1
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q | P
d:
	d = 0
b:
	m.G0 = e + 16
	return d
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 10 {
		goto l
	}
	c = l2
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch p - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if p != 8 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	u = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	if u == 0 {
		goto e
	}
	ad = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, b, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = 0
		goto b
	}
e:
	af = Fn11631(m, b, e+15)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ah != 1 {
		w = af
		goto i
	}
	Fn11650(m, 8389058, b, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = -1
	if l0 == b {
		d = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = v
	goto b
k:
	if o != 10 {
		b = l1
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = N + 8
	goto c
l:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = S + 8
	goto m
f:
	f = Fn9485(m, j&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if av != 0 {
		goto p
	}
	l = B
q:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = aB - l + 1
	if H != 0 {
		goto r
	}
s:
	if l0 != b {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aC == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 4 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	A = as
u:
	if l0 == b {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = A | w
	goto d
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aj
	goto i
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T != 6 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(h) < uint32(n) {
		goto x
	}
	if h != 1 {
		goto y
	}
	if n != 1 {
		i = b
		j = h
		k = c
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if l0 != b {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if W == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32((U|V)&255<<2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	goto d
x:
	i = c
	j = n
	k = b
	goto f
y:
	i = b
	j = h
	k = c
	goto f
a:
	return 0
t:
	if x != 8 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	y = *(*int32)(unsafe.Add(a, uint32(al)+92))
	if y == 0 {
		goto j
	}
	am = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, b, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = 0
		goto b
	}
j:
	ao = Fn11631(m, c, e+14)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if aq != 1 {
		A = ao
		goto u
	}
	Fn11650(m, 8389058, b, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = -1
	if l0 == b {
		d = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = z
	goto b
v:
	Fn11796(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
p:
	g = 16
	D = C
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+g))))
	az = aw | ay
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(az)
	E = g + 1
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(g-15) < uint32(aA) {
		g = E
		D = F
		goto z
	}
	l = E - 16
	goto q
r:
	I = 16
	base.MemoryCopy(m, l+f+I, G+l+I, H)
	goto s
}
func Fn11723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, d, g, A, B, aq, e, ar, as, C, D, E, F, G, H, q int32
	var at, r, s, I, J, K, L, t, N, O, P, au, k, Q, av, f int32
	var R, h, aw, ax, S, j, b, ay, T, U, V, az, aA, u, v, aB int32
	var W, w, X, l, n, aC, Y, aD, aE, Z, x, aa, y, o, aF, aG int32
	var ab, aH, ac, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, ad, aR, aS int32
	var aT, ae, aU, af, aV, ag, ah, aW, p, ai, aX, i, aj, ak, aY, aZ int32
	var z, al, a0, am, a1, a2, an, a3, ao int32
	_, _, _ = aw, az, aM
	ap = m.G0
	d = ap - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto k
	}
l:
	B = g
m:
	aq = *(*int32)(unsafe.Add(a, uint32(B)+24))
	e = Fn11256(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn11264(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	if g != 0 {
		goto n
	}
	H = C
o:
	q = Fn9485(m, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g != 0 {
		goto p
	}
q:
	Fn9438(m, q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ai == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = aX
	aj = ai
	ak = 0
r:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aY&4 != 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = aZ
	al = i + 24
t:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch a0 {
	case 0, 12:
		goto f
	default:
	}
	am = Fn11284(m, e, z, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if a2 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a3 + 1
f:
	ao = aj - 1
	if ao != 0 {
		i = al
		aj = ao
		ak = z
		goto r
	}
d:
	m.G0 = d + 32
	return e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		B = A
		goto m
	}
	goto l
a:
	return 0
n:
	D = C
	E = g
u:
	F = D + 4
	G = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if G != 0 {
		D = F
		E = G
		goto u
	}
	H = F
	goto o
p:
	r = q
	s = g
	I = 0
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if K != 0 {
		r = r + 4
		s = K
		I = J
		goto v
	}
	L = g + 88
	t = J
w:
	N = t - 1
	O = *(*int32)(unsafe.Add(a, uint32(q+N<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+108))
	if P != 0 {
		goto x
	}
y:
	if 2 <= t {
		t = N
		goto w
	}
	goto q
x:
	au = *(*int32)(unsafe.Add(a, uint32(O)+104))
	k = au
	Q = P * 24
z:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if av == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R&16 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R&2 == 0 {
		c = h
		goto c
	}
	aw = Fn9852(m, h, d+16, d+12, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = Fn27955(m, S)
	a = m.M
	b = Fn9485(m, j&-8+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	T = b + 16
	if j != 0 {
		goto A
	}
B:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(j+T))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == U {
		goto C
	}
	u = V
D:
	v = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v+(aB|u)<<2)))
	if W == -1 {
		goto E
	}
	w = W + v
	X = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if X == b {
		y = w
		goto g
	}
	l = w
	n = X
F:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != u {
		goto e
	}
	if n == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != aD {
		goto e
	}
	aE = Fn27942(m, n+16, b+16, Y)
	a = m.M
	if aE == 0 {
		y = l
		goto g
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto G
	}
	x = Z + v
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aa != b {
		l = x
		n = aa
		goto F
	}
	y = x
g:
	o = y
h:
	if o == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if aG&1 == 0 {
		goto i
	}
	c = b
c:
	if l1 != 0 {
		goto H
	}
I:
	if l2 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aM = Fn11285(m, e, c, d+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == aT {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae&64 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	if ae&128 != 0 {
		goto L
	}
	Fn9438(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	ag = 24
	ah = Q - ag
	if ah != 0 {
		k = k + ag
		Q = ah
		goto z
	}
	goto y
A:
	base.MemoryCopy(m, T, S, j)
	goto B
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab&64 != 0 {
		c = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = aH - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		c = h
		goto c
	}
	if ab&128 != 0 {
		goto M
	}
	Fn9438(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = h
	goto c
C:
	az = Fn11765(m, b)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = aA
	goto D
E:
	o = 0
	goto h
G:
	o = 0
	goto h
M:
	Fn27978(m, b)
	a = m.M
	c = h
	goto c
H:
	aJ = Fn11545(m, l0, c, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto j
	}
	goto I
N:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aO)+8)))
	if aP == 0 {
		goto O
	}
P:
	ad = Fn11289(m, e, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0 + aS
	goto j
J:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aL == 0 {
		goto N
	}
	goto K
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ | 32
	goto P
L:
	Fn27978(m, c)
	a = m.M
	goto b
s:
	z = ak
	al = i + 16
	goto t
}
func Fn11920(m *base.Module, l0 int32) {
	a := m.M
	var b, U, V, W, X, c, p, d, q, u, v, j, Y, Z, w, r int32
	var x, y, k, aa, ab, z, ac, A, B, l, f, C, s, ad, D, E int32
	var t, ae, F, n, g, af, ag, G, H, I, J, K, ah, ai, L, N int32
	var aj, ak, o, al, am, O, h, an, ao, P, i, ap, aq, Q, ar, R int32
	var e, S, as, T int32
	_, _, _ = V, X, aj
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = Fn12020(m, U, 3)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = Fn12021(m, W)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	p = c + 4
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1023 < d {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto a
	}
	u = c + 8
	v = u + q<<2
	j = u
l:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == Y {
		goto m
	}
	w = j + 4
	if uint32(w) < uint32(v) {
		j = w
		goto l
	}
a:
	if 1023 < d {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if r == 0 {
		goto b
	}
	x = c + 4108
	y = x + r<<2
	k = x
n:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == aa {
		goto o
	}
	z = k + 4
	if uint32(z) < uint32(y) {
		k = z
		goto n
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if ac == d {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto c
	}
	Fn27978(m, g)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto v
	}
w:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K != 0 {
		goto x
	}
y:
	Fn11312(m, b+108)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	Fn11312(m, b+152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if L != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if 0 <= N {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn27978(m, ak)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	O = am - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto f
	}
	Fn27978(m, o)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h != 0 {
		goto D
	}
E:
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i != 0 {
		goto F
	}
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if ar != 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if R == 0 {
		goto g
	}
	e = R
H:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if T == e {
		goto h
	}
	Fn27978(m, T)
	a = m.M
h:
	Fn27978(m, e)
	a = m.M
	if S != 0 {
		e = S
		goto H
	}
g:
	Fn27978(m, b)
	a = m.M
	return
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = q - 1
	Z = *(*int32)(unsafe.Add(a, uint32(v-4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = r - 1
	ab = *(*int32)(unsafe.Add(a, uint32(y-4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	goto b
p:
	if d <= 0 {
		n = d
		goto d
	}
	A = c + 4108
	B = c + 8
	l = d
I:
	f = l - 1
	if 1024 < uint32(l) {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if E == 0 {
		goto i
	}
	t = A
L:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae == f {
		n = f
		goto d
	}
	F = t + 4
	if uint32(F) < uint32(A+E<<2) {
		t = F
		goto L
	}
i:
	if 1 < l {
		l = f
		goto I
	}
	n = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = n
	goto q
J:
	s = B
M:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if ad == f {
		n = f
		goto d
	}
	D = s + 4
	if uint32(D) < uint32(B+C<<2) {
		s = D
		goto M
	}
	goto K
r:
	Fn27978(m, H)
	a = m.M
	goto s
t:
	Fn27978(m, I)
	a = m.M
	goto u
v:
	Fn27978(m, J)
	a = m.M
	goto w
x:
	Fn27978(m, K)
	a = m.M
	goto y
e:
	return
z:
	Fn27978(m, L)
	a = m.M
	goto A
B:
	aj = Fn12021(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = -1
	goto C
D:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	P = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	Fn27978(m, h)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto E
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ap&64 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = aq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto k
	}
	Fn27978(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto G
}
func Fn12291(m *base.Module, l0 int32) {
	a := m.M
	var S, c, f, T, U, V, W, X, Y, e, g, Z, aa, h, ab, y int32
	var ac, ad, ae, af, ag, p, ah, i, ai, aj, ak, z, q, b, A, al int32
	var am, an, B, j, k, r, l, C, ao, ap, aq, ar, as, at, d, s int32
	var au, av, D, aw, ax, ay, az, E, t, u, aA, F, G, aB, aC, aD int32
	var aE, n, H, I, J, aF, K, o, L, N, v, O, P, aG, Q, w int32
	var R, x, aH int32
	_, _, _, _, _ = W, ae, al, ar, ay
	S = m.G0
	c = S - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if T&64 != 0 {
		e = f
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 249 < U-V {
		e = f
		goto e
	}
	W = Fn12331(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = Y
e:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 60 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9322067
	h = 0
	Fn12326(m, l0, 1, 74, 3, h, h, h, h, 8580213, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
a:
	return
l:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g + y
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac + y
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ad == 0 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = Fn12292(m, l0, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if ai&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 249 < aj-ak {
		goto g
	}
	z = 0
o:
	q = z
	b = i
	A = 0
h:
	if q == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = B
	k = A
	r = B
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l == 32 {
		goto b
	}
	if 2 <= uint32((l-9)&255) {
		goto r
	}
	if l != 10 {
		goto b
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + C
s:
	Q = k + 1
	if Q < k {
		goto t
	}
	w = Q
u:
	R = 1
	x = j + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aH != 0 {
		j = x
		k = w
		r = r + R
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	q = 0
	A = w
	goto h
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aa == 47 {
		goto l
	}
	goto k
m:
	ae = Fn12331(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
g:
	z = 1
	goto o
p:
	al = Fn12331(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = 1
	b = an
	goto h
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if k < 5 {
		d = b
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if ap&64 != 0 {
		d = b
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < aq-r {
		d = b
		goto c
	}
	ar = Fn12331(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = at
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au != 62 {
		goto w
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s + D
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw + D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if ax != 0 {
		goto i
	}
	ay = Fn12331(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	if p != 1 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if G == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aB != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.T0[G].(func(*base.Module, int32, int32))(m, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < n {
		goto z
	}
A:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if o <= 0 {
		goto f
	}
	L = 1
	N = o - L
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = N
	v = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	O = 2
	*(*int32)(unsafe.Add(a, uint32(v+N<<(uint(O)%32)))) = -1
	if o == L {
		goto B
	}
	P = v + o<<(uint(O)%32) - 8
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = P
	goto f
r:
	if l != 13 {
		goto v
	}
	goto b
w:
	Fn12329(m, l0, 73, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
x:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if p != 0 {
		goto D
	}
	t = 8837714
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	Fn12326(m, l0, 1, 76, 3, E, t, u, u, 9311640, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
D:
	t = p
	goto E
z:
	H = 1
	I = n - H
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if n != H {
		goto F
	}
	K = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = K
	*(*int32)(unsafe.Add(a, uint32(J+I<<2))) = 0
	goto A
F:
	aF = *(*int32)(unsafe.Add(a, uint32(J+n<<2-8)))
	K = aF
	goto G
B:
	P = v
	goto C
t:
	w = 2147483647
	goto u
}
func Fn13168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, X, Y, c, Z, t, aa, ab, u, v, p, w, k, ac, e int32
	var ad, x, ae, y, af, ag, z, ah, ai, aj, ak, al, f, A, am, B int32
	var an, ao, ap, aq, C, ar, as, D, at, E, au, F, l, G, H, q int32
	var I, n, av, g, aw, J, ax, K, ay, az, L, aA, aB, aC, aD, aE int32
	var h, N, d, O, P, Q, r, R, o, aF, i, aG, S, aH, T, aI int32
	var aJ, U, aK, aL, aM, aN, aO, j, V, aP, W, aQ, aR, aS, aT, aU int32
	var aV int32
	s = 0
	if l1 == s {
		goto f
	}
	if l0 != 0 {
		goto i
	}
j:
	Fn13165(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
f:
	return
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Y - 1 {
	case 0, 8:
		goto l
	case 1, 2:
		goto b
	case 3:
		goto m
	default:
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto o
	}
p:
	aU = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aU].(func(*base.Module, int32))(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if b != 0 {
		goto k
	}
	goto j
a:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < G {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if at <= D {
		goto n
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F == E {
		goto f
	}
	l = F
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 40 < Z {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(aa <= t) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		l = c
		goto g
	}
u:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[ap].(func(*base.Module, int32))(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto b
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < v {
		goto x
	}
	B = u
y:
	an = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[an].(func(*base.Module, int32))(m, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	p = 0
	w = s
	k = v
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(ac+p)))
	if e == 0 {
		f = k
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad != 18 {
		f = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		f = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ae == 18 {
		f = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y != 0 {
		goto A
	}
B:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		goto C
	}
D:
	aj = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aj].(func(*base.Module, int32))(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	f = al
c:
	A = w + 1
	if A < f {
		p = p + 4
		w = A
		k = f
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = am
	goto y
A:
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[af].(func(*base.Module, int32))(m, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[ah].(func(*base.Module, int32))(m, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto D
s:
	ar = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[ar].(func(*base.Module, int32))(m, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
q:
	H = 0
	q = H
	I = H
	n = G
E:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = *(*int32)(unsafe.Add(a, uint32(av+q)))
	if g == 0 {
		h = n
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aw != 18 {
		h = n
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == 0 {
		h = n
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ax == 18 {
		h = n
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K != 0 {
		goto F
	}
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != 0 {
		goto H
	}
I:
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aC].(func(*base.Module, int32))(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	h = aE
d:
	N = I + 1
	if N < h {
		q = q + 4
		I = N
		n = h
		goto E
	}
	goto r
F:
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[ay].(func(*base.Module, int32))(m, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
H:
	aA = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aA].(func(*base.Module, int32))(m, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto I
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != 0 {
		goto J
	}
K:
	aS = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aS].(func(*base.Module, int32))(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
J:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < P {
		goto L
	}
	W = O
M:
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aQ].(func(*base.Module, int32))(m, W)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto K
L:
	Q = 0
	r = Q
	R = Q
	o = P
N:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aF+r)))
	if i == 0 {
		j = o
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aG != 18 {
		j = o
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == 0 {
		j = o
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aH == 18 {
		j = o
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T != 0 {
		goto O
	}
P:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != 0 {
		goto Q
	}
h:
	aM = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aM].(func(*base.Module, int32))(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	j = aO
e:
	V = R + 1
	if V < j {
		r = r + 4
		R = V
		o = j
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = aP
	goto M
O:
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aI].(func(*base.Module, int32))(m, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto P
Q:
	aK = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aK].(func(*base.Module, int32))(m, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, Z, aa, ab, ac, ad, u, ae, v, af, ag, ah, ai, aj, w, n int32
	var x, y, z, ak, A, B, al, p, am, g, C, D, E, F, an, G int32
	var ao, H, ap, q, r, s, t, I, aq, J, j, ar, as, K, o, L int32
	var N, O, at, P, Q, au, f, av, R, S, T, U, b, c, d, aw int32
	var ax, ay, az int32
	var V, W, X, Y, k, h, l, i float64
	e = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Z - 2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		b = l1
		c = l2
		d = e
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aw, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ay, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	return d
g:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch an - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = l1
		c = l2
		d = e
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ag - 2 {
	case 0:
		goto k
	case 1:
		g = l2
		goto d
	case 2:
		goto l
	default:
		b = l1
		c = l2
		d = e
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch aa - 2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
	default:
		b = l1
		c = l2
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if u != 0 {
		goto o
	}
	v = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l1
	c = l2
	d = base.B2i32(v == af)
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	W = float64(0)
	b = l1
	c = l2
	d = base.B2i32(ad == base.F64_gt(V, W)|base.F64_lt(V, W))
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = l1
	c = l2
	d = base.B2i32(ab == ac)
	goto a
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = base.B2i32(ae != 0)
	goto p
d:
	k = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(k, k) != 0 {
		b = l1
		c = g
		d = e
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(h, h) != 0 {
		b = l1
		c = g
		d = e
		goto a
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto q
	}
	C = -1
r:
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	D = 0
t:
	switch D + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto w
	}
	E = -1
x:
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto y
	}
	F = 0
z:
	switch F + 1 {
	case 0, 2:
		b = l1
		c = g
		d = e
		goto a
	default:
	}
	b = l1
	c = g
	d = base.F64_eq(k, h)
	goto a
l:
	Fn13167(m, l0, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	Fn13195(m, l0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	w = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w < n {
		goto A
	}
	p = w
B:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		g = p
		goto d
	}
	b = l1
	c = p
	d = e
	goto a
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	Y = float64(0)
	b = l1
	c = l2
	d = base.B2i32(ah == base.F64_gt(X, Y)|base.F64_lt(X, Y))
	goto a
b:
	return 0
A:
	x = 1
	y = n - x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != x {
		goto C
	}
	A = e
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = z + y<<2
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	p = al
	goto B
C:
	ak = *(*int32)(unsafe.Add(a, uint32(z+n<<2-8)))
	A = ak
	goto D
u:
	b = l1
	c = g
	d = base.F64_eq(h, math.Float64frombits(uint64(0xfff0000000000000)))
	goto a
v:
	b = l1
	c = g
	d = base.F64_eq(h, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
q:
	C = 1
	goto r
s:
	D = C
	goto t
w:
	E = 1
	goto x
y:
	F = E
	goto z
i:
	Fn13167(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn13195(m, l0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	K = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K < o {
		goto E
	}
	f = K
F:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		b = f
		c = l2
		d = e
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(l, l) != 0 {
		b = f
		c = l2
		d = e
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	if base.F64_ne(i, i) != 0 {
		b = f
		c = l2
		d = e
		goto a
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto G
	}
	R = -1
H:
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto I
	}
	S = 0
J:
	switch S + 1 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto M
	}
	T = -1
N:
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	U = 0
P:
	switch U + 1 {
	case 0, 2:
		b = f
		c = l2
		d = e
		goto a
	default:
	}
	b = f
	c = l2
	d = base.F64_eq(l, i)
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if q == r {
		goto Q
	}
	if q == 0 {
		goto R
	}
	if r == 0 {
		goto S
	}
	s = q
	t = r
T:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I != aq {
		goto U
	}
	J = 1
	if I != 0 {
		s = s + J
		t = t + J
		goto T
	}
	j = 1
c:
	b = l1
	c = l2
	d = j
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if G != 0 {
		goto V
	}
	H = 0
W:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = l1
	c = l2
	d = base.B2i32(H == ap)
	goto a
V:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = base.B2i32(ao != 0)
	goto W
Q:
	j = 1
	goto c
R:
	j = 0
	goto c
S:
	j = 0
	goto c
U:
	j = 0
	goto c
E:
	L = 1
	N = o - L
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != L {
		goto X
	}
	P = e
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = O + N<<2
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	f = au
	goto F
X:
	at = *(*int32)(unsafe.Add(a, uint32(O+o<<2-8)))
	P = at
	goto Y
K:
	b = f
	c = l2
	d = base.F64_eq(i, math.Float64frombits(uint64(0xfff0000000000000)))
	goto a
L:
	b = f
	c = l2
	d = base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
G:
	R = 1
	goto H
I:
	S = R
	goto J
M:
	T = 1
	goto N
O:
	U = T
	goto P
}
func Fn13982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, o, W, X, f, Y, Z, x, aa, ab, ac, y, ad, ae, z, af int32
	var ag, d, ah, g, A, ai, aj, B, ak, al, h, i, C, am, an, ao int32
	var p, ap, D, c, aq, ar, as, E, at, F, j, e, k, G, H, au int32
	var I, av, J, aw, ax, q, r, s, K, ay, az, L, N, aA, aB, t int32
	var aC, aD, aE, u, aF, O, P, v, aG, Q, aH, aI, aJ, aK, R, S int32
	var l, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, T, aY int32
	var aZ, w, a0, n, a1, a2, a3, U, a4, a5, b int32
	V = m.G0
	o = V - 16
	m.G0 = o
	W = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if W != 0 {
		goto j
	}
	f = 1
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Y == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	x = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if x != 0 {
		goto l
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if ac != 4 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(y)+116))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+40)))
	if ae&8 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z < 772 {
		goto c
	}
	if z == 65536 {
		goto c
	}
	af = Fn13983(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	b = 0
b:
	m.G0 = o + 16
	return b
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	f = base.B2i32(X == 0)
	goto k
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+116))
	g = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if g&8 != 0 {
		h = d
		i = g
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A < 772 {
		h = d
		i = g
		goto e
	}
	if A == 65536 {
		h = d
		i = g
		goto e
	}
	ai = Fn13702(m, l0+2708)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(B)+116))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	h = B
	i = al
e:
	if i&8 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C < 772 {
		goto g
	}
	if C != 65536 {
		goto h
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if am != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8987079, 865, 8931396)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 10, 154, p, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = p
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[x].(func(*base.Module, int32, int32))(m, aa, 0)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto m
	}
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 1
	goto o
f:
	n = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if a1 == 0 {
		b = n
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if a2 == 0 {
		b = n
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	U = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	if U == 0 {
		b = n
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[U].(func(*base.Module, int32, int32))(m, a4, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = n
	goto b
p:
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8987079, 859, 8931396)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 10, 182, w, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b = w
	goto b
h:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != aq {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l0 + 468
	e = 0
	if c == e {
		goto r
	}
	if c != 1 {
		goto s
	}
	s = e
	K = e
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F+s))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j+s))))
	L = K | (ay ^ az)
u:
	N = L
v:
	if N != 0 {
		goto w
	}
	if 65 <= uint32(c) {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if O != 0 {
		goto y
	}
	if c != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+896)) = c
B:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(P)+116))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if aG&8 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q < 772 {
		goto d
	}
	if Q == 65536 {
		goto d
	}
	if O != 0 {
		goto C
	}
	l = 0
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l0+1144, l0+1080, l, o+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		b = l
		goto b
	}
	aO = Fn13682(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = l
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if aQ&32 == 0 {
		goto D
	}
i:
	aW = Fn13957(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = base.B2i32(aW != 0)
	if T&f != 0 {
		goto f
	}
	b = T
	goto b
q:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8987079, 873, 8931396)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 50, 111, E, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = D
	goto b
r:
	N = 0
	goto v
s:
	k = e
	G = e
E:
	H = F + k
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = j + k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H+J))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I+J))))
	q = G | (au ^ av) | (aw ^ ax)
	r = k + 2
	if c&-2 != r {
		k = r
		G = q
		goto E
	}
	if c&1 == 0 {
		L = q
		goto u
	}
	s = r
	K = q
	goto t
w:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8987079, 887, 8931396)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 51, 149, t, t)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = t
	goto b
x:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8987079, 895, 8931396)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = u
	goto b
y:
	if c != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = c
	goto B
F:
	base.MemoryCopy(m, l0+764, j, c)
	goto G
z:
	base.MemoryCopy(m, l0+832, j, c)
	goto A
d:
	if f != 0 {
		goto f
	}
	b = 1
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if aH == 4 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l0, 289)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	S = base.B2i32(aJ != R)
	if S&f == R {
		b = S
		goto b
	}
	goto f
D:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+116))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l0, 273)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		b = l
		goto b
	}
	goto i
	goto i
}
func Fn15781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, P, r, t, u, Q, b, R, i, v, x, S, w, T, y, h int32
	var z, k, U, c, A, d, V, W, X, Y, l, B, e, Z, aa, ab int32
	var ac, n, C, f, ad, ae, af, ag, o, D, g, ah, ai, aj, ak, p int32
	var al, q, am, an, E, ao, ap, aq, ar, F, as, G, at, au, av, aw int32
	var ax, ay, j int32
	var H, I, J, K, L, N, O int64
	s = 0
	P = m.G0
	r = P - 16
	m.G0 = r
	t = l0 + 36
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q != 0 {
		j = s
		goto b
	}
	b = Fn15839(m, 16, 8985144, 489)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	if b == 0 {
		j = s
		goto b
	}
	i = l1 << 1
	v = b + 4
	x = Fn15745(m, i, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		h = x
		goto h
	}
	w = Fn15743(m, i, 64, 8985144, 166)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		h = w
		goto h
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	E = y
j:
	Fn15841(m, E, 8985144, 566)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15841(m, b, 8985144, 567)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = s
b:
	m.G0 = r + 16
	return j
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	Fn15782(m, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = 1
	goto b
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, at, 8985144, 525)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15841(m, b, 8985144, 526)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn15781(m, l0, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = aw
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q))) = 10078
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = as
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = G
	j = G
	goto b
h:
	z = l1 << 7
	if z != 0 {
		goto l
	}
m:
	k = i - 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+40)))
	if H != 0 {
		goto n
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al != 0 {
		goto p
	}
	q = Fn16038(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	E = an
	goto j
l:
	base.MemoryFill(m, h, int32(0), z)
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	c = U
	I = H
q:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if A != 0 {
		goto r
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if B != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if C != 0 {
		goto v
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if D != 0 {
		goto x
	}
y:
	O = I - 1
	if O != 0 {
		c = c - -64
		I = O
		goto q
	}
	goto o
r:
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	d = h + k&base.I32_wrap_i64(J)<<6
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		l = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if X == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if Y != 0 {
		goto c
	}
	l = d + 48
d:
	*(*int64)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	goto s
z:
	l = d + 16
	goto d
A:
	l = d + 32
	goto d
t:
	K = *(*int64)(unsafe.Add(a, uint32(c+16)))
	e = h + k&base.I32_wrap_i64(K)<<6
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z == 0 {
		n = e
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aa == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ab == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ac != 0 {
		goto c
	}
	n = e + 48
e:
	*(*int64)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	goto u
B:
	n = e + 16
	goto e
C:
	n = e + 32
	goto e
v:
	L = *(*int64)(unsafe.Add(a, uint32(c+32)))
	f = h + k&base.I32_wrap_i64(L)<<6
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ad == 0 {
		o = f
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ae == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if af == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if ag != 0 {
		goto c
	}
	o = f + 48
f:
	*(*int64)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	goto w
D:
	o = f + 16
	goto f
E:
	o = f + 32
	goto f
x:
	N = *(*int64)(unsafe.Add(a, uint32(c+48)))
	g = h + k&base.I32_wrap_i64(N)<<6
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ah == 0 {
		p = g
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ai == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if aj == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if ak != 0 {
		goto c
	}
	p = g + 48
g:
	*(*int64)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	goto y
F:
	p = g + 16
	goto g
G:
	p = g + 32
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	goto i
}
func Fn15819(m *base.Module) {
	a := m.M
	var c, h, b, i, j, k, l, n, o, p, d, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, e, f, bh, bi, g int32
	_ = bh
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = Fn15816(m, 262144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	l = Fn16031(m, 3, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	o = Fn16034(m, 3, 1, -1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = i
	d = 1
b:
	if d != 0 {
		goto d
	}
	g = c
e:
	*(*int32)(unsafe.Add(a, _consts[87])) = g
	m.G0 = b + 16
	return
a:
	return
d:
	q = Fn14942(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	e = 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != -1 {
		goto h
	}
c:
	g = e
	goto e
f:
	s = Fn14954(m, 25165924)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
j:
	v = Fn14954(m, 33554532)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
l:
	y = Fn14954(m, 41943167)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto m
	}
n:
	B = Fn14954(m, 50331791)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
p:
	E = Fn14954(m, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
r:
	H = Fn14954(m, 67108966)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto s
	}
t:
	K = Fn14954(m, 75497572)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto u
	}
v:
	O = Fn14954(m, 83886194)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto w
	}
x:
	R = Fn14954(m, 92274798)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto y
	}
z:
	U = Fn14954(m, 109052075)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto A
	}
B:
	X = Fn14954(m, 117440622)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto C
	}
D:
	aa = Fn14954(m, 125829237)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto E
	}
F:
	ad = Fn14954(m, 343933030)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto G
	}
H:
	ag = Fn14954(m, 134217843)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto I
	}
J:
	aj = Fn14954(m, 268435556)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto K
	}
L:
	am = Fn14954(m, 276824181)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto M
	}
N:
	ap = Fn14954(m, 285212790)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto O
	}
P:
	as = Fn14954(m, 293601395)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto Q
	}
R:
	av = Fn14954(m, 301989990)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto S
	}
T:
	ay = Fn14954(m, 310378596)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto U
	}
V:
	aB = Fn14954(m, 394264708)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto W
	}
X:
	aE = Fn14954(m, 511705196)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto Y
	}
Z:
	aH = Fn14954(m, 327155813)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto aa
	}
ab:
	aK = Fn14954(m, 335544424)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto ac
	}
ad:
	aN = Fn14954(m, 385876067)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto ae
	}
af:
	aQ = Fn14954(m, 469762148)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto ag
	}
ah:
	aT = Fn14954(m, 486539403)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto ai
	}
aj:
	aW = Fn14954(m, 419430508)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto ak
	}
al:
	aZ = Fn14954(m, 452984939)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto am
	}
an:
	a2 = Fn14954(m, 427819109)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto ao
	}
ap:
	a5 = Fn14954(m, 444596324)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto aq
	}
ar:
	a8 = Fn14954(m, 369098859)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto as
	}
at:
	bb = Fn14954(m, 461373540)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto au
	}
av:
	be = Fn14954(m, 478150840)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto aw
	}
ax:
	e = 1
	goto g
i:
	Fn14945(m, 23447296)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	Fn14945(m, 23544832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	Fn14945(m, 23447488)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto n
o:
	Fn14945(m, 23447744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
q:
	Fn14945(m, 23448752)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto r
s:
	Fn14945(m, 23537280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
u:
	Fn14945(m, 23539792)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto v
w:
	Fn14945(m, 23448768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto x
y:
	Fn14945(m, 23562736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto z
A:
	Fn14945(m, 23448912)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto B
C:
	Fn14945(m, 23449856)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto D
E:
	Fn14945(m, 23450080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto F
G:
	Fn14945(m, 23450336)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto H
I:
	Fn14945(m, 23450432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto J
K:
	Fn14945(m, 23451056)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto L
M:
	Fn14945(m, 23542816)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto N
O:
	Fn14945(m, 23561968)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto P
Q:
	Fn14945(m, 23541072)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto R
S:
	Fn14945(m, 23543232)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto T
U:
	Fn14945(m, 23451440)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto V
W:
	Fn14945(m, 23549840)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto X
Y:
	Fn14945(m, 23451584)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto Z
aa:
	Fn14945(m, 23539584)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto ab
ac:
	Fn14945(m, 23550160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto ad
ae:
	Fn14945(m, 23451856)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto af
ag:
	Fn14945(m, 23452688)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto ah
ai:
	Fn14945(m, 23452944)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto aj
ak:
	Fn14945(m, 23453808)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto al
am:
	Fn14945(m, 23453952)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto an
ao:
	Fn14945(m, 23454032)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto ap
aq:
	Fn14945(m, 23545760)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto ar
as:
	Fn14945(m, 23549552)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto at
au:
	Fn14945(m, 23543136)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto av
aw:
	Fn14945(m, 23760656)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto ax
h:
	bh = Fn16034(m, 3, 1, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, cC, v, bl, cD, bm, bn, S, h, T, w, bo, U, bp, bq, A int32
	var B, br, bs, cE, f, i, cF, cG, j, V, cH, W, X, bt, cI, bu int32
	var bv, bw, Y, Z, cJ, aa, bx, ab, ac, by, cK, ad, ae, cL, cM, k int32
	var cN, cO, l, af, cP, ag, ah, bz, cQ, bA, bB, bC, ai, aj, cR, ak int32
	var bD, al, am, bE, cS, an, ao, bF, bG, ap, n, aq, x, bH, ar, bI int32
	var bJ, C, D, bK, bL, cT, c, cU, cV, o, as, cW, at, au, bM, cX int32
	var bN, bO, bP, av, aw, cY, ax, bQ, ay, az, bR, cZ, aA, c0, c1, bS int32
	var c2, c3, c4, p, aB, c5, aC, aD, bT, c6, bU, bV, bW, aE, aF, c7 int32
	var aG, bX, aH, aI, bY, c8, aJ, E, c9, da, db, bZ, dc, b0, b1, aK int32
	var q, aL, y, b2, aM, b3, b4, F, G, b5, b6, dd, r, de, df, s int32
	var aN, dg, aO, aP, b7, dh, b8, b9, ca, aQ, aR, di, aS, cb, aT, aU int32
	var cc, dj, aV, g, dk, dl, e, aW, dm, dn, aX, aY, cd, do, ce, cf int32
	var cg, aZ, a0, dp, a1, ch, H, d, dq, dr, t, ds, dt, du, u, a2 int32
	var dv, a3, a4, ci, dw, cj, ck, cl, a5, a6, dx, a7, cm, a8, a9, cn int32
	var dy, ba, I, dz, dA, co, dB, dC, bb, dD, dE, dF, bc, dG, dH, dI int32
	var dJ, bd, dK, cp, cq, dL, z, be, bf, cr, cs, J, bg, dM, ct, dN int32
	var bh, dO, dP, cu, dQ, cv, cw, dR, cx, dS, bi, cy, cz, dT, dU, bj int32
	var dV, dW, dX, cA, dY, b int32
	var cB, K, L, N, O, P, Q, R int64
	_, _, _, _, _, _, _ = cF, cN, cU, c3, de, dk, dt
	bk = 0
	cC = m.G0
	v = cC - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bk
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(l1))) = cB
	bl = 1
	if l0 == bk {
		b = bl
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch cD {
	case 0, 10:
		b = bl
		goto b
	default:
	}
	bm = 9157679
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn == 0 {
		goto t
	}
	S = l0 + 1
	h = bm
	T = 9
	w = bn
u:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != bo {
		A = h
		B = w
		goto c
	}
	if bo == 0 {
		A = h
		B = w
		goto c
	}
	if T == 0 {
		A = h
		B = w
		goto c
	}
	U = 1
	bp = h + U
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bq != 0 {
		S = S + U
		h = bp
		T = T - U
		w = bq
		goto u
	}
	A = bp
	B = 0
c:
	br = A
	bs = B
v:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs-cE == 0 {
		goto w
	}
	Fn14959(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn14960(m, 8987103, 529, 9067043)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bj = 0
	Fn14961(m, 9, 107, bj, bj)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b = bj
b:
	m.G0 = v + 16
	return b
x:
	Fn14959(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn14960(m, 8987103, 554, 9067043)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cA = 0
	Fn14961(m, 9, 105, cA, cA)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b = f
	goto b
t:
	br = bm
	bs = 0
	goto v
w:
	f = 0
	i = l0 + 10
	cF = 9355639
	cG = m.G0
	j = cG - 32
	K = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(j))) = K
	V = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if V == f {
		goto y
	}
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if cH != 0 {
		goto z
	}
	ac = 0
A:
	by = ac + 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	if cK == V {
		ac = by
		goto A
	}
	ad = by - 1
h:
	ae = ad + i
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cL != 52 {
		b = f
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if cM != 44 {
		b = f
		goto b
	}
	k = ae + 2
	cN = 9355639
	cO = m.G0
	l = cO - 32
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l))) = L
	af = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if af == 0 {
		goto B
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if cP != 0 {
		goto C
	}
	am = 0
D:
	bE = am + 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k+am))))
	if cS == af {
		am = bE
		goto D
	}
	an = bE - 1
i:
	ao = an + k
	bF = 9121898
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bG == 0 {
		goto E
	}
	ap = ao + 1
	n = bF
	aq = 8
	x = bG
F:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != bH {
		C = n
		D = x
		goto d
	}
	if bH == 0 {
		C = n
		D = x
		goto d
	}
	if aq == 0 {
		C = n
		D = x
		goto d
	}
	ar = 1
	bI = n + ar
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bJ != 0 {
		ap = ap + ar
		n = bI
		aq = aq - ar
		x = bJ
		goto F
	}
	C = bI
	D = 0
d:
	bK = C
	bL = D
G:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if bL-cT == 0 {
		goto H
	}
I:
	Fn14959(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn14960(m, 8987103, 540, 9067043)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bS = 0
	Fn14961(m, 9, 106, bS, bS)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	b = f
	goto b
y:
	ad = 0
	goto h
z:
	W = 9355640
	X = V
J:
	bt = j + int32(uint32(X)>>3)&28
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = int32(int64(cI) | int64(bu<<(uint(X)%32)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bv != 0 {
		W = W + bu
		X = bv
		goto J
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bw == 0 {
		ab = i
		goto j
	}
	Y = i
	Z = bw
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(Z)>>3)&28)))
	if int32(uint32(cJ)>>(uint(Z)%32))&1 == 0 {
		ab = Y
		goto j
	}
	aa = Y + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bx != 0 {
		Y = aa
		Z = bx
		goto K
	}
	ab = aa
j:
	ad = ab - i
	goto h
L:
	c3 = 9298517
	c4 = m.G0
	p = c4 - 32
	O = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(p))) = O
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if aB == 0 {
		goto M
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if c5 != 0 {
		goto N
	}
	aI = 0
O:
	bY = aI + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aI))))
	if c8 == aB {
		aI = bY
		goto O
	}
	aJ = bY - 1
k:
	E = aJ + c
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if c9 != 10 {
		goto P
	}
	b0 = 9157228
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	if b1 == 0 {
		goto Q
	}
	aK = E + 2
	q = b0
	aL = 8
	y = b1
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y != b2 {
		F = q
		G = y
		goto e
	}
	if b2 == 0 {
		F = q
		G = y
		goto e
	}
	if aL == 0 {
		F = q
		G = y
		goto e
	}
	aM = 1
	b3 = q + aM
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if b4 != 0 {
		aK = aK + aM
		q = b3
		aL = aL - aM
		y = b4
		goto R
	}
	F = b3
	G = 0
e:
	b5 = F
	b6 = G
S:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if b6-dd != 0 {
		goto x
	}
	r = E + 10
	de = 9355639
	df = m.G0
	s = df - 32
	P = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aN == 0 {
		goto T
	}
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if dg != 0 {
		goto U
	}
	aU = 0
V:
	cc = aU + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(r+aU))))
	if dj == aN {
		aU = cc
		goto V
	}
	aV = cc - 1
l:
	g = aV + r
	dk = 9225965
	dl = m.G0
	e = dl - 32
	m.G0 = e
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aW != 0 {
		goto W
	}
X:
	dn = Fn27947(m, g, base.I32_extend8_s(aW))
	a = m.M
	H = dn
f:
	m.G0 = e + 32
	d = H - g + g
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dr)
	t = Fn15502(m, g)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dq)
	dt = 9355639
	du = m.G0
	u = du - 32
	R = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(u))) = R
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a2 == 0 {
		goto Y
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if dv != 0 {
		goto Z
	}
	a9 = 0
aa:
	cn = a9 + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d+a9))))
	if dy == a2 {
		a9 = cn
		goto aa
	}
	ba = cn - 1
m:
	I = ba + d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	if t == 0 {
		goto ab
	}
	if t == 0 {
		goto ac
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = dC
ad:
	if 0 < bb {
		goto ae
	}
	if bb != 0 {
		goto g
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dH != 44 {
		goto g
	}
	Fn14959(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn14960(m, 8987103, 580, 9067043)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bd = 0
	Fn14961(m, 9, 130, bd, bd)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b = bd
	goto b
B:
	an = 0
	goto i
C:
	ag = 9355640
	ah = af
af:
	bz = l + int32(uint32(ah)>>3)&28
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(cQ) | int64(bA<<(uint(ah)%32)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bB != 0 {
		ag = ag + bA
		ah = bB
		goto af
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bC == 0 {
		al = k
		goto n
	}
	ai = k
	aj = bC
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aj)>>3)&28)))
	if int32(uint32(cR)>>(uint(aj)%32))&1 == 0 {
		al = ai
		goto n
	}
	ak = ai + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bD != 0 {
		ai = ak
		aj = bD
		goto ag
	}
	al = ak
n:
	an = al - k
	goto i
E:
	bK = bF
	bL = 0
	goto G
H:
	c = ao + 9
	cU = 9350792
	cV = m.G0
	o = cV - 32
	N = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(o))) = N
	as = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if as == 0 {
		goto ah
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if cW != 0 {
		goto ai
	}
	az = 0
aj:
	bR = az + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	if cZ == as {
		az = bR
		goto aj
	}
	aA = bR - 1
o:
	if aA != 0 {
		goto L
	}
	goto I
ah:
	aA = 0
	goto o
ai:
	at = 9350793
	au = as
ak:
	bM = o + int32(uint32(au)>>3)&28
	cX = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = int32(int64(cX) | int64(bN<<(uint(au)%32)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bO != 0 {
		at = at + bN
		au = bO
		goto ak
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bP == 0 {
		ay = c
		goto p
	}
	av = c
	aw = bP
al:
	cY = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(aw)>>3)&28)))
	if int32(uint32(cY)>>(uint(aw)%32))&1 == 0 {
		ay = av
		goto p
	}
	ax = av + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bQ != 0 {
		av = ax
		aw = bQ
		goto al
	}
	ay = ax
p:
	aA = ay - c
	goto o
a:
	return 0
M:
	aJ = 0
	goto k
N:
	aC = 9298518
	aD = aB
am:
	bT = p + int32(uint32(aD)>>3)&28
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = int32(int64(c6) | int64(bU<<(uint(aD)%32)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bV != 0 {
		aC = aC + bU
		aD = bV
		goto am
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bW == 0 {
		aH = c
		goto q
	}
	aE = c
	aF = bW
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(aF)>>3)&28)))
	if int32(uint32(c7)>>(uint(aF)%32))&1 == 0 {
		aH = aE
		goto q
	}
	aG = aE + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bX != 0 {
		aE = aG
		aF = bX
		goto an
	}
	aH = aG
q:
	aJ = aH - c
	goto k
P:
	Fn14959(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn14960(m, 8987103, 545, 9067043)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bZ = 0
	Fn14961(m, 9, 112, bZ, bZ)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b = f
	goto b
Q:
	b5 = b0
	b6 = 0
	goto S
T:
	aV = 0
	goto l
U:
	aO = 9355640
	aP = aN
ao:
	b7 = s + int32(uint32(aP)>>3)&28
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(int64(dh) | int64(b8<<(uint(aP)%32)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b9 != 0 {
		aO = aO + b8
		aP = b9
		goto ao
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ca == 0 {
		aT = r
		goto r
	}
	aQ = r
	aR = ca
ap:
	di = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aR)>>3)&28)))
	if int32(uint32(di)>>(uint(aR)%32))&1 == 0 {
		aT = aQ
		goto r
	}
	aS = aQ + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cb != 0 {
		aQ = aS
		aR = cb
		goto ap
	}
	aT = aS
r:
	aV = aT - r
	goto l
aq:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	aX = 9225966
	aY = aW
ar:
	cd = e + int32(uint32(aY)>>3)&28
	do = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = int32(int64(do) | int64(ce<<(uint(aY)%32)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cf != 0 {
		aX = aX + ce
		aY = cf
		goto ar
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cg == 0 {
		H = g
		goto f
	}
	aZ = g
	a0 = cg
as:
	dp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>3)&28)))
	if int32(uint32(dp)>>(uint(a0)%32))&1 != 0 {
		H = aZ
		goto f
	}
	a1 = aZ + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ch != 0 {
		aZ = a1
		a0 = ch
		goto as
	}
	H = a1
	goto f
W:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if dm != 0 {
		goto aq
	}
	goto X
Y:
	ba = 0
	goto m
Z:
	a3 = 9355640
	a4 = a2
at:
	ci = u + int32(uint32(a4)>>3)&28
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = int32(int64(dw) | int64(cj<<(uint(a4)%32)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ck != 0 {
		a3 = a3 + cj
		a4 = ck
		goto at
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cl == 0 {
		a8 = d
		goto s
	}
	a5 = d
	a6 = cl
au:
	dx = *(*int32)(unsafe.Add(a, uint32(u+int32(uint32(a6)>>3)&28)))
	if int32(uint32(dx)>>(uint(a6)%32))&1 == 0 {
		a8 = a5
		goto s
	}
	a7 = a5 + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cm != 0 {
		a5 = a7
		a6 = cm
		goto au
	}
	a8 = a7
s:
	ba = a8 - d
	goto m
ab:
	Fn14959(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn14960(m, 8987103, 572, 9067043)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	co = 0
	Fn14961(m, 9, 114, co, co)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	b = f
	goto b
g:
	cp = v + 12
	cq = l1 + 4
	if t == 0 {
		goto av
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	z = dL
aw:
	be = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 0 < z {
		goto ax
	}
	cy = be
ay:
	*(*int32)(unsafe.Add(a, uint32(cp))) = cy
	cz = 1
az:
	b = cz
	goto b
ac:
	bb = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I + 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dD == 44 {
		goto g
	}
	Fn14959(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn14960(m, 8987103, 577, 9067043)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bc = 0
	Fn14961(m, 9, 129, bc, bc)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b = bc
	goto b
av:
	z = 0
	goto aw
ax:
	if z != 0 {
		goto aA
	}
aB:
	bf = 1
	cr = z << (uint(bf) % 32)
	if cr <= bf {
		goto aC
	}
	cs = cr
aD:
	J = 0
	bg = 0
aE:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(J+be))))
	ct = (dM - 48) & 255
	if uint32(ct) <= 54 {
		goto aF
	}
	bh = -1
aG:
	if bh < 0 {
		goto aH
	}
	cv = 1
	cw = cq + int32(uint32(J)>>(uint(cv)%32))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = 4
	dS = int32(int64(dR) | int64(bh<<(uint((bg^-1)&cx)%32)))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(dS)
	bi = J + cv
	if cs != bi {
		J = bi
		bg = bg + cx
		goto aE
	}
	cy = bi + be
	goto ay
aA:
	base.MemoryFill(m, cq, int32(0), z)
	goto aB
aC:
	cs = bf
	goto aD
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(ct<<2)+uint32(_consts[96])))
	bh = dN
	goto aG
aH:
	Fn14959(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn14960(m, 8987103, 602, 8426810)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cu = 0
	Fn14961(m, 9, 103, cu, cu)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cz = 0
	goto az
}
func Fn16620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, x, b, c, y, z, A, B, C, h, D, E, F, G, l, H int32
	var I, J, K, L, N, i, n, O, P, o, Q, R, p, S, T, U int32
	var V, W, X, Y, Z, j, q, aa, ab, r, ac, ad, s, t, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, d, g int32
	var u, v, au, av, aw, ax, k, w, ay, az, aA, aB, aC, aD, e int32
	_, _, _, _, _, _, _, _ = A, F, J, W, aw, ay, aA, aC
	f = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < f {
		e = f
		goto c
	}
	switch l1 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if c == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9355702
	A = Fn14268(m, l0, 8421802, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < 2 {
		goto f
	}
	h = 1
j:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+h))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9158226
	F = Fn14268(m, l0, 8421802, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = h + 1
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < H {
		h = l
		goto j
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = I & 7
	J = Fn14268(m, l0, 9005923, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	e = 1
c:
	m.G0 = b + 96
	return e
i:
	if 16 < uint32(c) {
		e = f
		goto c
	}
	if c == 0 {
		goto d
	}
	if c != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	j = Z & 7
	if j == 0 {
		goto d
	}
	if l2 == 0 {
		goto m
	}
	r = b + c + 79
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = ac | int32(base.Ui32(int32(255))>>(uint(8-j)%32))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ad)
d:
	s = 16
	t = s - c
	if t != 0 {
		goto n
	}
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if ae|af != 0 {
		d = s
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if ag|ah != 0 {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+90)))
	if ai|aj != 0 {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ak|al != 0 {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if am|an != 0 {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ao|ap != 0 {
		goto t
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	if aq|ar != 0 {
		goto u
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if as|at == 0 {
		goto v
	}
	d = 2
b:
	g = 0
w:
	if uint32(g) < 14 {
		goto x
	}
	u = 9355702
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = b + 80 + g
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au<<8 | av
	aw = Fn14268(m, l0, 8558188, b - -64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = g + 2
	if uint32(k) < uint32(d) {
		g = k
		goto w
	}
	w = 1
	if 13 < uint32(k-2) {
		e = w
		goto c
	}
	ay = Fn14245(m, l0, 9158226)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = w
	goto c
h:
	if 4 < uint32(c) {
		e = f
		goto c
	}
	if c == 0 {
		goto e
	}
	if c != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = N & 7
	if i == 0 {
		goto e
	}
	if l2 == 0 {
		goto B
	}
	o = b + c + 79
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	R = Q | int32(base.Ui32(int32(255))>>(uint(8-i)%32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
e:
	p = 4 - c
	if p != 0 {
		goto C
	}
D:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = Fn14268(m, l0, 8952310, b+48)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto g
	}
a:
	return 0
z:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, L, c)
	goto A
B:
	n = b + c + 79
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	P = O & (int32(-1) << (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
	goto e
C:
	base.MemoryFill(m, b+80+c, l2, p)
	goto D
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, Y, c)
	goto l
m:
	q = b + c + 79
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = aa & (int32(-1) << (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	goto d
n:
	base.MemoryFill(m, b+80+c, l2, t)
	goto o
v:
	aA = Fn14245(m, l0, 9158226)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn14245(m, l0, 9158226)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
p:
	d = 14
	goto b
q:
	d = 12
	goto b
r:
	d = 10
	goto b
s:
	d = 8
	goto b
t:
	d = 6
	goto b
u:
	d = 4
	goto b
x:
	u = 9158226
	goto y
}
func Fn17017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var N, c, n, z, O, P, Q, i, R, A, S, T, B, U, V, W int32
	var s, X, t, u, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah, C int32
	var ai, aj, v, ak, b, al, am, j, an, ao, w, D, ap, aq, ar, as int32
	var at, f, au, av, aw, E, ax, ay, az, aA, F, aB, aC, G, H, I int32
	var aD, aE, J, aF, aG, x, aH, aI, aJ, K, o, aK, aL, L, g, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, h, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var y, a2, k, l, a3, a4, p, q, r, a5, a6, d int32
	_, _, _, _, _ = an, aH, aQ, aY, a3
	N = m.G0
	c = N - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto i
	}
	i = z
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R == 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T != 0 {
		goto e
	}
	B = Fn14086(m, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	if B != 0 {
		goto e
	}
m:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8972816, 142, 8420135)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 13, 524299, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = s
b:
	m.G0 = c + 80
	return d
i:
	O = Fn17016(m, l0, l0, l8, l9)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Q
	goto j
a:
	return 0
n:
	d = 0
	goto b
e:
	t = 0
	u = Fn14110(m, l0, l1, l2, 23565080, l4, l5, l6, l7, t, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u <= 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == C {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15598(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	an = Fn14963(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	D = b + 8
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = Fn16077(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if at&1 != 0 {
		goto q
	}
	G = 0
r:
	x = G
f:
	switch x + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		k = w
		l = j
	}
c:
	a3 = Fn14964(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = k
	q = l
	r = 1
d:
	Fn14922(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15841(m, p, 8972816, 235)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = r
	goto b
k:
	A = Fn14131(m, 23328664)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A == 0 {
		goto m
	}
	goto l
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		d = u
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn14172(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn14084(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15598(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn15841(m, af, 8972816, 91)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15841(m, e, 8972816, 92)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = u
	goto b
p:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8972816, 158, 8420135)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 13, 786691, v, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = v
	goto b
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aJ&1 != 0 {
		k = w
		l = j
		goto c
	}
	K = C - n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if l5 != 0 {
		goto u
	}
	L = n
	g = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn16076(m, c+16, 50, aN, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = Fn14935(m, D, 9060949, 8638432, c+16, 134, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if h == 0 {
		k = g
		l = h
		goto c
	}
	aV = Fn14897(m, h, c+76, c+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		k = g
		l = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX == 0 {
		k = g
		l = h
		goto c
	}
	aY = Fn14966(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8972816, 225, 8420135)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 13, 110, y, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	p = g
	q = h
	r = y
	goto d
s:
	aH = Fn14966(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = w
	q = j
	r = -1
	goto d
g:
	Fn15598(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	x = 0
	goto f
h:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8972816, I, 8864738)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 11, H, J, J)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
q:
	f = Fn15594(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
	ay = Fn15595(m, f, ar)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if F == 0 {
		goto z
	}
	aB = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	G = 1
	goto r
x:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8972816, 415, 8864738)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 11, 524294, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = -1
	goto f
y:
	H = 111
	I = 420
	goto h
z:
	H = 124
	I = 433
	goto h
A:
	d = 0
	goto b
u:
	o = Fn15855(m, n, K, 8972816, 194)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if o == 0 {
		goto A
	}
	aL = 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aL)
	L = o
	g = o
	goto v
w:
	aQ = Fn14966(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	p = g
	q = j
	r = 0
	goto d
}
func Fn17545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, G, H, b, f, I, J, o, K, L, N, O, p, P, i, j int32
	var q, Q, R, r, S, s, T, U, t, V, g, W, X, Y, Z, aa int32
	var ab, u, ac, d, ad, ae, af, ag, v, ah, w, e, ai, aj, x, ak int32
	var k, y, al, z, A, am, an, B, ao, h, l, ap, aq, C, ar, as int32
	var at, au, D, av, aw, ax, ay, az, aA, aB, E, aC, F, c, aD int32
	n = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < n {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if f&8 == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if L != 0 {
		goto j
	}
	if f&2 != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b != s {
		goto l
	}
	g = l0 + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, g, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto m
	}
	d = l0 + 72
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ad&1 != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l3) < uint32(l) {
		goto p
	}
	if l != 0 {
		goto q
	}
r:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
c:
	F = 1
s:
	c = F
b:
	aD = m.G0
	m.G0 = aD + 32
	return c
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8979176, 387, 8717192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 114, o, o)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = 0
		goto b
	}
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8979176, 393, 8717192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 102, p, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	goto b
e:
	if uint32(l3) < uint32(b) {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l0+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto c
k:
	if f&1 != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto w
	}
	if b == q {
		goto e
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8979176, 404, 8717192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 107, r, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 0
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(b) <= uint32(i) {
		goto f
	}
	j = b - i
	if j == 0 {
		goto f
	}
	base.MemoryFill(m, i+(l0+16), j, j)
f:
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
l:
	if f&1 != 0 {
		goto x
	}
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		goto c
	}
x:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8979176, 427, 8717192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 107, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	goto b
m:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8979176, 432, 8717192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 102, u, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = 0
	goto b
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != ae {
		goto y
	}
	w = g + b - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if e == 0 {
		goto g
	}
	if uint32(b) < uint32(e) {
		goto g
	}
	k = w
	y = e
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e == al {
		goto A
	}
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8981523, 112, 8722696)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 57, 100, B, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
d:
	if h == 0 {
		F = n
		goto s
	}
	goto o
y:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8981523, 97, 8722696)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 786691, v, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	goto d
g:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8981523, 107, 8722696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 100, x, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = b - e
	h = 1
	goto d
A:
	z = 1
	A = y - z
	if A != 0 {
		k = k - z
		y = A
		goto z
	}
	goto B
p:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8979176, 442, 8717192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 106, C, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 0
	goto b
q:
	base.MemoryCopy(m, l1, g, l)
	goto r
t:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8979176, 409, 8717192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 106, D, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = 0
	goto b
u:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8979176, 413, 8717192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 102, E, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn18637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, K, s, v, p, o, g, h, i, j, k, l, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, t, aa, ab, ac, b, c int32
	var d, e, f, n, w, x, y, ad, z, A, ae, af, B, ag, C, D int32
	var ah, ai, u, aj, ak, al, am, E, an, ao, ap, aq, ar, F, as, at int32
	var au, av, aw, G, ax, ay, az, aA, H, aB, I, aC, aD, J, aE, aF int32
	var q int32
	r = 0
	K = m.G0
	s = K - 16
	m.G0 = s
	if l0 == r {
		goto c
	}
	if l1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto f
	}
	p = l1
	o = v
	g = r
	h = r
	i = r
	j = r
	k = r
	l = r
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch L - 100 {
	case 0:
		goto i
	default:
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
	case 7:
		goto j
	case 12:
		goto k
	case 15:
		goto l
	case 16:
		goto m
	case 20:
		goto n
	}
a:
	w = p + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		p = w
		o = x
		g = b
		h = c
		i = d
		j = e
		k = f
		l = n
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = ad
p:
	if f == 0 {
		goto g
	}
	A = l0 + 4
	ae = Fn17074(m, A, f, n, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = 1
	D = int32(uint32(ag)>>(uint(C)%32)) & C
r:
	if D == 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn14960(m, 8984127, 245, 8529620)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	u = 0
	Fn14961(m, 57, 183, u, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	q = u
d:
	m.G0 = s + 16
	return q
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
	}
s:
	q = 1
	goto d
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(I)
	q = 1
	goto d
c:
	q = 0
	goto d
e:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn14960(m, 8966547, t, 8611831)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
n:
	Z = Fn27948(m, 8739681, o+1)
	a = m.M
	if Z != 0 {
		goto u
	}
	if h == 0 {
		b = g
		c = p
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	t = 184
	goto e
m:
	Y = Fn27948(m, 8815412, o+1)
	a = m.M
	if Y != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	if g == 0 {
		b = p
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	t = 173
	goto e
l:
	X = Fn27948(m, 8892544, o+1)
	a = m.M
	if X != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	if i == 0 {
		b = g
		c = h
		d = p
		e = j
		f = k
		n = l
		goto a
	}
	t = 162
	goto e
k:
	W = Fn27948(m, 8549525, o+1)
	a = m.M
	if W != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	if l == 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = p
		goto a
	}
	t = 151
	goto e
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if T != 101 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if U != 121 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if V != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	if j == 0 {
		b = g
		c = h
		d = i
		e = p
		f = k
		n = l
		goto a
	}
	t = 138
	goto e
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if N != 105 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if O != 103 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if P != 101 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if Q != 115 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if R != 116 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if S != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		n = l
		goto a
	}
	if k == 0 {
		b = g
		c = h
		d = i
		e = j
		f = p
		n = l
		goto a
	}
	t = 99
	goto e
u:
	b = g
	c = h
	d = i
	e = j
	f = k
	n = l
	goto a
b:
	return 0
o:
	z = 0
	goto p
g:
	if e != 0 {
		goto v
	}
w:
	if c != 0 {
		goto x
	}
y:
	if d != 0 {
		goto z
	}
A:
	if b == 0 {
		goto B
	}
	az = Fn15941(m, b, s+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if H == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 249 < uint32((I-71)&255) {
		goto t
	}
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn14960(m, 8984127, 282, 8529620)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	J = 0
	Fn14961(m, 57, 138, J, J)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto c
q:
	D = 0
	goto r
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, ak, al, 8984127, 133)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	E = 0
	an = Fn15926(m, e, l0+12, E, l0+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		q = E
		goto d
	}
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, ap, aq, 8984127, 133)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	F = 0
	as = Fn15926(m, c, l0+20, F, l0+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == 0 {
		q = F
		goto d
	}
	goto y
z:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, au, av, 8984127, 133)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	G = 0
	ax = Fn15926(m, d, l0+32, G, l0+36)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		q = G
		goto d
	}
	goto A
B:
	q = 1
	goto d
	goto s
}
func Fn18833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, V, c, N, O, e, b, g, h, i, j, k, l, n, u, v int32
	var w, x, y, z, A, W, X, Y, Z, aa, P, Q, ab, L, R, ac int32
	var S, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, I, ao, ap, aq int32
	var B, C, D, E, F, G, H, f, o, p, q, r, s, t, T, U int32
	var ar, as, at, au, av, J int32
	var K int64
	d = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	if l0 == d {
		J = d
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	if l1 == N {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		goto e
	}
	e = l1
	b = O
	g = d
	h = d
	i = d
	j = d
	k = d
	l = d
	n = d
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch W - 98 {
	case 0:
		goto i
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
	case 3:
		goto j
	case 11:
		goto k
	case 14:
		goto l
	case 17:
		goto m
	}
b:
	T = e + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		e = T
		b = U
		g = B
		h = C
		i = D
		j = E
		k = F
		l = G
		n = H
		u = f
		v = o
		w = p
		x = q
		y = r
		z = s
		A = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if f == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	as = Fn15929(m, f, l0+9, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	if as != 0 {
		goto e
	}
	J = 0
f:
	m.G0 = c + 48
	return J
e:
	au = Fn18866(m, l0, c+8, l2, l3, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	J = au
	goto f
a:
	B = g
	C = h
	D = i
	E = j
	F = k
	G = l
	H = n
	f = u
	o = v
	p = w
	q = x
	r = y
	s = z
	t = A
	goto b
c:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	Fn14960(m, 8964398, I, 8614495)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	J = 0
	goto f
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ad != 101 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ae != 99 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if af != 117 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag != 114 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ah != 105 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ai != 116 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aj != 121 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ak != 45 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch al - 98 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	}
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aa - 114 {
	case 0:
		goto p
	default:
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	case 3:
		goto q
	}
k:
	Z = Fn27948(m, 8772980, b+1)
	a = m.M
	if Z != 0 {
		goto a
	}
	if k == 0 {
		B = g
		C = h
		D = i
		E = j
		F = e
		G = l
		H = n
		f = u
		o = v
		p = w
		q = x
		r = e
		s = z
		t = A
		goto b
	}
	I = 155
	goto c
j:
	Y = Fn27948(m, 8407715, b+1)
	a = m.M
	if Y != 0 {
		goto a
	}
	if h == 0 {
		B = g
		C = e
		D = i
		E = j
		F = k
		G = l
		H = n
		f = e
		o = v
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	}
	I = 131
	goto c
i:
	X = Fn27948(m, 8507876, b+1)
	a = m.M
	if X != 0 {
		goto a
	}
	if g == 0 {
		B = e
		C = h
		D = i
		E = j
		F = k
		G = l
		H = n
		f = u
		o = e
		p = w
		q = x
		r = y
		s = z
		t = A
		goto b
	}
	I = 120
	goto c
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R != 98 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	S = ac
s:
	if S != 0 {
		goto a
	}
	if n == 0 {
		B = g
		C = h
		D = i
		E = j
		F = k
		G = l
		H = e
		f = u
		o = v
		p = w
		q = x
		r = y
		s = z
		t = e
		goto b
	}
	I = 181
	goto c
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if P != 105 {
		goto t
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Q != 118 {
		goto u
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	L = ab
g:
	if L != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = h
		D = i
		E = j
		F = k
		G = e
		H = n
		f = u
		o = v
		p = w
		q = x
		r = y
		s = e
		t = A
		goto b
	}
	I = 170
	goto c
t:
	L = 105 - P
	goto g
u:
	L = 118 - Q
	goto g
r:
	S = 98 - R
	goto s
o:
	an = Fn27948(m, 8398961, b+10)
	a = m.M
	if an != 0 {
		goto a
	}
	if j == 0 {
		B = g
		C = h
		D = i
		E = e
		F = k
		G = l
		H = n
		f = u
		o = v
		p = w
		q = e
		r = y
		s = z
		t = A
		goto b
	}
	I = 240
	goto c
n:
	am = Fn27948(m, 8507876, b+10)
	a = m.M
	if am != 0 {
		goto a
	}
	if i == 0 {
		B = g
		C = h
		D = e
		E = j
		F = k
		G = l
		H = n
		f = u
		o = v
		p = e
		q = x
		r = y
		s = z
		t = A
		goto b
	}
	I = 229
	goto c
d:
	return 0
}
func Fn18913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, b, E, F, d, G, p, H, I, q, h, J, K, r int32
	var L, N, O, s, t, P, u, Q, R, S, T, i, e, f, U, j int32
	var k, v, V, w, W, X, x, Y, Z, y, aa, ab, ac, l, ad, ae int32
	var z, af, ag, c, ah, g, n, ai, aj, o, ak, al, am, an, ao, ap int32
	var aq, ar, A int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM int64
	if l0 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if B == 0 {
		goto g
	}
h:
	b = Fn15839(m, 192, 8972953, 197)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	if l1&3 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if p != 0 {
		goto i
	}
j:
	if l1&1 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if R == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	S = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if S == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = Fn15747(m, i+e<<1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	j = 10
	k = f + i<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	v = k + e<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	V = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	w = V << (uint(j) % 32)
	if w != 0 {
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	x = X << 10
	if x != 0 {
		goto m
	}
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	y = Z << 10
	if y == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	base.MemoryCopy(m, v, aa, y)
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	l = Fn15838(m, ac, 8972953, 227)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	if l == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if z == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	base.MemoryCopy(m, l, af, z)
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ag == 0 {
		goto d
	}
	c = Fn15838(m, 32, 8972953, 233)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ai == 0 {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ak == 0 {
		goto q
	}
r:
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	A = b
s:
	return A
c:
	A = 0
	goto s
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if D != 0 {
		goto c
	}
	goto h
a:
	return 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15012(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15012(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn17674(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15841(m, b, 8972953, 144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
i:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	H = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if H != 0 {
		goto t
	}
	s = p
	t = d
u:
	P = *(*int32)(unsafe.Add(a, uint32(t)+52))
	u = Fn15855(m, s, P, 8972953, 213)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	if u == 0 {
		goto b
	}
	goto j
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if I != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = Fn15743(m, q, 1024, 8744640, 35)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	K = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	r = K << 10
	if r != 0 {
		goto v
	}
w:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = N
	t = O
	goto u
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	base.MemoryCopy(m, h, L, r)
	goto w
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	base.MemoryCopy(m, f, W, w)
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	base.MemoryCopy(m, k, Y, x)
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = aj + 1
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = al + 1
	goto r
}
func Fn19679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aO, b, f, g, l, n, c, h, o, p, x, K, L, aP, N, aQ int32
	var q, aR, y, aS, z, O, P, Q, R, A, r, B, C, e, i, S int32
	var aT, T, U, V, aU, W, X, Y, aV, Z, aa, ab, aW, ac, ad, ae int32
	var af, aX, ag, ah, ai, aj, aY, ak, al, am, aZ, an, ao, a0, ap, a1 int32
	var aq, s, t, D, ar, as, E, at, F, u, a2, a3, au, av, aw, G int32
	var ax, H, ay, az, I, J, d, a4, v, a5, w, aA, a6, aB, aC, a7 int32
	var aD, aE, a8, aF, aG, aH, aI, a9, aJ, aK, ba, aL, aM, bb, aN, j int32
	var k int32
	aO = m.G0
	b = aO - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l6)))
	c = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 != 0 {
		goto o
	}
	if 9 <= l2 {
		goto p
	}
	if l2 == 0 {
		j = g
		k = f
		goto a
	}
	G = l0
	ax = l1
	H = l2
	ay = f
	az = g
q:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I ^ n
	J = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J ^ l
	Fn17501(m, b+8, l3, 0)
	a = m.M
	d = ax + H
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = a4 ^ ay ^ c
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = a5 ^ az ^ h
	switch H - 1 {
	case 0:
		aN = d
		goto b
	case 1:
		aL = d
		goto c
	case 2:
		aJ = d
		goto d
	case 3:
		aH = d
		goto e
	case 4:
		aF = d
		goto f
	case 5:
		aD = d
		goto g
	case 6:
		aB = d
		goto h
	case 7:
		goto r
	default:
		j = I
		k = J
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	m.G0 = b + 16
	return
o:
	if 8 <= l2 {
		goto s
	}
	R = l0
	A = l1
	r = l2
	B = f
	C = g
t:
	if r == 0 {
		goto u
	}
	e = R + r
	i = 0
	switch r - 1 {
	case 0:
		ak = e
		al = i
		am = c
		goto i
	case 1:
		ag = e
		ah = i
		ai = c
		goto j
	case 2:
		ac = e
		ad = i
		ae = c
		goto k
	case 3:
		Z = e
		aa = c
		goto l
	case 4:
		W = e
		X = i
		goto m
	case 5:
		T = e
		U = i
		goto n
	case 6:
		goto v
	default:
		an = h
		ao = c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B ^ ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an ^ C
	Fn17501(m, b+8, l3, 1)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = a0 ^ n
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = a1 ^ l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	j = ap
	k = aq
	goto a
s:
	o = l0
	p = l1
	x = l2
	K = f
	L = g
x:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L ^ aP ^ h
	N = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(o+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K ^ aQ ^ c
	q = 8
	Fn17501(m, b+q, l3, 1)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = aR ^ n
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = aS ^ l
	*(*int32)(unsafe.Add(a, uint32(p+N))) = z
	O = o + q
	P = p + q
	Q = x - q
	if 15 < uint32(x) {
		o = O
		p = P
		x = Q
		K = z
		L = y
		goto x
	}
	R = O
	A = P
	r = Q
	B = z
	C = y
	goto t
u:
	j = C
	k = B
	goto a
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	an = al | aZ ^ h
	ao = am
	goto w
j:
	aj = ag - 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = aj
	al = aY<<8 | ah
	am = ai
	goto i
k:
	af = ac - 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = af
	ah = aX<<16 | ad
	ai = ae
	goto j
l:
	ab = Z - 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = ab
	ad = aW << 24
	ae = aa
	goto k
m:
	Y = W - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = Y
	aa = X | aV ^ c
	goto l
n:
	V = T - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = V
	X = aU<<8 | U
	goto m
v:
	S = e - 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = S
	U = aT << 16
	goto n
p:
	s = l0
	t = l1
	D = l2
	ar = f
	as = g
y:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E ^ n
	at = 4
	F = *(*int32)(unsafe.Add(a, uint32(s+at)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F ^ l
	u = 8
	Fn17501(m, b+u, l3, 0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t+at))) = ar ^ a2 ^ c
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = as ^ a3 ^ h
	au = s + u
	av = t + u
	aw = D - u
	if 16 < uint32(D) {
		s = au
		t = av
		D = aw
		ar = F
		as = E
		goto y
	}
	G = au
	ax = av
	H = aw
	ay = F
	az = E
	goto q
b:
	*(*uint8)(unsafe.Add(a, uint32(aN-1))) = uint8(w)
	j = I
	k = J
	goto a
c:
	aM = aL - 1
	bb = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bb)
	aN = aM
	goto b
d:
	aK = aJ - 1
	ba = int32(uint32(w) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(ba)
	aL = aK
	goto c
e:
	aI = aH - 1
	a9 = int32(uint32(w) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(a9)
	aJ = aI
	goto d
f:
	aG = aF - 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(v)
	aH = aG
	goto e
g:
	aE = aD - 1
	a8 = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(a8)
	aF = aE
	goto f
h:
	aC = aB - 1
	a7 = int32(uint32(v) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(a7)
	aD = aC
	goto g
r:
	aA = d - 1
	a6 = int32(uint32(v) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(a6)
	aB = aA
	goto h
}
func Fn19790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cA, cB, cC, bq, b9, H, hP, cD, hQ, cE, hR, cF, hS, cG, hT, cH int32
	var hU, cI, hV, cJ, cK, G, K, bg, bh, aA, cL, hW, hX, hY, cM, cN int32
	var hZ, b, cO, w, cP, ca, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, B, l int32
	var L, br, g, n, bs, N, bt, O, bu, P, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, bv, bw, bx, by, cQ, bi, cR, cb, cS, i3, cT, i4, cU, i5 int32
	var i6, cc, cV, i7, i8, i9, ja, cW, cX, jb, bz, jc, cd, cY, jd, je int32
	var ce, jf, c, cZ, x, c0, cf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, C int32
	var o, Q, bA, h, p, bB, R, bC, S, bD, T, ka, kb, kc, kd, ke int32
	var kf, kg, kh, bE, bF, bG, bH, c1, bj, c2, cg, c3, ki, c4, kj, c5 int32
	var kk, kl, ch, c6, km, kn, ko, kp, c7, c8, ci, c9, da, db, dc, kq int32
	var kr, dd, ks, d, de, y, df, cj, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var D, q, U, bI, i, r, bJ, V, bK, W, bL, X, ln, lo, lp, lq int32
	var lr, ls, lt, lu, bM, bN, bO, bP, dg, bk, dh, ck, di, lv, dj, lw int32
	var dk, lx, ly, cl, dl, lz, lA, lB, lC, dm, dn, do, cm, dp, dq, dr int32
	var ds, dt, du, cn, bQ, bR, co, dv, cp, dw, bS, I, bl, J, bm, aB int32
	var bn, dx, lD, e, dy, z, dz, cq, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA int32
	var E, s, Y, bT, j, t, bU, Z, bV, aa, bW, ab, mB, mC, mD, mE int32
	var mF, mG, mH, mI, bX, bY, bZ, b0, dA, bo, dB, cr, dC, mJ, dD, mK int32
	var dE, mL, mM, cs, dF, mN, mO, mP, mQ, dG, dH, dI, dJ, ct, cu, mR int32
	var f, dK, A, dL, cv, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni int32
	var nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny int32
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, F, u, ac int32
	var b1, k, v, b2, ad, b3, ae, b4, af, nM, nN, nO, nP, nQ, nR, nS int32
	var nT, b5, b6, b7, b8, dM, bp, dN, cw, dO, nU, dP, nV, dQ, nW, nX int32
	var cx, dR, nY, nZ, n0, n1, dS, dT, dU, dV, cy, cz int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, n2, d4, d5, d6, d7, d8, d9, ea int64
	var eb, n3, ec, n4, ed, n5, ee, n6, ef, n7, eg, n8, eh, n9, ei, oa int64
	var ej, ek, el, em, en, eo, ep, eq, er, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, ag, ob, ah, oc, ai, od, aj, oe, of, og, oh, oi, es, oj, ok int64
	var ol, om, on, oo, op, oq, et, or, os, ot, ou, ov, ow, ox, oy, oz int64
	var oA, oB, oC, oD, oE, oF, oG, eu, ev, oH, oI, oJ, oK, oL, oM, oN int64
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, ew, ex, oX, oY, oZ, o0, o1 int64
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, ey, ez, pd, pe, pf int64
	var pg, ph, pi, pj, pk, eA, pl, pm, pn, po, pp, pq, pr, ps, eB, pt int64
	var pu, pv, pw, px, py, pz, pA, eC, pB, pC, pD, pE, pF, pG, pH, pI int64
	var eD, pJ, pK, pL, pM, pN, pO, pP, pQ, eE, pR, pS, pT, pU, pV, pW int64
	var pX, pY, eF, pZ, p0, p1, p2, p3, p4, p5, p6, p7, eG, p8, p9, qa int64
	var qb, qc, qd, qe, qf, eH, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, eI, eJ, eK, eL, eM, eN, eO, eP, qw, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, qx, eY, qy, eZ, qz, e0, qA, e1, qB int64
	var e2, qC, e3, qD, e4, qE, e5, e6, e7, e8, e9, fa, fb, fc, fd, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, ak, qF, al, qG, am, qH, an, qI, qJ int64
	var qK, qL, qM, fe, qN, qO, qP, qQ, qR, qS, qT, qU, ff, qV, qW, qX int64
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, fg, fh, rb int64
	var rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, fi int64
	var fj, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF int64
	var rG, fk, fl, rH, rI, rJ, rK, rL, rM, rN, rO, fm, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, fn, rX, rY, rZ, r0, r1, r2, r3, r4, fo, r5, r6 int64
	var r7, r8, r9, sa, sb, sc, fp, sd, se, sf, sg, sh, si, sj, sk, fq int64
	var sl, sm, sn, so, sp, sq, sr, ss, fr, st, su, sv, sw, sx, sy, sz int64
	var sA, sB, fs, sC, sD, sE, sF, sG, sH, sI, sJ, ft, sK, sL, sM, sN int64
	var sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, fu, fv, fw, fx int64
	var fy, fz, fA, fB, s0, fC, fD, fE, fF, fG, fH, fI, fJ, s1, fK, s2 int64
	var fL, s3, fM, s4, fN, s5, fO, s6, fP, s7, fQ, s8, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, aS, aT, aU, aV, aW, aX, aY, aZ, ao, s9, ap int64
	var ta, aq, tb, ar, tc, td, te, tf, tg, f0, th, ti, tj, tk, tl, tm int64
	var tn, to, f1, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB int64
	var tC, tD, tE, f2, f3, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int64
	var tQ, tR, tS, tT, tU, f4, f5, tV, tW, tX, tY, tZ, t0, t1, t2, t3 int64
	var t4, t5, t6, t7, t8, t9, ua, f6, f7, ub, uc, ud, ue, uf, ug, uh int64
	var ui, f8, uj, uk, ul, um, un, uo, up, uq, f9, ur, us, ut, uu, uv int64
	var uw, ux, uy, ga, uz, uA, uB, uC, uD, uE, uF, uG, gb, uH, uI, uJ int64
	var uK, uL, uM, uN, uO, gc, uP, uQ, uR, uS, uT, uU, uV, uW, gd, uX int64
	var uY, uZ, u0, u1, u2, u3, u4, u5, ge, u6, u7, u8, u9, va, vb, vc int64
	var vd, gf, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int64
	var vs, vt, gg, gh, gi, gj, gk, gl, gm, gn, vu, gp, gq, gr, gs, gt int64
	var gu, gv, gw, vv, gx, vw, gy, vx, gz, vy, gA, vz, gB, vA, gC, vB int64
	var gD, vC, gE, gF, gG, gH, gI, gJ, gK, gL, gM, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, as, vD, at, vE, au, vF, av, vG, vH, vI, vJ, vK, gN int64
	var vL, vM, vN, vO, vP, vQ, vR, vS, gO, vT, vU, vV, vW, vX, vY, vZ int64
	var v0, v1, v2, v3, v4, v5, v6, v7, v8, gP, gQ, v9, wa, wb, wc, wd int64
	var we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, gR, gS, wp, wq, wr int64
	var ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, gT, gU, wF int64
	var wG, wH, wI, wJ, wK, wL, wM, gV, wN, wO, wP, wQ, wR, wS, wT, wU int64
	var gW, wV, wW, wX, wY, wZ, w0, w1, w2, gX, w3, w4, w5, w6, w7, w8 int64
	var w9, xa, gY, xb, xc, xd, xe, xf, xg, xh, xi, gZ, xj, xk, xl, xm int64
	var xn, xo, xp, xq, g0, xr, xs, xt, xu, xv, xw, xx, xy, xz, g1, xA int64
	var xB, xC, xD, xE, xF, xG, xH, g2, xI, xJ, xK, xL, xM, xN, xO, xP int64
	var xQ, xR, xS, xT, xU, xV, xW, xX, g3, g4, g5, g6, g7, g8, g9, ha int64
	var xY, hb, hc, hd, he, hf, hg, hh, hi, xZ, hj, x0, hk, x1, hl, x2 int64
	var hm, x3, hn, x4, ho, x5, hp, x6, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, a8, a9, ba, bb, bc, bd, be, bf, aw, x7, ax, x8, ay, x9, az int64
	var ya, yb, yc, yd, ye, hz, yf, yg, yh, yi, yj, yk, yl, ym, hA, yn int64
	var yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, hB int64
	var hC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR int64
	var yS, hD, hE, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5 int64
	var y6, y7, y8, hF, hG, y9, za, zb, zc, zd, ze, zf, zg, hH, zh, zi int64
	var zj, zk, zl, zm, zn, zo, hI, zp, zq, zr, zs, zt, zu, zv, zw, hJ int64
	var zx, zy, zz, zA, zB, zC, zD, zE, hK, zF, zG, zH, zI, zJ, zK, zL int64
	var zM, hL, zN, zO, zP, zQ, zR, zS, zT, zU, hM, zV, zW, zX, zY, zZ int64
	var z0, z1, z2, z3, hN, z4, z5, z6, z7, z8, z9, Aa, Ab, hO, Ac, Ad int64
	var Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar int64
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cB = cA + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cB
	cC = 7
	bq = (0 - l2) & cC
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = b9 & cC
	if uint32(cA) <= uint32(cB) {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cD = hP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cD
	if cD != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cE = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cE
	if cE != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cF = hR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cF
	if cF != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cG = hS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cG
	if cG != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cH = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cH
	if cH != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cI = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cI
	if cI != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hV + 1
a:
	if H|bq != 0 {
		goto g
	}
	dv = l1
	cp = l2
	dw = b9
h:
	if cp == 0 {
		goto b
	}
	bS = l0 - -64
	bl = dv
	bm = cp
	bn = dw
	I = bl
	J = bm
	aB = bn
c:
	if aB != 0 {
		goto d
	}
	dx = int32(uint32(J) >> 9)
	if dx == 0 {
		goto d
	}
	lD = m.G0
	e = lD + -64
	dy = I & 7
	z = I
	dz = dx
i:
	if dy != 0 {
		goto j
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l0)))
	vv = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gw ^ vv
	gx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	vw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gx ^ vw
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	vx = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gy ^ vx
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	vy = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gz ^ vy
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	vz = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gA ^ vz
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	vA = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gB ^ vA
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	vB = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gC ^ vB
	gD = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	vC = *(*int64)(unsafe.Add(a, uint32(z)+56))
	gE = gw
	gF = gx
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gD ^ vC
k:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gM
	a0 = gE
	a1 = gF
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = gK
	a7 = gL
	cq = 16384
l:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+62)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+63)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(e)+58)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+51)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+59)))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	as = 29
	E = 2040
	s = 3
	vD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	at = 37
	vE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	au = 45
	vF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	av = 53
	Y = 56
	vG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	bT = base.I32_wrap_i64(a3)
	j = 6
	t = 16320
	vH = *(*int64)(unsafe.Add(a, uint32(bT<<(uint(j)%32)&t)+uint32(_consts[100])))
	bU = base.I32_wrap_i64(a2)
	Z = 2
	vI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	bV = base.I32_wrap_i64(a1)
	aa = 10
	vJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	bW = base.I32_wrap_i64(a0)
	ab = 18
	vK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	gN = vD ^ (vE ^ (vF ^ (vG ^ (vH ^ (vI ^ (vJ ^ vK))))))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	vL = *(*int64)(unsafe.Add(a, uint32(mB<<(uint(j)%32))+uint32(_consts[97])))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	vM = *(*int64)(unsafe.Add(a, uint32(mC<<(uint(j)%32))+uint32(_consts[98])))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	vN = *(*int64)(unsafe.Add(a, uint32(mD<<(uint(j)%32))+uint32(_consts[99])))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	vO = *(*int64)(unsafe.Add(a, uint32(mE<<(uint(j)%32))+uint32(_consts[104])))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	vP = *(*int64)(unsafe.Add(a, uint32(mF<<(uint(j)%32))+uint32(_consts[100])))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	vQ = *(*int64)(unsafe.Add(a, uint32(mG<<(uint(j)%32))+uint32(_consts[101])))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vR = *(*int64)(unsafe.Add(a, uint32(mH<<(uint(j)%32))+uint32(_consts[103])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	vS = *(*int64)(unsafe.Add(a, uint32(mI<<(uint(j)%32))+uint32(_consts[102])))
	gO = gN ^ (vL ^ (vM ^ (vN ^ (vO ^ (vP ^ (vQ ^ (vR ^ vS)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gO
	vT = *(*int64)(unsafe.Add(a, uint32(mt<<(uint(j)%32))+uint32(_consts[103])))
	vU = *(*int64)(unsafe.Add(a, uint32(mu<<(uint(j)%32))+uint32(_consts[97])))
	vV = *(*int64)(unsafe.Add(a, uint32(mv<<(uint(j)%32))+uint32(_consts[98])))
	vW = *(*int64)(unsafe.Add(a, uint32(mw<<(uint(j)%32))+uint32(_consts[99])))
	vX = *(*int64)(unsafe.Add(a, uint32(mx<<(uint(j)%32))+uint32(_consts[104])))
	vY = *(*int64)(unsafe.Add(a, uint32(my<<(uint(j)%32))+uint32(_consts[100])))
	vZ = *(*int64)(unsafe.Add(a, uint32(mz<<(uint(j)%32))+uint32(_consts[102])))
	v0 = *(*int64)(unsafe.Add(a, uint32(mA<<(uint(j)%32))+uint32(_consts[101])))
	bX = base.I32_wrap_i64(a7)
	v1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	v2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	v3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	v4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	v5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	v6 = *(*int64)(unsafe.Add(a, uint32(bU<<(uint(j)%32)&t)+uint32(_consts[100])))
	v7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	v8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	gP = v1 ^ (v2 ^ (v3 ^ (v4 ^ (v5 ^ (v6 ^ (v7 ^ v8))))))
	gQ = vT ^ (vU ^ (vV ^ (vW ^ (vX ^ (vY ^ (vZ ^ v0)))))) ^ gP
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gQ
	v9 = *(*int64)(unsafe.Add(a, uint32(ml<<(uint(j)%32))+uint32(_consts[102])))
	wa = *(*int64)(unsafe.Add(a, uint32(mm<<(uint(j)%32))+uint32(_consts[103])))
	wb = *(*int64)(unsafe.Add(a, uint32(mn<<(uint(j)%32))+uint32(_consts[97])))
	wc = *(*int64)(unsafe.Add(a, uint32(mo<<(uint(j)%32))+uint32(_consts[98])))
	wd = *(*int64)(unsafe.Add(a, uint32(mp<<(uint(j)%32))+uint32(_consts[99])))
	we = *(*int64)(unsafe.Add(a, uint32(mq<<(uint(j)%32))+uint32(_consts[104])))
	wf = *(*int64)(unsafe.Add(a, uint32(mr<<(uint(j)%32))+uint32(_consts[101])))
	wg = *(*int64)(unsafe.Add(a, uint32(ms<<(uint(j)%32))+uint32(_consts[100])))
	wh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	bY = base.I32_wrap_i64(a6)
	wi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	wj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	wk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	wl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	wm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	wn = *(*int64)(unsafe.Add(a, uint32(bV<<(uint(j)%32)&t)+uint32(_consts[100])))
	wo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	gR = wh ^ (wi ^ (wj ^ (wk ^ (wl ^ (wm ^ (wn ^ wo))))))
	gS = v9 ^ (wa ^ (wb ^ (wc ^ (wd ^ (we ^ (wf ^ wg)))))) ^ gR
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gS
	wp = *(*int64)(unsafe.Add(a, uint32(md<<(uint(j)%32))+uint32(_consts[100])))
	wq = *(*int64)(unsafe.Add(a, uint32(me<<(uint(j)%32))+uint32(_consts[101])))
	wr = *(*int64)(unsafe.Add(a, uint32(mf<<(uint(j)%32))+uint32(_consts[102])))
	ws = *(*int64)(unsafe.Add(a, uint32(mg<<(uint(j)%32))+uint32(_consts[103])))
	wt = *(*int64)(unsafe.Add(a, uint32(mh<<(uint(j)%32))+uint32(_consts[97])))
	wu = *(*int64)(unsafe.Add(a, uint32(mi<<(uint(j)%32))+uint32(_consts[98])))
	wv = *(*int64)(unsafe.Add(a, uint32(mj<<(uint(j)%32))+uint32(_consts[104])))
	ww = *(*int64)(unsafe.Add(a, uint32(mk<<(uint(j)%32))+uint32(_consts[99])))
	wx = *(*int64)(unsafe.Add(a, uint32(bX<<(uint(j)%32)&t)+uint32(_consts[100])))
	wy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	bZ = base.I32_wrap_i64(a5)
	wz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	b0 = base.I32_wrap_i64(a4)
	wA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	wB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	wC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	wD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	wE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	gT = wx ^ (wy ^ (wz ^ (wA ^ (wB ^ (wC ^ (wD ^ wE))))))
	gU = wp ^ (wq ^ (wr ^ (ws ^ (wt ^ (wu ^ (wv ^ ww)))))) ^ gT
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gU
	wF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	wG = *(*int64)(unsafe.Add(a, uint32(bY<<(uint(j)%32)&t)+uint32(_consts[100])))
	wH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	wI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	wJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	wK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	wL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	wM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	gV = wF ^ (wG ^ (wH ^ (wI ^ (wJ ^ (wK ^ (wL ^ wM))))))
	wN = *(*int64)(unsafe.Add(a, uint32(l5<<(uint(j)%32))+uint32(_consts[104])))
	wO = *(*int64)(unsafe.Add(a, uint32(l6<<(uint(j)%32))+uint32(_consts[100])))
	wP = *(*int64)(unsafe.Add(a, uint32(l7<<(uint(j)%32))+uint32(_consts[101])))
	wQ = *(*int64)(unsafe.Add(a, uint32(l8<<(uint(j)%32))+uint32(_consts[102])))
	wR = *(*int64)(unsafe.Add(a, uint32(l9<<(uint(j)%32))+uint32(_consts[103])))
	wS = *(*int64)(unsafe.Add(a, uint32(ma<<(uint(j)%32))+uint32(_consts[97])))
	wT = *(*int64)(unsafe.Add(a, uint32(mb<<(uint(j)%32))+uint32(_consts[99])))
	wU = *(*int64)(unsafe.Add(a, uint32(mc<<(uint(j)%32))+uint32(_consts[98])))
	gW = gV ^ (wN ^ (wO ^ (wP ^ (wQ ^ (wR ^ (wS ^ (wT ^ wU)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gW
	wV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	wW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	wX = *(*int64)(unsafe.Add(a, uint32(bZ<<(uint(j)%32)&t)+uint32(_consts[100])))
	wY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	wZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	w0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	w1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	w2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	gX = wV ^ (wW ^ (wX ^ (wY ^ (wZ ^ (w0 ^ (w1 ^ w2))))))
	w3 = *(*int64)(unsafe.Add(a, uint32(lU<<(uint(j)%32))+uint32(_consts[99])))
	w4 = *(*int64)(unsafe.Add(a, uint32(lV<<(uint(j)%32))+uint32(_consts[104])))
	w5 = *(*int64)(unsafe.Add(a, uint32(lW<<(uint(j)%32))+uint32(_consts[100])))
	w6 = *(*int64)(unsafe.Add(a, uint32(lX<<(uint(j)%32))+uint32(_consts[101])))
	w7 = *(*int64)(unsafe.Add(a, uint32(lY<<(uint(j)%32))+uint32(_consts[102])))
	w8 = *(*int64)(unsafe.Add(a, uint32(lZ<<(uint(j)%32))+uint32(_consts[103])))
	w9 = *(*int64)(unsafe.Add(a, uint32(l3<<(uint(j)%32))+uint32(_consts[98])))
	xa = *(*int64)(unsafe.Add(a, uint32(l4<<(uint(j)%32))+uint32(_consts[97])))
	gY = gX ^ (w3 ^ (w4 ^ (w5 ^ (w6 ^ (w7 ^ (w8 ^ (w9 ^ xa)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gY
	xb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	xc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	xd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	xe = *(*int64)(unsafe.Add(a, uint32(b0<<(uint(j)%32)&t)+uint32(_consts[100])))
	xf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	xg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	xh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	xi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	gZ = xb ^ (xc ^ (xd ^ (xe ^ (xf ^ (xg ^ (xh ^ xi))))))
	xj = *(*int64)(unsafe.Add(a, uint32(lM<<(uint(j)%32))+uint32(_consts[98])))
	xk = *(*int64)(unsafe.Add(a, uint32(lN<<(uint(j)%32))+uint32(_consts[99])))
	xl = *(*int64)(unsafe.Add(a, uint32(lO<<(uint(j)%32))+uint32(_consts[104])))
	xm = *(*int64)(unsafe.Add(a, uint32(lP<<(uint(j)%32))+uint32(_consts[100])))
	xn = *(*int64)(unsafe.Add(a, uint32(lQ<<(uint(j)%32))+uint32(_consts[101])))
	xo = *(*int64)(unsafe.Add(a, uint32(lR<<(uint(j)%32))+uint32(_consts[102])))
	xp = *(*int64)(unsafe.Add(a, uint32(lS<<(uint(j)%32))+uint32(_consts[97])))
	xq = *(*int64)(unsafe.Add(a, uint32(lT<<(uint(j)%32))+uint32(_consts[103])))
	g0 = gZ ^ (xj ^ (xk ^ (xl ^ (xm ^ (xn ^ (xo ^ (xp ^ xq)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g0
	xr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(Z)%32))&t)+uint32(_consts[101])))
	xs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(aa)%32))&t)+uint32(_consts[102])))
	xt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ab)%32))&t)+uint32(_consts[103])))
	xu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[97])))
	xv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[98])))
	xw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[99])))
	xx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[100])))
	xy = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[100])))
	xz = *(*int64)(unsafe.Add(a, uint32(bW<<(uint(j)%32)&t)+uint32(_consts[100])))
	g1 = xr ^ (xs ^ (xt ^ (xu ^ (xv ^ (xw ^ (xx ^ (xy ^ xz)))))))
	xA = *(*int64)(unsafe.Add(a, uint32(lE<<(uint(j)%32))+uint32(_consts[101])))
	xB = *(*int64)(unsafe.Add(a, uint32(lF<<(uint(j)%32))+uint32(_consts[102])))
	xC = *(*int64)(unsafe.Add(a, uint32(lG<<(uint(j)%32))+uint32(_consts[103])))
	xD = *(*int64)(unsafe.Add(a, uint32(lH<<(uint(j)%32))+uint32(_consts[97])))
	xE = *(*int64)(unsafe.Add(a, uint32(lI<<(uint(j)%32))+uint32(_consts[98])))
	xF = *(*int64)(unsafe.Add(a, uint32(lJ<<(uint(j)%32))+uint32(_consts[99])))
	xG = *(*int64)(unsafe.Add(a, uint32(lK<<(uint(j)%32))+uint32(_consts[100])))
	xH = *(*int64)(unsafe.Add(a, uint32(lL<<(uint(j)%32))+uint32(_consts[104])))
	g2 = g1 ^ (xA ^ (xB ^ (xC ^ (xD ^ (xE ^ (xF ^ (xG ^ xH)))))))
	*(*int64)(unsafe.Add(a, uint32(e))) = g2
	dA = cq + 8
	if dA != 16464 {
		a0 = g1
		a1 = gR
		a2 = gP
		a3 = gN
		a4 = gZ
		a5 = gX
		a6 = gV
		a7 = gT
		cq = dA
		goto l
	}
	if dy != 0 {
		goto m
	}
	xI = *(*int64)(unsafe.Add(a, uint32(z)))
	xJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xI ^ xJ ^ g2
	xK = *(*int64)(unsafe.Add(a, uint32(z)+8))
	xL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xK ^ xL ^ gS
	xM = *(*int64)(unsafe.Add(a, uint32(z)+16))
	xN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xM ^ xN ^ gQ
	xO = *(*int64)(unsafe.Add(a, uint32(z)+24))
	xP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xO ^ xP ^ gO
	xQ = *(*int64)(unsafe.Add(a, uint32(z)+32))
	xR = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xQ ^ xR ^ g0
	xS = *(*int64)(unsafe.Add(a, uint32(z)+40))
	xT = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = xS ^ xT ^ gY
	xU = *(*int64)(unsafe.Add(a, uint32(z)+48))
	xV = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = xU ^ xV ^ gW
	xW = *(*int64)(unsafe.Add(a, uint32(z)+56))
	xX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = xW ^ xX ^ gU
n:
	dH = dz - 1
	if dH != 0 {
		z = z - -64
		dz = dH
		goto i
	}
	dI = J & 511
	if dI != 0 {
		bl = I + int32(uint32(J)>>3)&536870848
		bm = dI
		bn = 0
		I = bl
		J = bm
		aB = bn
		goto c
	}
b:
	return
g:
	if l2 == 0 {
		goto b
	}
	cJ = 8
	cK = cJ - H
	G = l0 - -64
	K = l1
	bg = l2
	bh = b9
o:
	aA = int32(uint32(bh) >> 3)
	if H == bq {
		goto p
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bz = jb << (uint(bq) % 32)
	if 9 <= uint32(bg) {
		goto q
	}
	if H != 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(aA+G))) = uint8(bz)
s:
	dd = bg + bh
	if dd != 512 {
		goto t
	}
	ks = m.G0
	d = ks + -64
	de = G & 7
	y = G
	df = 1
u:
	if de != 0 {
		goto v
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	s1 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fJ ^ s1
	fK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s2 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fK ^ s2
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s3 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fL ^ s3
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s4 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fM ^ s4
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	s5 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fN ^ s5
	fO = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	s6 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fO ^ s6
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	s7 = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fP ^ s7
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	s8 = *(*int64)(unsafe.Add(a, uint32(y)+56))
	fR = fJ
	fS = fK
	fT = fL
	fU = fM
	fV = fN
	fW = fO
	fX = fP
	fY = fQ
	fZ = fQ ^ s8
w:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fZ
	aS = fR
	aT = fS
	aU = fT
	aV = fU
	aW = fV
	aX = fW
	aY = fX
	aZ = fY
	cj = 16384
x:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ao = 29
	D = 2040
	q = 3
	s9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	ap = 37
	ta = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	aq = 45
	tb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	ar = 53
	U = 56
	tc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	bI = base.I32_wrap_i64(aV)
	i = 6
	r = 16320
	td = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(i)%32)&r)+uint32(_consts[100])))
	bJ = base.I32_wrap_i64(aU)
	V = 2
	te = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(V)%32))&r)+uint32(_consts[101])))
	bK = base.I32_wrap_i64(aT)
	W = 10
	tf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(W)%32))&r)+uint32(_consts[102])))
	bL = base.I32_wrap_i64(aS)
	X = 18
	tg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(X)%32))&r)+uint32(_consts[103])))
	f0 = s9 ^ (ta ^ (tb ^ (tc ^ (td ^ (te ^ (tf ^ tg))))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	th = *(*int64)(unsafe.Add(a, uint32(ln<<(uint(i)%32))+uint32(_consts[97])))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	ti = *(*int64)(unsafe.Add(a, uint32(lo<<(uint(i)%32))+uint32(_consts[98])))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	tj = *(*int64)(unsafe.Add(a, uint32(lp<<(uint(i)%32))+uint32(_consts[99])))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	tk = *(*int64)(unsafe.Add(a, uint32(lq<<(uint(i)%32))+uint32(_consts[104])))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	tl = *(*int64)(unsafe.Add(a, uint32(lr<<(uint(i)%32))+uint32(_consts[100])))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	tm = *(*int64)(unsafe.Add(a, uint32(ls<<(uint(i)%32))+uint32(_consts[101])))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	tn = *(*int64)(unsafe.Add(a, uint32(lt<<(uint(i)%32))+uint32(_consts[103])))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	to = *(*int64)(unsafe.Add(a, uint32(lu<<(uint(i)%32))+uint32(_consts[102])))
	f1 = f0 ^ (th ^ (ti ^ (tj ^ (tk ^ (tl ^ (tm ^ (tn ^ to)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f1
	tp = *(*int64)(unsafe.Add(a, uint32(lf<<(uint(i)%32))+uint32(_consts[103])))
	tq = *(*int64)(unsafe.Add(a, uint32(lg<<(uint(i)%32))+uint32(_consts[97])))
	tr = *(*int64)(unsafe.Add(a, uint32(lh<<(uint(i)%32))+uint32(_consts[98])))
	ts = *(*int64)(unsafe.Add(a, uint32(li<<(uint(i)%32))+uint32(_consts[99])))
	tt = *(*int64)(unsafe.Add(a, uint32(lj<<(uint(i)%32))+uint32(_consts[104])))
	tu = *(*int64)(unsafe.Add(a, uint32(lk<<(uint(i)%32))+uint32(_consts[100])))
	tv = *(*int64)(unsafe.Add(a, uint32(ll<<(uint(i)%32))+uint32(_consts[102])))
	tw = *(*int64)(unsafe.Add(a, uint32(lm<<(uint(i)%32))+uint32(_consts[101])))
	bM = base.I32_wrap_i64(aZ)
	tx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(X)%32))&r)+uint32(_consts[103])))
	ty = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	tz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	tA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	tB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	tC = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(i)%32)&r)+uint32(_consts[100])))
	tD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(V)%32))&r)+uint32(_consts[101])))
	tE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(W)%32))&r)+uint32(_consts[102])))
	f2 = tx ^ (ty ^ (tz ^ (tA ^ (tB ^ (tC ^ (tD ^ tE))))))
	f3 = tp ^ (tq ^ (tr ^ (ts ^ (tt ^ (tu ^ (tv ^ tw)))))) ^ f2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f3
	tF = *(*int64)(unsafe.Add(a, uint32(k7<<(uint(i)%32))+uint32(_consts[102])))
	tG = *(*int64)(unsafe.Add(a, uint32(k8<<(uint(i)%32))+uint32(_consts[103])))
	tH = *(*int64)(unsafe.Add(a, uint32(k9<<(uint(i)%32))+uint32(_consts[97])))
	tI = *(*int64)(unsafe.Add(a, uint32(la<<(uint(i)%32))+uint32(_consts[98])))
	tJ = *(*int64)(unsafe.Add(a, uint32(lb<<(uint(i)%32))+uint32(_consts[99])))
	tK = *(*int64)(unsafe.Add(a, uint32(lc<<(uint(i)%32))+uint32(_consts[104])))
	tL = *(*int64)(unsafe.Add(a, uint32(ld<<(uint(i)%32))+uint32(_consts[101])))
	tM = *(*int64)(unsafe.Add(a, uint32(le<<(uint(i)%32))+uint32(_consts[100])))
	tN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(W)%32))&r)+uint32(_consts[102])))
	bN = base.I32_wrap_i64(aY)
	tO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(X)%32))&r)+uint32(_consts[103])))
	tP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	tQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	tR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	tS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	tT = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(i)%32)&r)+uint32(_consts[100])))
	tU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(V)%32))&r)+uint32(_consts[101])))
	f4 = tN ^ (tO ^ (tP ^ (tQ ^ (tR ^ (tS ^ (tT ^ tU))))))
	f5 = tF ^ (tG ^ (tH ^ (tI ^ (tJ ^ (tK ^ (tL ^ tM)))))) ^ f4
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f5
	tV = *(*int64)(unsafe.Add(a, uint32(kZ<<(uint(i)%32))+uint32(_consts[100])))
	tW = *(*int64)(unsafe.Add(a, uint32(k0<<(uint(i)%32))+uint32(_consts[101])))
	tX = *(*int64)(unsafe.Add(a, uint32(k1<<(uint(i)%32))+uint32(_consts[102])))
	tY = *(*int64)(unsafe.Add(a, uint32(k2<<(uint(i)%32))+uint32(_consts[103])))
	tZ = *(*int64)(unsafe.Add(a, uint32(k3<<(uint(i)%32))+uint32(_consts[97])))
	t0 = *(*int64)(unsafe.Add(a, uint32(k4<<(uint(i)%32))+uint32(_consts[98])))
	t1 = *(*int64)(unsafe.Add(a, uint32(k5<<(uint(i)%32))+uint32(_consts[104])))
	t2 = *(*int64)(unsafe.Add(a, uint32(k6<<(uint(i)%32))+uint32(_consts[99])))
	t3 = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(i)%32)&r)+uint32(_consts[100])))
	t4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(V)%32))&r)+uint32(_consts[101])))
	bO = base.I32_wrap_i64(aX)
	t5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32))&r)+uint32(_consts[102])))
	bP = base.I32_wrap_i64(aW)
	t6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(X)%32))&r)+uint32(_consts[103])))
	t7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	t8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	t9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	ua = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	f6 = t3 ^ (t4 ^ (t5 ^ (t6 ^ (t7 ^ (t8 ^ (t9 ^ ua))))))
	f7 = tV ^ (tW ^ (tX ^ (tY ^ (tZ ^ (t0 ^ (t1 ^ t2)))))) ^ f6
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f7
	ub = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	uc = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(i)%32)&r)+uint32(_consts[100])))
	ud = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(V)%32))&r)+uint32(_consts[101])))
	ue = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(W)%32))&r)+uint32(_consts[102])))
	uf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(X)%32))&r)+uint32(_consts[103])))
	ug = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	uh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	ui = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	f8 = ub ^ (uc ^ (ud ^ (ue ^ (uf ^ (ug ^ (uh ^ ui))))))
	uj = *(*int64)(unsafe.Add(a, uint32(kR<<(uint(i)%32))+uint32(_consts[104])))
	uk = *(*int64)(unsafe.Add(a, uint32(kS<<(uint(i)%32))+uint32(_consts[100])))
	ul = *(*int64)(unsafe.Add(a, uint32(kT<<(uint(i)%32))+uint32(_consts[101])))
	um = *(*int64)(unsafe.Add(a, uint32(kU<<(uint(i)%32))+uint32(_consts[102])))
	un = *(*int64)(unsafe.Add(a, uint32(kV<<(uint(i)%32))+uint32(_consts[103])))
	uo = *(*int64)(unsafe.Add(a, uint32(kW<<(uint(i)%32))+uint32(_consts[97])))
	up = *(*int64)(unsafe.Add(a, uint32(kX<<(uint(i)%32))+uint32(_consts[99])))
	uq = *(*int64)(unsafe.Add(a, uint32(kY<<(uint(i)%32))+uint32(_consts[98])))
	f9 = f8 ^ (uj ^ (uk ^ (ul ^ (um ^ (un ^ (uo ^ (up ^ uq)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f9
	ur = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	us = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	ut = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(i)%32)&r)+uint32(_consts[100])))
	uu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(V)%32))&r)+uint32(_consts[101])))
	uv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(W)%32))&r)+uint32(_consts[102])))
	uw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(X)%32))&r)+uint32(_consts[103])))
	ux = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	uy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	ga = ur ^ (us ^ (ut ^ (uu ^ (uv ^ (uw ^ (ux ^ uy))))))
	uz = *(*int64)(unsafe.Add(a, uint32(kJ<<(uint(i)%32))+uint32(_consts[99])))
	uA = *(*int64)(unsafe.Add(a, uint32(kK<<(uint(i)%32))+uint32(_consts[104])))
	uB = *(*int64)(unsafe.Add(a, uint32(kL<<(uint(i)%32))+uint32(_consts[100])))
	uC = *(*int64)(unsafe.Add(a, uint32(kM<<(uint(i)%32))+uint32(_consts[101])))
	uD = *(*int64)(unsafe.Add(a, uint32(kN<<(uint(i)%32))+uint32(_consts[102])))
	uE = *(*int64)(unsafe.Add(a, uint32(kO<<(uint(i)%32))+uint32(_consts[103])))
	uF = *(*int64)(unsafe.Add(a, uint32(kP<<(uint(i)%32))+uint32(_consts[98])))
	uG = *(*int64)(unsafe.Add(a, uint32(kQ<<(uint(i)%32))+uint32(_consts[97])))
	gb = ga ^ (uz ^ (uA ^ (uB ^ (uC ^ (uD ^ (uE ^ (uF ^ uG)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gb
	uH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	uI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	uJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	uK = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(i)%32)&r)+uint32(_consts[100])))
	uL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(V)%32))&r)+uint32(_consts[101])))
	uM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(W)%32))&r)+uint32(_consts[102])))
	uN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(X)%32))&r)+uint32(_consts[103])))
	uO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	gc = uH ^ (uI ^ (uJ ^ (uK ^ (uL ^ (uM ^ (uN ^ uO))))))
	uP = *(*int64)(unsafe.Add(a, uint32(kB<<(uint(i)%32))+uint32(_consts[98])))
	uQ = *(*int64)(unsafe.Add(a, uint32(kC<<(uint(i)%32))+uint32(_consts[99])))
	uR = *(*int64)(unsafe.Add(a, uint32(kD<<(uint(i)%32))+uint32(_consts[104])))
	uS = *(*int64)(unsafe.Add(a, uint32(kE<<(uint(i)%32))+uint32(_consts[100])))
	uT = *(*int64)(unsafe.Add(a, uint32(kF<<(uint(i)%32))+uint32(_consts[101])))
	uU = *(*int64)(unsafe.Add(a, uint32(kG<<(uint(i)%32))+uint32(_consts[102])))
	uV = *(*int64)(unsafe.Add(a, uint32(kH<<(uint(i)%32))+uint32(_consts[97])))
	uW = *(*int64)(unsafe.Add(a, uint32(kI<<(uint(i)%32))+uint32(_consts[103])))
	gd = gc ^ (uP ^ (uQ ^ (uR ^ (uS ^ (uT ^ (uU ^ (uV ^ uW)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gd
	uX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(V)%32))&r)+uint32(_consts[101])))
	uY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(W)%32))&r)+uint32(_consts[102])))
	uZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(X)%32))&r)+uint32(_consts[103])))
	u0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[97])))
	u1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[98])))
	u2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[99])))
	u3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[100])))
	u4 = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[100])))
	u5 = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(i)%32)&r)+uint32(_consts[100])))
	ge = uX ^ (uY ^ (uZ ^ (u0 ^ (u1 ^ (u2 ^ (u3 ^ (u4 ^ u5)))))))
	u6 = *(*int64)(unsafe.Add(a, uint32(kt<<(uint(i)%32))+uint32(_consts[101])))
	u7 = *(*int64)(unsafe.Add(a, uint32(ku<<(uint(i)%32))+uint32(_consts[102])))
	u8 = *(*int64)(unsafe.Add(a, uint32(kv<<(uint(i)%32))+uint32(_consts[103])))
	u9 = *(*int64)(unsafe.Add(a, uint32(kw<<(uint(i)%32))+uint32(_consts[97])))
	va = *(*int64)(unsafe.Add(a, uint32(kx<<(uint(i)%32))+uint32(_consts[98])))
	vb = *(*int64)(unsafe.Add(a, uint32(ky<<(uint(i)%32))+uint32(_consts[99])))
	vc = *(*int64)(unsafe.Add(a, uint32(kz<<(uint(i)%32))+uint32(_consts[100])))
	vd = *(*int64)(unsafe.Add(a, uint32(kA<<(uint(i)%32))+uint32(_consts[104])))
	gf = ge ^ (u6 ^ (u7 ^ (u8 ^ (u9 ^ (va ^ (vb ^ (vc ^ vd)))))))
	*(*int64)(unsafe.Add(a, uint32(d))) = gf
	dg = cj + 8
	if dg != 16464 {
		aS = ge
		aT = f4
		aU = f2
		aV = f0
		aW = gc
		aX = ga
		aY = f8
		aZ = f6
		cj = dg
		goto x
	}
	if de != 0 {
		goto y
	}
	ve = *(*int64)(unsafe.Add(a, uint32(y)))
	vf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ve ^ vf ^ gf
	vg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	vh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vg ^ vh ^ f5
	vi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	vj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vi ^ vj ^ f3
	vk = *(*int64)(unsafe.Add(a, uint32(y)+24))
	vl = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vk ^ vl ^ f1
	vm = *(*int64)(unsafe.Add(a, uint32(y)+32))
	vn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vm ^ vn ^ gd
	vo = *(*int64)(unsafe.Add(a, uint32(y)+40))
	vp = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = vo ^ vp ^ gb
	vq = *(*int64)(unsafe.Add(a, uint32(y)+48))
	vr = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = vq ^ vr ^ f9
	vs = *(*int64)(unsafe.Add(a, uint32(y)+56))
	vt = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = vs ^ vt ^ f7
z:
	dn = df - 1
	if dn != 0 {
		y = y - -64
		df = dn
		goto u
	}
	do = 0
	cm = do
	dp = do
A:
	if H == 0 {
		goto B
	}
	dq = K
	dr = 0
	ds = dp
	dt = cm
	du = bz << (uint(cK) % 32)
C:
	*(*uint8)(unsafe.Add(a, uint32(ds+G))) = uint8(du)
	cn = dq
	bQ = dr
	bR = dt
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bR
	if bQ != 0 {
		K = cn
		bg = bQ
		bh = bR
		goto o
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = co
	dv = K + 1
	cp = bg - cM
	dw = co
	goto h
f:
	goto D
p:
	cL = aA + G
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	hY = hW | hX&int32(base.Ui32(int32(255))>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(hY)
	cM = 8 - H
	cN = cM + bh
	if cN != 512 {
		co = cN
		goto f
	}
	hZ = m.G0
	b = hZ + -64
	cO = G & 7
	w = G
	cP = 1
E:
	if cO != 0 {
		goto F
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eb ^ n3
	ec = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n4 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec ^ n4
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n5 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed ^ n5
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	n6 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee ^ n6
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n7 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef ^ n7
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n8 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg ^ n8
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	n9 = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh ^ n9
	ei = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	oa = *(*int64)(unsafe.Add(a, uint32(w)+56))
	ej = eb
	ek = ec
	el = ed
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ei ^ oa
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = er
	aC = ej
	aD = ek
	aE = el
	aF = em
	aG = en
	aH = eo
	aI = ep
	aJ = eq
	ca = 16384
H:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ag = 29
	B = 2040
	l = 3
	ob = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	ah = 37
	oc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	ai = 45
	od = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	aj = 53
	L = 56
	oe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	br = base.I32_wrap_i64(aF)
	g = 6
	n = 16320
	of = *(*int64)(unsafe.Add(a, uint32(br<<(uint(g)%32)&n)+uint32(_consts[100])))
	bs = base.I32_wrap_i64(aE)
	N = 2
	og = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(N)%32))&n)+uint32(_consts[101])))
	bt = base.I32_wrap_i64(aD)
	O = 10
	oh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(O)%32))&n)+uint32(_consts[102])))
	bu = base.I32_wrap_i64(aC)
	P = 18
	oi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(P)%32))&n)+uint32(_consts[103])))
	es = ob ^ (oc ^ (od ^ (oe ^ (of ^ (og ^ (oh ^ oi))))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	oj = *(*int64)(unsafe.Add(a, uint32(iV<<(uint(g)%32))+uint32(_consts[97])))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ok = *(*int64)(unsafe.Add(a, uint32(iW<<(uint(g)%32))+uint32(_consts[98])))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	ol = *(*int64)(unsafe.Add(a, uint32(iX<<(uint(g)%32))+uint32(_consts[99])))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	om = *(*int64)(unsafe.Add(a, uint32(iY<<(uint(g)%32))+uint32(_consts[104])))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	on = *(*int64)(unsafe.Add(a, uint32(iZ<<(uint(g)%32))+uint32(_consts[100])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	oo = *(*int64)(unsafe.Add(a, uint32(i0<<(uint(g)%32))+uint32(_consts[101])))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	op = *(*int64)(unsafe.Add(a, uint32(i1<<(uint(g)%32))+uint32(_consts[103])))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	oq = *(*int64)(unsafe.Add(a, uint32(i2<<(uint(g)%32))+uint32(_consts[102])))
	et = es ^ (oj ^ (ok ^ (ol ^ (om ^ (on ^ (oo ^ (op ^ oq)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	or = *(*int64)(unsafe.Add(a, uint32(iN<<(uint(g)%32))+uint32(_consts[103])))
	os = *(*int64)(unsafe.Add(a, uint32(iO<<(uint(g)%32))+uint32(_consts[97])))
	ot = *(*int64)(unsafe.Add(a, uint32(iP<<(uint(g)%32))+uint32(_consts[98])))
	ou = *(*int64)(unsafe.Add(a, uint32(iQ<<(uint(g)%32))+uint32(_consts[99])))
	ov = *(*int64)(unsafe.Add(a, uint32(iR<<(uint(g)%32))+uint32(_consts[104])))
	ow = *(*int64)(unsafe.Add(a, uint32(iS<<(uint(g)%32))+uint32(_consts[100])))
	ox = *(*int64)(unsafe.Add(a, uint32(iT<<(uint(g)%32))+uint32(_consts[102])))
	oy = *(*int64)(unsafe.Add(a, uint32(iU<<(uint(g)%32))+uint32(_consts[101])))
	bv = base.I32_wrap_i64(aJ)
	oz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(P)%32))&n)+uint32(_consts[103])))
	oA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	oB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	oC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	oD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	oE = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(g)%32)&n)+uint32(_consts[100])))
	oF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(N)%32))&n)+uint32(_consts[101])))
	oG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(O)%32))&n)+uint32(_consts[102])))
	eu = oz ^ (oA ^ (oB ^ (oC ^ (oD ^ (oE ^ (oF ^ oG))))))
	ev = or ^ (os ^ (ot ^ (ou ^ (ov ^ (ow ^ (ox ^ oy)))))) ^ eu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ev
	oH = *(*int64)(unsafe.Add(a, uint32(iF<<(uint(g)%32))+uint32(_consts[102])))
	oI = *(*int64)(unsafe.Add(a, uint32(iG<<(uint(g)%32))+uint32(_consts[103])))
	oJ = *(*int64)(unsafe.Add(a, uint32(iH<<(uint(g)%32))+uint32(_consts[97])))
	oK = *(*int64)(unsafe.Add(a, uint32(iI<<(uint(g)%32))+uint32(_consts[98])))
	oL = *(*int64)(unsafe.Add(a, uint32(iJ<<(uint(g)%32))+uint32(_consts[99])))
	oM = *(*int64)(unsafe.Add(a, uint32(iK<<(uint(g)%32))+uint32(_consts[104])))
	oN = *(*int64)(unsafe.Add(a, uint32(iL<<(uint(g)%32))+uint32(_consts[101])))
	oO = *(*int64)(unsafe.Add(a, uint32(iM<<(uint(g)%32))+uint32(_consts[100])))
	oP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(O)%32))&n)+uint32(_consts[102])))
	bw = base.I32_wrap_i64(aI)
	oQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(P)%32))&n)+uint32(_consts[103])))
	oR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	oS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	oT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	oU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	oV = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(g)%32)&n)+uint32(_consts[100])))
	oW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(N)%32))&n)+uint32(_consts[101])))
	ew = oP ^ (oQ ^ (oR ^ (oS ^ (oT ^ (oU ^ (oV ^ oW))))))
	ex = oH ^ (oI ^ (oJ ^ (oK ^ (oL ^ (oM ^ (oN ^ oO)))))) ^ ew
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	oX = *(*int64)(unsafe.Add(a, uint32(ix<<(uint(g)%32))+uint32(_consts[100])))
	oY = *(*int64)(unsafe.Add(a, uint32(iy<<(uint(g)%32))+uint32(_consts[101])))
	oZ = *(*int64)(unsafe.Add(a, uint32(iz<<(uint(g)%32))+uint32(_consts[102])))
	o0 = *(*int64)(unsafe.Add(a, uint32(iA<<(uint(g)%32))+uint32(_consts[103])))
	o1 = *(*int64)(unsafe.Add(a, uint32(iB<<(uint(g)%32))+uint32(_consts[97])))
	o2 = *(*int64)(unsafe.Add(a, uint32(iC<<(uint(g)%32))+uint32(_consts[98])))
	o3 = *(*int64)(unsafe.Add(a, uint32(iD<<(uint(g)%32))+uint32(_consts[104])))
	o4 = *(*int64)(unsafe.Add(a, uint32(iE<<(uint(g)%32))+uint32(_consts[99])))
	o5 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(g)%32)&n)+uint32(_consts[100])))
	o6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(N)%32))&n)+uint32(_consts[101])))
	bx = base.I32_wrap_i64(aH)
	o7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(O)%32))&n)+uint32(_consts[102])))
	by = base.I32_wrap_i64(aG)
	o8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(P)%32))&n)+uint32(_consts[103])))
	o9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	pa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	pb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	pc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	ey = o5 ^ (o6 ^ (o7 ^ (o8 ^ (o9 ^ (pa ^ (pb ^ pc))))))
	ez = oX ^ (oY ^ (oZ ^ (o0 ^ (o1 ^ (o2 ^ (o3 ^ o4)))))) ^ ey
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	pd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	pe = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(g)%32)&n)+uint32(_consts[100])))
	pf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(N)%32))&n)+uint32(_consts[101])))
	pg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(O)%32))&n)+uint32(_consts[102])))
	ph = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(P)%32))&n)+uint32(_consts[103])))
	pi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	pj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	pk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	eA = pd ^ (pe ^ (pf ^ (pg ^ (ph ^ (pi ^ (pj ^ pk))))))
	pl = *(*int64)(unsafe.Add(a, uint32(ip<<(uint(g)%32))+uint32(_consts[104])))
	pm = *(*int64)(unsafe.Add(a, uint32(iq<<(uint(g)%32))+uint32(_consts[100])))
	pn = *(*int64)(unsafe.Add(a, uint32(ir<<(uint(g)%32))+uint32(_consts[101])))
	po = *(*int64)(unsafe.Add(a, uint32(is<<(uint(g)%32))+uint32(_consts[102])))
	pp = *(*int64)(unsafe.Add(a, uint32(it<<(uint(g)%32))+uint32(_consts[103])))
	pq = *(*int64)(unsafe.Add(a, uint32(iu<<(uint(g)%32))+uint32(_consts[97])))
	pr = *(*int64)(unsafe.Add(a, uint32(iv<<(uint(g)%32))+uint32(_consts[99])))
	ps = *(*int64)(unsafe.Add(a, uint32(iw<<(uint(g)%32))+uint32(_consts[98])))
	eB = eA ^ (pl ^ (pm ^ (pn ^ (po ^ (pp ^ (pq ^ (pr ^ ps)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eB
	pt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	pu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	pv = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(g)%32)&n)+uint32(_consts[100])))
	pw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(N)%32))&n)+uint32(_consts[101])))
	px = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(O)%32))&n)+uint32(_consts[102])))
	py = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(P)%32))&n)+uint32(_consts[103])))
	pz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	pA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	eC = pt ^ (pu ^ (pv ^ (pw ^ (px ^ (py ^ (pz ^ pA))))))
	pB = *(*int64)(unsafe.Add(a, uint32(ih<<(uint(g)%32))+uint32(_consts[99])))
	pC = *(*int64)(unsafe.Add(a, uint32(ii<<(uint(g)%32))+uint32(_consts[104])))
	pD = *(*int64)(unsafe.Add(a, uint32(ij<<(uint(g)%32))+uint32(_consts[100])))
	pE = *(*int64)(unsafe.Add(a, uint32(ik<<(uint(g)%32))+uint32(_consts[101])))
	pF = *(*int64)(unsafe.Add(a, uint32(il<<(uint(g)%32))+uint32(_consts[102])))
	pG = *(*int64)(unsafe.Add(a, uint32(im<<(uint(g)%32))+uint32(_consts[103])))
	pH = *(*int64)(unsafe.Add(a, uint32(in<<(uint(g)%32))+uint32(_consts[98])))
	pI = *(*int64)(unsafe.Add(a, uint32(io<<(uint(g)%32))+uint32(_consts[97])))
	eD = eC ^ (pB ^ (pC ^ (pD ^ (pE ^ (pF ^ (pG ^ (pH ^ pI)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	pJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	pK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	pL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	pM = *(*int64)(unsafe.Add(a, uint32(by<<(uint(g)%32)&n)+uint32(_consts[100])))
	pN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(N)%32))&n)+uint32(_consts[101])))
	pO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(O)%32))&n)+uint32(_consts[102])))
	pP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(P)%32))&n)+uint32(_consts[103])))
	pQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	eE = pJ ^ (pK ^ (pL ^ (pM ^ (pN ^ (pO ^ (pP ^ pQ))))))
	pR = *(*int64)(unsafe.Add(a, uint32(h8<<(uint(g)%32))+uint32(_consts[98])))
	pS = *(*int64)(unsafe.Add(a, uint32(h9<<(uint(g)%32))+uint32(_consts[99])))
	pT = *(*int64)(unsafe.Add(a, uint32(ia<<(uint(g)%32))+uint32(_consts[104])))
	pU = *(*int64)(unsafe.Add(a, uint32(ib<<(uint(g)%32))+uint32(_consts[100])))
	pV = *(*int64)(unsafe.Add(a, uint32(ic<<(uint(g)%32))+uint32(_consts[101])))
	pW = *(*int64)(unsafe.Add(a, uint32(id<<(uint(g)%32))+uint32(_consts[102])))
	pX = *(*int64)(unsafe.Add(a, uint32(ie<<(uint(g)%32))+uint32(_consts[97])))
	pY = *(*int64)(unsafe.Add(a, uint32(ig<<(uint(g)%32))+uint32(_consts[103])))
	eF = eE ^ (pR ^ (pS ^ (pT ^ (pU ^ (pV ^ (pW ^ (pX ^ pY)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF
	pZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(N)%32))&n)+uint32(_consts[101])))
	p0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(O)%32))&n)+uint32(_consts[102])))
	p1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(P)%32))&n)+uint32(_consts[103])))
	p2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[97])))
	p3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[98])))
	p4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[99])))
	p5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[100])))
	p6 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[100])))
	p7 = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(g)%32)&n)+uint32(_consts[100])))
	eG = pZ ^ (p0 ^ (p1 ^ (p2 ^ (p3 ^ (p4 ^ (p5 ^ (p6 ^ p7)))))))
	p8 = *(*int64)(unsafe.Add(a, uint32(h0<<(uint(g)%32))+uint32(_consts[101])))
	p9 = *(*int64)(unsafe.Add(a, uint32(h1<<(uint(g)%32))+uint32(_consts[102])))
	qa = *(*int64)(unsafe.Add(a, uint32(h2<<(uint(g)%32))+uint32(_consts[103])))
	qb = *(*int64)(unsafe.Add(a, uint32(h3<<(uint(g)%32))+uint32(_consts[97])))
	qc = *(*int64)(unsafe.Add(a, uint32(h4<<(uint(g)%32))+uint32(_consts[98])))
	qd = *(*int64)(unsafe.Add(a, uint32(h5<<(uint(g)%32))+uint32(_consts[99])))
	qe = *(*int64)(unsafe.Add(a, uint32(h6<<(uint(g)%32))+uint32(_consts[100])))
	qf = *(*int64)(unsafe.Add(a, uint32(h7<<(uint(g)%32))+uint32(_consts[104])))
	eH = eG ^ (p8 ^ (p9 ^ (qa ^ (qb ^ (qc ^ (qd ^ (qe ^ qf)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	cQ = ca + 8
	if cQ != 16464 {
		aC = eG
		aD = ew
		aE = eu
		aF = es
		aG = eE
		aH = eC
		aI = eA
		aJ = ey
		ca = cQ
		goto H
	}
	if cO != 0 {
		goto I
	}
	qg = *(*int64)(unsafe.Add(a, uint32(w)))
	qh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qg ^ qh ^ eH
	qi = *(*int64)(unsafe.Add(a, uint32(w)+8))
	qj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qi ^ qj ^ ex
	qk = *(*int64)(unsafe.Add(a, uint32(w)+16))
	ql = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qk ^ ql ^ ev
	qm = *(*int64)(unsafe.Add(a, uint32(w)+24))
	qn = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qm ^ qn ^ et
	qo = *(*int64)(unsafe.Add(a, uint32(w)+32))
	qp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qo ^ qp ^ eF
	qq = *(*int64)(unsafe.Add(a, uint32(w)+40))
	qr = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = qq ^ qr ^ eD
	qs = *(*int64)(unsafe.Add(a, uint32(w)+48))
	qt = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = qs ^ qt ^ eB
	qu = *(*int64)(unsafe.Add(a, uint32(w)+56))
	qv = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = qu ^ qv ^ ez
J:
	cX = cP - 1
	if cX != 0 {
		w = w - -64
		cP = cX
		goto E
	}
	co = 0
	goto f
F:
	dW = *(*int64)(unsafe.Add(a, uint32(w)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	n2 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3 ^ n2
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4 ^ d2
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5 ^ d1
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6 ^ d0
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7 ^ dZ
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d8 ^ dY
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9 ^ dX
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ej = d3
	ek = d4
	el = d5
	em = d6
	en = d7
	eo = d8
	ep = d9
	eq = ea
	er = ea ^ dW
	goto G
I:
	bi = -64
K:
	cR = l0 + bi
	cb = -64
	cS = cR - cb
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = w + bi
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT-cb))))
	cU = b + bi
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cb))))
	i6 = i3 ^ (i4 ^ i5)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(i6)
	cc = 65
	cV = cR + cc
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cc))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+cc))))
	ja = i7 ^ (i8 ^ i9)
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(ja)
	cW = bi + 2
	if cW != 0 {
		bi = cW
		goto K
	}
	goto J
q:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	cd = int32(int64(int32(uint32(jc)>>(uint(cJ-bq)%32))) | int64(bz))
	if H != 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(aA+G))) = uint8(cd)
M:
	ce = bh + 8
	if uint32(ce) < 512 {
		goto N
	}
	jf = m.G0
	c = jf + -64
	cZ = G & 7
	x = G
	c0 = 1
O:
	if cZ != 0 {
		goto P
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l0)))
	qx = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eX ^ qx
	eY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qy = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eY ^ qy
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	qz = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eZ ^ qz
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	qA = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e0 ^ qA
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	qB = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e1 ^ qB
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	qC = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e2 ^ qC
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	qD = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e3 ^ qD
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	qE = *(*int64)(unsafe.Add(a, uint32(x)+56))
	e5 = eX
	e6 = eY
	e7 = eZ
	e8 = e0
	e9 = e1
	fa = e2
	fb = e3
	fc = e4
	fd = e4 ^ qE
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fd
	aK = e5
	aL = e6
	aM = e7
	aN = e8
	aO = e9
	aP = fa
	aQ = fb
	aR = fc
	cf = 16384
R:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	ak = 29
	C = 2040
	o = 3
	qF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	al = 37
	qG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	am = 45
	qH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	an = 53
	Q = 56
	qI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	bA = base.I32_wrap_i64(aN)
	h = 6
	p = 16320
	qJ = *(*int64)(unsafe.Add(a, uint32(bA<<(uint(h)%32)&p)+uint32(_consts[100])))
	bB = base.I32_wrap_i64(aM)
	R = 2
	qK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(R)%32))&p)+uint32(_consts[101])))
	bC = base.I32_wrap_i64(aL)
	S = 10
	qL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(S)%32))&p)+uint32(_consts[102])))
	bD = base.I32_wrap_i64(aK)
	T = 18
	qM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(T)%32))&p)+uint32(_consts[103])))
	fe = qF ^ (qG ^ (qH ^ (qI ^ (qJ ^ (qK ^ (qL ^ qM))))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	qN = *(*int64)(unsafe.Add(a, uint32(ka<<(uint(h)%32))+uint32(_consts[97])))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	qO = *(*int64)(unsafe.Add(a, uint32(kb<<(uint(h)%32))+uint32(_consts[98])))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	qP = *(*int64)(unsafe.Add(a, uint32(kc<<(uint(h)%32))+uint32(_consts[99])))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	qQ = *(*int64)(unsafe.Add(a, uint32(kd<<(uint(h)%32))+uint32(_consts[104])))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	qR = *(*int64)(unsafe.Add(a, uint32(ke<<(uint(h)%32))+uint32(_consts[100])))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	qS = *(*int64)(unsafe.Add(a, uint32(kf<<(uint(h)%32))+uint32(_consts[101])))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	qT = *(*int64)(unsafe.Add(a, uint32(kg<<(uint(h)%32))+uint32(_consts[103])))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	qU = *(*int64)(unsafe.Add(a, uint32(kh<<(uint(h)%32))+uint32(_consts[102])))
	ff = fe ^ (qN ^ (qO ^ (qP ^ (qQ ^ (qR ^ (qS ^ (qT ^ qU)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ff
	qV = *(*int64)(unsafe.Add(a, uint32(j2<<(uint(h)%32))+uint32(_consts[103])))
	qW = *(*int64)(unsafe.Add(a, uint32(j3<<(uint(h)%32))+uint32(_consts[97])))
	qX = *(*int64)(unsafe.Add(a, uint32(j4<<(uint(h)%32))+uint32(_consts[98])))
	qY = *(*int64)(unsafe.Add(a, uint32(j5<<(uint(h)%32))+uint32(_consts[99])))
	qZ = *(*int64)(unsafe.Add(a, uint32(j6<<(uint(h)%32))+uint32(_consts[104])))
	q0 = *(*int64)(unsafe.Add(a, uint32(j7<<(uint(h)%32))+uint32(_consts[100])))
	q1 = *(*int64)(unsafe.Add(a, uint32(j8<<(uint(h)%32))+uint32(_consts[102])))
	q2 = *(*int64)(unsafe.Add(a, uint32(j9<<(uint(h)%32))+uint32(_consts[101])))
	bE = base.I32_wrap_i64(aR)
	q3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(T)%32))&p)+uint32(_consts[103])))
	q4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	q5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	q6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	q7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	q8 = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(h)%32)&p)+uint32(_consts[100])))
	q9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(R)%32))&p)+uint32(_consts[101])))
	ra = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(S)%32))&p)+uint32(_consts[102])))
	fg = q3 ^ (q4 ^ (q5 ^ (q6 ^ (q7 ^ (q8 ^ (q9 ^ ra))))))
	fh = qV ^ (qW ^ (qX ^ (qY ^ (qZ ^ (q0 ^ (q1 ^ q2)))))) ^ fg
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fh
	rb = *(*int64)(unsafe.Add(a, uint32(jU<<(uint(h)%32))+uint32(_consts[102])))
	rc = *(*int64)(unsafe.Add(a, uint32(jV<<(uint(h)%32))+uint32(_consts[103])))
	rd = *(*int64)(unsafe.Add(a, uint32(jW<<(uint(h)%32))+uint32(_consts[97])))
	re = *(*int64)(unsafe.Add(a, uint32(jX<<(uint(h)%32))+uint32(_consts[98])))
	rf = *(*int64)(unsafe.Add(a, uint32(jY<<(uint(h)%32))+uint32(_consts[99])))
	rg = *(*int64)(unsafe.Add(a, uint32(jZ<<(uint(h)%32))+uint32(_consts[104])))
	rh = *(*int64)(unsafe.Add(a, uint32(j0<<(uint(h)%32))+uint32(_consts[101])))
	ri = *(*int64)(unsafe.Add(a, uint32(j1<<(uint(h)%32))+uint32(_consts[100])))
	rj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(S)%32))&p)+uint32(_consts[102])))
	bF = base.I32_wrap_i64(aQ)
	rk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(T)%32))&p)+uint32(_consts[103])))
	rl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	rm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	rn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	ro = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	rp = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(h)%32)&p)+uint32(_consts[100])))
	rq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(R)%32))&p)+uint32(_consts[101])))
	fi = rj ^ (rk ^ (rl ^ (rm ^ (rn ^ (ro ^ (rp ^ rq))))))
	fj = rb ^ (rc ^ (rd ^ (re ^ (rf ^ (rg ^ (rh ^ ri)))))) ^ fi
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	rr = *(*int64)(unsafe.Add(a, uint32(jM<<(uint(h)%32))+uint32(_consts[100])))
	rs = *(*int64)(unsafe.Add(a, uint32(jN<<(uint(h)%32))+uint32(_consts[101])))
	rt = *(*int64)(unsafe.Add(a, uint32(jO<<(uint(h)%32))+uint32(_consts[102])))
	ru = *(*int64)(unsafe.Add(a, uint32(jP<<(uint(h)%32))+uint32(_consts[103])))
	rv = *(*int64)(unsafe.Add(a, uint32(jQ<<(uint(h)%32))+uint32(_consts[97])))
	rw = *(*int64)(unsafe.Add(a, uint32(jR<<(uint(h)%32))+uint32(_consts[98])))
	rx = *(*int64)(unsafe.Add(a, uint32(jS<<(uint(h)%32))+uint32(_consts[104])))
	ry = *(*int64)(unsafe.Add(a, uint32(jT<<(uint(h)%32))+uint32(_consts[99])))
	rz = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(h)%32)&p)+uint32(_consts[100])))
	rA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(R)%32))&p)+uint32(_consts[101])))
	bG = base.I32_wrap_i64(aP)
	rB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(S)%32))&p)+uint32(_consts[102])))
	bH = base.I32_wrap_i64(aO)
	rC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(T)%32))&p)+uint32(_consts[103])))
	rD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	rE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	rF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	rG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	fk = rz ^ (rA ^ (rB ^ (rC ^ (rD ^ (rE ^ (rF ^ rG))))))
	fl = rr ^ (rs ^ (rt ^ (ru ^ (rv ^ (rw ^ (rx ^ ry)))))) ^ fk
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fl
	rH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	rI = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(h)%32)&p)+uint32(_consts[100])))
	rJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(R)%32))&p)+uint32(_consts[101])))
	rK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(S)%32))&p)+uint32(_consts[102])))
	rL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(T)%32))&p)+uint32(_consts[103])))
	rM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	rN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	rO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	fm = rH ^ (rI ^ (rJ ^ (rK ^ (rL ^ (rM ^ (rN ^ rO))))))
	rP = *(*int64)(unsafe.Add(a, uint32(jE<<(uint(h)%32))+uint32(_consts[104])))
	rQ = *(*int64)(unsafe.Add(a, uint32(jF<<(uint(h)%32))+uint32(_consts[100])))
	rR = *(*int64)(unsafe.Add(a, uint32(jG<<(uint(h)%32))+uint32(_consts[101])))
	rS = *(*int64)(unsafe.Add(a, uint32(jH<<(uint(h)%32))+uint32(_consts[102])))
	rT = *(*int64)(unsafe.Add(a, uint32(jI<<(uint(h)%32))+uint32(_consts[103])))
	rU = *(*int64)(unsafe.Add(a, uint32(jJ<<(uint(h)%32))+uint32(_consts[97])))
	rV = *(*int64)(unsafe.Add(a, uint32(jK<<(uint(h)%32))+uint32(_consts[99])))
	rW = *(*int64)(unsafe.Add(a, uint32(jL<<(uint(h)%32))+uint32(_consts[98])))
	fn = fm ^ (rP ^ (rQ ^ (rR ^ (rS ^ (rT ^ (rU ^ (rV ^ rW)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fn
	rX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	rY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	rZ = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(h)%32)&p)+uint32(_consts[100])))
	r0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(R)%32))&p)+uint32(_consts[101])))
	r1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(S)%32))&p)+uint32(_consts[102])))
	r2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(T)%32))&p)+uint32(_consts[103])))
	r3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	r4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	fo = rX ^ (rY ^ (rZ ^ (r0 ^ (r1 ^ (r2 ^ (r3 ^ r4))))))
	r5 = *(*int64)(unsafe.Add(a, uint32(jw<<(uint(h)%32))+uint32(_consts[99])))
	r6 = *(*int64)(unsafe.Add(a, uint32(jx<<(uint(h)%32))+uint32(_consts[104])))
	r7 = *(*int64)(unsafe.Add(a, uint32(jy<<(uint(h)%32))+uint32(_consts[100])))
	r8 = *(*int64)(unsafe.Add(a, uint32(jz<<(uint(h)%32))+uint32(_consts[101])))
	r9 = *(*int64)(unsafe.Add(a, uint32(jA<<(uint(h)%32))+uint32(_consts[102])))
	sa = *(*int64)(unsafe.Add(a, uint32(jB<<(uint(h)%32))+uint32(_consts[103])))
	sb = *(*int64)(unsafe.Add(a, uint32(jC<<(uint(h)%32))+uint32(_consts[98])))
	sc = *(*int64)(unsafe.Add(a, uint32(jD<<(uint(h)%32))+uint32(_consts[97])))
	fp = fo ^ (r5 ^ (r6 ^ (r7 ^ (r8 ^ (r9 ^ (sa ^ (sb ^ sc)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fp
	sd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	se = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	sf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	sg = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(h)%32)&p)+uint32(_consts[100])))
	sh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(R)%32))&p)+uint32(_consts[101])))
	si = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(S)%32))&p)+uint32(_consts[102])))
	sj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(T)%32))&p)+uint32(_consts[103])))
	sk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	fq = sd ^ (se ^ (sf ^ (sg ^ (sh ^ (si ^ (sj ^ sk))))))
	sl = *(*int64)(unsafe.Add(a, uint32(jo<<(uint(h)%32))+uint32(_consts[98])))
	sm = *(*int64)(unsafe.Add(a, uint32(jp<<(uint(h)%32))+uint32(_consts[99])))
	sn = *(*int64)(unsafe.Add(a, uint32(jq<<(uint(h)%32))+uint32(_consts[104])))
	so = *(*int64)(unsafe.Add(a, uint32(jr<<(uint(h)%32))+uint32(_consts[100])))
	sp = *(*int64)(unsafe.Add(a, uint32(js<<(uint(h)%32))+uint32(_consts[101])))
	sq = *(*int64)(unsafe.Add(a, uint32(jt<<(uint(h)%32))+uint32(_consts[102])))
	sr = *(*int64)(unsafe.Add(a, uint32(ju<<(uint(h)%32))+uint32(_consts[97])))
	ss = *(*int64)(unsafe.Add(a, uint32(jv<<(uint(h)%32))+uint32(_consts[103])))
	fr = fq ^ (sl ^ (sm ^ (sn ^ (so ^ (sp ^ (sq ^ (sr ^ ss)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fr
	st = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(R)%32))&p)+uint32(_consts[101])))
	su = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(S)%32))&p)+uint32(_consts[102])))
	sv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(T)%32))&p)+uint32(_consts[103])))
	sw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[97])))
	sx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[98])))
	sy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[99])))
	sz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[100])))
	sA = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[100])))
	sB = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(h)%32)&p)+uint32(_consts[100])))
	fs = st ^ (su ^ (sv ^ (sw ^ (sx ^ (sy ^ (sz ^ (sA ^ sB)))))))
	sC = *(*int64)(unsafe.Add(a, uint32(jg<<(uint(h)%32))+uint32(_consts[101])))
	sD = *(*int64)(unsafe.Add(a, uint32(jh<<(uint(h)%32))+uint32(_consts[102])))
	sE = *(*int64)(unsafe.Add(a, uint32(ji<<(uint(h)%32))+uint32(_consts[103])))
	sF = *(*int64)(unsafe.Add(a, uint32(jj<<(uint(h)%32))+uint32(_consts[97])))
	sG = *(*int64)(unsafe.Add(a, uint32(jk<<(uint(h)%32))+uint32(_consts[98])))
	sH = *(*int64)(unsafe.Add(a, uint32(jl<<(uint(h)%32))+uint32(_consts[99])))
	sI = *(*int64)(unsafe.Add(a, uint32(jm<<(uint(h)%32))+uint32(_consts[100])))
	sJ = *(*int64)(unsafe.Add(a, uint32(jn<<(uint(h)%32))+uint32(_consts[104])))
	ft = fs ^ (sC ^ (sD ^ (sE ^ (sF ^ (sG ^ (sH ^ (sI ^ sJ)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = ft
	c1 = cf + 8
	if c1 != 16464 {
		aK = fs
		aL = fi
		aM = fg
		aN = fe
		aO = fq
		aP = fo
		aQ = fm
		aR = fk
		cf = c1
		goto R
	}
	if cZ != 0 {
		goto S
	}
	sK = *(*int64)(unsafe.Add(a, uint32(x)))
	sL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sK ^ sL ^ ft
	sM = *(*int64)(unsafe.Add(a, uint32(x)+8))
	sN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sM ^ sN ^ fj
	sO = *(*int64)(unsafe.Add(a, uint32(x)+16))
	sP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sO ^ sP ^ fh
	sQ = *(*int64)(unsafe.Add(a, uint32(x)+24))
	sR = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sQ ^ sR ^ ff
	sS = *(*int64)(unsafe.Add(a, uint32(x)+32))
	sT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sS ^ sT ^ fr
	sU = *(*int64)(unsafe.Add(a, uint32(x)+40))
	sV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = sU ^ sV ^ fp
	sW = *(*int64)(unsafe.Add(a, uint32(x)+48))
	sX = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sW ^ sX ^ fn
	sY = *(*int64)(unsafe.Add(a, uint32(x)+56))
	sZ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = sY ^ sZ ^ fl
T:
	c8 = c0 - 1
	if c8 != 0 {
		x = x - -64
		c0 = c8
		goto O
	}
	ci = ce & 511
	c9 = 0
U:
	da = K + 1
	db = bg - 8
	if H == 0 {
		cn = da
		bQ = db
		bR = ci
		goto e
	}
	dq = da
	dr = db
	ds = c9
	dt = ci
	du = cd << (uint(cK) % 32)
	goto C
L:
	cY = aA + G
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	je = jd | int32(uint32(cd&255)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(je)
	goto M
N:
	ci = ce
	c9 = aA + 1
	goto U
P:
	eI = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l0)))
	qw = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eP ^ qw
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eQ ^ eO
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eR ^ eN
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS ^ eM
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eT ^ eL
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eU ^ eK
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eV ^ eJ
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e5 = eP
	e6 = eQ
	e7 = eR
	e8 = eS
	e9 = eT
	fa = eU
	fb = eV
	fc = eW
	fd = eW ^ eI
	goto Q
S:
	bj = -64
V:
	c2 = l0 + bj
	cg = -64
	c3 = c2 - cg
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = x + bj
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c4-cg))))
	c5 = c + bj
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c5-cg))))
	kl = ki ^ (kj ^ kk)
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(kl)
	ch = 65
	c6 = c2 + ch
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c4+ch))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c5+ch))))
	kp = km ^ (kn ^ ko)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(kp)
	c7 = bj + 2
	if c7 != 0 {
		bj = c7
		goto V
	}
	goto T
r:
	dc = aA + G
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	kr = kq | int32(uint32(bz&255)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(kr)
	goto s
t:
	cm = dd
	dp = aA + 1
	goto A
v:
	fu = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l0)))
	s0 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fB ^ s0
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fC ^ fA
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fD ^ fz
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fE ^ fy
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fF ^ fx
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fG ^ fw
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fH ^ fv
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fR = fB
	fS = fC
	fT = fD
	fU = fE
	fV = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fI ^ fu
	goto w
y:
	bk = -64
W:
	dh = l0 + bk
	ck = -64
	di = dh - ck
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dj = y + bk
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(dj-ck))))
	dk = d + bk
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(dk-ck))))
	ly = lv ^ (lw ^ lx)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ly)
	cl = 65
	dl = dh + cl
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(dj+cl))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dk+cl))))
	lC = lz ^ (lA ^ lB)
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(lC)
	dm = bk + 2
	if dm != 0 {
		bk = dm
		goto W
	}
	goto z
B:
	cn = K
	bQ = 0
	bR = cm
	goto e
d:
	dJ = int32(uint32(aB) >> 3)
	ct = 512 - aB
	if uint32(ct) <= uint32(J) {
		goto X
	}
	dU = int32(uint32(J) >> 3)
	if dU != 0 {
		goto Y
	}
Z:
	dV = I
	cy = J + aB
	cz = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cy
	if cz != 0 {
		bl = dV
		bm = cz
		bn = cy
		I = bl
		J = bm
		aB = bn
		goto c
	}
	goto b
j:
	gg = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	vu = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gn ^ vu
	gp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gp ^ gm
	gq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gq ^ gl
	gr = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gr ^ gk
	gs = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gs ^ gj
	gt = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gt ^ gi
	gu = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gu ^ gh
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gE = gn
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	gJ = gt
	gK = gu
	gL = gv
	gM = gv ^ gg
	goto k
m:
	bo = -64
ab:
	dB = l0 + bo
	cr = -64
	dC = dB - cr
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dD = z + bo
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(dD-cr))))
	dE = e + bo
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dE-cr))))
	mM = mJ ^ (mK ^ mL)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(mM)
	cs = 65
	dF = dB + cs
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(dD+cs))))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(dE+cs))))
	mQ = mN ^ (mO ^ mP)
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(mQ)
	dG = bo + 2
	if dG != 0 {
		bo = dG
		goto ab
	}
	goto n
X:
	cu = int32(uint32(ct) >> 3)
	if cu != 0 {
		goto ac
	}
ad:
	mR = m.G0
	f = mR + -64
	dK = bS & 7
	A = bS
	dL = 1
ae:
	if dK != 0 {
		goto af
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l0)))
	xZ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hi ^ xZ
	hj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hj ^ x0
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x1 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hk ^ x1
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x2 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hl ^ x2
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x3 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hm ^ x3
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x4 = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hn ^ x4
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	x5 = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ho ^ x5
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x6 = *(*int64)(unsafe.Add(a, uint32(A)+56))
	hq = hi
	hr = hj
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hp ^ x6
ag:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hy
	a8 = hq
	a9 = hr
	ba = hs
	bb = ht
	bc = hu
	bd = hv
	be = hw
	bf = hx
	cv = 16384
ah:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	aw = 29
	F = 2040
	u = 3
	x7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	ax = 37
	x8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	ay = 45
	x9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	az = 53
	ac = 56
	ya = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	b1 = base.I32_wrap_i64(bb)
	k = 6
	v = 16320
	yb = *(*int64)(unsafe.Add(a, uint32(b1<<(uint(k)%32)&v)+uint32(_consts[100])))
	b2 = base.I32_wrap_i64(ba)
	ad = 2
	yc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	b3 = base.I32_wrap_i64(a9)
	ae = 10
	yd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	b4 = base.I32_wrap_i64(a8)
	af = 18
	ye = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(af)%32))&v)+uint32(_consts[103])))
	hz = x7 ^ (x8 ^ (x9 ^ (ya ^ (yb ^ (yc ^ (yd ^ ye))))))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	yf = *(*int64)(unsafe.Add(a, uint32(nM<<(uint(k)%32))+uint32(_consts[97])))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	yg = *(*int64)(unsafe.Add(a, uint32(nN<<(uint(k)%32))+uint32(_consts[98])))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	yh = *(*int64)(unsafe.Add(a, uint32(nO<<(uint(k)%32))+uint32(_consts[99])))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	yi = *(*int64)(unsafe.Add(a, uint32(nP<<(uint(k)%32))+uint32(_consts[104])))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	yj = *(*int64)(unsafe.Add(a, uint32(nQ<<(uint(k)%32))+uint32(_consts[100])))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	yk = *(*int64)(unsafe.Add(a, uint32(nR<<(uint(k)%32))+uint32(_consts[101])))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	yl = *(*int64)(unsafe.Add(a, uint32(nS<<(uint(k)%32))+uint32(_consts[103])))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	ym = *(*int64)(unsafe.Add(a, uint32(nT<<(uint(k)%32))+uint32(_consts[102])))
	hA = hz ^ (yf ^ (yg ^ (yh ^ (yi ^ (yj ^ (yk ^ (yl ^ ym)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hA
	yn = *(*int64)(unsafe.Add(a, uint32(nE<<(uint(k)%32))+uint32(_consts[103])))
	yo = *(*int64)(unsafe.Add(a, uint32(nF<<(uint(k)%32))+uint32(_consts[97])))
	yp = *(*int64)(unsafe.Add(a, uint32(nG<<(uint(k)%32))+uint32(_consts[98])))
	yq = *(*int64)(unsafe.Add(a, uint32(nH<<(uint(k)%32))+uint32(_consts[99])))
	yr = *(*int64)(unsafe.Add(a, uint32(nI<<(uint(k)%32))+uint32(_consts[104])))
	ys = *(*int64)(unsafe.Add(a, uint32(nJ<<(uint(k)%32))+uint32(_consts[100])))
	yt = *(*int64)(unsafe.Add(a, uint32(nK<<(uint(k)%32))+uint32(_consts[102])))
	yu = *(*int64)(unsafe.Add(a, uint32(nL<<(uint(k)%32))+uint32(_consts[101])))
	b5 = base.I32_wrap_i64(bf)
	yv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(af)%32))&v)+uint32(_consts[103])))
	yw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	yx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	yy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	yz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	yA = *(*int64)(unsafe.Add(a, uint32(b2<<(uint(k)%32)&v)+uint32(_consts[100])))
	yB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	yC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	hB = yv ^ (yw ^ (yx ^ (yy ^ (yz ^ (yA ^ (yB ^ yC))))))
	hC = yn ^ (yo ^ (yp ^ (yq ^ (yr ^ (ys ^ (yt ^ yu)))))) ^ hB
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hC
	yD = *(*int64)(unsafe.Add(a, uint32(nw<<(uint(k)%32))+uint32(_consts[102])))
	yE = *(*int64)(unsafe.Add(a, uint32(nx<<(uint(k)%32))+uint32(_consts[103])))
	yF = *(*int64)(unsafe.Add(a, uint32(ny<<(uint(k)%32))+uint32(_consts[97])))
	yG = *(*int64)(unsafe.Add(a, uint32(nz<<(uint(k)%32))+uint32(_consts[98])))
	yH = *(*int64)(unsafe.Add(a, uint32(nA<<(uint(k)%32))+uint32(_consts[99])))
	yI = *(*int64)(unsafe.Add(a, uint32(nB<<(uint(k)%32))+uint32(_consts[104])))
	yJ = *(*int64)(unsafe.Add(a, uint32(nC<<(uint(k)%32))+uint32(_consts[101])))
	yK = *(*int64)(unsafe.Add(a, uint32(nD<<(uint(k)%32))+uint32(_consts[100])))
	yL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	b6 = base.I32_wrap_i64(be)
	yM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(af)%32))&v)+uint32(_consts[103])))
	yN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	yO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	yP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	yQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	yR = *(*int64)(unsafe.Add(a, uint32(b3<<(uint(k)%32)&v)+uint32(_consts[100])))
	yS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	hD = yL ^ (yM ^ (yN ^ (yO ^ (yP ^ (yQ ^ (yR ^ yS))))))
	hE = yD ^ (yE ^ (yF ^ (yG ^ (yH ^ (yI ^ (yJ ^ yK)))))) ^ hD
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hE
	yT = *(*int64)(unsafe.Add(a, uint32(no<<(uint(k)%32))+uint32(_consts[100])))
	yU = *(*int64)(unsafe.Add(a, uint32(np<<(uint(k)%32))+uint32(_consts[101])))
	yV = *(*int64)(unsafe.Add(a, uint32(nq<<(uint(k)%32))+uint32(_consts[102])))
	yW = *(*int64)(unsafe.Add(a, uint32(nr<<(uint(k)%32))+uint32(_consts[103])))
	yX = *(*int64)(unsafe.Add(a, uint32(ns<<(uint(k)%32))+uint32(_consts[97])))
	yY = *(*int64)(unsafe.Add(a, uint32(nt<<(uint(k)%32))+uint32(_consts[98])))
	yZ = *(*int64)(unsafe.Add(a, uint32(nu<<(uint(k)%32))+uint32(_consts[104])))
	y0 = *(*int64)(unsafe.Add(a, uint32(nv<<(uint(k)%32))+uint32(_consts[99])))
	y1 = *(*int64)(unsafe.Add(a, uint32(b5<<(uint(k)%32)&v)+uint32(_consts[100])))
	y2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	b7 = base.I32_wrap_i64(bd)
	y3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	b8 = base.I32_wrap_i64(bc)
	y4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(af)%32))&v)+uint32(_consts[103])))
	y5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	y6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	y7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	y8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	hF = y1 ^ (y2 ^ (y3 ^ (y4 ^ (y5 ^ (y6 ^ (y7 ^ y8))))))
	hG = yT ^ (yU ^ (yV ^ (yW ^ (yX ^ (yY ^ (yZ ^ y0)))))) ^ hF
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hG
	y9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	za = *(*int64)(unsafe.Add(a, uint32(b6<<(uint(k)%32)&v)+uint32(_consts[100])))
	zb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	zc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	zd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(af)%32))&v)+uint32(_consts[103])))
	ze = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	zf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	zg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	hH = y9 ^ (za ^ (zb ^ (zc ^ (zd ^ (ze ^ (zf ^ zg))))))
	zh = *(*int64)(unsafe.Add(a, uint32(ng<<(uint(k)%32))+uint32(_consts[104])))
	zi = *(*int64)(unsafe.Add(a, uint32(nh<<(uint(k)%32))+uint32(_consts[100])))
	zj = *(*int64)(unsafe.Add(a, uint32(ni<<(uint(k)%32))+uint32(_consts[101])))
	zk = *(*int64)(unsafe.Add(a, uint32(nj<<(uint(k)%32))+uint32(_consts[102])))
	zl = *(*int64)(unsafe.Add(a, uint32(nk<<(uint(k)%32))+uint32(_consts[103])))
	zm = *(*int64)(unsafe.Add(a, uint32(nl<<(uint(k)%32))+uint32(_consts[97])))
	zn = *(*int64)(unsafe.Add(a, uint32(nm<<(uint(k)%32))+uint32(_consts[99])))
	zo = *(*int64)(unsafe.Add(a, uint32(nn<<(uint(k)%32))+uint32(_consts[98])))
	hI = hH ^ (zh ^ (zi ^ (zj ^ (zk ^ (zl ^ (zm ^ (zn ^ zo)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hI
	zp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	zq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	zr = *(*int64)(unsafe.Add(a, uint32(b7<<(uint(k)%32)&v)+uint32(_consts[100])))
	zs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	zt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	zu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(af)%32))&v)+uint32(_consts[103])))
	zv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	zw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	hJ = zp ^ (zq ^ (zr ^ (zs ^ (zt ^ (zu ^ (zv ^ zw))))))
	zx = *(*int64)(unsafe.Add(a, uint32(m8<<(uint(k)%32))+uint32(_consts[99])))
	zy = *(*int64)(unsafe.Add(a, uint32(m9<<(uint(k)%32))+uint32(_consts[104])))
	zz = *(*int64)(unsafe.Add(a, uint32(na<<(uint(k)%32))+uint32(_consts[100])))
	zA = *(*int64)(unsafe.Add(a, uint32(nb<<(uint(k)%32))+uint32(_consts[101])))
	zB = *(*int64)(unsafe.Add(a, uint32(nc<<(uint(k)%32))+uint32(_consts[102])))
	zC = *(*int64)(unsafe.Add(a, uint32(nd<<(uint(k)%32))+uint32(_consts[103])))
	zD = *(*int64)(unsafe.Add(a, uint32(ne<<(uint(k)%32))+uint32(_consts[98])))
	zE = *(*int64)(unsafe.Add(a, uint32(nf<<(uint(k)%32))+uint32(_consts[97])))
	hK = hJ ^ (zx ^ (zy ^ (zz ^ (zA ^ (zB ^ (zC ^ (zD ^ zE)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hK
	zF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	zG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	zH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	zI = *(*int64)(unsafe.Add(a, uint32(b8<<(uint(k)%32)&v)+uint32(_consts[100])))
	zJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	zK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	zL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(af)%32))&v)+uint32(_consts[103])))
	zM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	hL = zF ^ (zG ^ (zH ^ (zI ^ (zJ ^ (zK ^ (zL ^ zM))))))
	zN = *(*int64)(unsafe.Add(a, uint32(m0<<(uint(k)%32))+uint32(_consts[98])))
	zO = *(*int64)(unsafe.Add(a, uint32(m1<<(uint(k)%32))+uint32(_consts[99])))
	zP = *(*int64)(unsafe.Add(a, uint32(m2<<(uint(k)%32))+uint32(_consts[104])))
	zQ = *(*int64)(unsafe.Add(a, uint32(m3<<(uint(k)%32))+uint32(_consts[100])))
	zR = *(*int64)(unsafe.Add(a, uint32(m4<<(uint(k)%32))+uint32(_consts[101])))
	zS = *(*int64)(unsafe.Add(a, uint32(m5<<(uint(k)%32))+uint32(_consts[102])))
	zT = *(*int64)(unsafe.Add(a, uint32(m6<<(uint(k)%32))+uint32(_consts[97])))
	zU = *(*int64)(unsafe.Add(a, uint32(m7<<(uint(k)%32))+uint32(_consts[103])))
	hM = hL ^ (zN ^ (zO ^ (zP ^ (zQ ^ (zR ^ (zS ^ (zT ^ zU)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hM
	zV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ad)%32))&v)+uint32(_consts[101])))
	zW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ae)%32))&v)+uint32(_consts[102])))
	zX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(af)%32))&v)+uint32(_consts[103])))
	zY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[97])))
	zZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[98])))
	z0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[99])))
	z1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[100])))
	z2 = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[100])))
	z3 = *(*int64)(unsafe.Add(a, uint32(b4<<(uint(k)%32)&v)+uint32(_consts[100])))
	hN = zV ^ (zW ^ (zX ^ (zY ^ (zZ ^ (z0 ^ (z1 ^ (z2 ^ z3)))))))
	z4 = *(*int64)(unsafe.Add(a, uint32(mS<<(uint(k)%32))+uint32(_consts[101])))
	z5 = *(*int64)(unsafe.Add(a, uint32(mT<<(uint(k)%32))+uint32(_consts[102])))
	z6 = *(*int64)(unsafe.Add(a, uint32(mU<<(uint(k)%32))+uint32(_consts[103])))
	z7 = *(*int64)(unsafe.Add(a, uint32(mV<<(uint(k)%32))+uint32(_consts[97])))
	z8 = *(*int64)(unsafe.Add(a, uint32(mW<<(uint(k)%32))+uint32(_consts[98])))
	z9 = *(*int64)(unsafe.Add(a, uint32(mX<<(uint(k)%32))+uint32(_consts[99])))
	Aa = *(*int64)(unsafe.Add(a, uint32(mY<<(uint(k)%32))+uint32(_consts[100])))
	Ab = *(*int64)(unsafe.Add(a, uint32(mZ<<(uint(k)%32))+uint32(_consts[104])))
	hO = hN ^ (z4 ^ (z5 ^ (z6 ^ (z7 ^ (z8 ^ (z9 ^ (Aa ^ Ab)))))))
	*(*int64)(unsafe.Add(a, uint32(f))) = hO
	dM = cv + 8
	if dM != 16464 {
		a8 = hN
		a9 = hD
		ba = hB
		bb = hz
		bc = hL
		bd = hJ
		be = hH
		bf = hF
		cv = dM
		goto ah
	}
	if dK != 0 {
		goto ai
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(A)))
	Ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ac ^ Ad ^ hO
	Ae = *(*int64)(unsafe.Add(a, uint32(A)+8))
	Af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ae ^ Af ^ hE
	Ag = *(*int64)(unsafe.Add(a, uint32(A)+16))
	Ah = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ag ^ Ah ^ hC
	Ai = *(*int64)(unsafe.Add(a, uint32(A)+24))
	Aj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ai ^ Aj ^ hA
	Ak = *(*int64)(unsafe.Add(a, uint32(A)+32))
	Al = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ak ^ Al ^ hM
	Am = *(*int64)(unsafe.Add(a, uint32(A)+40))
	An = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Am ^ An ^ hK
	Ao = *(*int64)(unsafe.Add(a, uint32(A)+48))
	Ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Ao ^ Ap ^ hI
	Aq = *(*int64)(unsafe.Add(a, uint32(A)+56))
	Ar = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Aq ^ Ar ^ hG
aj:
	dT = dL - 1
	if dT != 0 {
		A = A - -64
		dL = dT
		goto ae
	}
	dV = I + cu
	cy = 0
	cz = J - ct
	goto aa
ac:
	base.MemoryCopy(m, dJ+bS, I, cu)
	goto ad
af:
	g3 = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l0)))
	xY = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ha ^ xY
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hb ^ g9
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hc ^ g8
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hd ^ g7
	he = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = he ^ g6
	hf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hf ^ g5
	hg = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hg ^ g4
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	hq = ha
	hr = hb
	hs = hc
	ht = hd
	hu = he
	hv = hf
	hw = hg
	hx = hh
	hy = hh ^ g3
	goto ag
ai:
	bp = -64
ak:
	dN = l0 + bp
	cw = -64
	dO = dN - cw
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	dP = A + bp
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dP-cw))))
	dQ = f + bp
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-cw))))
	nX = nU ^ (nV ^ nW)
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(nX)
	cx = 65
	dR = dN + cx
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+cx))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+cx))))
	n1 = nY ^ (nZ ^ n0)
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(n1)
	dS = bp + 2
	if dS != 0 {
		bp = dS
		goto ak
	}
	goto aj
Y:
	base.MemoryCopy(m, dJ+bS, I, dU)
	goto Z
}
func Fn19895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, f, g, c, n, j, E, F, h, G, H, i, I, e, J int32
	var K, L, N, O, o, P, Q, R, d, S, T, U, V, W, k, p int32
	var q, r, s, X, Y, Z, t, aa, ab, u, ac, ad, v, ae, af, l int32
	var w, x, y, z, ag, ah, ai, A, aj, B, ak, al, C, am, an int32
	D = m.G0
	b = D - 4368
	m.G0 = b
	f = 0
e:
	g = l1 + f
	c = 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if n == 0 {
		goto d
	}
	if n == 47 {
		goto d
	}
	c = c + 1
	goto f
g:
	m.G0 = b + 4368
	return
h:
	j = c + f
	if j <= f {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 46 {
		goto i
	}
	if c == 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 2 {
		e = h
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if G != 46 {
		e = h
		goto c
	}
	if h < 2 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = h - 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	if I != 47 {
		i = i - 1
		goto j
	}
a:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+l1))))
	if an != 0 {
		f = j + 1
		goto e
	}
	goto g
d:
	goto h
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J <= c+e+2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = 47
	*(*uint8)(unsafe.Add(a, uint32(K+e))) = uint8(L)
	if c != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + c
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+o+c))) = uint8(R)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, b+4224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if ab&61440 != 40960 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	if 201 <= u {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[107]))
	v = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, b+112, 4096)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if uint32(v-4096) <= 4294963200 {
		goto p
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b+112+v))) = uint8(B)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ak != 47 {
		goto q
	}
	C = B
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	Fn19895(m, l0, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = F
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, N+O, g, c)
	goto m
b:
	return
n:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if V == 44 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 47152
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8831612
	Fn19851(m, 14, 9005116, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	if p == 0 {
		goto s
	}
	r = p
t:
	if uint32(k) <= 76 {
		goto u
	}
	s = 0
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[109]))))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Z = Fn27816(m, X+24457136, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	if d != 0 {
		goto w
	}
	t = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8493640
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 47152
	Fn19851(m, 14, 8578844, b - -64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
s:
	q = 25709480
	*(*int32)(unsafe.Add(a, _consts[108])) = q
	r = q
	goto t
u:
	s = k
	goto v
w:
	t = d
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 47158
	*(*int32)(unsafe.Add(a, uint32(b))) = 8831612
	Fn19851(m, 14, 9005116, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 47163
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8831612
	Fn19851(m, 14, 9005116, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	if w == 0 {
		goto y
	}
	y = w
z:
	if uint32(l) <= 76 {
		goto A
	}
	z = 0
B:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[109]))))
	ah = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ai = Fn27816(m, ag+24457136, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ai
	if d != 0 {
		goto C
	}
	A = 9355702
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8721348
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47163
	Fn19851(m, 14, 8578844, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
y:
	x = 25709480
	*(*int32)(unsafe.Add(a, _consts[108])) = x
	y = x
	goto z
A:
	z = l
	goto B
C:
	A = d
	goto D
q:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = al + (c ^ -1)
	goto r
}
func Fn20172(m *base.Module, l0 int32) {
	a := m.M
	var G, H, l, I, d, n, J, K, L, o, N, e, f, O, p, q int32
	var P, Q, R, g, S, T, U, V, W, X, Y, Z, aa, ab, c, ac int32
	var ad, ae, r, af, ag, ah, ai, aj, s, h, b, ak, al, am, t, an int32
	var ao, ap, aq, i, ar, u, as, at, au, av, aw, ax, ay, az, v, w int32
	var aA, aB, aC, aD, j, x, aE, aF, aG, y, z, aH, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, B, k, C, D, aV, aW int32
	var aX, aY, aZ, E, a0 int32
	var F int64
	_, _, _, _, _, _, _ = Q, W, Y, ah, ap, av, aF
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn19966(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l < I {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O != 0 {
		goto k
	}
	if f == 0 {
		goto c
	}
	q = f
l:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if g != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c != 0 {
		goto o
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if az != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)+48))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB&2048 == 0 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aD&5 == 1 {
		goto f
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto p
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if aI == 0 {
		goto q
	}
	A = 1
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aM != 5 {
		goto s
	}
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aO)
	if A != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aP != 6 {
		goto b
	}
	aQ = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aQ)
b:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aR)
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aS != 0 {
		goto u
	}
v:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = F
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = F
	return
a:
	return
i:
	d = 16
	n = 0
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = *(*int32)(unsafe.Add(a, uint32(J+d)))
	Fn19966(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = n + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o < N {
		d = d + 48
		n = o
		goto w
	}
	goto j
k:
	p = 23765400
	if f == p {
		q = p
		goto l
	}
	goto c
m:
	S = *(*int32)(unsafe.Add(a, _consts[110]))
	if S != 0 {
		goto x
	}
y:
	aa = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
x:
	T = *(*int32)(unsafe.Add(a, _consts[112]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = Z - 1
	goto y
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ac != 6 {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if ad == 0 {
		goto A
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if ae == 0 {
		goto B
	}
	s = c
C:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(h)
	b = s
g:
	ak = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if 0 <= ak {
		goto D
	}
E:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ay)
	goto d
z:
	b = c
	goto g
A:
	b = c
	goto g
B:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, 0, 1, 9)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	s = aj
	goto C
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if al != 0 {
		goto F
	}
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if ar == 0 {
		goto H
	}
I:
	ax = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ax)
	goto E
F:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if am == 0 {
		goto J
	}
K:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(i)
	goto G
J:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, 0, 1, 9)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto K
H:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, as+3, 1, 5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto I
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aH)
	goto b
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = base.B2i32(aK == 0)
	goto r
s:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aN)
	goto t
u:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aT == 0 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	E = base.B2i32(aZ == 0)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14038
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(E)
	goto v
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aU + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if B != 0 {
		goto N
	}
h:
	D = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20118(m, aV, D)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aX)
	E = D
	goto M
N:
	k = B
O:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 1
	C = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if C != 0 {
		k = C
		goto O
	}
	goto h
	goto h
}
func Fn20290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, g, c, U, w, V, x, W, b, X, Y, Z, y, z, A, aa int32
	var B, ab, n, C, ac, ad, ae, D, af, ag, o, ah, p, E, F, ai int32
	var aj, ak, al, am, G, an, H, I, J, ao, ap, q, K, L, aq, ar int32
	var as, N, at, au, av, aw, ax, O, ay, e, az, r, j, f, aA, aB int32
	var P, h, Q, aC, s, aD, aE, aF, R, t, aG, aH, u, S, T, aI int32
	var aJ, d, i, aK, k, aL, aM, aN, l int32
	var aO int64
	_ = aG
	v = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(U) < uint32(l1) {
		goto g
	}
	x = Fn20295(m, l0, l1, g+-4, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		l = x
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if X&4 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	y = 1
	if l1 == y {
		goto h
	}
	z = y
i:
	if Z == z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 83458
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8645452
	A = 11
	Fn19851(m, A, 9005116, g+-48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = A
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if aK&32 != 0 {
		goto j
	}
	Fn19910(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = d
c:
	m.G0 = c - -64
	return l
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83451
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	w = 11
	Fn19851(m, w, 9005116, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		l = w
		goto c
	}
a:
	return 0
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if ab != 0 {
		goto k
	}
	J = v
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ao == 0 {
		goto m
	}
	if l3 == 0 {
		goto d
	}
	N = J
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO + base.I64_extend_i32_u(N)&65535
d:
	if l2 != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = Fn19956(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if O != 0 {
		d = O
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+B))))
	r = az | 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aA&12 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+40))
	P = aB - j
	if P == 0 {
		goto f
	}
	base.MemoryFill(m, e+j, int32(0), P)
f:
	h = e + j
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(h)+1)) = Q
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(r)
	aC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = 8
	aD = int32(uint32(aC) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if r&s != 0 {
		goto p
	}
	R = 12
q:
	t = R + j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (aF - t) & 65535
	aG = Fn20196(m, b, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t + e
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(u)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(u)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e + T
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + aI
	aJ = T - S
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(aJ)
	d = u
	goto b
h:
	z = 2
	goto i
k:
	n = 1
	C = v
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = ae + n
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	o = ac + ad&(af<<8|ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ah == 0 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, b, o, g+-32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if al != am {
		goto u
	}
v:
	H = C + 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if uint32(H) < uint32(I) {
		n = n + 2
		C = H
		goto r
	}
	J = I
	goto l
s:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	E = 8
	F = Fn20290(m, l0, int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(p, E), 1, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F != 0 {
		d = F
		goto b
	}
	goto t
u:
	G = Fn20300(m, b, o, g+-32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		d = G
		goto b
	}
	goto v
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(ap+B)+8))
	K = 8
	L = Fn20290(m, l0, int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(K)%32))^base.I32_rotr(q, K), 1, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if L != 0 {
		d = L
		goto b
	}
	if l3 == 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ar != 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	N = as
	goto n
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = Fn20264(m, at, b, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto b
p:
	R = s
	goto q
j:
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+128))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = aM - 1
	l = d
	goto c
}
func Fn20493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, T, U, V, W, X, t, Y, Z, aa, ab, ac, u, v, j, c int32
	var ad, w, x, y, ae, af, ag, ah, e, z, o, ai, aj, ak, al, f int32
	var A, am, an, ao, ap, B, aq, C, d, ar, D, p, k, E, F, as int32
	var G, at, au, av, q, r, H, l, I, s, J, aw, ax, K, g, ay int32
	var h, az, aA, b, aB, aC, aD, aE, L, aF, N, aG, O, P, i, aH int32
	var Q, R, aI, aJ, aK, aL, S, aM int32
	var aN int64
	_, _, _ = af, aj, az
	n = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if T&1 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C == 0 {
		goto e
	}
	g = C
f:
	ay = Fn27955(m, g)
	a = m.M
	h = ay & 1073741823
	if h == 0 {
		goto a
	}
	if l2 == 0 {
		goto g
	}
	az = Fn20477(m, l0, 98, l2, h, 0, g, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	return
a:
	return
d:
	if l2 == 0 {
		goto h
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(l1)+36)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ai <= o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = o + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = al + o*20
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 97
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	B = ao + ap*20
	*(*int32)(unsafe.Add(a, uint32(B-4))) = l1
	aq = 251
	*(*uint8)(unsafe.Add(a, uint32(B-19))) = uint8(aq)
	return
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if V == 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = ab
	c = 25702520
m:
	ad = 97
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ae <= j {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = ah + j*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = 99
	return
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = 20
	j = u
	c = ac + u*v - v
	goto m
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = W + X*20
	*(*int32)(unsafe.Add(a, uint32(t-4))) = l1
	Y = 251
	*(*uint8)(unsafe.Add(a, uint32(t-19))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa == 0 {
		goto o
	}
	goto l
n:
	af = Fn20060(m, l0, 99, y, x, w)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
b:
	return
i:
	aj = Fn20060(m, l0, 97, l2, z, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto j
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if aI != 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	S = 20
	Fn20051(m, l0, aK+aL*S-S, g, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
q:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aC != 0 {
		goto a
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < aE {
		goto r
	}
s:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(L)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if N == L {
		goto a
	}
	Fn19917(m, N, 8397341, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 7
	P = *(*int32)(unsafe.Add(a, uint32(O)+168))
	if P == 0 {
		goto a
	}
	i = P
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	aH = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aH + 1
	Q = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if Q != 0 {
		i = Q
		goto t
	}
	goto a
e:
	aN = int64(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	d = Fn19863(m, aN+1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if d == 0 {
		goto q
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < D {
		goto u
	}
	l = n
v:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
	if l <= I {
		goto c
	}
	s = l + 1
w:
	J = s + d - 2
	aw = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if 66 <= aw {
		goto c
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ax)
	K = s - 1
	if 2 <= K {
		s = K
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	g = d
	goto f
u:
	p = 5
	k = n
	E = n
	F = D
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = as + p
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	if at&32 == 0 {
		goto y
	}
	q = k
	r = F
z:
	H = E + 1
	if H < r {
		p = p + 12
		k = q
		E = H
		F = r
		goto x
	}
	l = q
	goto v
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(au)
	av = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	q = k + 1
	r = av
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto s
p:
	Fn20064(m, R, h, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	return
}
func Fn20589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aR, e, aS, aT, aU, N, i, f, j, O, P, c, Q, R, k int32
	var l, S, T, U, V, W, X, Y, n, w, Z, aa, x, ab, ac, ad int32
	var y, ae, o, af, z, p, A, ag, ah, B, ai, aj, ak, C, al, aV int32
	var aW, am, an, ao, ap, aq, ar, as, q, aX, aY, D, E, F, at, aZ int32
	var a0, au, av, G, aw, g, H, ax, a1, a2, I, r, ay, az, aA, d int32
	var aB, aC, s, t, aD, aE, aF, aG, aH, aI, aJ, u, J, aK, aL, K int32
	var aM, aN, aO, L, aP, h, aQ, v int32
	_ = a1
	b = 0
	aR = m.G0
	e = aR - 16
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+33)))
	if aT&64 == b {
		v = b
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aU != 0 {
		v = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if N != 0 {
		goto f
	}
	z = b
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag != 0 {
		goto h
	}
	C = b
i:
	al = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if al != 0 {
		goto j
	}
	an = p + 60
	ao = p - -64
k:
	ap = 25702500
	aq = *(*int32)(unsafe.Add(a, uint32(an)))
	if aq == 0 {
		G = ap
		goto b
	}
	ar = ao
	as = aq
l:
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != aX {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = aY
	E = A
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == at {
		goto n
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[115]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[115]))))
	if aZ != a0 {
		goto d
	}
o:
	au = 1
	D = D + au
	E = E + au
	goto m
a:
	m.G0 = e + 16
	return v
f:
	i = b
	f = N
p:
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if j <= 0 {
		o = i
		goto e
	}
	O = j & 3
	P = 0
	if 4 <= uint32(j) {
		goto q
	}
	Z = P
	aa = i
r:
	x = f + Z<<3 + 36
	ab = O
	ac = aa
s:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 31 < ad {
		goto t
	}
	y = int32(int64(int32(1)<<(uint(ad)%32)) | int64(ac))
u:
	ae = ab - 1
	if ae != 0 {
		x = x + 8
		ab = ae
		ac = y
		goto s
	}
	o = y
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 0 {
		i = o
		f = af
		goto p
	}
	z = o
	goto g
q:
	c = f + 60
	Q = P
	R = i
v:
	k = -1
	l = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c-8)))
	U = *(*int32)(unsafe.Add(a, uint32(c-16)))
	V = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if 31 < V {
		goto w
	}
	W = int32(int64(l<<(uint(V)%32)) | int64(R))
x:
	if 31 < U {
		goto y
	}
	X = int32(int64(l<<(uint(U)%32)) | int64(W))
z:
	if 31 < T {
		goto A
	}
	Y = int32(int64(l<<(uint(T)%32)) | int64(X))
B:
	if 31 < S {
		goto C
	}
	n = int32(int64(l<<(uint(S)%32)) | int64(Y))
D:
	w = Q + 4
	if j&2147483644 != w {
		c = c + 32
		Q = w
		R = n
		goto v
	}
	if O == 0 {
		o = n
		goto e
	}
	Z = w
	aa = n
	goto r
w:
	W = k
	goto x
y:
	X = k
	goto z
A:
	Y = k
	goto B
C:
	n = k
	goto D
t:
	y = -1
	goto u
h:
	ah = ag
	B = A + 1
	ai = b
E:
	aj = (ai + ah&223) * -1640531535
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ak != 0 {
		ah = ak
		B = B + 1
		ai = aj
		goto E
	}
	C = aj
	goto i
j:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+56))
	aW = base.I32_rem_u_s(C, aV)
	am = al + aW<<3
	an = am
	ao = am + 4
	goto k
b:
	aw = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aw == 0 {
		v = z
		goto a
	}
	g = z
	H = aw
F:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	a1 = Fn20620(m, l0, l1, H, e+12, ax)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		h = g
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if r == 0 {
		h = g
		goto c
	}
	ay = r & 3
	az = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aA = 0
	if 4 <= uint32(r) {
		goto H
	}
	aK = aA
	aL = g
I:
	K = az + aK<<1
	aM = ay
	aN = aL
J:
	aO = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if 31 < aO {
		goto K
	}
	L = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aN))
L:
	aP = aM - 1
	if aP != 0 {
		K = K + 2
		aM = aP
		aN = L
		goto J
	}
	h = L
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aQ != 0 {
		g = h
		H = aQ
		goto F
	}
	v = h
	goto a
M:
	G = ap
	goto b
d:
	av = as - 1
	if av != 0 {
		ar = q
		as = av
		goto l
	}
	goto M
n:
	if F != 0 {
		goto o
	}
	G = q
	goto b
G:
	return 0
H:
	d = az
	aB = aA
	aC = g
N:
	s = -1
	t = 1
	aD = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(d+4))))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if 31 < aG {
		goto O
	}
	aH = int32(int64(t<<(uint(aG)%32)) | int64(aC))
P:
	if 31 < aF {
		goto Q
	}
	aI = int32(int64(t<<(uint(aF)%32)) | int64(aH))
R:
	if 31 < aE {
		goto S
	}
	aJ = int32(int64(t<<(uint(aE)%32)) | int64(aI))
T:
	if 31 < aD {
		goto U
	}
	u = int32(int64(t<<(uint(aD)%32)) | int64(aJ))
V:
	J = aB + 4
	if r&65532 != J {
		d = d + 8
		aB = J
		aC = u
		goto N
	}
	if ay == 0 {
		h = u
		goto c
	}
	aK = J
	aL = u
	goto I
O:
	aH = s
	goto P
Q:
	aI = s
	goto R
S:
	aJ = s
	goto T
U:
	u = s
	goto V
K:
	L = -1
	goto L
}
func Fn20721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, t, D, E, F, G, H, I, J, b, K, e, c, L, j, l int32
	var n, N, u, O, P, Q, v, R, S, w, o, T, U, V, W, f int32
	var x, X, Y, Z, y, d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, z, at, p, g, au, av, aw int32
	var ax, h, A, q, ay, az, aA, aB, i, r, aC, B, aD, aE, aF, k int32
	var C int32
	_, _, _, _, _, _ = U, al, an, av, az, aD
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == s {
		goto e
	}
	b = t
f:
	if l1 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aC <= r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aF + r*20
	C = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(k))) = 9
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+80)))
	if F&8 != 0 {
		goto c
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	H = G | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(H)
c:
	I = Fn20048(m, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = I
		goto f
	}
a:
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn20567(m, K, e, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e <= 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	j = l1 + 8
	l = c + 20
	n = s
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	u = Fn20086(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	v = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	w = n + 1
	if e != w {
		j = j + 16
		l = l + 4
		n = w
		goto i
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T <= o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = W + o*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 92
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if X != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = ar + as*20
	*(*int32)(unsafe.Add(a, uint32(z-4))) = c
	at = 247
	*(*uint8)(unsafe.Add(a, uint32(z-19))) = uint8(at)
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = p + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au <= p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = ax + p*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = 14
p:
	A = e - 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay <= q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = aB + q*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(i))) = 82
	return
j:
	v = u
	goto k
l:
	U = Fn20060(m, b, 92, l3, l2, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+528))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(aa) <= uint32(c) {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(ab) <= uint32(c) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if !(uint32(c) < uint32(ad)) {
		ae = *(*int32)(unsafe.Add(a, uint32(d)+336))
		*(*int32)(unsafe.Add(a, uint32(c))) = ae
		*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
		goto b
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if af != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, _consts[110]))
	if ah != 0 {
		goto u
	}
v:
	ap = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ap].(func(*base.Module, int32))(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
t:
	Fn19856(m, d, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	ai = *(*int32)(unsafe.Add(a, _consts[112]))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 25702016
	am = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = am - aj
	an = 25702052
	ao = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ao - 1
	goto v
o:
	av = Fn20060(m, b, 14, g, l4, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
q:
	az = Fn20060(m, b, 82, l2, l3, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
h:
	B = 0
	aD = Fn20060(m, b, 9, B, l4, B)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return
}
func Fn20783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, d, ac, e, ad, ae, f, o, af, ag, C, ah, ai, aj, g, ak int32
	var D, al, am, an, h, E, F, ao, ap, aq, ar, c, i, s, G, t int32
	var H, as, I, u, J, v, w, K, at, au, av, L, N, O, x, P int32
	var Q, R, j, y, S, T, U, b, aw, ax, z, ay, V, az, aA, p int32
	var q, A, k, W, X, aB, aC, aD, aE, l, n, Y, Z, aF, aG, aH int32
	var aI, B, aJ, r, aK, aL, aM int32
	var aa int64
	_, _ = am, au
	ab = m.G0
	d = ab - 16
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if o&2 == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if af != 1 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ag
c:
	ak = *(*int32)(unsafe.Add(a, uint32(ae)+152))
	if ak < g {
		goto k
	}
	if l1 == 3 {
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	p = aA
	q = e
d:
	A = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == A {
		l = A
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	X = 514
	if W&X != X {
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aB != 1 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = aC
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if n == 0 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	Z = 514
	if Y&Z != Z {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aF != 1 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = aG
m:
	if B == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	aJ = Fn20077(m, l, B, q, p)
	a = m.M
	aa = base.I64_extend_i32_u(base.B2i32(aJ == 0))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aK&144 != 0 {
		goto n
	}
	aM = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(r))) = aa
a:
	m.G0 = d + 16
	return
f:
	if o&16 != 0 {
		goto o
	}
	if o&1 != 0 {
		g = 0
		goto c
	}
	ai = Fn19987(m, f, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	g = ai
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o&1024 == 0 {
		g = C
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ah + C
	goto c
b:
	return
k:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = Fn19921(m, al, 8418046, -1, D, -1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	F = 514
	if E&F != F {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if ao != 1 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = ap
p:
	if c == 0 {
		goto a
	}
	if c == -1 {
		goto j
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		goto j
	}
	s = c
	G = i
	t = 0
q:
	if uint32(G&255) < 192 {
		goto r
	}
	I = s
s:
	u = I + 1
	J = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if J < -64 {
		I = u
		goto s
	}
	v = u
	w = J
t:
	if w&255 != 0 {
		goto u
	}
v:
	if t == 0 {
		goto w
	}
j:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = Fn19921(m, at, 8601732, -1, K, -1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
i:
	if E&1 != 0 {
		goto a
	}
	aq = Fn19870(m, h, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	c = aq
	goto p
w:
	if 192 <= uint32(i) {
		goto x
	}
	b = i
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != b {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	if z&255 == b {
		goto B
	}
C:
	V = d + 12
	if b != int32(uint32(z)>>8)&255 {
		p = b
		q = V
		goto d
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(az)
	p = b
	q = V
	goto d
r:
	H = s + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	v = H
	w = as
	goto t
u:
	if v != -1 {
		s = v
		G = w
		t = t + 1
		goto q
	}
	goto v
x:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if N <= -65 {
		goto D
	}
	j = L
E:
	y = 65533
	if j&-2048 == 55296 {
		goto F
	}
	S = j
G:
	if uint32(j) < 128 {
		goto H
	}
	T = S
I:
	if j&-2 == 65534 {
		goto J
	}
	U = T
K:
	b = U
	goto y
D:
	O = N
	x = c + 2
	P = L
L:
	Q = O&63 | P<<6
	R = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if R < -64 {
		O = R
		x = x + 1
		P = Q
		goto L
	}
	j = Q
	goto E
F:
	S = y
	goto G
H:
	T = y
	goto I
J:
	U = y
	goto K
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if b != ax {
		p = b
		q = e
		goto d
	}
	goto A
B:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ay)
	goto C
g:
	if W&1 != 0 {
		l = A
		goto e
	}
	aD = Fn19870(m, k, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	l = aD
	goto e
h:
	if Y&1 != 0 {
		goto a
	}
	aH = Fn19870(m, n, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	B = aH
	goto m
n:
	Fn19920(m, r, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, F, G, H, p, I, J, K, f, L, N, O, P, Q, h int32
	var R, S, T, i, U, V, q, W, r, X, Y, s, Z, aa, j, t int32
	var ab, ac, u, ad, k, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, b, c, g, e, l, az int32
	var aA, aB, v, aC, aD, aE, aF, w, x, aG, aH, n, o, y int32
	var z, A, B, C, d int64
	_, _, _, _, _ = S, ai, ak, as, au
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		goto h
	}
	if l1 == 0 {
		goto f
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aa {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto l
	}
m:
	ao = *(*int32)(unsafe.Add(a, _consts[110]))
	if ao != 0 {
		goto n
	}
o:
	aw = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[aw].(func(*base.Module, int32))(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	Fn21058(m, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g <= 0 {
		n = g
		goto g
	}
	e = c + 8
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if az == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aE != 0 {
		n = g
		goto g
	}
	Fn21058(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w - x
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aG+w<<2-8))) = l2
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aH - x
g:
	o = n
	y = l2
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(c+o<<2+12))) = y
	return c
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	c = b
	goto b
h:
	if l1 == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&7 != 0 {
		goto s
	}
	X = Fn19861(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	goto i
r:
	E = Fn19861(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	if G != 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	q = m.T0[V].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q != 0 {
		b = q
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	goto f
a:
	return 0
v:
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	p = m.T0[H].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(J) <= 47 {
		goto w
	}
x:
	z = *(*int64)(unsafe.Add(a, _consts[120]))
	if z <= 0 {
		goto e
	}
	A = base.I64_extend_i32_s(p)
	B = int64(*(*uint32)(unsafe.Add(a, _consts[113])))
	if z-A <= B {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
e:
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	f = m.T0[K].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[113]))
	h = O + Q
	*(*int32)(unsafe.Add(a, _consts[113])) = h
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(R) < uint32(h) {
		goto z
	}
A:
	S = 25702052
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	i = T + 1
	*(*int32)(unsafe.Add(a, _consts[114])) = i
	U = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(i) <= uint32(U) {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	b = f
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[119])) = 48
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	C = *(*int64)(unsafe.Add(a, _consts[124]))
	if C == 0 {
		goto e
	}
	if B < C-A {
		goto e
	}
	goto d
z:
	*(*int32)(unsafe.Add(a, _consts[122])) = h
	goto A
s:
	c = l1
	goto b
t:
	s = Fn19865(m, l1, base.I64_extend_i32_u(r<<2+48))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto b
	}
	goto u
j:
	j = l1 + 12
	t = 0
B:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn21058(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = t + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u < ad {
		j = j + 4
		t = u
		goto B
	}
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	if ae != 0 {
		goto C
	}
D:
	am = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[am].(func(*base.Module, int32))(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
C:
	af = *(*int32)(unsafe.Add(a, _consts[112]))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 25702016
	aj = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = aj - ag
	ak = 25702052
	al = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = al - 1
	goto D
n:
	ap = *(*int32)(unsafe.Add(a, _consts[112]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25702016
	at = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = at - aq
	au = 25702052
	av = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = av - 1
	goto o
p:
	Fn21058(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB - v
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC - v
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	o = aD
	y = l
	goto q
}
func Fn21130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, Q, b, R, S, f, T, U, c, V, n, w, x, i, y, d int32
	var z, e, o, A, p, B, C, j, D, q, W, X, g, Y, Z, k int32
	var aa, E, F, r, G, H, s, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, t, I, am, an, ao, ap, aq, ar, as, at, au, av, J, K int32
	var aw, L, ax, ay, N, u, az, aA, v, aB, aC, aD, O, h, aE, P int32
	var aF int32
	_, _, _, _ = af, ah, aq, as
	l = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 <= R {
		goto f
	}
	v = b
g:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+28))
	aC = Fn19861(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto c
	}
	O = aB * 12
	h = Fn19865(m, v, base.I64_extend_i32_u(O+56))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	P = h + O
	*(*int32)(unsafe.Add(a, uint32(P+40))) = 0
	*(*int64)(unsafe.Add(a, uint32(P+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aF + 1
	return
b:
	return
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = S*12 + 32
	T = Fn19861(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
i:
	n = 0
	if f == n {
		u = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	u = n
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
j:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aA
	goto g
k:
	w = 0
	x = base.B2i32(f == w)
	if x == w {
		goto l
	}
m:
	if x == 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < i {
		goto p
	}
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay - N
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	u = c
	goto d
a:
	return
h:
	c = Fn19863(m, base.I64_extend_i32_u(f))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	goto i
l:
	base.MemoryFill(m, c, int32(0), f)
	goto m
n:
	base.MemoryCopy(m, c, b, f)
	goto o
p:
	y = i & 7
	if 8 <= uint32(i) {
		goto r
	}
	A = l
s:
	p = A*12 + c + 40
	B = y
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	C = B - 1
	if C != 0 {
		p = p + 12
		B = C
		goto t
	}
u:
	j = 0
	D = l
v:
	q = j + c
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(q+36)))
	g = X * 56
	Y = Fn19861(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto w
	}
x:
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(q+40))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E < F {
		goto y
	}
z:
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	if am != 0 {
		goto A
	}
B:
	au = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[au].(func(*base.Module, int32))(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
r:
	d = c
	z = l
C:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d+124))) = e
	*(*int32)(unsafe.Add(a, uint32(d+112))) = e
	*(*int32)(unsafe.Add(a, uint32(d+100))) = e
	*(*int32)(unsafe.Add(a, uint32(d+88))) = e
	*(*int32)(unsafe.Add(a, uint32(d+76))) = e
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = e
	*(*int32)(unsafe.Add(a, uint32(d+52))) = e
	*(*int32)(unsafe.Add(a, uint32(d+40))) = e
	o = z + 8
	if i&2147483640 != o {
		d = d + 96
		z = o
		goto C
	}
	if y == 0 {
		goto u
	}
	A = o
	goto s
D:
	J = 0
	K = base.B2i32(g == J)
	if K == J {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(q+40))) = k
	if K == 0 {
		goto G
	}
H:
	L = D + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L < ax {
		j = j + 12
		D = L
		goto v
	}
	goto q
w:
	k = Fn19863(m, base.I64_extend_i32_u(g))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if k != 0 {
		goto D
	}
	goto x
y:
	r = c + 40
	G = 0
	H = F
I:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto J
	}
	t = H
K:
	I = G + 1
	if I < t {
		r = r + 12
		G = I
		H = t
		goto I
	}
	goto z
J:
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	if ab != 0 {
		goto L
	}
M:
	aj = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[aj].(func(*base.Module, int32))(m, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = al
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, _consts[112]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 25702016
	ag = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = ag - ad
	ah = 25702052
	ai = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ai - 1
	goto M
A:
	an = *(*int32)(unsafe.Add(a, _consts[112]))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 25702016
	ar = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = ar - ao
	as = 25702052
	at = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = at - 1
	goto B
E:
	base.MemoryFill(m, k, int32(0), g)
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, uint32(j+(b+40))))
	base.MemoryCopy(m, k, aw, g)
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
}
func Fn21175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, av, h, aw, K, L, N, q, O, ax, i, ay, az, aA, r, P int64
	var Q, aB, R, s, aC, g, aD, aE, S, T, U, t, V, aF, j, aG int64
	var aH, aI, u, W, X, aJ, Y, v, aK int64
	var Z, aL, e, aa, w, x, ab, c, ac, aM, aN, aO, k, y, aP, aQ int32
	var ad, ae, z, l, A, af, B, ag, ah, ai, aj, f, aR, ak, C, al int32
	var D, n, E, aS, o, aT, am, b, an, ao, aU, aV, ap, aq, F, p int32
	var G, ar, as, H, at, au, d, I int32
	J = 0
	Z = 0
	aL = m.G0
	e = aL - 16
	m.G0 = e
	aa = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1&aa == Z {
		goto h
	}
	if w != 0 {
		ab = w
		goto i
	}
	x = aa
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	ab = x
i:
	if l3 < 32768 {
		goto k
	}
	c = 32768
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	switch aN {
	case 0:
		goto m
	default:
		k = Z
		h = J
	case 2:
		goto n
	}
b:
	y = Fn21178(m, ac, 0, l2, c, e+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y|aQ == 0 {
		goto o
	}
	if y != 0 {
		I = y
		goto d
	}
p:
	g = 0
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = int64(*(*int32)(unsafe.Add(a, uint32(aj)+28)))
	if aD <= g {
		goto r
	}
	f = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	ak = base.I32_wrap_i64(g)
	C = *(*int32)(unsafe.Add(a, uint32(aR+ak<<2)))
	if C <= f {
		d = f
		goto a
	}
	al = 0
	D = al
	n = al
s:
	if c <= n {
		d = f
		goto a
	}
	E = n + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if uint32(aS) < 192 {
		goto t
	}
	if c <= E {
		d = f
		goto a
	}
	o = E
u:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l2+o))))
	if -65 < aT {
		goto v
	}
	am = o + 1
	if c != am {
		o = am
		goto u
	}
	if D+1 != C {
		d = f
		goto a
	}
	b = c
e:
	an = D + 1
	if an != C {
		D = an
		n = b
		goto s
	}
	if b == 0 {
		d = f
		goto a
	}
	ao = Fn21178(m, ac, ak+1, l2, b, e+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		d = ao
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = aE*9 + h
	T = 3
	U = S + base.I64_extend_i32_s(k) + S<<(uint(T)%64)
	t = g + U + U<<(uint(T)%64) + 49
	if b <= 0 {
		v = t
		goto f
	}
	ap = b & 3
	aq = 0
	if 4 <= uint32(b) {
		goto w
	}
	ar = aq
	W = t
x:
	as = ap
	H = l2 + ar
	X = W
y:
	aJ = int64(*(*int8)(unsafe.Add(a, uint32(H))))
	Y = aJ + X*9
	at = 1
	au = as - at
	if au != 0 {
		as = au
		H = H + at
		X = Y
		goto y
	}
	v = Y
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK ^ v
	d = ao
a:
	if d == 0 {
		g = g + 1
		goto q
	}
	I = d
d:
	m.G0 = e + 16
	return I
h:
	x = w + 1
	goto j
k:
	c = l3
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = aO
	h = J
	goto b
m:
	av = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	k = ab - 1
	h = av
	goto b
c:
	return 0
o:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	K = aw*9 + h
	L = 3
	N = K + base.I64_extend_i32_s(k) + K<<(uint(L)%64)
	q = N + N<<(uint(L)%64) + 48
	if l3 <= 0 {
		s = q
		goto g
	}
	ad = c & 3
	ae = 0
	if 4 <= l3 {
		goto z
	}
	af = ae
	P = q
A:
	B = af + l2
	ag = ad
	Q = P
B:
	aB = int64(*(*int8)(unsafe.Add(a, uint32(B))))
	R = aB + Q*9
	ah = 1
	ai = ag - ah
	if ai != 0 {
		B = B + ah
		ag = ai
		Q = R
		goto B
	}
	s = R
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC ^ s
	goto p
z:
	z = ae
	O = q
C:
	l = z + l2
	ax = int64(*(*int8)(unsafe.Add(a, uint32(l))))
	i = 9
	ay = int64(*(*int8)(unsafe.Add(a, uint32(l+1))))
	az = int64(*(*int8)(unsafe.Add(a, uint32(l+2))))
	aA = int64(*(*int8)(unsafe.Add(a, uint32(l+3))))
	r = (((ax+O*i)*i+ay)*i+az)*i + aA
	A = z + 4
	if c&65532 != A {
		z = A
		O = r
		goto C
	}
	if ad == 0 {
		s = r
		goto g
	}
	af = A
	P = r
	goto A
r:
	I = 0
	goto d
t:
	b = E
	goto e
v:
	b = o
	goto e
w:
	F = aq
	V = t
D:
	p = l2 + F
	aF = int64(*(*int8)(unsafe.Add(a, uint32(p))))
	j = 9
	aG = int64(*(*int8)(unsafe.Add(a, uint32(p+1))))
	aH = int64(*(*int8)(unsafe.Add(a, uint32(p+2))))
	aI = int64(*(*int8)(unsafe.Add(a, uint32(p+3))))
	u = (((aF+V*j)*j+aG)*j+aH)*j + aI
	G = F + 4
	if b&2147483644 != G {
		F = G
		V = u
		goto D
	}
	if ap == 0 {
		v = u
		goto f
	}
	ar = G
	W = u
	goto x
}
func Fn21843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, c, b, o, W, u, X, Y, v, w, x, y, z, i, Z, p int32
	var A, B, f, j, q, aa, C, D, E, F, ab, ac, k, ad, G, r int32
	var n, ae, af, ag, ah, g, ai, H, I, aj, ak, al, J, K, am, an int32
	var ao, ap, aq, ar, as, L, at, au, av, aw, ax, l, ay, N, az, aA int32
	var aB, O, P, aC, aD, aE, aF, aG, h, d, aH, Q, aI, aJ, aK, aL int32
	var aM, aN, e int32
	var R, aO, s, t, S, aP, T, U, aQ, aR int64
	V = m.G0
	c = V - 80
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	W = o & 247
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(W)
	if o&2 != 0 {
		goto j
	}
	if o&1 != 0 {
		goto k
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if 0 <= R {
		goto l
	}
	i = l3
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z == 0 {
		goto g
	}
	if i == 0 {
		goto g
	}
	p = c + 72
	A = 0
	B = 16387
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(A)
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if j == 0 {
		goto n
	}
	q = j << 1
o:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(q+(f+84)))))
	if B == aa {
		goto c
	}
	C = q - 2
	if C != 0 {
		q = C
		goto o
	}
	if 14 < uint32(j) {
		goto c
	}
	D = j
p:
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(f+D<<(uint(E)%32))+86)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	F = j + E
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(F)
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, 1, i, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = c + 72
	r = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if r == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	if n == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae != 764702 {
		goto d
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n)+84)))
	if uint32(af) < uint32(r) {
		goto d
	}
	ag = r - 1
	*(*uint16)(unsafe.Add(a, uint32(n)+84)) = uint16(ag)
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	g = ah | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(g)
	switch k - 268435456 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if k != 0 {
		goto s
	}
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if t < 0 {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if t <= S {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = S
	Fn21447(m, l0, 8947820, c+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = 26
e:
	if l0 == 0 {
		e = h
		goto b
	}
	d = h
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aH&8 == 0 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Q != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, _consts[125]))
	if aK <= 0 {
		e = d
		goto b
	}
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aM
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aL
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn21456(m, l0, 8950258, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 80
	return e
j:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = X
	goto b
k:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(Y)
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	e = v
	goto b
l:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	s = R - aO
	if 0 <= s {
		goto v
	}
	y = 0
w:
	z = y
x:
	i = z
	goto m
v:
	if 4294967295 < uint64(s) {
		goto y
	}
	w = base.I32_wrap_i64(s)
	if uint32(w) < uint32(l3) {
		goto z
	}
	x = l3
A:
	y = x
	goto w
y:
	z = l3
	goto x
z:
	x = w
	goto A
s:
	if uint32(i) < uint32(k) {
		goto B
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	T = aP + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if 0 <= U {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	aG = aF & 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aG)
	h = 0
	goto e
r:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+24)))
	if aq&16 != 0 {
		goto E
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if as&8 == 0 {
		l = g
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if L != 0 {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, _consts[125]))
	if av <= 0 {
		l = g
		goto f
	}
G:
	Fn21456(m, l0, 9105461, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	l = ax
f:
	ay = l | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ay)
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	az = Fn21901(m, l0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto i
q:
	Fn21447(m, l0, 8724363, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	K = 42
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	an = am | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(an)
	h = K
	goto e
n:
	D = A
	goto p
a:
	return 0
h:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(H)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	ak = aj | H
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ak)
	h = I
	goto e
E:
	Fn21447(m, l0, 8900635, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 26
	goto i
F:
	at = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if at <= 0 {
		l = g
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < au {
		goto G
	}
	l = g
	goto f
B:
	Fn21447(m, l0, 8780572, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	P = 26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	aD = aC | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aD)
	h = P
	goto e
C:
	aE = g&254 | base.B2i32(U <= T)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aE)
	goto D
t:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aI <= 0 {
		e = d
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < aJ {
		goto u
	}
	e = d
	goto b
}
func Fn21966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, k, b, c, U, V, W, h, X, Y, i, q, Z, aa, w, x int32
	var ab, ac, ad, y, ae, af, ag, ah, z, A, B, C, d, ai, D, aj int32
	var ak, al, am, r, an, ao, E, ap, aq, F, n, ar, as, at, au, G int32
	var av, H, aw, ax, I, J, s, ay, az, K, aA, L, aB, aC, aD, t int32
	var aE, N, aF, aG, O, aH, aI, aJ, aK, aL, aM, e, aN, P, aO, aP int32
	var u, aQ, aR, Q, aS, aT, R, S, v, o, f, aU, T, aV, aW, aX int32
	var aY, aZ, a0, g int32
	var l, a1, j, a2, a3 int64
	_ = at
	p = 0
	k = m.G0
	b = k + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&2 != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn21941(m, W, 8673060)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	i = h + 128
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = base.B2i32(uint32(aa) <= uint32(Z))
l:
	if w == 0 {
		e = l3
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if x&1 != 0 {
		goto m
	}
	l = *(*int64)(unsafe.Add(a, uint32(h)+72))
	if l != 0 {
		goto n
	}
	d = l3
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = Fn21827(m, l0, ai, l2, d, k+-4, k+-9)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if D != 0 {
		g = D
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	am = ak | al&254
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(am)
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = base.B2i32(uint32(ao) <= uint32(an))
q:
	if E == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av != 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = 1
	R = d
	S = int32(uint32(ax)>>(uint(I)%32)) & I
u:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(S)
	v = R
g:
	o = v
	f = 0
e:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aU&8 == 0 {
		g = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if T != 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, _consts[125]))
	if aX <= 0 {
		g = f
		goto b
	}
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn21456(m, l0, 8950168, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = f
b:
	m.G0 = b - -64
	return g
i:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(V)
	g = p
	goto b
a:
	return 0
j:
	Fn21447(m, l0, 8608669, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = 2
	goto b
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aN)
	P = Fn21279(m, i, l2, e, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if P != 0 {
		o = e
		f = P
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aP&1 == 0 {
		v = e
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Q = base.B2i32(uint32(aR) <= uint32(aQ))
y:
	if Q == 0 {
		v = e
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aT = aS | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aT)
	R = e
	S = 1
	goto u
k:
	w = 1
	goto l
m:
	ab = x | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(ac)
	g = p
	goto b
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		j = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, _consts[126]))
	if ag <= 0 {
		j = l
		goto d
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn21461(m, l0, 8759327, k+-32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(h)+72))
	j = a1
d:
	if 0 <= j {
		goto B
	}
	B = 0
C:
	C = B
D:
	d = C
	goto o
z:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ae <= 0 {
		j = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[126]))
	if 0 < af {
		goto A
	}
	j = l
	goto d
B:
	if 4294967295 < uint64(j) {
		goto E
	}
	z = base.I32_wrap_i64(j)
	if uint32(z) < uint32(l3) {
		goto F
	}
	A = l3
G:
	B = A
	goto C
E:
	C = l3
	goto D
F:
	A = z
	goto G
f:
	J = h - -64
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+72))
	if a2 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = base.B2i32(uint32(az) <= uint32(ay))
I:
	if K == 0 {
		goto h
	}
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if aA != 0 {
		goto J
	}
K:
	aC = Fn21959(m, l0, J, 2, a3, i)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = aC
L:
	if t != 0 {
		o = d
		f = t
		goto e
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = Fn21960(m, J, l0, l2, aE, i, k+-8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if N != 0 {
		o = d
		f = N
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aG&8 == 0 {
		e = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if O != 0 {
		goto M
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[125]))
	if aJ <= 0 {
		e = d
		goto c
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Fn21456(m, l0, 8427451, k+-48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = d
	goto c
p:
	E = 1
	goto q
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aq = ap & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aq)
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F != 0 {
		goto O
	}
P:
	goto f
O:
	n = F
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if G != 0 {
		n = G
		goto Q
	}
	goto P
s:
	aw = H | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aw)
	goto t
H:
	K = 1
	goto I
J:
	L = Fn21958(m, l0, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L != 0 {
		t = L
		goto L
	}
	goto K
M:
	aH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aH <= 0 {
		e = d
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < aI {
		goto N
	}
	e = d
	goto c
x:
	Q = 1
	goto y
v:
	aV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aV <= 0 {
		g = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < aW {
		goto w
	}
	g = f
	goto b
}
func Fn22204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, H, i, o, p, j, q, I, J, c, r, K, L, s, N, O int32
	var P, t, u, d, b, k, Q, R, e, S, f, T, v, w, U, x int32
	var V, W, X, y, z, l, Y, A, Z, aa, ab, ac, ad, g, B, h int32
	var C, ae, D, af, ag, ah, ai, aj, ak, E, al, F, G, am, an, ao int32
	var ap int32
	_ = K
	n = 0
	H = m.G0
	i = H - 1024
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l1
	if l1 != 0 {
		goto d
	}
	o = n
e:
	p = l0 + 232
	j = o
f:
	q = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if I == q {
		goto g
	}
	y = q
h:
	if l1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = i
	z = 1024
	l = j
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = z
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	A = 0
	if (base.B2i32(Y == A)|y)&1 == A {
		goto k
	}
l:
	ac = Fn13291(m, p, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = ac
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	if l1 != 0 {
		goto n
	}
	h = l - B + 1024
o:
	if g != 0 {
		goto p
	}
	if h != 0 {
		j = h
		goto f
	}
b:
	m.G0 = i + 1024
	return
d:
	o = l2
	goto e
q:
	Fn22165(m, l0, 8997429)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn22171(m, l0, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn22171(m, l0, 8397341)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	c = J
t:
	if c != 0 {
		goto u
	}
	r = 0
	K = Fn22194(m, l0, r, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = Fn22192(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = s
	O = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if O == 1229209940 {
		c = s
		goto t
	}
	Fn22165(m, l0, 8997429)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(t) < uint32(u) {
		goto v
	}
	d = u
w:
	if uint32(d) < uint32(c) {
		goto x
	}
	b = c
y:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if k != 0 {
		goto z
	}
A:
	e = Fn22183(m, l0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	if b != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = e
	f = e
D:
	Fn22187(m, l0, f, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	w = 768
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if U&32 != 0 {
		goto E
	}
	x = base.B2i32(v&2048 == 0)
F:
	if x == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	W = Fn13275(m, V, f, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = W
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = X - b
	y = base.B2i32(d == 0)
	goto h
a:
	return
v:
	d = t
	goto w
x:
	b = d
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(b) <= uint32(Q) {
		f = k
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22180(m, l0, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto A
B:
	base.MemoryFill(m, e, int32(0), b)
	goto C
E:
	x = base.B2i32(v&w != w)
	goto F
i:
	z = j
	l = 0
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if !(aa < 0) {
		ab = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(ab)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9236320
	g = -3
	goto m
n:
	h = B + l
	goto o
p:
	if g == 1 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ak == 0 {
		goto H
	}
I:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if l1 != 0 {
		goto r
	}
	Fn22175(m, l0, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
G:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = C
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	D = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = ae | D
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = af | D
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if ag == C {
		goto J
	}
K:
	Fn22175(m, l0, 8997828)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
L:
	if h == 0 {
		goto b
	}
	if l1 != 0 {
		goto q
	}
	Fn22175(m, l0, 8997451)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if ah == 0 {
		goto L
	}
	goto K
H:
	E = g + 7
	if uint32(E) <= 9 {
		goto M
	}
	F = 8865744
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = F
	goto I
M:
	al = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[127])))
	F = al
	goto N
}
func Fn22248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, ae, l, c, n, o, af, ag, p, q, ah, r, ai, s, aj int32
	var t, ak, u, al, v, am, w, x, y, z, g, A, an, ao, B, C int32
	var d, D, E, ap, aq, F, ar, G, as, H, at, I, au, J, av, K int32
	var aw, L, N, O, P, h, Q, ax, ay, R, S, e, az, T, aA, U int32
	var aB, V, aC, W, X, i, aD, aE, Y, f, aF, Z, aG, aa, aH, ab int32
	var aI, ac, ad, j, aJ, aK int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch ae - 8 {
	case 0:
		goto b
	default:
	case 8:
		goto c
	}
a:
	return
c:
	switch k - 2 {
	case 0:
		goto d
	default:
		goto a
	case 4:
		goto e
	}
b:
	switch k - 2 {
	case 0:
	default:
		goto a
	case 4:
		goto f
	}
	if b == 0 {
		goto a
	}
	C = b & 3
	if 4 <= uint32(b) {
		goto g
	}
	O = l1
h:
	P = C
	h = O
i:
	Q = h + 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ax)
	R = P - 1
	if R != 0 {
		P = R
		h = h + 3
		goto i
	}
	goto a
f:
	if b == 0 {
		goto a
	}
	l = b & 3
	if 4 <= uint32(b) {
		goto j
	}
	y = l1
k:
	z = l
	g = y
l:
	A = g + 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
	B = z - 1
	if B != 0 {
		z = B
		g = g + 4
		goto l
	}
	goto a
j:
	c = l1
	n = b & -4
m:
	o = c + 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	p = 4
	q = c + p
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = c + 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ah)
	s = c + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = c + 10
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	u = c + 12
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = c + 14
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(al)
	w = c + 16
	x = n - p
	if x != 0 {
		c = w
		n = x
		goto m
	}
	if l == 0 {
		goto a
	}
	y = w
	goto k
g:
	d = l1
	D = b & -4
n:
	E = d + 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	F = d + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = d + 5
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ar)
	H = d + 6
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = d + 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(at)
	J = d + 9
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = d + 11
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(av)
	L = d + 12
	N = D - 4
	if N != 0 {
		d = L
		D = N
		goto n
	}
	if C == 0 {
		goto a
	}
	O = L
	goto h
d:
	if b == 0 {
		goto a
	}
	if b != 1 {
		goto o
	}
	j = l1
p:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aK)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aJ)
	goto a
e:
	if b == 0 {
		goto a
	}
	if b != 1 {
		goto q
	}
	i = l1
r:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aD)
	return
q:
	S = b & -2
	e = l1
s:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	T = e + 4
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(az)
	U = e + 8
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	V = e + 12
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aC)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aB)
	W = e + 16
	X = S - 2
	if X != 0 {
		S = X
		e = W
		goto s
	}
	if b&1 == 0 {
		goto a
	}
	i = W
	goto r
o:
	Y = b & -2
	f = l1
t:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	Z = f + 4
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aG)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aF)
	aa = f + 6
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ab = f + 10
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aH)
	ac = f + 12
	ad = Y - 2
	if ad != 0 {
		Y = ad
		f = ac
		goto t
	}
	if b&1 == 0 {
		goto a
	}
	j = ac
	goto p
}
func Fn22439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, az, aA, aB, I, o, J, p, h, q, i, K, aC, r, c, s int32
	var L, N, O, P, Q, b, R, t, S, u, T, e, f, U, V, g int32
	var v, w, W, X, Y, x, j, aD, Z, y, aE, aa, ab, aF, aG, aH int32
	var ac, aI, ad, d, z, k, A, ae, B, af, C, ag, ah, ai, aj, aJ int32
	var aK, aL, D, aM, E, ak, al, aN, F, l, n, am, an, ao, G, aO int32
	var ap, aP, aq, ar, aQ, aR, aS, as, at, au, aT, av, aw, aU, ax, ay int32
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if aB != 0 {
		I = H
	} else {
		I = 3
	}
	o = az << (uint(I) % 32)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if J < -1 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = o - p
		if h <= 0 {
		} else {
			q = h & 7
			i = H
			for {
				K = 2
				aC = *(*int32)(unsafe.Add(a, uint32(l2-4+i<<(uint(K)%32))))
				r = aC + p<<1
				c = int32(*(*uint16)(unsafe.Add(a, uint32(r-K))))
				if q != 0 {
					s = r
					L = q
					for {
						*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(c)
						N = s + 2
						O = L - 1
						if O != 0 {
							s = N
							L = O
							continue
						}
						break
						break
					}
					P = N
					Q = h - q
				} else {
					P = r
					Q = h
				}
				if base.B2i32(4294967288 < uint32(p-o)) == 0 {
					b = P
					R = Q + 8
					for {
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
						t = 8
						*(*uint16)(unsafe.Add(a, uint32(b+t))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
						S = R - t
						if t < S {
							b = b + 16
							R = S
							continue
						}
						break
						break
					}
				} else {
				}
				if i != J+1 {
					i = i + 1
					continue
				}
				break
				break
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u <= 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		e = T << 6
		f = 65536 - T<<9
		U = *(*int32)(unsafe.Add(a, uint32(l2)))
		V = o - 2
		if V != 0 {
			g = U
			v = 0
			for {
				w = 2
				W = v << (uint(w) % 32)
				X = *(*int32)(unsafe.Add(a, uint32(l3+W)))
				Y = int32(*(*int16)(unsafe.Add(a, uint32(g))))
				x = v + 1
				j = *(*int32)(unsafe.Add(a, uint32(l2+x<<(uint(w)%32))))
				aD = int32(*(*int16)(unsafe.Add(a, uint32(j))))
				Z = 4
				y = *(*int32)(unsafe.Add(a, uint32(l2+W-Z)))
				aE = int32(*(*int16)(unsafe.Add(a, uint32(y))))
				aa = aD + aE
				ab = aa + Y
				aF = int32(*(*int16)(unsafe.Add(a, uint32(g)+2)))
				aG = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
				aH = int32(*(*int16)(unsafe.Add(a, uint32(y)+2)))
				ac = aF + (aG + aH)
				aI = int32(uint32(f*Y+(ab+aa+ac)*e+32768) >> 16)
				*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aI)
				ad = X + w
				z = 0
				A = ac
				B = V
				C = ab
				d = z
				k = A
				ae = B
				af = C
				for {
					ag = d + g
					ah = 2
					ai = int32(*(*int16)(unsafe.Add(a, uint32(ag+ah))))
					aj = 4
					aJ = int32(*(*int16)(unsafe.Add(a, uint32(ag+aj))))
					aK = int32(*(*int16)(unsafe.Add(a, uint32(d+j+aj))))
					aL = int32(*(*int16)(unsafe.Add(a, uint32(y+Z+d))))
					D = aJ + (aK + aL)
					aM = int32(uint32(f*ai+(af+k-ai+D)*e+32768) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(ad+d))) = uint16(aM)
					E = d + ah
					ak = ae - 1
					if ak != 0 {
						z = E
						A = D
						B = ak
						C = k
						d = z
						k = A
						ae = B
						af = C
						continue
					}
					break
					break
				}
				al = int32(*(*int16)(unsafe.Add(a, uint32(E+g+2))))
				aN = int32(uint32(f*al+(D<<1+k-al)*e+32768) >> 16)
				*(*uint16)(unsafe.Add(a, uint32(ad+E))) = uint16(aN)
				if x != u {
					g = j
					v = x
					continue
				}
				break
				break
			}
		} else {
			F = l3
			l = l2 + 4
			n = U
			am = u
			for {
				an = *(*int32)(unsafe.Add(a, uint32(F)))
				ao = int32(*(*int16)(unsafe.Add(a, uint32(n))))
				G = *(*int32)(unsafe.Add(a, uint32(l)))
				aO = int32(*(*int16)(unsafe.Add(a, uint32(G))))
				ap = *(*int32)(unsafe.Add(a, uint32(l-8)))
				aP = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
				aq = aO + aP
				ar = aq + ao
				aQ = int32(*(*int16)(unsafe.Add(a, uint32(n)+2)))
				aR = int32(*(*int16)(unsafe.Add(a, uint32(G)+2)))
				aS = int32(*(*int16)(unsafe.Add(a, uint32(ap)+2)))
				as = aQ + (aR + aS)
				at = 32768
				au = 16
				aT = int32(uint32(f*ao+(ar+aq+as)*e+at) >> (uint(au) % 32))
				*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(aT)
				av = int32(*(*int16)(unsafe.Add(a, uint32(n)+2)))
				aw = 1
				aU = int32(uint32(f*av+(as<<(uint(aw)%32)+ar-av)*e+at) >> (uint(au) % 32))
				*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(aU)
				ax = 4
				ay = am - aw
				if ay != 0 {
					F = F + ax
					l = l + ax
					n = G
					am = ay
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, az, aA, aB, I, o, J, p, h, q, i, K, aC, r, c, s int32
	var L, N, O, P, Q, b, R, t, S, u, T, e, f, U, V, g int32
	var v, w, W, X, Y, x, j, aD, Z, y, aE, aa, ab, aF, aG, aH int32
	var ac, aI, ad, d, z, k, A, ae, B, af, C, ag, ah, ai, aj, aJ int32
	var aK, aL, D, aM, E, ak, al, aN, F, l, n, am, an, ao, G, aO int32
	var ap, aP, aq, ar, aQ, aR, aS, as, at, au, aT, av, aw, aU, ax, ay int32
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if aB != 0 {
		I = H
	} else {
		I = 3
	}
	o = az << (uint(I) % 32)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if J < -1 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = o - p
		if h <= 0 {
		} else {
			q = h & 7
			i = H
			for {
				K = 2
				aC = *(*int32)(unsafe.Add(a, uint32(l2-4+i<<(uint(K)%32))))
				r = aC + p<<1
				c = int32(*(*uint16)(unsafe.Add(a, uint32(r-K))))
				if q != 0 {
					s = r
					L = q
					for {
						*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(c)
						N = s + 2
						O = L - 1
						if O != 0 {
							s = N
							L = O
							continue
						}
						break
						break
					}
					P = N
					Q = h - q
				} else {
					P = r
					Q = h
				}
				if base.B2i32(4294967288 < uint32(p-o)) == 0 {
					b = P
					R = Q + 8
					for {
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
						t = 8
						*(*uint16)(unsafe.Add(a, uint32(b+t))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
						S = R - t
						if t < S {
							b = b + 16
							R = S
							continue
						}
						break
						break
					}
				} else {
				}
				if i != J+1 {
					i = i + 1
					continue
				}
				break
				break
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u <= 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		e = T << 6
		f = 65536 - T<<9
		U = *(*int32)(unsafe.Add(a, uint32(l2)))
		V = o - 2
		if V != 0 {
			g = U
			v = 0
			for {
				w = 2
				W = v << (uint(w) % 32)
				X = *(*int32)(unsafe.Add(a, uint32(l3+W)))
				Y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
				x = v + 1
				j = *(*int32)(unsafe.Add(a, uint32(l2+x<<(uint(w)%32))))
				aD = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
				Z = 4
				y = *(*int32)(unsafe.Add(a, uint32(l2+W-Z)))
				aE = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
				aa = aD + aE
				ab = aa + Y
				aF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
				aG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
				aH = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
				ac = aF + (aG + aH)
				aI = int32(uint32(f*Y+(ab+aa+ac)*e+32768) >> 16)
				*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aI)
				ad = X + w
				z = 0
				A = ac
				B = V
				C = ab
				d = z
				k = A
				ae = B
				af = C
				for {
					ag = d + g
					ah = 2
					ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ah))))
					aj = 4
					aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ag+aj))))
					aK = int32(*(*uint16)(unsafe.Add(a, uint32(d+j+aj))))
					aL = int32(*(*uint16)(unsafe.Add(a, uint32(y+Z+d))))
					D = aJ + (aK + aL)
					aM = int32(uint32(f*ai+(af+k-ai+D)*e+32768) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(ad+d))) = uint16(aM)
					E = d + ah
					ak = ae - 1
					if ak != 0 {
						z = E
						A = D
						B = ak
						C = k
						d = z
						k = A
						ae = B
						af = C
						continue
					}
					break
					break
				}
				al = int32(*(*uint16)(unsafe.Add(a, uint32(E+g+2))))
				aN = int32(uint32(f*al+(D<<1+k-al)*e+32768) >> 16)
				*(*uint16)(unsafe.Add(a, uint32(ad+E))) = uint16(aN)
				if x != u {
					g = j
					v = x
					continue
				}
				break
				break
			}
		} else {
			F = l3
			l = l2 + 4
			n = U
			am = u
			for {
				an = *(*int32)(unsafe.Add(a, uint32(F)))
				ao = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				G = *(*int32)(unsafe.Add(a, uint32(l)))
				aO = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
				ap = *(*int32)(unsafe.Add(a, uint32(l-8)))
				aP = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
				aq = aO + aP
				ar = aq + ao
				aQ = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
				aR = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
				aS = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
				as = aQ + (aR + aS)
				at = 32768
				au = 16
				aT = int32(uint32(f*ao+(ar+aq+as)*e+at) >> (uint(au) % 32))
				*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(aT)
				av = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
				aw = 1
				aU = int32(uint32(f*av+(as<<(uint(aw)%32)+ar-av)*e+at) >> (uint(au) % 32))
				*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(aU)
				ax = 4
				ay = am - aw
				if ay != 0 {
					F = F + ax
					l = l + ax
					n = G
					am = ay
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, f, g, h, i, j, au, av, aw, ax, ay, az, u, v, w, k int32
	var x, y, z, A, B, l, C, aA, D, U, aB, aC, V, aD, E, e int32
	var aE, W, aF, aG, aH, aI, aJ, F, G, H, I, n, X, o, p, q int32
	var J, r, Y, K, aK, c, Z, aL, aM, aa, aN, s, ab, L, d, aO int32
	var t, ac, aP, aQ, N, ad, aR, aS, O, P, aT, ae, aU, aV, aW, aX int32
	var af, aY, aZ, a0, a1, ag, ah, ai, aj, ak, al, am, an, ao, ap, Q int32
	var a2, aq, ar, a3, a4, as, a5, R, S, a6, at, a7, a8, a9, ba, bb int32
	var T int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		g = *(*int32)(unsafe.Add(a, uint32(f)+32))
		h = *(*int32)(unsafe.Add(a, uint32(f)+28))
		i = *(*int32)(unsafe.Add(a, uint32(f)+24))
		j = *(*int32)(unsafe.Add(a, uint32(f)+20))
		au = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		av = *(*int32)(unsafe.Add(a, uint32(au&3<<2)+uint32(_consts[128])))
		aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)))
		az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		u = l2
		v = l3
		w = l4
		k = av
		x = az
		for {
			y = u << 2
			z = *(*int32)(unsafe.Add(a, uint32(aw+y)))
			A = *(*int32)(unsafe.Add(a, uint32(y+ax)))
			B = *(*int32)(unsafe.Add(a, uint32(y+ay)))
			l = *(*int32)(unsafe.Add(a, uint32(v)))
			if l&3 != 0 {
				C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
				aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				D = 2
				U = aA << (uint(D) % 32)
				aB = *(*int32)(unsafe.Add(a, uint32(h+U)))
				aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
				V = aC << (uint(D) % 32)
				aD = *(*int32)(unsafe.Add(a, uint32(g+V)))
				E = k & 255
				e = 1
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(C+(b+(aB+aD)>>16)+int32(uint32(E)>>(uint(e)%32))))))
				W = 3
				aF = *(*int32)(unsafe.Add(a, uint32(j+U)))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+aF+C+E))))
				aH = *(*int32)(unsafe.Add(a, uint32(V+i)))
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+C+E))))
				aJ = aE<<(uint(W)%32)&2016 | aG<<8&63488 | int32(uint32(aI)>>(uint(W)%32))
				*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aJ)
				F = z + e
				G = A + e
				H = B + e
				I = l + D
				n = x - e
			} else {
				F = z
				G = A
				H = B
				I = l
				n = x
			}
			X = int32(uint32(n) >> 1)
			if X != 0 {
				o = F
				p = G
				q = H
				J = I
				r = k
				Y = X
				for {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
					aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
					c = 2
					Z = aK << (uint(c) % 32)
					aL = *(*int32)(unsafe.Add(a, uint32(h+Z)))
					aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
					aa = aM << (uint(c) % 32)
					aN = *(*int32)(unsafe.Add(a, uint32(g+aa)))
					s = 16
					ab = 255
					L = r & ab
					d = 1
					aO = int32(*(*uint8)(unsafe.Add(a, uint32(K+(b+(aL+aN)>>(uint(s)%32))+int32(uint32(L)>>(uint(d)%32))))))
					t = 3
					ac = 2016
					aP = *(*int32)(unsafe.Add(a, uint32(Z+j)))
					aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aP+K+L))))
					N = 8
					ad = 63488
					aR = *(*int32)(unsafe.Add(a, uint32(i+aa)))
					aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+aR+K+L))))
					O = int32(uint32(r)>>(uint(N)%32)) & ab
					P = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
					aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
					ae = aT << (uint(c) % 32)
					aU = *(*int32)(unsafe.Add(a, uint32(j+ae)))
					aV = int32(*(*uint8)(unsafe.Add(a, uint32(O+(P+(b+aU))))))
					aW = *(*int32)(unsafe.Add(a, uint32(ae+h)))
					aX = int32(*(*uint8)(unsafe.Add(a, uint32(p+d))))
					af = aX << (uint(c) % 32)
					aY = *(*int32)(unsafe.Add(a, uint32(g+af)))
					aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aW+aY)>>(uint(s)%32)+P+int32(uint32(O)>>(uint(d)%32))))))
					a0 = *(*int32)(unsafe.Add(a, uint32(af+i)))
					a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a0+P+O))))
					*(*int32)(unsafe.Add(a, uint32(J))) = aO<<(uint(t)%32)&ac | aQ<<(uint(N)%32)&ad | int32(uint32(aS)>>(uint(t)%32)) | (aV<<(uint(N)%32)&ad|aZ<<(uint(t)%32)&ac|int32(uint32(a1)>>(uint(t)%32)))<<(uint(s)%32)
					ag = o + c
					ah = p + c
					ai = q + c
					aj = J + 4
					ak = base.I32_rotl(r, s)
					al = Y - d
					if al != 0 {
						o = ag
						p = ah
						q = ai
						J = aj
						r = ak
						Y = al
						continue
					}
					break
					break
				}
				am = ag
				an = ah
				ao = ai
				ap = aj
				Q = ak
			} else {
				am = F
				an = G
				ao = H
				ap = I
				Q = k
			}
			if n&1 != 0 {
				a2 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
				aq = 2
				ar = a2 << (uint(aq) % 32)
				a3 = *(*int32)(unsafe.Add(a, uint32(h+ar)))
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
				as = a4 << (uint(aq) % 32)
				a5 = *(*int32)(unsafe.Add(a, uint32(g+as)))
				R = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
				S = Q & 255
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(a3+a5)>>16+R+int32(uint32(S)>>1)))))
				at = 3
				a7 = *(*int32)(unsafe.Add(a, uint32(ar+j)))
				a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a7+R+S))))
				a9 = *(*int32)(unsafe.Add(a, uint32(as+i)))
				ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+a9+R+S))))
				bb = a6<<(uint(at)%32)&2016 | a8<<8&63488 | int32(uint32(ba)>>(uint(at)%32))
				*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(bb)
			} else {
			}
			T = 1
			if uint32(T) < uint32(w) {
				u = u + T
				v = v + 4
				w = w - T
				k = Q
				x = n
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn23603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, G, b, H, q, r, s, I, t, J, K, L, N, d, u, O int32
	var P, Q, v, j, R, S, T, w, U, e, f, V, W, x, y, X int32
	var z, A, k, g, c, h, Y, Z, aa, ab, l, n, o, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, B, C, p, am, D, E, an, ao int32
	var F, ap, aq, ar, as, at, au, av int64
	i = 0
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < H {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < q {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 32
	return
h:
	s = r
j:
	Fn23609(m, b+16, l1, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 7 {
		goto k
	}
	d = t
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+85)) = uint8(u)
	if s == u {
		goto m
	}
	if d != 2 {
		goto b
	}
	v = 1
	j = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch R - 128 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		e = v
		f = j
	}
c:
	Fn23609(m, b, l1, l2)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		goto a
	}
	x = e
	y = f
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = X
	A = x
	k = y
r:
	if z != 6 {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if ag != 0 {
		goto t
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao != 0 {
		goto a
	}
	goto i
k:
	Fn23610(m, l1, b+16, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	Fn23609(m, b, l1, l2)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = N
	goto l
d:
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E < an {
		s = E
		goto j
	}
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	goto e
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = av
	D = 1
	goto g
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(au) - 512
	aj = Fn23600(m, l0, b+16, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < al {
		goto a
	}
	B = 0
	if aj|base.B2i32(k == B) == B {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C < 2 {
		goto e
	}
	if k != 0 {
		goto y
	}
	p = 1
z:
	if C == 2 {
		D = p
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ah {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if at == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
m:
	if d != 3 {
		goto A
	}
	O = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(O)
	Fn23609(m, b, l1, l2)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto a
	}
	x = -1
	y = 0
	goto q
A:
	z = d
	A = 1
	k = 0
	goto r
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if U != 0 {
		goto b
	}
	e = v
	f = 1
	goto c
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if T != 0 {
		goto B
	}
	w = 1
C:
	e = w
	f = j
	goto c
n:
	S = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(S)
	e = -1
	f = j
	goto c
B:
	w = -1
	goto C
s:
	g = 0
	c = A
	h = 30
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch Y - 1 {
	case 0:
		goto E
	default:
		goto b
	case 3:
		goto F
	case 4:
		goto w
	case 6:
		goto G
	}
H:
	goto a
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad <= ac {
		goto b
	}
	Fn23609(m, b, l1, l2)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af <= 0 {
		g = l
		c = n
		h = o
		goto D
	}
	goto H
G:
	Fn23610(m, l1, b+16, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	l = g
	n = c
	o = h
	goto f
E:
	if 1 < g {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = 2
	n = c
	o = aa + -64
	goto f
F:
	if 0 < g {
		goto b
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	l = 1
	n = c * Z
	o = h
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
y:
	p = 2
	goto z
}
func Fn23631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, as, c, at, au, av, aw, ax, A, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, B, aI, aJ, aK, aL, aM, aN, p, C, aO, aP, D, E int32
	var F, h, i, q, r, G, H, aQ, aR, I, aS, aT, J, K, aU, aV int32
	var j, aW, aX, L, N, aY, aZ, a0, a1, a2, O, s, a3, d, a4, a5 int32
	var a6, a7, k, l, t, P, a8, a9, Q, ba, bb, R, S, T, b, U int32
	var V, W, bc, bd, be, bf, X, bg, bh, Y, bi, bj, bk, bl, bm, bn int32
	var Z, bo, bp, bq, br, bs, e, aa, ab, ac, u, ad, ae, af, ag, ah int32
	var v, ai, aj, w, x, bt, f, bu, bv, bw, bx, n, o, y, ak, by int32
	var bz, al, bA, bB, am, an, ao, ap, aq, ar, bC, bD, bE, bF, g int32
	var bG, bH int64
	_, _, _, _, _ = aB, aL, a1, bl, br
	z = 0
	as = m.G0
	c = as + -64
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto h
	}
	aN = m.G0
	p = aN + -64
	m.G0 = p
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = aO + aP
	if D < C {
		goto i
	}
	E = D
j:
	F = E - 1
	if 0 <= F {
		goto k
	}
	b = z
l:
	m.G0 = p - -64
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U < V {
		goto m
	}
	W = V
n:
	if 0 <= W {
		goto o
	}
p:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bd&1 == 0 {
		goto q
	}
	X = l3 + b
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bg == 1 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = Fn26640(m, c, bn+4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn23214(m, l2, X, Z, 34, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26647(m, Z)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = bp + b
c:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab < ac {
		goto s
	}
	u = ac
t:
	if u < 0 {
		goto u
	}
	ao = aa
v:
	ap = ao + e
	if ap != 0 {
		g = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+1924))
	if ar != -1 {
		goto w
	}
	bE = Fn23214(m, l2, l3, aq+260, 32, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = bE
b:
	m.G0 = c - -64
	return g
a:
	return 0
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = Fn26640(m, c, ax+900)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn23214(m, l2, l3, A, 32, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26647(m, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = az
	goto b
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = Fn26640(m, c, aH+964)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn23214(m, l2, l3, B, 32, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn26647(m, B)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = aJ
	goto b
i:
	E = C
	goto j
k:
	h = l0 + 4
	i = 0
	q = z
x:
	r = 0
	G = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	if 65533 < uint32((G-1)&65535) {
		j = r
		goto d
	}
	H = i - G
	if H < 0 {
		j = r
		goto d
	}
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	aR = base.I32_rem_s(H, aQ)
	if aR != 0 {
		j = r
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = aS + aT
	if J < I {
		goto y
	}
	K = J
z:
	aU = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	j = base.B2i32(aV <= K-1-aU+1)
d:
	if j != 0 {
		goto A
	}
	O = q
B:
	s = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = i - a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a4 == 1 {
		goto C
	}
	if 15 < uint32(d) {
		k = s
		goto e
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	k = base.I32_wrap_i64(int64(uint64(bG)>>(uint(base.I64_extend_i32_u(d<<2))%64))) & 15
e:
	l = base.I32_extend8_s(k)
D:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(t)+1924))
	if P != -1 {
		goto E
	}
	if uint32(l-10) < 4294967287 {
		goto F
	}
	Q = t + l<<6 + 1092
G:
	ba = Fn23214(m, l2, l3, Q, 32, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	R = ba
H:
	S = O + R
	T = i + 1
	if F+1 != T {
		i = T
		q = S
		goto x
	}
	b = S
	goto l
y:
	K = I
	goto z
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aX != 0 {
		goto I
	}
	L = 68
J:
	N = Fn26640(m, p, aW+L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn23214(m, l2, l3, N, 38, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn26647(m, N)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	O = q + aZ
	goto B
I:
	L = 1092
	goto J
C:
	if d < 0 {
		k = s
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a5 <= d {
		k = s
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+d))))
	l = base.I32_extend8_s(a7)
	goto D
E:
	a8 = Fn23212(m, l2, l3, l+P, 32, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	R = a8
	goto H
F:
	Q = t + 260
	goto G
m:
	W = U
	goto n
o:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bc != 1 {
		e = b
		goto c
	}
	goto p
q:
	be = Fn23214(m, l2, l3+b, l0+24, 39, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = be + b
	goto c
r:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y = Fn26640(m, c, bh+644)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn23214(m, l2, X, Y, 34, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn26647(m, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = bj + b
	goto c
s:
	u = ab
	goto t
u:
	ad = 0
	ae = 1
	af = ad - u
	if af <= ae {
		goto K
	}
	ag = af
L:
	ah = 0
	v = aa
M:
	ai = v + (l3 + e)
	aj = 1
	w = ah - aj
	x = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = w - bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bu == aj {
		goto N
	}
	if 15 < uint32(f) {
		n = x
		goto f
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	n = base.I32_wrap_i64(int64(uint64(bH)>>(uint(base.I64_extend_i32_u(f<<2))%64))) & 15
f:
	o = base.I32_extend8_s(n)
O:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+1924))
	if ak != -1 {
		goto P
	}
	if uint32(o-10) < 4294967287 {
		goto Q
	}
	al = y + o<<6 + 1092
R:
	bA = Fn23214(m, l2, ai, al, 33, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	am = bA
S:
	an = v + am
	if w != ad-ag {
		ah = w
		v = an
		goto M
	}
	ao = an
	goto v
K:
	ag = ae
	goto L
N:
	if f < 0 {
		n = x
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bv <= f {
		n = x
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+f))))
	o = base.I32_extend8_s(bx)
	goto O
P:
	by = Fn23212(m, l2, ai, o+ak, 33, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	am = by
	goto S
Q:
	al = y + 260
	goto R
w:
	bC = Fn23212(m, l2, l3, ar, 32, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = bC
	goto b
}
func Fn24416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, aq, ar, E, as, at, au, av, aw, F, G, H, I, ax, ay, J int32
	var K, n, az, aA, L, N, o, aB, aC, aD, p, q, aE, aF, aG, aH int32
	var h, i, O, P, Q, r, j, c, d, g, aI, aJ, aK, aL, R, aM int32
	var S, aN, T, s, aO, t, U, V, aP, W, aQ, aR, X, aS, u, Y int32
	var aT, aU, v, Z, aa, aV, aW, w, ab, ac, aX, aY, x, ad, ae, aZ int32
	var a0, y, af, ag, a1, a2, z, ah, ai, a3, a4, a5, aj, k, ak, a6 int32
	var a7, a8, a9, A, ba, al, bb, f, b, am, an, B, ao, C, D, bc int32
	var bd, l, e, be int32
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < 0 {
		goto o
	}
	if l0 == l1 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 4
	as = *(*int32)(unsafe.Add(a, uint32(ar-E)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au-E)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if at != aw {
		goto q
	}
	F = 128
	G = l0 + F
	H = l1 + F
	I = 9355702
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	switch ax {
	case 0:
		n = I
		goto e
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G0
	m.G0 = be + 32
	return e
p:
	e = 1
	goto b
q:
	e = 0
	goto b
u:
	if base.B2i32(aB == 0) == 0 {
		goto v
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+184)))
	if aC != aD {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if q == 0 {
		goto x
	}
	if p == 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, q, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG != 0 {
		goto h
	}
	e = 0
	goto b
f:
	aB = Fn27948(m, n, o)
	a = m.M
	goto u
z:
	o = l0 + 147
	goto f
e:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch az {
	case 0:
		o = I
		goto f
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto t
	}
r:
	n = l1 + 147
	goto e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(H)+28))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if J != 0 {
		goto B
	}
	K = 9355702
C:
	n = K
	goto e
B:
	K = J
	goto C
A:
	aA = *(*int32)(unsafe.Add(a, uint32(G)+28))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if L != 0 {
		goto D
	}
	N = 9355702
E:
	o = N
	goto f
D:
	N = L
	goto E
v:
	e = 0
	goto b
w:
	e = 0
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	O = 0
	P = base.B2i32(h|i == O)
	if h == O {
		l = P
		goto g
	}
	if i == 0 {
		l = P
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 0 {
		C = h
		D = i
		goto i
	}
	r = h
	j = i
	c = Q
F:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto G
	}
	g = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aI != aJ {
		b = g
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aK != aL {
		b = 0
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if R&1 != 0 {
		goto H
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if S&1 != 0 {
		f = g
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = base.I32_extend16_s(R)
	if T < 0 {
		goto I
	}
	s = T >> 5
J:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = base.I32_extend16_s(S)
	if t < 0 {
		goto K
	}
	U = t >> 5
L:
	if s != U {
		f = g
		goto d
	}
	V = c + 4
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t&2 != 0 {
		goto M
	}
	W = aP
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if aR&2 != 0 {
		goto O
	}
	X = aQ
P:
	aS = Fn27942(m, X, W, s<<1)
	a = m.M
	if base.B2i32(aS == 0) == 0 {
		f = g
		goto d
	}
Q:
	u = *(*int32)(unsafe.Add(a, uint32(d)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if Y != 0 {
		goto R
	}
	if u == 0 {
		goto j
	}
	b = 0
a:
	if b == 0 {
		C = r
		D = j
		goto i
	}
	am = 4
	an = j + am
	B = r + am
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao != 0 {
		r = B
		j = an
		c = ao
		goto F
	}
	C = B
	D = an
i:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if bc != 0 {
		l = 0
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	l = base.B2i32(bd == 0)
g:
	e = l
	goto b
x:
	if p == 0 {
		goto h
	}
	e = 0
	goto b
y:
	e = 0
	goto b
c:
	return 0
G:
	e = 0
	goto b
d:
	b = f
	goto a
H:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if aM&1 != 0 {
		goto Q
	}
	b = 0
	goto a
I:
	s = aN
	goto J
K:
	U = aO
	goto L
M:
	W = d + 10
	goto N
O:
	X = c + 10
	goto P
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if Z != 0 {
		goto S
	}
	if v == 0 {
		goto k
	}
	b = 0
	goto a
T:
	aT = Fn24213(m, Y, u)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto j
	}
	b = 0
	goto a
R:
	if u != 0 {
		goto T
	}
	b = 0
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ab != 0 {
		goto U
	}
	if w == 0 {
		goto l
	}
	b = 0
	goto a
S:
	aa = 0
	if v == aa {
		b = aa
		goto a
	}
	aV = Fn24213(m, Z, v)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if aV != 0 {
		goto k
	}
	b = 0
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ad != 0 {
		goto V
	}
	if x == 0 {
		goto m
	}
	b = 0
	goto a
U:
	ac = 0
	if w == ac {
		b = ac
		goto a
	}
	aX = Fn24213(m, ab, w)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	if aX != 0 {
		goto l
	}
	b = 0
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)+96))
	af = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if af != 0 {
		goto W
	}
	if y == 0 {
		goto n
	}
	b = 0
	goto a
V:
	ae = 0
	if x == ae {
		b = ae
		goto a
	}
	aZ = Fn24213(m, ad, x)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ != 0 {
		goto m
	}
	b = 0
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ah != 0 {
		goto X
	}
	if z != 0 {
		f = g
		goto d
	}
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if a5 == 0 {
		b = 1
		goto a
	}
	aj = 0
	k = aj
	ak = aj
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+k)))
	A = Fn24213(m, a7, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if A == 0 {
		f = A
		goto d
	}
	al = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(al) < uint32(bb) {
		k = k + 4
		ak = al
		goto Z
	}
	f = A
	goto d
W:
	ag = 0
	if y == ag {
		b = ag
		goto a
	}
	a1 = Fn24213(m, af, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	if a1 != 0 {
		goto n
	}
	b = 0
	goto a
X:
	ai = 0
	if z == ai {
		b = ai
		goto a
	}
	a3 = Fn24213(m, ah, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if a3 != 0 {
		goto Y
	}
	f = g
	goto d
}
func Fn24650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, e, ah, h, i, ai, w, j, k, x, l, y, aj int32
	var ak, al, z, A, am, an, ao, ap, c, aq, B, f, ar, as, at, au int32
	var g, av, C, aw, D, ax, E, n, ay, o, F, az, G, aA, aB, H int32
	var aC, aD, aE, aF, p, q, I, J, aG, K, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, r, aP, aQ, aR, aS, L, N, aT, O, P, Q, aU, s, R int32
	var S, T, U, t, aV, V, W, X, Y, u, Z, aa, aW, d, aX, aY int32
	var ab, ac, aZ, ad, v, a0, a1, a2, a3, a4, a5 int32
	var a6 int64
	_, _, _, _ = af, aE, aJ, a4
	ae = m.G0
	b = ae - 80
	m.G0 = b
	af = Fn26653(m, l0+92, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+336)) = uint16(e)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if h < e {
		goto o
	}
	i = h >> 5
p:
	if 0 < i {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(am-4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = *(*int32)(unsafe.Add(a, _consts[129]))
	if ao != ap {
		goto b
	}
	c = l0 + 284
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aq {
	case 0:
		B = 9355702
		goto f
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	i = ah
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if h&2 != 0 {
		goto u
	}
	w = ai
v:
	j = e
	k = w
	x = i
w:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	y = base.B2i32(l == 39)
	if l == 24180 {
		goto x
	}
y:
	if j&255 != y {
		goto d
	}
	switch l&65535 - 109 {
	case 0:
		goto z
	default:
	case 6:
		goto A
	}
d:
	z = x - 1
	if z != 0 {
		j = j ^ y
		k = k + 2
		x = z
		goto w
	}
	goto r
u:
	w = l0 + 98
	goto v
x:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+338)) = uint8(aj)
	goto y
A:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(al)
	goto d
z:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+336)) = uint8(ak)
	goto d
b:
	m.G0 = b + 80
	return
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ar != 106 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if as != 97 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23937248
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	g = l0 + 156
	Fn26687(m, b+8, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+160)))
	if C&1 != 0 {
		goto B
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if D&1 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	E = base.I32_extend16_s(C)
	if E < 0 {
		goto C
	}
	n = E >> 5
D:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = base.I32_extend16_s(D)
	if o < 0 {
		goto E
	}
	F = o >> 5
F:
	if n != F {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o&2 != 0 {
		goto G
	}
	G = az
H:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if aB&2 != 0 {
		goto I
	}
	H = aA
J:
	aC = Fn27942(m, H, G, n<<1)
	a = m.M
	if base.B2i32(aC == 0) == 0 {
		goto c
	}
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+338)))
	aE = Fn26647(m, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aD != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if p != 0 {
		goto L
	}
M:
	Fn26629(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
f:
	f = B
	goto g
s:
	B = l0 + 289
	goto f
t:
	f = l0 + 289
	goto g
h:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if aL&1 == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+338)))
	if aM == 0 {
		goto b
	}
	Fn26494(m, 25704444)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if aO == 0 {
		goto N
	}
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn27779(m, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if aR == 0 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aS {
	case 0:
		L = 9355702
		goto i
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = Fn26647(m, b+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto h
B:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if aw&1 != 0 {
		goto K
	}
	goto c
C:
	n = ax
	goto D
E:
	F = ay
	goto F
G:
	G = b + 14
	goto H
I:
	H = l0 + 162
	goto J
L:
	q = 0
R:
	I = q + p
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto S
	}
T:
	K = q + 4
	if K != 152 {
		q = K
		goto R
	}
	Fn25407(m, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	goto M
S:
	Fn25951(m, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto T
N:
	r = Fn25405(m, 152)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if r != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = r
	goto O
U:
	base.MemoryFill(m, r, int32(0), int32(152))
	goto V
j:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aT {
	case 0:
		O = 9355702
		goto k
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = L
	goto j
P:
	L = l0 + 289
	goto i
Q:
	N = l0 + 289
	goto j
l:
	Q = 9355702
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aU {
	case 0:
		u = Q
		goto e
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = O
	goto l
W:
	O = l0 + 298
	goto k
X:
	P = l0 + 307
	goto l
m:
	aa = Fn25527(m, b+8, N, P, Z, 8621084)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = Fn24621(m, aa, b+72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aY <= 0 {
		goto aa
	}
ab:
	a4 = Fn25523(m, aa)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
e:
	Z = u
	goto m
Y:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if X != 0 {
		goto ac
	}
	Y = 9355702
ad:
	u = Y
	goto e
Z:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if R == 0 {
		u = Q
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if S != 0 {
		goto ae
	}
	T = 9355702
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if U != 0 {
		goto af
	}
	t = T
ag:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aV == 64 {
		goto ah
	}
	V = t
ai:
	W = V
aj:
	Z = W + R
	goto m
ae:
	W = S
	goto aj
af:
	t = U
	goto ag
ah:
	V = T
	goto ai
ac:
	Y = c + X + 19
	goto ad
aa:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if ab == 255 {
		goto ak
	}
	ac = ab
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ad = aZ + base.I32_extend8_s(ac)<<2
	v = *(*int32)(unsafe.Add(a, uint32(ad)))
	if d == v {
		goto am
	}
	if v != 0 {
		goto an
	}
n:
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	if d != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1 + 1
	}
am:
	Fn25952(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn23932(m, g, 23937248, -1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto ab
ak:
	ac = 38
	goto al
an:
	Fn25951(m, v)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn25645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var K, b, aA, z, aB, A, aC, aD, L, aE, N, O, aF, aG, s, g int32
	var P, aH, aI, Q, R, h, i, aJ, aK, t, aL, S, aM, T, U, B int32
	var V, W, aN, C, X, Y, aO, Z, aP, aa, aQ, ab, aR, e, u, j int32
	var aS, k, aT, aU, aV, ac, aW, aX, l, ad, aY, aZ, ae, n, c, v int32
	var o, a0, a1, af, ag, p, a2, a3, w, a4, ah, a5, ai, aj, D, ak int32
	var al, a6, E, am, an, a7, ao, a8, ap, a9, ba, f, x, q, bb, r int32
	var bc, bd, be, aq, bf, bg, y, F, G, H, d, I, ar, as, at, au int32
	var J, av, aw, ax, ay, az, bh, bi, bj, bk int32
	_, _, _ = aF, aY, bj
	K = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = m.G0
	z = aA - 16
	m.G0 = z
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aC&1 != 0 {
		goto k
	}
l:
	L = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if N < L {
		goto m
	}
	O = N >> 5
n:
	aF = Fn26644(m, l4, L, O, A, 0, (aB-A)>>1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if l3 == 0 {
		goto o
	}
	aY = Fn25686(m, b, l1, l2, l5, l6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	m.G0 = z + 16
	return
k:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aD)
	goto l
m:
	O = aE
	goto n
a:
	return
d:
	if l2 == 0 {
		goto p
	}
	ay = l2
q:
	az = 255
	bh = Fn25674(m, l5, l1, (d-l1)>>1, 0, I&az, H&az, l6)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto j
	}
	bj = Fn25676(m, l5, d, ay, l6)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto j
b:
	H = K
	d = l1
	I = 0
	goto d
e:
	H = F
	d = G
	I = l
	goto d
r:
	ae = l
	n = e
	c = j
s:
	v = n + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o&63488 != 55296 {
		goto t
	}
	if o&1024 != 0 {
		goto f
	}
	if v == l2 {
		goto f
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if af&64512 != 56320 {
		goto f
	}
	ag = n + 4
	p = o<<10 + af - 56613888
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a2 <= p {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if a4 != 0 {
		goto v
	}
	ah = 2040
w:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(w+p>>14<<1+ah))))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(w+int32(uint32(p)>>8)&62+a5<<1))))
	aj = ai & 65535
	D = int32(uint32(p) >> 4)
	ak = D & 31
	if 0 <= ai {
		goto x
	}
	E = 1
	am = 2
	an = w + aj&32767<<(uint(E)%32) + D&24<<(uint(E)%32) + int32(uint32(ak)>>(uint(am)%32))&6
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = D & 7 << (uint(E) % 32)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+ao)+2)))
	ap = a7<<(uint(ao+am)%32)&196608 | a8
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = ag
	x = ap + p&15
	q = a9
g:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bb+x<<1))))
	if 64512 <= uint32(r) {
		goto z
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if uint32(r) < uint32(bc) {
		goto c
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(bd) <= uint32(r) {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = be + r&65534
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bf&128 == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aq-2))))
	y = bg
A:
	if y&255 == 0 {
		goto c
	}
	if f != l2 {
		ae = y
		n = f
		c = q
		goto s
	}
	F = y
	G = f
	goto e
o:
	if l1 == l2 {
		goto b
	}
	s = l1 + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if g&63488 != 55296 {
		goto B
	}
	if g&1024 != 0 {
		goto h
	}
	if s == l2 {
		goto h
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if Q&64512 != 56320 {
		goto h
	}
	R = l1 + 4
	h = g<<10 + Q - 56613888
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aJ <= h {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	if aL != 0 {
		goto D
	}
	S = 2040
E:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(t+h>>14<<1+S))))
	T = int32(*(*int16)(unsafe.Add(a, uint32(t+int32(uint32(h)>>8)&62+aM<<1))))
	U = T & 65535
	B = int32(uint32(h) >> 4)
	V = B & 31
	if 0 <= T {
		goto F
	}
	C = 1
	X = 2
	Y = t + U&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(V)>>(uint(X)%32))&6
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	Z = B & 7 << (uint(C) % 32)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(Y+Z)+2)))
	aa = aO<<(uint(Z+X)%32)&196608 | aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = R
	u = aa + h&15
	j = aQ
i:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(aS+u<<1))))
	if uint32(k) <= 64511 {
		goto H
	}
	l = int32(uint32(k) >> 1)
I:
	ad = 0
	if l&255 == ad {
		H = K
		d = l1
		I = ad
		goto d
	}
	if e != l2 {
		goto r
	}
	F = l
	G = e
	goto e
B:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+int32(uint32(g)>>5)&2046))))
	e = s
	u = aI + g&63
	j = P
	goto i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e = s
	u = aR - 1
	j = ab
	goto i
C:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = R
	u = aK - 2
	j = i
	goto i
D:
	S = 128
	goto E
F:
	W = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(t+V<<(uint(W)%32)+U<<(uint(W)%32)))))
	aa = aN
	goto G
H:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if uint32(k) < uint32(aT) {
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(aU) <= uint32(k) {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = aV + k&65534
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aW&128 == 0 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ac-2))))
	l = aX
	goto I
c:
	F = ae
	G = n
	goto e
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(o)>>5)&2046))))
	f = v
	x = a1 + o&63
	q = c
	goto g
f:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = v
	x = ba - 1
	q = c
	goto g
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ag
	x = a3 - 2
	q = c
	goto g
v:
	ah = 128
	goto w
x:
	al = 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ak<<(uint(al)%32)+aj<<(uint(al)%32)))))
	ap = a6
	goto y
z:
	y = int32(uint32(r) >> 1)
	goto A
p:
	ar = 0
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if as == ar {
		aw = d
		goto J
	}
	at = d
	au = as
K:
	if au == 0 {
		goto L
	}
	J = at + 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if av != ar {
		at = J
		au = av
		goto K
	}
	aw = J
J:
	ax = aw
M:
	ay = ax
	goto q
L:
	ax = 0
	goto M
}
func Fn26163(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, D, b, E, F, G, H, I, J, K, c, L, N, g, O, P int32
	var Q, o, d, h, R, p, q, S, r, s, T, e, U, V, W, t int32
	var X, Y, Z, aa, u, f, ab, ac, i, ad, v, ae, af, ag, ah, j int32
	var ai, k, aj, w, x, y, z, ak, al, am, an, A, ao, ap, B, aq int32
	var ar, l, as, C, at int32
	var au, av, aw, ax, ay, az int64
	_ = an
	n = 0
	D = m.G0
	b = D - 528
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n < E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[132]))
	if F == 2 {
		goto c
	}
	G = Fn26496(m, 25707040)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	Fn26125(m, 21, 17882)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26186(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	o = n
i:
	d = o
d:
	h = Fn26360(m, d, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < p {
		l = p
		goto e
	}
	q = Fn25405(m, h<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = q
	if q == 0 {
		goto j
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	T = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = T
	ax = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	e = Fn26159(m, s, b+304, b+272, b+268)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if 0 < V {
		goto k
	}
	t = 0
	base.MemoryFill(m, b+8, t, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if Z == t {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if v == 0 {
		j = b + 8
		goto f
	}
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, b+8, b+272, b+268)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if af <= 0 {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if ag != 0 {
		goto o
	}
	Fn26128(m, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = 0
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ai <= 0 {
		k = j
		goto g
	}
o:
	k = 0
g:
	Fn26128(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = 0
	*(*uint16)(unsafe.Add(a, _consts[138])) = uint16(w)
	if w < h {
		goto p
	}
q:
	Fn26359(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ar
e:
	*(*int32)(unsafe.Add(a, _consts[139])) = l
	Fn26497(m, 25707040)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 528
	return base.B2i32(at <= 0)
c:
	C = *(*int32)(unsafe.Add(a, _consts[139]))
	if C <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	goto b
a:
	return 0
h:
	c = Fn25405(m, 28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	au = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	av = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	g = Fn25405(m, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	o = c
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	d = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	Fn25407(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	goto d
j:
	r = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	l = r
	goto e
k:
	Fn26157(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = b + 8
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17867
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17868
	aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	u = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(ac)
	i = int32(*(*int8)(unsafe.Add(a, uint32(f)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(i)
	if i != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	goto m
t:
	base.MemoryCopy(m, u, f+72, i)
	goto u
n:
	k = b + 8
	goto g
p:
	x = h
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = y
	z = Fn26364(m, d, y, b+268)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26162(m, z, b+268)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto w
	}
x:
	B = x - 1
	if B != 0 {
		x = B
		goto v
	}
	goto q
w:
	an = 25706960
	A = int32(*(*uint16)(unsafe.Add(a, _consts[138])))
	ao = A + 1
	*(*uint16)(unsafe.Add(a, _consts[138])) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(ap+A<<2))) = z
	goto x
}
func Fn26251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, x, H, ap, W, X, b, Y, Z, I, aq, ar, aa, ab, ac, ad int32
	var J, p, c, q, K, r, d, s, e, L, g, t, y, u, v, N int32
	var k, O, l, h, z, P, A, Q, ae, as, at, R, af, S, w, B int32
	var C, au, D, av, ag, ah, aw, T, U, i, f, n, E, j, ai, aj int32
	var ak, al, am, an, ao, F, G, V, ax int32
	o = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if Z <= o {
		goto d
	}
	if uint32(x) <= uint32(W) {
		goto d
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(I)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aa = o
	ab = ar
	ac = aq
	ad = I
k:
	p = ad
	q = W
	r = aa
	s = ap
	L = ab
	t = o
	u = ac
	N = X
	O = Z
	J = p
	c = q
	K = r
	d = s
	e = L
	g = t
	y = u
	v = N
	k = O
e:
	if J == 0 {
		goto l
	}
	i = c
	f = K
	n = d
	E = g
m:
	if uint32(H) <= uint32(f) {
		F = i
		G = f
		V = n
		goto b
	}
	if uint32(x) <= uint32(i) {
		F = i
		G = f
		V = n
		goto b
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= j {
		goto n
	}
	aj = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(j)
	ak = 1
	if uint32((j+62)&aj) <= 50 {
		goto o
	}
	am = 0
p:
	p = 0
	q = i
	r = f
	s = n
	L = am
	t = E
	u = j & aj
	N = f + ak
	O = ak
	J = p
	c = q
	K = r
	d = s
	e = L
	g = t
	y = u
	v = N
	k = O
	goto e
d:
	aa = X
	ab = o
	ac = o
	ad = 1
	goto k
b:
	if uint32(H) <= uint32(G) {
		goto c
	}
	if uint32(F) < uint32(x) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ax {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	return
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ao)
	F = c
	G = an
	V = d
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	an = P
	ao = z
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	an = C
	ao = w
	goto f
g:
	goto r
l:
	if e <= k {
		goto s
	}
	l = 0
	h = y
t:
	z = l + k
	P = l + v
	if uint32(H) <= uint32(P) {
		goto q
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(l+(b+k+37)))) = uint8(A)
	Q = base.I32_extend8_s(A)
	ae = 0
	if base.B2i32(base.B2i32(uint32(e) < 3) == ae)&base.B2i32(uint32(z) < 2) == ae {
		R = base.B2i32(Q < -64)
		goto h
	}
	if e == 3 {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>4))+uint32(_consts[144]))))
	R = at & (int32(1) << (uint(h&7) % 32))
h:
	if R == 0 {
		goto v
	}
w:
	af = h<<6 + A
	S = l + 1
	if k-e+S != 0 {
		l = S
		h = af
		goto t
	}
	w = e
	B = af
	C = S + v
i:
	if e != w {
		goto g
	}
	if base.B2i32(Y == 24292556)&base.B2i32(3 < w) != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[145])))
	D = B - au
	if uint32(D) <= 65535 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	av = int32(uint32(D)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(av)
	ag = D&1023 | -9216
	ah = c + 2
	if uint32(ah) < uint32(x) {
		goto y
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(aw)
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	T = d + 4
	U = ah
j:
	p = 1
	q = U
	r = C
	s = T
	t = e + g
	u = B
	J = p
	c = q
	K = r
	d = s
	g = t
	y = u
	goto e
s:
	w = k
	B = y
	C = v
	goto i
a:
	w = z
	B = h
	C = l + v
	goto i
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[146]))))
	R = as & (int32(1) << (uint(int32(uint32(Q&224)>>5)) % 32))
	goto h
v:
	if Y != 24292556 {
		goto a
	}
	if z-1 != 0 {
		goto a
	}
	if h != 237 {
		goto a
	}
	if -65 < Q {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	T = d + 4
	U = c + 2
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ag)
	T = d + 8
	U = c + 4
	goto j
n:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(j)
	i = i + 2
	f = f + ai
	n = n + 4
	E = E + ai
	goto m
o:
	if 4294967279 < uint32(j) {
		goto z
	}
	al = 2
A:
	am = base.B2i32(4294967263 < uint32(j)) + al
	goto p
z:
	al = 3
	goto A
}
func Fn27044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, bK, b, aT, aU, E, bL, aV, bM, aW, bN, F, G, aX, ag, bO int32
	var ah, aY, ai, aj, bP, aZ, bQ, a0, p, ak, H, I, J, a1, al, bR int32
	var am, a2, an, ao, bS, a3, bT, a4, q, c, r, ap, a5, aq, a6, K int32
	var a7, ar, a8, L, a9, ba, as, bb, N, bc, f, e, g, s, bU, O int32
	var P, at, au, bd, av, be, bf, aw, t, u, v, j, k, l, Q, R int32
	var bg, bh, ax, bi, bj, bk, S, T, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var ay, b3, b4, U, V, bl, az, b5, aA, bm, aB, aC, b6, bn, b7, bo int32
	var w, aD, bp, b8, b9, ca, cb, bq, cc, cd, ce, W, br, bs, n, x int32
	var bt, h, X, bu, y, cf, z, cg, o, Y, bv, aE, ch, aF, bw, aG int32
	var aH, ci, bx, cj, by, A, Z, ck, aI, aa, cl, ab, ac, bz, aJ, cm int32
	var aK, bA, aL, aM, cn, bB, co, bC, B, aN, cp, bD, cq, aO, C, ad int32
	var aP, cr, aQ, ae, cs, ct, cu, i, af, bE, bF, bG, cv, cw, bH, cx int32
	var aR, D, bI, bJ, cy, d int32
	_, _, _ = bW, bZ, b8
	aS = 0
	bK = m.G0
	b = bK - 2256
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT != 0 {
		goto x
	}
y:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1231)) = uint8(bM)
z:
	F = 9116465
	G = 0
	Fn27733(m)
	a = m.M
	aX = Fn27947(m, F, 61)
	a = m.M
	if F == aX {
		goto A
	}
	ag = aX - F
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[147]))))
	if bO != 0 {
		p = G
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[148]))
	if ah == 0 {
		p = G
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aY == 0 {
		p = G
		goto e
	}
	ai = aY
	aj = ah + 4
B:
	bP = Fn27958(m, F, ai, ag)
	a = m.M
	if bP == 0 {
		goto C
	}
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a0 != 0 {
		ai = a0
		aj = aj + 4
		goto B
	}
	p = G
e:
	ak = p
E:
	if ak == 0 {
		goto p
	}
	H = ak
F:
	I = 9112289
	J = 0
	Fn27733(m)
	a = m.M
	a1 = Fn27947(m, I, 61)
	a = m.M
	if I == a1 {
		goto G
	}
	al = a1 - I
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[149]))))
	if bR != 0 {
		q = J
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[148]))
	if am == 0 {
		q = J
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a2 == 0 {
		q = J
		goto f
	}
	an = a2
	ao = am + 4
H:
	bS = Fn27958(m, I, an, al)
	a = m.M
	if bS == 0 {
		goto I
	}
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4 != 0 {
		an = a4
		ao = ao + 4
		goto H
	}
	q = J
f:
	c = q
K:
	if c != 0 {
		goto L
	}
	bX = Fn27054(m, b+48)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8769044
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	bZ = Fn27314(m, b+1232, 1024, 8561871, b+32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = Fn12064(m, b+1232, b+1080)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 != 0 {
		goto q
	}
M:
	ay = Fn27058(m, b+1232, H, l0, l1, b+1231)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1231)))
	if b4 != 0 {
		W = ay
		goto l
	}
	if ay != 0 {
		W = ay
		goto l
	}
q:
	U = 9057347
	V = 0
	Fn27733(m)
	a = m.M
	bl = Fn27947(m, U, 61)
	a = m.M
	if U == bl {
		goto N
	}
	az = bl - U
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[150]))))
	if b5 != 0 {
		w = V
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[148]))
	if aA == 0 {
		w = V
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bm == 0 {
		w = V
		goto g
	}
	aB = bm
	aC = aA + 4
O:
	b6 = Fn27958(m, U, aB, az)
	a = m.M
	if b6 == 0 {
		goto P
	}
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bo != 0 {
		aB = bo
		aC = aC + 4
		goto O
	}
	w = V
g:
	aD = w
R:
	if aD != 0 {
		goto S
	}
	bp = 8703545
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	b8 = Fn27314(m, b+1232, 1024, 8769025, b+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = Fn12064(m, b+1232, b+1080)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn27166(m, l1, 8880545, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	W = 3
l:
	br = 0
	bs = base.B2i32(l1 != br)
	if l1 == br {
		n = bs
		goto r
	}
	if W != 0 {
		d = aS
		goto a
	}
	n = bs
r:
	x = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		d = x
		goto a
	}
	h = l0
	X = bt
	bu = 0
	y = aS
W:
	cf = Fn27948(m, X, 8449156)
	a = m.M
	z = h + 12
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if cg != 0 {
		i = y
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if o == 0 {
		goto s
	}
	Y = 0
	Fn27733(m)
	a = m.M
	bv = Fn27947(m, o, 61)
	a = m.M
	if o == bv {
		goto X
	}
	aE = bv - o
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(o+aE))))
	if ch != 0 {
		A = Y
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, _consts[148]))
	if aF == 0 {
		A = Y
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bw == 0 {
		A = Y
		goto h
	}
	aG = bw
	aH = aF + 4
Y:
	ci = Fn27958(m, o, aG, aE)
	a = m.M
	if ci == 0 {
		goto Z
	}
aa:
	by = *(*int32)(unsafe.Add(a, uint32(aH)))
	if by != 0 {
		aG = by
		aH = aH + 4
		goto Y
	}
	A = Y
h:
	Z = A
ab:
	if Z == 0 {
		goto s
	}
	ck = Fn27955(m, Z)
	a = m.M
	aI = ck + 1
	aa = Fn27977(m, aI)
	a = m.M
	if aa == 0 {
		goto t
	}
	if aI == 0 {
		goto t
	}
	base.MemoryCopy(m, aa, Z, aI)
t:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		i = y
		goto c
	}
	if n != 0 {
		goto i
	}
	d = 0
a:
	m.G0 = b + 2256
	return d
p:
	n = base.B2i32(l1 != 0)
	goto r
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(E-16)))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1231)) = uint8(bN)
	if aW != 0 {
		H = aW
		goto F
	}
	goto z
x:
	aU = aT
	E = l0 + 28
ad:
	bL = Fn27948(m, aU, 8872269)
	a = m.M
	if bL == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV != 0 {
		aU = aV
		E = E + 28
		goto ad
	}
	goto y
A:
	ak = 0
	goto E
ae:
	p = aZ + 1
	goto e
C:
	aZ = ai + ag
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if bQ == 61 {
		goto ae
	}
	goto D
G:
	c = 0
	goto K
af:
	q = a3 + 1
	goto f
I:
	a3 = an + al
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if bT == 61 {
		goto af
	}
	goto J
L:
	r = b + 1232
	ap = 1023
	if (r^c)&3 != 0 {
		goto ag
	}
	if c&3 == 0 {
		goto ah
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a5)
	if a5 == 0 {
		goto ai
	}
	aq = b + 1233
	a6 = 1022
	K = c + 1
	if K&3 == 0 {
		f = aq
		e = K
		g = a6
		s = 1
		goto j
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a7)
	if a7 == 0 {
		j = aq
		k = K
		l = a6
		goto d
	}
	ar = b + 1234
	a8 = 1021
	L = c + 2
	if L&3 == 0 {
		f = ar
		e = L
		g = a8
		s = 1
		goto j
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(a9)
	if a9 == 0 {
		j = ar
		k = L
		l = a8
		goto d
	}
	ba = 3
	as = b + 1235
	bb = 1020
	N = c + ba
	if N&ba == 0 {
		f = as
		e = N
		g = bb
		s = 1
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bc)
	if bc == 0 {
		j = as
		k = N
		l = bb
		goto d
	}
	f = b + 1236
	e = c + 4
	g = 1019
	s = 1
j:
	if s == 0 {
		S = f
		T = e
		goto m
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bU == 0 {
		t = f
		u = e
		v = g
		goto n
	}
	if uint32(g) < 4 {
		t = f
		u = e
		v = g
		goto n
	}
	O = f
	P = e
	at = g
aj:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	bd = -2139062144
	if (16843008-au|au)&bd != bd {
		j = O
		k = P
		l = at
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au
	av = 4
	be = O + av
	bf = P + av
	aw = at - av
	if 3 < uint32(aw) {
		O = be
		P = bf
		at = aw
		goto aj
	}
	t = be
	u = bf
	v = aw
n:
	if v == 0 {
		S = t
		T = u
		goto m
	}
	j = t
	k = u
	l = v
d:
	Q = j
	R = k
	bg = l
ak:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bh)
	if bh == 0 {
		S = Q
		T = R
		goto m
	}
	ax = 1
	bi = Q + ax
	bj = R + ax
	bk = bg - ax
	if bk != 0 {
		Q = bi
		R = bj
		bg = bk
		goto ak
	}
	S = bi
	T = bj
m:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bV)
	bW = Fn27955(m, T)
	a = m.M
	goto M
ag:
	t = r
	u = c
	v = ap
	goto n
ah:
	f = r
	e = c
	g = ap
	s = 1
	goto j
ai:
	j = r
	k = c
	l = ap
	goto d
b:
	return 0
N:
	aD = 0
	goto R
al:
	w = bn + 1
	goto g
P:
	bn = aB + az
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if b7 == 61 {
		goto al
	}
	goto Q
S:
	bp = aD
	goto T
U:
	bq = Fn27058(m, b+1232, H, l0, l1, b+1231)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if bq != 0 {
		W = bq
		goto l
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1231)))
	if cd != 0 {
		goto p
	}
	goto V
i:
	bJ = 0
	Fn27166(m, l1, 8397341, bJ)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	d = bJ
	goto a
am:
	if i == 0 {
		d = x
		goto a
	}
	if af == 0 {
		d = x
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bG == 0 {
		d = x
		goto a
	}
	cv = Fn27948(m, bG, 8698088)
	a = m.M
	if cv != 0 {
		d = x
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27978(m, cw)
	a = m.M
	bH = 8710077
	cx = Fn27955(m, bH)
	a = m.M
	aR = cx + 1
	D = Fn27977(m, aR)
	a = m.M
	if D == 0 {
		goto u
	}
	if aR == 0 {
		goto u
	}
	base.MemoryCopy(m, D, bH, aR)
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	bI = base.B2i32(D != 0)
	if D != 0 {
		d = bI
		goto a
	}
	if n == 0 {
		d = bI
		goto a
	}
	goto i
c:
	if cf != 0 {
		goto an
	}
	af = h
ao:
	bE = h + 28
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF != 0 {
		h = bE
		X = bF
		bu = af
		y = i
		goto W
	}
	goto am
s:
	cl = Fn27948(m, X, 8851362)
	a = m.M
	if cl != 0 {
		goto ap
	}
	ab = 9078427
	ac = 0
	Fn27733(m)
	a = m.M
	bz = Fn27947(m, ab, 61)
	a = m.M
	if ab == bz {
		goto aq
	}
	aJ = bz - ab
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[151]))))
	if cm != 0 {
		B = ac
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[148]))
	if aK == 0 {
		B = ac
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bA == 0 {
		B = ac
		goto k
	}
	aL = bA
	aM = aK + 4
ar:
	cn = Fn27958(m, ab, aL, aJ)
	a = m.M
	if cn == 0 {
		goto as
	}
at:
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bC != 0 {
		aL = bC
		aM = aM + 4
		goto ar
	}
	B = ac
k:
	aN = B
au:
	if aN == 0 {
		ad = h
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cp != 49 {
		ad = h
		goto o
	}
	bD = 8806273
	cq = Fn27955(m, bD)
	a = m.M
	aO = cq + 1
	C = Fn27977(m, aO)
	a = m.M
	if C == 0 {
		goto v
	}
	if aO == 0 {
		goto v
	}
	base.MemoryCopy(m, C, bD, aO)
v:
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	if n&base.B2i32(C == 0) != 0 {
		goto i
	}
	if C != 0 {
		i = y
		goto c
	}
	d = 0
	goto a
X:
	Z = 0
	goto ab
av:
	A = bx + 1
	goto h
Z:
	bx = aG + aE
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cj == 61 {
		goto av
	}
	goto aa
o:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP != 0 {
		goto aw
	}
	cs = Fn27948(m, X, 8602183)
	a = m.M
	if cs == 0 {
		goto ax
	}
ay:
	i = ad
	goto c
ap:
	ad = y
	goto o
aq:
	aN = 0
	goto au
az:
	B = bB + 1
	goto k
as:
	bB = aL + aJ
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if co == 61 {
		goto az
	}
	goto at
aw:
	cr = Fn27955(m, aP)
	a = m.M
	aQ = cr + 1
	ae = Fn27977(m, aQ)
	a = m.M
	if ae == 0 {
		goto w
	}
	if aQ == 0 {
		goto w
	}
	base.MemoryCopy(m, ae, aP, aQ)
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		i = ad
		goto c
	}
	if n != 0 {
		goto i
	}
	d = 0
	goto a
ax:
	ct = Fn27196(m, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ct
	goto ay
an:
	af = bu
	goto ao
}
func Fn27089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, t, ad, ae, b, af, u, v, ag, ah, ai, w, aj, ak, d, al int32
	var am, an, ao, x, ap, aq, e, ar, as, at, au, y, av, aw, l, z int32
	var ax, ay, az, A, aA, aB, aC, aD, aE, B, C, aF, aG, aH, D, E int32
	var aI, aJ, f, aK, aL, aM, aN, F, aO, aP, g, aQ, aR, aS, aT, G int32
	var aU, aV, H, n, aW, aX, aY, I, aZ, a0, a1, a2, o, J, h, p int32
	var K, a3, a4, a5, c, a6, a7, a8, a9, ba, bb, bc, bd, L, be, bf int32
	var q, N, bg, bh, bi, bj, bk, bl, bm, O, P, bn, bo, bp, Q, bq int32
	var br, bs, bt, bu, bv, R, S, bw, bx, i, by, bz, bA, bB, T, bC int32
	var bD, bE, U, V, bF, bG, bH, W, X, bI, bJ, j, bK, bL, bM, bN int32
	var Y, bO, bP, bQ, bR, bS, bT, Z, aa, bU, bV, bW, ab, bX, bY, bZ int32
	var r, s, b0, b1, b2, b3, b4, b5, ac, b6 int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if k == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = ae
	b = k
i:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	if l1 != 0 {
		goto j
	}
k:
	aE = 66
	B = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	C = B + 5
	aF = Fn27147(m, C, l0)
	a = m.M
	if aF != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(aG+aH))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = B + 1
	D = 0
m:
	if D < 0 {
		goto a
	}
	E = 9355702
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	aJ = Fn27955(m, E)
	a = m.M
	f = aJ + 1
	aK = Fn27147(m, aI+f, l0)
	a = m.M
	if aK != 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
p:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = aN + f
	F = 0
q:
	if F < 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	aP = Fn27955(m, l2)
	a = m.M
	g = aP + 1
	aQ = Fn27147(m, aO+g, l0)
	a = m.M
	if aQ != 0 {
		goto r
	}
	if g != 0 {
		goto s
	}
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = aT + g
	G = 0
u:
	if G < 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	if l7 == 0 {
		goto c
	}
	aU = Fn27153(m, l3, 2, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU < 0 {
		goto a
	}
	H = l3
	n = l7
v:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = Fn27153(m, aW, 2, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX < 0 {
		goto a
	}
	I = H - 1
	if I != 0 {
		H = I
		n = n + 4
		goto v
	}
w:
	a1 = Fn27153(m, l3, 2, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 < 0 {
		goto a
	}
	if l3 != 0 {
		goto x
	}
y:
	bg = Fn27153(m, 1, 2, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg < 0 {
		goto a
	}
	bi = Fn27153(m, 0, 2, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto a
	}
	bk = Fn27157(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk < 0 {
		goto a
	}
	bm = 68
	O = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	P = O + 5
	bn = Fn27147(m, P, l0)
	a = m.M
	if bn != 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(bo+bp))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = O + 1
	Q = 0
A:
	if Q < 0 {
		goto a
	}
	bq = 80
	br = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	bs = Fn27147(m, br+1, l0)
	a = m.M
	if bs != 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*uint8)(unsafe.Add(a, uint32(bt+bu))) = uint8(bq)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = bv + 1
	R = 0
C:
	if R < 0 {
		goto a
	}
	S = 9355702
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	bx = Fn27955(m, S)
	a = m.M
	i = bx + 1
	by = Fn27147(m, bw+i, l0)
	a = m.M
	if by != 0 {
		goto D
	}
	if i != 0 {
		goto E
	}
F:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = bB + i
	T = 0
G:
	if T < 0 {
		goto a
	}
	bC = Fn27157(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC < 0 {
		goto a
	}
	bE = 69
	U = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	V = U + 5
	bF = Fn27147(m, V, l0)
	a = m.M
	if bF != 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(bG+bH))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = U + 1
	W = 0
I:
	if W < 0 {
		goto a
	}
	X = 9355702
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	bJ = Fn27955(m, X)
	a = m.M
	j = bJ + 1
	bK = Fn27147(m, bI+j, l0)
	a = m.M
	if bK != 0 {
		goto J
	}
	if j != 0 {
		goto K
	}
L:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = bN + j
	Y = 0
M:
	if Y < 0 {
		goto a
	}
	bO = Fn27153(m, 0, 4, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if bO < 0 {
		goto a
	}
	bQ = Fn27157(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if bQ < 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if bS == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	if l1 != 0 {
		goto P
	}
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if b0 == 1 {
		goto R
	}
S:
	b2 = Fn27162(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	if b2 < 0 {
		goto a
	}
T:
	Fn27086(m, l0, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	return 1
h:
	t = Fn27977(m, 12)
	a = m.M
	if t != 0 {
		b = t
		goto i
	}
	Fn27161(m, l0, 8397341, 0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return 0
	}
b:
	return 0
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac != 0 {
		goto U
	}
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	return 0
j:
	af = 80
	u = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	v = u + 5
	ag = Fn27147(m, v, l0)
	a = m.M
	if ag != 0 {
		goto W
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(ah+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = u + 1
	w = 0
X:
	if w < 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	ak = Fn27955(m, l2)
	a = m.M
	d = ak + 1
	al = Fn27147(m, aj+d, l0)
	a = m.M
	if al != 0 {
		goto Y
	}
	if d != 0 {
		goto Z
	}
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = ao + d
	x = 0
ab:
	if x < 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	aq = Fn27955(m, l1)
	a = m.M
	e = aq + 1
	ar = Fn27147(m, ap+e, l0)
	a = m.M
	if ar != 0 {
		goto ac
	}
	if e != 0 {
		goto ad
	}
ae:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = au + e
	y = 0
af:
	if y < 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	av = Fn27153(m, l3, 2, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av < 0 {
		goto a
	}
	l = l4
	z = l3
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = Fn27153(m, ax, 4, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay < 0 {
		goto a
	}
	A = z - 1
	if A != 0 {
		l = l + 4
		z = A
		goto ag
	}
ah:
	aC = Fn27157(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC < 0 {
		goto a
	}
	goto k
W:
	w = -1
	goto X
Y:
	x = -1
	goto ab
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, am+an, l2, d)
	goto aa
ac:
	y = -1
	goto af
ad:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, as+at, l1, e)
	goto ae
d:
	aA = Fn27153(m, 0, 2, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA < 0 {
		goto a
	}
	goto ah
l:
	D = -1
	goto m
n:
	F = -1
	goto q
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, aL+aM, E, f)
	goto p
r:
	G = -1
	goto u
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, aR+aS, l2, g)
	goto t
c:
	aZ = Fn27153(m, 0, 2, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ < 0 {
		goto a
	}
	goto w
ai:
	Fn27161(m, l0, 8600355, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	goto a
x:
	o = l7
	J = l3
	h = l5
	p = l6
aj:
	if l5 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		goto e
	}
	if l7 == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a3 == 0 {
		goto f
	}
	if l6 == 0 {
		goto ai
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	c = a4
ak:
	a6 = Fn27153(m, c, 4, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 < 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	ba = Fn27147(m, a9+c, l0)
	a = m.M
	if ba != 0 {
		goto al
	}
	if c != 0 {
		goto am
	}
an:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = bd + c
	L = 0
ao:
	if !(0 <= L) {
		goto a
	}
ap:
	q = 4
	N = J - 1
	if N != 0 {
		o = o + q
		J = N
		h = h + q
		p = p + q
		goto aj
	}
	goto y
e:
	be = Fn27153(m, -1, 4, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be < 0 {
		goto a
	}
	goto ap
f:
	a5 = Fn27955(m, K)
	a = m.M
	c = a5
	goto ak
al:
	L = -1
	goto ao
am:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, bb+bc, a8, c)
	goto an
z:
	Q = -1
	goto A
B:
	R = -1
	goto C
D:
	T = -1
	goto G
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, bz+bA, S, i)
	goto F
H:
	W = -1
	goto I
J:
	Y = -1
	goto M
K:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, bL+bM, X, j)
	goto L
N:
	bT = 83
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	aa = Z + 5
	bU = Fn27147(m, aa, l0)
	a = m.M
	if bU != 0 {
		goto aq
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(bV+bW))) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = Z + 1
	ab = 0
ar:
	if ab < 0 {
		goto a
	}
	bX = Fn27157(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX < 0 {
		goto a
	}
	goto O
aq:
	ab = -1
	goto ar
P:
	bZ = Fn27955(m, l1)
	a = m.M
	r = bZ + 1
	s = Fn27977(m, r)
	a = m.M
	if s == 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	base.MemoryCopy(m, s, l1, r)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	goto Q
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if b1 < 65536 {
		goto T
	}
	goto S
U:
	Fn27978(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto V
}
func Fn27303(m *base.Module) int32 {
	a := m.M
	var d, ae, h, o, x, y, i, p, q, z, H, I, J, A, B, j int32
	var r, s, C, K, L, N, k, af, c, O, P, Q, R, S, T, U int32
	var V, ag, ah, g, ai, W, aj, ak, al, am, an, ao, X, Y, l, b int32
	var ap, t, aq, D, e, u, ar, E, F, n, v, w, G, Z, aa, ab int32
	var ac, as, ad, at, au, av, aw, f int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	_, _, _ = ah, at, av
	d = 0
	ae = m.G0
	h = ae - 16
	m.G0 = h
	o = Fn27818(m, d, d)
	a = m.M
	x = o
	y = 9128942
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if i == p {
		H = i
		goto c
	}
	if uint32((i-65)&255) < 26 {
		goto i
	}
	q = i
j:
	if uint32((p-65)&255) < 26 {
		goto k
	}
	z = p
l:
	if q == z {
		H = q
		goto c
	}
	J = q - z
m:
	if J == 0 {
		f = d
		goto b
	}
	A = o
	B = 9012803
n:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if j == r {
		K = j
		goto d
	}
	if uint32((j-65)&255) < 26 {
		goto o
	}
	s = j
p:
	if uint32((r-65)&255) < 26 {
		goto q
	}
	C = r
r:
	if s == C {
		K = s
		goto d
	}
	N = s - C
s:
	if N == 0 {
		f = d
		goto b
	}
	k = -1
	af = m.G0
	c = af - 32
	m.G0 = c
	O = Fn27817(m, 0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	if O == k {
		b = d
		goto a
	}
	P = Fn27817(m, 1, 9355702)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if P == -1 {
		b = d
		goto a
	}
	Q = Fn27817(m, 2, 9355702)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if Q == -1 {
		b = d
		goto a
	}
	R = Fn27817(m, 3, 9355702)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	if R == -1 {
		b = d
		goto a
	}
	S = Fn27817(m, 4, 9355702)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if S == -1 {
		b = d
		goto a
	}
	T = Fn27817(m, 5, 9355702)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	if T == -1 {
		b = d
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int64)(unsafe.Add(a, _consts[152]))
	U = c + 16
	az = *(*int64)(unsafe.Add(a, uint32(U)))
	aA = *(*int64)(unsafe.Add(a, _consts[153]))
	V = c + 24
	aB = *(*int64)(unsafe.Add(a, uint32(V)))
	aC = *(*int64)(unsafe.Add(a, _consts[154]))
	if ax^ay|(az^aA)|(aB^aC) == 0 {
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int64)(unsafe.Add(a, _consts[155]))
	aF = *(*int64)(unsafe.Add(a, uint32(U)))
	aG = *(*int64)(unsafe.Add(a, _consts[156]))
	aH = *(*int64)(unsafe.Add(a, uint32(V)))
	aI = *(*int64)(unsafe.Add(a, _consts[157]))
	if aD^aE|(aF^aG)|(aH^aI) == 0 {
		goto u
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if ag == 0 {
		goto v
	}
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int64)(unsafe.Add(a, _consts[159]))
	X = c + 16
	aL = *(*int64)(unsafe.Add(a, uint32(X)))
	aM = *(*int64)(unsafe.Add(a, _consts[160]))
	Y = c + 24
	aN = *(*int64)(unsafe.Add(a, uint32(Y)))
	aO = *(*int64)(unsafe.Add(a, _consts[161]))
	if aJ^aK|(aL^aM)|(aN^aO) == 0 {
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int64)(unsafe.Add(a, _consts[162]))
	aR = *(*int64)(unsafe.Add(a, uint32(X)))
	aS = *(*int64)(unsafe.Add(a, _consts[163]))
	aT = *(*int64)(unsafe.Add(a, uint32(Y)))
	aU = *(*int64)(unsafe.Add(a, _consts[164]))
	if aP^aQ|(aR^aS)|(aT^aU) == 0 {
		goto y
	}
	l = Fn27977(m, 24)
	a = m.M
	if l == 0 {
		b = d
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aX
	b = l
a:
	m.G0 = c + 32
	if b == 0 {
		f = k
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 0 {
		goto z
	}
	t = 9088660
A:
	if t == 0 {
		goto B
	}
	aq = Fn27955(m, t)
	a = m.M
	D = aq + 1
	e = Fn27977(m, D)
	a = m.M
	if e == 0 {
		goto e
	}
	if D == 0 {
		goto e
	}
	base.MemoryCopy(m, e, t, D)
e:
	if base.B2i32(b != 0)&base.B2i32(b != 24459528)&base.B2i32(b != 24459552)&base.B2i32(b != 25709744)&base.B2i32(b != 25709768) != 0 {
		goto C
	}
D:
	if e == 0 {
		f = k
		goto b
	}
	u = -880
E:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	E = e
	F = ar
F:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if n == v {
		Z = n
		goto f
	}
	if uint32((n-65)&255) < 26 {
		goto G
	}
	w = n
H:
	if uint32((v-65)&255) < 26 {
		goto I
	}
	G = v
J:
	if w == G {
		Z = w
		goto f
	}
	ab = w - G
K:
	if ab != 0 {
		goto L
	}
	Fn27978(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	f = as
b:
	m.G0 = h + 16
	return f
M:
	J = 0
	goto m
c:
	I = 1
	if H != 0 {
		x = x + I
		y = y + I
		goto h
	}
	goto M
i:
	q = i | 32
	goto j
k:
	z = p | 32
	goto l
N:
	N = 0
	goto s
d:
	L = 1
	if K != 0 {
		A = A + L
		B = B + L
		goto n
	}
	goto N
o:
	s = j | 32
	goto p
q:
	C = r | 32
	goto r
t:
	b = 24459528
	goto a
u:
	b = 24459552
	goto a
v:
	ah = 25709744
	g = 9355702
	ai = Fn27817(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[159])) = ai
	W = 1
	aj = Fn27817(m, W, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[167])) = aj
	ak = Fn27817(m, 2, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[160])) = ak
	al = Fn27817(m, 3, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[168])) = al
	am = Fn27817(m, 4, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[161])) = am
	an = Fn27817(m, 5, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[169])) = an
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(W)
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[162])) = ao
	goto w
x:
	b = 25709744
	goto a
y:
	b = 25709768
	goto a
z:
	t = 9164328
	goto A
B:
	if base.B2i32(b != 0)&base.B2i32(b != 24459528)&base.B2i32(b != 24459552)&base.B2i32(b != 25709744)&base.B2i32(b != 25709768) != 0 {
		goto O
	}
P:
	f = k
	goto b
O:
	Fn27978(m, b)
	a = m.M
	goto P
C:
	Fn27978(m, b)
	a = m.M
	goto D
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	ad = *(*int32)(unsafe.Add(a, _consts[170]))
	at = Fn27316(m, ad, 9274042, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	av = Fn27903(m, 10, ad)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	Fn27978(m, e)
	a = m.M
	f = k
	goto b
R:
	ab = 0
	goto K
f:
	aa = 1
	if Z != 0 {
		E = E + aa
		F = F + aa
		goto F
	}
	goto R
G:
	w = n | 32
	goto H
I:
	G = v | 32
	goto J
L:
	ac = u + 8
	if ac != 0 {
		u = ac
		goto E
	}
	goto Q
g:
	return 0
}
