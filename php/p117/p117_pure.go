//go:build !arm64 && !amd64

package p117

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p116"
	"math"
	"unsafe"
)

func Fn377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	c = Fn11851(m, b+116, l2, l3)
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
	O = Fn11745(m, 25528272, j, 0)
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
	Fn9443(m, S)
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
	Fn8929(m, 0, 2, 8580673, b)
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
	W = Fn12689(m, V+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn11522(m, Y, b+120)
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
	Fn8929(m, 0, 8, 8962571, b+80)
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
	Fn8929(m, 0, 2, 8962571, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + B
	Fn8929(m, 0, 2, 8580673, b+B)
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
	Fn8929(m, 0, 2, 8962594, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 16
	Fn8929(m, 0, 2, 8580673, b - -64)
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
	Fn8929(m, 0, 8, 8962594, b+96)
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
	Fn9443(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	goto s
}
func Fn451(m *base.Module, l0 int32, l1 int32) {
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
	am = Fn9565(m, ak, 8702514, b)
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
	q = Fn531(m, ap, p, aq, F, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = Fn545(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	c = Fn14198(m, 23331064)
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
	aI = Fn14148(m, aG, O, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto d
	}
	Fn446(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = 0
	Fn8929(m, P, 2, 8998952, P)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = c
	f = g
b:
	Fn546(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15665(m, q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Fn14272(m, e)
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
	Fn9538(m, 2, 8751092, 0)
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
	Fn8929(m, G, 2, 8408973, G)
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
	Fn8929(m, H, 2, 8696781, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = p
	f = 0
	goto b
k:
	I = Fn15016(m)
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
	Fn8929(m, w, 2, 9130201, w)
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
	N = Fn15016(m)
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
	K = Fn9519(m, 1, 72)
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
	aM = Fn17071(m, Q, q)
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
	aS = Fn14648(m, 23330992, c+4, y, aQ, aR, q, g, y, y)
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
	h = Fn14271(m, c, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if h <= 0 {
		n = z
		goto f
	}
	i = Fn15905(m, h, 8983563, 63)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	o = Fn15810(m, h, 2, 8983563, 64)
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
	a2 = Fn14271(m, c, s+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	A = 23377120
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
	Fn15908(m, i, 8983563, 73)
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
	bn = Fn28022(m, n)
	a = m.M
	ah = Fn11787(m, 9156923, 6, n, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15908(m, n, 8982427, 1049)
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
	Fn446(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = 0
	Fn8929(m, R, 2, 8410222, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = c
	f = g
	goto b
t:
	Fn446(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = 0
	Fn8929(m, S, 2, 8696868, S)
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
	Fn15908(m, i, 8983563, 66)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15908(m, o, 8983563, 67)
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
	Fn446(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = 0
	Fn8929(m, ag, 2, 9130228, ag)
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
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn15016(m)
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
	Fn9221(m, l0, aT, 2, 1, 60, 9236389, aT)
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
	aX = Fn14302(m, n, 1)
	a = m.M
	if aX != 0 {
		goto C
	}
	aY = Fn14302(m, n, 2)
	a = m.M
	if aY != 0 {
		goto D
	}
	aZ = Fn14302(m, n, 4)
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
	a2 = Fn14302(m, o, 2)
	a = m.M
	if a2 != 0 {
		goto J
	}
	a3 = Fn14302(m, o, 1)
	a = m.M
	if a3 != 0 {
		goto K
	}
	a4 = Fn14302(m, o, 4)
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
	bb = Fn15018(m)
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
	aE = Fn8977(m, by, aD, aD)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn9221(m, l0, 0, 2, 1, 60, 8577957, b+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn9443(m, aE)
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
	ae = 9065029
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
	bf = Fn27873(m, h)
	a = m.M
	bg = Fn27873(m, v)
	a = m.M
	if bf == bg {
		goto k
	}
	p = g
	q = h
h:
	bh = Fn27873(m, q)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bj = Fn27873(m, bi)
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
	aw = 9214194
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
	bs = Fn15016(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto i
	}
	aC = 0
	Fn9221(m, l0, aC, 2, 1, 60, 8590953, aC)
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
	an = 9046061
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
	Fn15022(m, aG, b+32, 512)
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
	J = Fn28022(m, b+32)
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
	bL = Fn11745(m, b+24, L, 0)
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
	aP = Fn15016(m)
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
	aQ = 9357320
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if r != 0 {
		goto at
	}
	aR = 9357320
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9221(m, l0, 0, 2, 1, 60, 8559657, b)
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
	Fn9443(m, j)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto d
ai:
	aH = Fn28022(m, b+32)
	a = m.M
	aK = aH
	L = aH
	goto am
aj:
	bG = Fn11745(m, b+24, f, 0)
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
	aQ = 9338601
	goto as
at:
	aR = r + 16
	goto au
}
func Fn1739(m *base.Module, l0 int32, l1 int64) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24632856
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l - 299
	g = m.G0
	e = g + -64
	m.G0 = e
	ai = Fn27854(m, b)
	a = m.M
	H = g + -16
	I = g + -12
	J = g + -8
	Fn27852(m, H, I, g+-52, J)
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
	Fn27852(m, H, I, g+-52, J)
	a = m.M
	aj = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	ab = Fn27849(m, S+aj, g+-48)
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
func Fn1982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, af, b, ag, ah, ai, G, aj, e, H, g, d, ak, al, am, an int32
	var ao, I, o, x, p, l, i, q, j, ap, J, K, L, n, N, aq int32
	var ar, O, as, y, P, Q, r, s, t, R, z, A, u, B, C, at int32
	var au, D, S, T, U, V, v, W, X, av, aw, Y, Z, E, ax, aa int32
	var ay, F, az, ab, w, ac, aA, aB, aC, aD, aE, aF, aG, ad, aH, aI int32
	var ae, aJ, h, f, aK, c int32
	k = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	ah = base.I32_div_s(int32(8), ag)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ai != 0 {
		c = 1
		goto a
	}
	G = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aj <= G {
		c = G
		goto a
	}
	e = base.I32_extend16_s(ah)
	H = l0 + 3088
	g = k
	d = k
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= ak {
		goto f
	}
g:
	c = 0
a:
	m.G0 = b + 16
	return c
f:
	al = Fn2052(m, b+8, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto h
	}
	an = Fn2052(m, b+4, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = I + (d ^ -1)
	if o < 0 {
		goto j
	}
	if I <= o {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= R {
		goto m
	}
	switch R {
	case 0:
		goto n
	case 1:
		c = 0
		goto a
	case 2:
		goto o
	default:
		h = g
		f = d
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f < aK {
		g = h
		d = f
		goto e
	}
	goto g
b:
	return 0
h:
	c = 1
	goto a
i:
	c = 1
	goto a
j:
	c = 1
	goto a
k:
	c = 1
	goto a
l:
	if x <= 0 {
		h = g
		f = d
		goto c
	}
	p = x
	l = g
	i = 0
p:
	if e <= 0 {
		r = p
		s = l
		t = i
		goto d
	}
	if p <= i {
		r = p
		s = l
		t = i
		goto d
	}
	q = 1
	j = q
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = -1
	K = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	L = 8 - j*K
	n = ap & (int32(int64(J<<(uint(K)%32))^int64(J)) << (uint(L) % 32)) >> (uint(L) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	N = j + l - 1
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq <= N {
		c = q
		goto a
	}
	if n < 0 {
		c = q
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar <= n {
		c = q
		goto a
	}
	O = H + n<<2
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if as != 0 {
		goto r
	}
s:
	Fn2120(m, l0, N, o, n)
	a = m.M
	y = j + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j < e {
		goto t
	}
u:
	Q = 1
	r = P
	s = l + y - Q
	t = i + y - Q
d:
	if t < r {
		p = r
		l = s
		i = t
		goto p
	}
	h = s
	f = d
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	goto s
t:
	if j+i < P {
		j = y
		goto q
	}
	goto u
m:
	z = 0
	A = z
	u = g
	B = z
	C = z
v:
	at = Fn2052(m, b+12, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = D - C
	if S < e {
		goto x
	}
	T = e
y:
	if 0 < T {
		goto z
	}
	ab = D
	w = u
A:
	ac = e + C
	if ac < ab {
		A = A + 1
		u = w
		B = B - e
		C = ac
		goto v
	}
	if A&1 != 0 {
		h = w
		f = d
		goto c
	}
	aA = Fn2052(m, b+12, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		h = w
		f = d
		goto c
	}
	c = 1
	goto a
w:
	c = 1
	goto a
x:
	T = S
	goto y
z:
	U = D + B
	if U < e {
		goto B
	}
	V = e
C:
	v = 0
D:
	W = 1
	X = v + u
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av <= X {
		c = W
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	Z = -1
	E = aw >> (uint(8-Y*(v+1)) % 32) & int32(int64(Z<<(uint(Y)%32))^int64(Z))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax <= E {
		c = W
		goto a
	}
	aa = H + E<<2
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ay != 0 {
		goto E
	}
F:
	Fn2120(m, l0, X, o, E)
	a = m.M
	F = v + 1
	if V != F {
		v = F
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = az
	w = F + u
	goto A
B:
	V = U
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto F
o:
	aC = Fn2052(m, b+8, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		goto G
	}
	aE = Fn2052(m, b+4, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = aG + g
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH < ad {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = aI + d
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aJ <= ae {
		c = 1
		goto a
	}
	h = ad
	f = ae
	goto c
n:
	h = 0
	f = d + 1
	goto c
G:
	c = 1
	goto a
H:
	c = 1
	goto a
I:
	c = 1
	goto a
}
func Fn2177(m *base.Module, l0 int32, l1 int32) {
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
		Fn2176(m, l1, w+-32)
		a = m.M
	} else {
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn2176(m, l1, b)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn2176(m, l1, b)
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
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, j, w, x, X, Y, J, Z, K, aa, ab, ac, L, ad, d int32
	var N, O, k, l, y, z, e, P, A, n, B, o, Q, C, D, ae int32
	var R, p, E, S, F, af, T, U, ag, G, V, b, g, q, h, r int32
	var s, ah, t, W, u, v, H, I, ai, i int32
	c = l0 + 40
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d = ad
k:
	if 0 <= base.I32_extend8_s(d) {
		goto l
	}
	N = d & 255
	if N == 128 {
		goto m
	}
	if N == 255 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != l2 {
		k = O
		l = d
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	return 3145727
a:
	return i
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
	U = 2097151
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = 255
	V = ag + (S&G*12600 + E&G*1260 + F&G*10)
	b = V - 1687218
	if 1237575 < uint32(b) {
		i = U
		goto a
	}
	if uint32(V-1726637) < 149581 {
		i = U
		goto a
	}
	if b == 7457 {
		goto o
	}
	g = 207
	q = 0
p:
	h = int32(uint32(g-q)>>1) + q
	r = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[12])))
	if uint32(r) < uint32(b) {
		goto q
	}
	if uint32(r) <= uint32(b) {
		goto b
	}
	t = h - 1
	if t == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[12])))
	if uint32(W) <= uint32(b) {
		H = t
		I = W
		goto e
	}
	u = t
	v = q
f:
	if uint32(v) < uint32(u) {
		g = u
		q = v
		goto p
	}
	H = h
	I = r
e:
	ai = *(*int32)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[13])))
	i = ai + (b - I)
	goto a
c:
	return 2097151
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 245 < uint32((af-58)&255) {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(E)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(T)
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(R)
	return 3145727
i:
	Q = 1
	C = o + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((D+Q)&255) <= 129 {
		goto r
	}
	if l2 != C {
		p = C
		E = n
		S = B
		F = D
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(n)
	R = B
	goto h
d:
	y = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = base.I32_extend8_s(z)
	if uint32((z-58)&255) <= 245 {
		goto s
	}
	if l2 != y {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(e)
	R = l
	goto h
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if w != 0 {
		goto u
	}
	if j != 0 {
		goto v
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(K)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aa == K {
		goto w
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ac)
	d = f
	goto k
u:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if X != x {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
		return j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Y
	E = j
	S = f
	F = w
	goto g
v:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(J)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = j
	B = f
	o = Z
	goto i
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = ab
	l = f
	goto d
l:
	return d & 255
m:
	return 8364
s:
	if -1 <= e {
		goto x
	}
y:
	if uint32(e) < 127 {
		goto z
	}
	P = -260
A:
	A = *(*int32)(unsafe.Add(a, uint32(l&255*760+P+z<<2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	if A != 2097151 {
		i = A
		goto a
	}
B:
	if e < 0 {
		i = 2097151
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return 2097151
x:
	if 62 < uint32((e+-64)&255) {
		goto B
	}
	goto y
z:
	P = -256
	goto A
t:
	n = e
	B = l
	o = y
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(n)
	return 2097151
o:
	return 59335
C:
	H = h
	I = r
	goto e
b:
	goto C
q:
	s = h + 1
	if uint32(g) <= uint32(s) {
		u = g
		v = s
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[12])))
	if uint32(b) < uint32(ah) {
		goto b
	}
	u = g
	v = s
	goto f
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = 25405872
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
	o = 25339568
	p = -15486
	goto d
v:
	o = 25337680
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
	f = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[13])))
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
	I = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[13])))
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
	am = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[12])))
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
	al = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[13])))
	if uint32(b) < uint32(al) {
		goto c
	}
	i = c
	j = g
	goto f
}
func Fn3660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, ab, b, g, ac, r, ad, ae, x, y, af, z, c, A, ag, B int32
	var C, ah, ai, D, s, h, aj, i, j, k, l, ak, E, al, am, an int32
	var ao, ap, aq, ar, F, G, H, as, at, au, I, av, J, t, K, L int32
	var aw, ax, n, N, o, ay, p, az, O, P, Q, aA, aB, R, aC, aD int32
	var aE, aF, aG, S, aH, u, aI, T, aJ, aK, aL, U, aM, aN, V, v int32
	var aO, W, d, w, aP, aQ, X, aR, aS, aT, Y, aU, Z, e, f, aV int32
	var aa, aW int32
	q = 0
	ab = m.G0
	b = ab - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) <= 2 {
		goto g
	}
	r = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto h
	}
	x = 1
	y = Fn9547(m, r, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto d
	}
	i = r
	j = 9
	k = x
	l = 4
c:
	Fn9530(m, j, k, 0, l, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	E = Fn3621(m, z, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	if h != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aq = Fn3615(m, s+16, ap, b+8, b+12, 0, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto b
	}
	F = 1
k:
	G = l0 + 80
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch H {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	J = g - 2
	t = G
	K = 0
	L = J
n:
	aw = Fn3661(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = aw + K
	N = L - 1
	if N != 0 {
		t = t + 16
		K = n
		L = N
		goto n
	}
	o = Fn9498(m, n, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = Fn9498(m, n, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	O = l0 - -64
	P = J
o:
	Q = O + 16
	aA = Fn3662(m, Q, o, p, b+4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn9443(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn9443(m, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	if aG != 0 {
		goto e
	}
	S = 0
	Fn8929(m, S, 2, 8552424, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9529(m, 3, -1)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		i = q
		j = 1
		k = q
		l = 0
		goto c
	}
a:
	return
d:
	c = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 6 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai
r:
	s = D
	h = 0
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto i
	}
	i = c
	j = 10
	k = g
	l = 0
	goto c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = ae
	goto d
q:
	if A == 7 {
		goto t
	}
	B = 2
	C = Fn9547(m, c, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto r
	}
	i = c
	j = 9
	k = B
	l = 26
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	s = q
	h = ag
	goto s
j:
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	an = Fn3614(m, h, b+8, b+12, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	F = base.B2i32(h != am)
	goto k
f:
	Fn9443(m, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = 2
	d = G
u:
	w = W + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if aP == 10 {
		goto v
	}
	X = d
w:
	aR = Fn3663(m, w, X, v, E)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	if aT == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	V = I
	v = av
	goto f
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn9538(m, 2, 8763238, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	T = Fn3641(m, o, p, n, u, H, aI, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn9443(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9443(m, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if T != 0 {
		V = u
		v = T
		goto f
	}
	U = 0
	Fn8929(m, U, 2, 8763003, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9443(m, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
p:
	R = P - 1
	if R != 0 {
		O = Q
		P = R
		goto o
	}
	goto A
B:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = Fn28022(m, Z)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aa = f + 16
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aa))) = uint8(aW)
	goto b
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	X = aQ + 8
	goto w
x:
	if w == g {
		goto B
	}
	W = w
	d = d + 16
	goto u
y:
	Y = 0
	Fn8929(m, Y, 2, 8552424, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
C:
	base.MemoryCopy(m, aa, Z, e)
	goto D
}
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	K = int32(*(*uint16)(unsafe.Add(b, uint32(J<<(uint(u)%32))+uint32(_consts[17]))))
	L = int32(*(*uint16)(unsafe.Add(b, uint32(h<<(uint(u)%32))+uint32(_consts[18]))))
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
	B = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[19]))))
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
	g = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[20]))))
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
	z = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[21]))))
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
	D = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[22]))))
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
	F = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[23]))))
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
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		q = b<<1 + 22086816
		goto e
	}
	if uint32(b+-8192) <= 4351 {
		q = b<<1 + 22072672
		goto e
	}
	if uint32(b-19968) <= 20991 {
		q = b<<1 + 22057824
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(b) < uint32(K) {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(ai) <= uint32(b) {
		goto g
	}
	q = (b-K)<<1 + 22139744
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
	Fn3937(m, b, 2755, l2)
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
	y = Fn9507(m, L, N, R, 17)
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
	t = Fn9507(m, B, C, G, 17)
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
	A = Fn9507(m, V, W, aa, 17)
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
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aG = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[29]))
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
	Fn4183(m, b+204, l0, l1, l2, 3168)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn4183(m, b+160, l0, l1, l2, 3169)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn4185(m, b+4, l0, l1, l2)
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
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	U = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if uint32(d) < uint32(U) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if uint32(V) <= uint32(d) {
		goto d
	}
	W = Fn4181(m, d, l1)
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
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if uint32(e) < uint32(ae) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+132))
	if uint32(af) <= uint32(e) {
		goto e
	}
	ag = Fn4181(m, e, l1)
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
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if uint32(f) < uint32(aj) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if uint32(ak) <= uint32(f) {
		goto f
	}
	al = Fn4181(m, f, l1)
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
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if uint32(g) < uint32(aq) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if uint32(ar) <= uint32(g) {
		goto g
	}
	as = Fn4181(m, g, l1)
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
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	av = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if uint32(h) < uint32(av) {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)+132))
	if uint32(aw) <= uint32(h) {
		goto h
	}
	ax = Fn4181(m, h, l1)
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
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if uint32(i) < uint32(aA) {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	if uint32(aB) <= uint32(i) {
		goto i
	}
	aC = Fn4181(m, i, l1)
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
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, O, b, i, o, P, Q, c, d, R, S, T, U, V, f, W int32
	var X, y, z, A, Y, Z, B, g, e, h, C, aa, ab, ac, j, s int32
	var ad, k, ae, af, ag, ah, ai, aj, l, ak, n, al, D, am, p, E int32
	var F, an, q, ao, ap, t, aq, ar, u, as, at, G, au, v, H, av int32
	var I, aw, ax, J, ay, az, aA, aB, aC, aD, aE, K, aF, aG, aH, aI int32
	var aJ, aK, aL, L, aM, aN, aO int32
	var aP, N, aQ, aR, w, aS int64
	var x, aT, aU float64
	r = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	if l4 != 0 {
		goto i
	}
	i = r
j:
	o = i + l1
	if o != 0 {
		goto k
	}
	c = r
l:
	if l4 != 0 {
		goto m
	}
	g = r
n:
	if 0 < l1 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if an&4 == 0 {
		u = F
		goto g
	}
	q = Fn9474(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, q, ap, int32(156))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aq&64 != 0 {
		u = q
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	u = q
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = 0
	Fn10039(m, u, as, at, b, o, c, G, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	if l4 != 0 {
		goto s
	}
	J = 0
t:
	if J == 0 {
		goto u
	}
	if g == 0 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11805(m, aK+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aN == 0 {
		goto e
	}
	Fn11805(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
i:
	i = 2
	goto j
k:
	P = Fn9493(m, o, 16, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto l
	}
a:
	return
m:
	d = Fn20082(m, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 0 {
		goto w
	}
	f = Fn9465(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	aP = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aP
	y = 778
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	z = f
	A = y
x:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	g = d
	goto n
v:
	Fn9443(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = U
	A = V
	goto x
o:
	e = l2
	h = c + i<<4
	C = l1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+16)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab&63)+uint32(_consts[33]))))
	switch ac - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 4:
		p = 1
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = Fn20052(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Fn20053(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = Fn9490(m, l&-8+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	D = n + 16
	if l != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l+D))) = uint8(am)
	p = 262
f:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p
	E = C - 1
	if E != 0 {
		e = e + 4
		h = h + 16
		C = E
		goto y
	}
	goto p
A:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = Fn20055(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(h))) = aT
	p = 5
	goto f
z:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	N = 0
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if s&36 != 0 {
		goto D
	}
	if s&8 != 0 {
		goto E
	}
	if s&18 == 0 {
		w = N
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad == 0 {
		w = N
		goto h
	}
	aR = Fn19935(m, j)
	a = m.M
	w = aR
h:
	k = base.I32_wrap_i64(w)
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	p = 4
	goto f
D:
	aQ = *(*int64)(unsafe.Add(a, uint32(j)))
	k = base.I32_wrap_i64(aQ)
	goto c
E:
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto F
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto G
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
	goto c
F:
	k = 0
	goto c
G:
	k = -1
	goto c
B:
	base.MemoryCopy(m, D, ah, l)
	goto C
q:
	if 0 < l1 {
		goto H
	}
I:
	if l4 != 0 {
		goto J
	}
K:
	Fn9443(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
H:
	v = c + i<<4
	H = i
L:
	Fn11805(m, v)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = H + 1
	if I < o {
		v = v + 16
		H = I
		goto L
	}
	goto I
J:
	Fn11805(m, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto K
s:
	J = l2
	goto t
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch ay {
	case 0:
		goto M
	case 1:
		goto N
	default:
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	}
	aD = Fn11649(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn20070(m, l3, K+16, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	if g == 0 {
		goto d
	}
	Fn11805(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
M:
	Fn20067(m, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
P:
	aU = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn20066(m, l3, aU)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
N:
	Fn20069(m, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
O:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20068(m, l3, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, h, y, z, c, i, A, j, B, C, D, E int32
	var F, k, G, H, l, I, n, J, K, L, N, O, P, Q, o, p int32
	var e, q, R, S, T, r, U, V, W, f, d, X, Y, s, Z, aa int32
	var ab, g, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ int64
	_, _, _, _, _, _, _, _ = B, G, ai, aq, av, aE, aH, aN
	u = m.G0
	b = u - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 104
	w = Fn9565(m, v, 9031677, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = h - z
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if D != 1 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+228)))
	if E&128 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	k = 0
	G = Fn10008(m, F, k, 8752638, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	j = 0
	B = Fn10008(m, A, j, 8490653, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 12288
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	if I&64 != 0 {
		goto h
	}
	n = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	J = *(*int32)(unsafe.Add(a, _consts[37]))
	K = Fn9575(m, b+168, J, 2, b - -64, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	O = Fn9575(m, b+152, N, 1, b+168, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11805(m, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	o = b + 152
	p = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == p {
		f = o
		d = p
		goto d
	}
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == q {
		f = o
		d = q
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if T&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	U = *(*int32)(unsafe.Add(a, _consts[39]))
	V = Fn9575(m, b+136, U, 2, b - -64, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	f = b + 136
	d = 1
d:
	X = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	g = Fn9188(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	if g == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+229)))
	if al&1 == 0 {
		goto e
	}
	am = Fn4885(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		goto e
	}
	Fn11805(m, b+152)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	aq = Fn9235(m, g, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	av = Fn10008(m, au, 0, 8787984, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	n = 6
	goto i
l:
	Fn11805(m, b+152)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
j:
	r = 6
	goto k
m:
	Fn11805(m, b+152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	ai = Fn10008(m, ah, 0, 8832400, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
p:
	Fn11805(m, b+136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
e:
	ax = Fn7046(m, f, 3601, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11805(m, b+152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ax == 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aN = Fn9235(m, aM, 3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
n:
	Fn11805(m, b+136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
r:
	if d != 0 {
		goto t
	}
u:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(aB)+184)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = Fn4823(m, aD, b+188)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aG = *(*int32)(unsafe.Add(a, _consts[40]))
	aH = Fn10008(m, aG, 0, 8580673, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9443(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
t:
	Fn11805(m, b+136)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto u
s:
	Fn11805(m, b+136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4763(m *base.Module, l0 int32, l1 int32) {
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if H != 1 {
		goto d
	}
	if j != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	k = 0
	J = Fn10008(m, I, k, 8402429, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	h = 0
	F = Fn10008(m, E, h, 8490653, h)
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
	R = Fn9561(m, Q, 8702519, b+112)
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
	aG = Fn9565(m, aF, 9053415, b+96)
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
	aJ = Fn4885(m, c)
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
	aM = *(*int32)(unsafe.Add(a, _consts[40]))
	aN = Fn10008(m, aM, 0, 8787984, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	if i&64 != 0 {
		goto k
	}
	o = 0
	O = Fn10008(m, l, o, 8779934, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	n = 0
	L = Fn10008(m, l, n, 8779580, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	d = Fn10026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn11872(m, 8192, 8913925, b+48)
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
	Fn9443(m, d)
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
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	r = Fn11512(m, Y, 8702188, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, _consts[36]))
	w = 0
	aD = Fn10008(m, aC, w, 8701168, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
l:
	Fn28045(m, d)
	a = m.M
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+229)))
	if ad&1 == 0 {
		goto f
	}
	ae = Fn4885(m, c)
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
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	aj = Fn10008(m, ai, 0, 8787984, b+32)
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
	e = Fn9257(m, r, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = Fn4822(m, ar, e, 0, b+140)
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
	Fn9443(m, e)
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
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
	ap = Fn10008(m, ao, 0, 9284756, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	ay = Fn10008(m, ax, 0, 8580673, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9443(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto r
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = Fn4822(m, z, aP, 0, b+140)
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
	aS = *(*int32)(unsafe.Add(a, _consts[40]))
	aT = Fn10008(m, aS, 0, 8580673, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9443(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, al, i, k, am, an, ao, ap, aq, ar, A, B, as, C, D, at int32
	var e, E, au, F, f, l, n, o, G, H, I, p, J, q, K, L int32
	var N, O, av, g, P, aw, Q, h, r, s, t, R, S, T, u, U int32
	var v, V, W, X, Y, Z, b, aa, ab, ac, ad, ae, ax, ay, af, az int32
	var aA, ag, ah, aB, w, ai, c, d, x, aj, y, aC, aD, j, ak int32
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if uint32(l1) < 2 {
		j = -1
		goto c
	}
	Fn4834(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	i = Fn28008(m, l0, 47, l1)
	a = m.M
	if i == 0 {
		goto d
	}
	if l0 == i {
		goto d
	}
	k = i - l0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	if am != 58 {
		goto h
	}
	if uint32(l1-1) <= uint32(k) {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if an != 47 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2
	return -1
j:
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return ak
e:
	return -1
c:
	return j
g:
	return 0
d:
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ar|A&1 == 0 {
		goto b
	}
	if l6 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	if D != 0 {
		goto p
	}
q:
	if A&1 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	if O == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[47]))
	g = av
	P = O * 24
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if aw == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+20)))
	h = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(l1) < uint32(h) {
		goto f
	}
	r = 0
	if h == r {
		v = r
		goto k
	}
	s = l0
	t = Q + 16
	R = h
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if S == T {
		goto t
	}
	v = S - T
k:
	if v != 0 {
		goto f
	}
	if l1 == h {
		c = l1
		d = g
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if V == 0 {
		goto u
	}
	if V != 47 {
		goto f
	}
	c = h
	d = g
a:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + (c - aj)
	y = 0
	switch l4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		j = y
		goto c
	default:
		goto e
	}
h:
	ao = Fn11258(m, 25547412, l0, k)
	a = m.M
	if ao != 0 {
		goto j
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ap != 1 {
		goto d
	}
	aq = Fn11258(m, 25547644, l0, k)
	a = m.M
	if aq != 0 {
		goto j
	}
	goto d
b:
	Y = Fn28008(m, l0+1, 46, l1)
	a = m.M
	if Y == 0 {
		j = -1
		goto c
	}
	Z = l0 + l1
	b = Y
l:
	if l0 == b {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	if aa != 0 {
		goto x
	}
	ab = 0
y:
	if ab != 0 {
		goto m
	}
	ac = Fn28008(m, b+1, 46, Z-1-b)
	a = m.M
	if ac != 0 {
		b = ac
		goto l
	}
	return -1
o:
	B = Fn11258(m, 25547364, l0, l1)
	a = m.M
	if B != 0 {
		c = l1
		d = B
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if as != 1 {
		goto b
	}
	C = Fn11258(m, 25547688, l0, l1)
	a = m.M
	if C != 0 {
		c = l1
		d = C
		goto a
	}
	goto b
p:
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	e = at
	E = D * 24
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if au == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(l1) < uint32(f) {
		goto i
	}
	l = 0
	if f == l {
		q = l
		goto n
	}
	n = l0
	o = F + 16
	G = f
A:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H == I {
		goto B
	}
	q = H - I
n:
	if q != 0 {
		goto i
	}
	if l1 == f {
		c = l1
		d = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if K == 0 {
		goto C
	}
	if K == 47 {
		c = f
		d = e
		goto a
	}
i:
	L = 24
	N = E - L
	if N != 0 {
		e = e + L
		E = N
		goto z
	}
	goto q
B:
	p = 1
	J = G - p
	if J != 0 {
		n = n + p
		o = o + p
		G = J
		goto A
	}
	q = l
	goto n
C:
	c = f
	d = e
	goto a
f:
	W = 24
	X = P - W
	if X != 0 {
		g = g + W
		P = X
		goto r
	}
	goto b
t:
	u = 1
	U = R - u
	if U != 0 {
		s = s + u
		t = t + u
		R = U
		goto s
	}
	v = r
	goto k
u:
	c = h
	d = g
	goto a
m:
	ad = Fn28008(m, b, 47, Z-b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if ad == 0 {
		goto D
	}
	af = ad - b
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	az = Fn4835(m, l0, b, af, l4, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	if az == 0 {
		goto E
	}
	ag = 46
	ah = Fn28014(m, b+1, ag)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aB == ag {
		goto F
	}
	w = 0
G:
	if w != 0 {
		goto H
	}
	return -1
x:
	ab = base.B2i32(aa != 47)
	goto y
D:
	ae = Fn28022(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	ax = Fn4835(m, l0, b, ae, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	return ax
E:
	return 0
F:
	w = ah
	goto G
H:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	b = w
	goto l
w:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+228)))
	if aD&128 != 0 {
		goto e
	}
	j = y
	goto c
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+228)))
	if aC&128 != 0 {
		j = y
		goto c
	}
	goto e
	goto e
}
func Fn4862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4858(m, l0, l3, l1, 8992232, l2)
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
	Fn7985(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9222(m, l0, l3, l2, 61, 9280347, b)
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
	Fn9222(m, l0, l3, l2, 24, 8926480, A)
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
	Fn7985(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	Fn9222(m, l0, l3, l2, 44, 9280168, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = 0
	goto b
p:
	Fn4834(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25547364
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if H == 0 {
		goto q
	}
	v = H
r:
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	an = *(*int32)(unsafe.Add(a, _consts[49]))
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
	aq = Fn28009(m, o+16, h+16, K)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if p != 0 {
		goto v
	}
	if O&1 != 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = Fn9500(m, P+17, at-1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = 1
	ay = Fn4883(m, b+88, av, i, ax-Q, 8623239, 0, b+92, Q)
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
	Fn7985(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn9443(m, i)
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
	aW = Fn9235(m, j, 3)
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
	a1 = Fn11316(m, l+36, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+176))
	*(*int32)(unsafe.Add(a, uint32(T)+176)) = a3 - 1
	Fn9443(m, e)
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
	Fn9222(m, l0, l3, l2, 24, 8580673, b - -64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = 1
	goto b
n:
	B = q + 16
	C = 8621488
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
	al = Fn11774(m, h)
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
	Fn7985(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	W = 0
	Fn9222(m, l0, l3, l2, 37, 8401539, W)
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
	Fn9222(m, l0, l3, l2, S, 8440028, b+S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
H:
	Fn9443(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn7985(m, c)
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
	Fn9222(m, l0, l3, l2, 24, 8576753, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, aB)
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
	Fn9222(m, l0, l3, l2, 24, 8722134, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4821(m, aN)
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
	Fn4821(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto y
z:
	U = 0
	a9 = Fn4822(m, f, U, U, b+92)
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
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ab = Fn8910(m, l1, 0)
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
	aH = Fn8912(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		p = v
		goto l
	}
	Fn9443(m, v)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8871361
	k = 3
	goto e
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak != 46 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8871333
	k = 4
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8602078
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
	Q = 8871333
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
	S = 8871361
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8740366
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
	N = 8602078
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
	I = 8602078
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
		n = 8620522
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8740355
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
	aM = Fn9266(m, p, ac, b+16, ac)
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
	f = Fn9490(m, r&-8+24)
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
	ah = Fn11291(m, l0+36, f, b+240)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ah != 0 {
		goto Z
	}
	Fn9443(m, p)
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
	aK = Fn9500(m, l1, l2)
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
	aF = Fn9500(m, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = aF
	goto y
U:
	Fn9443(m, p)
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
	Fn9443(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = i
	goto c
ab:
	Fn9443(m, p)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
X:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	aS = Fn11291(m, l0+124, f, b+240)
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
	a0 = Fn9472(m)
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
	aY = Fn9441(m, 112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
	goto ad
}
func Fn5048(m *base.Module, l0 int32, l1 int32) {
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
	aa = *(*int32)(unsafe.Add(a, _consts[50]))
	ab = Fn9987(m, aa, 8413250, 0)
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
	Fn9530(m, C, D, 0, A, B)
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
	ay = Fn5451(m, b, k, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto e
	}
	Fn9443(m, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ad = Fn5550(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto j
	}
	Fn5017(m, b)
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
	Fn5445(m, d, E, 9029757, 4)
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
	Fn9529(m, y, y)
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
	Fn5487(m, d, H, b, 0)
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
	Fn9443(m, k)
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
	l = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, e)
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
	aD = Fn5459(m, l0, l1, b, 0, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Fn5554(m, b)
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
	O = 9123169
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
	Fn9443(m, l)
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
func Fn6146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, ad, p, c, y, ae, af, z, ag, ah, ai, A, d int32
	var B, aj, C, D, E, q, r, F, ak, G, al, H, s, I, e, J int32
	var t, am, f, an, ao, u, ap, aq, ar, g, as, at, au, av, v, K int32
	var h, L, aw, ax, N, O, ay, i, az, aA, P, aB, aC, aD, aE, w int32
	var Q, j, R, aF, aG, S, T, aH, k, aI, aJ, U, aK, l, aL, aM int32
	var aN, aO, x, V, n, W, aP, aQ, X, Y, aR, o, aS, aT, Z, aU int32
	var aV, aW, aX, aY int32
	_, _, _, _ = au, aD, aN, aX
	aa = m.G0
	b = aa - 48
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	ac = Fn9565(m, ab, 9053415, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[51]))
	if c != ah {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	A = *(*int32)(unsafe.Add(a, uint32(ai)+100))
	d = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if d != aj {
		goto c
	}
	C = 16
	D = B + C
	E = A + C
	if D == E {
		goto h
	}
	if d == 0 {
		goto d
	}
	q = D
	r = E
	F = d
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[11]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[11]))))
	if G == H {
		goto j
	}
	e = G - H
e:
	J = p - 24
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if t == 0 {
		u = t
		goto f
	}
	if e != 0 {
		u = t
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(p-32)))
	f = Fn9822(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	u = ao
f:
	if u&255 != 0 {
		goto c
	}
	if e != 0 {
		goto c
	}
	ap = Fn9574(m, b+24, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = Fn9822(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[53]))
	au = Fn9574(m, l1, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(v-16))) = g
	*(*int32)(unsafe.Add(a, uint32(v-12))) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = h
	L = 6
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aw&64 != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
	N = 262
m:
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = i
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if az&64 != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
	P = 262
o:
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = P
	Fn11805(m, b+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if y != 0 {
		goto p
	}
q:
	z = 0
	Fn11878(m, z, 8491231, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	if ae == af {
		goto b
	}
	goto q
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = Fn11259(m, c+44, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if l != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[54]))
	aX = Fn10008(m, aW, 0, 8440602, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
h:
	e = 0
	goto e
d:
	e = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
j:
	s = 1
	I = F - s
	if I != 0 {
		q = q + s
		r = r + s
		F = I
		goto i
	}
	goto d
k:
	aC = *(*int32)(unsafe.Add(a, _consts[53]))
	aD = Fn9574(m, l1, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(w-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(w-16))) = f
	*(*int32)(unsafe.Add(a, uint32(w-12))) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = j
	R = 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aF&64 != 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
	S = 262
t:
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = k
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aI&64 != 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + 1
	U = 262
v:
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = U
	goto b
l:
	N = L
	goto m
n:
	P = L
	goto o
s:
	S = R
	goto t
u:
	U = R
	goto v
r:
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = Fn9574(m, l1, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(x-16))) = l
	*(*int32)(unsafe.Add(a, uint32(x-12))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = n
	W = 6
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aP&64 != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ + 1
	X = 262
x:
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = o
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aS&64 != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	Z = 262
z:
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = Z
	goto b
w:
	X = W
	goto x
y:
	Z = W
	goto z
}
func Fn6212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, n, I, ay, J, az, K, g, aA, L, N, O, P, aB, Q, c int32
	var R, aC, aD, S, aE, T, h, w, f, aF, U, aG, x, y, V, W int32
	var X, o, Y, p, Z, aa, aH, q, ab, aI, ac, i, aJ, ad, ae, af int32
	var aK, z, ag, aL, r, aM, j, aN, e, aO, ah, ai, aP, aQ, A, B int32
	var aR, aj, C, ak, s, t, aS, al, aT, aU, am, D, an, E, u, aV int32
	var k, aW, aX, aY, aZ, ao, a0, a1, a2, a3, ap, a4, a5, a6, b, a7 int32
	var aq, ar, as, a8, F, at, a9, ba, l, au, bb, bc, G, H, bd, av int32
	var be, d, bf, bg, bh, bi, aw, bj, v, bk, bl, bm, bn int32
	var bo, bp, bq int64
	_, _, _, _ = aP, aY, a1, bm
	ax = m.G0
	n = ax - 16
	m.G0 = n
	I = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != I {
		goto l
	}
	g = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 8 {
		goto m
	}
	L = 1
	N = 9
	O = g
	P = 18
n:
	Fn9530(m, N, L, 0, P, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = n + 16
	return
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if c == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(T)+16))
	w = Q - 12
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if h != f {
		goto p
	}
	q = h
	ab = T
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != q {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac < 16 {
		goto d
	}
	i = ac + ab
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aJ == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ad&65280 == 0 {
		r = i
		goto h
	}
	if ad&255 == 10 {
		goto r
	}
	z = i
s:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
	r = z
h:
	bo = *(*int64)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l1))) = bo
	goto b
l:
	J = 1
	Fn9529(m, J, J)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		K = 0
		L = K
		N = I
		O = 0
		P = K
		goto n
	}
a:
	return
o:
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if R != 0 {
		goto t
	}
u:
	S = 0
	Fn11878(m, S, 8491231, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
t:
	aC = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aD = *(*int32)(unsafe.Add(a, _consts[54]))
	if aC == aD {
		goto b
	}
	goto u
v:
	bl = *(*int32)(unsafe.Add(a, _consts[54]))
	bm = Fn9987(m, bl, 8676830, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
p:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aF&1 != 0 {
		goto w
	}
	X = h
x:
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(o == f)
	if o == f {
		p = Y
		goto e
	}
	if o != 0 {
		X = o
		goto x
	}
	p = Y
e:
	Z = p
y:
	if Z == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	q = aH
	ab = aa
	goto q
w:
	U = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if U == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+288))
	x = aG
	y = U - 1
A:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = base.B2i32(V == f)
	if V == f {
		p = W
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto A
	}
	p = W
	goto e
z:
	Z = 0
	goto y
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if q != aN {
		goto B
	}
	if j == 0 {
		goto f
	}
	k = j
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aW&16 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ao == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a0 != 0 {
		goto D
	}
f:
	a1 = 25638380
	a2 = *(*int32)(unsafe.Add(a, _consts[55]))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, _consts[55])) = a3
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	b = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ap, a4, 0, c+8, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = a2
	if b != n {
		goto E
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ba != 10 {
		d = b
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au - 1
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	av = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if av&65280 == 0 {
		d = b
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	d = b
c:
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l1))) = bq
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = ae + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aK == 0 {
		r = af
		goto h
	}
	z = af
	goto s
D:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = Fn11578(m, k, 0, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	v = 0
	Fn10039(m, bh, aw, bj, l1, v, v, v, v)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
B:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto G
	}
H:
	ah = q + 88
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto I
	}
	A = ai
J:
	B = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(B+(aR|A)<<2)))
	if aj == -1 {
		goto K
	}
	C = aj + B
	ak = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ak == e {
		E = C
		goto j
	}
	s = C
	t = ak
L:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aS != A {
		goto g
	}
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al != aT {
		goto g
	}
	aU = Fn28009(m, t+16, e+16, al)
	a = m.M
	if aU == 0 {
		E = s
		goto j
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if am == -1 {
		goto M
	}
	D = am + B
	an = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if an != e {
		s = D
		t = an
		goto L
	}
	E = D
j:
	u = E
k:
	if u == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	k = aV
	goto i
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&4 != 0 {
		k = j
		goto i
	}
	goto H
I:
	aP = Fn11774(m, e)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = aQ
	goto J
K:
	u = 0
	goto k
M:
	u = 0
	goto k
C:
	aX = *(*int32)(unsafe.Add(a, _consts[54]))
	aY = Fn9987(m, aX, 8549593, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq&65280 == 0 {
		d = b
		goto c
	}
	if aq&255 == 10 {
		goto N
	}
	F = b
O:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a9 + 1
	d = F
	goto c
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = ar + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+17)))
	if a8 == 0 {
		d = as
		goto c
	}
	F = as
	goto O
F:
	bp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	Fn9486(m, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = b
	goto c
}
func Fn7266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, P, b, l, Q, j, R, n, S, T, U, o, x, V, W, p int32
	var y, z, X, Y, q, Z, A, aa, ab, ac, ad, ae, B, af, ag, ah int32
	var ai, aj, C, ak, h, r, D, al, E, F, c, k, am, an, ao, d int32
	var s, G, H, ap, I, aq, J, K, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, L, aD, aE, aF, aG, e, aH, f, t, aI, u, aJ int32
	var N, aK, v, w, O int32
	var g int64
	_ = au
	i = 0
	P = m.G0
	b = P - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	if uint32(l-4) <= 4294967292 {
		goto j
	}
	n = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 7 {
		goto k
	}
	if l == 1 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 1 {
		goto l
	}
	x = l0 - -64
	V = Fn9633(m, x, b+24, b+4, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p != 0 {
		goto m
	}
	y = 9
n:
	if p != 0 {
		goto o
	}
	z = 13
p:
	Fn9530(m, y, 2, p, z, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
j:
	Fn9529(m, 1, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	return
k:
	Fn9530(m, 9, 1, 0, 6, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	if 3 <= uint32(B) {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah == 0 {
		goto r
	}
	ai = Fn11261(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		h = i
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	if ak == 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	h = b + 96
g:
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	E = 0
	F = D
	c = al
	k = i
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if am&4 != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = an
	s = ao
	G = k
	H = c + 24
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 0 {
		goto c
	}
	if C != 0 {
		goto w
	}
	aB = Fn11668(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto c
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto x
	}
	aF = Fn11307(m, L, s, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aH == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI != 10 {
		goto z
	}
	if t != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if N&65280 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aK
	w = u
i:
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
c:
	O = F - 1
	if O != 0 {
		E = d
		F = O
		c = H
		k = G
		goto t
	}
	goto b
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = ae
	goto f
e:
	Fn9628(m, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l != 3 {
		goto d
	}
	q = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto B
	}
	aa = Fn9553(m, q, b+76, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9530(m, 9, 3, ac, 0, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	goto e
m:
	y = 11
	goto n
o:
	z = 0
	goto p
B:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	B = A
	goto f
q:
	Fn9538(m, 3, 9091103, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	h = b + 112
	goto g
u:
	d = E
	s = k
	G = k + 1
	H = c + 16
	goto v
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		goto C
	}
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	au = Fn10037(m, b+24, b+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	if aw != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch ax - 2 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	ay = Fn11668(m, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if ay != 0 {
		goto h
	}
	goto c
C:
	if d == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		goto G
	}
	J = 262
H:
	K = J
I:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	if I == 2 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	K = 4
	goto I
G:
	J = 6
	goto H
x:
	aD = Fn11292(m, L, d, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
	goto y
z:
	v = t
	w = f
	goto i
A:
	v = t
	w = f
	goto i
}
func Fn7278(m *base.Module, l0 int32, l1 int32) {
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
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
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
	au = Fn11668(m, l0+48)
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
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if Q != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	if u == 0 {
		goto i
	}
	g = Fn28022(m, u)
	a = m.M
	h = Fn9490(m, g&-8+24)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = 262
	*(*int32)(unsafe.Add(a, _consts[59])) = h
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g+R))) = uint8(az)
y:
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	if S != -1 {
		q = S
		goto d
	}
	v = 0
	T = *(*int32)(unsafe.Add(a, _consts[61]))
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
	W = *(*int32)(unsafe.Add(a, _consts[62]))
	if W != 0 {
		i = W
		goto e
	}
	y = 0
	X = *(*int32)(unsafe.Add(a, _consts[61]))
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
	aM = Fn10036(m, 0, 25553896, b+16, ac, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
N:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aP == 1 {
		goto O
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if aX != 1 {
		goto f
	}
	if c != 0 {
		goto P
	}
	ae = 8645577
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	Fn8929(m, 0, 2, 8924942, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aZ == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < ai {
		goto o
	}
	goto n
p:
	Fn9529(m, 1, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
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
	e = *(*int32)(unsafe.Add(a, _consts[67]))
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
	O = Fn9547(m, f, 2)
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
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	if P == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn9530(m, 6, 2, ar+16, 0, f)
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
	Fn9530(m, 9, 2, 0, 35, f)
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
	Fn9982(m, d)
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
	V = *(*int32)(unsafe.Add(a, _consts[68]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[52]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[69]))
	if c != 0 {
		goto ad
	}
	ad = 0
ae:
	aR = Fn9987(m, aQ, ad, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aT != 1 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = Fn9983(m, aU, 1)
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
	Fn10012(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
af:
	a0 = Fn9983(m, af, 2)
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
func Fn7332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, n, J, i, K, L, o, p, N, q, r, s, t, O, b int32
	var P, Q, R, u, S, v, T, w, d, j, x, e, U, V, W, X int32
	var f, Y, y, Z, g, h, z, A, aa, ab, B, ac, k, c, ad, ae int32
	var af, ag, ah, C, ai, D, aj, ak, al, am, E, an, ao, ap, aq, F int32
	var ar, G, as, at, au, av, H, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	l = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto j
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto k
	}
	o = 1
	p = Fn9547(m, i, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		b = p
		goto g
	}
	q = i
	r = 9
	s = o
	t = 4
l:
	Fn9530(m, r, s, 0, t, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if 6 < uint32(P) {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	u = Fn11331(m, R, b)
	a = m.M
	if u == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(S)+20))
	T = *(*int32)(unsafe.Add(a, _consts[71]))
	if v != 0 {
		goto o
	}
	w = T
p:
	d = w
q:
	if d == 0 {
		goto r
	}
	j = 6
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&64 != 0 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch e {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x&128 == 0 {
		goto v
	}
	f = Fn9490(m, e&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	y = f + 16
	if e != 0 {
		goto w
	}
x:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(Z)
	g = 262
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	z = g
y:
	A = l0 - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto z
	}
	B = Fn11655(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = B
	c = B
A:
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ae - 9 {
	case 0:
		goto B
	default:
	case 6:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	}
b:
	ao = Fn11416(m, b, k, 1, 16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto F
	}
G:
	if c == 0 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	return
j:
	n = 2
	Fn9529(m, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		q = l
		r = 1
		s = l
		t = 0
		goto l
	}
a:
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	b = L
	goto g
m:
	Fn9537(m, 2, 8710239, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
n:
	d = 0
	goto q
o:
	w = v
	goto p
r:
	z = 2
	goto y
s:
	g = j
	h = d
	goto c
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[73])))
	g = j
	h = W
	goto c
t:
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	g = j
	h = U
	goto c
v:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	g = 262
	h = d
	goto c
w:
	base.MemoryCopy(m, y, d+16, e)
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	k = ab
	c = 0
	goto A
d:
	af = Fn8912(m, k+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ah == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	if c == 0 {
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
C:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aG = *(*int64)(unsafe.Add(a, uint32(b+23)))
	if aF^7020094970018554218|(aG^7526748011686490977) != 0 {
		goto b
	}
	goto d
E:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if aC^7811882151316516982|(aD^8031153322870793262)|(aE^31090) != 0 {
		goto b
	}
	goto d
D:
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if az^7091318034731000170|(aA^8386107326048919922)|(aB^104) == 0 {
		goto d
	}
	goto b
B:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if ax^7885636020961960298|(ay^101) == 0 {
		goto d
	}
	goto b
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aq == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ar - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto G
}
func Fn7382(m *base.Module, l0 int32, l1 int32) {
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
	ax = Fn9553(m, l, b+220, I)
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
	Fn9530(m, n, p, 0, q, o)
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
	aC = Fn9044(m, G+16, N&4284, b+168)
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
	Fn9529(m, A, 2)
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
	au = Fn28022(m, k+E)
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
	C = Fn9547(m, j, B)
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
	Fn8929(m, 0, 2, 8518334, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	O = 0
	Fn8929(m, O, 2, 8694325, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aG = Fn11261(m)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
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
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	if R == 0 {
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aJ == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+f)))
	aM = Fn8909(m, aL, 0)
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
	g = Fn28022(m, T)
	a = m.M
	h = Fn9490(m, g&-8+24)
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
	aY = Fn11309(m, aX, b+152)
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
	Fn11322(m, af)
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
	aR = Fn12073(m, aQ, S)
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
	Fn28045(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto D
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = t + a1<<2
	X = W
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn28045(m, a2)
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
	Fn28045(m, ae)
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
	Fn28045(m, a6)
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
	Fn28045(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto t
M:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = w + bb<<2
	ah = ag
O:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn28045(m, bc)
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
	Fn28045(m, ao)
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
	Fn28045(m, bg)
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
func Fn7837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, am, n, L, N, an, w, ao, ap, O, P, aq, b, x, ar, Q int32
	var R, as, S, T, U, V, W, X, at, Y, y, Z, aa, o, g, k int32
	var ab, ac, s, ad, au, ae, af, j, z, A, av, aw, t, ag, ax, ay int32
	var ah, ai, e, az, B, C, aA, aB, aC, aD, D, h, p, E, F, G int32
	var aj, i, u, H, I, v, J, c, d, f, l, aE, aF, aG, q, aH int32
	var ak, aI, r, aJ, al int32
	K = 0
	am = m.G0
	n = am - 256
	m.G0 = n
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-3) <= 4294967293 {
		goto l
	}
	w = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto m
	}
	O = 1
	P = Fn9547(m, w, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if P == 0 {
		S = w
		T = O
		goto n
	}
	b = P
o:
	if L == 1 {
		goto e
	}
	x = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 6 {
		goto p
	}
	Q = 2
	R = Fn9547(m, x, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if R != 0 {
		y = R
		goto f
	}
	S = x
	T = Q
n:
	U = 9
	V = S
	W = T
	X = 4
q:
	Fn9530(m, U, W, 0, X, V)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
r:
	m.G0 = n + 256
	return
a:
	l = d - c
	if l == f {
		goto s
	}
	if c == d {
		goto t
	}
	q = Fn9490(m, l&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ak = q + 16
	if l != 0 {
		goto u
	}
v:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+l))) = uint8(aI)
	r = q
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aJ&64 != 0 {
		goto w
	}
	al = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto r
d:
	c = v
	d = v
	f = J
	goto a
e:
	D = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = D + h
	if h == 0 {
		goto y
	}
	E = 0
z:
	F = E + D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 32 < uint32(G) {
		i = F
		goto g
	}
	if G&59 == 9 {
		goto h
	}
	switch G {
	case 0, 10, 11, 12, 32:
		goto h
	default:
		i = F
	}
g:
	if i == p {
		c = i
		d = p
		f = h
		goto a
	}
	u = p
A:
	H = u - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 32 < uint32(I) {
		c = i
		d = u
		f = h
		goto a
	}
	if I&59 == 9 {
		goto i
	}
	switch I {
	case 0, 10, 11, 12, 32:
		goto i
	default:
		c = i
		d = u
		f = h
		goto a
	}
f:
	Z = 16
	aa = y + Z
	o = b + Z
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = o + g
	ab = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ab == 1 {
		goto B
	}
	Fn7836(m, aa, ab, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if g == 0 {
		e = o
		goto j
	}
	t = o
	ag = g
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n+ax))))
	if ay == 0 {
		e = t
		goto j
	}
	ah = 1
	ai = ag - ah
	if ai != 0 {
		t = t + ah
		ag = ai
		goto C
	}
	e = k
j:
	if e == k {
		goto D
	}
	B = k
E:
	C = B - 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n+aA))))
	if aB == 0 {
		goto F
	}
	if C != e {
		B = C
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	d = e
	f = aC
	goto a
p:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y == 0 {
		goto e
	}
	y = Y
	goto f
l:
	N = 1
	Fn9529(m, N, 2)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		U = N
		V = K
		W = K
		X = 0
		goto q
	}
b:
	return
m:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	b = ap
	goto o
B:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if g == 0 {
		j = o
		goto k
	}
	s = o
	ad = g
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au != ac&255 {
		j = s
		goto k
	}
	ae = 1
	af = ad - ae
	if af != 0 {
		s = s + ae
		ad = af
		goto G
	}
	j = k
k:
	if j == k {
		v = j
		J = g
		goto d
	}
	z = k
H:
	A = z - 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if av != ac&255 {
		c = j
		d = z
		f = g
		goto a
	}
	if A != j {
		z = A
		goto H
	}
	v = j
	J = g
	goto d
D:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	d = e
	f = az
	goto a
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	d = B
	f = aD
	goto a
y:
	i = D
	goto g
I:
	c = p
	d = p
	f = h
	goto a
h:
	aj = E + 1
	if h != aj {
		E = aj
		goto z
	}
	goto I
J:
	v = i
	J = h
	goto d
i:
	if H != i {
		u = H
		goto A
	}
	goto J
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&64 != 0 {
		r = b
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 1
	r = b
	goto c
t:
	aG = *(*int32)(unsafe.Add(a, _consts[71]))
	r = aG
	goto c
u:
	base.MemoryCopy(m, ak, c, l)
	goto v
w:
	al = 6
	goto x
}
func Fn7852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, y, z, ae, o, af, ag, A, B, ah, b, p, C, D, E, ai int32
	var F, G, H, I, J, K, L, aj, N, O, d, P, ak, Q, al, am int32
	var an, ao, e, R, S, ap, c, aq, f, q, r, T, s, ar, U, V int32
	var as, at, k, W, au, av, X, g, Y, aw, Z, ax, aa, t, u, h int32
	var ay, az, l, v, w, ab, i, j, aA, ac, aB, x, aC, aD, ad int32
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto j
	}
	o = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto k
	}
	A = 1
	B = Fn9547(m, o, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if B != 0 {
		b = B
		goto e
	}
	F = o
	G = A
	H = 4
l:
	I = 9
	J = H
	K = F
	L = G
m:
	Fn9530(m, I, L, 0, J, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
b:
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	if R == 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	aq = *(*int32)(unsafe.Add(a, _consts[76]))
	f = R + aq + 16
	if uint32(f) <= uint32(c) {
		goto o
	}
	q = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = q + r
	if r != 0 {
		goto p
	}
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[77]))))
	if at == 0 {
		goto r
	}
	if uint32(c+1) < uint32(f) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y&64 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	if Y&128 != 0 {
		goto u
	}
	Fn9443(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
v:
	if r != 0 {
		goto w
	}
f:
	return
g:
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto c
	}
	if P&128 != 0 {
		goto x
	}
	Fn9443(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b + 16
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[76])) = ao
	e = O
	goto b
A:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		O = N
		goto g
	}
	e = b
	goto b
j:
	z = 1
	Fn9529(m, z, 2)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		I = z
		J = n
		K = n
		L = n
		goto m
	}
a:
	return
e:
	if y == 1 {
		goto B
	}
	p = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto A
	}
	if C == 1 {
		goto C
	}
	D = 2
	E = Fn9547(m, p, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if E != 0 {
		O = E
		goto g
	}
	F = p
	G = D
	H = 5
	goto l
k:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	b = ag
	goto e
B:
	e = b
	goto b
C:
	e = b
	goto b
x:
	Fn28045(m, d)
	a = m.M
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 1
	goto z
n:
	S = 0
	Fn8929(m, S, 2, 8656487, S)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
p:
	s = q
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[77]))) = uint8(U)
	V = s + U
	if uint32(V) < uint32(T) {
		s = V
		goto D
	}
	goto q
h:
	u = t + 1
	if uint32(f) <= uint32(u) {
		v = u
		w = t
		goto i
	}
	h = u
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[77]))))
	if az == 0 {
		goto F
	}
	v = h
	w = h - 1
i:
	ab = aa + c
	i = v - ab
	j = Fn9490(m, i&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if i != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+i))) = uint8(aB)
	*(*int32)(unsafe.Add(a, _consts[75])) = w + 2
	goto v
r:
	aa = 0
	t = c
	goto h
s:
	k = 1
I:
	W = k + c
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[77]))))
	if av == 0 {
		aa = k
		t = W
		goto h
	}
	X = k + 1
	if uint32(c+X) < uint32(f) {
		k = X
		goto I
	}
	goto t
u:
	Fn28045(m, g)
	a = m.M
	goto d
J:
	v = l
	w = l - 1
	goto i
F:
	l = h + 1
	if uint32(l) < uint32(f) {
		h = l
		goto E
	}
	goto J
G:
	base.MemoryCopy(m, ac, ab, i)
	goto H
w:
	x = q
K:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[77]))) = uint8(aD)
	ad = x + 1
	if uint32(ad) < uint32(T) {
		x = ad
		goto K
	}
	goto f
	goto f
}
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aG, b, y, aH, D, aI, aJ, aK, Z, aL, aa, ab, aM, aN, z, q int32
	var A, aO, E, aP, aQ, aR, ac, aS, ad, aT, aU, i, j, ae, af, aV int32
	var aW, F, ag, r, s, d, c, aX, aY, G, ah, ai, aj, aZ, ak, a0 int32
	var H, t, a1, I, J, K, al, am, an, L, ao, N, ap, O, a2, e int32
	var aq, f, P, g, ar, as, at, k, Q, B, a3, l, au, a4, a5, av int32
	var a6, aw, R, S, T, U, ax, a7, V, ay, W, h, u, a8, a9, az int32
	var aA, ba, bb, aB, n, X, C, o, v, bc, aC, bd, be, w, x, bf int32
	var aD, bg, p, aE, aF, bh, Y, bi int32
	aG = m.G0
	b = aG - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aH == 6 {
		z = l1
		q = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	if D&65280 != 0 {
		goto k
	}
	Z = D
l:
	if Z&255 == 6 {
		goto m
	}
	aa = b + 16
	ab = Fn9559(m, aa, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ab != 0 {
		z = aa
		q = ab
		goto e
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aE = b + 16
	aF = l2
n:
	Fn11805(m, aE)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = aF
o:
	if Y == b {
		goto p
	}
h:
	m.G0 = b + 32
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aO == 6 {
		i = l2
		j = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if E&65280 != 0 {
		goto q
	}
	ac = E
r:
	if ac&255 == 6 {
		goto s
	}
	ad = Fn9559(m, b, 2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ad != 0 {
		i = b
		j = ad
		goto f
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	p = b
c:
	if z != b+16 {
		Y = p
		goto o
	}
	aE = z
	aF = p
	goto n
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Z = aK
	goto l
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b + 16
	q = aL
	goto e
a:
	return
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ae == 3 {
		F = 1
		goto i
	}
	if ae != 2 {
		goto t
	}
	F = 0
i:
	ag = 16
	r = j + ag
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = q + ag
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch c {
	case 0:
		C = d
		goto g
	case 1:
		goto u
	default:
	}
	if uint32(s) < uint32(c) {
		goto d
	}
	G = d + s
	if base.B2i32(1023 < uint32(s))&base.B2i32(9 <= uint32(c)) == 0 {
		goto v
	}
	O = 0
	a2 = m.G0
	e = a2 - 1024
	m.G0 = e
	aq = c - 1
	if uint32(G-d) <= uint32(aq) {
		goto w
	}
	f = c + 1
	P = -1024
x:
	g = e + P
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	ar = P + 32
	if ar != 0 {
		P = ar
		goto x
	}
	as = 3
	at = c & as
	if uint32(as) <= uint32(aq) {
		goto y
	}
	S = O
z:
	T = c - S
	U = r + S
	ax = at
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(e+a7<<2))) = T
	V = 1
	ay = ax - V
	if ay != 0 {
		T = T - V
		U = U + V
		ax = ay
		goto A
	}
B:
	W = G - c
	if uint32(W) < uint32(d) {
		goto C
	}
	h = d
D:
	u = 0
E:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+u))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+u))))
	if a8 != a9 {
		goto F
	}
	az = u + 1
	if c != az {
		u = az
		goto E
	}
	n = h
b:
	m.G0 = e + 1024
	X = n
G:
	if X != 0 {
		C = X
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = i
	goto c
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ac = aR
	goto r
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b
	j = aS
	goto f
t:
	af = Fn9551(m, l3, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if af != 2 {
		goto H
	}
	Fn9535(m, 3, 2, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	p = i
	goto c
H:
	F = base.B2i32(af != 0)
	goto i
g:
	o = C - d
	if F != 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = be - o
	x = Fn9490(m, w&-8+24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aD = x + 16
	if w != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aD))) = uint8(bg)
	p = i
	goto c
u:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aY = Fn28008(m, d, aX, s)
	a = m.M
	X = aY
	goto G
v:
	if s-c < 0 {
		goto d
	}
	ah = c - 2
	ai = G - c
	aj = 1
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	ak = c - aj
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(r+ak))))
	H = d
L:
	t = Fn28008(m, H, aZ, ai+aj-H)
	a = m.M
	if t == 0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ak))))
	if a1 == a0 {
		goto M
	}
N:
	ap = t + 1
	if uint32(ap) <= uint32(ai) {
		H = ap
		goto L
	}
	goto d
M:
	I = 0
	if ah == I {
		N = I
		goto j
	}
	J = j + 17
	K = t + 1
	al = ah
O:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if am == an {
		goto P
	}
	N = am - an
j:
	if N == 0 {
		C = t
		goto g
	}
	goto N
P:
	L = 1
	ao = al - L
	if ao != 0 {
		J = J + L
		K = K + L
		al = ao
		goto O
	}
	N = I
	goto j
w:
	n = O
	goto b
y:
	k = c
	Q = O
Q:
	B = r + Q
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(e+a3<<(uint(l)%32)))) = k
	au = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B+au))))
	*(*int32)(unsafe.Add(a, uint32(e+a4<<(uint(l)%32)))) = k - au
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+l))))
	*(*int32)(unsafe.Add(a, uint32(e+a5<<(uint(l)%32)))) = k - l
	av = 3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+av))))
	*(*int32)(unsafe.Add(a, uint32(e+a6<<(uint(l)%32)))) = k - av
	aw = 4
	R = Q + aw
	if c&-4 != R {
		k = k - aw
		Q = R
		goto Q
	}
	if at == 0 {
		goto B
	}
	S = R
	goto z
C:
	n = 0
	goto b
R:
	n = aA
	goto b
F:
	if c == u {
		goto S
	}
	aA = 0
	if h == W {
		n = aA
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	bb = *(*int32)(unsafe.Add(a, uint32(e+ba<<2)))
	aB = h + bb
	if uint32(aB) <= uint32(W) {
		h = aB
		goto D
	}
	goto R
S:
	n = h
	goto b
I:
	v = Fn9490(m, o&-8+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aC = v + 16
	if o != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aC))) = uint8(bd)
	p = i
	goto c
T:
	base.MemoryCopy(m, aC, d, o)
	goto U
J:
	base.MemoryCopy(m, aD, C, w)
	goto K
p:
	Fn11805(m, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8018(m *base.Module, l0 int32) {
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
	aD = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn9443(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
r:
	m.G0 = h + 16
	return
k:
	aE = 25554700
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	I = aF - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = I
	if I != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto l
m:
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9489(m, r, 4080)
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
	Fn9489(m, f, 4088)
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
	Fn11215(m, aw)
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
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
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
	aR = Fn28009(m, k+16, d+16, V)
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
	aT = 25554684
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aU + 1
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	n = 0
	Fn10039(m, Y, Z, aV, b, n, n, n, n)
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
	a0 = 25554684
	a1 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = a1 - 1
	Fn11805(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = ab
	goto c
D:
	aM = Fn11774(m, d)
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
	bb = 25554684
	bc = *(*int32)(unsafe.Add(a, _consts[78]))
	aj = 1
	*(*int32)(unsafe.Add(a, _consts[78])) = bc + aj
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(al)+236))
	D = 0
	Fn10039(m, bd, ak, al, D, aj, b, D, D)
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
	bi = 25554684
	bj = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = bj - 1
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
	Fn11805(m, b)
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
	Fn11804(m, e)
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
	Fn11320(m, aB)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	Fn9487(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8150(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn11261(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	ai = *(*int32)(unsafe.Add(a, _consts[81]))
	aj = Fn9574(m, b - -64, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[81]))
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9657(m, al, am, 8435234, 7, 9357320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	ap = Fn9977(m, ao, 8847624)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	ar = *(*int32)(unsafe.Add(a, _consts[81]))
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, _consts[52]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	Fn9650(m, ar, as, au, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[81]))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9654(m, aw, ax, 8806039, 7, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn11308(m, s, b - -64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8448339
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9260379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8847624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9260179
	aB = *(*int32)(unsafe.Add(a, _consts[83]))
	t = Fn10008(m, aB, 0, 8558726, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Fn9651(m, aD, t, 8515749, 6, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn11805(m, b+32)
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
	Fn9655(m, aG, u, 8448339, 4, aH)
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
	Fn9530(m, w, h, 0, h, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
e:
	k = 1
	Fn9529(m, k, k)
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
	D = Fn9553(m, d, c+12, 1)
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
	Fn9652(m, B, o, 8448339, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
h:
	q = Fn11261(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	J = Fn9574(m, b - -64, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9657(m, L, N, 8435234, 7, 9357320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	Q = Fn9977(m, P, 8892590)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	Fn9650(m, S, T, V, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9654(m, X, Y, 8806039, 7, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn11308(m, q, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8448339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9260379
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8892590
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9260179
	ac = *(*int32)(unsafe.Add(a, _consts[83]))
	r = Fn10008(m, ac, 0, 8558726, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn9651(m, ae, r, 8515749, 6, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn8490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, D, E, F, G, H, I, b, J, r, K, L, p, u, N int32
	var O, P, v, Q, w, R, x, y, q, S, T, z, s, t, A, k int32
	var l, U, B, V, W, d, X, Y, Z, aa, e, ab, ac, ad, ae, f int32
	var af, ag, ah, ai, n, aj, ak, g, al, am, an, o, ao, ap, h, aq int32
	var ar, as, i, at, au, av, j int32
	var aw, ax, ay, az, aA int64
	_ = L
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	E = Fn9565(m, D, 8623239, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, _consts[84]))
	b = Fn11510(m, H, 8395300, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	r = 2
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 0 {
		j = r
		goto c
	}
	L = 25638472
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = 0
	N = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if N&4 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[86]))
	R = *(*int32)(unsafe.Add(a, _consts[87]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(R|p)<<2)))
	if x == -1 {
		s = u
		goto d
	}
	y = x
i:
	q = y + w
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if S != p {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if T != 0 {
		goto f
	}
	t = q
g:
	if t == 0 {
		j = r
		goto c
	}
	switch l2 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = Fn28022(m, A)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	B = l + 16
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(V)
b:
	j = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
e:
	m.G0 = c + 16
	return
a:
	return
d:
	t = s
	goto g
h:
	O = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(p) < uint32(O) {
		goto o
	}
p:
	t = 0
	goto g
o:
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	v = P + p<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q != 0 {
		s = v
		goto d
	}
	goto p
q:
	s = u
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != -1 {
		y = z
		goto i
	}
	goto q
l:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	switch W {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	default:
		j = r
		goto c
	}
k:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(ax)
	j = 4
	goto c
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(aw)
	j = 4
	goto c
m:
	base.MemoryCopy(m, B, A, k)
	goto n
y:
	i = Fn9465(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+25)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aA = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	av = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(av)
	goto b
x:
	h = Fn9465(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	az = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = az
	as = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(as)
	goto b
w:
	o = Fn9465(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 7234316338219869540
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto b
v:
	g = Fn9465(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ay = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	an = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(an)
	goto b
u:
	n = Fn9465(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 7234298806164024681
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
t:
	f = Fn9464(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ah = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(f)+19)) = ai
	goto b
s:
	e = Fn9464(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ad = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, _consts[98])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(ae)
	goto b
r:
	d = Fn9464(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Z = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aa)
	goto b
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, s, e, av, f, aw, ax, ay, t, E, az, u, c, g, aA, F int32
	var G, H, h, aB, I, v, w, J, aC, x, K, L, aD, N, O, aE int32
	var P, b, aF, y, aG, j, Q, aH, aI, aJ, aK, k, R, aL, S, aM int32
	var z, T, U, V, W, X, Y, aN, l, Z, aO, aP, aa, n, aQ, A int32
	var o, ab, B, ac, ad, aR, C, aS, aT, ae, af, aU, aV, p, ag, ah int32
	var ai, q, aj, ak, aW, aX, aY, al, d, aZ, a0, a1, am, a2, a3, a4 int32
	var an, r, a5, ao, a6, a7, i, ap, aq, ar, as, at, au, a8 int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = 5
	e = D + l2<<(uint(s)%32)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	f = D + l1<<(uint(s)%32)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	ax = av & (aw | 254)
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = (f - ay) >> (uint(s) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 <= E {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	P = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if P != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = E
l:
	c = az + u*36
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != g {
		goto m
	}
	G = 24
n:
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == l2 {
		goto c
	}
	if l2 == g {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB != l2 {
		x = 1
		goto d
	}
	I = 28
	if l1 == h {
		v = I
		w = 32
		goto e
	}
	if l1 != g {
		goto c
	}
	v = I
	w = 24
e:
	J = c + v
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(w+c))) = aC
	*(*int32)(unsafe.Add(a, uint32(J))) = -1
c:
	x = 0
d:
	if l1 == h {
		goto p
	}
	K = h
q:
	if l1 == g {
		goto r
	}
	L = g
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 == aD {
		goto t
	}
u:
	if x != 0 {
		goto v
	}
w:
	if 0 <= H {
		u = H
		goto l
	}
	goto i
m:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA == t {
		goto x
	}
	F = 32
y:
	G = F
	goto n
x:
	F = 28
	goto y
o:
	if l1 != h {
		x = 0
		goto d
	}
	v = 24
	w = 32
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	K = l2
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	L = l2
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	goto u
v:
	if l2 == L {
		goto z
	}
	N = 28
A:
	if l2 == K {
		goto B
	}
	O = N
C:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+O))) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	goto w
z:
	N = 24
	goto A
B:
	O = 32
	goto C
j:
	b = P
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aF < 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(Q+aH*56)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = aI
	T = Q
	U = aJ
F:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if z == 0 {
		p = V
		goto f
	}
	W = z
	X = T
	Y = V
G:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = 0
	Z = W
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l+aN)))
	if l2 == aO {
		goto I
	}
	aa = Z - 1
	if aa != 0 {
		l = l + 4
		Z = aa
		goto H
	}
	n = 0
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = 0
	o = A
	ab = A
	B = A
K:
	ac = o + aQ
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == l2 {
		goto a
	}
	if l1 != ad {
		ae = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = l2
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = aR + o
	if B&1 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
a:
	ae = 1
L:
	af = ab + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(X+aU*56)+20))
	if uint32(af) < uint32(aV) {
		o = o + 4
		ab = af
		B = ae
		goto K
	}
	p = Y
f:
	if l3 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = 24
	ai = *(*int32)(unsafe.Add(a, uint32(ag+l2*ah)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = ag + q*ah
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai&(ak^-1) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | ak
	aW = m.G0
	m.G0 = aW - 32
	aX = m.G0
	if aX < 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(aY+q<<5)+20))
	if al != 0 {
		goto O
	}
P:
	a8 = m.G0
	m.G0 = a8 + 32
g:
	if p != 0 {
		b = p
		goto D
	}
	goto k
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = 0
	R = j
R:
	aL = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	if aL == t {
		goto S
	}
	S = R - 1
	if S != 0 {
		k = k + 4
		R = S
		goto R
	}
	W = j
	X = y
	Y = 0
	goto G
E:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = *(*int32)(unsafe.Add(a, uint32(y+aG*56)+20))
	if j != 0 {
		goto Q
	}
	p = 0
	goto f
S:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = j
	T = y
	U = aM + k
	goto F
I:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = aP + l
	goto J
M:
	if n == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
		*(*int32)(unsafe.Add(a, uint32(C))) = aT
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto a
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	d = al
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ < 0 {
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aq = 24
	ar = *(*int32)(unsafe.Add(a, uint32(ap+q*aq)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+44))
	at = ap + as*aq
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if ar&(au^-1) != 0 {
		goto V
	}
W:
	if i != 0 {
		d = i
		goto T
	}
	goto P
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	an = am
	r = 0
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(r+a4)))
	if a5 == q {
		goto Z
	}
	ao = an - 1
	if ao != 0 {
		an = ao
		r = r + 4
		goto Y
	}
	i = 0
	goto b
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	am = *(*int32)(unsafe.Add(a, uint32(a0+a1*56)+20))
	if am != 0 {
		goto X
	}
	i = 0
	goto b
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+r)))
	i = a7
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(at))) = ar | au
	Fn9435(m, l0, as)
	a = m.M
	goto W
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, S, T, b, U, v, c, w, V, W, l, X, Y, n, Z, o int32
	var aa, ab, e, x, y, ac, ad, z, h, ae, A, af, f, p, ag, ah int32
	var q, ai, aj, B, C, D, ak, i, g, E, r, F, G, s, d, al int32
	var H, j, I, am, an, ao, J, ap, K, t, aq, ar, as, L, at, au int32
	var av, aw, k, N, O, u, P, Q, ax int32
	_ = S
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	S = Fn9574(m, l0, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	if l4 != 0 {
		goto i
	}
	v = l2
j:
	if l2 != 0 {
		goto k
	}
	c = v
l:
	w = b + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V == 2 {
		goto m
	}
	base.MemoryCopy(m, w, l1, int32(92))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao | 4194304
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 7390 {
		goto n
	}
	K = J
o:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 7390
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aq&64 == 0 {
		goto p
	}
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
b:
	return
a:
	return
i:
	v = U
	goto j
k:
	c = l2
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	if c == P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q | 1
	if l4 == 0 {
		goto b
	}
	if Q&16 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l4
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if O == 0 {
		u = k
		goto e
	}
	base.MemoryFill(m, k, int32(0), O)
	u = k
	goto e
c:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	au = Fn9490(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = au
	N = aw | 67108864
	goto g
m:
	base.MemoryCopy(m, w, l1, int32(156))
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W&-4194433 | 4194304
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if X&64 == 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n != 0 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if o&1 != 0 {
		goto v
	}
	e = o
w:
	if l5 == 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if z == 0 {
		goto y
	}
	if e != 0 {
		f = e
		goto d
	}
	h = Fn11286(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if A&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = h
	f = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p&1 != 0 {
		goto A
	}
	q = p
B:
	if q != 0 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B&4194304 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != c {
		goto D
	}
	D = 0
E:
	if D != 0 {
		goto c
	}
	if c != C {
		goto F
	}
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = (ak + 7) & -8
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(i) <= uint32(E-r) {
		goto H
	}
	F = i + 16
	G = E - g
	if uint32(G) < uint32(F) {
		goto I
	}
	s = G
J:
	d = Fn9490(m, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[102])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + d
	H = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = H + i
	j = H
K:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if I&1 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = j
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = j
	N = an & -67108865
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto u
v:
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	e = ab
	goto w
x:
	if e != 0 {
		y = e
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x != 0 {
		y = x
		goto h
	}
	f = 0
	goto d
h:
	ac = Fn11286(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
	goto d
z:
	af = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(af+A))) = h
	f = h
	goto d
A:
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+p)))
	q = ah
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ai != c {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aj&4 == 0 {
		u = q
		goto e
	}
	goto c
D:
	D = B & 128
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = r + i
	j = r
	goto K
I:
	s = F
	goto J
L:
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(am+I))) = j
	goto M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	K = ap
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	goto q
}
func Fn9892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, B, V, W, l, C, d, c, p, f, q, r, X, Y, D, Z int32
	var E, b, F, aa, ab, G, g, h, s, H, I, J, t, ac, K, ad int32
	var ae, i, u, v, af, ag, L, ah, N, j, ai, aj, k, w, x, ak int32
	var al, O, am, P, e, an, ao, ap, aq, ar, Q, R, as, at, n, au int32
	var av, aw, y, z, S, ax, o, T, A int32
	var ay int64
	_ = U
	U = 25637616
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	if B <= 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	W = *(*int32)(unsafe.Add(a, _consts[105]))
	l = V + W*(B-1)
i:
	if l == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(l) < uint32(C) {
		A = l0
		goto b
	}
	d = l0
	c = l
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch p - 159 {
	case 0:
		goto l
	case 1, 2:
		goto m
	case 3:
		goto n
	default:
	}
	if p == 62 {
		A = d
		goto b
	}
m:
	if 2 <= d {
		goto o
	}
	return 1
h:
	l = 0
	goto i
j:
	return 1
b:
	return base.B2i32(A == 0)
p:
	A = o
	goto b
c:
	T = c - 12
	if uint32(C) <= uint32(T) {
		d = o
		c = T
		goto k
	}
	goto p
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	o = d
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	goto d
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as != 6 {
		y = R
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[106]))
	n = m.T0[at].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av&64 == 0 {
		y = n
		goto g
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(aw)
	y = n
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	z = Q + h<<4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	S = h
	goto e
q:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+124))
	Q = ar
	goto f
o:
	if p != 0 {
		goto r
	}
s:
	o = d - 1
	goto c
l:
	i = *(*int32)(unsafe.Add(a, _consts[107]))
	u = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = u + 1
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(u) < uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = v << 2
	ag = *(*int32)(unsafe.Add(a, uint32(i)+68))
	L = Fn9491(m, ag, v*112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = L
	N = L
u:
	j = N + u*28
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 671
	ai = *(*int32)(unsafe.Add(a, _consts[109]))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ai
	o = d
	goto c
n:
	f = *(*int32)(unsafe.Add(a, _consts[107]))
	q = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q + 1
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(q) < uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = r << 2
	Y = *(*int32)(unsafe.Add(a, uint32(f)+68))
	D = Fn9491(m, Y, r*112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = D
	E = D
w:
	b = E + q*28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33554594
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	aa = *(*int32)(unsafe.Add(a, _consts[109]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if l1 == F {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(G)
	if G == 1 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = ae
	goto e
v:
	X = *(*int32)(unsafe.Add(a, uint32(f)+68))
	E = X
	goto w
a:
	return 0
x:
	g = *(*int32)(unsafe.Add(a, _consts[107]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+116))
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = h + 1
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(h) < uint32(s) {
		goto q
	}
	H = s
	I = s << 4
y:
	J = I + 256
	t = H + 16
	if uint32(t) <= uint32(h) {
		H = t
		I = J
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = t
	ac = *(*int32)(unsafe.Add(a, uint32(g)+124))
	K = Fn9491(m, ac, J)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = K
	Q = K
	goto f
t:
	af = *(*int32)(unsafe.Add(a, uint32(i)+68))
	N = af
	goto u
r:
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	w = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = w + 1
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(w) < uint32(x) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = x << 2
	al = *(*int32)(unsafe.Add(a, uint32(k)+68))
	O = Fn9491(m, al, x*112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = O
	P = O
A:
	e = P + w*28
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 8589934591
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(ap)
	goto s
z:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+68))
	P = ak
	goto A
}
func Fn10001(m *base.Module, l0 int32, l1 int32) {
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
	as = *(*int32)(unsafe.Add(a, _consts[111]))
	at = Fn11751(m, l1, c, as)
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
	aV = Fn11745(m, l1, z, 0)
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
	aY = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(ae)+19)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aZ
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	ag = d + 16
	A = Fn28022(m, ag)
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
	Fn9443(m, d)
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
	aL = Fn11745(m, l1, w, 0)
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
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(Y)+20)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, _consts[115]))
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
	ax = Fn11745(m, l1, l, 0)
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
	bd = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(G)+21)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[117]))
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
	aG = Fn11745(m, l1, t, 0)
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
	a1 = Fn11745(m, l1, e, 0)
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
	a5 = Fn11745(m, l1, B, 0)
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
func Fn10305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, l, t, u, Q, h, k, v, w, x, y, c, n, z, R, S int32
	var T, e, U, A, o, V, W, X, p, Y, Z, B, aa, C, ab, ac int32
	var ad, ae, af, f, ag, ah, ai, aj, ak, D, al, am, b, i, an, ao int32
	var ap, aq, ar, E, F, as, d, at, au, av, G, aw, H, ax, ay, I int32
	var az, j, aA, aB, aC, J, g, aD, aE, aF, K, aG, aH, q, aI, aJ int32
	var r, L, aK, aL, aM, aN, s, aO, N, aP, O, aQ, aR, aS int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + P
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 12 {
		goto j
	}
	h = l
	k = t
k:
	v = k & 255
	if v == 7 {
		goto l
	}
	if v == 10 {
		goto m
	}
	c = h
	n = k
n:
	z = n & 255
	if z != 8 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + A
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch V {
	case 0:
		goto p
	default:
		p = o
	case 10:
		goto q
	}
g:
	Fn10293(m, e, 0, p, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	Fn11600(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aO == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aP - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aS + 56
j:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	h = u
	k = Q
	goto k
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(an) < 2 {
		goto i
	}
	ao = Fn11286(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aq&64 != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar - 1
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = l0 + E
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if as != 0 {
		j = F
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = av
s:
	Fn10105(m, G, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = 25638056
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		j = H
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		j = H
		goto e
	}
	Fn11322(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
l:
	b = h
	goto d
m:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		b = x
		goto d
	}
	c = x
	n = y
	goto n
t:
	if uint32(n&255) <= 2 {
		goto u
	}
	Fn10294(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
o:
	if z != 6 {
		goto t
	}
	Fn10303(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto b
a:
	return 0
q:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	p = X + 8
	goto g
p:
	Fn10105(m, A, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 25638056
	goto g
u:
	if k&255 != 10 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ab == 0 {
		goto f
	}
	ac = Fn10102(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
f:
	f = Fn11261(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ah != 2 {
		b = c
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ak - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		b = c
		goto d
	}
	Fn11322(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aB == 10 {
		goto v
	}
	J = j
w:
	g = Fn11308(m, aA, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aF != 0 {
		goto y
	}
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aJ
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if L&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	goto b
r:
	G = E
	goto s
v:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aC + 8
	goto w
x:
	Fn10094(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
	goto z
}
func Fn10367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, V, n, v, w, W, o, h, x, y, z, A, f, c, X int32
	var B, Y, Z, aa, ab, C, d, D, ac, ad, ae, b, af, ag, ah, ai int32
	var aj, E, ak, F, G, al, am, H, an, g, ao, i, ap, j, I, J int32
	var aq, ar, e, as, p, K, at, au, k, av, aw, ax, ay, l, az, q int32
	var aA, aB, r, L, aC, aD, aE, s, aF, N, aG, O, aH, aI, aJ, aK int32
	var t, aL, P, aM, Q, aN, aO, aP, aQ, aR, u, aS, R, aT, S, aU int32
	var aV, aW, aX int32
	_ = ax
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + V
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 12 {
		goto l
	}
	o = v
	h = n
m:
	x = o & 255
	if x != 7 {
		goto n
	}
	f = h
o:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(X) < 2 {
		goto p
	}
	B = Fn11286(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		g = B
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ab
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10365(m, g, l0+ao, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if I&6 != 0 {
		goto q
	}
	switch I - 1 {
	case 0:
		goto r
	default:
		e = 0
	case 7:
		goto s
	}
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	K = p + 8
	at = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if at == 0 {
		k = K
		goto g
	}
	Fn10354(m, p, e, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = K
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aB
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if L&65280 == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aG - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aT - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = m.G0
	m.G0 = aX + 32
	return aW + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	o = W
	h = w
	goto m
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aJ&6 == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aL == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aM - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 1
	goto b
j:
	D = C & 255
	if D == 8 {
		goto u
	}
	if uint32(D) <= 2 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + F
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if al != 0 {
		goto w
	}
	Fn10105(m, F, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = 25638056
x:
	Fn10362(m, d, H, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
n:
	if x != 10 {
		C = o
		d = h
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A != 7 {
		C = A
		d = z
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
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10361(m, ac, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
v:
	b = Fn11261(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ag != 2 {
		g = b
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
w:
	H = G
	goto x
q:
	e = l0 + j
	goto d
s:
	J = l0 + j
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aq != 0 {
		e = J
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = 25638056
	goto d
r:
	e = j
	goto d
g:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[118])))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = k
	goto t
}
func Fn10532(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10548(m, h)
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
	Fn11804(m, au)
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
	k = Fn9465(m)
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
	Fn11804(m, T)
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
	Fn9486(m, g)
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
	aD = Fn11310(m, aC, f, b)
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
	az = Fn11293(m, ax, ay, b)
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
	Fn11872(m, 2, 9243495, e)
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
	Fn11652(m, c)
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
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn11805(m, b)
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
		E = 25643204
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
	Fn11804(m, ah)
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
	Fn11653(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	goto f
u:
	Fn11653(m, c)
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
func Fn10564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, d, ai, e, aj, o, r, E, F, G, j, h, ak, H, al, am int32
	var an, ao, c, I, f, s, p, ap, t, u, i, J, v, K, w, L int32
	var x, N, O, P, y, aq, Q, z, R, S, q, ar, g, as, at, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC, T, aD, aE, aF, l, aG, aH int32
	var aI, U, aJ, aK, aL, aM, V, A, aN, aO, W, B, X, Y, aP, Z int32
	var aa, aQ, aR, ab, aS, aT, aU, n, ac, aV, aW, aX, C, aY, ad, aZ int32
	var ae, a0, a1, a2 int32
	var b, af, D, ag float64
	_, _, _ = at, aG, aV
	ah = m.G0
	d = ah - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aj
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if r != 7 {
		goto m
	}
	j = o
n:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ak) < 2 {
		goto o
	}
	H = Fn11286(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if am&64 != 0 {
		c = H
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an - 1
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	c = ao
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 6 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < s {
		l = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s <= 47 {
		goto q
	}
r:
	t = f + 16
	u = d + 12
	i = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(J == 45)
	K = t + v
	w = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(w == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = i
		goto c
	}
	L = p - v
	if 10 < L {
		g = i
		goto c
	}
	if base.B2i32(L == 10)&base.B2i32(51 <= w) != 0 {
		g = i
		goto c
	}
	x = w - 48
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	if J == 45 {
		goto s
	}
	N = 1
t:
	if p != N {
		goto u
	}
	q = x
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar == 45 {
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
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = Fn11319(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aY == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn11804(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return a2 + 28
i:
	aV = Fn11319(m, c, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ac = n
	goto i
j:
	if A == 0 {
		goto y
	}
	W = V
	B = A
z:
	X = B & 255
	if X != 8 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	m.T0[aT].(func(*base.Module, int32, int32))(m, ab, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
m:
	if r != 10 {
		V = o
		A = r
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G != 7 {
		V = F
		A = G
		goto j
	}
	j = F
	goto n
o:
	c = h
	goto g
a:
	return 0
B:
	Fn10560(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	Fn11872(m, 2, 9243495, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	n = aL
	goto e
D:
	n = 1
	goto e
E:
	n = 0
	goto e
d:
	aG = Fn11316(m, c, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
F:
	aF = *(*int32)(unsafe.Add(a, _consts[71]))
	l = aF
	goto d
G:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 == 0 {
		goto H
	}
I:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto J
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto K
	}
	k = base.I32_trunc_sat_f64_s(b)
k:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(k)) != 0 {
		goto f
	}
	Fn11652(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&64 != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	Fn11322(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
L:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	n = av
	goto e
p:
	switch I - 1 {
	case 0:
		goto F
	case 1:
		goto E
	case 2:
		goto D
	case 3:
		goto L
	case 4:
		goto G
	default:
		goto B
	case 8:
		goto C
	}
q:
	if s != 45 {
		l = f
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ap-58)&255) < 246 {
		l = f
		goto d
	}
	goto r
s:
	N = 2
	goto t
u:
	O = v ^ -1 + p
	P = x
	y = K + 1
M:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = (aq - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto c
	}
	z = P*10 + Q
	*(*int32)(unsafe.Add(a, uint32(u))) = z
	R = 1
	S = O - R
	if S != 0 {
		O = S
		P = z
		y = y + R
		goto M
	}
	q = z
	goto v
w:
	if q-1 < 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - q
	goto x
H:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	goto I
J:
	Fn11653(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = 0
	goto k
K:
	Fn11653(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	af = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), af)), b)
	if base.F64_lt(D, float64(0)) != 0 {
		goto N
	}
	ag = D
O:
	k = base.I32_trunc_sat_f64_u(ag)
	goto k
N:
	ag = base.F64_add(base.F64_ceil(D), af)
	goto O
l:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	if aE == 0 {
		ac = k
		goto i
	}
	goto b
y:
	Fn10099(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	W = 25638056
	B = aO
	goto z
A:
	if X == 6 {
		goto P
	}
	Z = B & 255
	if 3 <= uint32(Z) {
		goto Q
	}
	if Z != 2 {
		goto b
	}
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
P:
	Y = 0
	Fn11878(m, Y, 8508176, Y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
Q:
	aa = 0
	Fn11878(m, aa, 8840908, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10565(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn11286(m, h)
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
	aq = Fn11319(m, b, ap)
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
	aY = Fn11319(m, b, ab)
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
	Fn10560(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
d:
	aM = Fn11316(m, b, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	Fn10101(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[71]))
	l = aL
	goto d
F:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	Fn11872(m, 2, 9243495, d)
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
	aD = *(*int32)(unsafe.Add(a, _consts[71]))
	aE = Fn11316(m, b, aD)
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
	Fn11652(m, c)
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
	Fn11322(m, b)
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
	Fn11653(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 0
	goto j
N:
	Fn11653(m, c)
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
	Fn10099(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = 25638056
	goto z
A:
	Fn10101(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = 25638056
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
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
T:
	Y = 0
	Fn11878(m, Y, 8508176, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
U:
	Z = 0
	Fn11878(m, Z, 8840908, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10721(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11804(m, B)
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
	aE = Fn28009(m, l+16, i+16, U)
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
	Fn10071(m, d, 8405036)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
A:
	N = *(*int32)(unsafe.Add(a, _consts[55]))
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
	as = Fn11551(m, ar, s)
	a = m.M
	t = as
j:
	if t != 0 {
		goto a
	}
	goto B
F:
	an = Fn10033(m)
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
	Fn10069(m, d)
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
	Q = Fn11286(m, g)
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
	Fn9486(m, o)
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
func Fn11050(m *base.Module, l0 int32, l1 int32) int32 {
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
	aj = *(*int32)(unsafe.Add(a, _consts[119]))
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
	A = 25643192
u:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(z+an<<2)))
	if ao != 3 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[120]))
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
	Fn11804(m, ax)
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
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	aH = 25493620
	aI = *(*int32)(unsafe.Add(a, _consts[121]))
	F = aI - 1
	*(*int32)(unsafe.Add(a, _consts[121])) = F
	if F == 0 {
		goto x
	}
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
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
	Fn10105(m, d, l0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = 25638056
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
	Fn10105(m, e, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 25638056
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
	Fn11804(m, aa)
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
	Fn11804(m, ag)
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
	ak = *(*int32)(unsafe.Add(a, _consts[101]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+p)))
	z = al
	goto s
t:
	A = 25643196
	goto u
v:
	Fn10079(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[121])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
z:
	Fn10114(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn11672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn11640(m, b, e+15)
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
	Fn11659(m, 8389068, b, c)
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
	f = Fn9490(m, j&-8+24)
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
	Fn9443(m, aE)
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
	Fn9443(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32((U|V)&255<<2)+uint32(_consts[73])))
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
	ao = Fn11640(m, c, e+14)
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
	Fn11659(m, 8389068, b, c)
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
	Fn11805(m, l0)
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
func Fn12021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, C, p, q, r, D, j, d, E, F, s, G, t, u, H int32
	var e, I, J, b, v, K, L, k, N, O, l, n, w, h, P, Q int32
	var R, x, S, y, T, U, z, V, W, g, A, o, i int32
	var f int64
	_, _ = U, W
	B = m.G0
	c = B - 176
	m.G0 = c
	if l0 < 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if C <= l0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if p == 0 {
		goto h
	}
	q = p + l0*20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= r {
		j = r
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if D != 1 {
		j = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8
	j = -1
c:
	d = j
a:
	if d < 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	if d < E {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = 57
	i = -1
b:
	m.G0 = c + 176
	return i
f:
	d = l0
	goto a
g:
	d = l0
	goto a
h:
	d = l0
	goto a
i:
	i = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = m.Gophper.Sock_name(m, d, int32(1), c+16, int32(159), c+12)
	a = m.M
	if t != 0 {
		goto m
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(u)
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = m.G0
	b = J - 96
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	if I == 3 {
		goto n
	}
	k = Fn28028(m, e, 58)
	a = m.M
	if k == 0 {
		goto o
	}
	O = Fn27994(m, k+1)
	a = m.M
	l = k - e
	n = O
p:
	w = 47
	if uint32(w) <= uint32(l) {
		goto q
	}
	h = l
r:
	if h != 0 {
		goto s
	}
t:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 91 {
		goto u
	}
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(z)
	V = Fn1800(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(V)
	W = Fn27834(m, z, b, b+48|4)
	a = m.M
	g = 16
d:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(g) < uint32(A) {
		goto v
	}
	o = A
w:
	if o != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
e:
	m.G0 = b + 96
	i = u
	goto b
j:
	F = *(*int32)(unsafe.Add(a, _consts[126]))
	s = F + d*12
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if G != 0 {
		goto l
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, _consts[9])) = t
	i = -1
	goto b
n:
	v = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(v)
	K = Fn28026(m, b+48|2, e, 107)
	a = m.M
	L = Fn28022(m, K)
	a = m.M
	g = L + v
	goto d
o:
	N = Fn28022(m, e)
	a = m.M
	l = N
	n = 0
	goto p
q:
	h = w
	goto r
s:
	base.MemoryCopy(m, b, e, h)
	goto t
u:
	R = Fn28022(m, b)
	a = m.M
	x = 1
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R+b-x))) = uint8(S)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(y)
	T = Fn1800(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(T)
	U = Fn27834(m, y, b|x, b+48|8)
	a = m.M
	g = 32
	goto d
v:
	o = g
	goto w
x:
	base.MemoryCopy(m, l1, b+48, o)
	goto y
}
func Fn12426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, ah, j, q, C, k, r, h, ai, s, t, D, E, e, F int32
	var l, aj, ak, b, i, G, u, H, al, am, I, an, J, K, L, N int32
	var v, O, w, ao, P, ap, Q, R, S, T, U, aq, ar, x, as, V int32
	var at, W, X, Y, Z, aa, au, av, aw, d, ab, ax, ac, n, y, ay int32
	var z, ad, o, ae, az, f, aA, af, aB, p, A, aC, ag, aD, B, aE int32
	var aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	_ = ai
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	e = 0
g:
	if uint32(g) <= uint32(e) {
		b = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if F == 0 {
		b = e
		goto a
	}
	l = F + e*20
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != c {
		b = e
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aH
	return
b:
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(i) < uint32(g+1) {
		goto h
	}
	d = g
i:
	if uint32(d) <= uint32(b) {
		goto d
	}
	ab = 1
	if (d-b)&ab != 0 {
		goto j
	}
	z = d
k:
	if b+ab == d {
		goto d
	}
	ad = 20
	o = z*ad - ad
	ae = z
l:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = az + o
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = aA
	aK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f+28))) = aK
	af = 20
	aL = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f+af))) = aL
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = aB + o
	A = p - af
	aM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aM
	aC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aC
	aN = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aN
	ag = ae - 2
	if uint32(b) < uint32(ag) {
		o = o - 40
		ae = ag
		goto l
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = aD + b*20
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aE
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(B))) = aP
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aF + 1
	goto b
e:
	b = -1
	goto a
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = 1
	q = g
m:
	C = 1
	k = int32(uint32(q-j)>>(uint(C)%32)) + j
	r = k - C
	h = *(*int32)(unsafe.Add(a, uint32(ah+r*20)))
	ai = base.B2i32(uint32(h) < uint32(c))
	if c == h {
		goto n
	}
	if uint32(h) < uint32(c) {
		goto o
	}
	s = j
p:
	if uint32(c) < uint32(h) {
		goto q
	}
	t = q
r:
	if uint32(s) <= uint32(t) {
		j = s
		q = t
		goto m
	}
n:
	if uint32(h) < uint32(c) {
		goto s
	}
	D = r
t:
	if k != 0 {
		goto u
	}
	E = 0
v:
	e = E
	goto g
o:
	s = k + 1
	goto p
q:
	t = r
	goto r
s:
	D = k
	goto t
u:
	E = D
	goto v
h:
	if i <= 0 {
		goto w
	}
	if 107374182 < uint32(i) {
		goto x
	}
	G = 1
	u = int32(uint32(i+G)>>(uint(G)%32)) + i
y:
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	am = *(*int32)(unsafe.Add(a, _consts[127]))
	I = m.T0[am].(func(*base.Module, int32, int32) int32)(m, al, u*20)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if I != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	J = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = J
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if L == K {
		goto A
	}
	Y = L
	Z = H
	aa = 500
B:
	au = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	Fn12269(m, Y, Z, au, 1, l0+384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = I
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = aw
	goto i
A:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if as == -554844497 {
		goto C
	}
D:
	at = *(*int32)(unsafe.Add(a, uint32(x)+88))
	W = 0
	X = at
E:
	Y = W
	Z = X
	aa = 4
	goto B
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	N = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = N
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	O = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if O != 0 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if ao == -554844497 {
		goto G
	}
H:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+88))
	Q = 0
	R = ap
I:
	S = Q
	T = R
	U = 4
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	Fn12269(m, S, T, aq, 1, l0+384)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	return
w:
	u = 4
	goto y
c:
	return
F:
	S = O
	T = v
	U = 500
	goto J
G:
	P = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if P != 0 {
		Q = P
		R = v
		goto I
	}
	goto H
C:
	V = *(*int32)(unsafe.Add(a, uint32(x)+124))
	if V != 0 {
		W = V
		X = H
		goto E
	}
	goto D
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ac = 20
	n = ax + d*ac
	y = n - ac
	ay = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ay
	aI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aJ
	z = d - 1
	goto k
}
func Fn13259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13235(m, aw, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ay, c)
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
	Fn13234(m, l0, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	Fn13262(m, l0, 1)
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
	Fn13234(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn13262(m, l0, 1)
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
func Fn13825(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, W, v, X, w, n, x, y, Y, b, z, i, e, Z, A, aa int32
	var B, ab, ac, C, ad, ae, g, af, D, ag, ah, E, q, ai, F, h int32
	var G, r, aj, H, j, I, ak, al, am, J, an, ao, ap, K, o, L int32
	var aq, N, O, P, ar, as, at, au, av, aw, ax, ay, az, c, f, k int32
	var aA, aB, s, t, aC, aD, aE, aF, aG, aH, Q, aI, R, p, aJ, aK int32
	var l, S, T, aL, aM, aN, U, d, u, aO int32
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(X) <= uint32(v) {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	w = l0 + 60
	n = w + v*28
	x = n + 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y != 0 {
		goto h
	}
	O = n
	P = x
i:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1910, 8553062)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = O
	f = -2
	k = P
c:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aA == 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB&2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = Fn15905(m, s, 8980751, 1943)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
l:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = t
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	p = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+984)) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if p != aJ {
		d = f
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK&16 == 0 {
		d = f
		goto b
	}
	if p != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = 0
	u = f
e:
	aO = m.G0
	m.G0 = aO + 32
	return u
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = d
	goto e
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if av&8 != 0 {
		c = b
		f = 0
		k = e
		goto c
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1904, 8553062)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn15028(m, 2, ay, 8805076, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = b
	f = -2
	k = e
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b = n
	z = y
	i = Y
	e = x
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	if A != 0 {
		goto q
	}
	C = z
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn14309(m, C, ad+ae, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g < 0 {
		goto o
	}
	D = 1
	if g != 0 {
		q = D
		goto f
	}
	if i == 0 {
		q = D
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if ah&8 != 0 {
		goto s
	}
	E = -2
t:
	q = E
f:
	if g == i {
		goto u
	}
	if g == 0 {
		c = b
		f = q
		k = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + g
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao - g
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	K = ap
v:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	o = w + K*28
	L = o + 16
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N != 0 {
		b = o
		z = N
		i = aq
		e = L
		goto p
	}
	O = o
	P = L
	goto i
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 1 {
		d = B
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = ac
	goto r
a:
	return 0
s:
	E = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	h = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+984)) = h
	G = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(h) < uint32(G) {
		K = h
		goto v
	}
	r = 1
	if h != G {
		d = r
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj&16 == 0 {
		d = r
		goto b
	}
	if h != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = 0
	d = r
	goto b
w:
	H = h
	j = l0 + F*28 + 60
y:
	I = j + 20
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15908(m, al, 8980751, 136)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	J = H - 1
	if J != 0 {
		H = J
		j = j - 28
		goto y
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto A
j:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1945, 8553062)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = -2
	goto e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, t, aG+aH, s)
	goto l
m:
	l = R*28 + l0 + 60
	S = p
B:
	T = l + 20
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if aL != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn15908(m, aM, 8980751, 136)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	U = S - 1
	if U != 0 {
		l = l - 28
		S = U
		goto B
	}
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto D
}
func Fn13952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, c, d, N, h, O, P, n, Q, e, v, o, w, R, S, f int32
	var T, U, p, V, x, W, X, i, Y, j, q, y, Z, aa, g, ab int32
	var ac, z, ad, A, k, ae, af, ag, B, ah, C, ai, aj, ak, al, D int32
	var am, an, ao, ap, aq, ar, as, E, at, F, G, r, au, av, l, aw int32
	var ax, s, ay, H, I, J, az, aA, K, aB, aC, aD, aE, t, aF, aG int32
	var aH, u, aI, b int32
	L = m.G0
	c = L - 16
	m.G0 = c
	d = 1
	if l3 != 0 {
		b = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if N != 0 {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = v
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h - o
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + o
	if v != o {
		goto f
	}
	if 3 <= uint32(h) {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8979220, 364, 8443879)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 50, 110, p, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = p
b:
	m.G0 = c + 16
	return b
e:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8979220, 351, 8443879)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 50, 110, n, n)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = n
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = -1
	b = d
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w - f
	x = e + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	Fn16527(m, W, 9082)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2112)) = 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(G) {
		goto l
	}
m:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8979220, 419, 8443879)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 50, 110, s, s)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = s
	goto b
g:
	w = h - 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	f = R | S<<8
	if uint32(f) <= uint32(w) {
		goto i
	}
	goto h
n:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8979220, 376, 8443879)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 524303, u, u)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = u
	goto b
j:
	i = Fn16511(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2112)) = i
	if i == 0 {
		goto n
	}
	j = x
	q = f
q:
	if q == 1 {
		goto c
	}
	y = q - 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = Z | aa<<8
	if uint32(y) < uint32(g) {
		goto c
	}
	if g != 0 {
		goto r
	}
c:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8979220, 390, 8443879)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 50, 110, z, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9352
	goto p
r:
	A = j + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	k = Fn14179(m, 0, c+12, g, 23540808)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		goto s
	}
	C = A + g
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ai {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	ao = Fn16524(m, an, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto u
	}
	F = y - g
	if F != 0 {
		j = C
		q = F
		goto q
	}
	goto k
s:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8979220, 398, 8443879)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 50, 110, B, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = 0
	goto b
t:
	Fn16170(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8979220, 404, 8443879)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 50, 110, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = 0
	goto b
u:
	Fn16170(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8979220, 411, 8443879)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = 0
	goto b
v:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	I = r + 2
	J = I + l
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if l == H {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	Fn16527(m, az, 9081)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = Fn14179(m, 0, c+8, l, 23566764)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2116)) = K
	if K != 0 {
		goto w
	}
d:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8979220, 430, 8443879)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 50, 110, t, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = t
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	l = au<<8 | av
	if G-2 == l {
		goto v
	}
	goto m
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC == J {
		b = d
		goto b
	}
	goto d
	goto d
}
func Fn14049(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn14050(m, l0)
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
	ai = Fn13769(m, l0+2708)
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
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8988631, 865, 8932881)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 10, 154, p, p)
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
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8988631, 859, 8932881)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 10, 182, w, w)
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
	aO = Fn13749(m, l0)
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
	aW = Fn14024(m, l0)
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
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8988631, 873, 8932881)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 50, 111, E, E)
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
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8988631, 887, 8932881)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 51, 149, t, t)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = t
	goto b
x:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8988631, 895, 8932881)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 786691, u, u)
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
func Fn15848(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn15906(m, 16, 8986696, 489)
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
	x = Fn15812(m, i, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		h = x
		goto h
	}
	w = Fn15810(m, i, 64, 8986696, 166)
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
	Fn15908(m, E, 8986696, 566)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15908(m, b, 8986696, 567)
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
	Fn15849(m, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = 1
	goto b
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, at, 8986696, 525)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15908(m, b, 8986696, 526)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn15848(m, l0, i)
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 10101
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
	q = Fn16105(m)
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
func Fn15886(m *base.Module) {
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
	j = Fn15883(m, 262144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	l = Fn16098(m, 3, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	o = Fn16101(m, 3, 1, -1)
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
	*(*int32)(unsafe.Add(a, _consts[128])) = g
	m.G0 = b + 16
	return
a:
	return
d:
	q = Fn15009(m)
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
	s = Fn15021(m, 25165924)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
j:
	v = Fn15021(m, 33554532)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
l:
	y = Fn15021(m, 41943167)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto m
	}
n:
	B = Fn15021(m, 50331791)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
p:
	E = Fn15021(m, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
r:
	H = Fn15021(m, 67108966)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto s
	}
t:
	K = Fn15021(m, 75497572)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto u
	}
v:
	O = Fn15021(m, 83886194)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto w
	}
x:
	R = Fn15021(m, 92274798)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto y
	}
z:
	U = Fn15021(m, 109052075)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto A
	}
B:
	X = Fn15021(m, 117440622)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto C
	}
D:
	aa = Fn15021(m, 125829237)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto E
	}
F:
	ad = Fn15021(m, 343933030)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto G
	}
H:
	ag = Fn15021(m, 134217843)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto I
	}
J:
	aj = Fn15021(m, 268435556)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto K
	}
L:
	am = Fn15021(m, 276824181)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto M
	}
N:
	ap = Fn15021(m, 285212790)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto O
	}
P:
	as = Fn15021(m, 293601395)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto Q
	}
R:
	av = Fn15021(m, 301989990)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto S
	}
T:
	ay = Fn15021(m, 310378596)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto U
	}
V:
	aB = Fn15021(m, 394264708)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto W
	}
X:
	aE = Fn15021(m, 511705196)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto Y
	}
Z:
	aH = Fn15021(m, 327155813)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto aa
	}
ab:
	aK = Fn15021(m, 335544424)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto ac
	}
ad:
	aN = Fn15021(m, 385876067)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto ae
	}
af:
	aQ = Fn15021(m, 469762148)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto ag
	}
ah:
	aT = Fn15021(m, 486539403)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto ai
	}
aj:
	aW = Fn15021(m, 419430508)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto ak
	}
al:
	aZ = Fn15021(m, 452984939)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto am
	}
an:
	a2 = Fn15021(m, 427819109)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto ao
	}
ap:
	a5 = Fn15021(m, 444596324)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto aq
	}
ar:
	a8 = Fn15021(m, 369098859)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto as
	}
at:
	bb = Fn15021(m, 461373540)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto au
	}
av:
	be = Fn15021(m, 478150840)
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
	Fn15012(m, 23449328)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	Fn15012(m, 23546864)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	Fn15012(m, 23449520)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto n
o:
	Fn15012(m, 23449776)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
q:
	Fn15012(m, 23450784)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto r
s:
	Fn15012(m, 23539312)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
u:
	Fn15012(m, 23541824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto v
w:
	Fn15012(m, 23450800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto x
y:
	Fn15012(m, 23564768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto z
A:
	Fn15012(m, 23450944)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto B
C:
	Fn15012(m, 23451888)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto D
E:
	Fn15012(m, 23452112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto F
G:
	Fn15012(m, 23452368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto H
I:
	Fn15012(m, 23452464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto J
K:
	Fn15012(m, 23453088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto L
M:
	Fn15012(m, 23544848)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto N
O:
	Fn15012(m, 23564000)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto P
Q:
	Fn15012(m, 23543104)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto R
S:
	Fn15012(m, 23545264)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto T
U:
	Fn15012(m, 23453472)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto V
W:
	Fn15012(m, 23551872)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto X
Y:
	Fn15012(m, 23453616)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto Z
aa:
	Fn15012(m, 23541616)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto ab
ac:
	Fn15012(m, 23552192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto ad
ae:
	Fn15012(m, 23453888)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto af
ag:
	Fn15012(m, 23454720)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto ah
ai:
	Fn15012(m, 23454976)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto aj
ak:
	Fn15012(m, 23455840)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto al
am:
	Fn15012(m, 23455984)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto an
ao:
	Fn15012(m, 23456064)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto ap
aq:
	Fn15012(m, 23547792)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto ar
as:
	Fn15012(m, 23551584)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto at
au:
	Fn15012(m, 23545168)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto av
aw:
	Fn15012(m, 23762688)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto ax
h:
	bh = Fn16101(m, 3, 1, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9357320
	A = Fn14335(m, l0, 8421863, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9159778
	F = Fn14335(m, l0, 8421863, b+16)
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
	J = Fn14335(m, l0, 9007475, b)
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
	u = 9357320
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = b + 80 + g
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au<<8 | av
	aw = Fn14335(m, l0, 8558384, b - -64)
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
	ay = Fn14312(m, l0, 9159778)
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
	W = Fn14335(m, l0, 8953836, b+48)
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
	aA = Fn14312(m, l0, 9159778)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn14312(m, l0, 9159778)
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
	u = 9159778
	goto y
}
func Fn16717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, E, h, F, l, f, i, G, H, I, c, n, J, b, K, L int32
	var g, N, O, P, s, Q, R, S, T, U, V, W, X, Y, o, Z int32
	var aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, d, t, u int32
	var p, am, an, ao, j, ap, aq, ar, as, at, v, au, av, aw, ax, ay int32
	var az, w, aA, aB, x, y, z, k, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, A, aQ, aR, B int32
	var q, C, D, aS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, N, Q, V, X, ac, ag, aj, ap, as, au, ay, aE, aI, aK, aQ
	r = 0
	E = m.G0
	h = E - 16
	m.G0 = h
	if l1 == r {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = F
g:
	if 0 < l {
		goto h
	}
i:
	m.G0 = h + 16
	return 1
f:
	l = -1
	goto g
h:
	f = r
j:
	i = 0
	if l1 == i {
		c = i
		goto b
	}
	if f < 0 {
		c = i
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= f {
		c = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	c = I
b:
	n = 0
	J = m.G0
	b = J - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	K = Fn14335(m, l2, 9158733, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9357320
	g = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	N = Fn14335(m, l2, 9299229, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto k
	}
	V = Fn14335(m, l2, 9250025, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	X = Fn14335(m, l2, 9299264, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = l3 + 16
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn14295(m, l2, o, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	ac = Fn14335(m, l2, 9299158, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	e = Fn14153(m, 24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	as = Fn14335(m, l2, 9297151, b - -64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if v == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn14295(m, l2, o, aw, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	ay = Fn14335(m, l2, 9299194, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		k = w
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aB != 4 {
		k = w
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if x == 1 {
		goto p
	}
	y = 0
q:
	if x == 3 {
		goto r
	}
	z = y
s:
	k = z
d:
	if k == 0 {
		goto t
	}
	aG = Fn16137(m, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	aI = Fn14335(m, l2, 8580673, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aK = Fn14335(m, l2, 9300029, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn14295(m, l2, o, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	m.G0 = b + 224
	if l1 == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aP
x:
	if f < A-1 {
		goto y
	}
e:
	B = f + 1
	if l != B {
		f = B
		goto j
	}
	goto i
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9357320
	s = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	Q = Fn14335(m, l2, 8558289, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn14295(m, l2, s, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
l:
	C = 86400000
	D = base.I64_div_u_s(q, C)
	af = base.I32_div_u_s(base.I32_wrap_i64(q-D*C), int32(1000))
	ag = Fn14585(m, e, 0, base.I32_wrap_i64(D), af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = base.I64_rem_u_s(q, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = Fn14337(m, b+192, 20, 9007977, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	d = al - 16
	m.G0 = d
	t = b + 192
	u = Fn28022(m, t)
	a = m.M
	if 2147483646 < uint32(u) {
		j = n
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24
	am = Fn14589(m, p, d)
	a = m.M
	if am == p {
		j = n
		goto c
	}
	if e != 0 {
		goto z
	}
A:
	j = 1
c:
	m.G0 = d + 16
	if j != 0 {
		goto B
	}
C:
	Fn14151(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
z:
	an = Fn14147(m, e, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		j = n
		goto c
	}
	goto A
B:
	ap = Fn14586(m, l2, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto C
n:
	au = Fn14335(m, l2, 8818017, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto o
p:
	y = 668
	goto q
r:
	z = 794
	goto s
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aE = Fn14335(m, l2, 9016308, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto u
w:
	A = -1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = 9356698
	aQ = Fn14335(m, l2, 8580673, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn17612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8980702, 387, 8718113)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 114, o, o)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = 0
		goto b
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8980702, 393, 8718113)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 102, p, p)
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
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8980702, 404, 8718113)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 107, r, r)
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
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8980702, 427, 8718113)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 107, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	goto b
m:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8980702, 432, 8718113)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 102, u, u)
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
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8983075, 112, 8723617)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 57, 100, B, B)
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
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8983075, 97, 8723617)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 786691, v, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	goto d
g:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8983075, 107, 8723617)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 100, x, x)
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
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8980702, 442, 8718113)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 106, C, C)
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
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8980702, 409, 8718113)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 106, D, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = 0
	goto b
u:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8980702, 413, 8718113)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 102, E, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn18704(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = Fn17141(m, A, f, n, z)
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
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn15027(m, 8985679, 245, 8529816)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	u = 0
	Fn15028(m, 57, 183, u, u)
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
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn15027(m, 8968073, t, 8612418)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
n:
	Z = Fn28015(m, 8740602, o+1)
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
	Y = Fn28015(m, 8816333, o+1)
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
	X = Fn28015(m, 8893778, o+1)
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
	W = Fn28015(m, 8549721, o+1)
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
	az = Fn16008(m, b, s+12)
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
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn15027(m, 8985679, 282, 8529816)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	J = 0
	Fn15028(m, 57, 138, J, J)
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
	Fn15910(m, ak, al, 8985679, 133)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	E = 0
	an = Fn15993(m, e, l0+12, E, l0+16)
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
	Fn15910(m, ap, aq, 8985679, 133)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	F = 0
	as = Fn15993(m, c, l0+20, F, l0+24)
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
	Fn15910(m, au, av, 8985679, 133)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	G = 0
	ax = Fn15993(m, d, l0+32, G, l0+36)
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
func Fn18900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	as = Fn15996(m, f, l0+9, ar)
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
	au = Fn18933(m, l0, c+8, l2, l3, l4)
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
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	Fn15027(m, 8965924, I, 8615082)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn15028(m, 57, 252, 8909657, c)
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
	Z = Fn28015(m, 8773901, b+1)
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
	Y = Fn28015(m, 8407725, b+1)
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
	X = Fn28015(m, 8508034, b+1)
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
	an = Fn28015(m, 8398971, b+10)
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
	am = Fn28015(m, 8508034, b+10)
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
func Fn18980(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn15906(m, 192, 8974479, 197)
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
	f = Fn15814(m, i+e<<1)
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
	l = Fn15905(m, ac, 8974479, 227)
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
	c = Fn15905(m, 32, 8974479, 233)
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
	Fn15079(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15079(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn17741(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15908(m, b, 8974479, 144)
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
	u = Fn15922(m, s, P, 8974479, 213)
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
	h = Fn15810(m, q, 1024, 8745561, 35)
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
func Fn19962(m *base.Module, l0 int32, l1 int32) {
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
	S = *(*int32)(unsafe.Add(a, _consts[129]))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, b+4224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if ab&61440 != 40960 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	if 201 <= u {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[131]))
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
	Fn19962(m, l0, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 47152
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8832742
	Fn19918(m, 14, 9006668, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[132]))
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
	X = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[133]))))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Z = Fn27883(m, X+24459168, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	if d != 0 {
		goto w
	}
	t = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8493798
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 47152
	Fn19918(m, 14, 8579304, b - -64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
s:
	q = 25711880
	*(*int32)(unsafe.Add(a, _consts[132])) = q
	r = q
	goto t
u:
	s = k
	goto v
w:
	t = d
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 47158
	*(*int32)(unsafe.Add(a, uint32(b))) = 8832742
	Fn19918(m, 14, 9006668, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 47163
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8832742
	Fn19918(m, 14, 9006668, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[132]))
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
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[133]))))
	ah = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ai = Fn27883(m, ag+24459168, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ai
	if d != 0 {
		goto C
	}
	A = 9357320
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8722269
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47163
	Fn19918(m, 14, 8579304, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
y:
	x = 25711880
	*(*int32)(unsafe.Add(a, _consts[132])) = x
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
func Fn20036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, p, q, T, U, r, V, s, W, X, Y, t, u, Z, aa int32
	var ab, ac, h, ad, ae, af, ag, v, ah, w, x, ai, y, aj, ak, al int32
	var z, am, A, B, an, i, ao, C, e, ap, j, aq, ar, as, D, f int32
	var at, k, au, av, aw, o, E, g, ax, l, ay, az, aA, F, aB, G int32
	var H, aC, I, aD, aE, aF, aG, J, d, n, K, L, aH, aI, N, aJ int32
	var O, P, Q, R, c int32
	S = m.G0
	b = S - 48
	m.G0 = b
	if 2 <= uint32(l2) {
		goto h
	}
	u = 0
i:
	if u == l2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[134]))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ab = base.I32_div_u_s(Z, aa)
	if l2 == ab+1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+37)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+38)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+39)))
	if ad|ae|af|ag == 0 {
		goto j
	}
	v = Fn20275(m, l0, l2, b+47, b+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	switch w - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	z = Fn20240(m, l0, l2, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto b
	}
	if l3 != 0 {
		goto m
	}
	A = l1
n:
	if l3 != 0 {
		goto o
	}
	B = 2
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = Fn20276(m, l0, b+28, b+36, A, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if i != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(D)+72))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if at&32 != 0 {
		goto q
	}
	Fn19977(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(an) < uint32(o) {
		goto r
	}
	if uint32(l1) < uint32(o) {
		goto s
	}
	G = 0
t:
	if G != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = Fn20278(m, l0, H, w, aC, o, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn20277(m, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if I != 0 {
		c = I
		goto b
	}
c:
	if l3 != 0 {
		c = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[134]))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = base.I32_div_u_s(aF, aG)
	d = l2
f:
	n = d - 1
	if J+2 == d {
		d = n
		goto f
	}
	if 2 <= uint32(n) {
		goto u
	}
	Q = 0
v:
	if Q == n {
		d = n
		goto f
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d - R
	c = 0
b:
	m.G0 = b + 48
	return c
h:
	p = 2
	q = l2 - p
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = base.I32_div_u_s(T, int32(5))
	r = 1
	V = base.I32_rem_u_s(q, U+r)
	s = q - V
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = base.I32_div_u_s(W, X)
	if s+r == Y {
		goto w
	}
	t = p
x:
	u = t + s
	goto i
w:
	t = 3
	goto x
j:
	c = 101
	goto b
a:
	return 0
l:
	if l3 != 0 {
		goto c
	}
	y = Fn20276(m, l0, b+32, b+36, l2, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn20277(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77284
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	x = 11
	Fn19918(m, x, 9006668, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = x
	goto b
m:
	A = 0
	goto n
o:
	B = 0
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		c = i
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)+72))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ap&32 != 0 {
		goto y
	}
	Fn19977(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = i
	goto b
y:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+144))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = ar - 1
	c = i
	goto b
q:
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+128))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = av - 1
	goto e
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+72))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if ax&32 != 0 {
		goto z
	}
	Fn19977(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 77336
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	F = 11
	Fn19918(m, F, 9006668, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = F
	goto b
z:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = az - 1
	goto g
s:
	G = l3
	goto t
u:
	K = 3
	L = d - K
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aI = base.I32_div_u_s(aH, int32(5))
	N = 1
	aJ = base.I32_rem_u_s(L, aI+N)
	O = L - aJ
	if O+N == J {
		goto A
	}
	P = 2
B:
	Q = P + O
	goto v
A:
	P = K
	goto B
}
func Fn20239(m *base.Module, l0 int32) {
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
	Fn20033(m, G)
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
	Fn20033(m, K)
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
	p = 23767432
	if f == p {
		q = p
		goto l
	}
	goto c
m:
	S = *(*int32)(unsafe.Add(a, _consts[135]))
	if S != 0 {
		goto x
	}
y:
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
x:
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = Z - 1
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
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14061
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
	Fn20185(m, aV, D)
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
func Fn20357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn20362(m, l0, l1, g+-4, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 83458
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8646157
	A = 11
	Fn19918(m, A, 9006668, g+-48)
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
	Fn19977(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83451
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	w = 11
	Fn19918(m, w, 9006668, c)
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
	O = Fn20023(m, ax)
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
	aG = Fn20263(m, b, r)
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
	F = Fn20357(m, l0, int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(p, E), 1, l3)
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
	G = Fn20367(m, b, o, g+-32)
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
	L = Fn20357(m, l0, int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(K)%32))^base.I32_rotr(q, K), 1, l3)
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
	av = Fn20331(m, at, b, au)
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
func Fn20560(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ay = Fn28022(m, g)
	a = m.M
	h = ay & 1073741823
	if h == 0 {
		goto a
	}
	if l2 == 0 {
		goto g
	}
	az = Fn20544(m, l0, 98, l2, h, 0, g, h)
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
	c = 25704920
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
	af = Fn20127(m, l0, 99, y, x, w)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
b:
	return
i:
	aj = Fn20127(m, l0, 97, l2, z, 0)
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
	Fn20118(m, l0, aK+aL*S-S, g, h)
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
	Fn19984(m, N, 8397351, 0)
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
	d = Fn19930(m, aN+1)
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
	Fn20131(m, R, h, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	return
}
func Fn20850(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aJ = Fn20144(m, l, B, q, p)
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
	ai = Fn20054(m, f, 1)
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
	am = Fn19988(m, al, 8418107, -1, D, -1)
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
	au = Fn19988(m, at, 8602319, -1, K, -1)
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
	aq = Fn19937(m, h, 1)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[140]))))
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
	aD = Fn19937(m, k, 1)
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
	aH = Fn19937(m, n, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	B = aH
	goto m
n:
	Fn19987(m, r, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21072(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, ao, f, D, c, d, k, o, ap, aq, ar, as, t, at, O, P int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, u, E, Q, R, h, aE int32
	var aF, g, l, v, S, aG, aH, w, F, T, x, y, e, U, G, aI int32
	var aJ, aK, aL, aM, aN, V, aO, W, H, X, aP, Y, Z, aQ, aR, aa int32
	var aS, ab, aT, I, ac, aU, aV, aW, z, ad, aX, aY, aZ, J, a0, ae int32
	var af, a1, A, ag, a2, a3, a4, K, a5, ah, B, a6, a7, i, p, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, ai, C, n, aj, bj, L, ak, b, q, N, al, am, r, an, s int64
	_, _, _, _ = ay, aA, bc, be
	j = 0
	ao = m.G0
	f = ao - 112
	m.G0 = f
	if l0 == j {
		goto k
	}
	D = l0
	c = f + 16
	d = j
	k = 4
l:
	o = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ap != 0 {
		g = c
		l = d
		v = k
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(o)))
	if bi != l1 {
		g = c
		l = d
		v = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aq == 0 {
		g = c
		l = d
		v = k
		goto c
	}
	if d != k {
		goto m
	}
	ar = Fn19928(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto n
	}
	t = Fn19930(m, base.I64_extend_i32_u(d*48))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	O = d * 24
	if O != 0 {
		goto p
	}
q:
	P = d << 1
	if c == f+16 {
		u = t
		E = P
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[135]))
	if au != 0 {
		goto r
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[aC].(func(*base.Module, int32))(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	u = t
	E = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = u + d*24
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	aE = Fn21158(m, Q, R, h+8, h+16)
	a = m.M
	if aE != 0 {
		goto t
	}
u:
	g = u
	l = d + 1
	v = E
c:
	S = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if S != 0 {
		D = S
		c = g
		d = l
		k = v
		goto l
	}
	if l != 1 {
		w = g
		F = l
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH
	i = g
	p = j
b:
	if f+16 != i {
		goto v
	}
w:
	m.G0 = f + 112
	return p
g:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	if F <= T {
		B = j
		goto h
	}
	x = 0
	y = j
	C = -1
d:
	e = w + 16
	U = F
	n = 9223372036854775807
x:
	G = e - 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aI != 0 {
		b = n
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	if C == aj {
		goto y
	}
	L = aj
z:
	if L < n {
		goto A
	}
	ak = n
B:
	b = ak
e:
	V = U - 1
	if V != 0 {
		e = e + 24
		U = V
		n = b
		goto x
	}
	if (x|base.B2i32(b == 9223372036854775807))&1 != 0 {
		B = y
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = aO + 15
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(H) < uint32(W) {
		goto C
	}
D:
	ab = f + 8
	N = *(*int64)(unsafe.Add(a, uint32(ab)))
	if N <= b {
		goto E
	}
F:
	ah = 0
	x = ah
	y = ah
	C = b
	goto d
k:
	w = f + 16
	F = j
	goto g
m:
	u = c
	E = k
	goto f
a:
	return 0
n:
	i = c
	p = 7
	goto b
o:
	i = c
	p = 7
	goto b
p:
	base.MemoryCopy(m, t, c, O)
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[137]))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 25704416
	az = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = az - aw
	aA = 25704452
	aB = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aB - 1
	goto s
t:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(aF)
	goto u
h:
	if B != 0 {
		i = w
		p = B
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a7
	i = w
	p = B
	goto b
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e-16)))
	aK = *(*int32)(unsafe.Add(a, uint32(e-12)))
	aL = Fn21158(m, aJ, aK, e-8, e)
	a = m.M
	if aL != 0 {
		goto G
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aN != 0 {
		b = n
		goto e
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)))
	L = bj
	goto z
G:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aM)
	b = n
	goto e
A:
	ak = L
	goto B
C:
	if H != 0 {
		goto H
	}
	X = 64
I:
	q = base.I64_extend_i32_s(X)
J:
	if uint64(q) < uint64(base.I64_extend_i32_u(W)) {
		q = q << 1
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = 7
	Z = 1
	aQ = Fn19928(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		x = Z
		y = Y
		C = b
		goto d
	}
	aa = Fn19932(m, aP, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aa == 0 {
		x = Z
		y = Y
		C = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	*(*uint32)(unsafe.Add(a, uint32(l2)+8)) = uint32(q)
	goto D
H:
	X = H
	goto I
E:
	al = 9223372032559808512
	am = b & al
	if am == N&al {
		goto K
	}
	I = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ac + I
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ac+aU))) = uint8(I)
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = aV + aW
	r = b >> 32
	if uint64(r) <= 127 {
		goto L
	}
	if uint64(r) <= 16383 {
		goto M
	}
	aZ = Fn20347(m, z, r)
	a = m.M
	J = aZ
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = a0 + J
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	af = ae
	an = am
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = a1 + af
	s = b - an + 2
	if uint64(s) <= 127 {
		goto O
	}
	if uint64(s) <= 16383 {
		goto P
	}
	a4 = Fn20347(m, A, s)
	a = m.M
	K = a4
j:
	*(*int64)(unsafe.Add(a, uint32(ab))) = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a5 + K
	goto F
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = aT
	an = N
	goto N
L:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(r)
	J = I
	goto i
M:
	ad = base.I32_wrap_i64(r)
	aX = ad & 127
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(aX)
	aY = int32(uint32(ad)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aY)
	J = 2
	goto i
O:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(s)
	K = 1
	goto j
P:
	ag = base.I32_wrap_i64(s)
	a2 = ag & 127
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(a2)
	a3 = int32(uint32(ag)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a3)
	K = 2
	goto j
v:
	a8 = *(*int32)(unsafe.Add(a, _consts[135]))
	if a8 != 0 {
		goto Q
	}
R:
	bg = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[bg].(func(*base.Module, int32))(m, i)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto w
Q:
	a9 = *(*int32)(unsafe.Add(a, _consts[137]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25704416
	bd = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bd - ba
	be = 25704452
	bf = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = bf - 1
	goto R
}
func Fn21197(m *base.Module, l0 int32, l1 int32) {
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
	aC = Fn19928(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto c
	}
	O = aB * 12
	h = Fn19932(m, v, base.I64_extend_i32_u(O+56))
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
	T = Fn19928(m)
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
	c = Fn19930(m, base.I64_extend_i32_u(f))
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
	Y = Fn19928(m)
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
	am = *(*int32)(unsafe.Add(a, _consts[135]))
	if am != 0 {
		goto A
	}
B:
	au = *(*int32)(unsafe.Add(a, _consts[136]))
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
	k = Fn19930(m, base.I64_extend_i32_u(g))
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
	ab = *(*int32)(unsafe.Add(a, _consts[135]))
	if ab != 0 {
		goto L
	}
M:
	aj = *(*int32)(unsafe.Add(a, _consts[136]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[137]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 25704416
	ag = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ag - ad
	ah = 25704452
	ai = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ai - 1
	goto M
A:
	an = *(*int32)(unsafe.Add(a, _consts[137]))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 25704416
	ar = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ar - ao
	as = 25704452
	at = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = at - 1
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
func Fn21910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn21514(m, l0, 8949305, c+48)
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
	aK = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn21523(m, l0, 8951784, c)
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
	av = *(*int32)(unsafe.Add(a, _consts[141]))
	if av <= 0 {
		l = g
		goto f
	}
G:
	Fn21523(m, l0, 9107013, 0)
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
	az = Fn21968(m, l0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto i
q:
	Fn21514(m, l0, 8725284, 0)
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
	Fn21514(m, l0, 8901869, 0)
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
	au = *(*int32)(unsafe.Add(a, _consts[141]))
	if 0 < au {
		goto G
	}
	l = g
	goto f
B:
	Fn21514(m, l0, 8781493, 0)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[141]))
	if 0 < aJ {
		goto u
	}
	e = d
	goto b
}
func Fn22033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn22008(m, W, 8673841)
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
	D = Fn21894(m, l0, ai, l2, d, k+-4, k+-9)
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
	aX = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn21523(m, l0, 8951694, b)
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
	Fn21514(m, l0, 8609256, 0)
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
	P = Fn21346(m, i, l2, e, l4)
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
	ag = *(*int32)(unsafe.Add(a, _consts[142]))
	if ag <= 0 {
		j = l
		goto d
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn21528(m, l0, 8760248, k+-32)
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
	af = *(*int32)(unsafe.Add(a, _consts[142]))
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
	aC = Fn22026(m, l0, J, 2, a3, i)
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
	N = Fn22027(m, J, l0, l2, aE, i, k+-8)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[141]))
	if aJ <= 0 {
		e = d
		goto c
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Fn21523(m, l0, 8427559, k+-48)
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
	L = Fn22025(m, l0, h)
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
	aI = *(*int32)(unsafe.Add(a, _consts[141]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[141]))
	if 0 < aW {
		goto w
	}
	g = f
	goto b
}
func Fn22506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn23698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = Fn26707(m, c, bn+4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn23281(m, l2, X, Z, 34, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26714(m, Z)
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
	bE = Fn23281(m, l2, l3, aq+260, 32, l4)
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
	A = Fn26707(m, c, ax+900)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn23281(m, l2, l3, A, 32, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26714(m, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = az
	goto b
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = Fn26707(m, c, aH+964)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn23281(m, l2, l3, B, 32, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn26714(m, B)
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
	ba = Fn23281(m, l2, l3, Q, 32, l4)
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
	N = Fn26707(m, p, aW+L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn23281(m, l2, l3, N, 38, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn26714(m, N)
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
	a8 = Fn23279(m, l2, l3, l+P, 32, l4)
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
	be = Fn23281(m, l2, l3+b, l0+24, 39, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = be + b
	goto c
r:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y = Fn26707(m, c, bh+644)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn23281(m, l2, X, Y, 34, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn26714(m, Y)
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
	bA = Fn23281(m, l2, ai, al, 33, l4)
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
	by = Fn23279(m, l2, ai, o+ak, 33, l4)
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
	bC = Fn23279(m, l2, l3, ar, 32, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = bC
	goto b
}
func Fn24717(m *base.Module, l0 int32, l1 int32) {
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
	af = Fn26720(m, l0+92, l1)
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
	ap = *(*int32)(unsafe.Add(a, _consts[143]))
	if ao != ap {
		goto b
	}
	c = l0 + 284
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aq {
	case 0:
		B = 9357320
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23939280
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	g = l0 + 156
	Fn26754(m, b+8, b)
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
	aC = Fn28009(m, H, G, n<<1)
	a = m.M
	if base.B2i32(aC == 0) == 0 {
		goto c
	}
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+338)))
	aE = Fn26714(m, b+8)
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
	Fn26696(m, g)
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
	Fn26561(m, 25706844)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn27846(m, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if aR == 0 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aS {
	case 0:
		L = 9357320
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
	aJ = Fn26714(m, b+8)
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
	Fn25474(m, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	goto M
S:
	Fn26018(m, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto T
N:
	r = Fn25472(m, 152)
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
		O = 9357320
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
	Q = 9357320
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
	aa = Fn25594(m, b+8, N, P, Z, 8621671)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = Fn24688(m, aa, b+72)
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
	a4 = Fn25590(m, aa)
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
	Y = 9357320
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
	T = 9357320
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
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
	Fn26019(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn23999(m, g, 23939280, -1)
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
	Fn26018(m, v)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn26230(m *base.Module, l0 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	if F == 2 {
		goto c
	}
	G = Fn26563(m, 25709440)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	Fn26192(m, 21, 17905)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26253(m, l0)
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
	h = Fn26427(m, d, l0)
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
	q = Fn25472(m, h<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = q
	if q == 0 {
		goto j
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	T = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = T
	ax = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	e = Fn26226(m, s, b+304, b+272, b+268)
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
	Fn26195(m, b+8)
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
	Fn26195(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = 0
	*(*uint16)(unsafe.Add(a, _consts[152])) = uint16(w)
	if w < h {
		goto p
	}
q:
	Fn26426(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ar
e:
	*(*int32)(unsafe.Add(a, _consts[153])) = l
	Fn26564(m, 25709440)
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
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	if C <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	goto b
a:
	return 0
h:
	c = Fn25472(m, 28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	au = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	av = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	g = Fn25472(m, 2)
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
	Fn25474(m, c)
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
	Fn26224(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = b + 8
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17890
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17891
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
	z = Fn26431(m, d, y, b+268)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26229(m, z, b+268)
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
	an = 25709360
	A = int32(*(*uint16)(unsafe.Add(a, _consts[152])))
	ao = A + 1
	*(*uint16)(unsafe.Add(a, _consts[152])) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(ap+A<<2))) = z
	goto x
}
func Fn26253(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, ah, ai, aj, ak, v, c, al, am, i, j, an, b, k, w, x int32
	var ao, d, l, g, n, y, z, A, B, C, D, h, E, ap, F, o int32
	var G, H, I, J, e, K, p, aq, L, ar, as, at, q, N, O, P int32
	var Q, r, R, S, au, T, U, V, W, f, X, Y, Z, aa, ab, s int32
	var t, ac, ad, ae, af, u, av, aw, ax, ay int32
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ag {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[158]))
	if ah == 2 {
		goto e
	}
	ai = Fn26563(m, 25709552)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto e
	}
	Fn26192(m, 22, 17914)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 0
	c = Fn26417(m, v, 24283980, 24283984, 17915, v, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < am {
		goto f
	}
	i = 0
	if c == i {
		b = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		b = i
		goto g
	}
	an = Fn26403(m, j)
	a = m.M
	b = an + j
g:
	k = -1
	if c == 0 {
		d = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		d = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x < 0 {
		d = k
		goto d
	}
	ao = Fn26403(m, w)
	a = m.M
	d = x - ao
d:
	if d < 5 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) < 8 {
		goto b
	}
	g = l + 1
	n = g << 2
	if d <= n {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[160])) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[161])) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[162])) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[163])) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[164])) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[165])) = D
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[166])) = h
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[168])) = E
	if l != 8 {
		goto h
	}
i:
	F = 2
	if uint32(g) <= uint32(F) {
		goto j
	}
	o = g
k:
	G = 1
	H = o - G
	I = 3
	J = H & I
	if uint32(o-2) < uint32(I) {
		P = n
		Q = G
		goto l
	}
	e = b + 16
	K = n
	p = 0
m:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	L = 4
	ar = *(*int32)(unsafe.Add(a, uint32(e-L)))
	as = *(*int32)(unsafe.Add(a, uint32(e-12)))
	at = *(*int32)(unsafe.Add(a, uint32(e-8)))
	q = (aq+(ar+(as+at)))<<1 + K
	N = p + L
	if H&-4 != N {
		e = e + 16
		K = q
		p = N
		goto m
	}
	if J == 0 {
		W = q
		goto n
	}
	P = q
	Q = p + 5
l:
	r = Q<<2 + b
	R = P
	S = J
o:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	T = 1
	U = au<<(uint(T)%32) + R
	V = S - T
	if V != 0 {
		r = r + 4
		R = U
		S = V
		goto o
	}
	W = U
n:
	if d < W {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = b + g<<2
	f = 1
	X = y + g<<(uint(f)%32)
	*(*int32)(unsafe.Add(a, _consts[170])) = b + X<<(uint(f)%32)
	Y = X + z
	*(*int32)(unsafe.Add(a, _consts[171])) = b + Y<<(uint(f)%32)
	Z = Y + A
	*(*int32)(unsafe.Add(a, _consts[172])) = b + Z<<(uint(f)%32)
	aa = Z + B
	*(*int32)(unsafe.Add(a, _consts[173])) = b + aa<<(uint(f)%32)
	ab = aa + C
	*(*int32)(unsafe.Add(a, _consts[174])) = b + ab<<(uint(f)%32)
	s = ab + D
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[175])) = 24283994
	ad = 1
	*(*int32)(unsafe.Add(a, _consts[176])) = b + s<<(uint(ad)%32) + h<<(uint(ad)%32)
	af = 0
r:
	u = 1
	*(*int32)(unsafe.Add(a, _consts[177])) = b + s<<(uint(u)%32) + h<<(uint(u)%32) + af<<(uint(u)%32)
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[159])) = aw
	Fn26564(m, 25709552)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.B2i32(ay <= 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	Fn26423(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
e:
	O = *(*int32)(unsafe.Add(a, _consts[159]))
	if O <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	goto c
a:
	return 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, _consts[178])) = ap
	goto i
j:
	o = F
	goto k
s:
	*(*int32)(unsafe.Add(a, _consts[175])) = t
	*(*int32)(unsafe.Add(a, _consts[176])) = t + h<<1
	if ac&65535 != 0 {
		goto t
	}
	ae = 0
u:
	af = ae
	goto r
p:
	t = b + s<<1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(ac) < 2 {
		goto s
	}
	goto q
t:
	ae = E
	goto u
}
func Fn26318(m *base.Module, l0 int32, l1 int32) {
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
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>4))+uint32(_consts[179]))))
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
	if base.B2i32(Y == 24294588)&base.B2i32(3 < w) != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[180])))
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[181]))))
	R = as & (int32(1) << (uint(int32(uint32(Q&224)>>5)) % 32))
	goto h
v:
	if Y != 24294588 {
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
func Fn27036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aU, d, aV, B, Z, aa, ab, ac, C, o, ad, aW, ae, D, af int32
	var t, aX, E, ag, aY, ah, aZ, j, F, a0, G, ai, a1, u, H, aj int32
	var f, a2, I, J, a3, K, a4, L, k, ak, a5, al, am, e, h, g int32
	var N, v, w, O, P, a6, Q, an, a7, ao, a8, b, ap, a9, aq, ba int32
	var bb, bc, x, ar, as, at, l, au, R, S, av, aw, ax, ay, az, T int32
	var aA, aB, aC, aD, bd, aE, y, be, U, aF, bf, aG, bg, c, bh, aH int32
	var bi, bj, bk, p, q, r, aI, n, aJ, bl, bm, bn, bo, aK, bp, bq int32
	var V, aL, W, z, aM, X, br, A, aN, bs, aO, bt, aP, aQ, aR, aS int32
	var bu, Y, aT, bv, i int32
	s = 0
	aU = m.G0
	d = aU - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if B < s {
		goto p
	}
	Z = B >> 5
q:
	if Z <= 0 {
		i = l1
		goto a
	}
	aa = 6
	ab = l0 + aa
	ac = B
	C = s
	o = s
	ad = s
r:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ac&2 != 0 {
		goto s
	}
	ae = aW
t:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ae+C))))
	switch D - 32 {
	case 0:
		goto u
	case 1, 2:
		goto v
	case 3:
		goto w
	default:
	}
	if D == 126 {
		goto g
	}
v:
	aE = -1
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= y {
		i = aE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto x
	}
	aF = U >> 5
y:
	if uint32(y) < uint32(aF) {
		goto z
	}
	c = 65535
A:
	if uint32(c) <= 55295 {
		goto B
	}
	if uint32(c) <= 65535 {
		goto C
	}
	if 1114111 < uint32(c) {
		p = 3596
		goto d
	}
	if 919551 < uint32(c) {
		p = 13540
		goto d
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[182]))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bj<<1)+uint32(_consts[183]))))
	p = c&31 + bk<<2
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[183]))))
	if q&8 == 0 {
		goto D
	}
	r = int32(uint32(q)>>3) & 8190
	aI = r + 24077218
	n = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[184]))))
	if q&2 == 0 {
		goto h
	}
	if n&16 == 0 {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[185]))))
	if n&256 != 0 {
		goto E
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aI+aJ<<1))))
	V = bl
F:
	if n&1024 != 0 {
		goto G
	}
	aL = V
H:
	W = aL + c
i:
	z = W
e:
	if D == z&65535 {
		aR = o
		goto j
	}
	i = aE
a:
	m.G0 = d + 16
	return i
p:
	Z = aV
	goto q
I:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = bv
	goto a
j:
	aS = ad + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if Y < 0 {
		goto J
	}
	aT = Y >> 5
K:
	if aS < aT {
		ac = Y
		C = C + 2
		o = aR
		ad = aS
		goto r
	}
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	aR = aQ
	goto j
g:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	X = base.I32_extend16_s(aM)
	if aM&17 != 0 {
		A = 0
		goto l
	}
	if X&2 != 0 {
		A = l0 + 6
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = br
l:
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X < 0 {
		goto L
	}
	aO = X >> 5
M:
	bt = Fn25774(m, A+aN<<1, aO-aN)
	a = m.M
	aP = (bt - A) >> 1
	aQ = o
	goto k
N:
	aP = aD
	aQ = o + 1
	goto k
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	u = 0
	H = 10
	aj = d + 8
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	if l2 <= f {
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if I < 0 {
		goto P
	}
	J = I >> 5
Q:
	if uint32(J) <= uint32(f) {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I&2 != 0 {
		goto S
	}
	K = a3
T:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(K+f<<1))))
	if a4 != 48 {
		goto U
	}
	L = 8
	k = f + 1
	if l2 <= k {
		goto V
	}
	if uint32(J) <= uint32(k) {
		goto W
	}
	ak = 1
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(K+k<<(uint(ak)%32)))))
	if a5|32 != 120 {
		e = k
		h = ak
		g = L
		goto b
	}
	al = 16
	am = f + 2
X:
	e = am
	h = 0
	g = al
b:
	if l2 < e {
		goto Y
	}
	N = l2
Z:
	if l2 <= e {
		ax = u
		ay = h
		goto aa
	}
	v = e
	w = u
	O = h
	P = e << 1
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto ac
	}
	an = Q >> 5
ad:
	if uint32(v) < uint32(an) {
		goto ae
	}
	b = 65535
af:
	ap = -1
	if 34 < uint32((g-2)&255) {
		l = ap
		goto c
	}
	if uint32(b) <= 55295 {
		goto ag
	}
	if uint32(b) <= 65535 {
		goto ah
	}
	if 1114111 < uint32(b) {
		x = 4756
		goto f
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[186]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bb<<1)+uint32(_consts[187]))))
	x = b&31 + bc<<2
f:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[187]))))
	if 703 < uint32(ar) {
		goto m
	}
	as = int32(uint32(ar) >> 6)
	if as == 0 {
		goto m
	}
	l = as - 1
c:
	au = base.I32_extend8_s(l)
	if g <= au {
		goto ai
	}
	R = au
aj:
	if R < 0 {
		az = v
		T = w
		aA = O
		goto ak
	}
	S = R + w*g
	if S <= w {
		goto al
	}
	av = 1
	aw = v + av
	if N != aw {
		v = aw
		w = S
		O = O + av
		P = P + 2
		goto ab
	}
	ax = S
	ay = 1
aa:
	az = N
	T = ax
	aA = ay
ak:
	if aA == 0 {
		aB = T
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az
	aC = T
am:
	*(*int32)(unsafe.Add(a, uint32(l4+o<<2))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD != bd {
		goto N
	}
	i = -1
	goto a
u:
	af = -1
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= t {
		i = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if E < 0 {
		goto an
	}
	ag = E >> 5
ao:
	if uint32(t) < uint32(ag) {
		goto ap
	}
	j = 65535
aq:
	F = 0
	if j < F {
		G = F
		goto o
	}
	if uint32(j) <= 255 {
		goto ar
	}
	if 27 < uint32(j-8206) {
		G = F
		goto o
	}
	G = base.B2i32(uint32(j-8232) < 4294967272)
o:
	ai = G
as:
	if ai == 0 {
		i = af
		goto a
	}
	goto g
s:
	ae = l3 + aa
	goto t
an:
	ag = aX
	goto ao
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E&2 != 0 {
		goto at
	}
	ah = aY
au:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+ah))))
	j = aZ
	goto aq
at:
	ah = ab
	goto au
ar:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))))
	ai = int32(uint32(a0)>>2) & 1
	goto as
O:
	al = H
	am = f
	goto X
P:
	J = a2
	goto Q
R:
	e = f
	h = u
	g = H
	goto b
S:
	K = l0 + 6
	goto T
U:
	e = f
	h = u
	g = H
	goto b
V:
	e = k
	h = 1
	g = L
	goto b
W:
	e = k
	h = 1
	g = L
	goto b
Y:
	N = e
	goto Z
n:
	aC = aB
	goto am
al:
	aB = 0
	goto n
ac:
	an = a6
	goto ad
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q&2 != 0 {
		goto av
	}
	ao = a7
aw:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+P))))
	b = a8
	goto af
av:
	ao = l0 + 6
	goto aw
m:
	if uint32(b-97) <= 25 {
		l = b - 87
		goto c
	}
	if uint32(b-65) <= 25 {
		l = b - 55
		goto c
	}
	if uint32(b-65345) <= 25 {
		l = b - 55
		goto c
	}
	if 26 <= uint32(b-65313) {
		goto ax
	}
	at = b - 23
ay:
	l = at
	goto c
ag:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[187]))))
	x = b&31 + a9<<2
	goto f
ah:
	if uint32(b) < 56320 {
		goto az
	}
	aq = 0
aA:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aq)+uint32(_consts[187]))))
	x = b&31 + ba<<2
	goto f
az:
	aq = 640
	goto aA
ax:
	at = -1
	goto ay
ai:
	R = ap
	goto aj
x:
	aF = be
	goto y
z:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U&2 != 0 {
		goto aB
	}
	aG = bf
aC:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+aG))))
	c = bg
	goto A
aB:
	aG = ab
	goto aC
B:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[183]))))
	p = c&31 + bh<<2
	goto d
C:
	if uint32(c) < 56320 {
		goto aD
	}
	aH = 0
aE:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aH)+uint32(_consts[183]))))
	p = c&31 + bi<<2
	goto d
aD:
	aH = 640
	goto aE
D:
	if q&2 == 0 {
		W = c
		goto i
	}
	z = c + base.I32_extend16_s(q)>>7
	goto e
E:
	aK = aI + aJ<<2
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	V = bp<<16 | bq
	goto F
h:
	if n&1 == 0 {
		W = c
		goto i
	}
	if n&256 != 0 {
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[189]))))
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[190]))))
		z = bn<<16 | bo
		goto e
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[189]))))
	z = bm
	goto e
G:
	aL = 0 - V
	goto H
L:
	aO = bs
	goto M
J:
	aT = bu
	goto K
}
func Fn27156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aF = Fn27214(m, C, l0)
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
	E = 9357320
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	aJ = Fn28022(m, E)
	a = m.M
	f = aJ + 1
	aK = Fn27214(m, aI+f, l0)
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
	aP = Fn28022(m, l2)
	a = m.M
	g = aP + 1
	aQ = Fn27214(m, aO+g, l0)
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
	aU = Fn27220(m, l3, 2, l0)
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
	aX = Fn27220(m, aW, 2, l0)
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
	a1 = Fn27220(m, l3, 2, l0)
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
	bg = Fn27220(m, 1, 2, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg < 0 {
		goto a
	}
	bi = Fn27220(m, 0, 2, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto a
	}
	bk = Fn27224(m, l0)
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
	bn = Fn27214(m, P, l0)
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
	bs = Fn27214(m, br+1, l0)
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
	S = 9357320
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	bx = Fn28022(m, S)
	a = m.M
	i = bx + 1
	by = Fn27214(m, bw+i, l0)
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
	bC = Fn27224(m, l0)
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
	bF = Fn27214(m, V, l0)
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
	X = 9357320
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	bJ = Fn28022(m, X)
	a = m.M
	j = bJ + 1
	bK = Fn27214(m, bI+j, l0)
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
	bO = Fn27220(m, 0, 4, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if bO < 0 {
		goto a
	}
	bQ = Fn27224(m, l0)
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
	b2 = Fn27229(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	if b2 < 0 {
		goto a
	}
T:
	Fn27153(m, l0, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	return 1
h:
	t = Fn28044(m, 12)
	a = m.M
	if t != 0 {
		b = t
		goto i
	}
	Fn27228(m, l0, 8397351, 0)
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
	ag = Fn27214(m, v, l0)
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
	ak = Fn28022(m, l2)
	a = m.M
	d = ak + 1
	al = Fn27214(m, aj+d, l0)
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
	aq = Fn28022(m, l1)
	a = m.M
	e = aq + 1
	ar = Fn27214(m, ap+e, l0)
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
	av = Fn27220(m, l3, 2, l0)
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
	ay = Fn27220(m, ax, 4, l0)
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
	aC = Fn27224(m, l0)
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
	aA = Fn27220(m, 0, 2, l0)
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
	aZ = Fn27220(m, 0, 2, l0)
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
	Fn27228(m, l0, 8600942, 0)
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
	a6 = Fn27220(m, c, 4, l0)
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
	ba = Fn27214(m, a9+c, l0)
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
	be = Fn27220(m, -1, 4, l0)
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
	a5 = Fn28022(m, K)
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
	bU = Fn27214(m, aa, l0)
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
	bX = Fn27224(m, l0)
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
	bZ = Fn28022(m, l1)
	a = m.M
	r = bZ + 1
	s = Fn28044(m, r)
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
	Fn28045(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto V
}
func Fn27370(m *base.Module) int32 {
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
	o = Fn27885(m, d, d)
	a = m.M
	x = o
	y = 9130494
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
	B = 9014355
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
	O = Fn27884(m, 0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	if O == k {
		b = d
		goto a
	}
	P = Fn27884(m, 1, 9357320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if P == -1 {
		b = d
		goto a
	}
	Q = Fn27884(m, 2, 9357320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if Q == -1 {
		b = d
		goto a
	}
	R = Fn27884(m, 3, 9357320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	if R == -1 {
		b = d
		goto a
	}
	S = Fn27884(m, 4, 9357320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if S == -1 {
		b = d
		goto a
	}
	T = Fn27884(m, 5, 9357320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	if T == -1 {
		b = d
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int64)(unsafe.Add(a, _consts[191]))
	U = c + 16
	az = *(*int64)(unsafe.Add(a, uint32(U)))
	aA = *(*int64)(unsafe.Add(a, _consts[192]))
	V = c + 24
	aB = *(*int64)(unsafe.Add(a, uint32(V)))
	aC = *(*int64)(unsafe.Add(a, _consts[193]))
	if ax^ay|(az^aA)|(aB^aC) == 0 {
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int64)(unsafe.Add(a, _consts[194]))
	aF = *(*int64)(unsafe.Add(a, uint32(U)))
	aG = *(*int64)(unsafe.Add(a, _consts[195]))
	aH = *(*int64)(unsafe.Add(a, uint32(V)))
	aI = *(*int64)(unsafe.Add(a, _consts[196]))
	if aD^aE|(aF^aG)|(aH^aI) == 0 {
		goto u
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	if ag == 0 {
		goto v
	}
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int64)(unsafe.Add(a, _consts[198]))
	X = c + 16
	aL = *(*int64)(unsafe.Add(a, uint32(X)))
	aM = *(*int64)(unsafe.Add(a, _consts[199]))
	Y = c + 24
	aN = *(*int64)(unsafe.Add(a, uint32(Y)))
	aO = *(*int64)(unsafe.Add(a, _consts[200]))
	if aJ^aK|(aL^aM)|(aN^aO) == 0 {
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int64)(unsafe.Add(a, _consts[201]))
	aR = *(*int64)(unsafe.Add(a, uint32(X)))
	aS = *(*int64)(unsafe.Add(a, _consts[202]))
	aT = *(*int64)(unsafe.Add(a, uint32(Y)))
	aU = *(*int64)(unsafe.Add(a, _consts[203]))
	if aP^aQ|(aR^aS)|(aT^aU) == 0 {
		goto y
	}
	l = Fn28044(m, 24)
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
	t = 9090212
A:
	if t == 0 {
		goto B
	}
	aq = Fn28022(m, t)
	a = m.M
	D = aq + 1
	e = Fn28044(m, D)
	a = m.M
	if e == 0 {
		goto e
	}
	if D == 0 {
		goto e
	}
	base.MemoryCopy(m, e, t, D)
e:
	if base.B2i32(b != 0)&base.B2i32(b != 24461560)&base.B2i32(b != 24461584)&base.B2i32(b != 25712144)&base.B2i32(b != 25712168) != 0 {
		goto C
	}
D:
	if e == 0 {
		f = k
		goto b
	}
	u = -880
E:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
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
	Fn28045(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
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
	b = 24461560
	goto a
u:
	b = 24461584
	goto a
v:
	ah = 25712144
	g = 9357320
	ai = Fn27884(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[198])) = ai
	W = 1
	aj = Fn27884(m, W, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[206])) = aj
	ak = Fn27884(m, 2, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[199])) = ak
	al = Fn27884(m, 3, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[207])) = al
	am = Fn27884(m, 4, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[200])) = am
	an = Fn27884(m, 5, g)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[208])) = an
	*(*uint8)(unsafe.Add(a, _consts[197])) = uint8(W)
	ao = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[201])) = ao
	goto w
x:
	b = 25712144
	goto a
y:
	b = 25712168
	goto a
z:
	t = 9165880
	goto A
B:
	if base.B2i32(b != 0)&base.B2i32(b != 24461560)&base.B2i32(b != 24461584)&base.B2i32(b != 25712144)&base.B2i32(b != 25712168) != 0 {
		goto O
	}
P:
	f = k
	goto b
O:
	Fn28045(m, b)
	a = m.M
	goto P
C:
	Fn28045(m, b)
	a = m.M
	goto D
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	ad = *(*int32)(unsafe.Add(a, _consts[209]))
	at = Fn27383(m, ad, 9275660, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	av = Fn27970(m, 10, ad)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	Fn28045(m, e)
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
func Fn27884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, o, p, Q, y, a4, z, R, A, B, a5, S, a6, T, g, q int32
	var U, h, r, V, C, a7, D, W, E, F, a8, X, a9, Y, i, s int32
	var Z, aa, ab, t, u, ac, G, ba, H, ad, I, J, bb, ae, bc, af int32
	var j, v, ag, k, f, c, K, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, b, w, l, L, aZ, bd, n, be, d, bf, bg, N, bh int32
	var a0, x, bi, a1, e, a2, bj, bk, bl, a3, O int32
	var bm int64
	_ = bk
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 0 {
		k = l1
		f = P
		goto e
	}
	o = 9083303
	p = 0
	Fn27800(m)
	a = m.M
	Q = Fn28014(m, o, 61)
	a = m.M
	if o == Q {
		goto j
	}
	y = Q - o
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[210]))))
	if a4 != 0 {
		g = p
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[211]))
	if z == 0 {
		g = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if R == 0 {
		g = p
		goto b
	}
	A = R
	B = z + 4
k:
	a5 = Fn28025(m, o, A, y)
	a = m.M
	if a5 == 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != 0 {
		A = T
		B = B + 4
		goto k
	}
	g = p
b:
	q = g
n:
	if q != 0 {
		goto o
	}
p:
	h = l0*12 + 24601616
	r = 0
	Fn27800(m)
	a = m.M
	V = Fn28014(m, h, 61)
	a = m.M
	if h == V {
		goto q
	}
	C = V - h
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	if a7 != 0 {
		i = r
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[211]))
	if D == 0 {
		i = r
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if W == 0 {
		i = r
		goto c
	}
	E = W
	F = D + 4
r:
	a8 = Fn28025(m, h, E, C)
	a = m.M
	if a8 == 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y != 0 {
		E = Y
		F = F + 4
		goto r
	}
	i = r
c:
	s = i
u:
	if s != 0 {
		goto v
	}
w:
	aa = 67
	ab = 9165300
	t = 9099278
	u = 0
	Fn27800(m)
	a = m.M
	ac = Fn28014(m, t, 61)
	a = m.M
	if t == ac {
		goto x
	}
	G = ac - t
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[212]))))
	if ba != 0 {
		j = u
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[211]))
	if H == 0 {
		j = u
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad == 0 {
		j = u
		goto d
	}
	I = ad
	J = H + 4
y:
	bb = Fn28025(m, t, I, G)
	a = m.M
	if bb == 0 {
		goto z
	}
A:
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if af != 0 {
		I = af
		J = J + 4
		goto y
	}
	j = u
d:
	v = j
B:
	if v == 0 {
		c = ab
		K = aa
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag == 0 {
		c = ab
		K = aa
		goto g
	}
	k = v
	f = ag
e:
	if f == 47 {
		w = k
		l = 0
		L = f
		goto C
	}
	c = k
	K = f
g:
	ah = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ai == 0 {
		b = ah
		goto a
	}
	if ai == 47 {
		b = ah
		goto a
	}
	aj = 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ak == 0 {
		b = aj
		goto a
	}
	if ak == 47 {
		b = aj
		goto a
	}
	al = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if am == 0 {
		b = al
		goto a
	}
	if am == 47 {
		b = al
		goto a
	}
	an = 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao == 0 {
		b = an
		goto a
	}
	if ao == 47 {
		b = an
		goto a
	}
	ap = 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aq == 0 {
		b = ap
		goto a
	}
	if aq == 47 {
		b = ap
		goto a
	}
	ar = 6
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if as == 0 {
		b = ar
		goto a
	}
	if as == 47 {
		b = ar
		goto a
	}
	at = 7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if au == 0 {
		b = at
		goto a
	}
	if au == 47 {
		b = at
		goto a
	}
	av = 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aw == 0 {
		b = av
		goto a
	}
	if aw == 47 {
		b = av
		goto a
	}
	ax = 9
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ay == 0 {
		b = ax
		goto a
	}
	if ay == 47 {
		b = ax
		goto a
	}
	az = 10
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aA == 0 {
		b = az
		goto a
	}
	if aA == 47 {
		b = az
		goto a
	}
	aB = 11
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if aC == 0 {
		b = aB
		goto a
	}
	if aC == 47 {
		b = aB
		goto a
	}
	aD = 12
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aE == 0 {
		b = aD
		goto a
	}
	if aE == 47 {
		b = aD
		goto a
	}
	aF = 13
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if aG == 0 {
		b = aF
		goto a
	}
	if aG == 47 {
		b = aF
		goto a
	}
	aH = 14
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aI == 0 {
		b = aH
		goto a
	}
	if aI == 47 {
		b = aH
		goto a
	}
	aJ = 15
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aK == 0 {
		b = aJ
		goto a
	}
	if aK == 47 {
		b = aJ
		goto a
	}
	aL = 16
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM == 0 {
		b = aL
		goto a
	}
	if aM == 47 {
		b = aL
		goto a
	}
	aN = 17
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aO == 0 {
		b = aN
		goto a
	}
	if aO == 47 {
		b = aN
		goto a
	}
	aP = 18
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aQ == 0 {
		b = aP
		goto a
	}
	if aQ == 47 {
		b = aP
		goto a
	}
	aR = 19
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aS == 0 {
		b = aR
		goto a
	}
	if aS == 47 {
		b = aR
		goto a
	}
	aT = 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aU == 0 {
		b = aT
		goto a
	}
	if aU == 47 {
		b = aT
		goto a
	}
	aV = 21
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aW == 0 {
		b = aV
		goto a
	}
	if aW == 47 {
		b = aV
		goto a
	}
	aX = 22
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if aY == 0 {
		b = aX
		goto a
	}
	if aY == 47 {
		b = aX
		goto a
	}
	b = 23
a:
	w = c
	l = b
	L = K
C:
	aZ = 9165300
	if L == 46 {
		n = aZ
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
	if bd != 0 {
		n = aZ
		goto h
	}
	if L != 67 {
		d = w
		goto D
	}
	n = w
h:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if be == 0 {
		N = n
		goto i
	}
	d = n
D:
	bf = Fn28015(m, d, 9165300)
	a = m.M
	if bf == 0 {
		N = d
		goto i
	}
	bg = Fn28015(m, d, 9014355)
	a = m.M
	if bg != 0 {
		goto E
	}
	N = d
i:
	if l0 == 0 {
		goto F
	}
G:
	return 0
j:
	q = 0
	goto n
H:
	g = S + 1
	goto b
l:
	S = A + y
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a6 == 61 {
		goto H
	}
	goto m
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U != 0 {
		k = q
		f = U
		goto e
	}
	goto p
q:
	s = 0
	goto u
I:
	i = X + 1
	goto c
s:
	X = E + C
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a9 == 61 {
		goto I
	}
	goto t
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Z != 0 {
		k = s
		f = Z
		goto e
	}
	goto w
x:
	v = 0
	goto B
J:
	j = ae + 1
	goto d
z:
	ae = I + G
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bc == 61 {
		goto J
	}
	goto A
f:
	return O
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[213]))
	if a0 != 0 {
		goto K
	}
L:
	e = Fn28044(m, 36)
	a = m.M
	if e != 0 {
		goto M
	}
N:
	if l0|e != 0 {
		goto O
	}
	a3 = 24461524
P:
	O = a3
	goto f
F:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bh == 46 {
		O = 24461524
		goto f
	}
	goto G
K:
	x = a0
Q:
	bi = Fn28015(m, d, x+8)
	a = m.M
	if bi == 0 {
		O = x
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if a1 != 0 {
		x = a1
		goto Q
	}
	goto L
M:
	bm = *(*int64)(unsafe.Add(a, _consts[214]))
	*(*int64)(unsafe.Add(a, uint32(e))) = bm
	a2 = e + 8
	if l != 0 {
		goto R
	}
S:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l+a2))) = uint8(bj)
	bk = 25712140
	bl = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bl
	*(*int32)(unsafe.Add(a, _consts[213])) = e
	goto N
R:
	base.MemoryCopy(m, a2, d, l)
	goto S
O:
	a3 = e
	goto P
}
